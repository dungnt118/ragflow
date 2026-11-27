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
	"errors"
	"io"
	"strconv"

	"github.com/gin-gonic/gin"

	"ragflow/internal/agent/canvas"
	"ragflow/internal/common"
	"ragflow/internal/entity"
	"ragflow/internal/service"
)

// BotHandler is the handler for the public chatbot/agentbot
// endpoints mounted on /api/v1/chatbots/* and /api/v1/agentbots/*.
// The two route groups share BetaAuthMiddleware (set up at
// registration time via g.Use(mw)) and share the same handler
// struct because they are wired to the same BotService.
type BotHandler struct {
	botService botService
}

// botService is the subset of BotService used by these handlers. It
// is interface-typed so the test suite can inject a stub.
type botService interface {
	ChatbotInfo(ctx context.Context, userID, dialogID string) (
		title, avatar, prologue, llmID string, hasWebSearch bool, ec common.ErrorCode, err error)
	AgentbotInputs(ctx context.Context, userID, agentID string) (
		title, avatar, prologue, mode string, inputs map[string]any,
		ec common.ErrorCode, err error)
	AgentbotCompletion(ctx context.Context, userID, agentID string, req service.AgentbotCompletionRequest) (
		<-chan canvas.RunEvent, common.ErrorCode, error)
	AgentbotLogs(ctx context.Context, userID, agentID, messageID string) (map[string]any, common.ErrorCode, error)
	ChatbotCompletion(ctx context.Context, userID, dialogID string, req service.ChatbotCompletionRequest) (
		<-chan service.ChatbotSSEFrame, common.ErrorCode, error)
}

type agentbotInputsReleaseService interface {
	AgentbotInputsForRelease(ctx context.Context, userID, agentID string, release bool) (*service.AgentbotInputsPayload, common.ErrorCode, error)
}

// NewBotHandler wires a BotHandler with the production BotService.
func NewBotHandler(svc *service.BotService) *BotHandler {
	return &BotHandler{botService: svc}
}

// ChatbotInfo GET /api/v1/chatbots/<dialog_id>/info
//
// Mirrors python bot_api.py:126-154. Returns the public metadata of
// a chatbot dialog (title, avatar, prologue, web search flag, llm_id).
func (h *BotHandler) ChatbotInfo(c *gin.Context) {
	user, code, msg := GetUser(c)
	if code != common.CodeSuccess {
		common.ResponseWithCodeData(c, code, nil, msg)
		return
	}
	dialogID := c.Param("dialog_id")
	if dialogID == "" {
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "`dialog_id` is required.")
		return
	}
	title, avatar, prologue, llmID, hasWebSearch, ec, err := h.botService.ChatbotInfo(
		c.Request.Context(), user.ID, dialogID)
	if err != nil {
		if respondPermissionErrorIf(c, err, true) {
			return
		}
		common.ResponseWithCodeData(c, ec, nil, err.Error())
		return
	}
	common.SuccessWithData(c, gin.H{
		"title":                   title,
		"avatar":                  avatar,
		"prologue":                prologue,
		"has_tavily_key":          hasWebSearch,
		"has_web_search_provider": hasWebSearch,
		"llm_id":                  llmID,
		"feedback_config":         h.resolveChatbotFeedbackConfig(c.Request.Context(), user.ID, dialogID),
	}, "success")
}

