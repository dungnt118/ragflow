import { renderHook, act } from '@testing-library/react';
import {
  HEADER_MCP_AUTHORIZATION,
  isAllowedParentOrigin,
  MAX_MCP_AUTHORIZATION_HEADER_BYTES,
  useDynamicMcpAuthBridge,
  validateDynamicAuthHeaderValue,
  WIDGET_AUTH_ACK_EVENT,
  WIDGET_AUTH_READY_EVENT,
  WIDGET_CLEAR_AUTH_EVENT,
  WIDGET_SET_AUTH_EVENT,
} from '../use-dynamic-mcp-auth-bridge';

describe('use-dynamic-mcp-auth-bridge helpers', () => {
  it('allows all origins when allowlist is empty per DEC-03', () => {
    expect(isAllowedParentOrigin('https://any-app.company.local', [])).toBe(
      true,
    );
    expect(isAllowedParentOrigin('http://localhost:3000', undefined)).toBe(
      true,
    );
    expect(
      isAllowedParentOrigin('https://erp.local', ['https://erp.local/']),
    ).toBe(true);
    expect(
      isAllowedParentOrigin('https://evil.local', ['https://erp.local']),
    ).toBe(false);
  });

  it('validates dynamic auth header bounds and rejects control chars', () => {
    expect(validateDynamicAuthHeaderValue('Bearer abc123')).toEqual({
      ok: true,
      value: 'Bearer abc123',
    });
    expect(validateDynamicAuthHeaderValue('   ')).toEqual({
      ok: false,
      reason: 'empty',
    });
    expect(validateDynamicAuthHeaderValue(123)).toEqual({
      ok: false,
      reason: 'non_string',
    });
    expect(validateDynamicAuthHeaderValue('Bearer bad\r\ntoken')).toEqual({
      ok: false,
      reason: 'control_char',
    });
    expect(
      validateDynamicAuthHeaderValue(
        'a'.repeat(MAX_MCP_AUTHORIZATION_HEADER_BYTES + 1),
      ),
    ).toEqual({
      ok: false,
      reason: 'too_large',
    });
  });

  it('exposes exact postMessage v1 contract constants', () => {
    expect(HEADER_MCP_AUTHORIZATION).toBe('X-MCP-Authorization');
    expect(WIDGET_AUTH_READY_EVENT).toBe('RAGFLOW_WIDGET_AUTH_READY');
    expect(WIDGET_SET_AUTH_EVENT).toBe('RAGFLOW_WIDGET_SET_AUTH');
    expect(WIDGET_CLEAR_AUTH_EVENT).toBe('RAGFLOW_WIDGET_CLEAR_AUTH');
    expect(WIDGET_AUTH_ACK_EVENT).toBe('RAGFLOW_WIDGET_AUTH_ACK');
  });

  it('buffers onload SET_AUTH, emits protocolVersion: 1, ignores self-window standalone messages, and wipes on CLEAR_AUTH', () => {
    const parentPostMessage = jest.fn();
    const fakeParent = { postMessage: parentPostMessage } as unknown as Window;
    const originalParentDescriptor = Object.getOwnPropertyDescriptor(
      window,
      'parent',
    );
    Object.defineProperty(window, 'parent', {
      configurable: true,
      value: fakeParent,
    });

    try {
      const onClearAuth = jest.fn();
      const { result, rerender } = renderHook(
        (props: {
          enabled: boolean;
          configLoaded: boolean;
          allowedParentOrigins?: string[];
        }) =>
          useDynamicMcpAuthBridge({
            enabled: props.enabled,
            agentId: 'agent-1',
            allowedParentOrigins: props.allowedParentOrigins,
            configLoaded: props.configLoaded,
            onClearAuth,
          }),
        {
          initialProps: {
            enabled: false,
            configLoaded: false,
            allowedParentOrigins: [] as string[],
          },
        },
      );

      // 1) Message from standalone self-source must be ignored even while buffering.
      act(() => {
        window.dispatchEvent(
          new MessageEvent('message', {
            data: {
              type: WIDGET_SET_AUTH_EVENT,
              authorization: 'Bearer forged',
            },
            origin: 'https://erp.local',
            source: window,
          }),
        );
      });
      expect(result.current.getExtraHeaders()).toBeUndefined();

      // 2) Message from window.parent during onload before /inputs completes is buffered.
      act(() => {
        window.dispatchEvent(
          new MessageEvent('message', {
            data: {
              type: WIDGET_SET_AUTH_EVENT,
              authorization: 'Bearer user-onload-jwt',
            },
            origin: 'https://erp.local',
            source: fakeParent,
          }),
        );
      });

      // 3) Once /inputs finishes loading with dynamic_mcp_auth_enabled=true, buffered token applies & READY(v1) is emitted.
      rerender({
        enabled: true,
        configLoaded: true,
        allowedParentOrigins: ['https://erp.local'],
      });

      expect(result.current.hasAuth).toBe(true);
      expect(result.current.getExtraHeaders()).toEqual({
        [HEADER_MCP_AUTHORIZATION]: 'Bearer user-onload-jwt',
      });
      expect(parentPostMessage).toHaveBeenCalledWith(
        expect.objectContaining({
          type: WIDGET_AUTH_READY_EVENT,
          protocolVersion: 1,
          agentId: 'agent-1',
        }),
        'https://erp.local',
      );

      // 4) CLEAR_AUTH clears RAM token immediately and calls onClearAuth.
      act(() => {
        window.dispatchEvent(
          new MessageEvent('message', {
            data: { type: WIDGET_CLEAR_AUTH_EVENT },
            origin: 'https://erp.local',
            source: fakeParent,
          }),
        );
      });

      expect(result.current.hasAuth).toBe(false);
      expect(result.current.getExtraHeaders()).toBeUndefined();
      expect(onClearAuth).toHaveBeenCalledTimes(1);

      // 5) Manual key helpers accept valid token, reject CRLF/empty, and wipe via clearManualAuth.
      act(() => {
        const applied = result.current.setManualAuth('Bearer manual-qa-jwt');
        expect(applied).toEqual({ ok: true });
      });
      expect(result.current.hasAuth).toBe(true);
      expect(result.current.getExtraHeaders()).toEqual({
        [HEADER_MCP_AUTHORIZATION]: 'Bearer manual-qa-jwt',
      });

      act(() => {
        const invalid = result.current.setManualAuth('bad\nvalue');
        expect(invalid).toEqual({ ok: false, reason: 'control_char' });
      });
      // Invalid input must not clobber active RAM token.
      expect(result.current.getExtraHeaders()).toEqual({
        [HEADER_MCP_AUTHORIZATION]: 'Bearer manual-qa-jwt',
      });

      act(() => {
        result.current.clearManualAuth();
      });
      expect(result.current.hasAuth).toBe(false);
      expect(result.current.getExtraHeaders()).toBeUndefined();
      expect(onClearAuth).toHaveBeenCalledTimes(2);
    } finally {
      if (originalParentDescriptor) {
        Object.defineProperty(window, 'parent', originalParentDescriptor);
      }
    }
  });
});
