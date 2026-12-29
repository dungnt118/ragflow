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

package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"
)

func TestRuntimeAuthContextIsolationAndLookup(t *testing.T) {
	base := context.Background()
	if HasRuntimeAuth(base) {
		t.Fatal("empty context must not report runtime auth")
	}
	if _, ok := RuntimeAuthFromContext(base); ok {
		t.Fatal("empty context must not return runtime auth")
	}

	blankCtx := WithRuntimeAuth(base, "   \t ")
	if HasRuntimeAuth(blankCtx) {
		t.Fatal("blank runtime auth must be ignored")
	}

	ctxA := WithRuntimeAuth(base, "Bearer token-user-A")
	ctxB := WithRuntimeAuth(base, "Bearer token-user-B")
	gotA, okA := RuntimeAuthFromContext(ctxA)
	gotB, okB := RuntimeAuthFromContext(ctxB)
	if !okA || gotA != "Bearer token-user-A" || !okB || gotB != "Bearer token-user-B" {
		t.Fatalf("context isolation mismatch: A=(%q,%v) B=(%q,%v)", gotA, okA, gotB, okB)
	}
	if scoped, ok := RuntimeAuthForScope(ctxA, "other_scope"); !ok || scoped != "Bearer token-user-A" {
		t.Fatalf("scoped fallback mismatch: (%q,%v)", scoped, ok)
	}
}

func TestParseAuthPolicy_ModesSchemesAndForbiddenHeaders(t *testing.T) {
	if p, err := ParseAuthPolicy(nil); err != nil || p.Mode != AuthModeStatic || p.TargetHeader != "Authorization" {
		t.Fatalf("nil variables must default to static, got %+v err=%v", p, err)
	}

	valid, err := ParseAuthPolicy(map[string]any{
		"auth_policy": map[string]any{
			"mode":          "DYNAMIC",
			"target_header": "X-User-Token",
			"scheme":        "BEARER",
			"auth_scope":    "erp_sso",
		},
	})
	if err != nil {
		t.Fatalf("expected valid policy, got %v", err)
	}
	if valid.Mode != AuthModeDynamic || valid.TargetHeader != "X-User-Token" || valid.Scheme != AuthSchemeBearer || valid.AuthScope != "erp_sso" {
		t.Fatalf("unexpected normalized policy: %+v", valid)
	}

	for _, badMode := range []string{"fallback", "hybrid", "auto"} {
		if _, err := ParseAuthPolicy(map[string]any{"auth_policy": map[string]any{"mode": badMode}}); !errors.Is(err, ErrMCPInvalidAuthPolicy) {
			t.Fatalf("mode %q should fail with ErrMCPInvalidAuthPolicy, got %v", badMode, err)
		}
	}
	for _, badHdr := range []string{"Host", "Content-Length", "Mcp-Session-Id", "Origin", "Cookie", "Bad Header", "X\r\nInject"} {
		if _, err := ValidateTargetHeader(badHdr); !errors.Is(err, ErrMCPInvalidAuthPolicy) {
			t.Fatalf("forbidden/invalid header %q should fail, got %v", badHdr, err)
		}
	}
}