// AgentbotInputs GET /api/v1/agentbots/<agent_id>/inputs
//
// Mirrors python bot_api.py:239-250. Returns the public metadata of
// an agentbot canvas (title, avatar, inputs, prologue, mode).
func (h *BotHandler) AgentbotInputs(c *gin.Context) {
	user, code, msg := GetUser(c)
	if code != common.CodeSuccess {
		common.ResponseWithCodeData(c, code, nil, msg)
		return
	}
	agentID := c.Param("agent_id")
	if agentID == "" {
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "`agent_id` is required.")
		return
	}
	if !enforceBotScope(c, agentID) {
		return
	}
	release := false
	if rawRelease, ok := c.GetQuery("release"); ok {
		parsedRelease, err := strconv.ParseBool(rawRelease)
		if err != nil {
			common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "Invalid release value: "+err.Error())
			return
		}
		release = parsedRelease
	}
	if relSvc, ok := h.botService.(agentbotInputsReleaseService); ok {
		payload, ec, err := relSvc.AgentbotInputsForRelease(c.Request.Context(), user.ID, agentID, release)
		if err != nil {
			common.ResponseWithCodeData(c, ec, nil, err.Error())
			return
		}
		common.SuccessWithData(c, gin.H{
			"title":              payload.Title,
			"avatar":             payload.Avatar,
			"inputs":             payload.Inputs,
			"prologue":           payload.Prologue,
			"mode":               payload.Mode,
			"feedback_config":    payload.FeedbackConfig,
			"widget_auth_config": payload.WidgetAuthConfig,
		}, "success")
		return
	}
	title, avatar, prologue, mode, inputs, ec, err := h.botService.AgentbotInputs(
		c.Request.Context(), user.ID, agentID)
	if err != nil {
		common.ResponseWithCodeData(c, ec, nil, err.Error())
		return
	}
	common.SuccessWithData(c, gin.H{
		"title":              title,
		"avatar":             avatar,
		"inputs":             inputs,
		"prologue":           prologue,
		"mode":               mode,
		"feedback_config":    h.resolveAgentbotFeedbackConfig(c.Request.Context(), user.ID, agentID),
		"widget_auth_config": entity.DefaultWidgetAuthConfig(),
	}, "success")
}

// AgentbotCompletion POST /api/v1/agentbots/<agent_id>/completions
//
// Mirrors python bot_api.py:157 (canvas_service.completion wrapper).
// The URL-bound agent_id is authoritative — the body must NOT
// override it.
//
// The shared/embedded agent chat page (web/src/pages/agent/share)
// parses the stream with the same use-send-message.ts parser as the
// in-app agent chat, so frames must carry the agent canvas envelope
// — {event, message_id, session_id, task_id, created_at, data} —
// terminated by `data:[DONE]`. Forwarding raw canvas.RunEvent via
// WriteChatbotRunEvent keeps this endpoint byte-compatible with the
// python canvas_service.completion output (which yields every
// canvas event, including node_* telemetry used by the "Thinking"
// log panel).
func (h *BotHandler) AgentbotCompletion(c *gin.Context) {
	user, code, msg := GetUser(c)
	if code != common.CodeSuccess {
		common.ResponseWithCodeData(c, code, nil, msg)
		return
	}
	agentID := c.Param("agent_id")
	if agentID == "" {
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "`agent_id` is required.")
		return
	}
	if !enforceBotScope(c, agentID) {
		return
	}
	var body service.AgentbotCompletionRequest
	// ContentLength != 0 (not > 0) so chunked requests carrying a
	// valid JSON body with ContentLength == -1 still bind. The old
	// `> 0` guard silently dropped those payloads and the canvas
	// then ran with empty inputs.
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			common.ResponseWithCodeData(c, common.CodeArgumentError, nil,
				"Invalid request: "+err.Error())
			return
		}
	}
	if body.Release == nil {
		parsedRelease, err := parseOptionalBoolQuery(c, "release")
		if err != nil {
			common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "Invalid release value: "+err.Error())
			return
		}
		body.Release = parsedRelease
	}
	if body.StreamToolNarration == nil {
		parsedNarration, err := parseOptionalBoolQuery(c, "stream_tool_narration")
		if err != nil {
			common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "Invalid stream_tool_narration value: "+err.Error())
			return
		}
		body.StreamToolNarration = parsedNarration
	}
	events, ec, err := h.botService.AgentbotCompletion(
		c.Request.Context(), user.ID, agentID, body)
	if err != nil {
		common.ResponseWithCodeData(c, ec, nil, err.Error())
		return
	}
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	doneSent := false
	for ev := range events {
		if ev.Type == "done" {
			doneSent = true
		}
		if err := service.WriteChatbotRunEvent(c.Writer, ev); err != nil {
			return
		}
	}
	if !doneSent {
		_ = service.WriteChatbotRunEvent(c.Writer, canvas.RunEvent{Type: "done"})
	}
}

