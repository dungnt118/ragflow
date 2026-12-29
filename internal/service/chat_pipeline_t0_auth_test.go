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
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ragflow/internal/agent/canvas"
	"ragflow/internal/agent/component"
	"ragflow/internal/common"
	"ragflow/internal/entity"
	"ragflow/internal/entity/models"
	extmcp "ragflow/internal/ext/mcp"
	mcpclient "ragflow/internal/mcp/client"
	"ragflow/internal/permission"
	"ragflow/internal/permission/testsupport"
	"ragflow/internal/utility"
)

func TestT0Eligible_MCP07_BypassWhenRuntimeAuthPresent(t *testing.T) {
	t.Setenv("RAGFLOW_T0_CACHE_ENABLED", "true")

	chat := &entity.Chat{ID: "chat-t0-auth-1", TenantID: "tenant-1"}
	messages := []map[string]interface{}{
		{"role": "user", "content": "tra cứu công nợ căn hộ A101"},
	}

	if !t0Eligible(context.Background(), chat, messages, nil, false, "", false, nil) {
		t.Fatal("expected t0Eligible=true when T0 cache is enabled and no runtime MCP auth is present")
	}

	authCtx := mcpclient.WithRuntimeAuth(context.Background(), "Bearer eyJ.dynamic.mcp.token")
	if t0Eligible(authCtx, chat, messages, nil, false, "", false, nil) {
		t.Fatal("expected t0Eligible=false when X-MCP-Authorization runtime auth is present in context")
	}
}

func TestWriteChatbotRunEvent_MCPAuthSignalsContract(t *testing.T) {
	cases := []struct {
		name      string
		event     string
		errorCode string
		tool      string
	}{
		{
			name:      "mcp_auth_expired",
			event:     extmcp.EventAuthExpired,
			errorCode: "TOKEN_EXPIRED",
			tool:      "qltn_lookup_bill",
		},
		{
			name:      "mcp_auth_cleared",
			event:     extmcp.EventAuthCleared,
			errorCode: "CREDENTIAL_REVOKED",
			tool:      "qltn_lookup_bill",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			events := make(chan canvas.RunEvent, 2)
			emit := func(typ, data string) {
				canvas.PushEvent(context.Background(), events, canvas.RunEvent{
					Type:      typ,
					Data:      data,
					MessageID: "msg-1",
					SessionID: "sess-1",
					CreatedAt: time.Now().Unix(),
				})
			}

			ctx := extmcp.WithAuthSignalEmitter(context.Background(), emit)
			extmcp.EmitAuthSignal(ctx, tc.event, tc.errorCode, tc.tool)

			var ev canvas.RunEvent
			select {
			case ev = <-events:
			default:
				t.Fatal("expected RunEvent to be emitted")
			}

			rec := httptest.NewRecorder()
			if err := WriteChatbotRunEvent(rec, ev); err != nil {
				t.Fatalf("WriteChatbotRunEvent: %v", err)
			}
			raw := strings.TrimSpace(rec.Body.String())
			if !strings.HasPrefix(raw, "data:") {
				t.Fatalf("unexpected SSE frame: %q", raw)
			}
			var env map[string]any
			if err := json.Unmarshal([]byte(strings.TrimPrefix(raw, "data:")), &env); err != nil {
				t.Fatalf("unmarshal SSE frame: %v", err)
			}
			if env["event"] != tc.event {
				t.Fatalf("SSE event = %v, want %q", env["event"], tc.event)
			}
			data, ok := env["data"].(map[string]any)
			if !ok {
				t.Fatalf("SSE data is not JSON object: %#v", env["data"])
			}
			if data["error_code"] != tc.errorCode || data["tool"] != tc.tool {
				t.Fatalf("SSE data = %#v, want error_code=%q tool=%q", data, tc.errorCode, tc.tool)
			}
			if len(data) != 2 {
				t.Fatalf("SSE data must contain strictly error_code and tool, got %#v", data)
			}
		})
	}
}

