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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"ragflow/internal/agent/dsl"
	"ragflow/internal/common"
	"ragflow/internal/entity"
	mcpclient "ragflow/internal/mcp/client"
	"ragflow/internal/permission"
)

func TestUpdateMCPServer_DynamicSwitchPurgesStaticSecretsAndPreservesTools(t *testing.T) {
	db := setupServiceTestDB(t)
	if err := db.AutoMigrate(&entity.MCPServer{}); err != nil {
		t.Fatalf("migrate MCP server: %v", err)
	}
	pushServiceDB(t, db)
	addMCPOwnerMembership(t, db, "owner", "team")

	if err := db.Create(&entity.MCPServer{
		ID:         "srv-switch",
		Name:       "legacy-static",
		TenantID:   "team",
		URL:        "https://mcp.example.com/mcp",
		ServerType: mcpServerTypeStreamableHTTP,
		Headers:    entity.JSONMap{"Authorization": "Bearer super-secret-static", "X-Env": "prod"},
		Variables: entity.JSONMap{
			"authorization_token": "super-secret-static",
			"tools": map[string]interface{}{
				"ping": map[string]interface{}{"name": "ping"},
			},
		},
	}).Error; err != nil {
		t.Fatalf("seed server: %v", err)
	}

	var fetchCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetchCalls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	withMCPDiscoveryOverrides(t, srv)

	svc := NewMCPService()
	rawVars, _ := json.Marshal(map[string]any{
		"authorization_token": maskedMCPSecret, // UI echoes masked secret when toggling to dynamic
		"auth_policy": map[string]any{
			"mode":          "dynamic",
			"target_header": "Authorization",
			"scheme":        "bearer",
		},
	})
	rawHdrs, _ := json.Marshal(map[string]any{
		"Authorization": maskedMCPSecret,
		"X-Env":         maskedMCPSecret,
	})

	ctx := serviceTestContext(t, "owner", "team")
	updated, code, err := svc.UpdateMCPServer(ctx, "srv-switch", UpdateMCPServerRequest{
		"variables": rawVars,
		"headers":   rawHdrs,
	})
	if err != nil || code != common.CodeSuccess {
		t.Fatalf("switching static->dynamic with existing tools failed: code=%d err=%v", code, err)
	}
	if fetchCalls.Load() != 0 {
		t.Fatalf("expected existing tools preserved without live fetch, got %d fetch calls", fetchCalls.Load())
	}
	if _, hasAuth := updated.Headers["Authorization"]; hasAuth {
		t.Fatalf("static Authorization header must be purged on dynamic switch, got %#v", updated.Headers)
	}
	if updated.Headers["X-Env"] != "prod" {
		t.Fatalf("non-auth masked static header X-Env must be preserved, got %#v", updated.Headers)
	}
	if _, hasTok := updated.Variables["authorization_token"]; hasTok {
		t.Fatalf("authorization_token must be purged on dynamic switch, got %#v", updated.Variables)
	}
	if toolsMap, ok := updated.Variables["tools"].(map[string]interface{}); !ok || toolsMap["ping"] == nil {
		t.Fatalf("existing tools snapshot must be preserved, got %#v", updated.Variables["tools"])
	}

	// Regression: UI EditMcpDialog always sends unchanged url & server_type when renaming metadata.
	renamed, code, err := svc.UpdateMCPServer(ctx, "srv-switch", UpdateMCPServerRequest{
		"name":        json.RawMessage(`"legacy-static-renamed"`),
		"description": json.RawMessage(`"metadata-only edit"`),
		"url":         json.RawMessage(`"https://mcp.example.com/mcp"`),
		"server_type": json.RawMessage(`"` + mcpServerTypeStreamableHTTP + `"`),
		"variables":   rawVars,
		"headers":     rawHdrs,
	})
	if err != nil || code != common.CodeSuccess {
		t.Fatalf("metadata rename with unchanged url/server_type on dynamic server failed: code=%d err=%v", code, err)
	}
	if renamed.Name != "legacy-static-renamed" {
		t.Fatalf("expected updated name, got %q", renamed.Name)
	}
	if fetchCalls.Load() != 0 {
		t.Fatalf("expected 0 live fetch calls on metadata rename, got %d", fetchCalls.Load())
	}
}

