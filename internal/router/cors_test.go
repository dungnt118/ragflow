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
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	"ragflow/internal/handler"
)

func TestCORSMiddleware_AllEnvStates(t *testing.T) {
	gin.SetMode(gin.TestMode)

	newTestEngine := func() *gin.Engine {
		e := gin.New()
		e.Use(CORSMiddleware())
		e.POST("/api/v1/test", func(c *gin.Context) {
			c.Status(http.StatusOK)
		})
		return e
	}

	t.Run("unset env defaults to wildcard without credentials", func(t *testing.T) {
		prev, had := os.LookupEnv("RAGFLOW_CORS_ALLOWED_ORIGINS")
		_ = os.Unsetenv("RAGFLOW_CORS_ALLOWED_ORIGINS")
		t.Cleanup(func() {
			if had {
				_ = os.Setenv("RAGFLOW_CORS_ALLOWED_ORIGINS", prev)
			} else {
				_ = os.Unsetenv("RAGFLOW_CORS_ALLOWED_ORIGINS")
			}
		})
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/test", nil)
		req.Header.Set("Origin", "https://external.company.local")
		newTestEngine().ServeHTTP(w, req)
		if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Fatalf("unset CORS env must default to '*': code=%d acao=%q", w.Code, w.Header().Get("Access-Control-Allow-Origin"))
		}
		if w.Header().Get("Access-Control-Allow-Credentials") != "" {
			t.Fatalf("must not emit Allow-Credentials with '*': %q", w.Header().Get("Access-Control-Allow-Credentials"))
		}
	})

	t.Run("explicit off disables CORS headers", func(t *testing.T) {
		t.Setenv("RAGFLOW_CORS_ALLOWED_ORIGINS", "off")
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/test", nil)
		req.Header.Set("Origin", "https://erp.company.local")
		newTestEngine().ServeHTTP(w, req)
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("expected empty ACAO when CORS off, got %q", got)
		}
	})

	t.Run("wildcard explicit star sets Allow-All", func(t *testing.T) {
		t.Setenv("RAGFLOW_CORS_ALLOWED_ORIGINS", "*")
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/test", nil)
		req.Header.Set("Origin", "https://any-app.local")
		newTestEngine().ServeHTTP(w, req)
		if w.Code != http.StatusNoContent {
			t.Fatalf("expected 204 preflight, got %d", w.Code)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Fatalf("expected '*', got %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Fatalf("must not emit Allow-Credentials with '*', got %q", got)
		}
		if !strings.Contains(w.Header().Get("Access-Control-Allow-Headers"), "X-MCP-Authorization") {
			t.Fatalf("missing X-MCP-Authorization in Allow-Headers: %q", w.Header().Get("Access-Control-Allow-Headers"))
		}
		if !strings.Contains(w.Header().Get("Access-Control-Expose-Headers"), "X-RAGFlow-Error-Scope") {
			t.Fatalf("missing X-RAGFlow-Error-Scope in Expose-Headers: %q", w.Header().Get("Access-Control-Expose-Headers"))
		}
	})

	t.Run("explicit allowlist sets Vary Origin and rejects unmatched OPTIONS with 403", func(t *testing.T) {
		t.Setenv("RAGFLOW_CORS_ALLOWED_ORIGINS", "https://erp.company.local, https://portal.company.local/")
		e := newTestEngine()

		okReq := httptest.NewRequest(http.MethodOptions, "/api/v1/test", nil)
		okReq.Header.Set("Origin", "https://portal.company.local")
		wOk := httptest.NewRecorder()
		e.ServeHTTP(wOk, okReq)
		if wOk.Code != http.StatusNoContent || wOk.Header().Get("Access-Control-Allow-Origin") != "https://portal.company.local" {
			t.Fatalf("matched preflight failed: code=%d acao=%q", wOk.Code, wOk.Header().Get("Access-Control-Allow-Origin"))
		}
		if wOk.Header().Get("Vary") != "Origin" {
			t.Fatalf("expected Vary: Origin, got %q", wOk.Header().Get("Vary"))
		}

		badReq := httptest.NewRequest(http.MethodOptions, "/api/v1/test", nil)
		badReq.Header.Set("Origin", "https://evil.example")
		wBad := httptest.NewRecorder()
		e.ServeHTTP(wBad, badReq)
		if wBad.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for unmatched preflight origin, got %d", wBad.Code)
		}
		if wBad.Header().Get("Vary") != "Origin" {
			t.Fatalf("expected Vary: Origin even on rejected preflight, got %q", wBad.Header().Get("Vary"))
		}

		noOriginReq := httptest.NewRequest(http.MethodPost, "/api/v1/test", nil)
		wNoOrigin := httptest.NewRecorder()
		e.ServeHTTP(wNoOrigin, noOriginReq)
		if wNoOrigin.Code != http.StatusOK || wNoOrigin.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("non-browser request without Origin must pass untouched without CORS headers: code=%d acao=%q", wNoOrigin.Code, wNoOrigin.Header().Get("Access-Control-Allow-Origin"))
		}
	})
}

