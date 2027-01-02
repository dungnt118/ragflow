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

import { WidgetAuthEventType } from '@/ext/mcp-auth-bridge';
import {
  extractNormalizedOrigin,
  isAllowedParentOrigin,
  resolveSafeParentOrigin,
} from '@/ext/origin-matcher';
import { useCallback, useEffect, useRef, useState } from 'react';
import {
  DraftConfirmStatus,
  WidgetV2HostEventType,
  type DraftConfirmResponsePayload,
  type DraftConfirmState,
  type HostPageContext,
} from '../types';
import { DraftIdPattern } from '../utils/draft-parser';
import { sanitizeHostPageContext } from '../utils/host-context';

export const DraftConfirmTimeoutMs = 120_000;

interface PendingHostContextFrame {
  origin: string;
  payload: unknown;
}

export interface UseWidgetV2HostBridgeOptions {
  enabled: boolean;
  allowedParentOrigins?: string[] | null;
  configLoaded: boolean;
  onParentClearAuth?: () => void;
}

const ErrorMessageByCode: Record<string, string> = {
  USER_DECLINED: 'Bạn đã từ chối xác nhận bản nháp này.',
  CHAT_PANEL_CLOSED: 'Vui lòng mở khung trợ lý trên CMS để xác nhận bản nháp.',
  UNAUTHENTICATED: 'Phiên đăng nhập CMS đã hết hạn. Vui lòng đăng nhập lại.',
  TENANT_MISMATCH: 'Mã dự án của bản nháp không khớp với dự án đang mở.',
  AI_CANNOT_CONFIRM_DRAFT:
    'Chỉ người dùng thật mới có thể xác nhận bản nháp trên CMS.',
  ROOT_NOT_ALLOWED_ON_USER_MCP:
    'Tài khoản quản trị cấp cao không được phép xác nhận bản nháp User-MCP.',
  STAFF_IDENTITY_REQUIRED:
    'Chỉ nhân sự BQL mới có quyền xác nhận bản nháp này.',
  NETWORK_ERROR: 'Không thể kết nối tới hệ thống CMS. Vui lòng thử lại.',
};

function mapDraftErrorMessage(payload: DraftConfirmResponsePayload): string {
  const code = payload.errorCode?.trim();
  if (code && ErrorMessageByCode[code]) {
    return ErrorMessageByCode[code];
  }
  if (typeof payload.message === 'string' && payload.message.trim()) {
    return payload.message.trim();
  }
  if (payload.status === 401) {
    return ErrorMessageByCode.UNAUTHENTICATED;
  }
  if (payload.status === 403) {
    return 'Bạn không có quyền xác nhận bản nháp này.';
  }
  if (payload.status === 409) {
    return 'Bản nháp không thể xác nhận ở trạng thái hiện tại.';
  }
  return 'Xác nhận bản nháp không thành công. Vui lòng thử lại.';
}