func TestImportServers_DynamicOfflineSnapshotValidation(t *testing.T) {
	db := setupServiceTestDB(t)
	if err := db.AutoMigrate(&entity.MCPServer{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pushServiceDB(t, db)
	addMCPOwnerMembership(t, db, "owner", "owner")

	svc := NewMCPService()
	payload := map[string]map[string]interface{}{
		"dyn_with_snapshot": {
			"type": mcpServerTypeStreamableHTTP,
			"url":  "https://erp.company.local/mcp",
			"auth_policy": map[string]any{
				"mode":          "dynamic",
				"target_header": "Authorization",
				"scheme":        "bearer",
			},
			"tools": map[string]any{
				"get_order": map[string]any{
					"name":        "get_order",
					"description": "Lookup order",
					"inputSchema": map[string]any{"type": "object"},
				},
			},
		},
		"dyn_without_snapshot": {
			"type": mcpServerTypeStreamableHTTP,
			"url":  "https://erp.company.local/mcp",
			"auth_policy": map[string]any{
				"mode": "dynamic",
			},
		},
	}

	results, err := svc.ImportServers(serviceTestContext(t, "owner", "owner"), payload, 5)
	if err != nil {
		t.Fatalf("ImportServers err=%v", err)
	}
	byName := map[string]ImportResult{}
	for _, r := range results {
		byName[r.Server] = r
	}
	if !byName["dyn_with_snapshot"].Success {
		t.Fatalf("expected dyn_with_snapshot offline import to succeed, got %+v", byName["dyn_with_snapshot"])
	}
	if byName["dyn_without_snapshot"].Success {
		t.Fatalf("expected dyn_without_snapshot without runtime auth or tools snapshot to fail, got %+v", byName["dyn_without_snapshot"])
	}
}

func TestWidgetAuthConfig_ValidationAndResetPreservation(t *testing.T) {
	cfg, err := entity.ValidateWidgetAuthConfig(&entity.WidgetAuthConfig{
		DynamicMCPAuthEnabled: true,
		AllowedParentOrigins:  []string{"https://app.example.com", "https://app.example.com"},
	})
	if err != nil || len(cfg.AllowedParentOrigins) != 1 || cfg.AllowedParentOrigins[0] != "https://app.example.com" {
		t.Fatalf("expected deduped origin, got %+v err=%v", cfg, err)
	}
	if _, err := entity.ValidateWidgetAuthConfig(&entity.WidgetAuthConfig{
		AllowedParentOrigins: []string{"https://app.example.com/"},
	}); err == nil {
		t.Fatal("trailing slash origin path must be rejected")
	}

	wildcardNorm, err := entity.ValidateWidgetAuthConfig(&entity.WidgetAuthConfig{
		DynamicMCPAuthEnabled: true,
		AllowedParentOrigins:  []string{"*"},
	})
	if err != nil || len(wildcardNorm.AllowedParentOrigins) != 0 {
		t.Fatalf("['*'] must normalize to [], got %+v err=%v", wildcardNorm, err)
	}

	if _, err := entity.ValidateWidgetAuthConfig(&entity.WidgetAuthConfig{
		AllowedParentOrigins: []string{"*", "https://app.example.com"},
	}); err == nil {
		t.Fatal("mixing '*' with explicit origin must fail validation")
	}

	inputDSL := map[string]any{
		"globals": map[string]any{
			"sys.user_id":         "u1",
			"sys.widget_settings": map[string]any{"theme": "light"},
		},
		"widget_auth_config": map[string]any{
			"dynamic_mcp_auth_enabled": true,
			"allowed_parent_origins":   []string{},
		},
	}
	reset := dsl.ResetForCanvas(inputDSL)
	g := reset["globals"].(map[string]any)
	if g["sys.user_id"] != "" {
		t.Fatalf("runtime sys.user_id must reset, got %#v", g["sys.user_id"])
	}
	ws, ok := g["sys.widget_settings"].(map[string]any)
	if !ok || ws["theme"] != "light" {
		t.Fatalf("sys.widget_settings must survive ResetForCanvas, got %#v", g["sys.widget_settings"])
	}
	if reset["widget_auth_config"] == nil {
		t.Fatal("top-level widget_auth_config must survive ResetForCanvas")
	}
	_ = strings.Contains
	_ = mcpclient.AuthModeDynamic
}

func TestWidgetAuthConfig_ToolNarrationValidationAndPublicSanitization(t *testing.T) {
	if def := entity.DefaultWidgetAuthConfig(); !def.EffectiveStreamToolNarration() {
		t.Fatal("DefaultWidgetAuthConfig().EffectiveStreamToolNarration() = false, want true")
	}

	disabled := false
	cfg, err := entity.ValidateWidgetAuthConfig(&entity.WidgetAuthConfig{
		DynamicMCPAuthEnabled: true,
		StreamToolNarration:   &disabled,
		ToolNarrationPrompt:   "  Chỉ dùng ngôn ngữ nghiệp vụ.  ",
	})
	if err != nil {
		t.Fatalf("ValidateWidgetAuthConfig: %v", err)
	}
	if cfg.EffectiveStreamToolNarration() {
		t.Fatal("Expected EffectiveStreamToolNarration() = false")
	}
	if cfg.ToolNarrationPrompt != "Chỉ dùng ngôn ngữ nghiệp vụ." {
		t.Fatalf("ToolNarrationPrompt = %q, want trimmed prompt", cfg.ToolNarrationPrompt)
	}

	pub := entity.SanitizePublicWidgetAuthConfig(cfg)
	if pub.ToolNarrationPrompt != "" {
		t.Fatalf("SanitizePublicWidgetAuthConfig leaked tool_narration_prompt=%q", pub.ToolNarrationPrompt)
	}
	if pub.EffectiveStreamToolNarration() {
		t.Fatal("SanitizePublicWidgetAuthConfig should preserve stream_tool_narration=false")
	}

	tooLong := strings.Repeat("a", entity.MaxToolNarrationPromptLength+1)
	if _, err := entity.ValidateWidgetAuthConfig(&entity.WidgetAuthConfig{
		ToolNarrationPrompt: tooLong,
	}); err == nil {
		t.Fatal("Expected >2000 rune tool_narration_prompt to fail validation")
	}

	inputDSL := map[string]any{
		"globals": map[string]any{},
		"widget_auth_config": map[string]any{
			"dynamic_mcp_auth_enabled": true,
			"allowed_parent_origins":   []string{},
			"stream_tool_narration":    false,
			"tool_narration_prompt":    "Server-only overlay",
		},
	}
	if err := validateDSLWidgetAuthConfig(inputDSL); err != nil {
		t.Fatalf("validateDSLWidgetAuthConfig: %v", err)
	}
	reset := dsl.ResetForCanvas(inputDSL)
	extracted := entity.ExtractWidgetAuthConfig(reset)
	if extracted == nil || extracted.EffectiveStreamToolNarration() || extracted.ToolNarrationPrompt != "Server-only overlay" {
		t.Fatalf("ResetForCanvas must preserve narration config, got %+v", extracted)
	}
}
