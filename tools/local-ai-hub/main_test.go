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

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestHub(t *testing.T) (*aiHub, *httptest.Server) {
	t.Helper()
	fakeOllama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			writeJSON(w, http.StatusOK, map[string]any{"models": []any{}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(fakeOllama.Close)

	hub := newAIHub()
	hub.ollamaBaseURL = fakeOllama.URL
	hub.httpClient = &http.Client{Timeout: 2 * time.Second}
	srv := httptest.NewServer(hub.handler())
	t.Cleanup(srv.Close)
	return hub, srv
}

func postJSON(t *testing.T, url string, body any, headers map[string]string) *http.Response {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request %s: %v", url, err)
	}
	return resp
}

func readHealthCounters(t *testing.T, baseURL string) map[string]int64 {
	t.Helper()
	resp, err := http.Get(baseURL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /health status = %d, want 200", resp.StatusCode)
	}
	var payload struct {
		Status   string           `json:"status"`
		Counters map[string]int64 `json:"counters"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode /health: %v", err)
	}
	if payload.Status != "ok" {
		t.Fatalf("health status = %q, want ok", payload.Status)
	}
	return payload.Counters
}

func TestDefaultMCPAndRerankPreservedForGate09(t *testing.T) {
	_, srv := newTestHub(t)

	// 1. MCP initialize -> 200 with protocolVersion and session header
	resp := postJSON(t, srv.URL+"/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]any{},
	}, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("initialize status = %d, want 200", resp.StatusCode)
	}
	if resp.Header.Get("Mcp-Session-Id") == "" {
		t.Fatal("expected Mcp-Session-Id header on initialize")
	}

	// 2. MCP notifications/initialized -> 202
	respNotif := postJSON(t, srv.URL+"/mcp", map[string]any{
		"jsonrpc": "2.0",
		"method":  "notifications/initialized",
	}, nil)
	respNotif.Body.Close()
	if respNotif.StatusCode != http.StatusAccepted {
		t.Fatalf("notifications/initialized status = %d, want 202", respNotif.StatusCode)
	}

	// 3. MCP tools/list -> 3 expected tools
	respList := postJSON(t, srv.URL+"/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
	}, nil)
	defer respList.Body.Close()
	var listOut struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.NewDecoder(respList.Body).Decode(&listOut); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	if len(listOut.Result.Tools) != 3 {
		t.Fatalf("tools/list count = %d, want 3", len(listOut.Result.Tools))
	}

	// 4. MCP tools/call with normal Bearer token succeeds & does not trigger fault
	respCall := postJSON(t, srv.URL+"/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "inspect_caller_auth",
			"arguments": map[string]any{},
		},
	}, map[string]string{"Authorization": "Bearer normal-live-token"})
	defer respCall.Body.Close()
	if respCall.StatusCode != http.StatusOK {
		t.Fatalf("tools/call status = %d, want 200", respCall.StatusCode)
	}
	var callOut struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.NewDecoder(respCall.Body).Decode(&callOut); err != nil {
		t.Fatalf("decode tools/call: %v", err)
	}
	if callOut.Result.IsError || len(callOut.Result.Content) == 0 || !strings.Contains(callOut.Result.Content[0].Text, `"has_authorization":true`) {
		t.Fatalf("unexpected tools/call response: %+v", callOut)
	}

	// 5. /v1/rerank fault inject preserved for GATE-09
	respRerank := postJSON(t, srv.URL+"/v1/rerank", map[string]any{
		"model":     "bge-reranker-fault-inject",
		"query":     "phí quản lý",
		"documents": []string{"doc A"},
	}, nil)
	respRerank.Body.Close()
	if respRerank.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("rerank fault inject status = %d, want 503", respRerank.StatusCode)
	}

	counters := readHealthCounters(t, srv.URL)
	if counters["mcp_faults"] != 0 {
		t.Fatalf("mcp_faults = %d, want 0 for normal MCP calls", counters["mcp_faults"])
	}
	if counters["mcp"] != 4 || counters["rerank"] != 1 {
		t.Fatalf("unexpected counters: %+v", counters)
	}
}

func TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault(t *testing.T) {
	_, srv := newTestHub(t)

	cases := []struct {
		name           string
		token          string
		query          string
		wantStatus     int
		wantErrorCode  string
		wantHeaderKey  string
		wantHeaderPart string
	}{
		{
			name:           "expired-token",
			token:          "expired-token",
			wantStatus:     http.StatusUnauthorized,
			wantErrorCode:  "TOKEN_EXPIRED",
			wantHeaderKey:  "WWW-Authenticate",
			wantHeaderPart: "Bearer",
		},
		{
			name:           "mock-expired-prefix",
			token:          "mock-expired-session-01",
			wantStatus:     http.StatusUnauthorized,
			wantErrorCode:  "TOKEN_EXPIRED",
			wantHeaderKey:  "WWW-Authenticate",
			wantHeaderPart: `error="invalid_token"`,
		},
		{
			name:           "revoked-token",
			token:          "revoked-token",
			wantStatus:     http.StatusUnauthorized,
			wantErrorCode:  "CREDENTIAL_REVOKED",
			wantHeaderKey:  "WWW-Authenticate",
			wantHeaderPart: "Bearer",
		},
		{
			name:           "mock-revoked-prefix",
			token:          "mock-revoked-user-99",
			wantStatus:     http.StatusUnauthorized,
			wantErrorCode:  "CREDENTIAL_REVOKED",
			wantHeaderKey:  "WWW-Authenticate",
			wantHeaderPart: "Bearer",
		},
		{
			name:           "forbidden-token",
			token:          "forbidden-token",
			wantStatus:     http.StatusForbidden,
			wantErrorCode:  "INSUFFICIENT_SCOPE",
			wantHeaderKey:  "WWW-Authenticate",
			wantHeaderPart: `error="insufficient_scope"`,
		},
		{
			name:           "mock-forbidden-prefix",
			token:          "mock-forbidden-resident",
			wantStatus:     http.StatusForbidden,
			wantErrorCode:  "INSUFFICIENT_SCOPE",
			wantHeaderKey:  "WWW-Authenticate",
			wantHeaderPart: "insufficient_scope",
		},
		{
			name:           "rate-limited-token",
			token:          "rate-limited-token",
			wantStatus:     http.StatusTooManyRequests,
			wantErrorCode:  "RATE_LIMITED",
			wantHeaderKey:  "Retry-After",
			wantHeaderPart: "5",
		},
		{
			name:           "unavailable-token",
			token:          "unavailable-token",
			wantStatus:     http.StatusServiceUnavailable,
			wantErrorCode:  "AUTH_INFRASTRUCTURE_UNAVAILABLE",
			wantHeaderKey:  "Retry-After",
			wantHeaderPart: "5",
		},
		{
			name:          "timeout-token",
			token:         "timeout-token",
			query:         "?delay_ms=25",
			wantStatus:    http.StatusGatewayTimeout,
			wantErrorCode: "UPSTREAM_TIMEOUT",
		},
	}

	var expectedFaults int64
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			headers := map[string]string{"Authorization": "Bearer " + tc.token}

			// Default phase=call: tools/list must still succeed without incrementing mcp_faults.
			listResp := postJSON(t, srv.URL+"/mcp"+tc.query, map[string]any{
				"jsonrpc": "2.0",
				"id":      10,
				"method":  "tools/list",
			}, headers)
			listResp.Body.Close()
			if listResp.StatusCode != http.StatusOK {
				t.Fatalf("tools/list with %s status = %d, want 200", tc.name, listResp.StatusCode)
			}

			// tools/call triggers the configured fault.
			callResp := postJSON(t, srv.URL+"/mcp"+tc.query, map[string]any{
				"jsonrpc": "2.0",
				"id":      11,
				"method":  "tools/call",
				"params":  map[string]any{"name": "lookup_apartment_fee", "arguments": map[string]any{"apartment_code": "A-1204"}},
			}, headers)
			defer callResp.Body.Close()
			expectedFaults++

			if callResp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", callResp.StatusCode, tc.wantStatus)
			}
			if tc.wantHeaderKey != "" {
				gotHdr := callResp.Header.Get(tc.wantHeaderKey)
				if !strings.Contains(gotHdr, tc.wantHeaderPart) {
					t.Fatalf("header %s = %q, want substring %q", tc.wantHeaderKey, gotHdr, tc.wantHeaderPart)
				}
			}
			var body struct {
				Status    string `json:"status"`
				ErrorCode string `json:"errorCode"`
			}
			if err := json.NewDecoder(callResp.Body).Decode(&body); err != nil {
				t.Fatalf("decode fault body: %v", err)
			}
			if body.Status != "error" || body.ErrorCode != tc.wantErrorCode {
				t.Fatalf("fault body = %+v, want status=error errorCode=%q", body, tc.wantErrorCode)
			}
		})
	}

	counters := readHealthCounters(t, srv.URL)
	if counters["mcp_faults"] != expectedFaults {
		t.Fatalf("mcp_faults = %d, want %d", counters["mcp_faults"], expectedFaults)
	}
}

func TestMCPFaultTriggerBAndC_QueryRouteHeaderPhasesAndToolError(t *testing.T) {
	_, srv := newTestHub(t)

	// Query param ?fault=401_expired&phase=init fails initialize, allows tools/call.
	initResp := postJSON(t, srv.URL+"/mcp?fault=401_expired&phase=init", map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
	}, nil)
	initResp.Body.Close()
	if initResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("phase=init initialize status = %d, want 401", initResp.StatusCode)
	}
	callResp := postJSON(t, srv.URL+"/mcp?fault=401_expired&phase=init", map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/call",
		"params":  map[string]any{"name": "lookup_apartment_fee", "arguments": map[string]any{}},
	}, nil)
	callResp.Body.Close()
	if callResp.StatusCode != http.StatusOK {
		t.Fatalf("phase=init tools/call status = %d, want 200", callResp.StatusCode)
	}

	// Route alias /mcp/fault/503?phase=all fails both tools/list and tools/call.
	for _, method := range []string{"tools/list", "tools/call"} {
		resp := postJSON(t, srv.URL+"/mcp/fault/503?phase=all", map[string]any{
			"jsonrpc": "2.0",
			"id":      3,
			"method":  method,
		}, nil)
		resp.Body.Close()
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("/mcp/fault/503?phase=all %s status = %d, want 503", method, resp.StatusCode)
		}
		if resp.Header.Get("Retry-After") != "5" {
			t.Fatalf("Retry-After = %q, want 5", resp.Header.Get("Retry-After"))
		}
	}

	// Header X-Mock-MCP-Fault: tool_error returns JSON-RPC isError: true with redaction test secret.
	toolErrResp := postJSON(t, srv.URL+"/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      42,
		"method":  "tools/call",
		"params":  map[string]any{"name": "lookup_apartment_fee", "arguments": map[string]any{}},
	}, map[string]string{"X-Mock-MCP-Fault": "tool_error"})
	defer toolErrResp.Body.Close()
	if toolErrResp.StatusCode != http.StatusOK {
		t.Fatalf("tool_error status = %d, want 200", toolErrResp.StatusCode)
	}
	var rpcResp struct {
		JSONRPC string  `json:"jsonrpc"`
		ID      float64 `json:"id"`
		Result  struct {
			IsError bool `json:"isError"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.NewDecoder(toolErrResp.Body).Decode(&rpcResp); err != nil {
		t.Fatalf("decode tool_error response: %v", err)
	}
	if rpcResp.JSONRPC != "2.0" || rpcResp.ID != 42 || !rpcResp.Result.IsError {
		t.Fatalf("unexpected tool_error envelope: %+v", rpcResp)
	}
	if len(rpcResp.Result.Content) == 0 || !strings.Contains(rpcResp.Result.Content[0].Text, mcpToolErrorRedactionSecret) {
		t.Fatalf("tool_error text missing %q: %+v", mcpToolErrorRedactionSecret, rpcResp.Result.Content)
	}

	// Route alias /mcp/fault/401_revoked, /mcp/fault/403_scope, /mcp/fault/429, /mcp/fault/tool_error
	routeCases := []struct {
		mode          string
		wantStatus    int
		wantErrorCode string
		wantIsError   bool
	}{
		{"401_revoked", http.StatusUnauthorized, "CREDENTIAL_REVOKED", false},
		{"403_scope", http.StatusForbidden, "INSUFFICIENT_SCOPE", false},
		{"429", http.StatusTooManyRequests, "RATE_LIMITED", false},
		{"tool_error", http.StatusOK, "", true},
	}
	for _, rc := range routeCases {
		r := postJSON(t, srv.URL+"/mcp/fault/"+rc.mode, map[string]any{
			"jsonrpc": "2.0",
			"id":      99,
			"method":  "tools/call",
			"params":  map[string]any{"name": "lookup_apartment_fee", "arguments": map[string]any{}},
		}, nil)
		if r.StatusCode != rc.wantStatus {
			r.Body.Close()
			t.Fatalf("/mcp/fault/%s status = %d, want %d", rc.mode, r.StatusCode, rc.wantStatus)
		}
		if rc.wantIsError {
			var out struct {
				Result struct {
					IsError bool `json:"isError"`
				} `json:"result"`
			}
			err := json.NewDecoder(r.Body).Decode(&out)
			r.Body.Close()
			if err != nil || !out.Result.IsError {
				t.Fatalf("/mcp/fault/%s expected isError=true, err=%v out=%+v", rc.mode, err, out)
			}
		} else {
			var out struct {
				ErrorCode string `json:"errorCode"`
			}
			err := json.NewDecoder(r.Body).Decode(&out)
			r.Body.Close()
			if err != nil || out.ErrorCode != rc.wantErrorCode {
				t.Fatalf("/mcp/fault/%s errorCode = %q (err=%v), want %q", rc.mode, out.ErrorCode, err, rc.wantErrorCode)
			}
		}
	}

	// Unknown explicit fault returns 400 and does not increment mcp_faults.
	badResp := postJSON(t, srv.URL+"/mcp/fault/nonexistent", map[string]any{
		"jsonrpc": "2.0",
		"id":      100,
		"method":  "tools/call",
	}, nil)
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown fault status = %d, want 400", badResp.StatusCode)
	}

	// Total faults fired: 1 (phase=init) + 2 (phase=all 503) + 1 (header tool_error) + 4 (routeCases) = 8.
	counters := readHealthCounters(t, srv.URL)
	if counters["mcp_faults"] != 8 {
		t.Fatalf("mcp_faults = %d, want 8", counters["mcp_faults"])
	}
}

func TestMCPFaultTimeout12s_ContextAwareCancellation(t *testing.T) {
	hub, srv := newTestHub(t)
	// Confirm production default is 12s before overriding delay via query param.
	if hub.timeoutFaultDelay != 12*time.Second {
		t.Fatalf("default timeoutFaultDelay = %v, want 12s", hub.timeoutFaultDelay)
	}

	// Client cancels after 60ms against a 5000ms simulated timeout; handler must exit promptly.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()

	raw, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      7,
		"method":  "tools/call",
		"params":  map[string]any{"name": "lookup_apartment_fee", "arguments": map[string]any{}},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/mcp/fault/timeout12s?delay_ms=5000", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	elapsed := time.Since(start)
	if resp != nil {
		resp.Body.Close()
	}
	if err == nil {
		t.Fatal("expected client timeout error, got nil")
	}
	if elapsed > 1*time.Second {
		t.Fatalf("timeout12s cancel took too long: %v", elapsed)
	}

	// mcp_faults increments deterministically even when client aborts before the delay elapses.
	counters := readHealthCounters(t, srv.URL)
	if counters["mcp_faults"] != 1 {
		t.Fatalf("mcp_faults = %d, want 1 after canceled timeout12s", counters["mcp_faults"])
	}
}
