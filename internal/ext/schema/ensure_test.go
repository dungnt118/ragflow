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
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

type partialExternalDocumentSyncMap struct {
	ID              string  `gorm:"column:id;size:64;primaryKey;not null"`
	DatasetID       string  `gorm:"column:dataset_id;size:64;not null"`
	SourceNamespace string  `gorm:"column:source_namespace;size:96;not null"`
	SourceKey       string  `gorm:"column:source_key;size:255;not null"`
	ConnectorID     *string `gorm:"column:connector_id;size:64"`
	DocumentID      string  `gorm:"column:document_id;size:64;not null"`
	ContentSHA256   string  `gorm:"column:content_sha256;size:64;not null;default:''"`
}

func (partialExternalDocumentSyncMap) TableName() string { return TableExternalDocumentSyncMap }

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

func TestEnsureCustomSchemaFreshSQLiteIdempotentVersionTracking(t *testing.T) {
	ctx := t.Context()
	db := openTestDB(t)

	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("first EnsureCustomSchema: %v", err)
	}

	if !db.Migrator().HasTable(&CustomSchemaVersion{}) {
		t.Fatalf("expected table %s to exist", TableCustomSchemaVersion)
	}
	if !db.Migrator().HasTable(&ExternalDocumentSyncMap{}) {
		t.Fatalf("expected table %s to exist", TableExternalDocumentSyncMap)
	}

	expectedIDs := []string{
		CustomSchemaVersionLLMUsageFailover,
		CustomSchemaVersionSyncLogIdentityRepair,
		CustomSchemaVersionExternalDocumentSyncMap,
	}

	var count int64
	if err := db.Model(&CustomSchemaVersion{}).Count(&count).Error; err != nil {
		t.Fatalf("count %s: %v", TableCustomSchemaVersion, err)
	}
	if count != int64(len(expectedIDs)) {
		t.Fatalf("expected %d rows in %s, got %d", len(expectedIDs), TableCustomSchemaVersion, count)
	}

	firstApplied := make(map[string]CustomSchemaVersion, len(expectedIDs))
	for _, id := range expectedIDs {
		var rec CustomSchemaVersion
		if err := db.Where("id = ?", id).Take(&rec).Error; err != nil {
			t.Fatalf("load custom_schema_version %q: %v", id, err)
		}
		if rec.Summary == "" {
			t.Fatalf("expected non-empty summary for %q", id)
		}
		if rec.AppliedAt <= 0 {
			t.Fatalf("expected positive applied_at for %q, got %d", id, rec.AppliedAt)
		}
		firstApplied[id] = rec
	}

	// Calling a second time must be idempotent and preserve existing rows verbatim.
	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("second EnsureCustomSchema: %v", err)
	}
	if err := db.Model(&CustomSchemaVersion{}).Count(&count).Error; err != nil {
		t.Fatalf("recount %s: %v", TableCustomSchemaVersion, err)
	}
	if count != int64(len(expectedIDs)) {
		t.Fatalf("expected %d rows after second run, got %d", len(expectedIDs), count)
	}
	for _, id := range expectedIDs {
		var rec CustomSchemaVersion
		if err := db.Where("id = ?", id).Take(&rec).Error; err != nil {
			t.Fatalf("reload custom_schema_version %q: %v", id, err)
		}
		if rec != firstApplied[id] {
			t.Fatalf("row %q changed across idempotent rerun: before=%+v after=%+v", id, firstApplied[id], rec)
		}
	}

	// Structural checks must still run even after version markers exist (e.g., if llm_usage_log appears later).
	if err := db.Migrator().CreateTable(&llmUsageLogWithoutFailover{}); err != nil {
		t.Fatalf("create late llm_usage_log: %v", err)
	}
	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("third EnsureCustomSchema with late llm_usage_log: %v", err)
	}
	if !db.Migrator().HasColumn(&llmUsageLogWithFailover{}, "FailoverFromModelID") {
		t.Fatal("expected failover_from_model_id to be added even when version marker already existed")
	}
}

