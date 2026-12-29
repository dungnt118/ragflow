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
	"github.com/gin-gonic/gin"

	extsync "ragflow/internal/ext/sync"
	"ragflow/internal/handler"
)

// registerCustomRoutes registers all fork-specific beta-auth and v1 API routes
// from a single RFX-1 thin-seam entry point so core upstream router files stay
// minimal and merge-friendly.
func (r *Router) registerCustomRoutes(apiBetaAuth, v1 *gin.RouterGroup) {
	if r == nil {
		return
	}

	if apiBetaAuth != nil {
		chatBotGroup := apiBetaAuth.Group("/chatbots")
		chatBotGroup.PUT("/:dialog_id/sessions/:session_id/messages/:msg_id/feedback", r.botHandler.ChatbotFeedback)

		agentBotGroup := apiBetaAuth.Group("/agentbots")
		agentBotGroup.PUT("/:agent_id/sessions/:session_id/messages/:msg_id/feedback", r.botHandler.AgentbotFeedback)
	}

	if v1 == nil {
		return
	}

	chats := v1.Group("/chats", ToggleChat())
	{
		chats.GET("/:chat_id/feedback-sessions", r.chatSessionHandler.ListChatFeedbackSessions)
	}

	// Unified Feedback Audit routes (supports both Chat Assistant & Agent sessions)
	feedbackGroup := v1.Group("/feedback")
	{
		feedbackGroup.GET("/sessions", r.chatSessionHandler.ListUnifiedFeedbackSessions)
	}

	extSyncHandler := extsync.NewDefaultHandler()
	datasets := v1.Group("/datasets", ToggleDataset())
	{
		datasets.GET("/embd-migration/inspect", r.datasetsHandler.InspectLegacyEmbdIDs)
		datasets.POST("/embd-migration/apply", r.datasetsHandler.ApplyLegacyEmbdMigration)
		datasets.POST("/:dataset_id/documents/resync", r.documentHandler.ResyncDataset)
		datasets.PUT("/:dataset_id/documents/external/:source_key", extSyncHandler.UpsertExternalDocument)
		datasets.DELETE("/:dataset_id/documents/external/:source_key", extSyncHandler.DeleteExternalDocument)
		datasets.POST("/:dataset_id/compilation/pause", r.datasetsHandler.PauseCompilation)
		datasets.POST("/:dataset_id/compilation/resume", r.datasetsHandler.ResumeCompilation)
	}

	files := v1.Group("/files", ToggleFile())
	{
		files.POST("/download", r.fileHandler.BatchDownload)
	}

	models := v1.Group("/models", ToggleModel())
	{
		models.GET("/failover", r.tenantHandler.GetModelFailover)
		models.PUT("/failover", r.tenantHandler.UpdateModelFailover)
		models.POST("/failover/reset", r.tenantHandler.ResetModelFailover)
	}

	t0Cache := v1.Group("/cache/t0")
	{
		t0Cache.GET("/stats", r.tenantHandler.GetT0CacheStats)
		t0Cache.POST("/flush", r.tenantHandler.FlushT0Cache)
	}

	tokenUsage := v1.Group("/system/token-usage")
	{
		tokenUsage.GET("/dashboard", r.statsHandler.GetTokenUsageDashboard)
		tokenUsage.GET("/logs", r.statsHandler.ListTokenUsageLogs)
		tokenUsage.GET("/pricing", r.statsHandler.GetTokenPricingAndBudgets)
		tokenUsage.PUT("/pricing", r.statsHandler.SaveTokenPricing)
		tokenUsage.DELETE("/pricing/:id", r.statsHandler.DeleteTokenPricing)
		tokenUsage.PUT("/budget", r.statsHandler.SaveTokenBudget)
	}
}

// registerCustomAgentRoutes registers fork-specific agent canvas endpoints on
// the /agents RouterGroup via a single RFX-1 thin-seam hook from agent_routes.go.
func registerCustomAgentRoutes(g *gin.RouterGroup, h *handler.AgentHandler) {
	if g == nil || h == nil {
		return
	}

	g.POST("/generate-by-ai", h.GenerateAgentByAI)
	g.POST("/:canvas_id/versions/:version_id/rollback-live", h.RollbackLiveVersion)
	g.GET("/:canvas_id/feedback-sessions", h.ListAgentFeedbackSessions)
	g.PUT("/:canvas_id/sessions/:session_id/messages/:msg_id/feedback", h.UpdateAgentSessionFeedback)
}
