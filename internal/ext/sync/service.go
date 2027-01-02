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

package sync

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zeebo/xxh3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	extschema "ragflow/internal/ext/schema"
	extt0 "ragflow/internal/ext/t0cache"
	"ragflow/internal/permission"
	"ragflow/internal/service"
	docsvc "ragflow/internal/service/document"
)

const connectorSourceRestAPI = "rest_api"

// ExternalDocumentBackend is the minimal DocumentService surface used by Service.
type ExternalDocumentBackend interface {
	AcquireExternalSyncLock(ctx context.Context, docID string) (func(), error)
	GetExternalDocument(ctx context.Context, datasetID, docID string) (*entity.Document, error)
	UpsertExternalDocumentContent(ctx context.Context, input docsvc.ExternalDocumentContentInput) (docsvc.ExternalDocumentWriteResult, error)
	UpdateExternalDocumentMetadataOnly(ctx context.Context, kb *entity.Knowledgebase, docID, filename string, metaFields map[string]any) error
	FreezeExternalDocumentTask(ctx context.Context, docID string) error
	DeleteExternalDocument(ctx context.Context, datasetID, docID string) (bool, error)
}

// Service implements idempotent external document PUT/DELETE synchronization
// backed by external_document_sync_map (CONTRACT-02 Section 2).
type Service struct {
	db                      *gorm.DB
	docs                    ExternalDocumentBackend
	connectorDAO            *dao.ConnectorDAO
	idResolver              *service.DocumentIDResolver
	checkPerm               func(ctx context.Context, datasetID string, op permission.Operation) error
	nowMilli                func() int64
	maxContentMarkdownBytes int
}

// ServiceOption customizes optional Service dependencies (primarily for tests).
type ServiceOption func(*Service)

// WithDB overrides the *gorm.DB handle used by Service (defaults to dao.GetDB()).
func WithDB(db *gorm.DB) ServiceOption {
	return func(s *Service) { s.db = db }
}

// WithPermissionChecker overrides dataset ACL checks (defaults to permission.NewDatabaseChecker).
func WithPermissionChecker(fn func(ctx context.Context, datasetID string, op permission.Operation) error) ServiceOption {
	return func(s *Service) { s.checkPerm = fn }
}

// WithDocumentIDResolver overrides the DocumentIDResolver used for connector coexistence.
func WithDocumentIDResolver(resolver *service.DocumentIDResolver) ServiceOption {
	return func(s *Service) { s.idResolver = resolver }
}

// WithMaxContentMarkdownBytes overrides the maximum accepted content_markdown size (in bytes).
func WithMaxContentMarkdownBytes(limit int) ServiceOption {
	return func(s *Service) { s.maxContentMarkdownBytes = limit }
}

func (s *Service) resolveMaxContentMarkdownBytes() int {
	if s != nil && s.maxContentMarkdownBytes > 0 {
		return s.maxContentMarkdownBytes
	}
	return DefaultMaxContentMarkdownBytes
}

