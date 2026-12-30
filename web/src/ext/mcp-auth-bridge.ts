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

import { useCallback, useEffect, useMemo, useRef } from 'react';

export const HeaderMcpAuthorization = 'X-MCP-Authorization';
export const MaxMcpAuthorizationHeaderBytes = 16384;
export const DefaultAuthRefreshTimeoutMs = 4000;
export const DefaultAuthReplayBackoffMs = 200;
export const MaxAuthReplaysPerTurn = 1;

export enum WidgetAuthEventType {
  AuthReady = 'RAGFLOW_WIDGET_AUTH_READY',
  SetAuth = 'RAGFLOW_WIDGET_SET_AUTH',
  AuthAck = 'RAGFLOW_WIDGET_AUTH_ACK',
  AuthExpired = 'RAGFLOW_WIDGET_AUTH_EXPIRED',
  ClearAuth = 'RAGFLOW_WIDGET_CLEAR_AUTH',
  AuthCleared = 'RAGFLOW_WIDGET_AUTH_CLEARED',
}

export enum McpAuthSseEventType {
  AuthExpired = 'mcp_auth_expired',
  AuthCleared = 'mcp_auth_cleared',
}

export interface McpAuthSseFrame {
  event?: string;
  data: unknown;
}

export interface McpAuthSseEvent {
  type: McpAuthSseEventType;
  errorCode?: string;
  tool?: string;
}

export interface McpAuthEventMeta {
  errorCode?: string;
  tool?: string;
}

export type DynamicAuthHeaderValidationResult =
  | { ok: true; value: string }
  | { ok: false; reason: string };

export type FreshAuthWaitResult =
  | { ok: true; token: string; expiresAt: number | null; version: number }
  | { ok: false; reason: 'timeout' | 'cleared' | 'aborted' };

interface PendingWaiter {
  resolve: (result: FreshAuthWaitResult) => void;
  timer: ReturnType<typeof setTimeout>;
}

const MaxMetaFieldLength = 128;

function byteLengthUtf8(value: string): number {
  if (typeof TextEncoder !== 'undefined') {
    return new TextEncoder().encode(value).length;
  }
  return value.length;
}

function sanitizeMetaField(raw: unknown): string | undefined {
  if (typeof raw !== 'string') {
    return undefined;
  }
  const trimmed = raw.trim();
  if (!trimmed) {
    return undefined;
  }
  return trimmed.slice(0, MaxMetaFieldLength);
}

/**
 * Validates the runtime `X-MCP-Authorization` header value held in RAM.
 */
