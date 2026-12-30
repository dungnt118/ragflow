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
  ReadableStream as NodeReadableStream,
  TextDecoderStream as NodeTextDecoderStream,
} from 'node:stream/web';
import { act, renderHook } from '@testing-library/react';
import {
  DefaultAuthReplayBackoffMs,
  DefaultAuthRefreshTimeoutMs,
  WidgetAuthEventType,
} from '@/ext/mcp-auth-bridge';
import { MessageType } from '@/constants/chat';
import { BeginQueryType } from '@/pages/agent/constant';
import { useSendNextSharedMessage } from '@/pages/agent/hooks/use-send-shared-message';

// External boundaries ONLY — DO NOT mock useSendMessageBySSE, useSendAgentMessage,
// useDynamicMcpAuthBridge, useSharedTurnAuthReplay, or useSelectDerivedMessages.
jest.mock('react-router', () => ({
  useParams: () => ({ id: 'agent-int-1' }),
  useSearchParams: () => [
    new URLSearchParams('from=agent&shared_id=agent-int-1&release=true'),
    jest.fn(),
  ],
}));

jest.mock('@/hooks/use-agent-request', () => ({
  useFetchExternalAgentInputs: () => ({
    loading: false,
    data: {
      title: 'QLTN Integration Agent',
      mode: 'conversational',
      inputs: {},
      prologue: '',
      widget_auth_config: {
        dynamic_mcp_auth_enabled: true,
        allowed_parent_origins: ['https://*.qltn.vn'],
      },
    },
  }),
}));

jest.mock('@/components/ui/message', () => ({
  __esModule: true,
  default: { error: jest.fn(), warning: jest.fn() },
}));

jest.mock('@/locales/config', () => ({
  __esModule: true,
  default: {
    t: (_key: string, opts?: { defaultValue?: string }) =>
      opts?.defaultValue ?? '',
  },
}));

jest.mock('@/utils/authorization-util', () => ({
  getAuthorization: () => 'Bearer test-session',
}));

jest.mock('@/pages/agent/hooks/use-get-begin-query', () => ({
  useSelectBeginNodeDataInputs: () => [],
  useIsTaskMode: () => false,
}));

jest.mock('@/pages/agent/store', () => ({
  __esModule: true,
  default: (selector: (s: { getNode: () => undefined }) => unknown) =>
    selector({ getNode: () => undefined }),
}));

jest.mock('@/pages/agent/form/begin-form/use-watch-change', () => ({
  transferInputsArrayToObject: () => ({}),
}));

jest.mock('@/pages/agent/utils/chat', () => ({
  shouldSplitMessage: () => false,
}));

jest.mock('@/pages/agent/utils', () => ({
  receiveMessageError: () => false,
}));

function buildSseResponse(chunks: string[]) {
  const encoder = new TextEncoder();
  const stream = new (global as any).ReadableStream({
    start(controller: ReadableStreamDefaultController<Uint8Array>) {
      for (const chunk of chunks) {
        controller.enqueue(encoder.encode(chunk));
      }
      controller.close();
    },
  });
  return {
    ok: true,
    status: 200,
    statusText: 'OK',
    body: stream,
    clone: () => ({
      json: () => Promise.reject(new Error('not json')),
    }),
  };
}

function buildPendingSseResponse(firstChunk: string) {
  const encoder = new TextEncoder();
  let streamController: ReadableStreamDefaultController<Uint8Array> | null =
    null;
  const stream = new (global as any).ReadableStream({
    start(controller: ReadableStreamDefaultController<Uint8Array>) {
      streamController = controller;
      controller.enqueue(encoder.encode(firstChunk));
    },
  });
  return {
    response: {
      ok: true,
      status: 200,
      statusText: 'OK',
      body: stream,
      clone: () => ({
        json: () => Promise.reject(new Error('not json')),
      }),
    },
    close() {
      try {
        streamController?.close();
      } catch {
        // Already aborted by reactive replay.
      }
    },
  };
}

async function flushMicrotasks(turns = 6) {
  for (let i = 0; i < turns; i += 1) {
    await Promise.resolve();
  }
}

