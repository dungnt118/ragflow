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

package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"

	"ragflow/internal/agent/canvas"
	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/permission"
	"ragflow/internal/permission/testsupport"
	"ragflow/internal/service"
)

type originParityStubBotService struct {
	stubBotService
	cfg            *entity.WidgetAuthConfig
	called         atomic.Int32
	feedbackCalled atomic.Int32
}

func (s *originParityStubBotService) AgentbotInputsForRelease(
	ctx context.Context, agentID string, release bool,
) (*service.AgentbotInputsPayload, common.ErrorCode, error) {
	return &service.AgentbotInputsPayload{
		Title:            "Agent",
		Prologue:         "Hi",
		Mode:             "conversational",
		Inputs:           map[string]any{},
		WidgetAuthConfig: s.cfg,
	}, common.CodeSuccess, nil
}

func (s *originParityStubBotService) BotWidgetAuthConfig(
	ctx context.Context, id string, isAgent bool, rawRelease string,
) *entity.WidgetAuthConfig {
	return s.cfg
}

func (s *originParityStubBotService) ChatbotFeedbackConfig(ctx context.Context, dialogID string) *entity.FeedbackConfig {
	return nil
}

func (s *originParityStubBotService) AgentbotFeedbackConfig(ctx context.Context, agentID string) *entity.FeedbackConfig {
	return nil
}

func (s *originParityStubBotService) ChatbotFeedback(
	ctx context.Context, dialogID, sessionID, msgID string, req map[string]interface{},
) (map[string]interface{}, common.ErrorCode, error) {
	s.feedbackCalled.Add(1)
	return map[string]interface{}{"ok": true}, common.CodeSuccess, nil
}

func (s *originParityStubBotService) AgentbotFeedback(
	ctx context.Context, agentID, sessionID, msgID string, req map[string]interface{},
) (map[string]interface{}, common.ErrorCode, error) {
	s.feedbackCalled.Add(1)
	return map[string]interface{}{"ok": true}, common.CodeSuccess, nil
}

