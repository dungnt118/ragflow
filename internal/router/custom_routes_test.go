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

package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"ragflow/internal/common"
	"ragflow/internal/handler"
)

func newTestRouterEngine(t *testing.T) (*gin.Engine, *[]string, *string, *string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	originalLogger := common.Logger
	common.Logger = zap.NewNop()
	t.Cleanup(func() { common.Logger = originalLogger })

	engine := gin.New()
	var (
		matchedHandlers []string
		matchedFullPath string
		matchedHandler  string
	)
	engine.Use(func(c *gin.Context) {
		matchedHandlers = append([]string(nil), c.HandlerNames()...)
		matchedFullPath = c.FullPath()
		matchedHandler = c.HandlerName()
		c.Next()
	})

	r := &Router{
		authHandler:  handler.NewAuthHandler(),
		agentHandler: &handler.AgentHandler{},
	}
	r.Setup(engine)
	return engine, &matchedHandlers, &matchedFullPath, &matchedHandler
}

func containsSubstring(items []string, needle string) bool {
	for _, item := range items {
		if strings.Contains(item, needle) {
			return true
		}
	}
	return false
}

func TestCustomBetaAuthRoutesRegistered(t *testing.T) {
	engine, matchedHandlers, matchedFullPath, matchedHandler := newTestRouterEngine(t)

	routesByKey := make(map[string]string, len(engine.Routes()))
	for _, rt := range engine.Routes() {
		routesByKey[rt.Method+" "+rt.Path] = rt.Handler
	}

	cases := []struct {
		method        string
		pattern       string
		samplePath    string
		handlerSuffix string
	}{
		{
			method:        http.MethodPut,
			pattern:       "/api/v1/chatbots/:dialog_id/sessions/:session_id/messages/:msg_id/feedback",
			samplePath:    "/api/v1/chatbots/dlg-1/sessions/sess-1/messages/msg-1/feedback",
			handlerSuffix: ".ChatbotFeedback-fm",
		},
		{
			method:        http.MethodPut,
			pattern:       "/api/v1/agentbots/:agent_id/sessions/:session_id/messages/:msg_id/feedback",
			samplePath:    "/api/v1/agentbots/agt-1/sessions/sess-1/messages/msg-1/feedback",
			handlerSuffix: ".AgentbotFeedback-fm",
		},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.pattern, func(t *testing.T) {
			registeredHandler, ok := routesByKey[tc.method+" "+tc.pattern]
			if !ok {
				t.Fatalf("route %s %s not registered in engine.Routes()", tc.method, tc.pattern)
			}
			if !strings.HasSuffix(registeredHandler, tc.handlerSuffix) {
				t.Fatalf("handler=%q, want suffix %q", registeredHandler, tc.handlerSuffix)
			}

			resp := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.samplePath, nil)
			engine.ServeHTTP(resp, req)

			if resp.Code == http.StatusNotFound || resp.Code == http.StatusUnauthorized {
				t.Fatalf("status=%d body=%s; want BetaAuthMiddleware response (HTTP 200 + code %d)", resp.Code, resp.Body.String(), common.CodeDataError)
			}
			var body struct {
				Code common.ErrorCode `json:"code"`
			}
			if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
				t.Fatalf("failed to decode beta-auth response: %v (body=%s)", err, resp.Body.String())
			}
			if resp.Code != http.StatusOK || body.Code != common.CodeDataError {
				t.Fatalf("status=%d code=%d body=%s; want HTTP 200 + code %d", resp.Code, body.Code, resp.Body.String(), common.CodeDataError)
			}
			if *matchedFullPath != tc.pattern {
				t.Fatalf("matched fullPath=%q, want %q", *matchedFullPath, tc.pattern)
			}
			if !strings.HasSuffix(*matchedHandler, tc.handlerSuffix) {
				t.Fatalf("matched handler=%q, want suffix %q", *matchedHandler, tc.handlerSuffix)
			}
			if !containsSubstring(*matchedHandlers, "BetaAuthMiddleware") {
				t.Fatalf("middleware chain=%v missing BetaAuthMiddleware", *matchedHandlers)
			}
			if !containsSubstring(*matchedHandlers, "CORSMiddleware") {
				t.Fatalf("middleware chain=%v missing CORSMiddleware", *matchedHandlers)
			}
		})
	}
}

func handlerFuncName(fn gin.HandlerFunc) string {
	return runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
}