// NewService creates a new external document synchronization service.
func NewService(docs ExternalDocumentBackend, opts ...ServiceOption) *Service {
	s := &Service{
		docs:         docs,
		connectorDAO: dao.NewConnectorDAO(),
		idResolver:   service.NewDocumentIDResolver(service.NewGormDocumentStore()),
		nowMilli:     func() int64 { return time.Now().UnixMilli() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *Service) database() *gorm.DB {
	if s.db != nil {
		return s.db
	}
	return dao.GetDB()
}

func (s *Service) checkDatasetPermission(ctx context.Context, db *gorm.DB, datasetID string, op permission.Operation) error {
	if s.checkPerm != nil {
		return s.checkPerm(ctx, datasetID, op)
	}
	return permission.NewDatabaseChecker(db).CheckResource(
		ctx,
		permission.ResourceRef{Kind: permission.ResourceKindDataset, ID: datasetID},
		op,
	)
}

// Upsert idempotently creates, updates, or skips an external document keyed by
// (dataset_id, source_namespace, source_key).
func (s *Service) Upsert(ctx context.Context, in UpsertExternalDocumentInput) (*UpsertExternalDocumentResponse, error) {
	if s == nil || s.docs == nil {
		return nil, fmt.Errorf("external sync service is not initialized")
	}

	norm, err := validateAndNormalizeUpsertWithLimit(in, s.resolveMaxContentMarkdownBytes())
	if err != nil {
		return nil, err
	}

	db := s.database()
	if db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}

	if err := s.checkDatasetPermission(ctx, db, norm.datasetID, permission.OperationUpdate); err != nil {
		return nil, err
	}

	kb, err := loadActiveDataset(ctx, db, norm.datasetID)
	if err != nil {
		return nil, err
	}

	sourceType, targetDocID, err := s.resolveIdentity(ctx, db, kb, norm.sourceNamespace, norm.sourceKey, norm.connectorID)
	if err != nil {
		return nil, err
	}

	unlock, err := s.docs.AcquireExternalSyncLock(ctx, targetDocID)
	if err != nil {
		return nil, err
	}
	unlocked := false
	releaseLock := func() {
		if !unlocked {
			unlocked = true
			unlock()
		}
	}
	defer releaseLock()

	existingMap, err := loadSyncMapByKey(ctx, db, norm.datasetID, norm.sourceNamespace, norm.sourceKey)
	if err != nil {
		return nil, err
	}

	existingDoc, err := s.docs.GetExternalDocument(ctx, norm.datasetID, targetDocID)
	if err != nil {
		return nil, err
	}

	blob := []byte(norm.contentMarkdown)
	blobXXH3 := xxh3Hex(blob)
	docContentMatches := existingDoc != nil && existingDoc.ContentHash != nil && *existingDoc.ContentHash == blobXXH3

	// Rule 1: Both content_sha256 and canonical meta_fields_sha256 unchanged,
	// sync map points at the live document, and persisted content_hash matches.
	if existingMap != nil &&
		existingDoc != nil &&
		existingMap.DocumentID == existingDoc.ID &&
		existingMap.ContentSHA256 == norm.contentSHA256 &&
		existingMap.MetaFieldsSHA256 == norm.metaFieldsSHA256 &&
		docContentMatches &&
		equalOptionalString(existingMap.ConnectorID, norm.connectorID) {
		return &UpsertExternalDocumentResponse{
			Status:           StatusUnchanged,
			DatasetID:        norm.datasetID,
			DocumentID:       existingDoc.ID,
			SourceNamespace:  norm.sourceNamespace,
			SourceKey:        norm.sourceKey,
			ConnectorID:      cloneOptionalString(norm.connectorID),
			ContentSHA256:    norm.contentSHA256,
			MetaFieldsSHA256: norm.metaFieldsSHA256,
			AutoParse:        norm.autoParse,
			ParseTriggered:   false,
		}, nil
	}

	// Rule 2: Document exists with identical content (either already tracked in
	// external_document_sync_map or previously synced by RestAPIConnector) and
	// only metadata / sync-map state changed -> update metadata with 0 re-embed.
	contentUnchanged := docContentMatches && (existingMap == nil || existingMap.DocumentID != existingDoc.ID || existingMap.ContentSHA256 == norm.contentSHA256)
	// Settle the task before any write: a running one can be neither replaced
	// nor deleted, a queued one must not start halfway, and a source_key that
	// moves to another document must not leave the previous one behind.
	if existingMap != nil && existingMap.DocumentID != "" && existingMap.DocumentID != targetDocID {
		if err := s.freezeDocumentTask(ctx, db, existingMap.DocumentID); err != nil {
			return nil, err
		}
	}
	if existingDoc != nil && !contentUnchanged {
		if err := s.freezeDocumentTask(ctx, db, existingDoc.ID); err != nil {
			return nil, err
		}
	}
	if existingDoc != nil && contentUnchanged {
		if err := s.docs.UpdateExternalDocumentMetadataOnly(ctx, kb, existingDoc.ID, norm.filename, norm.metaFields); err != nil {
			return nil, err
		}
		if err := s.saveSyncMap(ctx, db, existingMap, norm.datasetID, norm.sourceNamespace, norm.sourceKey, norm.connectorID, existingDoc.ID, norm.contentSHA256, norm.metaFieldsSHA256); err != nil {
			return nil, err
		}
		var orphanDocID string
		if existingMap != nil && existingMap.DocumentID != "" && existingMap.DocumentID != existingDoc.ID {
			orphanDocID = existingMap.DocumentID
		}
		releaseLock()
		if orphanDocID != "" {
			s.cleanupOrphanDocument(ctx, db, norm.datasetID, orphanDocID)
		}
		extt0.BumpKBRevision(ctx, norm.datasetID)
		return &UpsertExternalDocumentResponse{
			Status:           StatusUpdated,
			DatasetID:        norm.datasetID,
			DocumentID:       existingDoc.ID,
			SourceNamespace:  norm.sourceNamespace,
			SourceKey:        norm.sourceKey,
			ConnectorID:      cloneOptionalString(norm.connectorID),
			ContentSHA256:    norm.contentSHA256,
			MetaFieldsSHA256: norm.metaFieldsSHA256,
			AutoParse:        norm.autoParse,
			ParseTriggered:   false,
		}, nil
	}

	// Rules 3 & 4: Create new document (including recreating after manual
	// deletion left a dangling map row) or replace changed content.
	writeRes, err := s.docs.UpsertExternalDocumentContent(ctx, docsvc.ExternalDocumentContentInput{
		Knowledgebase: kb,
		UserID:        permission.UserIDFromContext(ctx),
		TenantID:      kb.TenantID,
		DocumentID:    targetDocID,
		SourceType:    sourceType,
		Filename:      norm.filename,
		Blob:          blob,
		MetaFields:    norm.metaFields,
		AutoParse:     norm.autoParse,
	})
	if err != nil {
		return nil, err
	}

	// The content is stored and queued, so finish the bookkeeping even if the
	// client has gone; a retry could not tell what is missing.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()

	if err := s.saveSyncMap(ctx, db, existingMap, norm.datasetID, norm.sourceNamespace, norm.sourceKey, norm.connectorID, writeRes.DocumentID, norm.contentSHA256, norm.metaFieldsSHA256); err != nil {
		return nil, err
	}

	var orphanDocID string
	if existingMap != nil && existingMap.DocumentID != "" && existingMap.DocumentID != writeRes.DocumentID {
		orphanDocID = existingMap.DocumentID
	}
	releaseLock()
	if orphanDocID != "" {
		s.cleanupOrphanDocument(ctx, db, norm.datasetID, orphanDocID)
	}
	extt0.BumpKBRevision(ctx, norm.datasetID)

	status := StatusUpdated
	if writeRes.Created {
		status = StatusCreated
	}
	return &UpsertExternalDocumentResponse{
		Status:           status,
		DatasetID:        norm.datasetID,
		DocumentID:       writeRes.DocumentID,
		SourceNamespace:  norm.sourceNamespace,
		SourceKey:        norm.sourceKey,
		ConnectorID:      cloneOptionalString(norm.connectorID),
		ContentSHA256:    norm.contentSHA256,
		MetaFieldsSHA256: norm.metaFieldsSHA256,
		AutoParse:        norm.autoParse,
		ParseTriggered:   writeRes.ParseTriggered,
	}, nil
}

// Delete idempotently revokes an external document, purging the document,
// chunks, vectors, metadata, storage blob, and external_document_sync_map row.
func (s *Service) Delete(ctx context.Context, in DeleteExternalDocumentInput) (*DeleteExternalDocumentResponse, error) {
	if s == nil || s.docs == nil {
		return nil, fmt.Errorf("external sync service is not initialized")
	}

	norm, err := validateAndNormalizeDelete(in)
	if err != nil {
		return nil, err
	}

	db := s.database()
	if db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}

	if err := s.checkDatasetPermission(ctx, db, norm.datasetID, permission.OperationDeleteContent); err != nil {
		return nil, err
	}

	kb, err := loadActiveDataset(ctx, db, norm.datasetID)
	if err != nil {
		return nil, err
	}

	// Peek external_document_sync_map before resolveIdentity so revoking a document
	// whose connector was already unlinked or deleted still succeeds cleanly.
	peekMap, err := loadSyncMapByKey(ctx, db, norm.datasetID, norm.sourceNamespace, norm.sourceKey)
	if err != nil {
		return nil, err
	}

	var candidateDocID string
	if peekMap != nil && peekMap.DocumentID != "" &&
		(norm.connectorID == nil || equalOptionalString(peekMap.ConnectorID, norm.connectorID)) {
		// Branch A: existing sync map matches caller connector (or caller omitted connector_id).
		candidateDocID = peekMap.DocumentID
	} else {
		_, candidateDocID, err = s.resolveIdentity(ctx, db, kb, norm.sourceNamespace, norm.sourceKey, norm.connectorID)
		if err != nil {
			var valErr *ValidationError
			// Branch C: on an idempotent retry (peekMap == nil) where the same-tenant
			// connector was already unlinked or deleted, resolveIdentity already enforced
			// cross-tenant checks (ConnectorForbiddenError) — return not_found_idempotent.
			if peekMap == nil && norm.connectorID != nil && errors.As(err, &valErr) {
				return &DeleteExternalDocumentResponse{
					Status:          StatusNotFoundIdempotent,
					DatasetID:       norm.datasetID,
					SourceNamespace: norm.sourceNamespace,
					SourceKey:       norm.sourceKey,
					ConnectorID:     cloneOptionalString(norm.connectorID),
				}, nil
			}
			// Branch B (mismatched connector_id when peekMap exists), cross-tenant 403, or DB errors.
			return nil, err
		}
	}

	lockDocID := candidateDocID
	if peekMap != nil && peekMap.DocumentID != "" {
		lockDocID = peekMap.DocumentID
	}

	var existingMap *extschema.ExternalDocumentSyncMap
	var targetDocID string
	var unlock func()
	for attempt := 0; attempt < 2; attempt++ {
		unlock, err = s.docs.AcquireExternalSyncLock(ctx, lockDocID)
		if err != nil {
			return nil, err
		}
		existingMap, err = loadSyncMapByKey(ctx, db, norm.datasetID, norm.sourceNamespace, norm.sourceKey)
		if err != nil {
			unlock()
			return nil, err
		}
		targetDocID = candidateDocID
		if existingMap != nil && existingMap.DocumentID != "" {
			targetDocID = existingMap.DocumentID
		}
		// If a concurrent PUT re-bound the sync map to another document ID while
		// we waited for lockDocID, release and re-acquire the lock on targetDocID.
		if targetDocID != lockDocID && attempt == 0 {
			unlock()
			lockDocID = targetDocID
			continue
		}
		break
	}
	defer unlock()

	if err := documentBusy(ctx, db, targetDocID); err != nil {
		return nil, err
	}
	deleted, err := s.docs.DeleteExternalDocument(ctx, norm.datasetID, targetDocID)
	if err != nil {
		// The task may have started between the check and the deletion.
		if busy := documentBusy(ctx, db, targetDocID); busy != nil {
			return nil, busy
		}
		return nil, err
	}

	if existingMap != nil {
		if err := deleteSyncMapRow(ctx, db, existingMap); err != nil {
			return nil, err
		}
	}

	respConnectorID := cloneOptionalString(norm.connectorID)
	if respConnectorID == nil && existingMap != nil && existingMap.ConnectorID != nil {
		respConnectorID = cloneOptionalString(existingMap.ConnectorID)
	}

	if !deleted {
		return &DeleteExternalDocumentResponse{
			Status:          StatusNotFoundIdempotent,
			DatasetID:       norm.datasetID,
			SourceNamespace: norm.sourceNamespace,
			SourceKey:       norm.sourceKey,
			ConnectorID:     respConnectorID,
		}, nil
	}

	extt0.BumpKBRevision(ctx, norm.datasetID)
	return &DeleteExternalDocumentResponse{
		Status:          StatusDeleted,
		DatasetID:       norm.datasetID,
		DocumentID:      targetDocID,
		SourceNamespace: norm.sourceNamespace,
		SourceKey:       norm.sourceKey,
		ConnectorID:     respConnectorID,
	}, nil
}