func TestBotHandler_WildcardOriginParityAll7Endpoints_GW04(t *testing.T) {
	gin.SetMode(gin.TestMode)

	strictCfg := &entity.WidgetAuthConfig{
		StrictOriginCheck:    true,
		AllowedParentOrigins: []string{"https://*.qltn.vn"},
	}

	newEngine := func() (*gin.Engine, *originParityStubBotService) {
		stub := &originParityStubBotService{cfg: strictCfg}
		stub.chatbotInfoFn = func(ctx context.Context, dialogID string) (string, string, string, string, bool, common.ErrorCode, error) {
			stub.called.Add(1)
			return "ChatBot", "", "Hi", "gpt-4", false, common.CodeSuccess, nil
		}
		stub.chatbotCompleteFn = func(ctx context.Context, dialogID string, req service.ChatbotCompletionRequest) (<-chan service.ChatbotSSEFrame, common.ErrorCode, error) {
			stub.called.Add(1)
			ch := make(chan service.ChatbotSSEFrame, 2)
			ch <- service.ChatbotSSEFrame{Data: "ok", SessionID: "s1"}
			ch <- service.ChatbotSSEFrame{Done: true}
			close(ch)
			return ch, common.CodeSuccess, nil
		}
		stub.agentbotCompleteFn = func(ctx context.Context, agentID string, req service.AgentbotCompletionRequest) (<-chan canvas.RunEvent, common.ErrorCode, error) {
			stub.called.Add(1)
			ch := make(chan canvas.RunEvent, 1)
			ch <- canvas.RunEvent{Type: "done"}
			close(ch)
			return ch, common.CodeSuccess, nil
		}
		stub.agentbotLogsFn = func(ctx context.Context, agentID, messageID string) (map[string]any, common.ErrorCode, error) {
			stub.called.Add(1)
			return map[string]any{"trace": "ok"}, common.CodeSuccess, nil
		}

		h := &BotHandler{botService: stub}
		eng := gin.New()
		eng.Use(func(c *gin.Context) {
			c.Set("user", &entity.User{ID: "u1"})
			c.Next()
		})
		eng.GET("/api/v1/chatbots/:dialog_id/info", h.ChatbotInfo)
		eng.POST("/api/v1/chatbots/:dialog_id/completions", h.ChatbotCompletion)
		eng.PUT("/api/v1/chatbots/:dialog_id/sessions/:session_id/messages/:msg_id/feedback", h.ChatbotFeedback)
		eng.GET("/api/v1/agentbots/:agent_id/inputs", h.AgentbotInputs)
		eng.POST("/api/v1/agentbots/:agent_id/completions", h.AgentbotCompletion)
		eng.GET("/api/v1/agentbots/:agent_id/logs/:message_id", h.GetAgentbotLogs)
		eng.PUT("/api/v1/agentbots/:agent_id/sessions/:session_id/messages/:msg_id/feedback", h.AgentbotFeedback)
		return eng, stub
	}

	endpoints := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "ChatbotInfo", method: http.MethodGet, path: "/api/v1/chatbots/d1/info"},
		{name: "ChatbotCompletion", method: http.MethodPost, path: "/api/v1/chatbots/d1/completions", body: `{"question":"hi"}`},
		{name: "ChatbotFeedback", method: http.MethodPut, path: "/api/v1/chatbots/d1/sessions/s1/messages/m1/feedback", body: `{"thumbup":true}`},
		{name: "AgentbotInputs", method: http.MethodGet, path: "/api/v1/agentbots/a1/inputs"},
		{name: "AgentbotCompletion", method: http.MethodPost, path: "/api/v1/agentbots/a1/completions", body: `{"question":"hi"}`},
		{name: "GetAgentbotLogs", method: http.MethodGet, path: "/api/v1/agentbots/a1/logs/m1"},
		{name: "AgentbotFeedback", method: http.MethodPut, path: "/api/v1/agentbots/a1/sessions/s1/messages/m1/feedback", body: `{"thumbup":true}`},
	}

	for _, ep := range endpoints {
		t.Run(ep.name+"_allowed_wildcard_origin", func(t *testing.T) {
			eng, _ := newEngine()
			for _, hdr := range []struct{ key, val string }{
				{"Origin", "https://toa-nha-25.qltn.vn"},
				{"Referer", "https://TOA-NHA-25.QLTN.VN/widget/embed"},
			} {
				w := httptest.NewRecorder()
				req := httptest.NewRequest(ep.method, ep.path, strings.NewReader(ep.body))
				if ep.body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
				req.Header.Set(hdr.key, hdr.val)
				eng.ServeHTTP(w, req)
				if w.Code != http.StatusOK {
					t.Fatalf("%s with %s=%q status=%d, want 200; body=%s", ep.name, hdr.key, hdr.val, w.Code, w.Body.String())
				}
			}
		})

		t.Run(ep.name+"_rejected_origins_403_before_service", func(t *testing.T) {
			for _, badOrigin := range []string{
				"",
				"https://evil.com",
				"http://toa-nha-25.qltn.vn",
				"https://qltn.vn",
				"https://a.b.qltn.vn",
				"https://toa-nha-25.qltn.vn:8443",
			} {
				eng, stub := newEngine()
				w := httptest.NewRecorder()
				req := httptest.NewRequest(ep.method, ep.path, strings.NewReader(ep.body))
				if ep.body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
				if badOrigin != "" {
					req.Header.Set("Origin", badOrigin)
				}
				eng.ServeHTTP(w, req)
				if w.Code != http.StatusForbidden {
					t.Fatalf("%s origin=%q status=%d, want 403; body=%s", ep.name, badOrigin, w.Code, w.Body.String())
				}
				if stub.called.Load() != 0 || stub.feedbackCalled.Load() != 0 {
					t.Fatalf("%s origin=%q must reject before invoking service (called=%d fb=%d)", ep.name, badOrigin, stub.called.Load(), stub.feedbackCalled.Load())
				}
			}
		})
	}
}

