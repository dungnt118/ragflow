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

package document

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/engine"
	"ragflow/internal/entity"
	"ragflow/internal/permission"
	"ragflow/internal/service"
	"ragflow/internal/service/datasetversion"
	"ragflow/internal/storage"
	"ragflow/internal/utility"
)

// ExternalDocumentContentInput describes a content write from UPSERT_API.
type ExternalDocumentContentInput struct {
	Knowledgebase *entity.Knowledgebase
	UserID        string
	TenantID      string
	DocumentID    string
	SourceType    string
	Filename      string
	Blob          []byte
	MetaFields    map[string]any
	AutoParse     bool
}

// ExternalDocumentWriteResult describes the persisted outcome of a content write.
type ExternalDocumentWriteResult struct {
	DocumentID     string
	Created        bool
	ParseTriggered bool
}

// NewDocumentServiceWithExternalDeps constructs a DocumentService with explicit
// engine, task publisher, and purge hooks for isolated external-sync testing
// without mutating process-global singletons.
func NewDocumentServiceWithExternalDeps(
	docEngine engine.DocEngine,
	taskPublisher service.TaskPublisher,
	purgeTaskState func(context.Context, string) error,
) *DocumentService {
	ingestionTaskSvc := service.NewIngestionTaskService()
	if taskPublisher != nil {
		ingestionTaskSvc.SetTaskPublisher(taskPublisher)
	}
	var metadataSvc *service.MetadataService
	if docEngine != nil {
		metadataSvc = service.NewMetadataServiceForTest(dao.NewKnowledgebaseDAO(), docEngine)
	}
	return &DocumentService{
		documentDAO:         dao.NewDocumentDAO(),
		kbDAO:               dao.NewKnowledgebaseDAO(),
		ingestionTaskDAO:    dao.NewIngestionTaskDAO(),
		ingestionTaskLogDAO: dao.NewIngestionTaskLogDAO(),
		ingestionTaskSvc:    ingestionTaskSvc,
		docEngine:           docEngine,
		metadataSvc:         metadataSvc,
		taskDAO:             dao.NewTaskDAO(),
		file2DocumentDAO:    dao.NewFile2DocumentDAO(),
		fileDAO:             dao.NewFileDAO(),
		api4ConvDAO:         dao.NewAPI4ConversationDAO(),
		purgeTaskState:      purgeTaskState,
	}
}

// AcquireExternalSyncLock serializes external UPSERT_API and connector sync
// mutations on the same target document ID.
func (s *DocumentService) AcquireExternalSyncLock(ctx context.Context, docID string) (func(), error) {
	return acquireSyncDocumentLock(ctx, docID)
}