func TestEnsureCustomSchemaCombinedLegacyForkAndVersionTracking(t *testing.T) {
	ctx := t.Context()
	db := openTestDB(t)

	for _, tbl := range []any{
		&llmUsageLogWithoutFailover{},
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
	if err := db.Create(&legacyUser{ID: "u2", Nickname: "Bob", Email: "bob@example.com"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&legacyConnector{ID: "c2", Name: "Atlas Feed", UserID: "u2"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&legacyKnowledgebase{ID: "kb2", Name: "KB Ops"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&legacySyncLog{ID: "s2", ConnectorID: "c2", KbID: "kb2"}).Error; err != nil {
		t.Fatal(err)
	}

	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("first EnsureCustomSchema: %v", err)
	}

	if !db.Migrator().HasColumn(&llmUsageLogWithFailover{}, "FailoverFromModelID") {
		t.Fatal("expected llm_usage_log.failover_from_model_id")
	}
	for _, col := range []string{"ConnectorName", "DatasetName", "OwnerUserID", "OwnerNickname", "OwnerEmail"} {
		if !db.Migrator().HasColumn(&syncLogIdentity{}, col) {
			t.Fatalf("expected sync_logs.%s", col)
		}
	}

	var dbVer databaseVersionRow
	if err := db.Where("id = ?", retiredFailoverMigrationID).Take(&dbVer).Error; err != nil {
		t.Fatalf("load database_version: %v", err)
	}
	if dbVer.Summary != upstreamSyncLogIdentitySummary {
		t.Fatalf("expected repaired summary %q, got %q", upstreamSyncLogIdentitySummary, dbVer.Summary)
	}

	for _, id := range []string{
		CustomSchemaVersionLLMUsageFailover,
		CustomSchemaVersionSyncLogIdentityRepair,
		CustomSchemaVersionExternalDocumentSyncMap,
	} {
		var rec CustomSchemaVersion
		if err := db.Where("id = ?", id).Take(&rec).Error; err != nil {
			t.Fatalf("expected version record %q: %v", id, err)
		}
	}

	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("second EnsureCustomSchema: %v", err)
	}
}

func TestEnsureCustomSchemaHandlesNilDBAndNilContext(t *testing.T) {
	if err := EnsureCustomSchema(nil, nil); err != nil {
		t.Fatalf("EnsureCustomSchema(nil, nil) = %v, want nil", err)
	}

	db := openTestDB(t)
	if err := EnsureCustomSchema(nil, db); err != nil {
		t.Fatalf("EnsureCustomSchema(nil, db) = %v, want nil", err)
	}
	if !db.Migrator().HasTable(&CustomSchemaVersion{}) || !db.Migrator().HasTable(&ExternalDocumentSyncMap{}) {
		t.Fatal("expected both custom tables after EnsureCustomSchema(nil, db)")
	}
}

func TestEnsureCustomSchemaExternalSyncMapColumnsIndexesAndUniqueness(t *testing.T) {
	ctx := t.Context()
	db := openTestDB(t)

	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("EnsureCustomSchema: %v", err)
	}

	requiredCols := []string{
		"id",
		"dataset_id",
		"source_namespace",
		"source_key",
		"connector_id",
		"document_id",
		"content_sha256",
		"meta_fields_sha256",
		"create_time",
		"update_time",
	}
	for _, col := range requiredCols {
		if !db.Migrator().HasColumn(&ExternalDocumentSyncMap{}, col) {
			t.Fatalf("expected column %s.%s to exist", TableExternalDocumentSyncMap, col)
		}
	}

	requiredIndexes := []string{
		"idx_ext_doc_sync_key",
		"idx_ext_doc_sync_doc",
		"idx_ext_doc_sync_conn",
	}
	for _, idxName := range requiredIndexes {
		if !db.Migrator().HasIndex(&ExternalDocumentSyncMap{}, idxName) {
			t.Fatalf("expected index %s on %s", idxName, TableExternalDocumentSyncMap)
		}
	}

	connID := "conn-shared-1"
	first := ExternalDocumentSyncMap{
		ID:               "88b17c7a-sync-001",
		DatasetID:        "ds-001",
		SourceNamespace:  "evidence_atlas_docgen",
		SourceKey:        "doc/sop-01",
		ConnectorID:      &connID,
		DocumentID:       "ragflow-doc-001",
		ContentSHA256:    strings.Repeat("a", 64),
		MetaFieldsSHA256: strings.Repeat("b", 64),
		CreateTime:       1735430400000,
		UpdateTime:       1735430400000,
	}
	if err := db.Create(&first).Error; err != nil {
		t.Fatalf("insert first sync map row: %v", err)
	}

	var loaded ExternalDocumentSyncMap
	if err := db.Where("id = ?", first.ID).Take(&loaded).Error; err != nil {
		t.Fatalf("load sync map row by explicit id binding: %v", err)
	}
	if loaded.DatasetID != first.DatasetID || loaded.SourceNamespace != first.SourceNamespace ||
		loaded.SourceKey != first.SourceKey || loaded.DocumentID != first.DocumentID ||
		loaded.ConnectorID == nil || *loaded.ConnectorID != connID ||
		loaded.ContentSHA256 != first.ContentSHA256 || loaded.MetaFieldsSHA256 != first.MetaFieldsSHA256 ||
		loaded.CreateTime != first.CreateTime || loaded.UpdateTime != first.UpdateTime {
		t.Fatalf("loaded row mismatch: got %+v, want %+v", loaded, first)
	}

	// Duplicate (dataset_id, source_namespace, source_key) must be rejected by idx_ext_doc_sync_key.
	duplicate := ExternalDocumentSyncMap{
		ID:               "88b17c7a-sync-002",
		DatasetID:        first.DatasetID,
		SourceNamespace:  first.SourceNamespace,
		SourceKey:        first.SourceKey,
		ConnectorID:      nil,
		DocumentID:       "ragflow-doc-002",
		ContentSHA256:    strings.Repeat("c", 64),
		MetaFieldsSHA256: strings.Repeat("d", 64),
		CreateTime:       1735430401000,
		UpdateTime:       1735430401000,
	}
	if err := db.Create(&duplicate).Error; err == nil {
		t.Fatal("expected duplicate (dataset_id, source_namespace, source_key) to fail unique constraint")
	}

	// Distinct source_key with nil connector_id must succeed.
	diffKey := ExternalDocumentSyncMap{
		ID:               "88b17c7a-sync-003",
		DatasetID:        first.DatasetID,
		SourceNamespace:  first.SourceNamespace,
		SourceKey:        "doc/sop-02",
		ConnectorID:      nil,
		DocumentID:       "ragflow-doc-003",
		ContentSHA256:    strings.Repeat("e", 64),
		MetaFieldsSHA256: strings.Repeat("f", 64),
		CreateTime:       1735430402000,
		UpdateTime:       1735430402000,
	}
	if err := db.Create(&diffKey).Error; err != nil {
		t.Fatalf("insert row with different source_key and nil connector_id: %v", err)
	}

	// Distinct source_namespace with same source_key must succeed.
	diffNamespace := ExternalDocumentSyncMap{
		ID:               "88b17c7a-sync-004",
		DatasetID:        first.DatasetID,
		SourceNamespace:  "demego_bo_docs",
		SourceKey:        first.SourceKey,
		ConnectorID:      nil,
		DocumentID:       "ragflow-doc-004",
		ContentSHA256:    strings.Repeat("1", 64),
		MetaFieldsSHA256: strings.Repeat("2", 64),
		CreateTime:       1735430403000,
		UpdateTime:       1735430403000,
	}
	if err := db.Create(&diffNamespace).Error; err != nil {
		t.Fatalf("insert row with different source_namespace: %v", err)
	}
}

func TestEnsureCustomSchemaConvergesMissingColumnsAndIndexesOnExistingSyncMap(t *testing.T) {
	ctx := t.Context()
	db := openTestDB(t)

	if err := db.Migrator().CreateTable(&partialExternalDocumentSyncMap{}); err != nil {
		t.Fatalf("create partial sync map table: %v", err)
	}
	existing := partialExternalDocumentSyncMap{
		ID:              "88b17c7a-legacy-row",
		DatasetID:       "ds-legacy",
		SourceNamespace: "evidence_atlas_docgen",
		SourceKey:       "doc/legacy-01",
		DocumentID:      "doc-legacy-01",
		ContentSHA256:   strings.Repeat("9", 64),
	}
	if err := db.Create(&existing).Error; err != nil {
		t.Fatalf("seed partial row: %v", err)
	}

	if db.Migrator().HasColumn(&ExternalDocumentSyncMap{}, "meta_fields_sha256") {
		t.Fatal("expected meta_fields_sha256 to be absent before EnsureCustomSchema")
	}
	if db.Migrator().HasIndex(&ExternalDocumentSyncMap{}, "idx_ext_doc_sync_key") {
		t.Fatal("expected idx_ext_doc_sync_key to be absent before EnsureCustomSchema")
	}

	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("first EnsureCustomSchema on partial table: %v", err)
	}

	for _, col := range []string{"meta_fields_sha256", "create_time", "update_time"} {
		if !db.Migrator().HasColumn(&ExternalDocumentSyncMap{}, col) {
			t.Fatalf("expected column %s to be added", col)
		}
	}
	for _, idxName := range []string{"idx_ext_doc_sync_key", "idx_ext_doc_sync_doc", "idx_ext_doc_sync_conn"} {
		if !db.Migrator().HasIndex(&ExternalDocumentSyncMap{}, idxName) {
			t.Fatalf("expected index %s to be created", idxName)
		}
	}

	var preserved ExternalDocumentSyncMap
	if err := db.Where("id = ?", existing.ID).Take(&preserved).Error; err != nil {
		t.Fatalf("existing row lost during schema convergence: %v", err)
	}
	if preserved.DocumentID != existing.DocumentID || preserved.ContentSHA256 != existing.ContentSHA256 {
		t.Fatalf("preserved row mutated: got %+v, want document_id=%s", preserved, existing.DocumentID)
	}

	// Second call remains idempotent.
	if err := EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("second EnsureCustomSchema on converged table: %v", err)
	}
}