func (s *Service) resolveIdentity(
	ctx context.Context,
	db *gorm.DB,
	kb *entity.Knowledgebase,
	sourceNamespace string,
	sourceKey string,
	connectorID *string,
) (sourceType string, docID string, err error) {
	if connectorID == nil {
		sourceType = "external/" + sourceNamespace
		docID = service.Hash128("external:" + kb.ID + ":" + sourceNamespace + ":" + sourceKey)
		return sourceType, docID, nil
	}

	connector, err := s.connectorDAO.GetByID(ctx, db, *connectorID)
	if err != nil {
		if dao.IsNotFoundErr(err) {
			return "", "", &ValidationError{Message: "connector_id not found"}
		}
		return "", "", err
	}
	if connector.TenantID != kb.TenantID {
		return "", "", &ConnectorForbiddenError{Message: "connector_id does not belong to dataset tenant"}
	}

	linked, err := s.connectorDAO.Connector2KBExists(ctx, db, connector.ID, kb.ID)
	if err != nil {
		return "", "", err
	}
	if !linked {
		return "", "", &ValidationError{Message: "connector_id is not linked to dataset"}
	}

	sourceType = service.SourceType(connector.Source, connector.ID)
	sourceID := sourceKey
	if strings.EqualFold(strings.TrimSpace(connector.Source), connectorSourceRestAPI) {
		sourceID = service.Hash128("rest_api:" + sourceKey)
	}

	resolved, err := s.idResolver.Resolve(ctx, kb.ID, connector.ID, sourceType, sourceID)
	if err != nil {
		return "", "", err
	}
	return sourceType, resolved.DocID, nil
}