// GetExternalDocument loads a document belonging to datasetID using explicit
// GORM parameter binding. Returns (nil, nil) when absent.
func (s *DocumentService) GetExternalDocument(ctx context.Context, datasetID, docID string) (*entity.Document, error) {
	var doc entity.Document
	err := dao.DB.WithContext(ctx).
		Where("id = ? AND kb_id = ?", docID, datasetID).
		Take(&doc).Error
	if err != nil {
		if errorsIsRecordNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

// UpsertExternalDocumentContent creates or updates an external document's blob,
// metadata, and parse state. Callers must hold AcquireExternalSyncLock(ctx, input.DocumentID).
//
// When updating content with AutoParse=false, prior chunks and counters are
// always cleared via clearDocumentParseResults so stale vectors never remain.
func (s *DocumentService) UpsertExternalDocumentContent(ctx context.Context, input ExternalDocumentContentInput) (ExternalDocumentWriteResult, error) {
	if input.Knowledgebase == nil {
		return ExternalDocumentWriteResult{}, fmt.Errorf("knowledgebase is required")
	}
	if strings.TrimSpace(input.DocumentID) == "" {
		return ExternalDocumentWriteResult{}, fmt.Errorf("document id is empty")
	}
	if strings.TrimSpace(input.Filename) == "" {
		return ExternalDocumentWriteResult{}, fmt.Errorf("filename is empty")
	}

	kb := input.Knowledgebase
	filetype := utility.FilenameType(input.Filename)
	if filetype == utility.FileTypeOTHER {
		return ExternalDocumentWriteResult{}, fmt.Errorf("document type %q is not supported", input.Filename)
	}

	storageImpl := storage.GetStorageFactory().GetStorage()
	if storageImpl == nil {
		return ExternalDocumentWriteResult{}, fmt.Errorf("storage not initialized")
	}

	contentHash := contentHashHex(input.Blob)

	existing, err := s.documentDAO.GetByID(ctx, dao.DB, input.DocumentID)
	if err != nil && !errorsIsRecordNotFound(err) {
		return ExternalDocumentWriteResult{}, err
	}
	if existing != nil && existing.KbID != kb.ID {
		return ExternalDocumentWriteResult{}, fmt.Errorf("document %s belongs to a different dataset", input.DocumentID)
	}

	location := syncDocumentStagedLocation(input.SourceType, input.DocumentID, input.Filename)
	cleanupLocation := true
	defer func() {
		if cleanupLocation {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupBatchTimeout)
			defer cancel()
			current, lookupErr := s.documentDAO.GetByID(cleanupCtx, dao.DB, input.DocumentID)
			if lookupErr != nil && !errorsIsRecordNotFound(lookupErr) {
				return
			}
			if current != nil && current.Location != nil && *current.Location == location {
				return
			}
			_ = storageImpl.Remove(cleanupCtx, kb.ID, location)
		}
	}()

	if err := storageImpl.Put(ctx, kb.ID, location, input.Blob); err != nil {
		cleanupLocation = false
		return ExternalDocumentWriteResult{}, err
	}

	parseCtx := ensureExternalParseContext(ctx, kb, input.UserID, input.TenantID)

	if existing == nil {
		res, insertErr := s.insertExternalDocument(ctx, parseCtx, input, location, string(filetype), contentHash)
		if insertErr == nil {
			cleanupLocation = false
		}
		return res, insertErr
	}

	res, updateErr := s.updateExternalDocument(ctx, parseCtx, storageImpl, input, existing, location, string(filetype), contentHash)
	if updateErr == nil {
		cleanupLocation = false
	}
	return res, updateErr
}

// UpdateExternalDocumentMetadataOnly updates metadata (and filename if changed)
// for an existing external document without writing to object storage or
// re-parsing chunks. Callers must hold AcquireExternalSyncLock(ctx, docID).
func (s *DocumentService) UpdateExternalDocumentMetadataOnly(ctx context.Context, kb *entity.Knowledgebase, docID, filename string, metaFields map[string]any) error {
	if kb == nil {
		return fmt.Errorf("knowledgebase is required")
	}
	existing, err := s.GetExternalDocument(ctx, kb.ID, docID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrDocumentNotFound
	}

	if filename != "" && (existing.Name == nil || *existing.Name != filename) {
		if err := s.documentDAO.UpdateByID(ctx, dao.DB, existing.ID, map[string]any{"name": filename}); err != nil {
			return err
		}
		existing.Name = &filename
		if err := s.updateExternalDocumentFile(ctx, kb, existing); err != nil {
			return err
		}
	}

	return s.applyExternalMetadata(ctx, existing.ID, metaFields, true)
}

// FreezeExternalDocumentTask stops the document's queued ingestion task, if any,
// and returns an error while the task is running or stopping.
func (s *DocumentService) FreezeExternalDocumentTask(ctx context.Context, docID string) error {
	_, err := s.ingestionTaskSvc.PrepareDocumentTaskForCleanup(ctx, docID, taskTerminalMessageSuperseded)
	return err
}

// DeleteExternalDocument deletes a document and all associated chunks, vectors,
// metadata, file links, and object-storage blobs if present in datasetID.
// Returns (false, nil) when the document does not exist in datasetID.
// Callers must hold AcquireExternalSyncLock(ctx, docID).
func (s *DocumentService) DeleteExternalDocument(ctx context.Context, datasetID, docID string) (bool, error) {
	existing, err := s.GetExternalDocument(ctx, datasetID, docID)
	if err != nil {
		return false, err
	}
	if existing == nil {
		return false, nil
	}
	if err := s.DeleteDocument(ctx, existing.ID); err != nil {
		return false, err
	}
	return true, nil
}

func (s *DocumentService) insertExternalDocument(
	ctx context.Context,
	parseCtx context.Context,
	input ExternalDocumentContentInput,
	location string,
	filetype string,
	contentHash string,
) (ExternalDocumentWriteResult, error) {
	ctx = datasetversion.WithStateSink(ctx)
	kb := input.Knowledgebase

	kbFolder, err := s.ensureKBFolder(ctx, kb, kb.TenantID)
	if err != nil {
		return ExternalDocumentWriteResult{}, err
	}

	selection, parserConfig := resolveDocumentParser(ctx, kb, input.Filename, utility.FileType(filetype), kb.ParserConfig)
	createdBy := strings.TrimSpace(kb.CreatedBy)
	if createdBy == "" {
		createdBy = strings.TrimSpace(input.UserID)
	}
	if createdBy == "" {
		createdBy = kb.TenantID
	}

	doc := s.newDatasetDocument(kb, createdBy, input.Filename, "", filetype, selection, parserConfig, input.SourceType, int64(len(input.Blob)), input.Blob)
	doc.ID = input.DocumentID
	doc.ContentHash = nil

	if err := s.InsertDocument(ctx, doc); err != nil {
		return ExternalDocumentWriteResult{}, err
	}
	if err := s.publishSyncDocument(ctx, doc, location); err != nil {
		return ExternalDocumentWriteResult{}, s.rollbackAddFileFromKBError(ctx, doc, kb.ID, err)
	}
	if err := s.addFileFromKB(ctx, doc, kbFolder.ID, kb.TenantID, kbFolder.UserID); err != nil {
		return ExternalDocumentWriteResult{}, s.rollbackAddFileFromKBError(ctx, doc, kb.ID, err)
	}

	if err := s.applyExternalMetadata(ctx, doc.ID, input.MetaFields, false); err != nil {
		return ExternalDocumentWriteResult{}, err
	}
	if input.AutoParse {
		if err := s.StartParseDocuments(parseCtx, doc, kb, StartParseOptions{RerunWithDelete: false}); err != nil {
			return ExternalDocumentWriteResult{}, err
		}
	}
	if err := s.commitExternalContentHash(ctx, doc, contentHash); err != nil {
		return ExternalDocumentWriteResult{}, err
	}

	version, verr := datasetversion.RecordContentVersionChangesOwnTx(ctx, kb.ID, entity.DatasetVersionKindUpload,
		[]entity.DatasetVersionChange{documentVersionChange(entity.DatasetVersionChangeActionAdd, doc)})
	if verr != nil {
		return ExternalDocumentWriteResult{}, verr
	}
	if verr := datasetversion.FlushStates(ctx, dao.DB, kb.ID, version); verr != nil {
		return ExternalDocumentWriteResult{}, verr
	}

	return ExternalDocumentWriteResult{
		DocumentID:     doc.ID,
		Created:        true,
		ParseTriggered: input.AutoParse,
	}, nil
}

func (s *DocumentService) updateExternalDocument(
	ctx context.Context,
	parseCtx context.Context,
	storageImpl storage.Storage,
	input ExternalDocumentContentInput,
	doc *entity.Document,
	location string,
	filetype string,
	contentHash string,
) (ExternalDocumentWriteResult, error) {
	kb := input.Knowledgebase
	previousSource := *doc
	suffix := strings.TrimPrefix(strings.ToLower(filepath.Ext(input.Filename)), ".")
	updates := map[string]any{
		"name":        input.Filename,
		"size":        int64(len(input.Blob)),
		"type":        filetype,
		"suffix":      suffix,
		"source_type": input.SourceType,
		"progress":    float64(0),
	}
	if err := s.documentDAO.UpdateByID(ctx, dao.DB, doc.ID, updates); err != nil {
		return ExternalDocumentWriteResult{}, err
	}

	filename := input.Filename
	doc.Name = &filename
	doc.Size = int64(len(input.Blob))
	doc.Type = filetype
	doc.Suffix = suffix
	doc.SourceType = input.SourceType
	doc.Progress = 0

	if err := s.publishSyncDocument(ctx, doc, location); err != nil {
		return ExternalDocumentWriteResult{}, err
	}
	cleanupPreviewArtifacts(ctx, &previousSource)

	if err := s.updateExternalDocumentFile(ctx, kb, doc); err != nil {
		return ExternalDocumentWriteResult{}, err
	}

	// Always purge stale chunks/tasks/counters on content updates even when
	// AutoParse is false (CONTRACT-02 / UP-02). When AutoParse is true,
	// StartParseDocuments executes the same cleanup under lockDocumentParse
	// before enqueueing the replacement task.
	if !input.AutoParse {
		unlockParse := lockDocumentParse(doc.ID)
		clearErr := s.clearDocumentParseResults(ctx, doc, kb.TenantID, taskTerminalMessageSuperseded)
		unlockParse()
		if clearErr != nil {
			return ExternalDocumentWriteResult{}, clearErr
		}
	}

	if err := s.applyExternalMetadata(ctx, doc.ID, input.MetaFields, true); err != nil {
		return ExternalDocumentWriteResult{}, err
	}

	if input.AutoParse {
		if err := s.StartParseDocuments(parseCtx, doc, kb, StartParseOptions{RerunWithDelete: true, ContinueOnRequestCancel: true}); err != nil {
			return ExternalDocumentWriteResult{}, err
		}
	}

	if err := s.commitExternalContentHash(ctx, doc, contentHash); err != nil {
		return ExternalDocumentWriteResult{}, err
	}

	if previousSource.Location != nil && *previousSource.Location != "" && *previousSource.Location != location && strings.HasPrefix(*previousSource.Location, "sync/") {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupBatchTimeout)
		if rmErr := storage.RemoveBlob(cleanupCtx, storageImpl, kb.ID, *previousSource.Location); rmErr != nil {
			common.Warn(fmt.Sprintf("external upsert: failed to remove superseded blob %s/%s: %v", kb.ID, *previousSource.Location, rmErr))
		}
		cancel()
	}

	return ExternalDocumentWriteResult{
		DocumentID:     doc.ID,
		Created:        false,
		ParseTriggered: input.AutoParse,
	}, nil
}

