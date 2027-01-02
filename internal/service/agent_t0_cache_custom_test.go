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

	"gorm.io/gorm"

	"ragflow/internal/agent/canvas"
	"ragflow/internal/agent/component"
	agenttool "ragflow/internal/agent/tool"
	"ragflow/internal/common"
	"ragflow/internal/entity"
	"ragflow/internal/entity/models"
	extt0 "ragflow/internal/ext/t0cache"
	exttelemetry "ragflow/internal/ext/telemetry"
	mcpclient "ragflow/internal/mcp/client"
	"ragflow/internal/permission"
	"ragflow/internal/permission/testsupport"
	"ragflow/internal/utility"
)

type stubAgentRetrievalService struct {
	chunks []agenttool.RetrievalChunk
}

func (s *stubAgentRetrievalService) Search(_ context.Context, _ *gorm.DB, _ agenttool.RetrievalRequest) ([]agenttool.RetrievalChunk, error) {
	return s.chunks, nil
}

func collectRunEvents(t *testing.T, events <-chan canvas.RunEvent) (answer string, wf map[string]any, ref map[string]any) {
	t.Helper()
	var sb strings.Builder
	deadline := time.After(15 * time.Second)
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return sb.String(), wf, ref
			}
			switch ev.Type {
			case "message":
				var m canvas.MessageEvent
				if json.Unmarshal([]byte(ev.Data), &m) == nil {
					sb.WriteString(m.Content)
				}
			case "message_end":
				var me canvas.MessageEndEvent
				if json.Unmarshal([]byte(ev.Data), &me) == nil {
					if m, ok := me.Reference.(map[string]any); ok && len(m) > 0 {
						ref = m
					}
				}
			case "workflow_finished":
				_ = json.Unmarshal([]byte(ev.Data), &wf)
			}
		case <-deadline:
			t.Fatal("RunAgent event stream timed out")
		}
	}
}