// TestRunAgent_DynamicMCP401EmitsSSEAndFallsBack verifies the thin hook in
// internal/service/agent.go (extmcp.WithAuthSignalEmitter) end to end:
// RunAgent -> AgentComponent -> MCPToolAdapter -> 401 dynamic MCP -> SSE event
// on the RunAgent stream + graceful LLM fallback with zero token leakage.
func TestRunAgent_DynamicMCP401EmitsSSEAndFallsBack(t *testing.T) {
	const runtimeSecret = "eyJdynamicSecretTokenForRunAgent999"
	const rawBodySecret = "RAW_UPSTREAM_401_DEBUG_SECRET_888"

	cases := []struct {
		name      string
		errorCode string
		wantEvent string
	}{
		{name: "TOKEN_EXPIRED", errorCode: "TOKEN_EXPIRED", wantEvent: extmcp.EventAuthExpired},
		{name: "CREDENTIAL_REVOKED", errorCode: "CREDENTIAL_REVOKED", wantEvent: extmcp.EventAuthCleared},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := setupServiceTestDB(t)
			if err := db.AutoMigrate(&entity.UserCanvasVersion{}, &entity.APIToken{},
				&entity.TenantModelProvider{}, &entity.TenantModelInstance{},
				&entity.TenantModel{}, &entity.MCPServer{}); err != nil {
				t.Fatal(err)
			}
			pushServiceDB(t, db)
			if err := testsupport.PrepareEnterprisePermissionFixture(db, "tenant-1", "user-1"); err != nil {
				t.Fatalf("prepare permission fixture: %v", err)
			}
			previousInvoker := component.GetDefaultChatInvokerForTest()
			component.SetDefaultChatInvoker(nil)
			t.Cleanup(func() { component.SetDefaultChatInvoker(previousInvoker) })
			t.Setenv(common.EnvAllowAnyHost, "true")
			t.Setenv("RAGFLOW_MCP_DYNAMIC_AUTH_ENABLED", "true")
			t.Setenv("RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS", "false")
			if err := models.InitProviderManager("../../conf/models"); err != nil {
				t.Fatal(err)
			}

			var mcpHits atomic.Int32
			mcpSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mcpHits.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				fmt.Fprintf(w, `{"status":"error","errorCode":%q,"debug":%q}`, tc.errorCode, rawBodySecret)
			}))
			defer mcpSrv.Close()

			previousPinned := utility.PinnedHTTPClient
			utility.PinnedHTTPClient = func(string, string, time.Duration) *http.Client { return mcpSrv.Client() }
			t.Cleanup(func() { utility.PinnedHTTPClient = previousPinned })

			const kbAnswer = "Fallback answer from Knowledge Base."
			var sawFallbackToolMsg atomic.Bool
			llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Stream   bool `json:"stream"`
					Messages []struct {
						Role    string `json:"role"`
						Content any    `json:"content"`
					} `json:"messages"`
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				hasToolMsg := false
				for _, m := range req.Messages {
					if m.Role == "tool" {
						hasToolMsg = true
						s := fmt.Sprint(m.Content)
						if strings.Contains(s, "[MCP_FALLBACK]") && strings.Contains(s, tc.errorCode) {
							sawFallbackToolMsg.Store(true)
						}
						if strings.Contains(s, runtimeSecret) || strings.Contains(s, rawBodySecret) {
							t.Errorf("secret leaked into tool message sent to LLM: %s", s)
						}
					}
				}
				if len(req.Messages) > 0 && strings.Contains(fmt.Sprint(req.Messages[0].Content), "memory summarizer") {
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(map[string]any{
						"choices": []any{map[string]any{
							"message":       map[string]any{"role": "assistant", "content": "summarized"},
							"finish_reason": "stop",
						}},
					})
					return
				}
				if !req.Stream && !hasToolMsg {
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(map[string]any{
						"choices": []any{map[string]any{
							"index":         0,
							"finish_reason": "tool_calls",
							"message": map[string]any{
								"role": "assistant",
								"tool_calls": []any{map[string]any{
									"id":   "call_auth_1",
									"type": "function",
									"function": map[string]any{
										"name":      "lookup_bill_0",
										"arguments": `{"unit":"A101"}`,
									},
								}},
							},
						}},
					})
					return
				}
				if !req.Stream {
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(map[string]any{
						"choices": []any{map[string]any{
							"index":         0,
							"message":       map[string]any{"role": "assistant", "content": kbAnswer},
							"finish_reason": "stop",
						}},
					})
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				raw, _ := json.Marshal(map[string]any{
					"choices": []any{map[string]any{
						"index":         0,
						"delta":         map[string]any{"role": "assistant", "content": kbAnswer},
						"finish_reason": "stop",
					}},
				})
				fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", raw)
			}))
			defer llm.Close()

			canvasID, sessionID := "canvas-mcp-401-"+tc.name, "session-mcp-401-"+tc.name
			dsl := map[string]any{
				"components": map[string]any{
					"begin_0": map[string]any{
						"obj":        map[string]any{"component_name": "Begin", "params": map[string]any{}},
						"downstream": []any{"Agent:worker"},
					},
					"Agent:worker": map[string]any{
						"obj": map[string]any{
							"component_name": "Agent",
							"params": map[string]any{
								"llm_id":     "fixture-model",
								"driver":     "OpenAI-API-Compatible",
								"api_key":    "synthetic-key",
								"base_url":   llm.URL,
								"prompts":    []any{map[string]any{"role": "user", "content": "{sys.query}"}},
								"cite":       false,
								"max_rounds": 3,
								"mcp": []any{map[string]any{
									"mcp_id": "mcp-dynamic-401",
									"tools": map[string]any{
										"lookup_bill": map[string]any{
											"name": "lookup_bill",
											"inputSchema": map[string]any{
												"type":       "object",
												"properties": map[string]any{"unit": map[string]any{"type": "string"}},
											},
										},
									},
								}},
							},
						},
						"upstream": []any{"begin_0"},
					},
				},
				"path": []any{},
			}
			makeCanvasWithDSL(t, canvasID, "user-1", "tenant-1", "version-mcp-401-"+tc.name, dsl)
			modelExtra, _ := json.Marshal(map[string]string{"base_url": llm.URL})
			for _, row := range []any{
				&entity.TenantModelProvider{ID: "provider-401", UserID: "user-1", TenantID: "tenant-1", ProviderName: "OpenAI-API-Compatible"},
				&entity.TenantModelInstance{ID: "instance-401", ProviderID: "provider-401", InstanceName: "synthetic", APIKey: "synthetic-key", Status: "active", Extra: string(modelExtra)},
				&entity.TenantModel{ID: "fixture-model", ModelName: "fixture-model", ProviderID: "provider-401", InstanceID: "instance-401", ModelType: int(entity.ModelTypeChat), Status: "active", Extra: "{}"},
				&entity.MCPServer{
					ID:         "mcp-dynamic-401",
					TenantID:   "tenant-1",
					Name:       "dynamic user-mcp",
					URL:        mcpSrv.URL,
					ServerType: mcpclient.TransportStreamableHTTP,
					Variables: entity.JSONMap{
						"auth_policy": map[string]any{
							"mode":          "dynamic",
							"target_header": "Authorization",
							"scheme":        "bearer",
						},
					},
				},
			} {
				if err := db.Create(row).Error; err != nil {
					t.Fatal(err)
				}
			}

			ctx := permission.WithIdentity(t.Context(), "user-1", "tenant-1")
			ctx = mcpclient.WithRuntimeAuth(ctx, "Bearer "+runtimeSecret)
			ctx = WithAgentSessionID(ctx, sessionID)

			tracker, _ := newAgentCancelTracker(t)
			svc := NewAgentServiceWithOptions(nil, nil, tracker)
			events, err := svc.RunAgent(ctx, canvasID, sessionID, "", "Tra cứu hóa đơn căn hộ A101", nil)
			if err != nil {
				t.Fatalf("RunAgent: %v", err)
			}

			var authEvents []canvas.RunEvent
			var errorEvents []canvas.RunEvent
			var streamed strings.Builder
			var nodeAnswer string
			deadline := time.After(15 * time.Second)
		loop:
			for {
				select {
				case ev, ok := <-events:
					if !ok {
						break loop
					}
					switch ev.Type {
					case extmcp.EventAuthExpired, extmcp.EventAuthCleared:
						authEvents = append(authEvents, ev)
					case "error":
						errorEvents = append(errorEvents, ev)
					case "message":
						var m canvas.MessageEvent
						if json.Unmarshal([]byte(ev.Data), &m) == nil {
							streamed.WriteString(m.Content)
						}
					case "node_finished":
						var n canvas.NodeFinishedData
						if json.Unmarshal([]byte(ev.Data), &n) == nil && n.ComponentID == "Agent:worker" {
							if outs, ok := n.Outputs.(map[string]any); ok {
								nodeAnswer, _ = outs["content"].(string)
							}
						}
					}
				case <-deadline:
					t.Fatal("RunAgent timed out")
				}
			}

			if mcpHits.Load() == 0 {
				t.Fatal("expected dynamic MCP server to be invoked")
			}
			if len(errorEvents) != 0 {
				t.Fatalf("expected 0 error events (graceful fallback), got %+v", errorEvents)
			}
			if !sawFallbackToolMsg.Load() {
				t.Fatal("expected LLM to receive structured [MCP_FALLBACK] tool output")
			}
			if !strings.Contains(streamed.String(), kbAnswer) && !strings.Contains(nodeAnswer, kbAnswer) {
				t.Fatalf("expected fallback KB answer %q in stream (%q) or node output (%q)", kbAnswer, streamed.String(), nodeAnswer)
			}
			if len(authEvents) != 1 || authEvents[0].Type != tc.wantEvent {
				t.Fatalf("auth SSE events = %+v, want 1 event of type %q", authEvents, tc.wantEvent)
			}
			if strings.Contains(authEvents[0].Data, runtimeSecret) || strings.Contains(authEvents[0].Data, rawBodySecret) {
				t.Fatalf("secret leaked in SSE event data: %q", authEvents[0].Data)
			}
			var payload extmcp.AuthSignalPayload
			if err := json.Unmarshal([]byte(authEvents[0].Data), &payload); err != nil {
				t.Fatalf("unmarshal auth SSE payload: %v", err)
			}
			if payload.ErrorCode != tc.errorCode || payload.Tool != "lookup_bill" {
				t.Fatalf("auth SSE payload = %+v, want error_code=%q tool=lookup_bill", payload, tc.errorCode)
			}
		})
	}
}
