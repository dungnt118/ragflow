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

import {
  createMcpAuthRefreshCoordinator,
  DefaultAuthRefreshTimeoutMs,
  FreshAuthWaitResult,
  HeaderMcpAuthorization,
  MaxMcpAuthorizationHeaderBytes,
  McpAuthEventMeta,
  parseAuthExpiresAt,
  validateDynamicAuthHeaderValue,
  WidgetAuthEventType,
} from '@/ext/mcp-auth-bridge';
import {
  extractNormalizedOrigin,
  isAllowedParentOrigin,
  resolveSafeParentOrigin,
  resolveSafeReadyTargets,
} from '@/ext/origin-matcher';
import { useCallback, useEffect, useRef, useState } from 'react';

export const HEADER_MCP_AUTHORIZATION = HeaderMcpAuthorization;
export const MAX_MCP_AUTHORIZATION_HEADER_BYTES =
  MaxMcpAuthorizationHeaderBytes;

export const WIDGET_AUTH_READY_EVENT = WidgetAuthEventType.AuthReady;
export const WIDGET_SET_AUTH_EVENT = WidgetAuthEventType.SetAuth;
export const WIDGET_CLEAR_AUTH_EVENT = WidgetAuthEventType.ClearAuth;
export const WIDGET_AUTH_ACK_EVENT = WidgetAuthEventType.AuthAck;
export const WIDGET_AUTH_EXPIRED_EVENT = WidgetAuthEventType.AuthExpired;
export const WIDGET_AUTH_CLEARED_EVENT = WidgetAuthEventType.AuthCleared;

export { isAllowedParentOrigin, validateDynamicAuthHeaderValue };

interface PendingAuthFrame {
  origin: string;
  authorization: unknown;
  expiresAt?: unknown;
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
  const coordinatorRef = useRef(createMcpAuthRefreshCoordinator());
  const pendingFrameRef = useRef<PendingAuthFrame | null>(null);
  const lastVerifiedParentOriginRef = useRef<string | null>(null);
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

  useEffect(() => {
    const coordinator = coordinatorRef.current;
    return () => {
      coordinator.dispose();
    };
  }, []);

  const postToParent = useCallback(
    (payload: Record<string, unknown>, targetOrigin: string) => {
      try {
        if (
          typeof window !== 'undefined' &&
          window.parent &&
          window.parent !== window
        ) {
          window.parent.postMessage(payload, targetOrigin);
        }
      } catch {
        // Ignore cross-window postMessage errors in restricted embeds.
      }
    },
    [],
  );

  const postAck = useCallback(
    (targetOrigin: string, ok: boolean, reason?: string) => {
      let resolvedTarget: string | null = null;
      if (targetOrigin === '*') {
        resolvedTarget = '*';
      } else {
        const parsed = extractNormalizedOrigin(targetOrigin);
        resolvedTarget = parsed.ok ? parsed.value : null;
      }
      if (!resolvedTarget) {
        return;
      }
      postToParent(
        {
          type: WidgetAuthEventType.AuthAck,
          ok,
          ...(reason ? { reason } : {}),
          agentId: agentId ?? undefined,
        },
        resolvedTarget,
      );
    },
    [agentId, postToParent],
  );

  const postAuthCleared = useCallback(
    (targetOrigin: string, meta?: McpAuthEventMeta & { reason?: string }) => {
      postToParent(
        {
          type: WidgetAuthEventType.AuthCleared,
          ...(meta?.reason ? { reason: meta.reason } : {}),
          ...(meta?.errorCode ? { errorCode: meta.errorCode } : {}),
          ...(meta?.tool ? { tool: meta.tool } : {}),
          agentId: agentId ?? undefined,
        },
        targetOrigin,
      );
    },
    [agentId, postToParent],
  );

  const applyFrame = useCallback(
    (
      frameType: string,
      origin: string,
      rawAuthorization: unknown,
      rawExpiresAt?: unknown,
    ) => {
      if (!enabledRef.current) {
        return;
      }
      if (!isAllowedParentOrigin(origin, allowedOriginsRef.current)) {
        postAck(origin, false, 'origin_not_allowed');
        return;
      }
      const normalizedOrigin = extractNormalizedOrigin(origin);
      const pinnedOrigin = normalizedOrigin.ok ? normalizedOrigin.value : null;
      if (pinnedOrigin) {
        lastVerifiedParentOriginRef.current = pinnedOrigin;
      }
      const replyTarget = pinnedOrigin ?? '*';

      if (frameType === WidgetAuthEventType.ClearAuth) {
        coordinatorRef.current.clearToken();
        pendingFrameRef.current = null;
        setHasAuth(false);
        postAuthCleared(replyTarget, { reason: 'cleared' });
        postAck(replyTarget, true, 'cleared');
        onClearAuthRef.current?.();
        return;
      }
      const checked = validateDynamicAuthHeaderValue(rawAuthorization);
      if (!checked.ok) {
        console.warn(
          '[RAGFlow Widget] Ignored invalid X-MCP-Authorization header:',
          checked.reason,
        );
        postAck(replyTarget, false, checked.reason);
        return;
      }
      coordinatorRef.current.setToken(
        checked.value,
        parseAuthExpiresAt(rawExpiresAt),
      );
      setHasAuth(true);
      postAck(replyTarget, true);
    },
    [postAck, postAuthCleared],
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
        msgType !== WidgetAuthEventType.SetAuth &&
        msgType !== WidgetAuthEventType.ClearAuth
      ) {
        return;
      }

