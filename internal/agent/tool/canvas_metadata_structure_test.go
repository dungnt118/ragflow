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

package tool

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"gorm.io/gorm"

	"ragflow/internal/agent/runtime"
	"ragflow/internal/common"
)

type spyRetrievalService struct {
	called bool
	req    RetrievalRequest
	chunks []RetrievalChunk
}

func (s *spyRetrievalService) Search(_ context.Context, _ *gorm.DB, req RetrievalRequest) ([]RetrievalChunk, error) {
	s.called = true
	s.req = req
	return s.chunks, nil
}

func TestRegistryIncludesMetadataAndNavigateStructure(t *testing.T) {
	for _, name := range []string{"search_metadata", "SearchMetadata", "navigate_structure", "NavigateStructure"} {
		toolInst, err := BuildByName(name, map[string]any{"dataset_ids": []string{"kb1"}})
		if err != nil {
			t.Fatalf("BuildByName(%q) failed: %v", name, err)
		}
		info, err := toolInst.Info(context.Background())
		if err != nil {
			t.Fatalf("Info(%q) failed: %v", name, err)
		}
		if info.Name == "" {
			t.Fatalf("Info(%q).Name is empty", name)
		}
	}
}

func TestCanvasMetadataSearchAndNavigateStructureRunners(t *testing.T) {
	prevMeta := GetMetadataSearchRunner()
	prevNav := GetStructureNavRunner()
	t.Cleanup(func() {
		SetMetadataSearchRunner(prevMeta)
		SetStructureNavRunner(prevNav)
	})

	SetMetadataSearchRunner(func(_ context.Context, tenantID string, datasetIDs []string, argsJSON string) (string, error) {
		return `{"kind":"search_metadata","doc_ids":["d1"],"tenant":"` + tenantID + `","datasets":` + marshalTestJSON(datasetIDs) + `}`, nil
	})
	SetStructureNavRunner(func(_ context.Context, tenantID string, datasetIDs []string, _ string) (string, error) {
		return `<structure_navigation count="1" tenant="` + tenantID + `"/>`, nil
	})

	state := runtime.NewCanvasState("", "conv-1")
	state.SetSys("tenant_id", "t1")
	state.SetSys("dataset_id", "kb-bound")
	ctx := runtime.WithState(context.Background(), state)

	metaOut, err := NewCanvasMetadataSearchTool().InvokableRun(ctx, `{"filters":[{"key":"status","op":"=","value":"active"}]}`)
	if err != nil || !strings.Contains(metaOut, `"d1"`) || !strings.Contains(metaOut, `"kb-bound"`) {
		t.Fatalf("CanvasMetadataSearchTool unexpected output (%q, %v)", metaOut, err)
	}

	navOut, err := NewCanvasNavigateStructureTool().InvokableRun(ctx, `{"query":"overview"}`)
	if err != nil || !strings.Contains(navOut, `<structure_navigation count="1"`) {
		t.Fatalf("CanvasNavigateStructureTool unexpected output (%q, %v)", navOut, err)
	}

	// Strict empty enforced scope must short-circuit before runner invocation.
	emptyCtx := common.WithEnforcedDocScope(ctx, []string{})
	SetMetadataSearchRunner(func(context.Context, string, []string, string) (string, error) {
		t.Fatal("runner must not be called when enforced scope is empty")
		return "", nil
	})
	metaEmpty, err := NewCanvasMetadataSearchTool().InvokableRun(emptyCtx, `{"filters":[{"key":"status","op":"=","value":"active"}]}`)
	if err != nil || !strings.Contains(metaEmpty, `"doc_ids":[]`) {
		t.Fatalf("expected safe empty metadata result, got (%q, %v)", metaEmpty, err)
	}
}

func TestAgenticSearchShortCircuitsOnStrictScope(t *testing.T) {
	prev := GetRetrievalService()
	spy := &spyRetrievalService{chunks: []RetrievalChunk{{ID: "c1", DocumentID: "docA"}}}
	SetRetrievalService(spy)
	t.Cleanup(func() { SetRetrievalService(prev) })

	state := runtime.NewCanvasState("", "conv-1")
	state.SetSys("tenant_id", "t1")
	state.SetSys("dataset_id", "kb1")
	ctx := runtime.WithState(context.Background(), state)

	// Disjoint requested doc_scope vs enforced scope -> short-circuit, zero backend search.
	scopedCtx := common.WithEnforcedDocScope(ctx, []string{"docA"})
	out, err := NewAgenticSearchTool(toolHybridSearch).InvokableRun(scopedCtx, `{"query":"fee","doc_scope":["docB"]}`)
	if err != nil {
		t.Fatalf("InvokableRun err: %v", err)
	}
	if spy.called {
		t.Fatal("expected disjoint doc_scope + enforced scope to short-circuit without calling RetrievalService")
	}
	if !strings.Contains(out, `"chunks":[]`) {
		t.Fatalf("expected empty chunks, got %q", out)
	}

	// Omitted doc_scope inherits enforced scope on RetrievalRequest.DocScope.
	_, err = NewAgenticSearchTool(toolHybridSearch).InvokableRun(scopedCtx, `{"query":"fee"}`)
	if err != nil {
		t.Fatalf("InvokableRun err: %v", err)
	}
	if !spy.called || len(spy.req.DocScope) != 1 || spy.req.DocScope[0] != "docA" {
		t.Fatalf("expected DocScope=[docA] forwarded, got called=%v DocScope=%v", spy.called, spy.req.DocScope)
	}
}

func marshalTestJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