func TestCustomSchemaMetadataKeyWidthAndNoBareUnique(t *testing.T) {
	db := openTestDB(t)

	for _, model := range []any{&CustomSchemaVersion{}, &ExternalDocumentSyncMap{}} {
		stmt := &gorm.Statement{DB: db}
		if err := stmt.Parse(model); err != nil {
			t.Fatalf("parse %T: %v", model, err)
		}
		for _, field := range stmt.Schema.Fields {
			if field.Unique {
				t.Fatalf("%T.%s uses bare unique tag (triggers MySQL 1091); use named uniqueIndex", model, field.Name)
			}
		}
	}

	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(&ExternalDocumentSyncMap{}); err != nil {
		t.Fatalf("parse ExternalDocumentSyncMap: %v", err)
	}
	indexes := stmt.Schema.ParseIndexes()

	uniqIdx, ok := indexes["idx_ext_doc_sync_key"]
	if !ok {
		t.Fatal("missing named unique index idx_ext_doc_sync_key")
	}
	if uniqIdx.Class != "UNIQUE" {
		t.Fatalf("expected idx_ext_doc_sync_key class UNIQUE, got %q", uniqIdx.Class)
	}

	gotCols := make([]string, 0, len(uniqIdx.Fields))
	totalChars := 0
	for _, opt := range uniqIdx.Fields {
		if opt.Field == nil {
			t.Fatal("nil field in idx_ext_doc_sync_key")
		}
		gotCols = append(gotCols, opt.Field.DBName)
		if opt.Field.Size <= 0 {
			t.Fatalf("expected explicit positive size for key column %s", opt.Field.DBName)
		}
		totalChars += opt.Field.Size
	}
	wantCols := []string{"dataset_id", "source_namespace", "source_key"}
	if !slices.Equal(gotCols, wantCols) {
		t.Fatalf("idx_ext_doc_sync_key columns = %v, want %v", gotCols, wantCols)
	}

	const utf8mb4BytesPerChar = 4
	const maxAllowedBytes = 1660
	const mysqlInnoDBLimitBytes = 3072
	utf8mb4Bytes := totalChars * utf8mb4BytesPerChar
	if utf8mb4Bytes > maxAllowedBytes || utf8mb4Bytes >= mysqlInnoDBLimitBytes {
		t.Fatalf("idx_ext_doc_sync_key utf8mb4 width = %dB (chars=%d), must be <= %dB and < %dB",
			utf8mb4Bytes, totalChars, maxAllowedBytes, mysqlInnoDBLimitBytes)
	}

	docIdx, ok := indexes["idx_ext_doc_sync_doc"]
	if !ok || len(docIdx.Fields) != 1 || docIdx.Fields[0].Field.DBName != "document_id" {
		t.Fatalf("unexpected idx_ext_doc_sync_doc definition: %+v", docIdx)
	}
	connIdx, ok := indexes["idx_ext_doc_sync_conn"]
	if !ok || len(connIdx.Fields) != 1 || connIdx.Fields[0].Field.DBName != "connector_id" {
		t.Fatalf("unexpected idx_ext_doc_sync_conn definition: %+v", connIdx)
	}
}