// ChatbotCompletion POST /api/v1/chatbots/<dialog_id>/completions
//
// Mirrors python bot_api.py:55 (async_iframe_completion). Streams
// SSE frames in the Python envelope shape. The streaming helper
// lives in service/bot_completion.go.
func (h *BotHandler) ChatbotCompletion(c *gin.Context) {
	user, code, msg := GetUser(c)
	if code != common.CodeSuccess {
		common.ResponseWithCodeData(c, code, nil, msg)
		return
	}
	dialogID := c.Param("dialog_id")
	if dialogID == "" {
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "`dialog_id` is required.")
		return
	}
	var body service.ChatbotCompletionRequest
	// ContentLength != 0 (not > 0) so chunked requests carrying a
	// valid JSON body with ContentLength == -1 still bind. The old
	// `> 0` guard silently dropped those payloads and the chatbot
	// then ran with empty session_id/question.
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			common.ResponseWithCodeData(c, common.CodeArgumentError, nil,
				"Invalid request: "+err.Error())
			return
		}
	}
	frames, ec, err := h.botService.ChatbotCompletion(
		c.Request.Context(), user.ID, dialogID, body)
	if err != nil {
		if respondPermissionErrorIf(c, err, true) {
			return
		}
		common.ResponseWithCodeData(c, ec, nil, err.Error())
		return
	}
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	for f := range frames {
		if f.Done {
			if err := service.WriteDoneFrame(c.Writer); err != nil {
				return
			}
			continue
		}
		if err := service.WriteChatbotFrame(c.Writer, f); err != nil {
			return
		}
	}
}

// GetAgentbotLogs GET /api/v1/agentbots/<agent_id>/logs/<message_id>
//
// Beta-token sibling of GetAgentLogs. The shared/embedded chat page's
// "Thinking" button hits this endpoint because the share flow authenticates
// with a beta APIToken (no session JWT). Mirrors python bot_api.py:agent_bot_logs.
func (h *BotHandler) GetAgentbotLogs(c *gin.Context) {
	user, code, msg := GetUser(c)
	if code != common.CodeSuccess {
		common.ResponseWithCodeData(c, code, nil, msg)
		return
	}
	agentIDStr := c.Param("agent_id")
	if agentIDStr == "" {
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "agent_id is required")
		return
	}
	messageID := c.Param("message_id")
	if messageID == "" {
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "message_id is required")
		return
	}
	// A beta token with DialogID is restricted to that agent. Tokens without
	// DialogID remain tenant-scoped and are checked by AgentbotLogs through
	// the existing Canvas access guard.
	if !enforceBotScope(c, agentIDStr) {
		return
	}
	data, ec, err := h.botService.AgentbotLogs(c.Request.Context(), user.ID, agentIDStr, messageID)
	if err != nil {
		common.ResponseWithCodeData(c, ec, nil, err.Error())
		return
	}
	common.SuccessWithData(c, data, "success")
}

type botFeedbackService interface {
	ChatbotFeedbackConfig(ctx context.Context, userID, dialogID string) *entity.FeedbackConfig
	AgentbotFeedbackConfig(ctx context.Context, userID, agentID string) *entity.FeedbackConfig
	ChatbotFeedback(ctx context.Context, userID, dialogID, sessionID, msgID string, req map[string]interface{}) (map[string]interface{}, common.ErrorCode, error)
	AgentbotFeedback(ctx context.Context, userID, agentID, sessionID, msgID string, req map[string]interface{}) (map[string]interface{}, common.ErrorCode, error)
}

func (h *BotHandler) resolveChatbotFeedbackConfig(ctx context.Context, userID, dialogID string) *entity.FeedbackConfig {
	if fbSvc, ok := h.botService.(botFeedbackService); ok {
		return fbSvc.ChatbotFeedbackConfig(ctx, userID, dialogID)
	}
	return nil
}

