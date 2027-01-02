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
import { useWidgetV2HostBridge } from '@/ext/widget-v2/hooks/use-widget-v2-host-bridge';
import {
  DraftConfirmStatus,
  WidgetV2HostEventType,
} from '@/ext/widget-v2/types';
import { act, renderHook } from '@testing-library/react';

describe('useWidgetV2HostBridge (PA 2 origin pinning + Host Context + Draft Confirm)', () => {
  const allowedOrigin = 'https://mulberrylane.sandbox.demego.vn';
  const evilOrigin = 'https://evil.example.com';
  const allowlist = ['https://*.sandbox.demego.vn'];

  let postMessageMock: jest.Mock;
  let fakeParent: Window;
  let originalParentDescriptor: PropertyDescriptor | undefined;

  beforeEach(() => {
    postMessageMock = jest.fn();
    fakeParent = { postMessage: postMessageMock } as unknown as Window;
    originalParentDescriptor = Object.getOwnPropertyDescriptor(
      window,
      'parent',
    );
    Object.defineProperty(window, 'parent', {
      configurable: true,
      value: fakeParent,
    });
  });

  afterEach(() => {
    if (originalParentDescriptor) {
      Object.defineProperty(window, 'parent', originalParentDescriptor);
    }
  });

  function sendParentEvent(
    data: Record<string, unknown>,
    origin = allowedOrigin,
    source: MessageEventSource | null = fakeParent,
  ) {
    window.dispatchEvent(new MessageEvent('message', { data, origin, source }));
  }

  it('buffers early DEMEPRO_WIDGET_HOST_CONTEXT before configLoaded and rejects evil origin', () => {
    const { result, rerender } = renderHook(
      ({ configLoaded }: { configLoaded: boolean }) =>
        useWidgetV2HostBridge({
          enabled: true,
          allowedParentOrigins: allowlist,
          configLoaded,
        }),
      { initialProps: { configLoaded: false } },
    );

    // Early frame arrives before /inputs returns.
    act(() => {
      sendParentEvent({
        type: WidgetV2HostEventType.HostContext,
        pathname: '/billing/receipts?secret=abc',
        moduleKey: 'billing',
        pageTitle: 'Phiếu thu dịch vụ',
      });
    });
    expect(result.current.hostContext).toBeNull();

    // Config finishes loading -> buffered frame flushed & sanitized.
    rerender({ configLoaded: true });
    expect(result.current.hostContext).toEqual({
      pathname: '/billing/receipts',
      moduleKey: 'billing',
      pageTitle: 'Phiếu thu dịch vụ',
    });

    // Evil origin or wrong source MUST be ignored.
    act(() => {
      sendParentEvent(
        {
          type: WidgetV2HostEventType.HostContext,
          pathname: '/hacked',
          moduleKey: 'hack',
          pageTitle: 'Evil',
        },
        evilOrigin,
      );
      sendParentEvent(
        {
          type: WidgetV2HostEventType.HostContext,
          pathname: '/spoofed',
          moduleKey: 'spoof',
          pageTitle: 'Spoof',
        },
        allowedOrigin,
        window,
      );
    });
    expect(result.current.hostContext?.pathname).toBe('/billing/receipts');
  });

  it('sends CONFIRM_DRAFT only to verified exact origin (never *) and settles CONFIRM_DRAFT_RESULT', () => {
    const onParentClearAuth = jest.fn();
    const { result } = renderHook(() =>
      useWidgetV2HostBridge({
        enabled: true,
        allowedParentOrigins: allowlist,
        configLoaded: true,
        onParentClearAuth,
      }),
    );

    // Before parent origin is verified, CONFIRM_DRAFT must fail closed.
    act(() => {
      result.current.requestDraftConfirm('drf_unverified', 'MULBERRYLANE');
    });
    expect(postMessageMock).not.toHaveBeenCalled();
    expect(result.current.draftStates.drf_unverified.status).toBe(
      DraftConfirmStatus.Error,
    );
    expect(result.current.draftStates.drf_unverified.errorCode).toBe(
      'ORIGIN_NOT_VERIFIED',
    );

    // Parent authenticates via SET_AUTH -> verified origin captured.
    act(() => {
      sendParentEvent({
        type: WidgetAuthEventType.SetAuth,
        authorization: 'Bearer sample-runtime-jwt',
      });
    });

    act(() => {
      result.current.requestDraftConfirm('drf_123', 'MULBERRYLANE');
    });
    expect(postMessageMock).toHaveBeenCalledTimes(1);
    const [payload, targetOrigin] = postMessageMock.mock.calls[0];
    expect(targetOrigin).toBe(allowedOrigin);
    expect(payload).toMatchObject({
      type: WidgetV2HostEventType.ConfirmDraft,
      draftId: 'drf_123',
      regcode: 'MULBERRYLANE',
    });
    expect(typeof payload.requestId).toBe('string');

    // Parent responds ok: true -> state transitions to confirmed.
    act(() => {
      sendParentEvent({
        type: WidgetV2HostEventType.ConfirmDraftResult,
        requestId: payload.requestId,
        draftId: 'drf_123',
        ok: true,
        status: 200,
        message: 'Đã thực thi bản nháp',
      });
    });
    expect(result.current.draftStates.drf_123.status).toBe(
      DraftConfirmStatus.Confirmed,
    );

    // Declined result maps to Declined status.
    act(() => {
      result.current.requestDraftConfirm('drf_456', 'MULBERRYLANE');
    });
    const req2 = postMessageMock.mock.calls[1][0].requestId;
    act(() => {
      sendParentEvent({
        type: WidgetV2HostEventType.ConfirmDraftResult,
        requestId: req2,
        draftId: 'drf_456',
        ok: false,
        status: 403,
        errorCode: 'USER_DECLINED',
      });
    });
    expect(result.current.draftStates.drf_456.status).toBe(
      DraftConfirmStatus.Declined,
    );

    // CLEAR_AUTH wipes hostContext & draft states and invokes callback.
    act(() => {
      sendParentEvent({
        type: WidgetV2HostEventType.HostContext,
        pathname: '/tickets',
        moduleKey: 'tickets',
        pageTitle: 'Yêu cầu cư dân',
      });
      sendParentEvent({ type: WidgetAuthEventType.ClearAuth });
    });
    expect(onParentClearAuth).toHaveBeenCalledTimes(1);
    expect(result.current.hostContext).toBeNull();
    expect(result.current.draftStates).toEqual({});
  });
});