func TestCustomV1RoutesRegisteredWithAuthAndToggleMiddleware(t *testing.T) {
	engine, matchedHandlers, matchedFullPath, matchedHandler := newTestRouterEngine(t)

	// Capture baseline middleware chain length of a plain v1 route (no Toggle*).
	baseResp := httptest.NewRecorder()
	engine.ServeHTTP(baseResp, httptest.NewRequest(http.MethodGet, "/api/v1/recent-apps", nil))
	if baseResp.Code != http.StatusUnauthorized {
		t.Fatalf("baseline GET /api/v1/recent-apps status=%d, want 401", baseResp.Code)
	}
	baseChainLen := len(*matchedHandlers)

	routesByKey := make(map[string]string, len(engine.Routes()))
	for _, rt := range engine.Routes() {
		routesByKey[rt.Method+" "+rt.Path] = rt.Handler
	}

	cases := []struct {
		method        string
		pattern       string
		samplePath    string
		handlerSuffix string
		wantToggle    func() gin.HandlerFunc
	}{
		{http.MethodGet, "/api/v1/chats/:chat_id/feedback-sessions", "/api/v1/chats/c1/feedback-sessions", ".ListChatFeedbackSessions-fm", ToggleChat},
		{http.MethodGet, "/api/v1/feedback/sessions", "/api/v1/feedback/sessions", ".ListUnifiedFeedbackSessions-fm", nil},
		{http.MethodGet, "/api/v1/datasets/embd-migration/inspect", "/api/v1/datasets/embd-migration/inspect", ".InspectLegacyEmbdIDs-fm", ToggleDataset},
		{http.MethodPost, "/api/v1/datasets/embd-migration/apply", "/api/v1/datasets/embd-migration/apply", ".ApplyLegacyEmbdMigration-fm", ToggleDataset},
		{http.MethodPost, "/api/v1/datasets/:dataset_id/documents/resync", "/api/v1/datasets/ds-1/documents/resync", ".ResyncDataset-fm", ToggleDataset},
		{http.MethodPut, "/api/v1/datasets/:dataset_id/documents/external/:source_key", "/api/v1/datasets/ds-1/documents/external/src-key-1", ".UpsertExternalDocument-fm", ToggleDataset},
		{http.MethodDelete, "/api/v1/datasets/:dataset_id/documents/external/:source_key", "/api/v1/datasets/ds-1/documents/external/src-key-1", ".DeleteExternalDocument-fm", ToggleDataset},
		{http.MethodPost, "/api/v1/datasets/:dataset_id/compilation/pause", "/api/v1/datasets/ds-1/compilation/pause", ".PauseCompilation-fm", ToggleDataset},
		{http.MethodPost, "/api/v1/datasets/:dataset_id/compilation/resume", "/api/v1/datasets/ds-1/compilation/resume", ".ResumeCompilation-fm", ToggleDataset},
		{http.MethodPost, "/api/v1/files/download", "/api/v1/files/download", ".BatchDownload-fm", ToggleFile},
		{http.MethodGet, "/api/v1/models/failover", "/api/v1/models/failover", ".GetModelFailover-fm", ToggleModel},
		{http.MethodPut, "/api/v1/models/failover", "/api/v1/models/failover", ".UpdateModelFailover-fm", ToggleModel},
		{http.MethodPost, "/api/v1/models/failover/reset", "/api/v1/models/failover/reset", ".ResetModelFailover-fm", ToggleModel},
		{http.MethodGet, "/api/v1/cache/t0/stats", "/api/v1/cache/t0/stats", ".GetT0CacheStats-fm", nil},
		{http.MethodPost, "/api/v1/cache/t0/flush", "/api/v1/cache/t0/flush", ".FlushT0Cache-fm", nil},
		{http.MethodGet, "/api/v1/system/token-usage/dashboard", "/api/v1/system/token-usage/dashboard", ".GetTokenUsageDashboard-fm", nil},
		{http.MethodGet, "/api/v1/system/token-usage/logs", "/api/v1/system/token-usage/logs", ".ListTokenUsageLogs-fm", nil},
		{http.MethodGet, "/api/v1/system/token-usage/pricing", "/api/v1/system/token-usage/pricing", ".GetTokenPricingAndBudgets-fm", nil},
		{http.MethodPut, "/api/v1/system/token-usage/pricing", "/api/v1/system/token-usage/pricing", ".SaveTokenPricing-fm", nil},
		{http.MethodDelete, "/api/v1/system/token-usage/pricing/:id", "/api/v1/system/token-usage/pricing/price-1", ".DeleteTokenPricing-fm", nil},
		{http.MethodPut, "/api/v1/system/token-usage/budget", "/api/v1/system/token-usage/budget", ".SaveTokenBudget-fm", nil},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.pattern, func(t *testing.T) {
			registeredHandler, ok := routesByKey[tc.method+" "+tc.pattern]
			if !ok {
				t.Fatalf("route %s %s not registered in engine.Routes()", tc.method, tc.pattern)
			}
			if !strings.HasSuffix(registeredHandler, tc.handlerSuffix) {
				t.Fatalf("handler=%q, want suffix %q", registeredHandler, tc.handlerSuffix)
			}

			resp := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.samplePath, nil)
			engine.ServeHTTP(resp, req)

			if resp.Code != http.StatusUnauthorized {
				t.Fatalf("status=%d body=%s; want 401 from AuthMiddleware", resp.Code, resp.Body.String())
			}
			if *matchedFullPath != tc.pattern {
				t.Fatalf("matched fullPath=%q, want %q (possible static/param routing conflict)", *matchedFullPath, tc.pattern)
			}
			if !strings.HasSuffix(*matchedHandler, tc.handlerSuffix) {
				t.Fatalf("matched handler=%q, want suffix %q", *matchedHandler, tc.handlerSuffix)
			}
			if !containsSubstring(*matchedHandlers, "AuthMiddleware") {
				t.Fatalf("middleware chain=%v missing AuthMiddleware", *matchedHandlers)
			}
			if tc.wantToggle != nil {
				wantName := handlerFuncName(tc.wantToggle())
				if !containsSubstring(*matchedHandlers, wantName) {
					t.Fatalf("middleware chain=%v missing toggle middleware %q", *matchedHandlers, wantName)
				}
				if len(*matchedHandlers) != baseChainLen+1 {
					t.Fatalf("middleware chain len=%d, want %d (base %d + 1 toggle)", len(*matchedHandlers), baseChainLen+1, baseChainLen)
				}
			} else if len(*matchedHandlers) != baseChainLen {
				t.Fatalf("middleware chain len=%d, want %d (no toggle expected; chain=%v)", len(*matchedHandlers), baseChainLen, *matchedHandlers)
			}
		})
	}
}

