/*
 *  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

import { useCallback, useEffect, useRef, useState } from 'react';

export const HEADER_MCP_AUTHORIZATION = 'X-MCP-Authorization';
export const MAX_MCP_AUTHORIZATION_HEADER_BYTES = 16384;

export const WIDGET_AUTH_READY_EVENT = 'RAGFLOW_WIDGET_AUTH_READY';
export const WIDGET_SET_AUTH_EVENT = 'RAGFLOW_WIDGET_SET_AUTH';
export const WIDGET_CLEAR_AUTH_EVENT = 'RAGFLOW_WIDGET_CLEAR_AUTH';
export const WIDGET_AUTH_ACK_EVENT = 'RAGFLOW_WIDGET_AUTH_ACK';

interface PendingAuthFrame {
  origin: string;
  authorization: unknown;
}

function byteLengthUTF8(value: string): number {
  if (typeof TextEncoder !== 'undefined') {
    return new TextEncoder().encode(value).length;
  }
  return value.length;
}

export function validateDynamicAuthHeaderValue(
  raw: unknown,
): { ok: true; value: string } | { ok: false; reason: string } {
  if (typeof raw !== 'string') {
    return { ok: false, reason: 'non_string' };
  }
  const trimmed = raw.trim();
  if (!trimmed) {
    return { ok: false, reason: 'empty' };
  }
  if (byteLengthUTF8(trimmed) > MAX_MCP_AUTHORIZATION_HEADER_BYTES) {
    return { ok: false, reason: 'too_large' };
  }
  for (let i = 0; i < trimmed.length; i += 1) {
    const code = trimmed.charCodeAt(i);
    if (code < 0x20 || code === 0x7f) {
      return { ok: false, reason: 'control_char' };
    }
  }
  return { ok: true, value: trimmed };
}

export function isAllowedParentOrigin(
  origin: string,
  allowedOrigins?: string[] | null,
): boolean {
  if (!allowedOrigins || allowedOrigins.length === 0) {
    return true;
  }
  return allowedOrigins.some(
    (item) => item === '*' || item.replace(/\/+$/, '') === origin,
  );
}

export interface UseDynamicMcpAuthBridgeOptions {
  enabled: boolean;
  agentId?: string | null;
  allowedParentOrigins?: string[] | null;
  configLoaded: boolean;
  onClearAuth?: () => void;
}

/**
 * RAM-only postMessage authentication bridge for embedded Agent Share & Floating Widgets.
 * Attaches its listener immediately on mount and buffers parent SET_AUTH frames until
 * agentbot /inputs config finishes loading. Missing/invalid tokens fail soft so chat
 * stays responsive with remaining knowledgebases and static tools.
 */
