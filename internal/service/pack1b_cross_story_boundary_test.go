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

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"ragflow/internal/agent/canvas"
	"ragflow/internal/common"
	"ragflow/internal/entity"
	extgateway "ragflow/internal/ext/gateway"
	extmcp "ragflow/internal/ext/mcp"
	extscope "ragflow/internal/ext/scope"
	mcpclient "ragflow/internal/mcp/client"
)

func TestPack1B_S1_S5_EmbedWebScopeLockWithDynamicMCP401AndT0Bypass(t *testing.T) {
	t.Setenv("RAGFLOW_T0_CACHE_ENABLED", "true")

	const secretToken = "eyJhbGciOiJIUzI1NiJ9.pack1b-cross-story-secret.sig999"

	// 1. S1: Server DSL scope lock under public embed_web rejects userInput override
	// and uses fallback dataset_ids collected from DSL components.
	dsl := map[string]any{
		"globals": map[string]any{
			"locked_doc_ids":          []any{"doc-server-1", "doc-server-2"},
			"strict_metadata_scope":   true,
			"locked_meta_data_filter": map[string]any{"logic": "and", "conditions": []any{map[string]any{"name": "dept", "comparison_operator": "is", "value": "ops"}}},
		},
		"components": map[string]any{
			"ret_1": map[string]any{
				"obj": map[string]any{
					"params": map[string]any{
						"dataset_ids": []any{"kb-dsl-fallback-1"},
					},
				},
			},
		},
	}

	root := map[string]any{}
	extscope.PopulateRootScopeFromDSL(root, dsl)

	maliciousUserInput := map[string]any{
		"locked_doc_ids":        []any{"doc-attacker-999"},
		"strict_metadata_scope": false,
	}

	var observedKBIDs []string
	evalMeta := func(_ context.Context, _ map[string]any, kbIDs []string) []string {
		observedKBIDs = append([]string(nil), kbIDs...)
		return []string{"doc-server-2", "doc-unlisted-3"}
	}

	baseCtx := extscope.WithEmbedWeb(context.Background(), true)
	scopedCtx := extscope.ResolveAgentEnforcedDocScope(baseCtx, root, dsl, maliciousUserInput, evalMeta)

	if len(observedKBIDs) != 1 || observedKBIDs[0] != "kb-dsl-fallback-1" {
		t.Fatalf("expected fallback dataset_ids [kb-dsl-fallback-1], got %v", observedKBIDs)
	}
	enforced, hasScope := common.EnforcedDocScopeFromContext(scopedCtx)
	if !hasScope {
		t.Fatal("expected enforced doc scope on context")
	}
	if len(enforced) != 1 || enforced[0] != "doc-server-2" {
		t.Fatalf("expected intersected server scope [doc-server-2] (ignoring userInput), got %v", enforced)
	}

	// Strict metadata scope with zero matches must fail closed to empty slice.
	emptyEval := func(_ context.Context, _ map[string]any, _ []string) []string {
		return []string{extscope.NoMatchDocIDSentinel}
	}
	failClosedCtx := extscope.ResolveAgentEnforcedDocScope(baseCtx, root, dsl, maliciousUserInput, emptyEval)
	closedScope, closedOK := common.EnforcedDocScopeFromContext(failClosedCtx)
	if !closedOK || len(closedScope) != 0 {
		t.Fatalf("expected fail-closed empty scope when strict metadata yields no match, got ok=%v scope=%v", closedOK, closedScope)
	}

	// 2. S5: Runtime X-MCP-Authorization on the same scoped context bypasses T0 cache.
	chat := &entity.Chat{ID: "chat-pack1b-cross", TenantID: "tenant-pack1b"}
	messages := []map[string]interface{}{
		{"role": "user", "content": "tra cuu cong no thang 12"},
	}
	if !t0Eligible(scopedCtx, chat, messages, nil, false, "", false, nil) {
		t.Fatal("expected t0Eligible=true before attaching runtime MCP auth")
	}

	authCtx := mcpclient.WithRuntimeAuth(scopedCtx, "Bearer "+secretToken)
	if t0Eligible(authCtx, chat, messages, nil, false, "", false, nil) {
		t.Fatal("expected t0Eligible=false when runtime MCP auth is present")
	}

	// 3. S5: Dynamic 401 TOKEN_EXPIRED & CREDENTIAL_REVOKED return graceful fallback
	// with nil error, emit strict SSE JSON frames, and never leak the bearer token.
	cases := []struct {
		name       string
		rawErr     error
		wantEvent  string
		wantCode   string
		wantAction string
	}{
		{
			name: "token_expired",
			rawErr: &mcpclient.UpstreamAuthError{
				StatusCode: http.StatusUnauthorized,
				ErrorCode:  "TOKEN_EXPIRED",
				Method:     "tools/call",
			},
			wantEvent:  extmcp.EventAuthExpired,
			wantCode:   "TOKEN_EXPIRED",
			wantAction: "auth_expired",
		},
		{
			name: "credential_revoked",
			rawErr: &mcpclient.UpstreamAuthError{
				StatusCode: http.StatusUnauthorized,
				ErrorCode:  "CREDENTIAL_REVOKED",
				Method:     "tools/call",
			},
			wantEvent:  extmcp.EventAuthCleared,
			wantCode:   "CREDENTIAL_REVOKED",
			wantAction: "auth_cleared",
		},
	}

	policy := mcpclient.AuthPolicy{Mode: mcpclient.AuthModeDynamic}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			events := make(chan canvas.RunEvent, 2)
			emitCtx := extmcp.WithAuthSignalEmitter(authCtx, func(typ, data string) {
				canvas.PushEvent(context.Background(), events, canvas.RunEvent{
					Type:      typ,
					Data:      data,
					MessageID: "msg-cross-1",
					SessionID: "sess-cross-1",
					CreatedAt: time.Now().Unix(),
				})
			})

			text, err := extmcp.HandleCallError(emitCtx, "qltn_lookup_bill", policy, tc.rawErr)
			if err != nil {
				t.Fatalf("HandleCallError returned unexpected error: %v", err)
			}
			if !strings.Contains(text, "[MCP_FALLBACK]") || !strings.Contains(text, tc.wantAction) || !strings.Contains(strings.ToLower(text), "unavailable") {
				t.Fatalf("unexpected fallback text: %q", text)
			}
			if strings.Contains(text, secretToken) {
				t.Fatalf("token leaked into fallback text: %q", text)
			}

			var ev canvas.RunEvent
			select {
			case ev = <-events:
			default:
				t.Fatalf("expected SSE event %q to be emitted", tc.wantEvent)
			}

			rec := httptest.NewRecorder()
			if err := WriteChatbotRunEvent(rec, ev); err != nil {
				t.Fatalf("WriteChatbotRunEvent failed: %v", err)
			}
			body := rec.Body.String()
			if strings.Contains(body, secretToken) {
				t.Fatalf("token leaked into SSE frame: %q", body)
			}
			rawJSON := strings.TrimPrefix(strings.TrimSpace(body), "data:")
			var frame map[string]any
			if err := json.Unmarshal([]byte(rawJSON), &frame); err != nil {
				t.Fatalf("unmarshal SSE frame %q: %v", rawJSON, err)
			}
			if frame["event"] != tc.wantEvent {
				t.Fatalf("SSE event = %v, want %q", frame["event"], tc.wantEvent)
			}
			dataMap, ok := frame["data"].(map[string]any)
			if !ok {
				t.Fatalf("SSE data is not JSON object: %T", frame["data"])
			}
			if dataMap["error_code"] != tc.wantCode || dataMap["tool"] != "qltn_lookup_bill" {
				t.Fatalf("unexpected SSE data payload: %+v", dataMap)
			}
		})
	}
}

