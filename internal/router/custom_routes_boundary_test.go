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
	"strings"
	"testing"

	"ragflow/internal/common"
)

// TestRouterSetupHasNoDuplicateMethodPathRoutesAndRegistersAll25CustomRoutes [P0]
// guards the RFX-1 thin-seam extraction across router.go, agent_routes.go, and
// custom_routes.go: no (Method, Path) pair may be registered twice across the
// entire Gin engine, and all 27 extracted custom routes (2 beta-auth + 21 v1 +
// 4 agent, including PACK-1B UPSERT_API PUT/DELETE) must exist in the compiled route table.
func TestRouterSetupHasNoDuplicateMethodPathRoutesAndRegistersAll25CustomRoutes(t *testing.T) {
	engine, _, _, _ := newTestRouterEngine(t)

	seen := make(map[string]string, len(engine.Routes()))
	for _, rt := range engine.Routes() {
		key := rt.Method + " " + rt.Path
		if prevHandler, dup := seen[key]; dup {
			t.Fatalf("duplicate route registered for %s: first=%q second=%q", key, prevHandler, rt.Handler)
		}
		seen[key] = rt.Handler
	}

	expectedCustom27 := []string{
		// 2 beta-auth custom routes
		"PUT /api/v1/chatbots/:dialog_id/sessions/:session_id/messages/:msg_id/feedback",
		"PUT /api/v1/agentbots/:agent_id/sessions/:session_id/messages/:msg_id/feedback",
		// 21 v1 custom routes
		"GET /api/v1/chats/:chat_id/feedback-sessions",
		"GET /api/v1/feedback/sessions",
		"GET /api/v1/datasets/embd-migration/inspect",
		"POST /api/v1/datasets/embd-migration/apply",
		"POST /api/v1/datasets/:dataset_id/documents/resync",
		"PUT /api/v1/datasets/:dataset_id/documents/external/:source_key",
		"DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key",
		"POST /api/v1/datasets/:dataset_id/compilation/pause",
		"POST /api/v1/datasets/:dataset_id/compilation/resume",
		"POST /api/v1/files/download",
		"GET /api/v1/models/failover",
		"PUT /api/v1/models/failover",
		"POST /api/v1/models/failover/reset",
		"GET /api/v1/cache/t0/stats",
		"POST /api/v1/cache/t0/flush",
		"GET /api/v1/system/token-usage/dashboard",
		"GET /api/v1/system/token-usage/logs",
		"GET /api/v1/system/token-usage/pricing",
		"PUT /api/v1/system/token-usage/pricing",
		"DELETE /api/v1/system/token-usage/pricing/:id",
		"PUT /api/v1/system/token-usage/budget",
		// 4 agent custom routes
		"POST /api/v1/agents/generate-by-ai",
		"POST /api/v1/agents/:canvas_id/versions/:version_id/rollback-live",
		"GET /api/v1/agents/:canvas_id/feedback-sessions",
		"PUT /api/v1/agents/:canvas_id/sessions/:session_id/messages/:msg_id/feedback",
	}

	if len(expectedCustom27) != 27 {
		t.Fatalf("expectedCustom27 invariant broken: len=%d", len(expectedCustom27))
	}
	for _, key := range expectedCustom27 {
		if _, ok := seen[key]; !ok {
			t.Fatalf("custom route %s missing from engine.Routes()", key)
		}
	}
}