function generateRequestId(): string {
  if (
    typeof crypto !== 'undefined' &&
    typeof crypto.randomUUID === 'function'
  ) {
    return crypto.randomUUID();
  }
  return `draft-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
}

/**
 * Coordinates Widget v2 host events (`DEMEPRO_WIDGET_HOST_CONTEXT`,
 * `RAGFLOW_WIDGET_CONFIRM_DRAFT`, `RAGFLOW_WIDGET_CONFIRM_DRAFT_RESULT`)
 * while strictly enforcing parent origin pinning and RAM-only storage.
 */
export function useWidgetV2HostBridge({
  enabled,
  allowedParentOrigins,
  configLoaded,
  onParentClearAuth,
}: UseWidgetV2HostBridgeOptions) {
  const [hostContext, setHostContext] = useState<HostPageContext | null>(null);
  const [hostContextEnabled, setHostContextEnabled] = useState(true);
  const [draftStates, setDraftStates] = useState<
    Record<string, DraftConfirmState>
  >({});

  const verifiedParentOriginRef = useRef<string | null>(null);
  const pendingContextRef = useRef<PendingHostContextFrame | null>(null);
  const requestToDraftRef = useRef<Map<string, string>>(new Map());
  const timeoutRefs = useRef<Map<string, ReturnType<typeof setTimeout>>>(
    new Map(),
  );

  const enabledRef = useRef(enabled);
  const configLoadedRef = useRef(configLoaded);
  const allowedOriginsRef = useRef(allowedParentOrigins);
  const onParentClearAuthRef = useRef(onParentClearAuth);

  enabledRef.current = enabled;
  configLoadedRef.current = configLoaded;
  allowedOriginsRef.current = allowedParentOrigins;
  onParentClearAuthRef.current = onParentClearAuth;

  const clearDraftTimers = useCallback(() => {
    for (const timer of timeoutRefs.current.values()) {
      clearTimeout(timer);
    }
    timeoutRefs.current.clear();
    requestToDraftRef.current.clear();
  }, []);

  const resetDraftStates = useCallback(() => {
    clearDraftTimers();
    setDraftStates({});
  }, [clearDraftTimers]);

  const applyHostContextFrame = useCallback(
    (origin: string, payload: unknown) => {
      if (!isAllowedParentOrigin(origin, allowedOriginsRef.current)) {
        return;
      }
      const normalized = extractNormalizedOrigin(origin);
      if (normalized.ok) {
        verifiedParentOriginRef.current = normalized.value;
      }
      const sanitized = sanitizeHostPageContext(payload);
      if (!sanitized) {
        setHostContext(null);
        return;
      }
      setHostContext(sanitized);
      setHostContextEnabled(true);
    },
    [],
  );

  useEffect(() => {
    return () => {
      clearDraftTimers();
    };
  }, [clearDraftTimers]);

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

      const data = event.data;
      if (!data || typeof data !== 'object') {
        return;
      }
      const record = data as Record<string, unknown>;
      const msgType = record.type;
      if (typeof msgType !== 'string') {
        return;
      }

      // Capture verified parent origin when an allowed parent sends SET_AUTH.
      if (msgType === WidgetAuthEventType.SetAuth) {
        if (isAllowedParentOrigin(event.origin, allowedOriginsRef.current)) {
          const normalized = extractNormalizedOrigin(event.origin);
          if (normalized.ok) {
            verifiedParentOriginRef.current = normalized.value;
          }
        }
        return;
      }

      if (msgType === WidgetAuthEventType.ClearAuth) {
        if (!isAllowedParentOrigin(event.origin, allowedOriginsRef.current)) {
          return;
        }
        pendingContextRef.current = null;
        setHostContext(null);
        clearDraftTimers();
        setDraftStates({});
        onParentClearAuthRef.current?.();
        return;
      }

      if (msgType === WidgetV2HostEventType.HostContext) {
        if (!configLoadedRef.current) {
          pendingContextRef.current = { origin: event.origin, payload: record };
          return;
        }
        if (!enabledRef.current) {
          return;
        }
        applyHostContextFrame(event.origin, record);
        return;
      }

      if (msgType === WidgetV2HostEventType.ConfirmDraftResult) {
        if (!isAllowedParentOrigin(event.origin, allowedOriginsRef.current)) {
          return;
        }
        const normalized = extractNormalizedOrigin(event.origin);
        if (normalized.ok) {
          verifiedParentOriginRef.current = normalized.value;
        }

        const result = record as unknown as DraftConfirmResponsePayload;
        const reqId =
          typeof result.requestId === 'string' ? result.requestId.trim() : '';
        const draftIdFromPayload =
          typeof result.draftId === 'string' ? result.draftId.trim() : '';
        const targetDraftId =
          (reqId ? requestToDraftRef.current.get(reqId) : undefined) ||
          draftIdFromPayload;

        if (!targetDraftId) {
          return;
        }

        if (reqId) {
          requestToDraftRef.current.delete(reqId);
        }
        const timer = timeoutRefs.current.get(targetDraftId);
        if (timer) {
          clearTimeout(timer);
          timeoutRefs.current.delete(targetDraftId);
        }

        if (result.ok === true) {
          setDraftStates((prev) => ({
            ...prev,
            [targetDraftId]: {
              status: DraftConfirmStatus.Confirmed,
              requestId: reqId || undefined,
              message:
                typeof result.message === 'string' && result.message.trim()
                  ? result.message.trim()
                  : 'Đã xác nhận bản nháp thành công.',
              httpStatus: result.status,
            },
          }));
          return;
        }

        const errorCode =
          typeof result.errorCode === 'string'
            ? result.errorCode.trim()
            : undefined;
        const nextStatus =
          errorCode === 'USER_DECLINED'
            ? DraftConfirmStatus.Declined
            : DraftConfirmStatus.Error;

        setDraftStates((prev) => ({
          ...prev,
          [targetDraftId]: {
            status: nextStatus,
            requestId: reqId || undefined,
            errorCode,
            httpStatus: result.status,
            message: mapDraftErrorMessage(result),
          },
        }));
      }
    };

    window.addEventListener('message', handleMessage);
    return () => {
      window.removeEventListener('message', handleMessage);
    };
  }, [applyHostContextFrame, clearDraftTimers]);

  // Flush any buffered Host Context frame once config finishes loading.
  useEffect(() => {
    if (!configLoaded) {
      return;
    }
    if (!enabled) {
      pendingContextRef.current = null;
      return;
    }
    if (pendingContextRef.current) {
      const pending = pendingContextRef.current;
      pendingContextRef.current = null;
      applyHostContextFrame(pending.origin, pending.payload);
    }
  }, [applyHostContextFrame, configLoaded, enabled]);

  const requestDraftConfirm = useCallback(
    (draftId: string, regcode?: string) => {
      const trimmedId = draftId.trim();
      if (!DraftIdPattern.test(trimmedId)) {
        setDraftStates((prev) => ({
          ...prev,
          [trimmedId || 'invalid']: {
            status: DraftConfirmStatus.Error,
            errorCode: 'INVALID_DRAFT_ID',
            message: 'Mã bản nháp không hợp lệ.',
          },
        }));
        return;
      }

      if (
        typeof window === 'undefined' ||
        !window.parent ||
        window.parent === window
      ) {
        setDraftStates((prev) => ({
          ...prev,
          [trimmedId]: {
            status: DraftConfirmStatus.Error,
            errorCode: 'NOT_EMBEDDED',
            message:
              'Vui lòng mở trợ lý trong cổng CMS để xác nhận bản nháp này.',
          },
        }));
        return;
      }

      const targetOrigin = resolveSafeParentOrigin({
        allowedOrigins: allowedOriginsRef.current,
        lastVerifiedOrigin: verifiedParentOriginRef.current,
        referrer: typeof document !== 'undefined' ? document.referrer : '',
      });

      // Fail closed: never broadcast CONFIRM_DRAFT to '*' when an origin allowlist is active.
      if (!targetOrigin) {
        setDraftStates((prev) => ({
          ...prev,
          [trimmedId]: {
            status: DraftConfirmStatus.Error,
            errorCode: 'ORIGIN_NOT_VERIFIED',
            message:
              'Không thể xác minh nguồn trang CMS. Vui lòng tải lại khung trợ lý.',
          },
        }));
        return;
      }

      const existingTimer = timeoutRefs.current.get(trimmedId);
      if (existingTimer) {
        clearTimeout(existingTimer);
      }

      const requestId = generateRequestId();
      requestToDraftRef.current.set(requestId, trimmedId);

      setDraftStates((prev) => ({
        ...prev,
        [trimmedId]: {
          status: DraftConfirmStatus.Confirming,
          requestId,
          message: 'Đang chờ bạn xác nhận trên hộp thoại CMS...',
        },
      }));

      const timer = setTimeout(() => {
        timeoutRefs.current.delete(trimmedId);
        requestToDraftRef.current.delete(requestId);
        setDraftStates((prev) => {
          const current = prev[trimmedId];
          if (
            !current ||
            current.status !== DraftConfirmStatus.Confirming ||
            current.requestId !== requestId
          ) {
            return prev;
          }
          return {
            ...prev,
            [trimmedId]: {
              status: DraftConfirmStatus.Error,
              errorCode: 'TIMEOUT',
              message: 'Hết thời gian chờ xác nhận từ CMS. Vui lòng thử lại.',
            },
          };
        });
      }, DraftConfirmTimeoutMs);

      timeoutRefs.current.set(trimmedId, timer);

      try {
        window.parent.postMessage(
          {
            type: WidgetV2HostEventType.ConfirmDraft,
            requestId,
            draftId: trimmedId,
            ...(regcode?.trim() ? { regcode: regcode.trim() } : {}),
          },
          targetOrigin,
        );
      } catch {
        clearTimeout(timer);
        timeoutRefs.current.delete(trimmedId);
        requestToDraftRef.current.delete(requestId);
        setDraftStates((prev) => ({
          ...prev,
          [trimmedId]: {
            status: DraftConfirmStatus.Error,
            errorCode: 'POST_MESSAGE_FAILED',
            message: 'Không thể gửi yêu cầu xác nhận tới trang CMS.',
          },
        }));
      }
    },
    [],
  );

  const toggleHostContext = useCallback(() => {
    setHostContextEnabled((prev) => !prev);
  }, []);

  const dismissHostContext = useCallback(() => {
    setHostContext(null);
  }, []);

  return {
    hostContext,
    hostContextEnabled,
    toggleHostContext,
    dismissHostContext,
    draftStates,
    requestDraftConfirm,
    resetDraftStates,
  };
}