func TestPack1B_S3_GatewayWildcardOriginAndRateLimit429(t *testing.T) {
	if extgateway.MaxAllowedParentOrigins != 500 {
		t.Fatalf("MaxAllowedParentOrigins = %d, want 500", extgateway.MaxAllowedParentOrigins)
	}

	patterns := []string{"https://*.qltn.vn"}
	originCases := []struct {
		origin string
		want   bool
	}{
		{"https://tenant-a.qltn.vn", true},
		{"https://bql01.qltn.vn", true},
		{"https://qltn.vn", false},
		{"https://a.b.qltn.vn", false},
		{"http://tenant-a.qltn.vn", false},
		{"https://tenant-a.qltn.vn:8443", false},
		{"https://*.qltn.vn", false},
		{"https://evil-qltn.vn", false},
	}
	for _, tc := range originCases {
		if got := extgateway.MatchStrictOriginList(patterns, tc.origin); got != tc.want {
			t.Errorf("MatchStrictOriginList(%v, %q) = %v, want %v", patterns, tc.origin, got, tc.want)
		}
	}

	t.Setenv(extgateway.EnvPublicRateLimitEnabled, "true")
	t.Setenv(extgateway.EnvPublicRateLimitRPM, "60")
	t.Setenv(extgateway.EnvPublicRateLimitBurst, "2")

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST(
		"/api/v1/chatbots/:dialog_id/completions",
		extgateway.PublicCompletionRateLimitMiddleware("chatbot"),
		func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"code": 0})
		},
	)

	send := func(remoteAddr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/chatbots/dlg-pack1b/completions", bytes.NewBufferString(`{}`))
		req.RemoteAddr = remoteAddr
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	for i := 1; i <= 2; i++ {
		rec := send("198.51.100.10:12345")
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d from IP A: status = %d, want 200", i, rec.Code)
		}
	}

	rec429 := send("198.51.100.10:12345")
	if rec429.Code != http.StatusTooManyRequests {
		t.Fatalf("3rd burst request from IP A: status = %d, want 429", rec429.Code)
	}
	retryAfter, err := strconv.Atoi(strings.TrimSpace(rec429.Header().Get("Retry-After")))
	if err != nil || retryAfter < 1 {
		t.Fatalf("expected positive integer Retry-After header on 429, got %q (err=%v)", rec429.Header().Get("Retry-After"), err)
	}

	// Independent client IP on the same dialog_id must still have its own bucket.
	recOtherIP := send("198.51.100.20:54321")
	if recOtherIP.Code != http.StatusOK {
		t.Fatalf("request from IP B: status = %d, want 200", recOtherIP.Code)
	}
}

func TestPack1B_S4_Mode5DefaultTokenBudget64KAndEnvOverride(t *testing.T) {
	// S4: Mode 5 default token budget lowered to 64_000 while keeping env override intact.
	if defaultAgenticTokenBudget != 64000 {
		t.Fatalf("defaultAgenticTokenBudget = %d, want 64000", defaultAgenticTokenBudget)
	}
	t.Setenv(common.EnvAgenticTokenBudget, "")
	if got := resolveAgenticTokenBudget(); got != 64000 {
		t.Fatalf("resolveAgenticTokenBudget() unset = %d, want 64000", got)
	}
	t.Setenv(common.EnvAgenticTokenBudget, "128000")
	if got := resolveAgenticTokenBudget(); got != 128000 {
		t.Fatalf("resolveAgenticTokenBudget() override = %d, want 128000", got)
	}
}
