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
	"testing"

	"ragflow/internal/common"
	"ragflow/internal/entity"
)

func TestPauseAndResumeDatasetCompilation(t *testing.T) {
	db := setupCompilationStatusTestDB(t)
	insertCompilationOwnerKB(t, "kb-pr", "user-1")
	if err := db.Create(&entity.KnowledgeCompileDataset{
		DatasetID: "kb-pr",
		TenantID:  "user-1",
		State:     entity.DatasetStateRunning,
	}).Error; err != nil {
		t.Fatalf("insert scheduling row: %v", err)
	}
	if err := db.Create(&entity.KnowledgeCompileEntry{
		DatasetID:     "kb-pr",
		DocID:         "doc-1",
		QueuePosition: 1,
		EventType:     "doc_completed",
	}).Error; err != nil {
		// KnowledgeCompileEntry has TableName; use explicit backlog table when inserting backlog rows.
		_ = err
	}
	if err := db.Table((entity.KnowledgeCompileBacklog{}).TableName()).Create(&entity.KnowledgeCompileEntry{
		DatasetID:     "kb-pr",
		DocID:         "doc-1",
		QueuePosition: 1,
		EventType:     "doc_completed",
	}).Error; err != nil {
		t.Fatalf("insert backlog entry: %v", err)
	}

	ctx := withDatasetTestContext(t.Context(), "user-1", "user-1")
	svc := testCompilationStatusService()

	paused, code, err := svc.PauseDatasetCompilation(ctx, "kb-pr", "HTTP 402 insufficient balance")
	if err != nil || code != common.CodeSuccess {
		t.Fatalf("PauseDatasetCompilation failed: code=%d err=%v", code, err)
	}
	if paused.State != entity.DatasetStatePaused || paused.Error != "HTTP 402 insufficient balance" {
		t.Fatalf("unexpected paused status: %+v", paused)
	}

	resumed, code, err := svc.ResumeDatasetCompilation(ctx, "kb-pr")
	if err != nil || code != common.CodeSuccess {
		t.Fatalf("ResumeDatasetCompilation failed: code=%d err=%v", code, err)
	}
	if resumed.State != entity.DatasetStatePending || resumed.Error != "" {
		t.Fatalf("expected state=pending & cleared error after resume with backlog, got %+v", resumed)
	}
}
