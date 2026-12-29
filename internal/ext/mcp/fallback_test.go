//
//  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.
//

package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"

	mcpclient "ragflow/internal/mcp/client"
)

type recordedSignal struct {
	event string
	data  string
}

func TestHandleCallError_MCP01_TimeoutNetworkAnd5xx(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		wantContains string
	}{
		{
			name:         "timeout deadline exceeded",
			err:          fmt.Errorf("timeout connecting to MCP server: %w", context.DeadlineExceeded),
			wantContains: `category="timeout"`,
		},
		{
			name:         "dns error",
			err:          &net.DNSError{Err: "no such host", Name: "mcp.internal"},
			wantContains: `category="network_error"`,
		},
		{
			name:         "tcp reset",
			err:          errors.New("connection reset by peer"),
			wantContains: `category="network_error"`,
		},
		{
			name:         "http 500",
			err:          &mcpclient.UpstreamHTTPError{StatusCode: http.StatusInternalServerError, Method: "tools/call"},
			wantContains: "status=500",
		},
		{
			name:         "http 502",
			err:          &mcpclient.UpstreamHTTPError{StatusCode: http.StatusBadGateway, Method: "tools/call"},
			wantContains: "status=502",
		},
		{
			name:         "http 504",
			err:          &mcpclient.UpstreamHTTPError{StatusCode: http.StatusGatewayTimeout, Method: "tools/call"},
			wantContains: "status=504",
		},
		{
			name: "http 503 AUTH_INFRASTRUCTURE_UNAVAILABLE",
			err: &mcpclient.UpstreamHTTPError{
				StatusCode: http.StatusServiceUnavailable,
				ErrorCode:  "AUTH_INFRASTRUCTURE_UNAVAILABLE",
				RetryAfter: "5",
				Method:     "tools/call",
			},
			wantContains: `code="AUTH_INFRASTRUCTURE_UNAVAILABLE"`,
		},
		{
			name:         "json-rpc error",
			err:          errors.New("MCP tools/call failed (-32603): internal failure"),
			wantContains: `category="mcp_error"`,
		},
	}

	policy := mcpclient.AuthPolicy{Mode: mcpclient.AuthModeDynamic}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var signals []recordedSignal
			ctx := WithAuthSignalEmitter(context.Background(), func(event, data string) {
				signals = append(signals, recordedSignal{event: event, data: data})
			})

			out, err := HandleCallError(ctx, "lookup_bill", policy, tc.err)
			if err != nil {
				t.Fatalf("expected nil error for graceful fallback, got %v", err)
			}
			if !strings.Contains(out, "[MCP_FALLBACK]") || !strings.Contains(out, tc.wantContains) {
				t.Fatalf("fallback output = %q, want [MCP_FALLBACK] and %q", out, tc.wantContains)
			}
			if len(signals) != 0 {
				t.Fatalf("expected 0 auth SSE signals for %s, got %+v", tc.name, signals)
			}
		})
	}
}

func TestHandleCallError_PreservesCallerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := HandleCallError(ctx, "lookup_bill", mcpclient.DefaultAuthPolicy(), context.Canceled)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled to propagate, got %v", err)
	}
}

func TestHandleToolResult_MCP02_StaticAndDynamicIsErrorRedactsAndUTF8(t *testing.T) {
	const runtimeSecret = "eyJhbGciOiJSUzI1NiJ9.super-secret-runtime-token"
	const inlineSecret = "secret-xyz-12345678"

	longUTF8 := strings.Repeat("Lỗi_ngữ_cảnh_tiếng_Việt_không_đứt_UTF8_", 260) +
		" Bearer " + inlineSecret + " raw=" + runtimeSecret

	for _, mode := range []mcpclient.AuthMode{mcpclient.AuthModeStatic, mcpclient.AuthModeDynamic} {
		t.Run(string(mode), func(t *testing.T) {
			ctx := mcpclient.WithRuntimeAuth(context.Background(), "Bearer "+runtimeSecret)
			out, err := HandleToolResult(ctx, "qltn_bill", mcpclient.AuthPolicy{Mode: mode}, &mcpclient.CallResult{
				Text:    longUTF8,
				IsError: true,
			})
			if err != nil {
				t.Fatalf("expected nil error for %s isError=true, got %v", mode, err)
			}
			if !strings.Contains(out, "[MCP_TOOL_ERROR]") {
				t.Fatalf("expected structured error prefix, got %q", out)
			}
			if len(out) > maxFallbackToolTextBytes {
				t.Fatalf("output length %d exceeds limit %d", len(out), maxFallbackToolTextBytes)
			}
			if !utf8.ValidString(out) {
				t.Fatal("output contains invalid UTF-8 bytes")
			}
			if strings.Contains(out, runtimeSecret) || strings.Contains(out, inlineSecret) {
				t.Fatalf("secret leaked in tool error output: %q", out)
			}
		})
	}
}