// freezeDocumentTask stops a queued ingestion task so that it cannot start
// during the write, and returns a DocumentBusyError if it already runs.
func (s *Service) freezeDocumentTask(ctx context.Context, db *gorm.DB, docID string) error {
	err := s.docs.FreezeExternalDocumentTask(ctx, docID)
	if err == nil {
		return nil
	}
	if busy := documentBusy(ctx, db, docID); busy != nil {
		return busy
	}
	return err
}

// documentBusy returns a DocumentBusyError while the document's ingestion task
// is running or stopping.
func documentBusy(ctx context.Context, db *gorm.DB, docID string) error {
	task, err := dao.NewIngestionTaskDAO().GetByDocumentID(ctx, db, docID)
	if err != nil {
		return fmt.Errorf("load ingestion task of document %s: %w", docID, err)
	}
	if task != nil && (task.Status == common.RUNNING || task.Status == common.STOPPING) {
		return &DocumentBusyError{DocumentID: docID, TaskStatus: task.Status}
	}
	return nil
}

// cleanupOrphanDocument removes a superseded document when an external key
// switches document identity (for example, attaching a shared connector_id).
// Callers must have already released the new target document lock.
func (s *Service) cleanupOrphanDocument(ctx context.Context, db *gorm.DB, datasetID, orphanDocID string) {
	unlock, err := s.docs.AcquireExternalSyncLock(ctx, orphanDocID)
	if err != nil {
		common.Warn(fmt.Sprintf("external sync: failed to lock orphan document %s for cleanup: %v", orphanDocID, err))
		return
	}
	defer unlock()

	var remainingRefs int64
	if err := db.WithContext(ctx).Model(&extschema.ExternalDocumentSyncMap{}).
		Where("dataset_id = ? AND document_id = ?", datasetID, orphanDocID).
		Count(&remainingRefs).Error; err != nil {
		common.Warn(fmt.Sprintf("external sync: failed to check refs for orphan document %s: %v", orphanDocID, err))
		return
	}
	if remainingRefs > 0 {
		return
	}
	if _, err := s.docs.DeleteExternalDocument(ctx, datasetID, orphanDocID); err != nil {
		common.Warn(fmt.Sprintf("external sync: failed to delete orphan document %s: %v", orphanDocID, err))
	}
}