// TestCustomRoutesStaticVsParamSiblingPrecedence [P0] verifies that appending
// registerCustomRoutes at the end of v1 and registerCustomAgentRoutes at the
// end of RegisterAgentRoutes never causes static custom paths and parameterized
// core paths to shadow each other during live Gin dispatch.
func TestCustomRoutesStaticVsParamSiblingPrecedence(t *testing.T) {
	engine, _, matchedFullPath, matchedHandler := newTestRouterEngine(t)

	cases := []struct {
		name         string
		method       string
		requestPath  string
		wantPattern  string
		wantHandler  string
		wantHTTPCode int
	}{
		{
			name:         "custom static dataset migration inspect",
			method:       http.MethodGet,
			requestPath:  "/api/v1/datasets/embd-migration/inspect",
			wantPattern:  "/api/v1/datasets/embd-migration/inspect",
			wantHandler:  ".InspectLegacyEmbdIDs-fm",
			wantHTTPCode: http.StatusUnauthorized,
		},
		{
			name:         "core param dataset detail stays unshadowed",
			method:       http.MethodGet,
			requestPath:  "/api/v1/datasets/ds-999",
			wantPattern:  "/api/v1/datasets/:dataset_id",
			wantHandler:  ".GetDataset-fm",
			wantHTTPCode: http.StatusUnauthorized,
		},
		{
			name:         "custom static agent generate-by-ai",
			method:       http.MethodPost,
			requestPath:  "/api/v1/agents/generate-by-ai",
			wantPattern:  "/api/v1/agents/generate-by-ai",
			wantHandler:  ".GenerateAgentByAI-fm",
			wantHTTPCode: http.StatusUnauthorized,
		},
		{
			name:         "core param agent detail stays unshadowed",
			method:       http.MethodGet,
			requestPath:  "/api/v1/agents/canvas-999",
			wantPattern:  "/api/v1/agents/:canvas_id",
			wantHandler:  ".GetAgent-fm",
			wantHTTPCode: http.StatusUnauthorized,
		},
		{
			name:         "custom models failover",
			method:       http.MethodGet,
			requestPath:  "/api/v1/models/failover",
			wantPattern:  "/api/v1/models/failover",
			wantHandler:  ".GetModelFailover-fm",
			wantHTTPCode: http.StatusUnauthorized,
		},
		{
			name:         "core models groups stays unshadowed",
			method:       http.MethodPost,
			requestPath:  "/api/v1/models/groups",
			wantPattern:  "/api/v1/models/groups",
			wantHandler:  ".CreateModelGroup-fm",
			wantHTTPCode: http.StatusUnauthorized,
		},
		{
			name:         "custom external document upsert PUT",
			method:       http.MethodPut,
			requestPath:  "/api/v1/datasets/ds-1/documents/external/src-key-1",
			wantPattern:  "/api/v1/datasets/:dataset_id/documents/external/:source_key",
			wantHandler:  ".UpsertExternalDocument-fm",
			wantHTTPCode: http.StatusUnauthorized,
		},
		{
			name:         "core param document metadata config PUT stays unshadowed",
			method:       http.MethodPut,
			requestPath:  "/api/v1/datasets/ds-1/documents/doc-1/metadata/config",
			wantPattern:  "/api/v1/datasets/:dataset_id/documents/:document_id/metadata/config",
			wantHandler:  ".UpdateDocumentMetadataConfig-fm",
			wantHTTPCode: http.StatusUnauthorized,
		},
		{
			name:         "custom external document delete DELETE",
			method:       http.MethodDelete,
			requestPath:  "/api/v1/datasets/ds-1/documents/external/src-key-1",
			wantPattern:  "/api/v1/datasets/:dataset_id/documents/external/:source_key",
			wantHandler:  ".DeleteExternalDocument-fm",
			wantHTTPCode: http.StatusUnauthorized,
		},
		{
			name:         "core param document chunks DELETE stays unshadowed",
			method:       http.MethodDelete,
			requestPath:  "/api/v1/datasets/ds-1/documents/doc-1/chunks",
			wantPattern:  "/api/v1/datasets/:dataset_id/documents/:document_id/chunks",
			wantHandler:  ".RemoveChunks-fm",
			wantHTTPCode: http.StatusUnauthorized,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.requestPath, nil)
			engine.ServeHTTP(resp, req)

			if resp.Code != tc.wantHTTPCode {
				t.Fatalf("%s %s status=%d body=%s, want %d", tc.method, tc.requestPath, resp.Code, resp.Body.String(), tc.wantHTTPCode)
			}
			if *matchedFullPath != tc.wantPattern {
				t.Fatalf("matched pattern=%q, want %q", *matchedFullPath, tc.wantPattern)
			}
			if !strings.HasSuffix(*matchedHandler, tc.wantHandler) {
				t.Fatalf("matched handler=%q, want suffix %q", *matchedHandler, tc.wantHandler)
			}
		})
	}
}

