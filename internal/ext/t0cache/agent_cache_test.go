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

package t0cache

import (
	"reflect"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"ragflow/internal/entity"
	mcpclient "ragflow/internal/mcp/client"
)

func setupT0TestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&entity.Knowledgebase{}, &entity.Document{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	now := int64(1798600000000)
	kb := &entity.Knowledgebase{
		ID:         "kb-mulberry",
		TenantID:   "t1",
		Name:       "KB Mulberry",
		Permission: "team",
		DocNum:     2,
		ChunkNum:   20,
		Version:    1,
		BaseModel:  entity.BaseModel{UpdateTime: &now},
	}
	if err := db.Create(kb).Error; err != nil {
		t.Fatalf("seed kb: %v", err)
	}
	docName := "noi-quy.md"
	doc := &entity.Document{
		ID:           "doc-1",
		KbID:         "kb-mulberry",
		Name:         &docName,
		ParserConfig: entity.JSONMap{},
		ChunkNum:     20,
		BaseModel:    entity.BaseModel{UpdateTime: &now},
	}
	if err := db.Create(doc).Error; err != nil {
		t.Fatalf("seed doc: %v", err)
	}
	return db
}

func sampleHybridDSL() map[string]any {
	return map[string]any{
		"components": map[string]any{
			"begin": map[string]any{
				"obj": map[string]any{"component_name": "Begin", "params": map[string]any{"mode": "conversational"}},
			},
			"Agent:Pilot": map[string]any{
				"obj": map[string]any{
					"component_name": "Agent",
					"params": map[string]any{
						"llm_id": "9bb8cdc6b819487f862afabf14c412ff",
						"mcp": []any{
							map[string]any{"mcp_id": "mcp-user-1", "tools": map[string]any{"core.content.count": map[string]any{}}},
						},
						"tools": []any{
							map[string]any{
								"component_name": "Retrieval",
								"params":         map[string]any{"dataset_ids": []any{"kb-mulberry"}},
							},
						},
					},
				},
			},
		},
		"globals": map[string]any{
			"sys.date":    "2027-01-02 10:00:00",
			"sys.user_id": "user-a",
		},
	}
}

func TestPreparePlan_StableAcrossUsersAndInvalidatesOnKBUpdate(t *testing.T) {
	ResetKBRevisionsForTest()
	db := setupT0TestDB(t)

	authCtx := mcpclient.WithRuntimeAuth(t.Context(), "Bearer user-a-token")
	dslUserA := sampleHybridDSL()
	dslUserB := sampleHybridDSL()
	dslUserB["globals"].(map[string]any)["sys.user_id"] = "user-b"
	dslUserB["globals"].(map[string]any)["sys.date"] = "2027-01-02 11:30:00"

	planA := PreparePlan(authCtx, PlanInput{
		TenantID: "t1",
		UserID:   "user-a",
		CanvasID: "canvas-mulberry",
		DSL:      dslUserA,
		Query:    "  Giờ Thi Công  Căn Hộ? ",
		DB:       db,
	})
	planB := PreparePlan(authCtx, PlanInput{
		TenantID: "t1",
		UserID:   "user-b",
		CanvasID: "canvas-mulberry",
		DSL:      dslUserB,
		Query:    "giờ thi công căn hộ?",
		DB:       db,
	})

	if !planA.EligibleRead || !planA.EligibleWrite {
		t.Fatalf("expected FAQ plan eligible, got %+v", planA)
	}
	if planA.NormalizedQuery != planB.NormalizedQuery {
		t.Fatalf("normalized queries differ: %q vs %q", planA.NormalizedQuery, planB.NormalizedQuery)
	}
	if !reflect.DeepEqual(planA.ScopeParts, planB.ScopeParts) {
		t.Fatalf("expected shared team KB FAQ scope across authenticated users, got %v vs %v", planA.ScopeParts, planB.ScopeParts)
	}
	if !reflect.DeepEqual(planA.KBStateTokens, planB.KBStateTokens) {
		t.Fatalf("expected matching KBStateTokens, got %v vs %v", planA.KBStateTokens, planB.KBStateTokens)
	}

	// Bump KB revision (e.g., Atlas UPSERT_API update or ingestion completion)
	// -> KBStateTokens MUST change immediately to invalidate stale FAQ cache.
	BumpKBRevision(t.Context(), "kb-mulberry")
	planAfterBump := PreparePlan(authCtx, PlanInput{
		TenantID: "t1",
		UserID:   "user-a",
		CanvasID: "canvas-mulberry",
		DSL:      dslUserA,
		Query:    "giờ thi công căn hộ?",
		DB:       db,
	})
	if reflect.DeepEqual(planA.KBStateTokens, planAfterBump.KBStateTokens) {
		t.Fatalf("KBStateTokens did not change after BumpKBRevision: %v", planAfterBump.KBStateTokens)
	}
}