func TestBotHandler_ChatbotCompletionAndInfoEnforceBotScope_GW04(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var called atomic.Int32
	stub := &stubBotService{
		chatbotInfoFn: func(ctx context.Context, dialogID string) (string, string, string, string, bool, common.ErrorCode, error) {
			called.Add(1)
			return "Bot", "", "", "gpt-4", false, common.CodeSuccess, nil
		},
		chatbotCompleteFn: func(ctx context.Context, dialogID string, req service.ChatbotCompletionRequest) (<-chan service.ChatbotSSEFrame, common.ErrorCode, error) {
			called.Add(1)
			ch := make(chan service.ChatbotSSEFrame)
			close(ch)
			return ch, common.CodeSuccess, nil
		},
	}
	h := &BotHandler{botService: stub}
	eng := gin.New()
	eng.Use(func(c *gin.Context) {
		c.Set("user", &entity.User{ID: "u1"})
		c.Set("agent_id", "dialog-allowed")
		c.Next()
	})
	eng.GET("/api/v1/chatbots/:dialog_id/info", h.ChatbotInfo)
	eng.POST("/api/v1/chatbots/:dialog_id/completions", h.ChatbotCompletion)

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/chatbots/dialog-other/info", ""},
		{http.MethodPost, "/api/v1/chatbots/dialog-other/completions", `{"question":"hi"}`},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		eng.ServeHTTP(w, req)
		if got := w.Header().Get("X-RAGFlow-Error-Scope"); got != "public_bot_scope" {
			t.Fatalf("%s %s missing X-RAGFlow-Error-Scope=public_bot_scope, got %q", tc.method, tc.path, got)
		}
		var resp struct {
			Code common.ErrorCode `json:"code"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if resp.Code != common.CodeUnauthorized {
			t.Fatalf("%s %s code=%d, want 401", tc.method, tc.path, resp.Code)
		}
	}
	if called.Load() != 0 {
		t.Fatalf("mismatched scope must abort before calling service, called=%d", called.Load())
	}
}

func TestBotService_WidgetAuthConfigAndChatPromptValidation_SQLite(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := setupHandlerAgentsTestDB(t)
	if err := db.AutoMigrate(&entity.Chat{}, &entity.Tenant{}); err != nil {
		t.Fatalf("migrate Chat/Tenant: %v", err)
	}
	prevDB := dao.DB
	dao.DB = db
	t.Cleanup(func() { dao.DB = prevDB })

	if err := testsupport.PrepareEnterprisePermissionFixture(db, "tenant-gw", "tenant-gw"); err != nil {
		t.Fatalf("PrepareEnterprisePermissionFixture: %v", err)
	}

	name := "QLTN Bot"
	validStatus := string(entity.StatusValid)
	dialog := &entity.Chat{
		ID:         "dlg-gw-1",
		UserID:     "tenant-gw",
		TenantID:   "tenant-gw",
		Name:       &name,
		Status:     &validStatus,
		LLMSetting: entity.JSONMap{},
		KBIDs:      entity.JSONSlice{},
		PromptConfig: entity.JSONMap{
			"prologue": "Xin chao",
			"widget_auth_config": map[string]any{
				"dynamic_mcp_auth_enabled": true,
				"strict_origin_check":      true,
				"allowed_parent_origins":   []string{"https://*.qltn.vn"},
				"stream_tool_narration":    false,
				"tool_narration_prompt":    "secret prompt",
			},
		},
	}
	if err := db.Create(dialog).Error; err != nil {
		t.Fatalf("create dialog: %v", err)
	}

	title := "QLTN Agent"
	canvasRow := &entity.UserCanvas{
		ID:          "agt-gw-1",
		UserID:      "tenant-gw",
		Title:       &title,
		CanvasType:  new(string),
		DSL: entity.JSONMap{
			"widget_auth_config": map[string]any{
				"strict_origin_check":    true,
				"allowed_parent_origins": []string{"https://*.qltn.vn"},
			},
		},
	}
	*canvasRow.CanvasType = "agent"
	if err := db.Create(canvasRow).Error; err != nil {
		t.Fatalf("create canvas: %v", err)
	}

	botSvc := service.NewBotService(nil)
	ctx := permission.WithIdentity(context.Background(), "tenant-gw", "tenant-gw")

	// 1. Real BotService.ChatbotWidgetAuthConfig loads & strips private prompt
	cfg := botSvc.ChatbotWidgetAuthConfig(ctx, "dlg-gw-1")
	if cfg == nil || !cfg.StrictOriginCheck || cfg.ToolNarrationPrompt != "" {
		t.Fatalf("unexpected ChatbotWidgetAuthConfig: %+v", cfg)
	}
	if len(cfg.AllowedParentOrigins) != 1 || cfg.AllowedParentOrigins[0] != "https://*.qltn.vn" {
		t.Fatalf("unexpected allowed origins: %+v", cfg.AllowedParentOrigins)
	}

	// 2. Unauthorized foreign tenant returns nil (no existence oracle)
	foreignCtx := permission.WithIdentity(context.Background(), "other-user", "other-tenant")
	if got := botSvc.ChatbotWidgetAuthConfig(foreignCtx, "dlg-gw-1"); got != nil {
		t.Fatalf("foreign tenant expected nil config, got %+v", got)
	}

	// 3. Agentbot ?release=true with no released version falls back to draft (no fail-open bypass)
	agentCfg := botSvc.BotWidgetAuthConfig(ctx, "agt-gw-1", true, "true")
	if agentCfg == nil || !agentCfg.StrictOriginCheck {
		t.Fatalf("expected fallback to draft strict config when no release exists, got %+v", agentCfg)
	}

	// 4. End-to-end BotHandler.ChatbotInfo with real BotService
	h := NewBotHandler(botSvc)
	eng := gin.New()
	eng.Use(func(c *gin.Context) {
		c.Set("user", &entity.User{ID: "tenant-gw"})
		c.Request = c.Request.WithContext(permission.WithIdentity(c.Request.Context(), "tenant-gw", "tenant-gw"))
		c.Next()
	})
	eng.GET("/api/v1/chatbots/:dialog_id/info", h.ChatbotInfo)

	wOk := httptest.NewRecorder()
	reqOk := httptest.NewRequest(http.MethodGet, "/api/v1/chatbots/dlg-gw-1/info", nil)
	reqOk.Header.Set("Origin", "https://toa-nha-25.qltn.vn")
	eng.ServeHTTP(wOk, reqOk)
	if wOk.Code != http.StatusOK {
		t.Fatalf("real ChatbotInfo valid wildcard origin status=%d, want 200; body=%s", wOk.Code, wOk.Body.String())
	}

	wBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/chatbots/dlg-gw-1/info", nil)
	reqBad.Header.Set("Origin", "https://evil.com")
	eng.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusForbidden {
		t.Fatalf("real ChatbotInfo evil origin status=%d, want 403; body=%s", wBad.Code, wBad.Body.String())
	}

	// 5. ChatService.PatchChat validates prompt_config["widget_auth_config"]
	chatSvc := service.NewChatService()
	_, err := chatSvc.PatchChat(ctx, "dlg-gw-1", map[string]interface{}{
		"prompt_config": map[string]interface{}{
			"widget_auth_config": map[string]interface{}{
				"strict_origin_check":    true,
				"allowed_parent_origins": []string{"https://*.com"},
			},
		},
	})
	if !errors.Is(err, entity.ErrInvalidWidgetAuthConfig) {
		t.Fatalf("PatchChat invalid wildcard expected ErrInvalidWidgetAuthConfig, got %v", err)
	}

	origins501 := make([]string, 501)
	for i := range origins501 {
		origins501[i] = fmt.Sprintf("https://b-%d.qltn.vn", i)
	}
	_, err = chatSvc.PatchChat(ctx, "dlg-gw-1", map[string]interface{}{
		"prompt_config": map[string]interface{}{
			"widget_auth_config": map[string]interface{}{
				"allowed_parent_origins": origins501,
			},
		},
	})
	if !errors.Is(err, entity.ErrInvalidWidgetAuthConfig) {
		t.Fatalf("PatchChat 501 origins expected ErrInvalidWidgetAuthConfig, got %v", err)
	}

	// Valid wildcard update normalizes uppercase pattern and replaces widget_auth_config
	// wholesale in DB (clearing tool_narration_prompt and resetting stream_tool_narration).
	_, err = chatSvc.PatchChat(ctx, "dlg-gw-1", map[string]interface{}{
		"prompt_config": map[string]interface{}{
			"widget_auth_config": map[string]interface{}{
				"strict_origin_check":    true,
				"allowed_parent_origins": []string{"HTTPS://*.QLTN.VN"},
				"tool_narration_prompt":  "",
			},
		},
	})
	if err != nil {
		t.Fatalf("PatchChat valid wildcard failed: %v", err)
	}
	updatedCfg := botSvc.ChatbotWidgetAuthConfig(ctx, "dlg-gw-1")
	if updatedCfg == nil || len(updatedCfg.AllowedParentOrigins) != 1 || updatedCfg.AllowedParentOrigins[0] != "https://*.qltn.vn" {
		t.Fatalf("expected normalized wildcard after PatchChat, got %+v", updatedCfg)
	}

	var reloaded entity.Chat
	if err := db.Where("id = ?", "dlg-gw-1").Take(&reloaded).Error; err != nil {
		t.Fatalf("reload dialog from sqlite: %v", err)
	}
	rawWAC, ok := reloaded.PromptConfig["widget_auth_config"].(map[string]any)
	if !ok {
		t.Fatalf("reloaded prompt_config[widget_auth_config] has unexpected type: %T (%#v)", reloaded.PromptConfig["widget_auth_config"], reloaded.PromptConfig["widget_auth_config"])
	}
	if _, stillHasPrompt := rawWAC["tool_narration_prompt"]; stillHasPrompt {
		t.Fatalf("PatchChat must clear tool_narration_prompt in DB, still found: %#v", rawWAC["tool_narration_prompt"])
	}
	if _, stillHasStream := rawWAC["stream_tool_narration"]; stillHasStream {
		t.Fatalf("PatchChat must reset omitted stream_tool_narration in DB, still found: %#v", rawWAC["stream_tool_narration"])
	}
	extractedDB := entity.ExtractWidgetAuthConfig(reloaded.PromptConfig)
	if extractedDB == nil || extractedDB.ToolNarrationPrompt != "" || extractedDB.StreamToolNarration != nil || !extractedDB.EffectiveStreamToolNarration() {
		t.Fatalf("unexpected DB widget_auth_config after PatchChat reset: %+v", extractedDB)
	}

	// Patching an unrelated prompt_config key without widget_auth_config preserves it.
	if _, err := chatSvc.PatchChat(ctx, "dlg-gw-1", map[string]interface{}{
		"prompt_config": map[string]interface{}{
			"prologue": "Updated prologue",
		},
	}); err != nil {
		t.Fatalf("PatchChat prologue failed: %v", err)
	}
	preservedCfg := botSvc.ChatbotWidgetAuthConfig(ctx, "dlg-gw-1")
	if preservedCfg == nil || !preservedCfg.StrictOriginCheck || len(preservedCfg.AllowedParentOrigins) != 1 || preservedCfg.AllowedParentOrigins[0] != "https://*.qltn.vn" {
		t.Fatalf("unrelated PatchChat must preserve widget_auth_config, got %+v", preservedCfg)
	}
}

func TestBotHandler_SameOriginWidgetParentOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const parent = "http://mulberrylane.sandbox.demego.vn:3000"
	const self = "http://localhost:3060"
	const frame = self + "/chats/widget?shared_id=a1&from=agent"

	stub := &originParityStubBotService{cfg: &entity.WidgetAuthConfig{
		StrictOriginCheck:    true,
		AllowedParentOrigins: []string{parent},
	}}
	stub.agentbotCompleteFn = func(ctx context.Context, agentID string, req service.AgentbotCompletionRequest) (<-chan canvas.RunEvent, common.ErrorCode, error) {
		ch := make(chan canvas.RunEvent, 1)
		ch <- canvas.RunEvent{Type: "done"}
		close(ch)
		return ch, common.CodeSuccess, nil
	}
	h := &BotHandler{botService: stub}
	eng := gin.New()
	eng.Use(func(c *gin.Context) {
		c.Set("user", &entity.User{ID: "u1"})
		c.Next()
	})
	eng.GET("/api/v1/agentbots/:agent_id/inputs", h.AgentbotInputs)
	eng.POST("/api/v1/agentbots/:agent_id/completions", h.AgentbotCompletion)

	cases := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"iframe with allowed parent", map[string]string{"Referer": frame, "X-Widget-Parent-Origin": parent}, http.StatusOK},
		{"iframe POST with own Origin", map[string]string{"Origin": self, "Referer": frame, "X-Widget-Parent-Origin": parent}, http.StatusOK},
		{"iframe behind proxy", map[string]string{"Referer": "https://faq.example.com/agent/share?x=1", "X-Forwarded-Host": "faq.example.com", "X-Widget-Parent-Origin": parent}, http.StatusOK},
		{"iframe without parent header", map[string]string{"Referer": frame}, http.StatusForbidden},
		{"iframe with evil parent", map[string]string{"Referer": frame, "X-Widget-Parent-Origin": "https://evil.example.com"}, http.StatusForbidden},
		{"same host but not a widget page", map[string]string{"Referer": self + "/agent/a1", "X-Widget-Parent-Origin": parent}, http.StatusForbidden},
		{"cross-origin with parent header", map[string]string{"Origin": "https://evil.example.com", "Referer": frame, "X-Widget-Parent-Origin": parent}, http.StatusForbidden},
		{"foreign referer with parent header", map[string]string{"Referer": "https://evil.example.com/chats/widget", "X-Widget-Parent-Origin": parent}, http.StatusForbidden},
		{"browser reports cross-site", map[string]string{"Referer": frame, "Sec-Fetch-Site": "cross-site", "X-Widget-Parent-Origin": parent}, http.StatusForbidden},
		{"direct allowed origin", map[string]string{"Origin": parent}, http.StatusOK},
		{"direct evil origin", map[string]string{"Origin": "https://evil.example.com"}, http.StatusForbidden},
		{"direct missing origin with parent header", map[string]string{"X-Widget-Parent-Origin": parent}, http.StatusForbidden},
	}
	for _, ep := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/agentbots/a1/inputs", ""},
		{http.MethodPost, "/api/v1/agentbots/a1/completions", `{"question":"hi"}`},
	} {
		for _, tc := range cases {
			t.Run(ep.method+" "+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(ep.method, ep.path, strings.NewReader(ep.body))
				req.Host = "localhost:3060"
				if ep.body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
				for k, v := range tc.headers {
					req.Header.Set(k, v)
				}
				w := httptest.NewRecorder()
				eng.ServeHTTP(w, req)
				if w.Code != tc.want {
					t.Fatalf("status=%d, want %d; body=%s", w.Code, tc.want, w.Body.String())
				}
				if tc.want == http.StatusForbidden && !strings.Contains(w.Body.String(), `"code":108`) {
					t.Fatalf("want code 108, body=%s", w.Body.String())
				}
			})
		}
	}
}