func TestExplicitStringIDBindingDryRun(t *testing.T) {
	db := openTestDB(t)
	dryDB := db.Session(&gorm.Session{DryRun: true})

	const uuidLikeID = "88b17c7a-rfx02-explicit-id"

	var ver CustomSchemaVersion
	verTx := queryCustomSchemaVersionByID(dryDB, uuidLikeID, &ver)
	if verTx.Error != nil {
		t.Fatalf("dry-run queryCustomSchemaVersionByID error: %v", verTx.Error)
	}
	verSQL := verTx.Statement.SQL.String()
	if !strings.Contains(verSQL, "WHERE id = ?") {
		t.Fatalf("expected explicit WHERE id = ? binding in SQL, got: %s", verSQL)
	}
	if strings.Contains(verSQL, uuidLikeID) {
		t.Fatalf("string ID leaked raw into WHERE clause: %s", verSQL)
	}
	if len(verTx.Statement.Vars) != 1 || verTx.Statement.Vars[0] != uuidLikeID {
		t.Fatalf("unexpected bind vars for custom_schema_version lookup: %#v", verTx.Statement.Vars)
	}

	var syncRow ExternalDocumentSyncMap
	syncTx := dryDB.Where("id = ?", uuidLikeID).Take(&syncRow)
	if syncTx.Error != nil {
		t.Fatalf("dry-run ExternalDocumentSyncMap id lookup error: %v", syncTx.Error)
	}
	syncSQL := syncTx.Statement.SQL.String()
	if !strings.Contains(syncSQL, "WHERE id = ?") {
		t.Fatalf("expected explicit WHERE id = ? binding in SQL, got: %s", syncSQL)
	}
	if strings.Contains(syncSQL, uuidLikeID) {
		t.Fatalf("string ID leaked raw into WHERE clause: %s", syncSQL)
	}
	if len(syncTx.Statement.Vars) != 1 || syncTx.Statement.Vars[0] != uuidLikeID {
		t.Fatalf("unexpected bind vars for external_document_sync_map lookup: %#v", syncTx.Statement.Vars)
	}

	var compositeRow ExternalDocumentSyncMap
	compTx := dryDB.Where(
		"dataset_id = ? AND source_namespace = ? AND source_key = ?",
		"ds-88b17c7a",
		"evidence_atlas_docgen",
		"doc/guid-01",
	).Take(&compositeRow)
	if compTx.Error != nil {
		t.Fatalf("dry-run composite key lookup error: %v", compTx.Error)
	}
	compSQL := compTx.Statement.SQL.String()
	if !strings.Contains(compSQL, "WHERE dataset_id = ? AND source_namespace = ? AND source_key = ?") {
		t.Fatalf("expected explicit composite key placeholders in SQL, got: %s", compSQL)
	}
	if len(compTx.Statement.Vars) != 3 ||
		compTx.Statement.Vars[0] != "ds-88b17c7a" ||
		compTx.Statement.Vars[1] != "evidence_atlas_docgen" ||
		compTx.Statement.Vars[2] != "doc/guid-01" {
		t.Fatalf("unexpected composite key bind vars: %#v", compTx.Statement.Vars)
	}
}