func TestShouldStore_BlocksAllUserMCPAndAuthSignalTurns(t *testing.T) {
	ResetKBRevisionsForTest()
	db := setupT0TestDB(t)
	authCtx := mcpclient.WithRuntimeAuth(t.Context(), "Bearer tok")
	plan := PreparePlan(authCtx, PlanInput{
		TenantID: "t1",
		UserID:   "user-a",
		CanvasID: "canvas-mulberry",
		DSL:      sampleHybridDSL(),
		Query:    "Tôi quản lý bao nhiêu căn hộ?",
		DB:       db,
	})
	kbRef := map[string]any{
		"chunks": []any{map[string]any{"id": "c1", "content": "KB text"}},
	}

	// 1. Pure KB FAQ (0 MCP calls, KB chunks present) -> ALLOWED.
	_, cleanTrace := WithExecutionTrace(t.Context())
	if !ShouldStore(StoreCandidate{
		Plan:      plan,
		Trace:     cleanTrace,
		Answer:    "Giờ thi công từ 8h đến 17h.",
		Reference: kbRef,
		StateSnapshot: map[string]map[string]any{
			"Agent:Pilot": {
				"tool_invocations": []map[string]any{{"tool_name": "search_my_dateset"}},
			},
		},
	}) {
		t.Fatal("expected pure-KB FAQ turn to be cacheable")
	}

	// 2. Runtime trace recorded MCP tool call -> STRICTLY FORBIDDEN.
	mcpCtx, mcpTrace := WithExecutionTrace(t.Context())
	MarkMCPToolCalled(mcpCtx, "core.content.count")
	if ShouldStore(StoreCandidate{
		Plan:      plan,
		Trace:     mcpTrace,
		Answer:    "Bạn quản lý 120 căn hộ.",
		Reference: kbRef,
	}) {
		t.Fatal("MUST NEVER cache a turn that called User-MCP")
	}

	// 3. Even without trace, state snapshot contains a non-retrieval tool -> STRICTLY FORBIDDEN.
	if ShouldStore(StoreCandidate{
		Plan:      plan,
		Trace:     cleanTrace,
		Answer:    "Bạn quản lý 120 căn hộ.",
		Reference: kbRef,
		StateSnapshot: map[string]map[string]any{
			"Agent:Pilot": {
				"tool_invocations": []map[string]any{
					{"tool_name": "search_my_dateset"},
					{"tool_name": "core_content_count"},
				},
			},
		},
	}) {
		t.Fatal("MUST NEVER cache when state snapshot contains non-retrieval tool")
	}

	// 4. Auth signal emitted (401 expired/cleared fallback) -> STRICTLY FORBIDDEN.
	sigCtx, sigTrace := WithExecutionTrace(t.Context())
	MarkAuthSignal(sigCtx)
	if ShouldStore(StoreCandidate{
		Plan:      plan,
		Trace:     sigTrace,
		Answer:    "Phiên đã hết hạn...",
		Reference: kbRef,
	}) {
		t.Fatal("MUST NEVER cache a turn with MCP auth signal")
	}

	// 5. No KB chunks (e.g. refusal / greeting / no-retrieval) -> STRICTLY FORBIDDEN.
	if ShouldStore(StoreCandidate{
		Plan:      plan,
		Trace:     cleanTrace,
		Answer:    "Xin chào!",
		Reference: nil,
	}) {
		t.Fatal("MUST NEVER cache answers without KB retrieval evidence")
	}
}

func TestPreparePlan_SeparatesNoAuthFallbackFromAuthenticatedMode(t *testing.T) {
	ResetKBRevisionsForTest()
	db := setupT0TestDB(t)

	planNoAuth := PreparePlan(t.Context(), PlanInput{
		TenantID: "t1",
		UserID:   "anon",
		CanvasID: "canvas-mulberry",
		DSL:      sampleHybridDSL(),
		Query:    "Giờ thi công căn hộ?",
		DB:       db,
	})
	authCtx := mcpclient.WithRuntimeAuth(t.Context(), "Bearer tok")
	planWithAuth := PreparePlan(authCtx, PlanInput{
		TenantID: "t1",
		UserID:   "user-a",
		CanvasID: "canvas-mulberry",
		DSL:      sampleHybridDSL(),
		Query:    "Giờ thi công căn hộ?",
		DB:       db,
	})
	if planNoAuth.MCPMode != "no_auth" || planWithAuth.MCPMode != "auth" {
		t.Fatalf("expected mcp modes no_auth/auth, got %q/%q", planNoAuth.MCPMode, planWithAuth.MCPMode)
	}
	if reflect.DeepEqual(planNoAuth.ScopeParts, planWithAuth.ScopeParts) {
		t.Fatal("no_auth fallback bucket must stay isolated from authenticated MCP bucket")
	}
}