export function validateDynamicAuthHeaderValue(
  raw: unknown,
): DynamicAuthHeaderValidationResult {
  if (typeof raw !== 'string') {
    return { ok: false, reason: 'non_string' };
  }
  const trimmed = raw.trim();
  if (!trimmed) {
    return { ok: false, reason: 'empty' };
  }
  if (byteLengthUtf8(trimmed) > MaxMcpAuthorizationHeaderBytes) {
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

/**
 * Parses an optional `expiresAt` unix-ms timestamp from `RAGFLOW_WIDGET_SET_AUTH`.
 */
export function parseAuthExpiresAt(raw: unknown): number | null {
  if (typeof raw !== 'number' || !Number.isFinite(raw) || raw <= 0) {
    return null;
  }
  return raw;
}

/**
 * Parses typed SSE control events (`mcp_auth_expired` / `mcp_auth_cleared`).
 * Extracts only allowlisted metadata (`error_code`, `tool`); never forwards tokens.
 */
export function parseMcpAuthSseEvent(
  frame: McpAuthSseFrame,
): McpAuthSseEvent | null {
  const payloadObj =
    frame.data && typeof frame.data === 'object'
      ? (frame.data as Record<string, unknown>)
      : undefined;
  const eventName =
    typeof frame.event === 'string' && frame.event.trim()
      ? frame.event.trim()
      : typeof payloadObj?.event === 'string'
        ? payloadObj.event.trim()
        : '';

  if (
    eventName !== McpAuthSseEventType.AuthExpired &&
    eventName !== McpAuthSseEventType.AuthCleared
  ) {
    return null;
  }

  const nestedData =
    payloadObj?.data && typeof payloadObj.data === 'object'
      ? (payloadObj.data as Record<string, unknown>)
      : payloadObj;

  return {
    type: eventName,
    errorCode: sanitizeMetaField(
      nestedData?.error_code ?? nestedData?.errorCode,
    ),
    tool: sanitizeMetaField(nestedData?.tool),
  };
}

export interface McpAuthRefreshCoordinator {
  getToken: () => string | null;
  getExpiresAt: () => number | null;
  getVersion: () => number;
  setToken: (token: string, expiresAt: number | null) => number;
  clearToken: () => void;
  waitForFreshAuth: (
    timeoutMs?: number,
    baselineVersion?: number,
  ) => Promise<FreshAuthWaitResult>;
  dispose: () => void;
}

/**
 * RAM-only coordinator tracking auth token versions, `expiresAt`, and reactive
 * refresh waiters without persisting credentials to any browser storage.
 */
export function createMcpAuthRefreshCoordinator(): McpAuthRefreshCoordinator {
  let currentToken: string | null = null;
  let expiresAt: number | null = null;
  let tokenVersion = 0;
  const waiters = new Set<PendingWaiter>();

  const settleAll = (result: FreshAuthWaitResult) => {
    for (const waiter of waiters) {
      clearTimeout(waiter.timer);
      waiter.resolve(result);
    }
    waiters.clear();
  };

  return {
    getToken: () => currentToken,
    getExpiresAt: () => expiresAt,
    getVersion: () => tokenVersion,

    setToken(token: string, nextExpiresAt: number | null): number {
      currentToken = token;
      expiresAt = nextExpiresAt;
      tokenVersion += 1;
      settleAll({
        ok: true,
        token,
        expiresAt: nextExpiresAt,
        version: tokenVersion,
      });
      return tokenVersion;
    },

    clearToken() {
      currentToken = null;
      expiresAt = null;
      settleAll({ ok: false, reason: 'cleared' });
    },

    waitForFreshAuth(
      timeoutMs = DefaultAuthRefreshTimeoutMs,
      baselineVersion?: number,
    ): Promise<FreshAuthWaitResult> {
      if (
        baselineVersion !== undefined &&
        tokenVersion > baselineVersion &&
        currentToken !== null
      ) {
        return Promise.resolve({
          ok: true,
          token: currentToken,
          expiresAt,
          version: tokenVersion,
        });
      }

      const effectiveTimeoutMs = Math.max(0, timeoutMs);
      return new Promise<FreshAuthWaitResult>((resolve) => {
        const waiter: PendingWaiter = {
          resolve,
          timer: setTimeout(() => {
            waiters.delete(waiter);
            resolve({ ok: false, reason: 'timeout' });
          }, effectiveTimeoutMs),
        };
        waiters.add(waiter);
      });
    },

    dispose() {
      currentToken = null;
      expiresAt = null;
      settleAll({ ok: false, reason: 'aborted' });
    },
  };
}

export interface SharedTurnAuthControllerDeps<TTurnPayload> {
  isEnabled: () => boolean;
  requestAuthRefresh: (
    meta: McpAuthEventMeta,
    timeoutMs: number,
  ) => Promise<FreshAuthWaitResult>;
  handleAuthCleared: (meta: McpAuthEventMeta) => void;
  abortCurrentStream: () => void;
  clearStreamState: (payload?: TTurnPayload) => void;
  replayTurn: (payload: TTurnPayload) => void | Promise<unknown>;
  timeoutMs?: number;
  backoffMs?: number;
  maxReplaysPerTurn?: number;
}

export interface SharedTurnAuthController<TTurnPayload> {
  beginTurn: (payload: TTurnPayload) => void;
  resetTurn: () => void;
  handleSseEvent: (frame: McpAuthSseFrame) => boolean;
  dispose: () => void;
}

/**
 * Coordinates reactive MCP auth expiry and clear events for a single chat turn:
 * - `mcp_auth_expired`: notifies parent, waits up to 4s for `SET_AUTH`, aborts
 *   the stale stream, waits a 200ms backoff, and replays at most once per turn.
 * - `mcp_auth_cleared`: wipes RAM auth immediately and performs zero retries.
 */
export function createSharedTurnAuthController<TTurnPayload>(
  deps: SharedTurnAuthControllerDeps<TTurnPayload>,
): SharedTurnAuthController<TTurnPayload> {
  const timeoutMs = deps.timeoutMs ?? DefaultAuthRefreshTimeoutMs;
  const backoffMs = deps.backoffMs ?? DefaultAuthReplayBackoffMs;
  const maxReplaysPerTurn = deps.maxReplaysPerTurn ?? MaxAuthReplaysPerTurn;

  let turnId = 0;
  let replaysUsed = 0;
  let refreshInFlight = false;
  let activePayload: TTurnPayload | null = null;
  let backoffTimer: ReturnType<typeof setTimeout> | null = null;
  let disposed = false;

  const cancelBackoff = () => {
    if (backoffTimer !== null) {
      clearTimeout(backoffTimer);
      backoffTimer = null;
    }
  };

  return {
    beginTurn(payload: TTurnPayload) {
      if (disposed) {
        return;
      }
      cancelBackoff();
      turnId += 1;
      replaysUsed = 0;
      refreshInFlight = false;
      activePayload = payload;
    },

    resetTurn() {
      cancelBackoff();
      turnId += 1;
      replaysUsed = 0;
      refreshInFlight = false;
      activePayload = null;
    },

    handleSseEvent(frame: McpAuthSseFrame): boolean {
      const parsed = parseMcpAuthSseEvent(frame);
      if (!parsed) {
        return false;
      }
      if (disposed || !deps.isEnabled()) {
        return true;
      }

      if (parsed.type === McpAuthSseEventType.AuthCleared) {
        cancelBackoff();
        turnId += 1;
        refreshInFlight = false;
        activePayload = null;
        deps.handleAuthCleared({
          errorCode: parsed.errorCode,
          tool: parsed.tool,
        });
        return true;
      }

      if (
        refreshInFlight ||
        replaysUsed >= maxReplaysPerTurn ||
        activePayload === null
      ) {
        return true;
      }

      const expectedTurnId = turnId;
      const payloadToReplay = activePayload;
      refreshInFlight = true;

      void deps
        .requestAuthRefresh(
          { errorCode: parsed.errorCode, tool: parsed.tool },
          timeoutMs,
        )
        .then((result) => {
          if (disposed || turnId !== expectedTurnId) {
            return;
          }
          refreshInFlight = false;
          if (!result.ok) {
            return;
          }
          replaysUsed += 1;
          deps.abortCurrentStream();
          cancelBackoff();
          backoffTimer = setTimeout(() => {
            backoffTimer = null;
            if (disposed || turnId !== expectedTurnId) {
              return;
            }
            deps.clearStreamState(payloadToReplay);
            void deps.replayTurn(payloadToReplay);
          }, backoffMs);
        });

      return true;
    },

    dispose() {
      disposed = true;
      cancelBackoff();
      turnId += 1;
      refreshInFlight = false;
      activePayload = null;
    },
  };
}

/**
 * Convenience wrapper backed by a React ref so thin hooks can wire
 * `createSharedTurnAuthController` without recreating the controller on re-render.
 */
export function createRefBackedSharedTurnAuthController<TTurnPayload>(depsRef: {
  current: SharedTurnAuthControllerDeps<TTurnPayload> | null;
}): SharedTurnAuthController<TTurnPayload> {
  return createSharedTurnAuthController<TTurnPayload>({
    isEnabled: () => Boolean(depsRef.current?.isEnabled()),
    requestAuthRefresh: (meta, timeoutMs) =>
      depsRef.current
        ? depsRef.current.requestAuthRefresh(meta, timeoutMs)
        : Promise.resolve({ ok: false, reason: 'aborted' }),
    handleAuthCleared: (meta) => depsRef.current?.handleAuthCleared(meta),
    abortCurrentStream: () => depsRef.current?.abortCurrentStream(),
    clearStreamState: (payload) => depsRef.current?.clearStreamState(payload),
    replayTurn: (payload) => depsRef.current?.replayTurn(payload),
  });
}

/**
 * Drops a trailing aborted assistant message before replaying a turn so the UI
 * does not render duplicate assistant bubbles while preserving the user's prompt.
 */
export function dropAbortedAssistantTail<
  T extends { role?: string; id?: string },
>(messages: T[]): T[] {
  if (messages.length === 0) {
    return messages;
  }
  const last = messages[messages.length - 1];
  if (last?.role === 'assistant' && last?.id !== 'prologue') {
    return messages.slice(0, -1);
  }
  return messages;
}

/**
 * Drops a trailing aborted assistant bubble and the single trailing user bubble
 * added by `useSendAgentMessage.sendFormMessage` before replaying a form turn,
 * preventing duplicate user bubbles while keeping prior history intact.
 */
export function dropAbortedFormTurnTail<
  T extends { role?: string; id?: string },
>(messages: T[]): T[] {
  const withoutAssistant = dropAbortedAssistantTail(messages);
  if (withoutAssistant.length === 0) {
    return withoutAssistant;
  }
  const last = withoutAssistant[withoutAssistant.length - 1];
  if (last?.role === 'user') {
    return withoutAssistant.slice(0, -1);
  }
  return withoutAssistant;
}

export interface SharedTurnRuntimeBinding<TTurnPayload, TFormBody = any> {
  enabled: boolean;
  requestAuthRefresh: (
    meta: McpAuthEventMeta,
    timeoutMs: number,
  ) => Promise<FreshAuthWaitResult>;
  handleSseAuthCleared: (meta: McpAuthEventMeta) => void;
  stopOutputMessage: () => void;
  clearAnswerListImmediately: () => void;
  setDerivedMessages: (updater: (prev: any[]) => any[]) => void;
  sendMessage: (payload: TTurnPayload) => void | Promise<unknown>;
  sendFormMessage?: (body: TFormBody) => void | Promise<unknown>;
}

type SharedTurnEntry<TTurnPayload, TFormBody> =
  | { kind: 'message'; payload: TTurnPayload }
  | { kind: 'form'; body: TFormBody };

/**
 * React hook adapter wrapping `createSharedTurnAuthController` so thin hooks
 * stay under the RFX-1 spine line budget while keeping full reactive replay logic in `web/src/ext/`.
 */
export function useSharedTurnAuthReplay<TTurnPayload, TFormBody = any>() {
  const depsHolderRef = useRef<{
    current: SharedTurnAuthControllerDeps<
      SharedTurnEntry<TTurnPayload, TFormBody>
    > | null;
  }>({ current: null });
  const runtimeRef = useRef<SharedTurnRuntimeBinding<
    TTurnPayload,
    TFormBody
  > | null>(null);
  const controllerRef = useRef<SharedTurnAuthController<
    SharedTurnEntry<TTurnPayload, TFormBody>
  > | null>(null);
  const getController = useCallback(() => {
    if (!controllerRef.current) {
      controllerRef.current = createRefBackedSharedTurnAuthController(
        depsHolderRef.current,
      );
    }
    return controllerRef.current;
  }, []);

  useEffect(() => {
    return () => {
      controllerRef.current?.dispose();
    };
  }, []);

  const bindRuntime = useCallback(
    (runtime: SharedTurnRuntimeBinding<TTurnPayload, TFormBody>) => {
      runtimeRef.current = runtime;
      depsHolderRef.current.current = {
        isEnabled: () => runtime.enabled,
        requestAuthRefresh: runtime.requestAuthRefresh,
        handleAuthCleared: runtime.handleSseAuthCleared,
        abortCurrentStream: runtime.stopOutputMessage,
        clearStreamState: (entry) => {
          runtime.clearAnswerListImmediately();
          runtime.setDerivedMessages(
            entry?.kind === 'form'
              ? dropAbortedFormTurnTail
              : dropAbortedAssistantTail,
          );
        },
        replayTurn: (entry) =>
          entry.kind === 'form'
            ? runtime.sendFormMessage?.(entry.body)
            : runtime.sendMessage(entry.payload),
      };
    },
    [],
  );

  const beginTurn = useCallback(
    (payload: TTurnPayload) => {
      getController().beginTurn({ kind: 'message', payload });
    },
    [getController],
  );

  const sendFormMessage = useCallback(
    (body: TFormBody) => {
      getController().beginTurn({ kind: 'form', body });
      return runtimeRef.current?.sendFormMessage?.(body);
    },
    [getController],
  );

  const resetTurn = useCallback(() => {
    controllerRef.current?.resetTurn();
  }, []);

  const handleSseEvent = useCallback(
    (frame: McpAuthSseFrame) => getController().handleSseEvent(frame),
    [getController],
  );

  return useMemo(
    () => ({
      bindRuntime,
      beginTurn,
      resetTurn,
      handleSseEvent,
      sendFormMessage,
    }),
    [bindRuntime, beginTurn, resetTurn, handleSseEvent, sendFormMessage],
  );
}
