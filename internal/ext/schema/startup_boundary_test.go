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

package schema_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"ragflow/internal/entity"
	extschema "ragflow/internal/ext/schema"
	"ragflow/internal/migration"
)

func openBoundaryTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "boundary_metadata.db")+"?_pragma=foreign_keys(1)"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite db: %v", err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatalf("get sql.DB handle: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	return db
}

// TestStartupMigrationThenEnsureCustomSchemaBoundary [P0] exercises the exact
// startup chain executed by cmd/ragflow_server.go:
//
//	migration.NeedsMigration -> migration.Migrate -> extschema.EnsureCustomSchema
//
// It verifies that RFX-02 custom tables and version markers converge cleanly on
// top of the real upstream migration baseline without mutating database_version
// or causing subsequent restarts to re-trigger upstream migrations.
func TestStartupMigrationThenEnsureCustomSchemaBoundary(t *testing.T) {
	ctx := t.Context()
	db := openBoundaryTestDB(t)

	// Given: a fresh metadata database before startup.
	needed, err := migration.NeedsMigration(ctx, db, false)
	if err != nil || !needed {
		t.Fatalf("initial NeedsMigration = (%v, %v), want (true, nil)", needed, err)
	}

	// When: upstream Migrate runs followed immediately by EnsureCustomSchema.
	if err := migration.Migrate(ctx, db); err != nil {
		t.Fatalf("upstream migration.Migrate: %v", err)
	}
	if err := extschema.EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("first extschema.EnsureCustomSchema: %v", err)
	}

	// Then: upstream database_version remains untouched at [0, 1, 2].
	var dbVersions []entity.DatabaseVersion
	if err := db.Order("id ASC").Find(&dbVersions).Error; err != nil {
		t.Fatalf("query database_version: %v", err)
	}
	if len(dbVersions) != 3 {
		t.Fatalf("database_version count = %d, want 3 (0, 1, 2); got %+v", len(dbVersions), dbVersions)
	}
	if dbVersions[0].ID != 0 || dbVersions[1].ID != 1 || dbVersions[2].ID != 2 {
		t.Fatalf("database_version IDs = [%d, %d, %d], want [0, 1, 2]", dbVersions[0].ID, dbVersions[1].ID, dbVersions[2].ID)
	}
	if dbVersions[2].Summary != "Preserve sync task identity in logs" {
		t.Fatalf("database_version[2].Summary = %q, want upstream v000002 summary", dbVersions[2].Summary)
	}

	// And: upstream NeedsMigration reports up-to-date after custom schema runs.
	neededAfter, err := migration.NeedsMigration(ctx, db, false)
	if err != nil || neededAfter {
		t.Fatalf("post-EnsureCustomSchema NeedsMigration = (%v, %v), want (false, nil)", neededAfter, err)
	}

	// And: custom_schema_version records all 3 RFX-02 steps.
	wantCustomIDs := []string{
		extschema.CustomSchemaVersionLLMUsageFailover,
		extschema.CustomSchemaVersionSyncLogIdentityRepair,
		extschema.CustomSchemaVersionExternalDocumentSyncMap,
	}
	firstApplied := make(map[string]int64, len(wantCustomIDs))
	for _, id := range wantCustomIDs {
		var rec extschema.CustomSchemaVersion
		if err := db.Where("id = ?", id).Take(&rec).Error; err != nil {
			t.Fatalf("load custom_schema_version %q: %v", id, err)
		}
		if rec.AppliedAt <= 0 || rec.Summary == "" {
			t.Fatalf("invalid custom_schema_version row %q: %+v", id, rec)
		}
		firstApplied[id] = rec.AppliedAt
	}

	// And: external_document_sync_map + llm_usage_log.failover_from_model_id exist.
	for _, col := range []string{
		"id", "dataset_id", "source_namespace", "source_key", "connector_id",
		"document_id", "content_sha256", "meta_fields_sha256", "create_time", "update_time",
	} {
		if !db.Migrator().HasColumn(&extschema.ExternalDocumentSyncMap{}, col) {
			t.Fatalf("missing column %s.%s", extschema.TableExternalDocumentSyncMap, col)
		}
	}
	for _, idx := range []string{"idx_ext_doc_sync_key", "idx_ext_doc_sync_doc", "idx_ext_doc_sync_conn"} {
		if !db.Migrator().HasIndex(&extschema.ExternalDocumentSyncMap{}, idx) {
			t.Fatalf("missing index %s on %s", idx, extschema.TableExternalDocumentSyncMap)
		}
	}
	if !db.Migrator().HasColumn("llm_usage_log", "failover_from_model_id") {
		t.Fatal("missing llm_usage_log.failover_from_model_id after real migration + EnsureCustomSchema")
	}

	// When: simulating a second server restart (NeedsMigration + EnsureCustomSchema).
	if neededRestart, err := migration.NeedsMigration(ctx, db, false); err != nil || neededRestart {
		t.Fatalf("restart NeedsMigration = (%v, %v), want (false, nil)", neededRestart, err)
	}
	if err := extschema.EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("second extschema.EnsureCustomSchema on restart: %v", err)
	}

	// Then: applied_at timestamps and database_version count remain invariant.
	var restartDBVerCount int64
	if err := db.Model(&entity.DatabaseVersion{}).Count(&restartDBVerCount).Error; err != nil {
		t.Fatalf("recount database_version: %v", err)
	}
	if restartDBVerCount != 3 {
		t.Fatalf("restart database_version count = %d, want 3", restartDBVerCount)
	}
	for _, id := range wantCustomIDs {
		var rec extschema.CustomSchemaVersion
		if err := db.Where("id = ?", id).Take(&rec).Error; err != nil {
			t.Fatalf("reload custom_schema_version %q after restart: %v", id, err)
		}
		if rec.AppliedAt != firstApplied[id] {
			t.Fatalf("custom_schema_version %q applied_at mutated across restart: before=%d after=%d", id, firstApplied[id], rec.AppliedAt)
		}
	}
}