func (h *BotHandler) resolveAgentbotFeedbackConfig(ctx context.Context, userID, agentID string) *entity.FeedbackConfig {
	if fbSvc, ok := h.botService.(botFeedbackService); ok {
		return fbSvc.AgentbotFeedbackConfig(ctx, userID, agentID)
	}
	return nil
}

func enforceBotScope(c *gin.Context, targetID string) bool {
	if boundID, ok := c.Get("agent_id"); ok {
		if boundIDStr, ok := boundID.(string); ok && boundIDStr != "" && boundIDStr != targetID {
			c.Header("X-RAGFlow-Error-Scope", "public_bot_scope")
			common.ResponseWithCodeData(c, common.CodeUnauthorized, nil, "API token is not authorized for this resource.")
			return false
		}
	}
	return true
}

// ChatbotFeedback PUT /api/v1/chatbots/:dialog_id/sessions/:session_id/messages/:msg_id/feedback
func (h *BotHandler) ChatbotFeedback(c *gin.Context) {
	user, code, msg := GetUser(c)
	if code != common.CodeSuccess {
		common.ResponseWithCodeData(c, code, nil, msg)
		return
	}
	dialogID := c.Param("dialog_id")
	sessionID := c.Param("session_id")
	msgID := c.Param("msg_id")
	if dialogID == "" || sessionID == "" || msgID == "" {
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "`dialog_id`, `session_id`, and `msg_id` are required.")
		return
	}
	if !enforceBotScope(c, dialogID) {
		return
	}
	fbSvc, ok := h.botService.(botFeedbackService)
	if !ok {
		common.ResponseWithCodeData(c, common.CodeServerError, nil, "bot feedback service is not available")
		return
	}
	req := map[string]interface{}{}
	if err := c.ShouldBindJSON(&req); err != nil {
		if errors.Is(err, io.EOF) {
			common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "Request body cannot be empty")
			return
		}
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "Invalid request: "+err.Error())
		return
	}
	if len(req) == 0 {
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "Request body cannot be empty")
		return
	}
	data, ec, err := fbSvc.ChatbotFeedback(c.Request.Context(), user.ID, dialogID, sessionID, msgID, req)
	if err != nil {
		if respondPermissionErrorIf(c, err, true) {
			return
		}
		common.ResponseWithCodeData(c, ec, nil, err.Error())
		return
	}
	common.SuccessWithData(c, data, "success")
}

// AgentbotFeedback PUT /api/v1/agentbots/:agent_id/sessions/:session_id/messages/:msg_id/feedback
func (h *BotHandler) AgentbotFeedback(c *gin.Context) {
	user, code, msg := GetUser(c)
	if code != common.CodeSuccess {
		common.ResponseWithCodeData(c, code, nil, msg)
		return
	}
	agentID := c.Param("agent_id")
	sessionID := c.Param("session_id")
	msgID := c.Param("msg_id")
	if agentID == "" || sessionID == "" || msgID == "" {
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "`agent_id`, `session_id`, and `msg_id` are required.")
		return
	}
	if !enforceBotScope(c, agentID) {
		return
	}
	fbSvc, ok := h.botService.(botFeedbackService)
	if !ok {
		common.ResponseWithCodeData(c, common.CodeServerError, nil, "bot feedback service is not available")
		return
	}
	req := map[string]interface{}{}
	if err := c.ShouldBindJSON(&req); err != nil {
		if errors.Is(err, io.EOF) {
			common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "Request body cannot be empty")
			return
		}
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "Invalid request: "+err.Error())
		return
	}
	if len(req) == 0 {
		common.ResponseWithCodeData(c, common.CodeArgumentError, nil, "Request body cannot be empty")
		return
	}
	data, ec, err := fbSvc.AgentbotFeedback(c.Request.Context(), user.ID, agentID, sessionID, msgID, req)
	if err != nil {
		common.ResponseWithCodeData(c, ec, nil, err.Error())
		return
	}
	common.SuccessWithData(c, data, "success")
}