func TestCustomAgentRoutesRegistered(t *testing.T) {
	engine, matchedHandlers, matchedFullPath, matchedHandler := newTestRouterEngine(t)

	routesByKey := make(map[string]string, len(engine.Routes()))
	for _, rt := range engine.Routes() {
		routesByKey[rt.Method+" "+rt.Path] = rt.Handler
	}

	cases := []struct {
		method        string
		pattern       string
		samplePath    string
		handlerSuffix string
	}{
		{http.MethodPost, "/api/v1/agents/generate-by-ai", "/api/v1/agents/generate-by-ai", ".GenerateAgentByAI-fm"},
		{http.MethodPost, "/api/v1/agents/:canvas_id/versions/:version_id/rollback-live", "/api/v1/agents/c1/versions/v1/rollback-live", ".RollbackLiveVersion-fm"},
		{http.MethodGet, "/api/v1/agents/:canvas_id/feedback-sessions", "/api/v1/agents/c1/feedback-sessions", ".ListAgentFeedbackSessions-fm"},
		{http.MethodPut, "/api/v1/agents/:canvas_id/sessions/:session_id/messages/:msg_id/feedback", "/api/v1/agents/c1/sessions/s1/messages/m1/feedback", ".UpdateAgentSessionFeedback-fm"},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.pattern, func(t *testing.T) {
			registeredHandler, ok := routesByKey[tc.method+" "+tc.pattern]
			if !ok {
				t.Fatalf("route %s %s not registered in engine.Routes()", tc.method, tc.pattern)
			}
			if !strings.HasSuffix(registeredHandler, tc.handlerSuffix) {
				t.Fatalf("handler=%q, want suffix %q", registeredHandler, tc.handlerSuffix)
			}

			resp := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.samplePath, nil)
			engine.ServeHTTP(resp, req)

			if resp.Code != http.StatusUnauthorized {
				t.Fatalf("status=%d body=%s; want 401 from AuthMiddleware", resp.Code, resp.Body.String())
			}
			if *matchedFullPath != tc.pattern {
				t.Fatalf("matched fullPath=%q, want %q", *matchedFullPath, tc.pattern)
			}
			if !strings.HasSuffix(*matchedHandler, tc.handlerSuffix) {
				t.Fatalf("matched handler=%q, want suffix %q", *matchedHandler, tc.handlerSuffix)
			}
			if !containsSubstring(*matchedHandlers, "AuthMiddleware") {
				t.Fatalf("middleware chain=%v missing AuthMiddleware", *matchedHandlers)
			}
		})
	}
}

