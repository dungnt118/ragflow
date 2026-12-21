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

package schema

import (
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type llmUsageLogWithoutFailover struct {
	ID string `gorm:"column:id;size:64;not null;primaryKey"`
}

func (llmUsageLogWithoutFailover) TableName() string { return "llm_usage_log" }

type legacySyncLog struct {
	ID          string `gorm:"column:id;size:32;not null;primaryKey"`
	ConnectorID string `gorm:"column:connector_id;size:32"`
	KbID        string `gorm:"column:kb_id;size:32"`
}

func (legacySyncLog) TableName() string { return "sync_logs" }

type legacyConnector struct {
	ID     string `gorm:"column:id;size:32;primaryKey"`
	Name   string `gorm:"column:name;size:128"`
	UserID string `gorm:"column:user_id;size:32"`
}

func (legacyConnector) TableName() string { return "connector" }

type legacyKnowledgebase struct {
	ID   string `gorm:"column:id;size:32;primaryKey"`
	Name string `gorm:"column:name;size:128"`
}

func (legacyKnowledgebase) TableName() string { return "knowledgebase" }

type legacyUser struct {
	ID       string `gorm:"column:id;size:32;primaryKey"`
	Nickname string `gorm:"column:nickname;size:100"`
	Email    string `gorm:"column:email;size:255"`
}

func (legacyUser) TableName() string { return "user" }

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "metadata.db")+"?_pragma=foreign_keys(1)"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	return db
}

func TestEnsureCustomSchemaAddsFailoverColumnIdempotently(t *testing.T) {
	ctx := t.Context()
	db := openTestDB(t)

	if err := db.Migrator().CreateTable(&llmUsageLogWithoutFailover{}); err != nil {
		t.Fatalf("create legacy llm_usage_log: %v", err)
	}
	if db.Migrator().HasColumn(&llmUsageLogWithFailover{}, "FailoverFromModelID") {
		t.Fatal("expected failover_from_model_id to be absent initially")
	}

	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("first EnsureCustomSchema: %v", err)
	}
	if !db.Migrator().HasColumn(&llmUsageLogWithFailover{}, "FailoverFromModelID") {
		t.Fatal("expected failover_from_model_id after EnsureCustomSchema")
	}

	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("second EnsureCustomSchema: %v", err)
	}
}

func TestEnsureCustomSchemaRepairsLegacyForkV000002SyncLogIdentity(t *testing.T) {
	ctx := t.Context()
	db := openTestDB(t)

	for _, tbl := range []any{
		&databaseVersionRow{},
		&legacyUser{},
		&legacyConnector{},
		&legacyKnowledgebase{},
		&legacySyncLog{},
	} {
		if err := db.Migrator().CreateTable(tbl); err != nil {
			t.Fatalf("create table %T: %v", tbl, err)
		}
	}

	if err := db.Create(&databaseVersionRow{
		ID:      retiredFailoverMigrationID,
		Summary: retiredFailoverMigrationSummary,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&legacyUser{ID: "u1", Nickname: "Alice", Email: "alice@example.com"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&legacyConnector{ID: "c1", Name: "Sitemap Ops", UserID: "u1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&legacyKnowledgebase{ID: "kb1", Name: "SOP QLTN"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&legacySyncLog{ID: "s1", ConnectorID: "c1", KbID: "kb1"}).Error; err != nil {
		t.Fatal(err)
	}

	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("first EnsureCustomSchema: %v", err)
	}

	for _, col := range []string{"ConnectorName", "DatasetName", "OwnerUserID", "OwnerNickname", "OwnerEmail"} {
		if !db.Migrator().HasColumn(&syncLogIdentity{}, col) {
			t.Fatalf("expected sync_logs column %s to exist after repair", col)
		}
	}

	var row struct {
		ConnectorName string
		DatasetName   string
		OwnerUserID   string
		OwnerNickname string
		OwnerEmail    string
	}
	if err := db.Table("sync_logs").Where("id = ?", "s1").Take(&row).Error; err != nil {
		t.Fatalf("load repaired sync_log: %v", err)
	}
	if row.ConnectorName != "Sitemap Ops" || row.DatasetName != "SOP QLTN" || row.OwnerUserID != "u1" || row.OwnerNickname != "Alice" || row.OwnerEmail != "alice@example.com" {
		t.Fatalf("unexpected backfilled identity: %+v", row)
	}

	var ver databaseVersionRow
	if err := db.Where("id = ?", retiredFailoverMigrationID).Take(&ver).Error; err != nil {
		t.Fatalf("load database_version row: %v", err)
	}
	if ver.Summary != upstreamSyncLogIdentitySummary {
		t.Fatalf("expected database_version summary %q, got %q", upstreamSyncLogIdentitySummary, ver.Summary)
	}

	// Second call must remain idempotent.
	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("second EnsureCustomSchema: %v", err)
	}
}
