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

package recovery

import (
	"context"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"ragflow/internal/common"
	"ragflow/internal/entity"
)

func setupRecoveryDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&entity.IngestionTask{}, &entity.Document{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func seedRunningTask(t *testing.T, db *gorm.DB, id, docID string, updatedAt time.Time) {
	t.Helper()
	ms := updatedAt.UnixMilli()
	docName := "doc.md"
	doc := &entity.Document{
		ID:           docID,
		KbID:         "kb-1",
		Name:         &docName,
		ParserConfig: entity.JSONMap{},
		Progress:     0.5,
	}
	if err := db.Create(doc).Error; err != nil {
		t.Fatalf("seed document: %v", err)
	}
	task := &entity.IngestionTask{
		ID:         id,
		DocumentID: docID,
		DatasetID:  "kb-1",
		UserID:     "u1",
		Status:     common.RUNNING,
		BaseModel: entity.BaseModel{
			CreateTime: &ms,
			UpdateTime: &ms,
		},
	}
	if err := db.Create(task).Error; err != nil {
		t.Fatalf("seed task: %v", err)
	}
}

func TestRecoverStaleRunningTasks_RequeuesThenFailsAfterMaxRetries(t *testing.T) {
	ResetAttemptCounterForTest()
	db := setupRecoveryDB(t)
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	seedRunningTask(t, db, "task-stuck-1", "doc-stuck-1", now.Add(-15*time.Minute))

	cfg := Config{
		Enabled:      true,
		LeaseTimeout: 10 * time.Minute,
		StartupGrace: 30 * time.Second,
		MaxRetries:   1,
		BatchSize:    50,
	}

	requeued := 0
	failed := 0
	hooks := Hooks{
		DB:               db,
		IsLocallyClaimed: func(string) bool { return false },
		BrokerIdle:       func() (bool, error) { return true, nil },
		Now:              func() time.Time { return now },
		RequeueTask: func(_ context.Context, task *entity.IngestionTask) error {
			requeued++
			return nil
		},
		MarkTaskFailed: func(ctx context.Context, task *entity.IngestionTask, _ string) error {
			failed++
			return db.WithContext(ctx).Model(&entity.IngestionTask{}).
				Where("id = ?", task.ID).
				Update("status", common.FAILED).Error
		},
	}

	// Attempt 1 (<= MaxRetries): RUNNING -> SCHEDULED + requeued.
	res1, err := RecoverStaleRunningTasks(t.Context(), cfg, hooks, false)
	if err != nil {
		t.Fatalf("sweep 1: %v", err)
	}
	if res1.Requeued != 1 || requeued != 1 {
		t.Fatalf("sweep 1 expected 1 requeued, got res=%+v requeued=%d", res1, requeued)
	}
	var row entity.IngestionTask
	if err := db.Take(&row, "id = ?", "task-stuck-1").Error; err != nil {
		t.Fatalf("reload task: %v", err)
	}
	if row.Status != common.SCHEDULED {
		t.Fatalf("task status = %s, want SCHEDULED", row.Status)
	}

	// Simulate worker crashing again and leaving task RUNNING past lease timeout.
	oldMs := now.Add(-20 * time.Minute).UnixMilli()
	if err := db.Model(&entity.IngestionTask{}).Where("id = ?", "task-stuck-1").
		Updates(map[string]any{"status": common.RUNNING, "update_time": oldMs}).Error; err != nil {
		t.Fatalf("reset running: %v", err)
	}

	// Attempt 2 (> MaxRetries): RUNNING -> FAILED + document progress reset to -1.
	res2, err := RecoverStaleRunningTasks(t.Context(), cfg, hooks, false)
	if err != nil {
		t.Fatalf("sweep 2: %v", err)
	}
	if res2.Failed != 1 || failed != 1 {
		t.Fatalf("sweep 2 expected 1 failed, got res=%+v failed=%d", res2, failed)
	}
	if err := db.Take(&row, "id = ?", "task-stuck-1").Error; err != nil {
		t.Fatalf("reload task after fail: %v", err)
	}
	if row.Status != common.FAILED {
		t.Fatalf("task status = %s, want FAILED", row.Status)
	}
	var doc entity.Document
	if err := db.Take(&doc, "id = ?", "doc-stuck-1").Error; err != nil {
		t.Fatalf("reload doc: %v", err)
	}
	if doc.Progress != -1 {
		t.Fatalf("document progress = %v, want -1", doc.Progress)
	}
}

func TestRecoverStaleRunningTasks_RespectsLocalClaimAndBusyBroker(t *testing.T) {
	ResetAttemptCounterForTest()
	db := setupRecoveryDB(t)
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	seedRunningTask(t, db, "task-live-1", "doc-live-1", now.Add(-30*time.Minute))

	cfg := Config{Enabled: true, LeaseTimeout: 10 * time.Minute, StartupGrace: 30 * time.Second, MaxRetries: 2}

	// Case 1: Broker is NOT idle -> do not touch RUNNING task.
	resBusy, err := RecoverStaleRunningTasks(t.Context(), cfg, Hooks{
		DB:         db,
		BrokerIdle: func() (bool, error) { return false, nil },
		Now:        func() time.Time { return now },
	}, false)
	if err != nil {
		t.Fatalf("busy broker sweep: %v", err)
	}
	if resBusy.Requeued != 0 || resBusy.Failed != 0 {
		t.Fatalf("expected no-op while broker busy, got %+v", resBusy)
	}

	// Case 2: Task is locally claimed by an active worker -> skip.
	resClaimed, err := RecoverStaleRunningTasks(t.Context(), cfg, Hooks{
		DB:               db,
		BrokerIdle:       func() (bool, error) { return true, nil },
		IsLocallyClaimed: func(id string) bool { return id == "task-live-1" },
		Now:              func() time.Time { return now },
	}, false)
	if err != nil {
		t.Fatalf("claimed task sweep: %v", err)
	}
	if resClaimed.Skipped != 1 || resClaimed.Requeued != 0 || resClaimed.Failed != 0 {
		t.Fatalf("expected locally claimed task skipped, got %+v", resClaimed)
	}
}