// TestCustomRoutesWrongMethodsAndPack1BReturnJSON404 [P1] verifies that wrong
// HTTP verbs on custom routes (including GET/POST on PACK-1B UPSERT_API path)
// fall through to handler.HandleNoRoute with structured JSON HTTP 404, while
// PUT/DELETE on UPSERT_API are registered behind AuthMiddleware + ToggleDataset.
func TestCustomRoutesWrongMethodsAndPack1BReturnJSON404(t *testing.T) {
	engine, matchedHandlers, _, _ := newTestRouterEngine(t)

	cases := []struct {
		method string
		path   string
	}{
		// Wrong methods on custom routes (must not match any parameterized sibling)
		{http.MethodDelete, "/api/v1/cache/t0/stats"},
		{http.MethodPost, "/api/v1/system/token-usage/dashboard"},
		{http.MethodPut, "/api/v1/files/download"},
		{http.MethodPatch, "/api/v1/agents/generate-by-ai"},
		{http.MethodDelete, "/api/v1/models/failover"},
		{http.MethodPost, "/api/v1/feedback/sessions"},
		// Wrong methods on PACK-1B UPSERT_API path must return JSON 404
		{http.MethodGet, "/api/v1/datasets/ds-1/documents/external/src-key-1"},
		{http.MethodPost, "/api/v1/datasets/ds-1/documents/external/src-key-1"},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			resp := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, nil)
			engine.ServeHTTP(resp, req)

			if resp.Code != http.StatusNotFound {
				t.Fatalf("%s %s status=%d body=%s, want 404", tc.method, tc.path, resp.Code, resp.Body.String())
			}
			var body struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
				t.Fatalf("expected JSON 404 from HandleNoRoute, decode err=%v body=%s", err, resp.Body.String())
			}
			if body.Code != http.StatusNotFound || !strings.Contains(body.Message, tc.path) {
				t.Fatalf("unexpected 404 payload: %+v", body)
			}
		})
	}

	// PUT and DELETE on PACK-1B UPSERT_API must be registered with AuthMiddleware + ToggleDataset.
	toggleName := handlerFuncName(ToggleDataset())
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		resp := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/api/v1/datasets/ds-1/documents/external/src-key-1", nil)
		engine.ServeHTTP(resp, req)
		if resp.Code != http.StatusUnauthorized {
			t.Fatalf("%s /api/v1/datasets/ds-1/documents/external/src-key-1 status=%d body=%s, want 401", method, resp.Code, resp.Body.String())
		}
		if !containsSubstring(*matchedHandlers, "AuthMiddleware") {
			t.Fatalf("%s middleware chain=%v missing AuthMiddleware", method, *matchedHandlers)
		}
		if !containsSubstring(*matchedHandlers, toggleName) {
			t.Fatalf("%s middleware chain=%v missing ToggleDataset (%q)", method, *matchedHandlers, toggleName)
		}
	}
}

// TestCustomRoutesCORSAndAuthHeadersStayIntact [P1] confirms CORSMiddleware
// applies consistently to custom routes across both beta-auth and v1 groups.
func TestCustomRoutesCORSAndAuthHeadersStayIntact(t *testing.T) {
	engine, _, _, _ := newTestRouterEngine(t)

	cases := []struct {
		name     string
		method   string
		path     string
		wantCode int
	}{
		{
			name:     "preflight on custom v1 token-usage route",
			method:   http.MethodOptions,
			path:     "/api/v1/system/token-usage/dashboard",
			wantCode: http.StatusNoContent,
		},
		{
			name:     "preflight on custom beta-auth chatbot feedback route",
			method:   http.MethodOptions,
			path:     "/api/v1/chatbots/dlg-1/sessions/sess-1/messages/msg-1/feedback",
			wantCode: http.StatusNoContent,
		},
		{
			name:     "beta-auth PUT feedback emits JSON CodeDataError",
			method:   http.MethodPut,
			path:     "/api/v1/chatbots/dlg-1/sessions/sess-1/messages/msg-1/feedback",
			wantCode: http.StatusOK,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Origin", "http://localhost:3060")
			engine.ServeHTTP(resp, req)

			if resp.Code != tc.wantCode {
				t.Fatalf("%s %s status=%d body=%s, want %d", tc.method, tc.path, resp.Code, resp.Body.String(), tc.wantCode)
			}
			if got := resp.Header().Get("Access-Control-Allow-Origin"); got == "" {
				t.Fatalf("%s %s missing Access-Control-Allow-Origin header", tc.method, tc.path)
			}
			if tc.method == http.MethodPut {
				var body struct {
					Code common.ErrorCode `json:"code"`
				}
				if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode beta-auth body: %v", err)
				}
				if body.Code != common.CodeDataError {
					t.Fatalf("beta-auth code=%d, want %d", body.Code, common.CodeDataError)
				}
			}
		})
	}
}
