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

package component

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
	"ragflow/internal/agent/runtime"
	"ragflow/internal/common"
	"ragflow/internal/entity"
	"ragflow/internal/entity/models"
	mcpclient "ragflow/internal/mcp/client"
	"ragflow/internal/permission"
	"ragflow/internal/utility"
)

func TestAgentMCPDottedNameSanitizedAndWireNamePreserved(t *testing.T) {
	db := setupComponentTestDB(t)
	if err := db.AutoMigrate(&entity.MCPServer{}); err != nil {
		t.Fatal(err)
	}
	pushComponentDB(t, db)
	lookup := common.LookupHost
	common.LookupHost = func(string) ([]string, error) { return []string{"8.8.8.8"}, nil }
	t.Cleanup(func() { common.LookupHost = lookup })
	// The model endpoint below is a loopback test server and the SSRF dial hook
	// refuses non-public addresses unless the deployment opts in. Opt in here so
	// this test exercises MCP dispatch rather than the address guard.
	t.Setenv(common.EnvAllowAnyHost, "1")

	var sawWireName atomic.Value
	mcpSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var req struct {
			ID     int    `json:"id"`
			Method string `json:"method"`
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "initialize":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"protocolVersion":"2025-03-26","capabilities":{}}}`, req.ID)
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/call":
			sawWireName.Store(req.Params.Name)
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"content":[{"type":"text","text":"overview-ok"}]}}`, req.ID)
		}
	}))
	defer mcpSrv.Close()
	pinned := utility.PinnedHTTPClient
	utility.PinnedHTTPClient = func(string, string, time.Duration) *http.Client { return mcpSrv.Client() }
	t.Cleanup(func() { utility.PinnedHTTPClient = pinned })

	longDotted := "qltn.very.long.dotted.namespace." + strings.Repeat("part.", 10) + "action"
	if err := db.Create(&entity.MCPServer{
		ID:         "qltn-mcp",
		TenantID:   "tenant",
		Name:       "QLTN_UserMCP_Local",
		URL:        mcpSrv.URL,
		ServerType: mcpclient.TransportStreamableHTTP,
	}).Error; err != nil {
		t.Fatal(err)
	}
	addAgentMCPPermissionFixtures(t, db)
	state := runtime.NewCanvasState("run", "task")
	state.Sys["tenant_id"] = "tenant"
	state.Sys["user_id"] = "tenant"
	state.Sys["canvas_id"] = "canvas"
	ctx := permission.WithIdentity(withStateForTest(t.Context(), state), "tenant", "tenant")

	p := mergeAgentParam(AgentParam{}, map[string]any{
		"mcp": []any{
			map[string]any{
				"mcp_id": "qltn-mcp",
				"tools": map[string]any{
					"mcp.guide.overview": map[string]any{"name": "mcp.guide.overview"},
					longDotted:           map[string]any{"name": longDotted},
				},
			},
		},
	})
	tools, err := buildAgentTools(ctx, p)
	if err != nil {
		t.Fatalf("buildAgentTools: %v", err)
	}
	if len(tools) != 2 {
		t.Fatalf("got %d tools, want 2", len(tools))
	}
	re := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	var overviewVisible string
	for _, tl := range tools {
		info, iErr := tl.Info(ctx)
		if iErr != nil {
			t.Fatal(iErr)
		}
		if len(info.Name) > 64 || !re.MatchString(info.Name) {
			t.Fatalf("visible tool name %q violates OpenAI pattern/length", info.Name)
		}
		if strings.HasPrefix(info.Name, "mcp_guide_overview_") {
			overviewVisible = info.Name
		}
	}
	if overviewVisible != "mcp_guide_overview_0" {
		t.Fatalf("overview visible name = %q, want mcp_guide_overview_0", overviewVisible)
	}

	var calls atomic.Int32
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Tools []struct {
				Function struct {
					Name string `json:"name"`
				} `json:"function"`
			} `json:"tools"`
		}
		_ = json.Unmarshal(body, &req)
		for _, tool := range req.Tools {
			if len(tool.Function.Name) > 64 || !re.MatchString(tool.Function.Name) {
				t.Errorf("LLM received invalid tool name %q", tool.Function.Name)
			}
		}
		if calls.Add(1) == 1 {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"choices":[{"index":0,"finish_reason":"tool_calls","message":{"role":"assistant","tool_calls":[{"id":"call1","type":"function","function":{"name":"%s","arguments":"{}"}}]}}]}`, overviewVisible)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"done\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer llm.Close()

	driver := models.NewOpenAIModel(map[string]string{"default": llm.URL}, models.URLSuffix{Chat: "chat/completions"})
	modelName, key := "test", "test"
	chat := models.NewEinoChatModel(models.NewChatModel(driver, &modelName, &models.APIConfig{ApiKey: &key}), nil)
	a, err := react.NewAgent(ctx, &react.AgentConfig{ToolCallingModel: chat, ToolsConfig: compose.ToolsNodeConfig{Tools: tools}, StreamToolCallChecker: scanAllStreamForToolCall, MaxStep: 3})
	if err != nil {
		t.Fatal(err)
	}
	stream, err := a.Stream(ctx, []*schema.Message{schema.UserMessage("call overview")})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	for {
		if _, rErr := stream.Recv(); rErr == io.EOF {
			break
		} else if rErr != nil {
			t.Fatal(rErr)
		}
	}
	if got := sawWireName.Load(); got != "mcp.guide.overview" {
		t.Fatalf("wire tool name sent to MCP = %v, want mcp.guide.overview", got)
	}
}

func TestAgentMCPEmptySelectionToolsFallsBackToServerVariables(t *testing.T) {
	db := setupComponentTestDB(t)
	if err := db.AutoMigrate(&entity.MCPServer{}); err != nil {
		t.Fatal(err)
	}
	pushComponentDB(t, db)
	if err := db.Create(&entity.MCPServer{
		ID:         "dyn-empty-sel",
		TenantID:   "tenant",
		Name:       "QLTN_UserMCP_Local",
		URL:        "https://example.com/mcp/v1/user",
		ServerType: mcpclient.TransportStreamableHTTP,
		Variables: entity.JSONMap{
			"auth_policy": map[string]any{
				"mode":          "dynamic",
				"target_header": "Authorization",
				"scheme":        "passthrough",
			},
			"tools": map[string]any{
				"mcp.guide.overview": map[string]any{"name": "mcp.guide.overview"},
				"core.schema.list":   map[string]any{"name": "core.schema.list"},
			},
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	addAgentMCPPermissionFixtures(t, db)
	state := runtime.NewCanvasState("run", "task")
	state.Sys["tenant_id"] = "tenant"
	state.Sys["user_id"] = "tenant"
	state.Sys["canvas_id"] = "canvas"
	baseCtx := permission.WithIdentity(withStateForTest(t.Context(), state), "tenant", "tenant")
	p := mergeAgentParam(AgentParam{}, map[string]any{
		"mcp": []any{map[string]any{"mcp_id": "dyn-empty-sel", "tools": map[string]any{}}},
	})

	// Without dynamic runtime auth, server must still be cleanly omitted.
	omitted, err := buildAgentTools(baseCtx, p)
	if err != nil || len(omitted) != 0 {
		t.Fatalf("expected 0 tools without runtime auth, got len=%d err=%v", len(omitted), err)
	}

	// With dynamic runtime auth, fallback loads all cached tools with sanitized names.
	authCtx := mcpclient.WithRuntimeAuth(baseCtx, "Bearer test-jwt-value")
	bound, err := buildAgentTools(authCtx, p)
	if err != nil {
		t.Fatalf("buildAgentTools with runtime auth: %v", err)
	}
	want := []string{"core_schema_list_0", "mcp_guide_overview_1"}
	if len(bound) != len(want) {
		t.Fatalf("got %d tools, want %d", len(bound), len(want))
	}
	for i, tl := range bound {
		info, iErr := tl.Info(authCtx)
		if iErr != nil {
			t.Fatal(iErr)
		}
		if info.Name != want[i] {
			t.Fatalf("tool[%d].Name = %q, want %q", i, info.Name, want[i])
		}
	}
}