func TestCustomRoutesNilSafety(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	var nilRouter *Router
	nilRouter.registerCustomRoutes(nil, nil)
	nilRouter.registerCustomRoutes(engine.Group("/api/v1"), engine.Group("/api/v1"))

	r := &Router{}
	r.registerCustomRoutes(nil, nil)

	registerCustomAgentRoutes(nil, nil)
	registerCustomAgentRoutes(engine.Group("/api/v1/agents"), nil)
	registerCustomAgentRoutes(nil, &handler.AgentHandler{})
}

func TestPack1BUpsertAPINotRegisteredAndUpstreamRoutesPreserved(t *testing.T) {
	engine, matchedHandlers, matchedFullPath, matchedHandler := newTestRouterEngine(t)

	// PACK-1B: UPSERT_API PUT/DELETE endpoints are registered with AuthMiddleware + ToggleDataset,
	// while GET/POST on the same external path must remain 404.
	toggleName := handlerFuncName(ToggleDataset())
	for _, tc := range []struct {
		method        string
		handlerSuffix string
	}{
		{http.MethodPut, ".UpsertExternalDocument-fm"},
		{http.MethodDelete, ".DeleteExternalDocument-fm"},
	} {
		resp := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, "/api/v1/datasets/ds-1/documents/external/src-key-1", nil)
		engine.ServeHTTP(resp, req)
		if resp.Code != http.StatusUnauthorized {
			t.Fatalf("%s /api/v1/datasets/ds-1/documents/external/src-key-1 returned %d, want 401 from AuthMiddleware", tc.method, resp.Code)
		}
		if *matchedFullPath != "/api/v1/datasets/:dataset_id/documents/external/:source_key" {
			t.Fatalf("%s matched fullPath=%q, want /api/v1/datasets/:dataset_id/documents/external/:source_key", tc.method, *matchedFullPath)
		}
		if !strings.HasSuffix(*matchedHandler, tc.handlerSuffix) {
			t.Fatalf("%s matched handler=%q, want suffix %q", tc.method, *matchedHandler, tc.handlerSuffix)
		}
		if !containsSubstring(*matchedHandlers, "AuthMiddleware") {
			t.Fatalf("%s middleware chain=%v missing AuthMiddleware", tc.method, *matchedHandlers)
		}
		if !containsSubstring(*matchedHandlers, toggleName) {
			t.Fatalf("%s middleware chain=%v missing ToggleDataset (%q)", tc.method, *matchedHandlers, toggleName)
		}
	}

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		resp := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/api/v1/datasets/ds-1/documents/external/src-key-1", nil)
		engine.ServeHTTP(resp, req)
		if resp.Code != http.StatusNotFound {
			t.Fatalf("%s /api/v1/datasets/ds-1/documents/external/src-key-1 returned %d, want 404", method, resp.Code)
		}
	}

	// INV-4: Upstream chat-channels routes must stay registered on v1.
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/chat-channels"},
		{http.MethodGet, "/api/v1/chat-channels"},
		{http.MethodGet, "/api/v1/chat-channels/ch-1"},
		{http.MethodPatch, "/api/v1/chat-channels/ch-1"},
		{http.MethodDelete, "/api/v1/chat-channels/ch-1"},
		{http.MethodGet, "/api/v1/chat-channels/ch-1/runtime"},
	} {
		resp := httptest.NewRecorder()
		engine.ServeHTTP(resp, httptest.NewRequest(tc.method, tc.path, nil))
		if resp.Code != http.StatusUnauthorized {
			t.Fatalf("upstream %s %s status=%d, want 401", tc.method, tc.path, resp.Code)
		}
	}

	// INV-4: Upstream core routes with MCPDynamicAuthMiddleware must keep it intact.
	mcpProtected := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/agentbots/agt-1/completions"},
		{http.MethodPost, "/api/v1/mcp/servers"},
		{http.MethodPut, "/api/v1/mcp/servers/mcp-1"},
		{http.MethodPost, "/api/v1/mcp/servers/import"},
		{http.MethodPost, "/api/v1/mcp/servers/mcp-1/test"},
		{http.MethodPost, "/api/v1/agents/c1/run"},
		{http.MethodPost, "/api/v1/agents/c1/components/comp-1/debug"},
		{http.MethodPost, "/api/v1/agents/chat/completions"},
	}
	for _, tc := range mcpProtected {
		resp := httptest.NewRecorder()
		engine.ServeHTTP(resp, httptest.NewRequest(tc.method, tc.path, nil))
		if resp.Code == http.StatusNotFound {
			t.Fatalf("upstream %s %s returned 404", tc.method, tc.path)
		}
		if !containsSubstring(*matchedHandlers, "MCPDynamicAuthMiddleware") {
			t.Fatalf("upstream %s %s middleware chain=%v missing MCPDynamicAuthMiddleware", tc.method, tc.path, *matchedHandlers)
		}
	}
}