// TestEnsureCustomSchemaRepairPreservesCapturedIdentityAndHandlesOrphans [P1]
// verifies that legacy v000002 repair preserves already-captured sync_logs
// identity columns via COALESCE, leaves orphaned connector/kb rows nullable
// without failing, and never overwrites a non-retired database_version row 2.
func TestEnsureCustomSchemaRepairPreservesCapturedIdentityAndHandlesOrphans(t *testing.T) {
	ctx := t.Context()
	db := openBoundaryTestDB(t)

	type dbVersionRow struct {
		ID      int    `gorm:"column:id;primaryKey;autoIncrement:false"`
		Summary string `gorm:"column:summary;size:255;not null"`
	}
	type partialSyncLog struct {
		ID            string  `gorm:"column:id;size:32;primaryKey;not null"`
		ConnectorID   string  `gorm:"column:connector_id;size:32"`
		KbID          string  `gorm:"column:kb_id;size:32"`
		ConnectorName *string `gorm:"column:connector_name;size:128"`
	}
	type miniConnector struct {
		ID     string `gorm:"column:id;size:32;primaryKey"`
		Name   string `gorm:"column:name;size:128"`
		UserID string `gorm:"column:user_id;size:32"`
	}
	type miniKB struct {
		ID   string `gorm:"column:id;size:32;primaryKey"`
		Name string `gorm:"column:name;size:128"`
	}
	type miniUser struct {
		ID       string `gorm:"column:id;size:32;primaryKey"`
		Nickname string `gorm:"column:nickname;size:100"`
		Email    string `gorm:"column:email;size:255"`
	}

	if err := db.Table("database_version").AutoMigrate(&dbVersionRow{}); err != nil {
		t.Fatalf("create database_version: %v", err)
	}
	if err := db.Table("sync_logs").AutoMigrate(&partialSyncLog{}); err != nil {
		t.Fatalf("create sync_logs: %v", err)
	}
	if err := db.Table("connector").AutoMigrate(&miniConnector{}); err != nil {
		t.Fatalf("create connector: %v", err)
	}
	if err := db.Table("knowledgebase").AutoMigrate(&miniKB{}); err != nil {
		t.Fatalf("create knowledgebase: %v", err)
	}
	if err := db.Table("user").AutoMigrate(&miniUser{}); err != nil {
		t.Fatalf("create user: %v", err)
	}

	const customUpstreamSummary = "Preserve sync task identity in logs"
	if err := db.Table("database_version").Create(&dbVersionRow{ID: 2, Summary: customUpstreamSummary}).Error; err != nil {
		t.Fatalf("seed database_version: %v", err)
	}
	if err := db.Table("user").Create(&miniUser{ID: "u-keep", Nickname: "Lan", Email: "lan@example.com"}).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := db.Table("connector").Create(&miniConnector{ID: "c-keep", Name: "Renamed Connector", UserID: "u-keep"}).Error; err != nil {
		t.Fatalf("seed connector: %v", err)
	}
	if err := db.Table("knowledgebase").Create(&miniKB{ID: "kb-keep", Name: "KB Operations"}).Error; err != nil {
		t.Fatalf("seed knowledgebase: %v", err)
	}

	capturedName := "Original Historical Connector"
	if err := db.Table("sync_logs").Create(&partialSyncLog{
		ID:            "s-keep",
		ConnectorID:   "c-keep",
		KbID:          "kb-keep",
		ConnectorName: &capturedName,
	}).Error; err != nil {
		t.Fatalf("seed preserved sync_log: %v", err)
	}
	if err := db.Table("sync_logs").Create(&partialSyncLog{
		ID:          "s-orphan",
		ConnectorID: "c-deleted",
		KbID:        "kb-deleted",
	}).Error; err != nil {
		t.Fatalf("seed orphan sync_log: %v", err)
	}

	// When: EnsureCustomSchema repairs the remaining missing identity columns.
	if err := extschema.EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("EnsureCustomSchema: %v", err)
	}

	// Then: existing connector_name is preserved while missing columns are backfilled.
	var kept struct {
		ConnectorName *string
		DatasetName   *string
		OwnerUserID   *string
		OwnerNickname *string
		OwnerEmail    *string
	}
	if err := db.Table("sync_logs").Where("id = ?", "s-keep").Take(&kept).Error; err != nil {
		t.Fatalf("load s-keep: %v", err)
	}
	if kept.ConnectorName == nil || *kept.ConnectorName != capturedName {
		t.Fatalf("existing connector_name was overwritten: got %v, want %q", kept.ConnectorName, capturedName)
	}
	if kept.DatasetName == nil || *kept.DatasetName != "KB Operations" ||
		kept.OwnerUserID == nil || *kept.OwnerUserID != "u-keep" ||
		kept.OwnerNickname == nil || *kept.OwnerNickname != "Lan" ||
		kept.OwnerEmail == nil || *kept.OwnerEmail != "lan@example.com" {
		t.Fatalf("unexpected backfill for s-keep: %+v", kept)
	}

	// And: orphaned sync_logs row stays NULL cleanly.
	var orphan struct {
		ConnectorName *string
		DatasetName   *string
		OwnerUserID   *string
	}
	if err := db.Table("sync_logs").Where("id = ?", "s-orphan").Take(&orphan).Error; err != nil {
		t.Fatalf("load s-orphan: %v", err)
	}
	if orphan.ConnectorName != nil || orphan.DatasetName != nil || orphan.OwnerUserID != nil {
		t.Fatalf("expected NULL identity for orphan sync_log, got %+v", orphan)
	}

	// And: database_version row 2 keeps its exact upstream summary.
	var ver dbVersionRow
	if err := db.Table("database_version").Where("id = ?", 2).Take(&ver).Error; err != nil {
		t.Fatalf("reload database_version row 2: %v", err)
	}
	if ver.Summary != customUpstreamSummary {
		t.Fatalf("database_version[2].Summary = %q, want %q", ver.Summary, customUpstreamSummary)
	}
}

