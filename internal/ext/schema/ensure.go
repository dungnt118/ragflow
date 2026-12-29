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
	"errors"
	"fmt"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	retiredFailoverMigrationID      = 2
	retiredFailoverMigrationSummary = "Add failover_from_model_id column to llm_usage_log"
	upstreamSyncLogIdentitySummary  = "Preserve sync task identity in logs"

	summaryLLMUsageFailover        = "Ensure llm_usage_log.failover_from_model_id column"
	summarySyncLogIdentityRepair   = "Repair legacy fork v000002 sync_logs identity columns and database_version summary"
	summaryExternalDocumentSyncMap = "Ensure external_document_sync_map table and indexes for UPSERT_API"
)

type customSchemaStep struct {
	id      string
	summary string
	apply   func(*gorm.DB) error
}

type llmUsageLogWithFailover struct {
	FailoverFromModelID string `gorm:"column:failover_from_model_id;size:64;not null;default:''"`
}

func (llmUsageLogWithFailover) TableName() string { return "llm_usage_log" }

type syncLogIdentity struct {
	ConnectorName *string `gorm:"column:connector_name;size:128"`
	DatasetName   *string `gorm:"column:dataset_name;size:128"`
	OwnerUserID   *string `gorm:"column:owner_user_id;size:32"`
	OwnerNickname *string `gorm:"column:owner_nickname;size:100"`
	OwnerEmail    *string `gorm:"column:owner_email;size:255"`
}

func (syncLogIdentity) TableName() string { return "sync_logs" }

type databaseVersionRow struct {
	ID      int    `gorm:"column:id;primaryKey;autoIncrement:false"`
	Summary string `gorm:"column:summary;size:255;not null"`
}

func (databaseVersionRow) TableName() string { return "database_version" }

// EnsureCustomSchema applies idempotent custom schema additions outside
// upstream's sequential internal/migration/v000xxx_*.go slot namespace (RFX-02).
// It ensures custom_schema_version and external_document_sync_map exist, keeps
// llm_usage_log.failover_from_model_id intact, and repairs existing fork
// databases whose database_version row 2 was previously stamped by the retired
// custom failover migration.
func EnsureCustomSchema(ctx context.Context, db *gorm.DB) error {
	if db == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	db = db.WithContext(ctx)

	if err := ensureTableAndIndexes(db, &CustomSchemaVersion{}); err != nil {
		return fmt.Errorf("ensure %s table: %w", TableCustomSchemaVersion, err)
	}

	steps := []customSchemaStep{
		{
			id:      CustomSchemaVersionLLMUsageFailover,
			summary: summaryLLMUsageFailover,
			apply:   ensureLLMUsageFailoverColumn,
		},
		{
			id:      CustomSchemaVersionSyncLogIdentityRepair,
			summary: summarySyncLogIdentityRepair,
			apply:   repairUpstreamV000002SyncLogIdentity,
		},
		{
			id:      CustomSchemaVersionExternalDocumentSyncMap,
			summary: summaryExternalDocumentSyncMap,
			apply:   ensureExternalDocumentSyncMapTable,
		},
	}

	for _, step := range steps {
		if err := step.apply(db); err != nil {
			return fmt.Errorf("apply custom schema step %s: %w", step.id, err)
		}
		if err := recordCustomSchemaVersion(db, step.id, step.summary); err != nil {
			return fmt.Errorf("record custom schema version %s: %w", step.id, err)
		}
	}
	return nil
}

func ensureExternalDocumentSyncMapTable(db *gorm.DB) error {
	return ensureTableAndIndexes(db, &ExternalDocumentSyncMap{})
}

func ensureTableAndIndexes(db *gorm.DB, model any) error {
	m := db.Migrator()
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(model); err != nil {
		return err
	}
	if !m.HasTable(model) {
		if err := m.CreateTable(model); err != nil && !m.HasTable(model) {
			return err
		}
	}
	for _, field := range stmt.Schema.Fields {
		if field.DBName == "" || field.IgnoreMigration {
			continue
		}
		if !m.HasColumn(model, field.DBName) {
			if err := m.AddColumn(model, field.DBName); err != nil && !m.HasColumn(model, field.DBName) {
				return err
			}
		}
	}

	indexes := stmt.Schema.ParseIndexes()
	indexNames := make([]string, 0, len(indexes))
	for name := range indexes {
		indexNames = append(indexNames, name)
	}
	slices.Sort(indexNames)

	for _, name := range indexNames {
		if !m.HasIndex(model, name) {
			if err := m.CreateIndex(model, name); err != nil && !m.HasIndex(model, name) {
				return err
			}
		}
	}
	return nil
}

func queryCustomSchemaVersionByID(db *gorm.DB, id string, dst *CustomSchemaVersion) *gorm.DB {
	return db.Where("id = ?", id).Take(dst)
}

func recordCustomSchemaVersion(db *gorm.DB, id, summary string) error {
	var existing CustomSchemaVersion
	err := queryCustomSchemaVersionByID(db, id, &existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	row := CustomSchemaVersion{
		ID:        id,
		Summary:   summary,
		AppliedAt: time.Now().UnixMilli(),
	}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoNothing: true,
	}).Create(&row).Error
}

func ensureLLMUsageFailoverColumn(db *gorm.DB) error {
	m := db.Migrator()
	model := &llmUsageLogWithFailover{}
	if !m.HasTable(model) || m.HasColumn(model, "FailoverFromModelID") {
		return nil
	}
	return m.AddColumn(model, "FailoverFromModelID")
}

func repairUpstreamV000002SyncLogIdentity(db *gorm.DB) error {
	m := db.Migrator()
	model := &syncLogIdentity{}
	if m.HasTable(model) {
		cols := []string{"ConnectorName", "DatasetName", "OwnerUserID", "OwnerNickname", "OwnerEmail"}
		addedOrMissing := false
		for _, col := range cols {
			if !m.HasColumn(model, col) {
				addedOrMissing = true
				if err := m.AddColumn(model, col); err != nil {
					return err
				}
			}
		}
		if addedOrMissing && m.HasTable("connector") && m.HasTable("knowledgebase") && m.HasTable("user") {
			statement := &gorm.Statement{DB: db}
			if err := db.Exec(`UPDATE sync_logs SET
				connector_name = COALESCE(connector_name, (SELECT c.name FROM connector c WHERE c.id = sync_logs.connector_id)),
				dataset_name = COALESCE(dataset_name, (SELECT kb.name FROM knowledgebase kb WHERE kb.id = sync_logs.kb_id)),
				owner_user_id = COALESCE(owner_user_id, (SELECT c.user_id FROM connector c WHERE c.id = sync_logs.connector_id)),
				owner_nickname = COALESCE(owner_nickname, (SELECT u.nickname FROM connector c JOIN ` + statement.Quote("user") + ` u ON u.id = c.user_id WHERE c.id = sync_logs.connector_id)),
				owner_email = COALESCE(owner_email, (SELECT u.email FROM connector c JOIN ` + statement.Quote("user") + ` u ON u.id = c.user_id WHERE c.id = sync_logs.connector_id))
				WHERE connector_name IS NULL OR dataset_name IS NULL OR owner_user_id IS NULL OR owner_nickname IS NULL OR owner_email IS NULL`).Error; err != nil {
				return err
			}
		}
	}

	if m.HasTable(&databaseVersionRow{}) {
		if err := db.Model(&databaseVersionRow{}).
			Where("id = ? AND summary = ?", retiredFailoverMigrationID, retiredFailoverMigrationSummary).
			Update("summary", upstreamSyncLogIdentitySummary).Error; err != nil {
			return err
		}
	}
	return nil
}
