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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"ragflow/internal/common"
	"ragflow/internal/entity"
	"ragflow/internal/permission"
	"ragflow/internal/service"
)

func TestChatChannelHandlerCreateWithAgentIDAndValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var gotAgentID *string
	h := &ChatChannelHandler{
		chatChannelService: fakeChatChannelService{
			createFn: func(ctx context.Context, name, channelType string, config entity.JSONMap, chatID, agentID *string) (*entity.ChatChannel, error) {
				gotAgentID = agentID
				if chatID != nil && agentID != nil {
					return nil, &service.ChatChannelDataError{Msg: "Choose either a chat assistant or an Agent, not both."}
				}
				return &entity.ChatChannel{
					ID:       "cc-agent",
					TenantID: permission.TenantIDFromContext(ctx),
					Name:     name,
					Channel:  channelType,
					Config:   config,
					AgentID:  agentID,
					Status:   1,
				}, nil
			},
		},
	}

	router := gin.New()
	router.POST("/api/v1/chat-channels", func(c *gin.Context) {
		setChatChannelHandlerIdentity(c)
		h.CreateChatChannel(c)
	})

	// 1. Success with agent_id
	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat-channels", strings.NewReader(`{"name":"bot-agent","channel":"telegram","config":{"bot_token":"abc"},"agent_id":"agent-1"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.Code, resp.Body.String())
	}
	if gotAgentID == nil || *gotAgentID != "agent-1" {
		t.Fatalf("expected agent_id=agent-1, got %v", gotAgentID)
	}

	// 2. Mutual exclusion returns CodeDataError (102), not CodeServerError (100)
	resp2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/chat-channels", strings.NewReader(`{"name":"bot-both","channel":"telegram","config":{},"chat_id":"dialog-1","agent_id":"agent-1"}`))
	req2.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(resp2, req2)
	var payload map[string]interface{}
	if err := json.Unmarshal(resp2.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if payload["code"] != float64(common.CodeDataError) {
		t.Fatalf("expected CodeDataError (%d), got %v", common.CodeDataError, payload)
	}
}