func (s *Service) saveSyncMap(
	ctx context.Context,
	db *gorm.DB,
	existing *extschema.ExternalDocumentSyncMap,
	datasetID string,
	sourceNamespace string,
	sourceKey string,
	connectorID *string,
	documentID string,
	contentSHA256 string,
	metaFieldsSHA256 string,
) error {
	now := s.nowMilli()
	rowID := service.Hash128("extmap:" + datasetID + ":" + sourceNamespace + ":" + sourceKey)
	createTime := now
	if existing != nil {
		if existing.ID != "" {
			rowID = existing.ID
		}
		if existing.CreateTime > 0 {
			createTime = existing.CreateTime
		}
	}

	row := extschema.ExternalDocumentSyncMap{
		ID:               rowID,
		DatasetID:        datasetID,
		SourceNamespace:  sourceNamespace,
		SourceKey:        sourceKey,
		ConnectorID:      cloneOptionalString(connectorID),
		DocumentID:       documentID,
		ContentSHA256:    contentSHA256,
		MetaFieldsSHA256: metaFieldsSHA256,
		CreateTime:       createTime,
		UpdateTime:       now,
	}

	return upsertSyncMapQuery(db.WithContext(ctx), &row).Error
}

// loadActiveDataset queries knowledgebase with explicit WHERE id = ? binding (INV-4).
func loadActiveDataset(ctx context.Context, db *gorm.DB, datasetID string) (*entity.Knowledgebase, error) {
	var kb entity.Knowledgebase
	err := db.WithContext(ctx).
		Where("id = ? AND status = ?", datasetID, string(entity.StatusValid)).
		Take(&kb).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, permission.ErrResourceNotFound
		}
		return nil, err
	}
	return &kb, nil
}