export function useDynamicMcpAuthBridge({
  enabled,
  agentId,
  allowedParentOrigins,
  configLoaded,
  onClearAuth,
}: UseDynamicMcpAuthBridgeOptions) {
  const authTokenRef = useRef<string | null>(null);
  const pendingFrameRef = useRef<PendingAuthFrame | null>(null);
  const readyEmittedRef = useRef(false);

  const [hasAuth, setHasAuth] = useState(false);

  const enabledRef = useRef(enabled);
  const configLoadedRef = useRef(configLoaded);
  const allowedOriginsRef = useRef(allowedParentOrigins);
  const onClearAuthRef = useRef(onClearAuth);

  enabledRef.current = enabled;
  configLoadedRef.current = configLoaded;
  allowedOriginsRef.current = allowedParentOrigins;
  onClearAuthRef.current = onClearAuth;

  const postAck = useCallback(
    (targetOrigin: string, ok: boolean, reason?: string) => {
      try {
        if (window.parent && window.parent !== window) {
          window.parent.postMessage(
            {
              type: WIDGET_AUTH_ACK_EVENT,
              ok,
              ...(reason ? { reason } : {}),
              agentId: agentId ?? undefined,
            },
            targetOrigin || '*',
          );
        }
      } catch {
        // Ignore cross-window postMessage errors in restricted embeds.
      }
    },
    [agentId],
  );

  const applyFrame = useCallback(
    (frameType: string, origin: string, rawAuthorization: unknown) => {
      if (!enabledRef.current) {
        return;
      }
      if (!isAllowedParentOrigin(origin, allowedOriginsRef.current)) {
        postAck(origin, false, 'origin_not_allowed');
        return;
      }
      if (frameType === WIDGET_CLEAR_AUTH_EVENT) {
        authTokenRef.current = null;
        pendingFrameRef.current = null;
        setHasAuth(false);
        postAck(origin, true, 'cleared');
        onClearAuthRef.current?.();
        return;
      }
      const checked = validateDynamicAuthHeaderValue(rawAuthorization);
      if (!checked.ok) {
        console.warn(
          '[RAGFlow Widget] Ignored invalid X-MCP-Authorization header:',
          checked.reason,
        );
        postAck(origin, false, checked.reason);
        return;
      }
      authTokenRef.current = checked.value;
      setHasAuth(true);
      postAck(origin, true);
    },
    [postAck],
  );

  // Mount-early listener captures SET_AUTH messages sent right as parent finishes rendering iframe.
  useEffect(() => {
    const handleMessage = (event: MessageEvent) => {
      if (
        typeof window === 'undefined' ||
        !window.parent ||
        window.parent === window ||
        event.source !== window.parent
      ) {
        return;
      }
      const payload = event.data;
      if (!payload || typeof payload !== 'object') {
        return;
      }
      const msgType = (payload as { type?: unknown }).type;
      if (
        msgType !== WIDGET_SET_AUTH_EVENT &&
        msgType !== WIDGET_CLEAR_AUTH_EVENT
      ) {
        return;
      }

      if (!configLoadedRef.current) {
        if (msgType === WIDGET_CLEAR_AUTH_EVENT) {
          authTokenRef.current = null;
          pendingFrameRef.current = null;
          setHasAuth(false);
          onClearAuthRef.current?.();
          return;
        }
        pendingFrameRef.current = {
          origin: event.origin,
          authorization: (payload as { authorization?: unknown }).authorization,
        };
        return;
      }

      applyFrame(
        msgType,
        event.origin,
        (payload as { authorization?: unknown }).authorization,
      );
    };

    window.addEventListener('message', handleMessage);
    return () => {
      window.removeEventListener('message', handleMessage);
    };
  }, [applyFrame]);

  // Replay buffered frame and announce READY once configLoaded flips true and bridge is enabled.
  useEffect(() => {
    if (!configLoaded) {
      return;
    }
    if (!enabled) {
      pendingFrameRef.current = null;
      authTokenRef.current = null;
      setHasAuth(false);
      return;
    }
    if (pendingFrameRef.current) {
      const pending = pendingFrameRef.current;
      pendingFrameRef.current = null;
      applyFrame(WIDGET_SET_AUTH_EVENT, pending.origin, pending.authorization);
    }
    if (
      !readyEmittedRef.current &&
      typeof window !== 'undefined' &&
      window.parent &&
      window.parent !== window
    ) {
      readyEmittedRef.current = true;
      const targets =
        allowedOriginsRef.current && allowedOriginsRef.current.length > 0
          ? allowedOriginsRef.current
          : ['*'];
      for (const target of targets) {
        try {
          window.parent.postMessage(
            {
              type: WIDGET_AUTH_READY_EVENT,
              protocolVersion: 1,
              agentId: agentId ?? undefined,
            },
            target,
          );
        } catch {
          // Ignore single-origin target failures.
        }
      }
    }
  }, [agentId, applyFrame, configLoaded, enabled]);

  const setManualAuth = useCallback(
    (raw: string): { ok: true } | { ok: false; reason: string } => {
      if (!enabledRef.current) {
        return { ok: false, reason: 'disabled' };
      }
      const checked = validateDynamicAuthHeaderValue(raw);
      if (!checked.ok) {
        return { ok: false, reason: checked.reason };
      }
      authTokenRef.current = checked.value;
      setHasAuth(true);
      return { ok: true };
    },
    [],
  );

  const clearManualAuth = useCallback(() => {
    authTokenRef.current = null;
    pendingFrameRef.current = null;
    setHasAuth(false);
    onClearAuthRef.current?.();
  }, []);

  const getExtraHeaders = useCallback(():
    | Record<string, string>
    | undefined => {
    if (!enabledRef.current || !authTokenRef.current) {
      return undefined;
    }
    return { [HEADER_MCP_AUTHORIZATION]: authTokenRef.current };
  }, []);

  return {
    getExtraHeaders,
    hasAuth,
    setManualAuth,
    clearManualAuth,
  };
}