func TestMySQLDialectorDryRunExplicitBindingAndOnConflict(t *testing.T) {
	mysqlDB, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       "root:@tcp(127.0.0.1:3306)/rag_flow?charset=utf8mb4&parseTime=True",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{
		DryRun:                 true,
		DisableAutomaticPing:   true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatalf("open dry-run mysql dialector: %v", err)
	}

	const uuidLikeID = "88b17c7a-mysql-dryrun-id"

	var ver CustomSchemaVersion
	verTx := queryCustomSchemaVersionByID(mysqlDB, uuidLikeID, &ver)
	if verTx.Error != nil {
		t.Fatalf("mysql dry-run queryCustomSchemaVersionByID error: %v", verTx.Error)
	}
	verSQL := verTx.Statement.SQL.String()
	if !strings.Contains(verSQL, "WHERE id = ?") || strings.Contains(verSQL, uuidLikeID) {
		t.Fatalf("unexpected mysql lookup SQL: %s", verSQL)
	}
	if len(verTx.Statement.Vars) != 2 || verTx.Statement.Vars[0] != uuidLikeID || verTx.Statement.Vars[1] != 1 {
		t.Fatalf("unexpected mysql lookup vars: %#v", verTx.Statement.Vars)
	}

	row := CustomSchemaVersion{
		ID:        CustomSchemaVersionExternalDocumentSyncMap,
		Summary:   summaryExternalDocumentSyncMap,
		AppliedAt: 1735430400000,
	}
	insertTx := mysqlDB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoNothing: true,
	}).Create(&row)
	if insertTx.Error != nil {
		t.Fatalf("mysql dry-run OnConflict Create error: %v", insertTx.Error)
	}
	insertSQL := insertTx.Statement.SQL.String()
	if !strings.Contains(insertSQL, "ON DUPLICATE KEY UPDATE") {
		t.Fatalf("expected MySQL ON DUPLICATE KEY UPDATE clause, got: %s", insertSQL)
	}

	stmt := &gorm.Statement{DB: mysqlDB}
	if err := stmt.Parse(&ExternalDocumentSyncMap{}); err != nil {
		t.Fatalf("parse ExternalDocumentSyncMap with mysql dialector: %v", err)
	}
	expectedTypes := map[string]string{
		"dataset_id":       "varchar(64)",
		"source_namespace": "varchar(96)",
		"source_key":       "varchar(255)",
		"connector_id":     "varchar(64)",
		"document_id":      "varchar(64)",
	}
	for col, wantType := range expectedTypes {
		field := stmt.Schema.LookUpField(col)
		if field == nil {
			t.Fatalf("missing field %s on ExternalDocumentSyncMap", col)
		}
		gotType := mysqlDB.Dialector.DataTypeOf(field)
		if gotType != wantType {
			t.Fatalf("mysql DataTypeOf(%s) = %q, want %q", col, gotType, wantType)
		}
	}
}

func TestEnsureCustomSchemaPropagatesCancelledContextError(t *testing.T) {
	db := openTestDB(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := EnsureCustomSchema(ctx, db); err == nil {
		t.Fatal("expected EnsureCustomSchema with cancelled context to return error")
	}
}