func TestHandleCallError_MCP03_Dynamic401EmitsTypedSSE(t *testing.T) {
	cases := []struct {
		errorCode string
		wantEvent string
		wantCode  string
	}{
		{errorCode: "TOKEN_EXPIRED", wantEvent: EventAuthExpired, wantCode: "TOKEN_EXPIRED"},
		{errorCode: "", wantEvent: EventAuthExpired, wantCode: "TOKEN_EXPIRED"},
		{errorCode: "CREDENTIAL_REVOKED", wantEvent: EventAuthCleared, wantCode: "CREDENTIAL_REVOKED"},
		{errorCode: "ACCOUNT_DISABLED", wantEvent: EventAuthCleared, wantCode: "ACCOUNT_DISABLED"},
		{errorCode: "IDENTITY_NOT_FOUND", wantEvent: EventAuthCleared, wantCode: "IDENTITY_NOT_FOUND"},
		{errorCode: "INVALID_OAUTH_CLAIMS", wantEvent: EventAuthCleared, wantCode: "INVALID_OAUTH_CLAIMS"},
	}

	dynamicPolicy := mcpclient.AuthPolicy{Mode: mcpclient.AuthModeDynamic}
	for _, tc := range cases {
		t.Run("dynamic_"+tc.wantCode+"_"+tc.errorCode, func(t *testing.T) {
			var signals []recordedSignal
			ctx := WithAuthSignalEmitter(context.Background(), func(event, data string) {
				signals = append(signals, recordedSignal{event: event, data: data})
			})
			out, err := HandleCallError(ctx, "lookup_bill", dynamicPolicy, &mcpclient.UpstreamAuthError{
				StatusCode: http.StatusUnauthorized,
				ErrorCode:  tc.errorCode,
				Method:     "tools/call",
			})
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if !strings.Contains(out, "[MCP_FALLBACK]") {
				t.Fatalf("expected fallback text, got %q", out)
			}
			if len(signals) != 1 {
				t.Fatalf("expected 1 SSE signal, got %d (%+v)", len(signals), signals)
			}
			if signals[0].event != tc.wantEvent {
				t.Fatalf("signal event = %q, want %q", signals[0].event, tc.wantEvent)
			}
			var payload AuthSignalPayload
			if uErr := json.Unmarshal([]byte(signals[0].data), &payload); uErr != nil {
				t.Fatalf("invalid SSE JSON payload %q: %v", signals[0].data, uErr)
			}
			if payload.ErrorCode != tc.wantCode || payload.Tool != "lookup_bill" {
				t.Fatalf("payload = %+v, want error_code=%q tool=lookup_bill", payload, tc.wantCode)
			}
		})
	}

	// Static mode 401 must NEVER emit mcp_auth_expired or mcp_auth_cleared.
	var staticSignals []recordedSignal
	ctx := WithAuthSignalEmitter(context.Background(), func(event, data string) {
		staticSignals = append(staticSignals, recordedSignal{event: event, data: data})
	})
	out, err := HandleCallError(ctx, "static_tool", mcpclient.DefaultAuthPolicy(), &mcpclient.UpstreamAuthError{
		StatusCode: http.StatusUnauthorized,
		ErrorCode:  "TOKEN_EXPIRED",
		Method:     "tools/call",
	})
	if err != nil || !strings.Contains(out, "[MCP_FALLBACK]") {
		t.Fatalf("static 401 fallback mismatch: out=%q err=%v", out, err)
	}
	if len(staticSignals) != 0 {
		t.Fatalf("static 401 must emit 0 SSE signals, got %+v", staticSignals)
	}
}

func TestHandleCallError_MCP04_403And429NoAuthSignal(t *testing.T) {
	var signals []recordedSignal
	ctx := WithAuthSignalEmitter(context.Background(), func(event, data string) {
		signals = append(signals, recordedSignal{event: event, data: data})
	})
	policy := mcpclient.AuthPolicy{Mode: mcpclient.AuthModeDynamic}

	out403, err := HandleCallError(ctx, "lookup_bill", policy, &mcpclient.UpstreamAuthError{
		StatusCode: http.StatusForbidden,
		ErrorCode:  "INSUFFICIENT_SCOPE",
		Method:     "tools/call",
	})
	if err != nil {
		t.Fatalf("403 expected nil error, got %v", err)
	}
	if !strings.Contains(out403, "INSUFFICIENT_SCOPE") || !strings.Contains(out403, "status=403") {
		t.Fatalf("403 fallback = %q", out403)
	}

	out429, err := HandleCallError(ctx, "lookup_bill", policy, &mcpclient.UpstreamHTTPError{
		StatusCode: http.StatusTooManyRequests,
		RetryAfter: "5",
		Method:     "tools/call",
	})
	if err != nil {
		t.Fatalf("429 expected nil error, got %v", err)
	}
	if !strings.Contains(out429, "status=429") || !strings.Contains(out429, "5s") {
		t.Fatalf("429 fallback should mention retry time 5s, got %q", out429)
	}
	if len(signals) != 0 {
		t.Fatalf("403/429 must emit 0 auth SSE signals, got %+v", signals)
	}
}

func TestHandleCallError_MCP06_RedactsSecretInJSONRPCErrorAndSSEPayload(t *testing.T) {
	const secret = "eyJsecretTokenValue987654321"
	var signals []recordedSignal
	ctx := mcpclient.WithRuntimeAuth(context.Background(), "Bearer "+secret)
	ctx = WithAuthSignalEmitter(ctx, func(event, data string) {
		signals = append(signals, recordedSignal{event: event, data: data})
	})

	out, err := HandleCallError(ctx, "lookup_bill", mcpclient.AuthPolicy{Mode: mcpclient.AuthModeDynamic},
		errors.New("MCP tools/call failed (-32000): upstream echoed Bearer "+secret+" and raw "+secret))
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if strings.Contains(out, secret) {
		t.Fatalf("secret leaked in JSON-RPC fallback text: %q", out)
	}

	// Non-allowlisted error code on 401 must never leak into SSE payload.
	_, err = HandleCallError(ctx, "lookup_bill", mcpclient.AuthPolicy{Mode: mcpclient.AuthModeDynamic},
		&mcpclient.UpstreamAuthError{
			StatusCode: http.StatusUnauthorized,
			ErrorCode:  "LEAK_" + secret,
			Method:     "tools/call",
		})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(signals) != 1 || strings.Contains(signals[0].data, secret) {
		t.Fatalf("unexpected/leaked SSE signal: %+v", signals)
	}
}
