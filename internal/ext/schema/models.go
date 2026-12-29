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

const (
	// TableCustomSchemaVersion stores idempotent RFX-02 custom schema markers
	// outside upstream's sequential internal/migration/v000xxx_*.go namespace.
	TableCustomSchemaVersion = "custom_schema_version"

	// TableExternalDocumentSyncMap maps external document identities to RAGFlow
	// documents for idempotent UPSERT_API synchronization (CONTRACT-02).
	TableExternalDocumentSyncMap = "external_document_sync_map"

	// CustomSchemaVersionLLMUsageFailover tracks llm_usage_log.failover_from_model_id.
	CustomSchemaVersionLLMUsageFailover = "rfx02_001_llm_usage_failover"

	// CustomSchemaVersionSyncLogIdentityRepair tracks legacy fork v000002 sync_logs repair.
	CustomSchemaVersionSyncLogIdentityRepair = "rfx02_002_v000002_sync_log_identity_repair"

	// CustomSchemaVersionExternalDocumentSyncMap tracks external_document_sync_map creation.
	CustomSchemaVersionExternalDocumentSyncMap = "rfx02_003_external_document_sync_map"
)

// CustomSchemaVersion records an applied RFX-02 custom schema step.
type CustomSchemaVersion struct {
	ID        string `gorm:"column:id;size:64;primaryKey;not null" json:"id"`
	Summary   string `gorm:"column:summary;size:255;not null;default:''" json:"summary"`
	AppliedAt int64  `gorm:"column:applied_at;not null;default:0" json:"applied_at"`
}

func (CustomSchemaVersion) TableName() string { return TableCustomSchemaVersion }

// ExternalDocumentSyncMap maps an external document identity
// (dataset_id, source_namespace, source_key) to a RAGFlow document for
// idempotent UPSERT_API synchronization.
//
// Composite unique index key width under MySQL utf8mb4:
// (64 + 96 + 255) * 4 = 1660 bytes (<= 1660B < 3072B InnoDB limit).
type ExternalDocumentSyncMap struct {
	ID               string  `gorm:"column:id;size:64;primaryKey;not null" json:"id"`
	DatasetID        string  `gorm:"column:dataset_id;size:64;not null;uniqueIndex:idx_ext_doc_sync_key,priority:1" json:"dataset_id"`
	SourceNamespace  string  `gorm:"column:source_namespace;size:96;not null;uniqueIndex:idx_ext_doc_sync_key,priority:2" json:"source_namespace"`
	SourceKey        string  `gorm:"column:source_key;size:255;not null;uniqueIndex:idx_ext_doc_sync_key,priority:3" json:"source_key"`
	ConnectorID      *string `gorm:"column:connector_id;size:64;index:idx_ext_doc_sync_conn" json:"connector_id,omitempty"`
	DocumentID       string  `gorm:"column:document_id;size:64;not null;index:idx_ext_doc_sync_doc" json:"document_id"`
	ContentSHA256    string  `gorm:"column:content_sha256;size:64;not null;default:''" json:"content_sha256"`
	MetaFieldsSHA256 string  `gorm:"column:meta_fields_sha256;size:64;not null;default:''" json:"meta_fields_sha256"`
	CreateTime       int64   `gorm:"column:create_time;not null;default:0" json:"create_time"`
	UpdateTime       int64   `gorm:"column:update_time;not null;default:0" json:"update_time"`
}

func (ExternalDocumentSyncMap) TableName() string { return TableExternalDocumentSyncMap }