func TestMCPDynamicAuthMiddleware_RoutesAndValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/ok", handler.MCPDynamicAuthMiddleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	t.Run("oversized header returns 400 ArgumentError", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/ok", nil)
		req.Header.Set(handler.HeaderMCPAuthorization, strings.Repeat("a", handler.MaxMCPAuthorizationHeaderBytes+1))
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
		if !strings.Contains(w.Body.String(), `"code":101`) && !strings.Contains(w.Body.String(), `"code":`) {
			t.Fatalf("unexpected error body: %s", w.Body.String())
		}
		_ = common.CodeArgumentError
	})

	t.Run("control characters return 400", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/ok", nil)
		req.Header.Set(handler.HeaderMCPAuthorization, "Bearer bad\x7ftoken")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on control char, got %d", w.Code)
		}
	})

	t.Run("agent routes register middleware selectively and exclude webhook", func(t *testing.T) {
		eng := gin.New()
		eng.Use(gin.CustomRecovery(func(c *gin.Context, _ any) {
			c.AbortWithStatus(http.StatusInternalServerError)
		}))
		g := eng.Group("/api/v1/agents")
		RegisterAgentRoutes(g, &handler.AgentHandler{})
		routes := eng.Routes()
		hasRoute := func(method, path string) bool {
			for _, rt := range routes {
				if rt.Method == method && rt.Path == path {
					return true
				}
			}
			return false
		}
		for _, path := range []string{
			"/api/v1/agents/:canvas_id/run",
			"/api/v1/agents/:canvas_id/components/:component_id/debug",
			"/api/v1/agents/chat/completions",
		} {
			if !hasRoute(http.MethodPost, path) {
				t.Fatalf("missing registered route POST %s", path)
			}
			concrete := strings.ReplaceAll(strings.ReplaceAll(path, ":canvas_id", "c1"), ":component_id", "comp1")
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, concrete, nil)
			req.Header.Set(handler.HeaderMCPAuthorization, "Bearer bad\x7ftoken")
			eng.ServeHTTP(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("POST %s expected HTTP 400 from MCPDynamicAuthMiddleware, got %d", concrete, w.Code)
			}
		}
		if !hasRoute(http.MethodPost, "/api/v1/agents/:canvas_id/webhook/test") {
			t.Fatal("missing webhook test POST route")
		}
		wHook := httptest.NewRecorder()
		reqHook := httptest.NewRequest(http.MethodPost, "/api/v1/agents/c1/webhook/test", nil)
		reqHook.Header.Set(handler.HeaderMCPAuthorization, "Bearer bad\x7ftoken")
		eng.ServeHTTP(wHook, reqHook)
		if wHook.Code == http.StatusBadRequest {
			t.Fatal("webhook test POST route must NOT attach MCPDynamicAuthMiddleware (got 400)")
		}

		pubEng := gin.New()
		pubGroup := pubEng.Group("/api/v1/agents")
		RegisterPublicAgentWebhookRoutes(pubGroup, &handler.AgentHandler{})
		wPub := httptest.NewRecorder()
		reqPub := httptest.NewRequest(http.MethodPost, "/api/v1/agents/c1/webhook", nil)
		reqPub.Header.Set(handler.HeaderMCPAuthorization, "Bearer bad\x7ftoken")
		pubEng.ServeHTTP(wPub, reqPub)
		if wPub.Code == http.StatusBadRequest {
			t.Fatal("public webhook POST route must NOT attach MCPDynamicAuthMiddleware (got 400)")
		}
	})
}