describe('[AI-RETRO-1B-02] useSendNextSharedMessage full-chain reactive auth integration', () => {
  const parentOrigin = 'https://toa-nha-25.qltn.vn';
  let parentPostMessage: jest.Mock;
  let fakeParent: Window;
  let originalParentDescriptor: PropertyDescriptor | undefined;
  let originalFetch: typeof fetch;
  let originalTextDecoderStream: unknown;
  let originalReadableStream: unknown;

  beforeEach(() => {
    jest.useFakeTimers();
    parentPostMessage = jest.fn();
    fakeParent = { postMessage: parentPostMessage } as unknown as Window;
    originalParentDescriptor = Object.getOwnPropertyDescriptor(
      window,
      'parent',
    );
    Object.defineProperty(window, 'parent', {
      configurable: true,
      value: fakeParent,
    });

    originalFetch = global.fetch;
    originalTextDecoderStream = (global as any).TextDecoderStream;
    originalReadableStream = (global as any).ReadableStream;
    if (typeof (global as any).TextDecoderStream === 'undefined') {
      (global as any).TextDecoderStream = NodeTextDecoderStream;
    }
    if (typeof (global as any).ReadableStream === 'undefined') {
      (global as any).ReadableStream = NodeReadableStream;
    }
  });

  afterEach(() => {
    jest.useRealTimers();
    global.fetch = originalFetch;
    (global as any).TextDecoderStream = originalTextDecoderStream;
    (global as any).ReadableStream = originalReadableStream;
    if (originalParentDescriptor) {
      Object.defineProperty(window, 'parent', originalParentDescriptor);
    }
  });

  function dispatchParentMessage(data: Record<string, unknown>) {
    window.dispatchEvent(
      new MessageEvent('message', {
        data,
        origin: parentOrigin,
        source: fakeParent,
      }),
    );
  }

  function mountHook() {
    const addEventList = jest.fn();
    const onClearAuth = jest.fn();
    const hook = renderHook(() =>
      useSendNextSharedMessage(addEventList, onClearAuth),
    );
    // Authenticate parent origin via initial SET_AUTH.
    act(() => {
      dispatchParentMessage({
        type: WidgetAuthEventType.SetAuth,
        authorization: 'Bearer initial-expired-jwt',
        expiresAt: Date.now() + 60_000,
      });
    });
    parentPostMessage.mockClear();
    return { ...hook, addEventList, onClearAuth };
  }

  it('replays handlePressEnter chat turn exactly once with fresh X-MCP-Authorization header', async () => {
    const fetchCalls: Array<{ headers: Record<string, string>; body: any }> =
      [];
    const pending1 = buildPendingSseResponse(
      'event: mcp_auth_expired\ndata: {"error_code":"TOKEN_EXPIRED","tool":"qltn_debt"}\n\n',
    );
    const pending2 = buildPendingSseResponse(
      [
        'event: mcp_auth_expired\ndata: {"error_code":"TOKEN_EXPIRED","tool":"qltn_debt"}\n\n',
        'data: {"event":"message","message_id":"m-replay","session_id":"s-1","data":{"content":"OK after refresh"}}\n\n',
      ].join(''),
    );

    global.fetch = jest.fn(async (_url: any, init: any) => {
      fetchCalls.push({
        headers: init?.headers || {},
        body: JSON.parse(init?.body || '{}'),
      });
      return fetchCalls.length === 1 ? pending1.response : pending2.response;
    }) as unknown as typeof fetch;

    const { result } = mountHook();

    act(() => {
      result.current.handleInputChange({
        target: { value: 'Tra cuu cong no thang 12' },
      } as any);
    });

    await act(async () => {
      result.current.handlePressEnter();
      await flushMicrotasks();
    });

    expect(fetchCalls).toHaveLength(1);
    expect(fetchCalls[0].headers['X-MCP-Authorization']).toBe(
      'Bearer initial-expired-jwt',
    );
    expect(fetchCalls[0].body.query).toBe('Tra cuu cong no thang 12');

    // Hook must notify verified parent origin (never wildcard).
    expect(parentPostMessage).toHaveBeenCalledWith(
      expect.objectContaining({
        type: WidgetAuthEventType.AuthExpired,
        errorCode: 'TOKEN_EXPIRED',
        tool: 'qltn_debt',
      }),
      parentOrigin,
    );

    // Parent returns refreshed JWT within 4s window.
    await act(async () => {
      dispatchParentMessage({
        type: WidgetAuthEventType.SetAuth,
        authorization: 'Bearer fresh-renewed-jwt',
        expiresAt: Date.now() + 300_000,
      });
      await flushMicrotasks();
      jest.advanceTimersByTime(DefaultAuthReplayBackoffMs);
      await flushMicrotasks();
    });

    pending1.close();
    pending2.close();

    // Exactly ONE replay per turn even though replay stream emitted mcp_auth_expired again.
    expect(fetchCalls).toHaveLength(2);
    expect(fetchCalls[1].headers['X-MCP-Authorization']).toBe(
      'Bearer fresh-renewed-jwt',
    );
    expect(fetchCalls[1].body.query).toBe('Tra cuu cong no thang 12');
  });

  it('replays sendFormMessage with form body (not prior chat message) and avoids duplicate user bubbles', async () => {
    const fetchCalls: Array<{ headers: Record<string, string>; body: any }> =
      [];
    global.fetch = jest.fn(async (_url: any, init: any) => {
      const body = JSON.parse(init?.body || '{}');
      fetchCalls.push({ headers: init?.headers || {}, body });
      if (fetchCalls.length === 1) {
        return buildSseResponse([
          'data: {"event":"message","message_id":"m-chat1","session_id":"s-form","data":{"content":"Vui long nhap ma can ho"}}\n\n',
          'data: [DONE]\n\n',
        ]);
      }
      if (fetchCalls.length === 2) {
        return buildSseResponse([
          'event: mcp_auth_expired\ndata: {"error_code":"TOKEN_EXPIRED","tool":"qltn_debt"}\n\n',
          'data: {"event":"message","message_id":"m-form1","session_id":"s-form","data":{"content":"Tam tinh..."}}\n\n',
        ]);
      }
      return buildSseResponse([
        'data: {"event":"message","message_id":"m-form2","session_id":"s-form","data":{"content":"Da tra cuu P1205"}}\n\n',
        'data: [DONE]\n\n',
      ]);
    }) as unknown as typeof fetch;

    const { result } = mountHook();

    // 1) Prior chat turn.
    act(() => {
      result.current.handleInputChange({
        target: { value: 'Cau hoi dau tien' },
      } as any);
    });
    await act(async () => {
      result.current.handlePressEnter();
      await flushMicrotasks();
    });
    expect(fetchCalls).toHaveLength(1);

    // 2) Interactive UserInputs form submission encounters mcp_auth_expired.
    const formInputs = {
      apartment_code: {
        key: 'apartment_code',
        name: 'Ma can ho',
        value: 'P1205',
        type: BeginQueryType.Line,
        optional: false,
      },
    };
    await act(async () => {
      await result.current.sendFormMessage({ inputs: formInputs });
      await flushMicrotasks();
    });

    expect(fetchCalls).toHaveLength(2);
    expect(parentPostMessage).toHaveBeenCalledWith(
      expect.objectContaining({
        type: WidgetAuthEventType.AuthExpired,
        errorCode: 'TOKEN_EXPIRED',
        tool: 'qltn_debt',
      }),
      parentOrigin,
    );

    // 3) Parent refreshes JWT -> must replay FORM body (never "Cau hoi dau tien") without duplicate user bubble.
    await act(async () => {
      dispatchParentMessage({
        type: WidgetAuthEventType.SetAuth,
        authorization: 'Bearer fresh-form-jwt',
        expiresAt: Date.now() + 300_000,
      });
      await flushMicrotasks();
      jest.advanceTimersByTime(DefaultAuthReplayBackoffMs);
      await flushMicrotasks();
    });

    expect(fetchCalls).toHaveLength(3);
    expect(fetchCalls[2].headers['X-MCP-Authorization']).toBe(
      'Bearer fresh-form-jwt',
    );
    expect(fetchCalls[2].body.inputs).toEqual(formInputs);
    expect(fetchCalls[2].body.query).toBeUndefined();

    const formUserBubbles = result.current.derivedMessages.filter(
      (msg) =>
        msg.role === MessageType.User &&
        String(msg.content).includes('Ma can ho: P1205'),
    );
    expect(formUserBubbles).toHaveLength(1);
  });

  it('wipes RAM auth and emits RAGFLOW_WIDGET_AUTH_CLEARED with zero retries on mcp_auth_cleared during sendFormMessage', async () => {
    let fetchCount = 0;
    global.fetch = jest.fn(async () => {
      fetchCount += 1;
      return buildSseResponse([
        'event: mcp_auth_cleared\ndata: {"error_code":"CREDENTIAL_REVOKED","tool":"qltn_debt"}\n\n',
        'data: {"event":"message","message_id":"m-clr","session_id":"s-clr","data":{"content":"KB fallback only"}}\n\n',
        'data: [DONE]\n\n',
      ]);
    }) as unknown as typeof fetch;

    const { result } = mountHook();

    await act(async () => {
      await result.current.sendFormMessage({
        inputs: {
          apartment_code: {
            key: 'apartment_code',
            name: 'Ma can ho',
            value: 'P9999',
            type: BeginQueryType.Line,
            optional: false,
          },
        },
      });
      await flushMicrotasks();
      jest.advanceTimersByTime(DefaultAuthReplayBackoffMs + 500);
      await flushMicrotasks();
    });

    expect(fetchCount).toBe(1);
    expect(result.current.hasDynamicAuth).toBe(false);
    expect(parentPostMessage).toHaveBeenCalledWith(
      expect.objectContaining({
        type: WidgetAuthEventType.AuthCleared,
        errorCode: 'CREDENTIAL_REVOKED',
        tool: 'qltn_debt',
      }),
      parentOrigin,
    );
  });

  it('keeps KB fallback with zero retries when parent refresh times out (> 4s)', async () => {
    let fetchCount = 0;
    global.fetch = jest.fn(async () => {
      fetchCount += 1;
      return buildSseResponse([
        'event: mcp_auth_expired\ndata: {"error_code":"TOKEN_EXPIRED","tool":"qltn_debt"}\n\n',
        'data: {"event":"message","message_id":"m-to","session_id":"s-to","data":{"content":"KB fallback preserved"}}\n\n',
        'data: [DONE]\n\n',
      ]);
    }) as unknown as typeof fetch;

    const { result } = mountHook();

    act(() => {
      result.current.handleInputChange({
        target: { value: 'Cau hoi timeout' },
      } as any);
    });

    await act(async () => {
      result.current.handlePressEnter();
      await flushMicrotasks();
      jest.advanceTimersByTime(DefaultAuthRefreshTimeoutMs + 100);
      await flushMicrotasks();
    });

    expect(fetchCount).toBe(1);
    expect(
      result.current.derivedMessages.some((msg) =>
        String(msg.content).includes('KB fallback preserved'),
      ),
    ).toBe(true);
  });
});