func TestResolveOutboundHeaders_DynamicStripsStaticAndFormatsBearer(t *testing.T) {
	policy := AuthPolicy{
		Mode:         AuthModeDynamic,
		TargetHeader: "Authorization",
		Scheme:       AuthSchemeBearer,
	}
	rawHeaders := map[string]string{
		"authorization": "Bearer static-superadmin-secret",
		"X-Static-Tag":  "tenant-$tenant_code",
	}
	rawVars := map[string]string{
		"authorization_token": "static-superadmin-secret",
		"tenant_code":         "acme",
	}

	if _, err := ResolveOutboundHeaders(context.Background(), rawHeaders, rawVars, policy); !errors.Is(err, ErrMCPAuthRequired) {
		t.Fatalf("expected ErrMCPAuthRequired without runtime auth, got %v", err)
	}

	for _, tc := range []struct {
		name string
		raw  string
		want string
	}{
		{name: "bare jwt", raw: "eyJ.abc.def", want: "Bearer eyJ.abc.def"},
		{name: "already bearer", raw: "bearer eyJ.abc.def", want: "Bearer eyJ.abc.def"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := WithRuntimeAuth(context.Background(), tc.raw)
			hdrs, err := ResolveOutboundHeaders(ctx, rawHeaders, rawVars, policy)
			if err != nil {
				t.Fatalf("ResolveOutboundHeaders: %v", err)
			}
			if hdrs["Authorization"] != tc.want {
				t.Fatalf("Authorization = %q, want %q", hdrs["Authorization"], tc.want)
			}
			if _, hasLower := hdrs["authorization"]; hasLower {
				t.Fatal("stale lowercase static authorization header must be stripped")
			}
			if hdrs["X-Static-Tag"] != "tenant-acme" {
				t.Fatalf("non-auth template header mismatch: %q", hdrs["X-Static-Tag"])
			}
		})
	}

	bareBearerCtx := WithRuntimeAuth(context.Background(), "Bearer   ")
	if _, err := ResolveOutboundHeaders(bareBearerCtx, rawHeaders, rawVars, policy); !errors.Is(err, ErrMCPAuthRequired) {
		t.Fatalf("bare 'Bearer' token must be rejected as empty, got %v", err)
	}
}

func TestExtractTemplateVariables_MatchesScalarParityAndSkipsMetadata(t *testing.T) {
	vars := ExtractTemplateVariables(map[string]any{
		"tools":       map[string]any{"t1": map[string]any{}},
		"auth_policy": map[string]any{"mode": "dynamic"},
		"flag_true":   true,
		"flag_false":  false,
		"none_val":    nil,
		"count":       json.Number("42"),
		"nested":      map[string]any{"ignored": 1},
		"name":        "v1",
	})
	if _, ok := vars["tools"]; ok {
		t.Fatal("tools metadata must be excluded")
	}
	if _, ok := vars["auth_policy"]; ok {
		t.Fatal("auth_policy metadata must be excluded")
	}
	if _, ok := vars["nested"]; ok {
		t.Fatal("compound map value must be excluded")
	}
	if vars["flag_true"] != "True" || vars["flag_false"] != "False" || vars["none_val"] != "None" || vars["count"] != "42" || vars["name"] != "v1" {
		t.Fatalf("unexpected variable map: %#v", vars)
	}
}

func TestSanitizeDynamicToolText_RedactsAndPreservesLargeValidJSON(t *testing.T) {
	secret := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.supersecretpayload"
	ctx := WithRuntimeAuth(context.Background(), "Bearer "+secret)

	// Valid payload > 8KB passed with maxBytes=0 must NOT be truncated (OBSERVATION-01).
	largeItem := strings.Repeat("dữ_liệu_tiếng_Việt_", 400) // > 8KB
	largePayload := fmt.Sprintf(`{"token_echo":"Bearer %s","bare":"%s","data":"%s"}`, secret, secret, largeItem)
	if len(largePayload) <= 8192 {
		t.Fatalf("test fixture must exceed 8192 bytes, got %d", len(largePayload))
	}
	cleanFull := SanitizeDynamicToolText(ctx, largePayload, 0)
	if strings.Contains(cleanFull, secret) {
		t.Fatal("runtime secret leaked in sanitized payload")
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(cleanFull), &parsed); err != nil {
		t.Fatalf("full sanitized JSON became invalid / truncated: %v", err)
	}
	if parsed["data"] != largeItem {
		t.Fatal("full JSON data field was unexpectedly truncated")
	}

	// Error text truncated with maxBytes=8192 must stay valid UTF-8.
	longUTF8Err := strings.Repeat("Lỗi_tiếng_Việt_không_cắt_giữa_byte_", 300) + " Bearer " + secret
	truncated := SanitizeDynamicToolText(ctx, longUTF8Err, 8192)
	if len(truncated) > 8192 {
		t.Fatalf("expected <=8192 bytes, got %d", len(truncated))
	}
	if !utf8.ValidString(truncated) {
		t.Fatal("truncated string contains invalid UTF-8 rune split")
	}
	if strings.Contains(truncated, secret) {
		t.Fatal("runtime secret leaked in error text")
	}
}

func TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak(t *testing.T) {
	defer allowLoopbackForTests(t)()

	evil := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("redirect target or cross-origin host must NEVER receive MCP request (got %s)", r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
	}))
	defer evil.Close()

	redirector := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, evil.URL, http.StatusFound)
	}))
	defer redirector.Close()

	ctx := WithRuntimeAuth(context.Background(), "Bearer top-secret-token")
	policy := AuthPolicy{Mode: AuthModeDynamic, TargetHeader: "Authorization", Scheme: AuthSchemeBearer}

	_, redirErr := CallTool(ctx, CallOptions{
		URL:        redirector.URL,
		ServerType: TransportStreamableHTTP,
		AuthPolicy: policy,
		ToolName:   "x",
		Arguments:  json.RawMessage(`{}`),
		HTTPClient: redirector.Client(),
		Timeout:    time.Second,
	})
	if !errors.Is(redirErr, ErrMCPRedirectBlocked) {
		t.Fatalf("expected ErrMCPRedirectBlocked, got %v", redirErr)
	}

	sseCross := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: endpoint\ndata: "+evil.URL+"/messages\n\n")
	}))
	defer sseCross.Close()

	_, crossErr := FetchTools(ctx, FetchOptions{
		URL:        sseCross.URL + "/sse",
		ServerType: TransportSSE,
		AuthPolicy: policy,
		HTTPClient: sseCross.Client(),
		Timeout:    time.Second,
	})
	if !errors.Is(crossErr, ErrMCPCrossOriginEndpoint) {
		t.Fatalf("expected ErrMCPCrossOriginEndpoint, got %v", crossErr)
	}

	var calls atomic.Int32
	upstream401 := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"secret_debug_body":"NEVER_SURFACE_THIS_TOKEN_XYZ"}`)
	}))
	defer upstream401.Close()

	_, authErr := CallTool(ctx, CallOptions{
		URL:        upstream401.URL,
		ServerType: TransportStreamableHTTP,
		AuthPolicy: policy,
		ToolName:   "x",
		Arguments:  json.RawMessage(`{}`),
		HTTPClient: upstream401.Client(),
		Timeout:    time.Second,
	})
	if status, ok := IsUpstreamAuthRejection(authErr); !ok || status != http.StatusUnauthorized {
		t.Fatalf("expected UpstreamAuthError 401, got %v", authErr)
	}
	if strings.Contains(authErr.Error(), "NEVER_SURFACE_THIS_TOKEN_XYZ") {
		t.Fatalf("upstream 401 raw body leaked in error: %v", authErr)
	}
	if calls.Load() == 0 {
		t.Fatal("expected HTTP attempt against upstream401")
	}
}

func TestCallTool_MCP03_MCP04_MCP06_StatusClassificationAndNoRawBodyLeak(t *testing.T) {
	defer allowLoopbackForTests(t)()

	const secretMarker = "SUPER_SECRET_RAW_UPSTREAM_TOKEN_999"
	ctx := WithRuntimeAuth(context.Background(), "Bearer top-secret-token")
	policy := AuthPolicy{Mode: AuthModeDynamic, TargetHeader: "Authorization", Scheme: AuthSchemeBearer}

	t.Run("401 allowlisted JSON codes and WWW-Authenticate fallback", func(t *testing.T) {
		cases := []struct {
			name     string
			body     string
			wwwAuth  string
			wantCode string
		}{
			{
				name:     "json TOKEN_EXPIRED",
				body:     `{"status":"error","errorCode":"TOKEN_EXPIRED","debug":"` + secretMarker + `"}`,
				wantCode: "TOKEN_EXPIRED",
			},
			{
				name:     "json CREDENTIAL_REVOKED",
				body:     `{"errorCode":"CREDENTIAL_REVOKED","token":"` + secretMarker + `"}`,
				wantCode: "CREDENTIAL_REVOKED",
			},
			{
				name:     "json ACCOUNT_DISABLED",
				body:     `{"error_code":"ACCOUNT_DISABLED","raw":"` + secretMarker + `"}`,
				wantCode: "ACCOUNT_DISABLED",
			},
			{
				name:     "www-authenticate invalid_token fallback",
				body:     `{"message":"` + secretMarker + `"}`,
				wwwAuth:  `Bearer realm="user-mcp", error="invalid_token", error_description="token expired"`,
				wantCode: "TOKEN_EXPIRED",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if tc.wwwAuth != "" {
						w.Header().Set("WWW-Authenticate", tc.wwwAuth)
					}
					w.WriteHeader(http.StatusUnauthorized)
					_, _ = io.WriteString(w, tc.body)
				}))
				defer srv.Close()

				_, err := CallTool(ctx, CallOptions{
					URL:        srv.URL,
					ServerType: TransportStreamableHTTP,
					AuthPolicy: policy,
					ToolName:   "bill_lookup",
					Arguments:  json.RawMessage(`{}`),
					HTTPClient: srv.Client(),
					Timeout:    time.Second,
				})
				authErr, ok := ParseUpstreamAuthError(err)
				if !ok || authErr.StatusCode != http.StatusUnauthorized || authErr.ErrorCode != tc.wantCode {
					t.Fatalf("got authErr=%+v (ok=%v) err=%v, want 401/%s", authErr, ok, err, tc.wantCode)
				}
				if strings.Contains(err.Error(), secretMarker) {
					t.Fatalf("401 raw body leaked in error: %v", err)
				}
			})
		}
	})

	t.Run("403 429 and 5xx classify without leaking raw body", func(t *testing.T) {
		cases := []struct {
			name           string
			status         int
			body           string
			retryAfter     string
			wantAuthErr    bool
			wantCode       string
			wantRetryAfter string
		}{
			{
				name:        "403 INSUFFICIENT_SCOPE",
				status:      http.StatusForbidden,
				body:        `{"errorCode":"INSUFFICIENT_SCOPE","secret":"` + secretMarker + `"}`,
				wantAuthErr: true,
				wantCode:    "INSUFFICIENT_SCOPE",
			},
			{
				name:        "403 WWW-Authenticate insufficient_scope",
				status:      http.StatusForbidden,
				body:        `plain forbidden ` + secretMarker,
				wantAuthErr: true,
				wantCode:    "INSUFFICIENT_SCOPE",
			},
			{
				name:           "429 Retry-After 5",
				status:         http.StatusTooManyRequests,
				body:           `{"error":"rate limit","secret":"` + secretMarker + `"}`,
				retryAfter:     "5",
				wantRetryAfter: "5",
			},
			{
				name:           "503 AUTH_INFRASTRUCTURE_UNAVAILABLE",
				status:         http.StatusServiceUnavailable,
				body:           `{"errorCode":"AUTH_INFRASTRUCTURE_UNAVAILABLE","secret":"` + secretMarker + `"}`,
				retryAfter:     "5",
				wantCode:       "AUTH_INFRASTRUCTURE_UNAVAILABLE",
				wantRetryAfter: "5",
			},
			{
				name:       "500 sanitizes malicious Retry-After and body",
				status:     http.StatusInternalServerError,
				body:       `internal stack trace ` + secretMarker,
				retryAfter: "Bearer " + secretMarker,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if tc.retryAfter != "" {
						w.Header().Set("Retry-After", tc.retryAfter)
					}
					if tc.name == "403 WWW-Authenticate insufficient_scope" {
						w.Header().Set("WWW-Authenticate", `Bearer realm="user-mcp", error="insufficient_scope"`)
					}
					w.WriteHeader(tc.status)
					_, _ = io.WriteString(w, tc.body)
				}))
				defer srv.Close()

				_, err := CallTool(ctx, CallOptions{
					URL:        srv.URL,
					ServerType: TransportStreamableHTTP,
					AuthPolicy: policy,
					ToolName:   "bill_lookup",
					Arguments:  json.RawMessage(`{}`),
					HTTPClient: srv.Client(),
					Timeout:    time.Second,
				})
				if err == nil {
					t.Fatalf("expected error for HTTP %d", tc.status)
				}
				if strings.Contains(err.Error(), secretMarker) {
					t.Fatalf("HTTP %d raw body/header leaked in error: %v", tc.status, err)
				}
				if tc.wantAuthErr {
					authErr, ok := ParseUpstreamAuthError(err)
					if !ok || authErr.StatusCode != tc.status || authErr.ErrorCode != tc.wantCode {
						t.Fatalf("got authErr=%+v (ok=%v), want %d/%s", authErr, ok, tc.status, tc.wantCode)
					}
					return
				}
				httpErr, ok := ParseUpstreamHTTPError(err)
				if !ok || httpErr.StatusCode != tc.status || httpErr.ErrorCode != tc.wantCode || httpErr.RetryAfter != tc.wantRetryAfter {
					t.Fatalf("got httpErr=%+v (ok=%v), want status=%d code=%q retry=%q",
						httpErr, ok, tc.status, tc.wantCode, tc.wantRetryAfter)
				}
			})
		}
	})
}

func TestCallTool_MCP08_CleartextHTTPMatrix(t *testing.T) {
	defer allowLoopbackForTests(t)()

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if got := r.Header.Get("Authorization"); got != "Bearer local-dev-token" {
			t.Errorf("Authorization = %q, want Bearer local-dev-token", got)
		}
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var req jsonRPCRequest
		_ = json.Unmarshal(body, &req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "initialize":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":0,"result":{}}`))
		case "tools/call":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":2,"result":{"content":[{"type":"text","text":"local-ok"}],"isError":false}}`))
		default:
			w.WriteHeader(http.StatusAccepted)
		}
	}))
	defer srv.Close()

	ctx := WithRuntimeAuth(context.Background(), "Bearer local-dev-token")
	cases := []struct {
		name              string
		allowPrivateHosts bool
		requireHTTPS      bool
		mode              AuthMode
		wantAllowed       bool
	}{
		{
			name:              "dynamic allowPrivate=true requireHTTPS=false allows local http",
			allowPrivateHosts: true,
			requireHTTPS:      false,
			mode:              AuthModeDynamic,
			wantAllowed:       true,
		},
		{
			name:              "static allowPrivate=true requireHTTPS=false allows local http",
			allowPrivateHosts: true,
			requireHTTPS:      false,
			mode:              AuthModeStatic,
			wantAllowed:       true,
		},
		{
			name:              "allowPrivate=false requireHTTPS=false rejects cleartext http",
			allowPrivateHosts: false,
			requireHTTPS:      false,
			mode:              AuthModeDynamic,
			wantAllowed:       false,
		},
		{
			name:              "allowPrivate=true requireHTTPS=true rejects cleartext http (dynamic)",
			allowPrivateHosts: true,
			requireHTTPS:      true,
			mode:              AuthModeDynamic,
			wantAllowed:       false,
		},
		{
			name:              "allowPrivate=true requireHTTPS=true rejects cleartext http (static)",
			allowPrivateHosts: true,
			requireHTTPS:      true,
			mode:              AuthModeStatic,
			wantAllowed:       false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := hits.Load()
			opts := CallOptions{
				URL:               srv.URL,
				ServerType:        TransportStreamableHTTP,
				ToolName:          "echo",
				Arguments:         json.RawMessage(`{}`),
				HTTPClient:        srv.Client(),
				Timeout:           time.Second,
				AllowPrivateHosts: tc.allowPrivateHosts,
				RequireHTTPS:      tc.requireHTTPS,
			}
			if tc.mode == AuthModeDynamic {
				opts.AuthPolicy = AuthPolicy{Mode: AuthModeDynamic, TargetHeader: "Authorization", Scheme: AuthSchemeBearer}
			} else {
				opts.Headers = map[string]string{"Authorization": "Bearer local-dev-token"}
			}
			res, err := CallTool(ctx, opts)
			if tc.wantAllowed {
				if err != nil {
					t.Fatalf("expected local http call to succeed, got %v", err)
				}
				if res == nil || res.Text != "local-ok" {
					t.Fatalf("unexpected result: %+v", res)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected cleartext http call to be rejected")
			}
			if hits.Load() != before {
				t.Fatalf("rejected cleartext http request must not reach upstream server")
			}
		})
	}
}