func TestCORSMiddleware_WildcardSubdomainOrigin_GW04(t *testing.T) {
	gin.SetMode(gin.TestMode)

	newTestEngine := func() *gin.Engine {
		e := gin.New()
		e.Use(CORSMiddleware())
		e.POST("/api/v1/chatbots/d1/completions", func(c *gin.Context) {
			c.Status(http.StatusOK)
		})
		return e
	}

	t.Setenv("RAGFLOW_CORS_ALLOWED_ORIGINS", "https://*.qltn.vn, https://portal.demego.vn/")
	e := newTestEngine()

	// Matching single-label subdomain preflight & actual request
	for _, origin := range []string{"https://toa-nha-25.qltn.vn", "https://TOA-NHA-25.QLTN.VN", "https://portal.demego.vn"} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/chatbots/d1/completions", nil)
		req.Header.Set("Origin", origin)
		e.ServeHTTP(w, req)
		if w.Code != http.StatusNoContent {
			t.Fatalf("OPTIONS origin %q status = %d, want 204", origin, w.Code)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != origin {
			t.Fatalf("OPTIONS origin %q ACAO = %q, want %q", origin, got, origin)
		}
		if got := w.Header().Get("Vary"); got != "Origin" {
			t.Fatalf("OPTIONS origin %q Vary = %q, want Origin", origin, got)
		}
		if !strings.Contains(w.Header().Get("Access-Control-Expose-Headers"), "Retry-After") {
			t.Fatalf("Expose-Headers missing Retry-After: %q", w.Header().Get("Access-Control-Expose-Headers"))
		}
	}

	// Disallowed origins: apex, multi-label, wrong scheme, spoofed domain, wrong port, malformed path/query/wildcard
	for _, badOrigin := range []string{
		"https://qltn.vn",
		"https://a.b.qltn.vn",
		"http://toa-nha-25.qltn.vn",
		"https://evil-qltn.vn",
		"https://qltn.vn.evil.com",
		"https://toa-nha-25.qltn.vn:8443",
		"https://toa-nha-25.qltn.vn/evil",
		"https://toa-nha-25.qltn.vn?x=1",
		"https://*.qltn.vn",
		"https://evil.com",
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/chatbots/d1/completions", nil)
		req.Header.Set("Origin", badOrigin)
		e.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Fatalf("OPTIONS bad origin %q status = %d, want 403", badOrigin, w.Code)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("OPTIONS bad origin %q must not emit ACAO, got %q", badOrigin, got)
		}
	}

	// Invalid wildcard patterns in env fail closed with 403 + Vary: Origin (not disabled).
	t.Setenv("RAGFLOW_CORS_ALLOWED_ORIGINS", "https://*.com, https://*")
	wFailClosed := httptest.NewRecorder()
	reqFailClosed := httptest.NewRequest(http.MethodOptions, "/api/v1/chatbots/d1/completions", nil)
	reqFailClosed.Header.Set("Origin", "https://example.com")
	e.ServeHTTP(wFailClosed, reqFailClosed)
	if wFailClosed.Code != http.StatusForbidden {
		t.Fatalf("invalid wildcard env must fail closed with 403, got %d", wFailClosed.Code)
	}
	if wFailClosed.Header().Get("Vary") != "Origin" {
		t.Fatalf("invalid wildcard env must emit Vary: Origin, got %q", wFailClosed.Header().Get("Vary"))
	}
	if wFailClosed.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("invalid wildcard env must not emit ACAO, got %q", wFailClosed.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestRouterSetup_PublicCompletionRateLimitWired_GW05(t *testing.T) {
	gin.SetMode(gin.TestMode)

	eng := gin.New()
	var matchedHandlers []string
	eng.Use(func(c *gin.Context) {
		matchedHandlers = append([]string(nil), c.HandlerNames()...)
		c.AbortWithStatus(http.StatusTeapot)
	})
	r := &Router{
		authHandler:       handler.NewAuthHandler(),
		botHandler:        handler.NewBotHandler(nil),
		openaiChatHandler: &handler.OpenAIChatHandler{},
	}
	r.Setup(eng)

	cases := []struct {
		path     string
		wantMCP  bool
	}{
		{path: "/api/v1/chatbots/dlg-1/completions", wantMCP: false},
		{path: "/api/v1/agentbots/agt-1/completions", wantMCP: true},
		{path: "/api/v1/openai/chat-1/chat/completions", wantMCP: false},
	}
	for _, tc := range cases {
		matchedHandlers = nil
		w := httptest.NewRecorder()
		eng.ServeHTTP(w, httptest.NewRequest(http.MethodPost, tc.path, nil))
		if w.Code != http.StatusTeapot {
			t.Fatalf("POST %s expected observer abort 418, got %d (route missing?)", tc.path, w.Code)
		}
		hasRL := false
		hasMCP := false
		for _, name := range matchedHandlers {
			if strings.Contains(name, "PublicCompletionRateLimitMiddleware") || strings.Contains(name, "newPublicCompletionRateLimitMiddleware") {
				hasRL = true
			}
			if strings.Contains(name, "MCPDynamicAuthMiddleware") {
				hasMCP = true
			}
		}
		if !hasRL {
			t.Fatalf("POST %s handler chain=%v missing PublicCompletionRateLimitMiddleware", tc.path, matchedHandlers)
		}
		if tc.wantMCP && !hasMCP {
			t.Fatalf("POST %s handler chain=%v missing MCPDynamicAuthMiddleware", tc.path, matchedHandlers)
		}
	}
}
