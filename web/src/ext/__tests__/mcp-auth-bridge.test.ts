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
  createMcpAuthRefreshCoordinator,
  createSharedTurnAuthController,
  DefaultAuthRefreshTimeoutMs,
  DefaultAuthReplayBackoffMs,
  dropAbortedAssistantTail,
  dropAbortedFormTurnTail,
  MaxAuthReplaysPerTurn,
  McpAuthSseEventType,
  parseAuthExpiresAt,
  parseMcpAuthSseEvent,
  useSharedTurnAuthReplay,
  WidgetAuthEventType,
} from '@/ext/mcp-auth-bridge';
import { useSendMessageBySSE } from '@/hooks/use-send-message';

jest.mock('@/components/ui/message', () => ({
  __esModule: true,
  default: { error: jest.fn() },
}));

jest.mock('@/utils/authorization-util', () => ({
  getAuthorization: () => 'Bearer test-session',
}));

describe('mcp-auth-bridge reactive refresh & SSE control plane', () => {
  beforeEach(() => {
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('exposes CONTRACT-01 message constants and parses SSE auth frames safely', () => {
    expect(WidgetAuthEventType.AuthReady).toBe('RAGFLOW_WIDGET_AUTH_READY');
    expect(WidgetAuthEventType.SetAuth).toBe('RAGFLOW_WIDGET_SET_AUTH');
    expect(WidgetAuthEventType.AuthAck).toBe('RAGFLOW_WIDGET_AUTH_ACK');
    expect(WidgetAuthEventType.AuthExpired).toBe('RAGFLOW_WIDGET_AUTH_EXPIRED');
    expect(WidgetAuthEventType.ClearAuth).toBe('RAGFLOW_WIDGET_CLEAR_AUTH');
    expect(WidgetAuthEventType.AuthCleared).toBe('RAGFLOW_WIDGET_AUTH_CLEARED');
    expect(DefaultAuthRefreshTimeoutMs).toBe(4000);
    expect(DefaultAuthReplayBackoffMs).toBe(200);
    expect(MaxAuthReplaysPerTurn).toBe(1);

    expect(
      parseMcpAuthSseEvent({
        event: McpAuthSseEventType.AuthExpired,
        data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_debt' },
      }),
    ).toEqual({
      type: McpAuthSseEventType.AuthExpired,
      errorCode: 'TOKEN_EXPIRED',
      tool: 'qltn_debt',
    });

    expect(
      parseMcpAuthSseEvent({
        event: McpAuthSseEventType.AuthCleared,
        data: { error_code: 'CREDENTIAL_REVOKED', tool: 'qltn_debt' },
      }),
    ).toEqual({
      type: McpAuthSseEventType.AuthCleared,
      errorCode: 'CREDENTIAL_REVOKED',
      tool: 'qltn_debt',
    });

    expect(
      parseMcpAuthSseEvent({
        event: 'message',
        data: { content: 'hello' },
      }),
    ).toBeNull();

    expect(parseAuthExpiresAt(1767001800000)).toBe(1767001800000);
    expect(parseAuthExpiresAt(-1)).toBeNull();
    expect(parseAuthExpiresAt('1767001800000')).toBeNull();
  });

  it('[MCP-05 (a) & (b)] waits up to 4s, aborts old stream, replays once after 200ms backoff, and blocks 2nd replay in same turn', async () => {
    const coordinator = createMcpAuthRefreshCoordinator();
    coordinator.setToken('Bearer expired-jwt', Date.now() + 1000);

    const abortCurrentStream = jest.fn();
    const clearStreamState = jest.fn();
    const replayTurn = jest.fn();
    const handleAuthCleared = jest.fn();
    const requestAuthRefresh = jest.fn((_meta, timeoutMs: number) => {
      const baseline = coordinator.getVersion();
      return coordinator.waitForFreshAuth(timeoutMs, baseline);
    });

    const controller = createSharedTurnAuthController<{ query: string }>({
      isEnabled: () => true,
      requestAuthRefresh,
      handleAuthCleared,
      abortCurrentStream,
      clearStreamState,
      replayTurn,
    });

    controller.beginTurn({ query: 'tra cuu cong no' });

    // First mcp_auth_expired triggers refresh wait.
    expect(
      controller.handleSseEvent({
        event: 'mcp_auth_expired',
        data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_debt' },
      }),
    ).toBe(true);
    expect(requestAuthRefresh).toHaveBeenCalledTimes(1);

    // Duplicate mcp_auth_expired while refresh is already in flight is deduplicated.
    expect(
      controller.handleSseEvent({
        event: 'mcp_auth_expired',
        data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_debt_2' },
      }),
    ).toBe(true);
    expect(requestAuthRefresh).toHaveBeenCalledTimes(1);

    // Parent replies with fresh token in 500ms (< 4000ms).
    jest.advanceTimersByTime(500);
    coordinator.setToken('Bearer fresh-jwt', Date.now() + 1800_000);
    await Promise.resolve();

    // Old stream is aborted immediately; replay waits for 200ms backoff.
    expect(abortCurrentStream).toHaveBeenCalledTimes(1);
    expect(replayTurn).not.toHaveBeenCalled();

    jest.advanceTimersByTime(DefaultAuthReplayBackoffMs);
    expect(clearStreamState).toHaveBeenCalledTimes(1);
    expect(replayTurn).toHaveBeenCalledTimes(1);
    expect(replayTurn).toHaveBeenCalledWith({ query: 'tra cuu cong no' });

    // (b) Replayed request emits mcp_auth_expired again -> hard cap 1 replay/turn blocks 2nd replay.
    expect(
      controller.handleSseEvent({
        event: 'mcp_auth_expired',
        data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_debt' },
      }),
    ).toBe(true);
    expect(requestAuthRefresh).toHaveBeenCalledTimes(1);
    expect(abortCurrentStream).toHaveBeenCalledTimes(1);
    expect(replayTurn).toHaveBeenCalledTimes(1);

    // Next user turn resets replay budget.
    controller.beginTurn({ query: 'luot moi' });
    expect(
      controller.handleSseEvent({
        event: 'mcp_auth_expired',
        data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_debt' },
      }),
    ).toBe(true);
    expect(requestAuthRefresh).toHaveBeenCalledTimes(2);

    controller.dispose();
    coordinator.dispose();
  });

  it('[MCP-05 (c)] keeps KB fallback untouched without aborting or replaying when refresh times out (> 4s)', async () => {
    const coordinator = createMcpAuthRefreshCoordinator();
    const abortCurrentStream = jest.fn();
    const clearStreamState = jest.fn();
    const replayTurn = jest.fn();

    const controller = createSharedTurnAuthController<{ query: string }>({
      isEnabled: () => true,
      requestAuthRefresh: (_meta, timeoutMs) =>
        coordinator.waitForFreshAuth(timeoutMs, coordinator.getVersion()),
      handleAuthCleared: jest.fn(),
      abortCurrentStream,
      clearStreamState,
      replayTurn,
    });

    controller.beginTurn({ query: 'cau hoi' });
    controller.handleSseEvent({
      event: 'mcp_auth_expired',
      data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_debt' },
    });

    jest.advanceTimersByTime(DefaultAuthRefreshTimeoutMs + 50);
    await Promise.resolve();

    expect(abortCurrentStream).not.toHaveBeenCalled();
    expect(clearStreamState).not.toHaveBeenCalled();
    expect(replayTurn).not.toHaveBeenCalled();

    controller.dispose();
    coordinator.dispose();
  });

  it('[MCP-03] wipes RAM token immediately on mcp_auth_cleared with zero retries and cancels in-flight wait', async () => {
    const coordinator = createMcpAuthRefreshCoordinator();
    coordinator.setToken('Bearer active-jwt', Date.now() + 60_000);

    const abortCurrentStream = jest.fn();
    const replayTurn = jest.fn();
    const handleAuthCleared = jest.fn(() => {
      coordinator.clearToken();
    });

    const controller = createSharedTurnAuthController<{ query: string }>({
      isEnabled: () => true,
      requestAuthRefresh: (_meta, timeoutMs) =>
        coordinator.waitForFreshAuth(timeoutMs, coordinator.getVersion()),
      handleAuthCleared,
      abortCurrentStream,
      clearStreamState: jest.fn(),
      replayTurn,
    });

    controller.beginTurn({ query: 'cau hoi bi thu hoi' });
    controller.handleSseEvent({
      event: 'mcp_auth_expired',
      data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_debt' },
    });

    // Server emits mcp_auth_cleared -> cancels pending refresh, wipes RAM, 0 retries.
    expect(
      controller.handleSseEvent({
        event: 'mcp_auth_cleared',
        data: { error_code: 'CREDENTIAL_REVOKED', tool: 'qltn_debt' },
      }),
    ).toBe(true);
    await Promise.resolve();
    jest.advanceTimersByTime(500);

    expect(handleAuthCleared).toHaveBeenCalledWith({
      errorCode: 'CREDENTIAL_REVOKED',
      tool: 'qltn_debt',
    });
    expect(coordinator.getToken()).toBeNull();
    expect(coordinator.getExpiresAt()).toBeNull();
    expect(abortCurrentStream).not.toHaveBeenCalled();
    expect(replayTurn).not.toHaveBeenCalled();

    controller.dispose();
    coordinator.dispose();
  });

  it('drops trailing aborted assistant bubble without deleting user prompts or prologue', () => {
    expect(
      dropAbortedAssistantTail([
        { id: 'prologue', role: 'assistant' },
        { id: 'u1', role: 'user' },
        { id: 'a1', role: 'assistant' },
      ]),
    ).toEqual([
      { id: 'prologue', role: 'assistant' },
      { id: 'u1', role: 'user' },
    ]);

    expect(
      dropAbortedAssistantTail([
        { id: 'prologue', role: 'assistant' },
        { id: 'u1', role: 'user' },
      ]),
    ).toEqual([
      { id: 'prologue', role: 'assistant' },
      { id: 'u1', role: 'user' },
    ]);

    expect(
      dropAbortedAssistantTail([{ id: 'prologue', role: 'assistant' }]),
    ).toEqual([{ id: 'prologue', role: 'assistant' }]);
  });

  it('drops trailing aborted assistant and single user bubble for form turn replay without touching prior history', () => {
    expect(
      dropAbortedFormTurnTail([
        { id: 'prologue', role: 'assistant' },
        { id: 'u1', role: 'user' },
        { id: 'a1', role: 'assistant' },
        { id: 'u-form', role: 'user' },
        { id: 'a-form', role: 'assistant' },
      ]),
    ).toEqual([
      { id: 'prologue', role: 'assistant' },
      { id: 'u1', role: 'user' },
      { id: 'a1', role: 'assistant' },
    ]);

    expect(
      dropAbortedFormTurnTail([
        { id: 'prologue', role: 'assistant' },
        { id: 'u-form', role: 'user' },
      ]),
    ).toEqual([{ id: 'prologue', role: 'assistant' }]);

    expect(
      dropAbortedFormTurnTail([{ id: 'prologue', role: 'assistant' }]),
    ).toEqual([{ id: 'prologue', role: 'assistant' }]);
  });

  it('[AI-RETRO-1B-02] replays sendFormMessage with form body (not prior chat message) and drops form user tail', async () => {
    const coordinator = createMcpAuthRefreshCoordinator();
    coordinator.setToken('Bearer expired-jwt', Date.now() + 1000);

    const stopOutputMessage = jest.fn();
    const clearAnswerListImmediately = jest.fn();
    const sendMessage = jest.fn();
    const sendFormMessage = jest.fn();
    let messages: Array<{ id: string; role: string }> = [
      { id: 'prologue', role: 'assistant' },
      { id: 'u1', role: 'user' },
      { id: 'a1', role: 'assistant' },
      { id: 'u-form', role: 'user' },
      { id: 'a-form', role: 'assistant' },
    ];
    const setDerivedMessages = jest.fn(
      (updater: (prev: typeof messages) => typeof messages) => {
        messages = updater(messages);
      },
    );

    const { result } = renderHook(() =>
      useSharedTurnAuthReplay<{ query: string }, { inputs: { a: string } }>(),
    );

    result.current.bindRuntime({
      enabled: true,
      requestAuthRefresh: (_meta, timeoutMs) =>
        coordinator.waitForFreshAuth(timeoutMs, coordinator.getVersion()),
      handleSseAuthCleared: jest.fn(),
      stopOutputMessage,
      clearAnswerListImmediately,
      setDerivedMessages,
      sendMessage,
      sendFormMessage,
    });

    // Prior chat turn happened first, followed by an interactive form submission.
    result.current.beginTurn({ query: 'old chat question' });
    result.current.sendFormMessage({ inputs: { a: 'form-value' } });
    expect(sendFormMessage).toHaveBeenCalledTimes(1);

    result.current.handleSseEvent({
      event: 'mcp_auth_expired',
      data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_debt' },
    });

    jest.advanceTimersByTime(300);
    coordinator.setToken('Bearer fresh-jwt', Date.now() + 1800_000);
    await Promise.resolve();
    jest.advanceTimersByTime(DefaultAuthReplayBackoffMs);

    expect(stopOutputMessage).toHaveBeenCalledTimes(1);
    expect(clearAnswerListImmediately).toHaveBeenCalledTimes(1);
    expect(sendMessage).not.toHaveBeenCalled();
    expect(sendFormMessage).toHaveBeenCalledTimes(2);
    expect(sendFormMessage).toHaveBeenLastCalledWith({
      inputs: { a: 'form-value' },
    });
    expect(messages).toEqual([
      { id: 'prologue', role: 'assistant' },
      { id: 'u1', role: 'user' },
      { id: 'a1', role: 'assistant' },
    ]);

    coordinator.dispose();
  });

  it('keeps useSharedTurnAuthReplay return object referentially stable across re-renders', () => {
    const { result, rerender } = renderHook(() =>
      useSharedTurnAuthReplay<{ query: string }>(),
    );
    const first = result.current;
    rerender();
    expect(result.current).toBe(first);
  });

  it('[MCP-03 & MCP-05] forwards SSE event: mcp_auth_expired/mcp_auth_cleared from useSendMessageBySSE without polluting answerList', async () => {
    jest.useRealTimers();
    const originalFetch = global.fetch;
    const originalTextDecoderStream = (global as any).TextDecoderStream;
    const originalReadableStream = (global as any).ReadableStream;

    if (typeof (global as any).TextDecoderStream === 'undefined') {
      (global as any).TextDecoderStream = NodeTextDecoderStream;
    }
    if (typeof (global as any).ReadableStream === 'undefined') {
      (global as any).ReadableStream = NodeReadableStream;
    }

    const ssePayload = [
      'event: mcp_auth_expired\ndata: {"error_code":"TOKEN_EXPIRED","tool":"qltn_debt"}\n\n',
      'event: mcp_auth_cleared\ndata: {"error_code":"CREDENTIAL_REVOKED","tool":"qltn_debt"}\n\n',
      'data: {"event":"message","message_id":"m-1","session_id":"s-1","data":{"content":"KB fallback answer"}}\n\n',
      'data: [DONE]\n\n',
    ].join('');

    const encoder = new TextEncoder();
    const stream = new (global as any).ReadableStream({
      start(controller: ReadableStreamDefaultController<Uint8Array>) {
        controller.enqueue(encoder.encode(ssePayload));
        controller.close();
      },
    });

    global.fetch = jest.fn().mockResolvedValue({
      ok: true,
      status: 200,
      statusText: 'OK',
      body: stream,
      clone: () => ({
        json: () => Promise.reject(new Error('not json')),
      }),
    }) as unknown as typeof fetch;

    try {
      const receivedControlEvents: Array<{ event?: string; data: unknown }> =
        [];
      const onEvent = jest.fn((frame: { event?: string; data: unknown }) => {
        const parsed = parseMcpAuthSseEvent(frame);
        if (parsed) {
          receivedControlEvents.push(frame);
          return true;
        }
        return false;
      });

      const { result } = renderHook(() =>
        useSendMessageBySSE('/api/v1/agentbots/a1/completions', { onEvent }),
      );

      await act(async () => {
        await result.current.send({ query: 'hello' });
      });

      expect(receivedControlEvents).toEqual([
        {
          event: 'mcp_auth_expired',
          data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_debt' },
        },
        {
          event: 'mcp_auth_cleared',
          data: { error_code: 'CREDENTIAL_REVOKED', tool: 'qltn_debt' },
        },
      ]);
      // Control events must NOT pollute answerList; only the real message frame lands there.
      expect(result.current.answerList).toHaveLength(1);
      expect(result.current.answerList[0]).toEqual(
        expect.objectContaining({
          event: 'message',
          message_id: 'm-1',
          session_id: 's-1',
        }),
      );
    } finally {
      global.fetch = originalFetch;
      (global as any).TextDecoderStream = originalTextDecoderStream;
      (global as any).ReadableStream = originalReadableStream;
    }
  });
});