func (s *DocumentService) commitExternalContentHash(ctx context.Context, doc *entity.Document, contentHash string) error {
	ackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupBatchTimeout)
	defer cancel()
	location := ""
	if doc.Location != nil {
		location = *doc.Location
	}
	result := dao.DB.WithContext(ackCtx).Model(&entity.Document{}).
		Where("id = ? AND location = ?", doc.ID, location).
		Updates(map[string]any{"content_hash": contentHash})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("external document %s changed before its fingerprint was committed", doc.ID)
	}
	doc.ContentHash = &contentHash
	return nil
}

func (s *DocumentService) applyExternalMetadata(ctx context.Context, docID string, metaFields map[string]any, clearWhenEmpty bool) error {
	if s.docEngine == nil || s.metadataSvc == nil {
		return nil
	}
	if len(metaFields) > 0 {
		return s.SetDocumentMetadata(ctx, docID, metaFields)
	}
	if clearWhenEmpty {
		return s.DeleteDocumentAllMetadata(ctx, docID)
	}
	return nil
}

func (s *DocumentService) updateExternalDocumentFile(ctx context.Context, kb *entity.Knowledgebase, doc *entity.Document) error {
	mappings, err := s.file2DocumentDAO.GetByDocumentID(ctx, dao.DB, doc.ID)
	if err != nil {
		return err
	}
	if len(mappings) == 0 || mappings[0].FileID == nil {
		kbFolder, folderErr := s.ensureKBFolder(ctx, kb, kb.TenantID)
		if folderErr != nil {
			return folderErr
		}
		return s.addFileFromKB(ctx, doc, kbFolder.ID, kb.TenantID, kbFolder.UserID)
	}

	name := ""
	if doc.Name != nil {
		name = *doc.Name
	}
	location := ""
	if doc.Location != nil {
		location = *doc.Location
	}
	return s.fileDAO.UpdateByID(ctx, dao.DB, *mappings[0].FileID, map[string]any{
		"name":     name,
		"location": location,
		"size":     doc.Size,
		"type":     doc.Type,
	})
}

func ensureExternalParseContext(ctx context.Context, kb *entity.Knowledgebase, userID, tenantID string) context.Context {
	if strings.TrimSpace(permission.UserIDFromContext(ctx)) != "" {
		return ctx
	}
	uid := strings.TrimSpace(userID)
	if uid == "" && kb != nil {
		uid = strings.TrimSpace(kb.CreatedBy)
		if uid == "" {
			uid = strings.TrimSpace(kb.UserID)
		}
	}
	tid := strings.TrimSpace(tenantID)
	if tid == "" && kb != nil {
		tid = strings.TrimSpace(kb.TenantID)
	}
	return permission.WithIdentity(ctx, uid, tid)
}
