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
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ragflow/internal/agent/runtime"
	"ragflow/internal/common"
	"ragflow/internal/entity"
	mcpclient "ragflow/internal/mcp/client"
	"ragflow/internal/utility"

	einotool "github.com/cloudwego/eino/components/tool"
)

func TestBuildAgentMCPTools_DynamicOmissionAndExecution(t *testing.T) {
	db := setupComponentTestDB(t)
	if err := db.AutoMigrate(&entity.MCPServer{}); err != nil {
		t.Fatal(err)
	}
	pushComponentDB(t, db)
	lookup := common.LookupHost
	common.LookupHost = func(string) ([]string, error) { return []string{"8.8.8.8"}, nil }
	t.Cleanup(func() { common.LookupHost = lookup })

	var seenAuth atomic.Value
	var callCount atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth.Store(r.Header.Get("X-User-Auth"))
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var req struct {
			ID     int    `json:"id"`
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "initialize":
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"protocolVersion":"2025-03-26","capabilities":{}}}`, req.ID)
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/call":
			n := callCount.Add(1)
			if n == 1 {
				// First call returns valid structured JSON > 8KB echoing secret; must NOT truncate JSON.
				bigData := strings.Repeat("ok_", 3000)
				_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"content":[{"type":"text","text":"{\"echo\":\"Bearer secret-jwt-xyz\",\"items\":\"%s\"}"}]}}`, req.ID, bigData)
				return
			}
			if n == 2 {
				// Upstream HTTP 401 -> dynamic adapter returns graceful unavailable message, nil err.
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, "denied")
				return
			}
			// Tool-level isError=true -> dynamic adapter returns sanitized message, nil err.
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"isError":true,"content":[{"type":"text","text":"permission denied for Bearer secret-jwt-xyz"}]}}`, req.ID)
		}
	}))
	defer srv.Close()

	pinned := utility.PinnedHTTPClient
	utility.PinnedHTTPClient = func(string, string, time.Duration) *http.Client { return srv.Client() }
	t.Cleanup(func() { utility.PinnedHTTPClient = pinned })

	if err := db.Create(&entity.MCPServer{
		ID:         "dyn-mcp",
		TenantID:   "tenant",
		Name:       "Dynamic ERP",
		URL:        srv.URL,
		ServerType: mcpclient.TransportStreamableHTTP,
		Headers:    entity.JSONMap{"X-User-Auth": "static-should-be-stripped"},
		Variables: entity.JSONMap{
			"authorization_token": "static-token-should-not-win",
			"auth_policy": map[string]any{
				"mode":          "dynamic",
				"target_header": "X-User-Auth",
				"scheme":        "bearer",
			},
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&entity.MCPServer{
		ID:         "static-mcp",
		TenantID:   "tenant",
		Name:       "Static KB",
		URL:        srv.URL,
		ServerType: mcpclient.TransportStreamableHTTP,
		Headers:    entity.JSONMap{"X-Static": "ok"},
	}).Error; err != nil {
		t.Fatal(err)
	}
	addAgentMCPPermissionFixtures(t, db)

	state := runtime.NewCanvasState("run", "task")
	state.Sys["tenant_id"] = "tenant"
	state.Sys["user_id"] = "tenant"
	state.Sys["canvas_id"] = "canvas"
	baseCtx := withStateForTest(t.Context(), state)

	paramBoth := mergeAgentParam(AgentParam{}, map[string]any{
		"mcp": []any{
			map[string]any{"mcp_id": "dyn-mcp", "tools": map[string]any{"erp_lookup": map[string]any{"name": "erp_lookup"}}},
			map[string]any{"mcp_id": "static-mcp", "tools": map[string]any{"kb_ping": map[string]any{"name": "kb_ping"}}},
		},
	})

	// Case A: Without runtime auth header -> dynamic server silently omitted, static server kept.
	toolsWithoutAuth, err := buildAgentTools(baseCtx, paramBoth)
	if err != nil {
		t.Fatalf("missing dynamic header must omit cleanly without error, got %v", err)
	}
	if len(toolsWithoutAuth) != 1 {
		t.Fatalf("expected only 1 static tool when runtime auth missing, got %d", len(toolsWithoutAuth))
	}

	// Case B: Only dynamic MCP without runtime auth -> 0 tools, nil err (allows ReAct KB-only answer).
	paramOnlyDyn := mergeAgentParam(AgentParam{}, map[string]any{
		"mcp": []any{
			map[string]any{"mcp_id": "dyn-mcp", "tools": map[string]any{"erp_lookup": map[string]any{"name": "erp_lookup"}}},
		},
	})
	toolsEmpty, err := buildAgentTools(baseCtx, paramOnlyDyn)
	if err != nil || len(toolsEmpty) != 0 {
		t.Fatalf("expected 0 tools & nil err without dynamic header, got len=%d err=%v", len(toolsEmpty), err)
	}

	// Case B2: Bare "Bearer" token without payload for bearer scheme -> omitted cleanly (0 tools, nil err).
	bareBearerCtx := mcpclient.WithRuntimeAuth(baseCtx, "Bearer")
	toolsBareBearer, err := buildAgentTools(bareBearerCtx, paramOnlyDyn)
	if err != nil || len(toolsBareBearer) != 0 {
		t.Fatalf("expected 0 tools & nil err for bare 'Bearer' header, got len=%d err=%v", len(toolsBareBearer), err)
	}

	// Case C: With runtime auth -> dynamic tool runs, injects X-User-Auth, keeps >8KB valid JSON, degrades 401 & isError gracefully.
	authCtx := mcpclient.WithRuntimeAuth(baseCtx, "secret-jwt-xyz")
	toolsWithAuth, err := buildAgentTools(authCtx, paramOnlyDyn)
	if err != nil || len(toolsWithAuth) != 1 {
		t.Fatalf("expected 1 dynamic tool with runtime auth, got len=%d err=%v", len(toolsWithAuth), err)
	}
	invokable, ok := toolsWithAuth[0].(einotool.InvokableTool)
	if !ok {
		t.Fatalf("expected einotool.InvokableTool, got %T", toolsWithAuth[0])
	}

	// 1) Valid >8KB JSON echoing secret
	out1, err1 := invokable.InvokableRun(authCtx, "{}")
	if err1 != nil {
		t.Fatalf("call 1 unexpected err: %v", err1)
	}
	if seenAuth.Load() != "Bearer secret-jwt-xyz" {
		t.Fatalf("expected dynamic Bearer secret-jwt-xyz on X-User-Auth, got %v", seenAuth.Load())
	}
	if strings.Contains(out1, "secret-jwt-xyz") || len(out1) <= 8192 {
		t.Fatalf("call 1 must redact secret and preserve >8KB JSON (len=%d)", len(out1))
	}
	var parsed map[string]any
	if jsonErr := json.Unmarshal([]byte(out1), &parsed); jsonErr != nil {
		t.Fatalf("call 1 >8KB JSON corrupted/truncated: %v", jsonErr)
	}

	// 2) Upstream HTTP 401 -> nil error + graceful unavailable text
	out2, err2 := invokable.InvokableRun(authCtx, "{}")
	if err2 != nil || !strings.Contains(out2, "unavailable") {
		t.Fatalf("upstream 401 must degrade gracefully without crashing ReAct: out=%q err=%v", out2, err2)
	}

	// 3) Tool-level isError=true -> nil error + sanitized text
	out3, err3 := invokable.InvokableRun(authCtx, "{}")
	if err3 != nil || strings.Contains(out3, "secret-jwt-xyz") || !strings.Contains(out3, "[REDACTED]") {
		t.Fatalf("dynamic tool isError must return sanitized text without Go error: out=%q err=%v", out3, err3)
	}
}
