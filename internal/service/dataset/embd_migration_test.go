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

package dataset

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"ragflow/internal/engine/types"
	"ragflow/internal/entity"
)

type fakeDimEngine struct {
	fakeChatDocEngine
	chunkRow map[string]any
}

func (e *fakeDimEngine) Search(_ context.Context, _ *types.SearchRequest) (*types.SearchResult, error) {
	return &types.SearchResult{
		Chunks: []map[string]any{e.chunkRow},
		Total:  1,
	}, nil
}

func TestEmbdMigration_InspectDryRunDimensionCheckAndApply(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&entity.Knowledgebase{},
		&entity.TenantModelProvider{},
		&entity.TenantModelInstance{},
		&entity.TenantModel{},
	); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	ctx := context.Background()
	tenantID := "t1"
	prov := entity.TenantModelProvider{ID: "prov1", UserID: "u1", ProviderName: "Gemini", TenantID: tenantID}
	inst := entity.TenantModelInstance{ID: "inst1", InstanceName: "RAG-Gemini", ProviderID: "prov1", Status: "active"}
	tmReady := entity.TenantModel{
		ID:         "uuid-embd-768",
		ModelName:  "gemini-embedding-001",
		ProviderID: "prov1",
		InstanceID: "inst1",
		ModelType:  int(entity.ModelTypeEmbedding),
		Status:     "active",
		Extra:      `{"dimension":768}`,
	}
	tmMismatch := entity.TenantModel{
		ID:         "uuid-embd-1536",
		ModelName:  "text-embedding-3-small",
		ProviderID: "prov1",
		InstanceID: "inst1",
		ModelType:  int(entity.ModelTypeEmbedding),
		Status:     "active",
		Extra:      `{"dimension":1536}`,
	}
	for _, r := range []any{&prov, &inst, &tmReady, &tmMismatch} {
		if err := db.Create(r).Error; err != nil {
			t.Fatalf("seed model row: %v", err)
		}
	}

	activeStatus := "1"
	alreadyUUID := "uuid-embd-768"
	kbs := []entity.Knowledgebase{
		{
			ID: "kb-ready", TenantID: tenantID, UserID: "u1", CreatedBy: "u1",
			Name: "legacy-kb", EmbdID: "gemini-embedding-001@RAG-Gemini@Gemini",
			ChunkNum: 10, Status: &activeStatus,
		},
		{
			ID: "kb-mismatch", TenantID: tenantID, UserID: "u1", CreatedBy: "u1",
			Name: "mismatch-kb", EmbdID: "text-embedding-3-small@RAG-Gemini@Gemini",
			ChunkNum: 10, Status: &activeStatus,
		},
		{
			ID: "kb-already", TenantID: tenantID, UserID: "u1", CreatedBy: "u1",
			Name: "already-kb", EmbdID: alreadyUUID, TenantEmbdID: &alreadyUUID,
			ChunkNum: 5, Status: &activeStatus,
		},
	}
	for i := range kbs {
		if err := db.Create(&kbs[i]).Error; err != nil {
			t.Fatalf("seed kb %s: %v", kbs[i].ID, err)
		}
	}

	eng := &fakeDimEngine{chunkRow: map[string]any{"q_768_vec": []float32{0.1, 0.2}}}

	// DryRun (nil => true) must leave DB unchanged.
	drySummary, err := migrateLegacyEmbdIDsWithDB(ctx, db, eng, tenantID, MigrateEmbdIDRequest{})
	if err != nil {
		t.Fatalf("dry run failed: %v", err)
	}
	if !drySummary.DryRun || drySummary.Ready != 1 || drySummary.Updated != 0 {
		t.Fatalf("unexpected drySummary: %+v", drySummary)
	}

	// Verify status per KB.
	byKB := map[string]EmbdMigrationItem{}
	for _, it := range drySummary.Items {
		byKB[it.DatasetID] = it
	}
	if byKB["kb-ready"].Status != "ready" || byKB["kb-ready"].IndexedDimension != 768 {
		t.Fatalf("unexpected kb-ready item: %+v", byKB["kb-ready"])
	}
	if byKB["kb-mismatch"].Status != "dimension_mismatch" {
		t.Fatalf("expected dimension_mismatch for kb-mismatch, got %+v", byKB["kb-mismatch"])
	}
	if byKB["kb-already"].Status != "already_migrated" {
		t.Fatalf("expected already_migrated for kb-already, got %+v", byKB["kb-already"])
	}

	// Apply (DryRun = false): migrates kb-ready only, leaves kb-mismatch untouched.
	applyFalse := false
	applySummary, err := migrateLegacyEmbdIDsWithDB(ctx, db, eng, tenantID, MigrateEmbdIDRequest{DryRun: &applyFalse})
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if applySummary.Updated != 1 {
		t.Fatalf("Updated = %d, want 1", applySummary.Updated)
	}

	var refreshedReady, refreshedMismatch entity.Knowledgebase
	_ = db.Where("id = ?", "kb-ready").Take(&refreshedReady).Error
	_ = db.Where("id = ?", "kb-mismatch").Take(&refreshedMismatch).Error
	if refreshedReady.EmbdID != "uuid-embd-768" || refreshedReady.TenantEmbdID == nil || *refreshedReady.TenantEmbdID != "uuid-embd-768" {
		t.Fatalf("kb-ready not migrated cleanly: embd=%q tenant_embd=%v", refreshedReady.EmbdID, refreshedReady.TenantEmbdID)
	}
	if refreshedReady.ChunkNum != 10 {
		t.Fatalf("expected zero-reindex chunk preservation, got ChunkNum=%d", refreshedReady.ChunkNum)
	}
	if refreshedMismatch.EmbdID != "text-embedding-3-small@RAG-Gemini@Gemini" {
		t.Fatalf("kb-mismatch should not be modified, got %q", refreshedMismatch.EmbdID)
	}
}
