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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	"ragflow/internal/entity"
)

func TestBotHandler_EnforceBotScopeSetsHeaderAcrossAllAgentbotRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := &stubBotService{
		agentbotInputsFn: func(ctx context.Context, userID, agentID string) (string, string, string, string, map[string]any, common.ErrorCode, error) {
			return "Agent", "", "Hi", "conversational", map[string]any{}, common.CodeSuccess, nil
		},
	}
	h := &BotHandler{botService: stub}
	eng := gin.New()
	eng.Use(func(c *gin.Context) {
		c.Set("user", &entity.User{ID: "u1"})
		c.Set("agent_id", "agent-allowed")
		c.Next()
	})
	eng.GET("/agentbots/:agent_id/inputs", h.AgentbotInputs)
	eng.POST("/agentbots/:agent_id/completions", h.AgentbotCompletion)
	eng.GET("/agentbots/:agent_id/logs/:message_id", h.GetAgentbotLogs)
	eng.PUT("/agentbots/:agent_id/sessions/:session_id/messages/:msg_id/feedback", h.AgentbotFeedback)

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/agentbots/agent-other/inputs", ""},
		{http.MethodPost, "/agentbots/agent-other/completions", `{"question":"hi"}`},
		{http.MethodGet, "/agentbots/agent-other/logs/msg1", ""},
		{http.MethodPut, "/agentbots/agent-other/sessions/s1/messages/m1/feedback", `{"thumbup":true}`},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		eng.ServeHTTP(w, req)
		if got := w.Header().Get("X-RAGFlow-Error-Scope"); got != "public_bot_scope" {
			t.Fatalf("%s %s missing X-RAGFlow-Error-Scope=public_bot_scope header, got %q (body=%s)", tc.method, tc.path, got, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), `"code":401`) {
			t.Fatalf("%s %s expected CodeUnauthorized(401), got %s", tc.method, tc.path, w.Body.String())
		}
	}
}