// TestExternalDocumentSyncMapMultiDatasetAndNonUniqueLookupIndexes [P1]
// verifies composite key scoping by dataset_id and confirms idx_ext_doc_sync_doc
// and idx_ext_doc_sync_conn allow multiple rows sharing document_id or connector_id.
func TestExternalDocumentSyncMapMultiDatasetAndNonUniqueLookupIndexes(t *testing.T) {
	ctx := t.Context()
	db := openBoundaryTestDB(t)

	if err := extschema.EnsureCustomSchema(ctx, db); err != nil {
		t.Fatalf("EnsureCustomSchema: %v", err)
	}

	sharedConn := "conn-atlas-shared"
	sharedDoc := "doc-shared-ref"
	rows := []extschema.ExternalDocumentSyncMap{
		{
			ID:               "88b17c7a-ds1-row1",
			DatasetID:        "ds-alpha",
			SourceNamespace:  "evidence_atlas_docgen",
			SourceKey:        "sop/guide-001",
			ConnectorID:      &sharedConn,
			DocumentID:       sharedDoc,
			ContentSHA256:    strings.Repeat("a", 64),
			MetaFieldsSHA256: strings.Repeat("1", 64),
			CreateTime:       1735430400000,
			UpdateTime:       1735430400000,
		},
		{
			// Same (source_namespace, source_key), same connector_id & document_id,
			// but DIFFERENT dataset_id -> must succeed under idx_ext_doc_sync_key.
			ID:               "88b17c7a-ds2-row1",
			DatasetID:        "ds-beta",
			SourceNamespace:  "evidence_atlas_docgen",
			SourceKey:        "sop/guide-001",
			ConnectorID:      &sharedConn,
			DocumentID:       sharedDoc,
			ContentSHA256:    strings.Repeat("b", 64),
			MetaFieldsSHA256: strings.Repeat("2", 64),
			CreateTime:       1735430401000,
			UpdateTime:       1735430401000,
		},
	}

	for _, row := range rows {
		if err := db.Create(&row).Error; err != nil {
			t.Fatalf("insert sync map row %s: %v", row.ID, err)
		}
	}

	var alpha extschema.ExternalDocumentSyncMap
	if err := db.Where(
		"dataset_id = ? AND source_namespace = ? AND source_key = ?",
		"ds-alpha", "evidence_atlas_docgen", "sop/guide-001",
	).Take(&alpha).Error; err != nil {
		t.Fatalf("lookup ds-alpha composite key: %v", err)
	}
	if alpha.ID != "88b17c7a-ds1-row1" {
		t.Fatalf("ds-alpha lookup returned %q, want 88b17c7a-ds1-row1", alpha.ID)
	}

	var byDocCount int64
	if err := db.Model(&extschema.ExternalDocumentSyncMap{}).
		Where("document_id = ?", sharedDoc).
		Count(&byDocCount).Error; err != nil {
		t.Fatalf("count by document_id: %v", err)
	}
	if byDocCount != 2 {
		t.Fatalf("count by document_id = %d, want 2", byDocCount)
	}

	var byConnCount int64
	if err := db.Model(&extschema.ExternalDocumentSyncMap{}).
		Where("connector_id = ?", sharedConn).
		Count(&byConnCount).Error; err != nil {
		t.Fatalf("count by connector_id: %v", err)
	}
	if byConnCount != 2 {
		t.Fatalf("count by connector_id = %d, want 2", byConnCount)
	}
}
