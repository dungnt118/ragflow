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
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/permission"
)

// ChatbotWidgetAuthConfig returns the sanitized public WidgetAuthConfig for a
// chatbot dialog, or nil when the caller cannot read the dialog.
func (s *BotService) ChatbotWidgetAuthConfig(ctx context.Context, dialogID string) *entity.WidgetAuthConfig {
	if s == nil || s.chatDAO == nil || dao.DB == nil {
		return nil
	}
	if err := permission.NewDatabaseChecker(dao.DB).CheckResource(ctx, permission.ResourceRef{Kind: permission.ResourceKindChat, ID: dialogID}, permission.OperationRead); err != nil {
		return nil
	}
	dialog, err := s.chatDAO.GetDialogByID(ctx, dao.DB, dialogID)
	if err != nil || dialog == nil {
		return nil
	}
	return entity.SanitizePublicWidgetAuthConfig(entity.ExtractWidgetAuthConfig(dialog.PromptConfig))
}

// BotWidgetAuthConfig resolves the sanitized WidgetAuthConfig for either a
// chatbot dialog (isAgent=false) or an agentbot canvas (isAgent=true).
// When isAgent=true and rawRelease requests a released version that does not
// exist, it falls back to the draft canvas rather than failing open.
func (s *BotService) BotWidgetAuthConfig(ctx context.Context, id string, isAgent bool, rawRelease string) *entity.WidgetAuthConfig {
	if !isAgent {
		return s.ChatbotWidgetAuthConfig(ctx, id)
	}
	if s == nil || s.canvasDAO == nil || dao.DB == nil {
		return nil
	}
	release := false
	if parsed, err := strconv.ParseBool(strings.TrimSpace(rawRelease)); err == nil {
		release = parsed
	}
	if release {
		if payload, _, err := s.AgentbotInputsForRelease(ctx, id, true); err == nil && payload != nil {
			return payload.WidgetAuthConfig
		}
	}
	if payload, _, err := s.AgentbotInputsForRelease(ctx, id, false); err == nil && payload != nil {
		return payload.WidgetAuthConfig
	}
	return nil
}

func validatePromptConfigWidgetAuth(promptConfig map[string]interface{}) error {
	if promptConfig == nil {
		return nil
	}
	raw, exists := promptConfig["widget_auth_config"]
	if !exists || raw == nil {
		return nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return fmt.Errorf("%w: %w", entity.ErrInvalidWidgetAuthConfig, err)
	}
	var cfg entity.WidgetAuthConfig
	if err := json.Unmarshal(encoded, &cfg); err != nil {
		return fmt.Errorf("%w: %w", entity.ErrInvalidWidgetAuthConfig, err)
	}
	normalized, err := entity.ValidateWidgetAuthConfig(&cfg)
	if err != nil {
		return err
	}
	authMap := map[string]any{
		"dynamic_mcp_auth_enabled": normalized.DynamicMCPAuthEnabled,
		"allowed_parent_origins":   normalized.AllowedParentOrigins,
		"strict_origin_check":      normalized.StrictOriginCheck,
	}
	if normalized.StreamToolNarration != nil {
		authMap["stream_tool_narration"] = *normalized.StreamToolNarration
	}
	if normalized.ToolNarrationPrompt != "" {
		authMap["tool_narration_prompt"] = normalized.ToolNarrationPrompt
	}
	promptConfig["widget_auth_config"] = authMap
	return nil
}