      if (!configLoadedRef.current) {
        if (msgType === WidgetAuthEventType.ClearAuth) {
          coordinatorRef.current.clearToken();
          pendingFrameRef.current = null;
          setHasAuth(false);
          onClearAuthRef.current?.();
          return;
        }
        pendingFrameRef.current = {
          origin: event.origin,
          authorization: (payload as { authorization?: unknown }).authorization,
          expiresAt: (payload as { expiresAt?: unknown }).expiresAt,
        };
        return;
      }

      applyFrame(
        msgType,
        event.origin,
        (payload as { authorization?: unknown }).authorization,
        (payload as { expiresAt?: unknown }).expiresAt,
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
      coordinatorRef.current.clearToken();
      setHasAuth(false);
      return;
    }
    if (pendingFrameRef.current) {
      const pending = pendingFrameRef.current;
      pendingFrameRef.current = null;
      applyFrame(
        WidgetAuthEventType.SetAuth,
        pending.origin,
        pending.authorization,
        pending.expiresAt,
      );
    }
    if (
      !readyEmittedRef.current &&
      typeof window !== 'undefined' &&
      window.parent &&
      window.parent !== window
    ) {
      readyEmittedRef.current = true;
      const targets = resolveSafeReadyTargets({
        allowedOrigins: allowedOriginsRef.current,
        lastVerifiedOrigin: lastVerifiedParentOriginRef.current,
        referrer: typeof document !== 'undefined' ? document.referrer : '',
      });
      for (const target of targets) {
        postToParent(
          {
            type: WidgetAuthEventType.AuthReady,
            protocolVersion: 1,
            agentId: agentId ?? undefined,
          },
          target,
        );
      }
    }
  }, [agentId, applyFrame, configLoaded, enabled, postToParent]);

  const setManualAuth = useCallback(
    (raw: string): { ok: true } | { ok: false; reason: string } => {
      if (!enabledRef.current) {
        return { ok: false, reason: 'disabled' };
      }
      const checked = validateDynamicAuthHeaderValue(raw);
      if (!checked.ok) {
        return { ok: false, reason: checked.reason };
      }
      coordinatorRef.current.setToken(checked.value, null);
      setHasAuth(true);
      return { ok: true };
    },
    [],
  );

  const clearManualAuth = useCallback(() => {
    coordinatorRef.current.clearToken();
    pendingFrameRef.current = null;
    setHasAuth(false);
    onClearAuthRef.current?.();
  }, []);

  const getExtraHeaders = useCallback(():
    | Record<string, string>
    | undefined => {
    const token = coordinatorRef.current.getToken();
    if (!enabledRef.current || !token) {
      return undefined;
    }
    return { [HeaderMcpAuthorization]: token };
  }, []);

  const getAuthExpiresAt = useCallback(
    () => coordinatorRef.current.getExpiresAt(),
    [],
  );

  const waitForFreshAuth = useCallback(
    (
      timeoutMs = DefaultAuthRefreshTimeoutMs,
      baselineVersion?: number,
    ): Promise<FreshAuthWaitResult> =>
      coordinatorRef.current.waitForFreshAuth(timeoutMs, baselineVersion),
    [],
  );

  const requestAuthRefresh = useCallback(
    (
      meta: McpAuthEventMeta = {},
      timeoutMs = DefaultAuthRefreshTimeoutMs,
    ): Promise<FreshAuthWaitResult> => {
      if (!enabledRef.current) {
        return Promise.resolve({ ok: false, reason: 'aborted' });
      }
      const baselineVersion = coordinatorRef.current.getVersion();
      const target = resolveSafeParentOrigin({
        allowedOrigins: allowedOriginsRef.current,
        lastVerifiedOrigin: lastVerifiedParentOriginRef.current,
        referrer: typeof document !== 'undefined' ? document.referrer : '',
      });
      if (target) {
        postToParent(
          {
            type: WidgetAuthEventType.AuthExpired,
            ...(meta.errorCode ? { errorCode: meta.errorCode } : {}),
            ...(meta.tool ? { tool: meta.tool } : {}),
            agentId: agentId ?? undefined,
          },
          target,
        );
      }
      return coordinatorRef.current.waitForFreshAuth(
        timeoutMs,
        baselineVersion,
      );
    },
    [agentId, postToParent],
  );

  const handleSseAuthCleared = useCallback(
    (meta: McpAuthEventMeta = {}) => {
      coordinatorRef.current.clearToken();
      pendingFrameRef.current = null;
      setHasAuth(false);
      const target = resolveSafeParentOrigin({
        allowedOrigins: allowedOriginsRef.current,
        lastVerifiedOrigin: lastVerifiedParentOriginRef.current,
        referrer: typeof document !== 'undefined' ? document.referrer : '',
      });
      if (target) {
        postAuthCleared(target, {
          reason: meta.errorCode ?? 'mcp_auth_cleared',
          errorCode: meta.errorCode,
          tool: meta.tool,
        });
      }
    },
    [postAuthCleared],
  );

  return {
    getExtraHeaders,
    getAuthExpiresAt,
    hasAuth,
    setManualAuth,
    clearManualAuth,
    waitForFreshAuth,
    requestAuthRefresh,
    handleSseAuthCleared,
  };
}