// loadSyncMapByKey queries external_document_sync_map with explicit column binding (INV-4).
func loadSyncMapByKey(ctx context.Context, db *gorm.DB, datasetID, sourceNamespace, sourceKey string) (*extschema.ExternalDocumentSyncMap, error) {
	var row extschema.ExternalDocumentSyncMap
	err := querySyncMapByCompositeKey(db.WithContext(ctx), datasetID, sourceNamespace, sourceKey, &row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func querySyncMapByCompositeKey(db *gorm.DB, datasetID, sourceNamespace, sourceKey string, dst *extschema.ExternalDocumentSyncMap) *gorm.DB {
	return db.Where("dataset_id = ? AND source_namespace = ? AND source_key = ?", datasetID, sourceNamespace, sourceKey).Take(dst)
}

func upsertSyncMapQuery(db *gorm.DB, row *extschema.ExternalDocumentSyncMap) *gorm.DB {
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "dataset_id"},
			{Name: "source_namespace"},
			{Name: "source_key"},
		},
		DoUpdates: clause.Assignments(map[string]any{
			"connector_id":       row.ConnectorID,
			"document_id":        row.DocumentID,
			"content_sha256":     row.ContentSHA256,
			"meta_fields_sha256": row.MetaFieldsSHA256,
			"update_time":        row.UpdateTime,
		}),
	}).Create(row)
}

// deleteSyncMapRow removes the mapping unless a newer PUT moved the key to
// another document in the meantime.
func deleteSyncMapRow(ctx context.Context, db *gorm.DB, row *extschema.ExternalDocumentSyncMap) error {
	return db.WithContext(ctx).
		Where("dataset_id = ? AND source_namespace = ? AND source_key = ? AND document_id = ?", row.DatasetID, row.SourceNamespace, row.SourceKey, row.DocumentID).
		Delete(&extschema.ExternalDocumentSyncMap{}).Error
}

func xxh3Hex(blob []byte) string {
	sum := xxh3.Hash128(blob).Bytes()
	return hex.EncodeToString(sum[:])
}

func cloneOptionalString(v *string) *string {
	if v == nil {
		return nil
	}
	cp := *v
	return &cp
}

func equalOptionalString(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