func TestRunAgent_T0CacheFAQHitInvalidationAndMCPBypass(t *testing.T) {
	extt0.ResetKBRevisionsForTest()
	DefaultT0Cache().FlushTenant(t.Context(), "tenant-t0")

	db := setupServiceTestDB(t)
	if err := db.AutoMigrate(
		&entity.UserCanvasVersion{},
		&entity.APIToken{},
		&entity.TenantModelProvider{},
		&entity.TenantModelInstance{},
		&entity.TenantModel{},
		&entity.MCPServer{},
		&entity.Knowledgebase{},
		&entity.Document{},
		&entity.LLMUsageLog{},
		&entity.LLMPricingConfig{},
	); err != nil {
		t.Fatal(err)
	}
	pushServiceDB(t, db)
	if err := testsupport.PrepareEnterprisePermissionFixture(db, "tenant-t0", "user-a"); err != nil {
		t.Fatalf("prepare permission fixture: %v", err)
	}
	if err := testsupport.PrepareEnterprisePermissionFixture(db, "tenant-t0", "user-b"); err != nil {
		t.Fatalf("prepare permission fixture user-b: %v", err)
	}

	previousInvoker := component.GetDefaultChatInvokerForTest()
	component.SetDefaultChatInvoker(nil)
	t.Cleanup(func() { component.SetDefaultChatInvoker(previousInvoker) })

	prevRetrieval := agenttool.GetRetrievalService()
	agenttool.SetRetrievalService(&stubAgentRetrievalService{
		chunks: []agenttool.RetrievalChunk{{
			ID:           "chunk-faq-1",
			Content:      "Giờ thi công căn hộ từ 08:00 đến 17:00 từ thứ 2 đến thứ 6.",
			DocumentID:   "doc-faq-1",
			DocumentName: "Noi_Quy_Thi_Cong.md",
			Score:        0.92,
		}},
	})
	t.Cleanup(func() { agenttool.SetRetrievalService(prevRetrieval) })

	t.Setenv(common.EnvAllowAnyHost, "true")
	t.Setenv("RAGFLOW_MCP_DYNAMIC_AUTH_ENABLED", "true")
	t.Setenv("RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS", "false")
	t.Setenv("RAGFLOW_T0_CACHE_ENABLED", "true")
	if err := models.InitProviderManager("../../conf/models"); err != nil {
		t.Fatal(err)
	}

	var mcpCalls atomic.Int32
	mcpSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mcpCalls.Add(1)
		authHeader := r.Header.Get("Authorization")
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		method, _ := req["method"].(string)
		w.Header().Set("Content-Type", "application/json")
		if method == "initialize" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req["id"],
				"result":  map[string]any{"protocolVersion": "2024-11-05", "capabilities": map[string]any{}},
			})
			return
		}
		replyText := "UNKNOWN_USER"
		if strings.Contains(authHeader, "TOKEN_USER_A") {
			replyText = "USER_A_PRIVATE_BILL_500K"
		} else if strings.Contains(authHeader, "TOKEN_USER_B") {
			replyText = "USER_B_PRIVATE_BILL_900K"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      req["id"],
			"result": map[string]any{
				"content": []any{map[string]any{"type": "text", "text": replyText}},
			},
		})
	}))
	defer mcpSrv.Close()

	previousPinned := utility.PinnedHTTPClient
	utility.PinnedHTTPClient = func(string, string, time.Duration) *http.Client { return mcpSrv.Client() }
	t.Cleanup(func() { utility.PinnedHTTPClient = previousPinned })

	var llmCalls atomic.Int32
	var faqVersion atomic.Int32
	faqVersion.Store(1)

	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Stream   bool `json:"stream"`
			Messages []struct {
				Role    string `json:"role"`
				Content any    `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if len(req.Messages) > 0 && strings.Contains(fmt.Sprint(req.Messages[0].Content), "memory summarizer") {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []any{map[string]any{
					"message":       map[string]any{"role": "assistant", "content": "summary"},
					"finish_reason": "stop",
				}},
			})
			return
		}
		llmCalls.Add(1)

		userPrompt := ""
		toolOutput := ""
		hasToolMsg := false
		for _, m := range req.Messages {
			if m.Role == "user" {
				userPrompt = fmt.Sprint(m.Content)
			}
			if m.Role == "tool" {
				hasToolMsg = true
				toolOutput = fmt.Sprint(m.Content)
			}
		}

		isLiveBill := strings.Contains(strings.ToLower(userPrompt), "hóa đơn")
		sendToolCall := func(toolName, argsJSON string) {
			if !req.Stream {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"choices": []any{map[string]any{
						"index":         0,
						"finish_reason": "tool_calls",
						"message": map[string]any{
							"role": "assistant",
							"tool_calls": []any{map[string]any{
								"id":   "call_1",
								"type": "function",
								"function": map[string]any{
									"name":      toolName,
									"arguments": argsJSON,
								},
							}},
						},
					}},
				})
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			raw, _ := json.Marshal(map[string]any{
				"choices": []any{map[string]any{
					"index": 0,
					"delta": map[string]any{
						"role": "assistant",
						"tool_calls": []any{map[string]any{
							"index": 0,
							"id":    "call_1",
							"type":  "function",
							"function": map[string]any{
								"name":      toolName,
								"arguments": argsJSON,
							},
						}},
					},
					"finish_reason": "tool_calls",
				}},
			})
			fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", raw)
		}

		if !hasToolMsg {
			if isLiveBill {
				sendToolCall("lookup_bill_0", `{"unit":"A101"}`)
			} else {
				sendToolCall("search_my_dateset", `{"query":"giờ thi công"}`)
			}
			return
		}

		finalText := fmt.Sprintf("FAQ v%d: Giờ thi công 08:00-17:00.", faqVersion.Load())
		if isLiveBill {
			finalText = "Kết quả MCP: " + toolOutput
		}
		if !req.Stream {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []any{map[string]any{
					"index":         0,
					"message":       map[string]any{"role": "assistant", "content": finalText},
					"finish_reason": "stop",
				}},
			})
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		raw, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{
				"index":         0,
				"delta":         map[string]any{"role": "assistant", "content": finalText},
				"finish_reason": "stop",
			}},
		})
		fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", raw)
	}))
	defer llm.Close()

	now := time.Now().UnixMilli()
	docName := "Noi_Quy_Thi_Cong.md"
	canvasID := "canvas-t0-hybrid"
	kbID := "kb-t0-mulberry"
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
						"llm_id":     "fixture-model-t0",
						"driver":     "OpenAI-API-Compatible",
						"api_key":    "synthetic-key",
						"base_url":   llm.URL,
						"prompts":    []any{map[string]any{"role": "user", "content": "{sys.query}"}},
						"cite":       false,
						"max_rounds": 3,
						"tools": []any{map[string]any{
							"component_name": "Retrieval",
							"name":           "Retrieval",
							"params": map[string]any{
								"dataset_ids":    []any{kbID},
								"retrieval_from": "dataset",
								"top_n":          5,
							},
						}},
						"mcp": []any{map[string]any{
							"mcp_id": "mcp-dynamic-t0",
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
				"upstream":   []any{"begin_0"},
				"downstream": []any{"Message:reply"},
			},
			"Message:reply": map[string]any{
				"obj": map[string]any{
					"component_name": "Message",
					"params": map[string]any{
						"content":       []any{"{Agent:worker@content}"},
						"output_format": "markdown",
					},
				},
				"upstream":   []any{"Agent:worker"},
				"downstream": []any{},
			},
		},
		"path": []any{},
	}
	makeCanvasWithDSL(t, canvasID, "user-a", "tenant-t0", "ver-t0-1", dsl)
	if err := db.Model(&entity.UserCanvas{}).Where("id = ?", canvasID).Update("permission", "team").Error; err != nil {
		t.Fatal(err)
	}
	activeStatus := "1"
	if err := db.Create(&entity.UserTenant{ID: "ut-t0-user-b", UserID: "user-b", TenantID: "tenant-t0", Role: "normal", Status: &activeStatus}).Error; err != nil {
		t.Fatal(err)
	}
	modelExtra, _ := json.Marshal(map[string]string{"base_url": llm.URL})
	for _, row := range []any{
		&entity.Knowledgebase{ID: kbID, TenantID: "tenant-t0", Name: "Mulberry KB", Permission: "team", DocNum: 1, ChunkNum: 1, Version: 1, BaseModel: entity.BaseModel{UpdateTime: &now}},
		&entity.Document{ID: "doc-faq-1", KbID: kbID, Name: &docName, ParserConfig: entity.JSONMap{}, ChunkNum: 1, BaseModel: entity.BaseModel{UpdateTime: &now}},
		&entity.TenantModelProvider{ID: "provider-t0", UserID: "user-a", TenantID: "tenant-t0", ProviderName: "OpenAI-API-Compatible"},
		&entity.TenantModelInstance{ID: "instance-t0", ProviderID: "provider-t0", InstanceName: "synthetic", APIKey: "synthetic-key", Status: "active", Extra: string(modelExtra)},
		&entity.TenantModel{ID: "fixture-model-t0", ModelName: "fixture-model-t0", ProviderID: "provider-t0", InstanceID: "instance-t0", ModelType: int(entity.ModelTypeChat), Status: "active", Extra: "{}"},
		&entity.MCPServer{
			ID:         "mcp-dynamic-t0",
			TenantID:   "tenant-t0",
			Name:       "dynamic user-mcp",
			URL:        mcpSrv.URL,
			ServerType: mcpclient.TransportStreamableHTTP,
			Variables: entity.JSONMap{
				"auth_policy": map[string]any{"mode": "dynamic", "target_header": "Authorization", "scheme": "bearer"},
			},
		},
	} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}

	tracker, _ := newAgentCancelTracker(t)
	svc := NewAgentServiceWithOptions(nil, nil, tracker)

	runTurn := func(userID, token, sessID, query string) (string, map[string]any, map[string]any) {
		ctx := permission.WithIdentity(t.Context(), userID, "tenant-t0")
		ctx = mcpclient.WithRuntimeAuth(ctx, "Bearer "+token)
		ctx = WithAgentSessionID(ctx, sessID)
		events, err := svc.RunAgent(ctx, canvasID, sessID, "", query, nil)
		if err != nil {
			t.Fatalf("RunAgent(%s, %q): %v", userID, query, err)
		}
		return collectRunEvents(t, events)
	}

	// 1. Pure-KB FAQ miss (populates T0 cache).
	ans1, wf1, ref1 := runTurn("user-a", "TOKEN_USER_A", "sess-faq-1", "Giờ thi công căn hộ?")
	if !strings.Contains(ans1, "FAQ v1") {
		t.Fatalf("turn 1 answer = %q, want FAQ v1", ans1)
	}
	if ref1 == nil {
		t.Fatal("turn 1 expected KB reference")
	}
	if hit, _ := wf1["t0_cache_hit"].(bool); hit {
		t.Fatal("turn 1 must be a cache miss")
	}
	callsAfterTurn1 := llmCalls.Load()
	if callsAfterTurn1 == 0 {
		t.Fatal("turn 1 should have invoked LLM")
	}

	// 2. Repeated FAQ from User B (different capitalization/spaces) -> T0 CACHE HIT (0 LLM calls, 0 tokens).
	ans2, wf2, ref2 := runTurn("user-b", "TOKEN_USER_B", "sess-faq-2", "  giờ  thi công căn hộ? ")
	if ans2 != ans1 {
		t.Fatalf("turn 2 cached answer = %q, want %q", ans2, ans1)
	}
	if hit, _ := wf2["t0_cache_hit"].(bool); !hit {
		t.Fatalf("turn 2 expected t0_cache_hit=true, got wf=%#v", wf2)
	}
	if llmCalls.Load() != callsAfterTurn1 {
		t.Fatalf("turn 2 cache hit must invoke 0 LLM calls, before=%d after=%d", callsAfterTurn1, llmCalls.Load())
	}
	if usageMap, ok := wf2["usage"].(map[string]any); !ok || usageMap["total_tokens"] != float64(0) {
		t.Fatalf("turn 2 cache hit must report 0 total_tokens, got %#v", wf2["usage"])
	}
	if ref2 == nil {
		t.Fatal("turn 2 cache hit must preserve KB reference")
	}

	// 3. KB update invalidates T0 Cache immediately.
	faqVersion.Store(2)
	extt0.BumpKBRevision(t.Context(), kbID)
	ans3, wf3, _ := runTurn("user-a", "TOKEN_USER_A", "sess-faq-3", "Giờ thi công căn hộ?")
	if !strings.Contains(ans3, "FAQ v2") {
		t.Fatalf("turn 3 after KB bump should regenerate FAQ v2, got %q", ans3)
	}
	if hit, _ := wf3["t0_cache_hit"].(bool); hit {
		t.Fatal("turn 3 after KB bump must be a cache miss")
	}

	// 4. User-MCP turn MUST NEVER be cached -> User A and User B receive strictly isolated live data.
	ansMCPA, wfMCPA, _ := runTurn("user-a", "TOKEN_USER_A", "sess-mcp-a", "Tra cứu hóa đơn căn hộ A101")
	if !strings.Contains(ansMCPA, "USER_A_PRIVATE_BILL_500K") {
		t.Fatalf("User A MCP answer = %q, want USER_A_PRIVATE_BILL_500K", ansMCPA)
	}
	if hit, _ := wfMCPA["t0_cache_hit"].(bool); hit {
		t.Fatal("User A MCP turn must never hit cache")
	}

	ansMCPB, wfMCPB, _ := runTurn("user-b", "TOKEN_USER_B", "sess-mcp-b", "Tra cứu hóa đơn căn hộ A101")
	if !strings.Contains(ansMCPB, "USER_B_PRIVATE_BILL_900K") {
		t.Fatalf("User B MCP answer = %q, want USER_B_PRIVATE_BILL_900K (possible cross-user cache leak!)", ansMCPB)
	}
	if strings.Contains(ansMCPB, "USER_A_PRIVATE_BILL_500K") {
		t.Fatalf("CRITICAL LEAK: User B received User A live MCP data: %q", ansMCPB)
	}
	if hit, _ := wfMCPB["t0_cache_hit"].(bool); hit {
		t.Fatal("User B MCP turn must never hit cache")
	}
	if mcpCalls.Load() < 2 {
		t.Fatalf("expected live MCP calls for both User A and User B, got %d", mcpCalls.Load())
	}
}

func TestTokenAnalytics_RecordUsageSyncResolvesTenantModelUUID(t *testing.T) {
	exttelemetry.ClearCache()
	db := setupServiceTestDB(t)
	if err := db.AutoMigrate(
		&entity.LLMUsageLog{},
		&entity.LLMPricingConfig{},
		&entity.TenantModelProvider{},
		&entity.TenantModelInstance{},
		&entity.TenantModel{},
	); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UnixMilli()
	for _, row := range []any{
		&entity.TenantModelProvider{ID: "p-gem", TenantID: "t-tel", UserID: "u1", ProviderName: "Gemini"},
		&entity.TenantModelInstance{ID: "i-gem", ProviderID: "p-gem", InstanceName: "RAG-Gemini", Status: "active"},
		&entity.TenantModel{ID: "9bb8cdc6b819487f862afabf14c412ff", ModelName: "gemini-2.5-flash", ProviderID: "p-gem", InstanceID: "i-gem", ModelType: int(entity.ModelTypeChat), Status: "active", BaseModel: entity.BaseModel{UpdateTime: &now}},
		&entity.TenantModelProvider{ID: "p-coh", TenantID: "t-tel", UserID: "u1", ProviderName: "Cohere"},
		&entity.TenantModelInstance{ID: "i-coh", ProviderID: "p-coh", InstanceName: "Cohere-Vercel", Status: "active"},
		&entity.TenantModel{ID: "1d22ae0886b24d1db7d0cb4bd869aa91", ModelName: "rerank-v3.5", ProviderID: "p-coh", InstanceID: "i-coh", ModelType: int(entity.ModelTypeRerank), Status: "active", BaseModel: entity.BaseModel{UpdateTime: &now}},
	} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}

	svc := NewTokenAnalyticsService()
	if err := svc.RecordUsageSync(t.Context(), db, &common.ModelUsage{
		TenantID:     "t-tel",
		ModelName:    "9bb8cdc6b819487f862afabf14c412ff",
		Type:         "chat",
		InputTokens:  120,
		OutputTokens: 30,
		TotalTokens:  150,
	}); err != nil {
		t.Fatalf("RecordUsageSync uuid chat: %v", err)
	}
	if err := svc.RecordUsageSync(t.Context(), db, &common.ModelUsage{
		TenantID:     "t-tel",
		ProviderName: "Unknown",
		ModelName:    "1d22ae0886b24d1db7d0cb4bd869aa91",
		Type:         "rerank",
		InputTokens:  80,
		TotalTokens:  80,
	}); err != nil {
		t.Fatalf("RecordUsageSync uuid rerank: %v", err)
	}

	var rows []entity.LLMUsageLog
	if err := db.Where("tenant_id = ?", "t-tel").Order("model_type ASC").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 usage rows, got %d", len(rows))
	}
	for _, r := range rows {
		if strings.EqualFold(r.ProviderName, "Unknown") || r.ProviderName == "" {
			t.Fatalf("found Unknown provider_name in row: %+v", r)
		}
		if r.ModelType == "chat" && (r.ProviderName != "Gemini" || r.ModelName != "gemini-2.5-flash") {
			t.Fatalf("chat row = (%s, %s), want (Gemini, gemini-2.5-flash)", r.ProviderName, r.ModelName)
		}
		if r.ModelType == "rerank" && (r.ProviderName != "Cohere" || r.ModelName != "rerank-v3.5") {
			t.Fatalf("rerank row = (%s, %s), want (Cohere, rerank-v3.5)", r.ProviderName, r.ModelName)
		}
	}
}
