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
	"fmt"

	"gorm.io/gorm"
)

const (
	retiredFailoverMigrationID      = 2
	retiredFailoverMigrationSummary = "Add failover_from_model_id column to llm_usage_log"
	upstreamSyncLogIdentitySummary  = "Preserve sync task identity in logs"
)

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
// It also repairs existing fork databases whose database_version row 2 was
// previously stamped by the retired custom failover migration, ensuring
// upstream's v000002_sync_log_identity columns and backfill are present.
func EnsureCustomSchema(ctx context.Context, db *gorm.DB) error {
	if db == nil {
		return nil
	}
	db = db.WithContext(ctx)
	if err := ensureLLMUsageFailoverColumn(db); err != nil {
		return fmt.Errorf("ensure llm_usage_log.failover_from_model_id: %w", err)
	}
	if err := repairUpstreamV000002SyncLogIdentity(db); err != nil {
		return fmt.Errorf("repair sync_logs identity schema: %w", err)
	}
	return nil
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
