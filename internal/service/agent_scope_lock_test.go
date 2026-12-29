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
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"ragflow/internal/agent/canvas"
	_ "ragflow/internal/agent/component"
	agenttool "ragflow/internal/agent/tool"
	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
)

type scopeRecordingRetrievalService struct {
	mu       sync.Mutex
	calls    int
	docScope []string
	ctxScope []string
	hasScope bool
}

func (r *scopeRecordingRetrievalService) Search(ctx context.Context, _ *gorm.DB, req agenttool.RetrievalRequest) ([]agenttool.RetrievalChunk, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls++
	if req.DocScope != nil {
		r.docScope = append([]string(nil), req.DocScope...)
	} else {
		r.docScope = nil
	}
	if s, ok := common.EnforcedDocScopeFromContext(ctx); ok {
		r.hasScope = true
		r.ctxScope = append([]string(nil), s...)
	} else {
		r.hasScope = false
		r.ctxScope = nil
	}
	return []agenttool.RetrievalChunk{{
		ID:         "chunk-1",
		DocumentID: "doc-allowed",
		Content:    "scoped chunk content",
	}}, nil
}

func (r *scopeRecordingRetrievalService) snapshot() (calls int, docScope, ctxScope []string, hasScope bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls, append([]string(nil), r.docScope...), append([]string(nil), r.ctxScope...), r.hasScope
}

func installScopeRecordingRetrieval(t *testing.T) *scopeRecordingRetrievalService {
	t.Helper()
	prev := agenttool.GetRetrievalService()
	rec := &scopeRecordingRetrievalService{}
	agenttool.SetRetrievalService(rec)
	t.Cleanup(func() { agenttool.SetRetrievalService(prev) })
	return rec
}

func setupScopeLockServiceDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := setupServiceTestDB(t)
	if err := db.AutoMigrate(
		&entity.Knowledgebase{},
		&entity.UserCanvas{},
		&entity.UserCanvasVersion{},
		&entity.APIToken{},
		&entity.API4Conversation{},
		&entity.TenantModelProvider{},
		&entity.TenantModelInstance{},
		&entity.TenantModel{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Create(&entity.Knowledgebase{
		ID:         "kb-1",
		TenantID:   "tenant-1",
		UserID:     "user-1",
		CreatedBy:  "user-1",
		Name:       "kb-1",
		Permission: "team",
		EmbdID:     "test-embd",
		ParserID:   "general",
		Status:     sptr("1"),
	}).Error; err != nil {
		t.Fatalf("seed kb-1: %v", err)
	}
	pushServiceDB(t, db)
	return db
}

func retrievalScopeDSL(extra map[string]any) map[string]any {
	dsl := map[string]any{
		"globals": map[string]any{"sys.history": []any{}},
		"history": []any{},
		"components": map[string]any{
			"begin_0": map[string]any{
				"obj": map[string]any{
					"component_name": "Begin",
					"params":         map[string]any{},
				},
				"downstream": []any{"retrieval_0"},
			},
			"retrieval_0": map[string]any{
				"obj": map[string]any{
					"component_name": "Retrieval",
					"params": map[string]any{
						"retrieval_from": "dataset",
						"dataset_ids":    []any{"kb-1"},
						"query":          "{{sys.query}}",
						"empty_response": "empty",
					},
				},
				"upstream":   []any{"begin_0"},
				"downstream": []any{"message_0"},
			},
			"message_0": map[string]any{
				"obj": map[string]any{
					"component_name": "Message",
					"params":         map[string]any{"text": "ok: {{retrieval_0@formalized_content}}"},
				},
				"upstream": []any{"retrieval_0"},
			},
		},
		"path": []any{"begin_0", "retrieval_0", "message_0"},
	}
	for k, v := range extra {
		dsl[k] = v
	}
	return dsl
}

func TestSL02_NormalizeAgentInputDescriptorCannotOverrideServerScope(t *testing.T) {
	setupScopeLockServiceDB(t)
	rec := installScopeRecordingRetrieval(t)

	dsl := retrievalScopeDSL(map[string]any{
		"locked_doc_ids": []any{"doc-server-a"},
	})
	makeCanvasWithDSL(t, "canvas-sl02", "user-1", "tenant-1", "v-sl02", dsl)

	// Mimic POST /api/v1/agents/chat/completions Begin form descriptor normalization.
	normalized := NormalizeAgentInput("find policy", map[string]any{
		"locked_doc_ids": map[string]any{
			"type":  "line",
			"value": []any{"doc-evil"},
		},
	})

	svc := NewAgentServiceWithOptions(nil, nil, nil)
	events, err := svc.RunAgent(serviceTestContext(t, "user-1", "tenant-1"), "canvas-sl02", "", "", normalized, nil)
	if err != nil {
		t.Fatalf("RunAgent: %v", err)
	}
	_, _, errs, _, done := drainAgentEvents(t, events)
	if len(errs) > 0 || !done {
		t.Fatalf("unexpected run result: errs=%+v done=%v", errs, done)
	}

	calls, docScope, ctxScope, hasScope := rec.snapshot()
	if calls != 1 {
		t.Fatalf("retrieval calls = %d, want 1", calls)
	}
	want := []string{"doc-server-a"}
	if !hasScope || !reflect.DeepEqual(docScope, want) || !reflect.DeepEqual(ctxScope, want) {
		t.Fatalf("enforced scope = (docScope=%#v ctxScope=%#v hasScope=%v), want %#v", docScope, ctxScope, hasScope, want)
	}
}

func TestSL07_AllFourEntryPointsEnforceServerDocScope(t *testing.T) {
	t.Run("agentbots draft and release=true enforce respective DSL locks and block embed_web client scope", func(t *testing.T) {
		db := setupScopeLockServiceDB(t)
		draftDSL := retrievalScopeDSL(map[string]any{
			"locked_doc_ids": []any{"doc-draft"},
		})
		releasedDSL := retrievalScopeDSL(map[string]any{
			"globals": map[string]any{
				"sys.history":    []any{},
				"locked_doc_ids": []any{"doc-released"},
			},
		})
		makeCanvasWithDSL(t, "canvas-bot", "user-1", "tenant-1", "v-bot-draft", draftDSL)
		if err := db.Create(&entity.UserCanvasVersion{
			ID:           "v-bot-released",
			UserCanvasID: "canvas-bot",
			Title:        sptr("v2-released"),
			Release:      true,
			DSL:          entity.JSONMap(releasedDSL),
		}).Error; err != nil {
			t.Fatalf("create released version: %v", err)
		}

		botSvc := NewBotService(NewAgentServiceWithOptions(nil, nil, nil))
		ctx := serviceTestContext(t, "user-1", "tenant-1")

		// 1A: AgentbotCompletion draft path with malicious Begin form descriptor.
		recDraft := installScopeRecordingRetrieval(t)
		events, code, err := botSvc.AgentbotCompletion(ctx, "canvas-bot", AgentbotCompletionRequest{
			Query: "hello draft",
			UserInput: map[string]any{
				"locked_doc_ids": map[string]any{"type": "line", "value": []any{"doc-evil"}},
			},
		})
		if err != nil || code != common.CodeSuccess {
			t.Fatalf("AgentbotCompletion draft = (%d, %v)", code, err)
		}
		_, _, errs, _, done := drainAgentEvents(t, events)
		if len(errs) > 0 || !done {
			t.Fatalf("draft run failed: errs=%+v done=%v", errs, done)
		}
		calls, docScope, _, hasScope := recDraft.snapshot()
		if calls != 1 || !hasScope || !reflect.DeepEqual(docScope, []string{"doc-draft"}) {
			t.Fatalf("draft scope = (calls=%d has=%v scope=%#v), want [doc-draft]", calls, hasScope, docScope)
		}

		// 1B: AgentbotCompletion release=true enforces released version lock, not draft or client.
		recRelease := installScopeRecordingRetrieval(t)
		releaseTrue := true
		events, code, err = botSvc.AgentbotCompletion(ctx, "canvas-bot", AgentbotCompletionRequest{
			Query:   "hello release",
			Release: &releaseTrue,
			UserInput: map[string]any{
				"locked_doc_ids": []any{"doc-evil"},
			},
		})
		if err != nil || code != common.CodeSuccess {
			t.Fatalf("AgentbotCompletion release=true = (%d, %v)", code, err)
		}
		_, _, errs, _, done = drainAgentEvents(t, events)
		if len(errs) > 0 || !done {
			t.Fatalf("release run failed: errs=%+v done=%v", errs, done)
		}
		calls, docScope, _, hasScope = recRelease.snapshot()
		if calls != 1 || !hasScope || !reflect.DeepEqual(docScope, []string{"doc-released"}) {
			t.Fatalf("release=true scope = (calls=%d has=%v scope=%#v), want [doc-released]", calls, hasScope, docScope)
		}

		// 1B2: Follow-up on an existing release=true embed session whose RuntimeState.globals
		// is empty must still enforce the immutable released version's globals lock.
		if err := dao.NewAPI4ConversationDAO().Create(t.Context(), db, &entity.API4Conversation{
			ID:             "session-bot-released-empty-globals",
			DialogID:       "canvas-bot",
			UserID:         "user-1",
			Name:           sptr("(embed web) follow-up"),
			Source:         sptr(string(entity.AgentSessionSourceEmbedWeb)),
			AgentVersionID: sptr("v-bot-released"),
			Message:        json.RawMessage(`[]`),
			RuntimeState:   entity.JSONMap{"globals": map[string]any{}},
		}); err != nil {
			t.Fatalf("create release follow-up session: %v", err)
		}
		recReleaseFollowup := installScopeRecordingRetrieval(t)
		events, code, err = botSvc.AgentbotCompletion(ctx, "canvas-bot", AgentbotCompletionRequest{
			Query:     "follow up release",
			SessionID: "session-bot-released-empty-globals",
			Release:   &releaseTrue,
			UserInput: map[string]any{
				"locked_doc_ids": []any{"doc-evil"},
			},
		})
		if err != nil || code != common.CodeSuccess {
			t.Fatalf("AgentbotCompletion release follow-up = (%d, %v)", code, err)
		}
		_, _, errs, _, done = drainAgentEvents(t, events)
		if len(errs) > 0 || !done {
			t.Fatalf("release follow-up failed: errs=%+v done=%v", errs, done)
		}
		calls, docScope, _, hasScope = recReleaseFollowup.snapshot()
		if calls != 1 || !hasScope || !reflect.DeepEqual(docScope, []string{"doc-released"}) {
			t.Fatalf("release follow-up scope = (calls=%d has=%v scope=%#v), want [doc-released]", calls, hasScope, docScope)
		}

		// 1C: AgentbotCompletion on unlocked canvas still ignores embed_web client scope injection.
		makeCanvasWithDSL(t, "canvas-bot-open", "user-1", "tenant-1", "v-bot-open", retrievalScopeDSL(nil))
		recOpen := installScopeRecordingRetrieval(t)
		events, code, err = botSvc.AgentbotCompletion(ctx, "canvas-bot-open", AgentbotCompletionRequest{
			Query: "hello open",
			UserInput: map[string]any{
				"locked_doc_ids": []any{"doc-evil"},
			},
		})
		if err != nil || code != common.CodeSuccess {
			t.Fatalf("AgentbotCompletion open = (%d, %v)", code, err)
		}
		_, _, errs, _, done = drainAgentEvents(t, events)
		if len(errs) > 0 || !done {
			t.Fatalf("open run failed: errs=%+v done=%v", errs, done)
		}
		calls, docScope, _, hasScope = recOpen.snapshot()
		if calls != 1 || hasScope || docScope != nil {
			t.Fatalf("embed_web unlocked scope = (calls=%d has=%v scope=%#v), want unrestricted (false, nil)", calls, hasScope, docScope)
		}
	})

	t.Run("agents/:id/run direct RunAgent enforces server lock", func(t *testing.T) {
		setupScopeLockServiceDB(t)
		rec := installScopeRecordingRetrieval(t)

		dsl := retrievalScopeDSL(map[string]any{
			"locked_doc_ids": []any{"doc-run-only"},
		})
		makeCanvasWithDSL(t, "canvas-run", "user-1", "tenant-1", "v-run", dsl)

		svc := NewAgentServiceWithOptions(nil, nil, nil)
		events, err := svc.RunAgent(serviceTestContext(t, "user-1", "tenant-1"), "canvas-run", "", "", "direct query", nil)
		if err != nil {
			t.Fatalf("RunAgent: %v", err)
		}
		_, _, errs, _, done := drainAgentEvents(t, events)
		if len(errs) > 0 || !done {
			t.Fatalf("direct RunAgent failed: errs=%+v done=%v", errs, done)
		}
		calls, docScope, _, hasScope := rec.snapshot()
		if calls != 1 || !hasScope || !reflect.DeepEqual(docScope, []string{"doc-run-only"}) {
			t.Fatalf("direct RunAgent scope = (calls=%d has=%v scope=%#v), want [doc-run-only]", calls, hasScope, docScope)
		}
	})

	t.Run("interrupt resume (__resume_data__) keeps server lock and ignores client override", func(t *testing.T) {
		db := setupScopeLockServiceDB(t)
		rec := installScopeRecordingRetrieval(t)

		dsl := map[string]any{
			"locked_doc_ids": []any{"doc-resume-locked"},
			"globals":        map[string]any{"sys.history": []any{}},
			"history":        []any{},
			"components": map[string]any{
				"begin_0": map[string]any{
					"obj":        map[string]any{"component_name": "Begin", "params": map[string]any{}},
					"downstream": []any{"user_fill_up_0"},
				},
				"user_fill_up_0": map[string]any{
					"obj":        map[string]any{"component_name": "UserFillUp", "params": map[string]any{"enable_tips": true}},
					"upstream":   []any{"begin_0"},
					"downstream": []any{"retrieval_0"},
				},
				"retrieval_0": map[string]any{
					"obj": map[string]any{
						"component_name": "Retrieval",
						"params": map[string]any{
							"retrieval_from": "dataset",
							"dataset_ids":    []any{"kb-1"},
							"query":          "resume query",
							"empty_response": "empty",
						},
					},
					"upstream":   []any{"user_fill_up_0"},
					"downstream": []any{"message_0"},
				},
				"message_0": map[string]any{
					"obj":      map[string]any{"component_name": "Message", "params": map[string]any{"text": "done: {{retrieval_0@formalized_content}}"}},
					"upstream": []any{"retrieval_0"},
				},
			},
			"path": []any{"begin_0", "user_fill_up_0", "retrieval_0", "message_0"},
		}
		makeCanvasWithDSL(t, "canvas-resume-scope", "user-1", "tenant-1", "v-resume-scope", dsl)
		if err := dao.NewAPI4ConversationDAO().Create(t.Context(), db, &entity.API4Conversation{
			ID:             "session-resume-scope",
			DialogID:       "canvas-resume-scope",
			UserID:         "user-1",
			AgentVersionID: new("v-resume-scope"),
			Message:        json.RawMessage(`[]`),
		}); err != nil {
			t.Fatalf("create session: %v", err)
		}

		tracker, mr := newRunTrackerForTest(t, 30*24*time.Hour)
		cpClient := redis.NewClient(&redis.Options{Addr: mr.Addr()})
		t.Cleanup(func() { _ = cpClient.Close() })
		cp := canvas.NewKvrocksCheckPointStoreWithClient(cpClient, 30*24*time.Hour)
		svc := NewAgentServiceWithOptions(cp, nil, tracker)

		// Turn 1: pauses at UserFillUp before Retrieval.
		events1, err := svc.RunAgent(serviceTestContext(t, "user-1", "tenant-1"), "canvas-resume-scope", "session-resume-scope", "", "start", nil)
		if err != nil {
			t.Fatalf("RunAgent turn 1: %v", err)
		}
		_, waiting1, errs1, _, _ := drainAgentEvents(t, events1)
		if len(errs1) > 0 || len(waiting1) != 1 {
			t.Fatalf("turn 1 expected waiting_for_user: waiting=%+v errs=%+v", waiting1, errs1)
		}

		// Turn 2: resumes with malicious map payload attempting to override locked_doc_ids.
		maliciousResume := map[string]any{
			"user_input":     "continue",
			"locked_doc_ids": []any{"doc-evil"},
		}
		events2, err := svc.RunAgent(serviceTestContext(t, "user-1", "tenant-1"), "canvas-resume-scope", "session-resume-scope", "", maliciousResume, nil)
		if err != nil {
			t.Fatalf("RunAgent turn 2 resume: %v", err)
		}
		_, waiting2, errs2, _, done2 := drainAgentEvents(t, events2)
		if len(errs2) > 0 || len(waiting2) > 0 || !done2 {
			t.Fatalf("turn 2 resume failed: waiting=%+v errs=%+v done=%v", waiting2, errs2, done2)
		}

		calls, docScope, ctxScope, hasScope := rec.snapshot()
		if calls != 1 {
			t.Fatalf("resume retrieval calls = %d, want 1", calls)
		}
		want := []string{"doc-resume-locked"}
		if !hasScope || !reflect.DeepEqual(docScope, want) || !reflect.DeepEqual(ctxScope, want) {
			t.Fatalf("resume enforced scope = (docScope=%#v ctxScope=%#v has=%v), want %#v", docScope, ctxScope, hasScope, want)
		}
	})

	t.Run("strict_metadata_scope fail-closed blocks RetrievalService.Search end-to-end", func(t *testing.T) {
		setupScopeLockServiceDB(t)
		rec := installScopeRecordingRetrieval(t)

		dsl := retrievalScopeDSL(map[string]any{
			"strict_metadata_scope": true,
			"locked_meta_data_filter": map[string]any{
				"method": "disabled",
			},
		})
		makeCanvasWithDSL(t, "canvas-strict-empty", "user-1", "tenant-1", "v-strict-empty", dsl)

		svc := NewAgentServiceWithOptions(nil, nil, nil)
		events, err := svc.RunAgent(serviceTestContext(t, "user-1", "tenant-1"), "canvas-strict-empty", "", "", map[string]any{
			"query":          "leak docs",
			"locked_doc_ids": []any{"doc-evil"},
		}, nil)
		if err != nil {
			t.Fatalf("RunAgent strict empty: %v", err)
		}
		_, _, errs, _, done := drainAgentEvents(t, events)
		if len(errs) > 0 || !done {
			t.Fatalf("strict empty run failed: errs=%+v done=%v", errs, done)
		}
		calls, _, _, _ := rec.snapshot()
		if calls != 0 {
			t.Fatalf("expected 0 RetrievalService.Search calls when strict scope fails closed, got %d", calls)
		}
	})

	t.Run("manual locked_meta_data_filter without dataset_ids uses component fallback through chatMetadataDocIDs", func(t *testing.T) {
		setupScopeLockServiceDB(t)
		rec := installScopeRecordingRetrieval(t)

		// strict_metadata_scope is intentionally false: the only way RetrievalService.Search
		// is blocked (0 calls) is if PopulateRootScopeFromDSL collected kb-1 from retrieval_0,
		// agent.go forwarded kb-1 into ChatPipelineService.chatMetadataDocIDs, manual filter
		// returned NoMatchDocIDSentinel ("-999"), and ResolveAgentEnforcedDocScope normalized it
		// into an empty enforced scope []string{}.
		dsl := retrievalScopeDSL(map[string]any{
			"locked_meta_data_filter": map[string]any{
				"method": "manual",
				"logic":  "and",
				"manual": []any{
					map[string]any{"key": "department", "op": "is", "value": "finance"},
				},
			},
		})
		makeCanvasWithDSL(t, "canvas-manual-meta-fallback", "user-1", "tenant-1", "v-manual-meta-fallback", dsl)

		svc := NewAgentServiceWithOptions(nil, nil, nil)
		events, err := svc.RunAgent(serviceTestContext(t, "user-1", "tenant-1"), "canvas-manual-meta-fallback", "", "", map[string]any{
			"query":                   "salary report",
			"locked_doc_ids":          []any{"doc-evil"},
			"locked_meta_data_filter": map[string]any{"method": "disabled"},
		}, nil)
		if err != nil {
			t.Fatalf("RunAgent manual metadata fallback: %v", err)
		}
		_, _, errs, _, done := drainAgentEvents(t, events)
		if len(errs) > 0 || !done {
			t.Fatalf("manual metadata fallback run failed: errs=%+v done=%v", errs, done)
		}
		calls, _, _, _ := rec.snapshot()
		if calls != 0 {
			t.Fatalf("expected 0 RetrievalService.Search calls when manual filter matches no docs via fallback kb-1, got %d", calls)
		}
	})
}
