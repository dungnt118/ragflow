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
	"errors"
	"fmt"
	"strings"
	gosync "sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/engine/types"
	"ragflow/internal/entity"
	extschema "ragflow/internal/ext/schema"
	"ragflow/internal/permission"
	"ragflow/internal/service"
	docsvc "ragflow/internal/service/document"
	"ragflow/internal/storage"
)

type recordingTaskPublisher struct {
	mu       gosync.Mutex
	messages []common.TaskMessage
}

func (p *recordingTaskPublisher) PublishTaskMessage(_ string, msg common.TaskMessage) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.messages = append(p.messages, msg)
	return nil
}

func (p *recordingTaskPublisher) Count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.messages)
}

type fakeSyncStorage struct {
	mu          gosync.Mutex
	objects     map[string][]byte
	putCalls    int
	removeCalls int
}

func newFakeSyncStorage() *fakeSyncStorage {
	return &fakeSyncStorage{objects: make(map[string][]byte)}
}

func (f *fakeSyncStorage) Type() string                  { return "fake_ext_sync_storage" }
func (f *fakeSyncStorage) Health(_ context.Context) bool { return true }
func (f *fakeSyncStorage) key(bucket, fnm string) string { return bucket + "/" + fnm }

func (f *fakeSyncStorage) Put(_ context.Context, bucket, fnm string, binary []byte, _ ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.putCalls++
	f.objects[f.key(bucket, fnm)] = append([]byte(nil), binary...)
	return nil
}

func (f *fakeSyncStorage) Get(_ context.Context, bucket, fnm string, _ ...string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.objects[f.key(bucket, fnm)]
	if !ok {
		return nil, errors.New("not found")
	}
	return append([]byte(nil), v...), nil
}

func (f *fakeSyncStorage) Remove(_ context.Context, bucket, fnm string, _ ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removeCalls++
	delete(f.objects, f.key(bucket, fnm))
	return nil
}

func (f *fakeSyncStorage) ObjExist(_ context.Context, bucket, fnm string, _ ...string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.objects[f.key(bucket, fnm)]
	return ok
}

func (f *fakeSyncStorage) ListObjects(_ context.Context, _ string, _ ...string) ([]string, error) {
	return nil, nil
}
func (f *fakeSyncStorage) GetPresignedURL(_ context.Context, _, _ string, _ time.Duration, _ ...string) (string, error) {
	return "", nil
}
func (f *fakeSyncStorage) BucketExists(_ context.Context, _ string) bool       { return true }
func (f *fakeSyncStorage) RemoveBucket(_ context.Context, _ string) error      { return nil }
func (f *fakeSyncStorage) RemoveEmptyBucket(_ context.Context, _ string) error { return nil }
func (f *fakeSyncStorage) ObjectExists(ctx context.Context, bucket, fnm string) (bool, error) {
	return f.ObjExist(ctx, bucket, fnm), nil
}
func (f *fakeSyncStorage) BucketExistsWithError(_ context.Context, _ string) (bool, error) {
	return true, nil
}
func (f *fakeSyncStorage) Copy(_ context.Context, srcBucket, srcPath, destBucket, destPath string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.objects[f.key(srcBucket, srcPath)]
	if !ok {
		return false
	}
	f.objects[f.key(destBucket, destPath)] = append([]byte(nil), v...)
	return true
}
func (f *fakeSyncStorage) Move(ctx context.Context, srcBucket, srcPath, destBucket, destPath string) bool {
	if !f.Copy(ctx, srcBucket, srcPath, destBucket, destPath) {
		return false
	}
	_ = f.Remove(ctx, srcBucket, srcPath)
	return true
}
func (f *fakeSyncStorage) Close() error { return nil }

func (f *fakeSyncStorage) PutCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.putCalls
}

func (f *fakeSyncStorage) ObjectCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.objects)
}

type fakeSyncDocEngine struct {
	mu                gosync.Mutex
	chunkStoreExists  bool
	updateMetaCalls   int
	lastUpdatedMeta   map[string]any
	deleteMetaCalls   int
	deleteChunksCalls int
	deletedChunkDocs  []string
}

func (e *fakeSyncDocEngine) CreateChunkStore(context.Context, string, string, int, string, string) error {
	return nil
}
func (e *fakeSyncDocEngine) InsertChunks(context.Context, []map[string]interface{}, string, string, string) ([]string, error) {
	return nil, nil
}
func (e *fakeSyncDocEngine) UpdateChunks(context.Context, map[string]interface{}, map[string]interface{}, string, string) error {
	return nil
}
func (e *fakeSyncDocEngine) DeleteChunks(_ context.Context, condition map[string]interface{}, _, _ string) (int64, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.deleteChunksCalls++
	if docID, ok := condition["doc_id"].(string); ok {
		e.deletedChunkDocs = append(e.deletedChunkDocs, docID)
	}
	return 1, nil
}
func (e *fakeSyncDocEngine) Search(_ context.Context, _ *types.SearchRequest) (*types.SearchResult, error) {
	return &types.SearchResult{}, nil
}
func (e *fakeSyncDocEngine) GetChunk(context.Context, string, string, []string) (interface{}, error) {
	return nil, nil
}
func (e *fakeSyncDocEngine) DropChunkStore(context.Context, string, string) error { return nil }
func (e *fakeSyncDocEngine) ChunkStoreExists(context.Context, string, string) (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.chunkStoreExists, nil
}
func (e *fakeSyncDocEngine) CreateMetadataStore(context.Context, string) error { return nil }
func (e *fakeSyncDocEngine) InsertMetadata(context.Context, []map[string]interface{}, string) ([]string, error) {
	return nil, nil
}
func (e *fakeSyncDocEngine) UpdateMetadata(_ context.Context, _, _ string, meta map[string]interface{}, _ string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.updateMetaCalls++
	cp := make(map[string]any, len(meta))
	for k, v := range meta {
		cp[k] = v
	}
	e.lastUpdatedMeta = cp
	return nil
}
func (e *fakeSyncDocEngine) DeleteMetadata(_ context.Context, _ map[string]interface{}, _ string) (int64, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.deleteMetaCalls++
	return 1, nil
}
func (e *fakeSyncDocEngine) DeleteMetadataKeys(context.Context, string, string, []string, string) error {
	return nil
}
func (e *fakeSyncDocEngine) DropMetadataStore(context.Context, string) error { return nil }
func (e *fakeSyncDocEngine) MetadataStoreExists(context.Context, string) (bool, error) {
	return true, nil
}
func (e *fakeSyncDocEngine) SearchMetadata(context.Context, *types.SearchMetadataRequest) (*types.SearchMetadataResult, error) {
	return &types.SearchMetadataResult{}, nil
}
func (e *fakeSyncDocEngine) IndexDocument(context.Context, string, string, interface{}) error {
	return nil
}
func (e *fakeSyncDocEngine) DeleteDocument(context.Context, string, string) error { return nil }
func (e *fakeSyncDocEngine) BulkIndex(context.Context, string, []interface{}) (interface{}, error) {
	return nil, nil
}
func (e *fakeSyncDocEngine) GetFields([]map[string]interface{}, []string) map[string]map[string]interface{} {
	return nil
}
func (e *fakeSyncDocEngine) GetAggregation([]map[string]interface{}, string) []map[string]interface{} {
	return nil
}
func (e *fakeSyncDocEngine) GetHighlight([]map[string]interface{}, []string, string) map[string]string {
	return nil
}
func (e *fakeSyncDocEngine) RunSQL(context.Context, string, string) ([]map[string]interface{}, error) {
	return nil, nil
}
func (e *fakeSyncDocEngine) GetChunkIDs([]map[string]interface{}) []string { return nil }
func (e *fakeSyncDocEngine) KNNScores(context.Context, []map[string]interface{}, []float64, int) (map[string]interface{}, error) {
	return nil, nil
}
func (e *fakeSyncDocEngine) GetScores(map[string]interface{}) map[string]float64 { return nil }
func (e *fakeSyncDocEngine) Ping(context.Context) error                          { return nil }
func (e *fakeSyncDocEngine) Close() error                                        { return nil }
func (e *fakeSyncDocEngine) GetType() string                                     { return "fake_sync_engine" }
func (e *fakeSyncDocEngine) SupportsPageRank() bool                              { return false }
func (e *fakeSyncDocEngine) FilterDocIdsByMetaPushdown(context.Context, *gorm.DB, []string, []map[string]interface{}, string) []string {
	return nil
}

type syncTestEnv struct {
	db        *gorm.DB
	store     *fakeSyncStorage
	docEngine *fakeSyncDocEngine
	publisher *recordingTaskPublisher
	docSvc    *docsvc.DocumentService
	svc       *Service
}

func setupExtSyncTestEnv(t *testing.T) *syncTestEnv {
	t.Helper()
	dsn := fmt.Sprintf("file:%s_%d?mode=memory&cache=shared&_pragma=busy_timeout(5000)", strings.ReplaceAll(t.Name(), "/", "_"), time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB(): %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	models := []any{
		&entity.Document{},
		&entity.Knowledgebase{},
		&entity.PipelineOperationLog{},
		&entity.Task{},
		&entity.IngestionTask{},
		&entity.IngestionTaskLog{},
		&entity.File2Document{},
		&entity.File{},
		&entity.User{},
		&entity.Tenant{},
		&entity.UserTenant{},
		&entity.Connector{},
		&entity.Connector2Kb{},
		&entity.TenantModelProvider{},
		&entity.TenantModelInstance{},
		&entity.TenantModel{},
		&entity.UserCanvas{},
		&entity.API4Conversation{},
	}
	if err := db.AutoMigrate(models...); err != nil {
		t.Fatalf("automigrate core tables: %v", err)
	}
	if err := extschema.EnsureCustomSchema(t.Context(), db); err != nil {
		t.Fatalf("EnsureCustomSchema: %v", err)
	}

	origDB := dao.DB
	dao.DB = db
	t.Cleanup(func() { dao.DB = origDB })

	store := newFakeSyncStorage()
	factory := storage.GetStorageFactory()
	origStorage := factory.GetStorage()
	factory.SetStorage(store)
	t.Cleanup(func() { factory.SetStorage(origStorage) })

	docEngine := &fakeSyncDocEngine{chunkStoreExists: true}
	publisher := &recordingTaskPublisher{}
	docSvc := docsvc.NewDocumentServiceWithExternalDeps(docEngine, publisher, func(context.Context, string) error { return nil })
	svc := NewService(docSvc, WithDB(db))

	seedTenantAndKB(t, db, "user-1", "tenant-1", "ds-1", string(entity.TenantPermissionTeam))

	return &syncTestEnv{
		db:        db,
		store:     store,
		docEngine: docEngine,
		publisher: publisher,
		docSvc:    docSvc,
		svc:       svc,
	}
}

func seedTenantAndKB(t *testing.T, db *gorm.DB, userID, tenantID, kbID, kbPerm string) {
	t.Helper()
	status := string(entity.StatusValid)
	_ = db.Create(&entity.User{ID: userID, Nickname: userID, Email: userID + "@example.com"}).Error
	_ = db.Create(&entity.Tenant{ID: tenantID, Name: strPtr(tenantID), Status: &status}).Error
	_ = db.Create(&entity.UserTenant{
		ID:       userID + "_" + tenantID,
		UserID:   userID,
		TenantID: tenantID,
		Role:     string(permission.RoleOwner),
		Status:   &status,
	}).Error
	kb := &entity.Knowledgebase{
		ID:         kbID,
		UserID:     userID,
		TenantID:   tenantID,
		Name:       "kb-" + kbID,
		EmbdID:     "embd-1",
		CreatedBy:  userID,
		Permission: kbPerm,
		Status:     &status,
	}
	if err := db.Create(kb).Error; err != nil {
		t.Fatalf("seed kb %s: %v", kbID, err)
	}
}

func actorCtx(userID, tenantID string) context.Context {
	return permission.WithIdentity(context.Background(), userID, tenantID)
}

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }

// UP-01: PUT #1 returns created (201), PUT #2 with same content & key-reordered meta returns unchanged (200) with 0 MinIO put & 0 re-parse.
func TestUpsertCreateThenUnchangedWithReorderedMeta(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	ctx := actorCtx("user-1", "tenant-1")

	md := "# Hướng dẫn thu phí dịch vụ\n\nQuy trình cập nhật kỳ thu."
	sha := ComputeContentSHA256(md)

	firstResp, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "doc-guide-01",
		Body: UpsertExternalDocumentRequest{
			SourceKey:       "doc-guide-01",
			SourceNamespace: "evidence_atlas_docgen",
			Filename:        "huong-dan-thu-phi.md",
			Title:           "Hướng dẫn thu phí",
			ContentMarkdown: strPtr(md),
			ContentSHA256:   sha,
			MetaFields: map[string]any{
				"source_origin": "EVIDENCE_ATLAS",
				"role_scope":    "bql,accountant",
				"nested":        map[string]any{"b": 2, "a": 1},
			},
			AutoParse: boolPtr(true),
		},
	})
	if err != nil {
		t.Fatalf("PUT #1 failed: %v", err)
	}
	if firstResp.Status != StatusCreated {
		t.Fatalf("PUT #1 status=%q, want %q", firstResp.Status, StatusCreated)
	}
	if !firstResp.ParseTriggered {
		t.Fatal("PUT #1 expected ParseTriggered=true")
	}
	if env.store.PutCalls() != 1 {
		t.Fatalf("PUT #1 putCalls=%d, want 1", env.store.PutCalls())
	}
	if env.publisher.Count() != 1 {
		t.Fatalf("PUT #1 published parse tasks=%d, want 1", env.publisher.Count())
	}
	if env.docEngine.updateMetaCalls != 1 {
		t.Fatalf("PUT #1 updateMetaCalls=%d, want 1", env.docEngine.updateMetaCalls)
	}

	// Second PUT: same content, logically identical meta_fields with reordered keys.
	secondResp, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "doc-guide-01",
		Body: UpsertExternalDocumentRequest{
			SourceKey:       "doc-guide-01",
			SourceNamespace: "evidence_atlas_docgen",
			Filename:        "huong-dan-thu-phi.md",
			ContentMarkdown: strPtr(md),
			ContentSHA256:   strings.ToUpper(sha),
			MetaFields: map[string]any{
				"nested":        map[string]any{"a": 1, "b": 2},
				"role_scope":    "bql,accountant",
				"source_origin": "EVIDENCE_ATLAS",
			},
			AutoParse: boolPtr(true),
		},
	})
	if err != nil {
		t.Fatalf("PUT #2 failed: %v", err)
	}
	if secondResp.Status != StatusUnchanged {
		t.Fatalf("PUT #2 status=%q, want %q", secondResp.Status, StatusUnchanged)
	}
	if secondResp.DocumentID != firstResp.DocumentID {
		t.Fatalf("PUT #2 docID=%q, want %q", secondResp.DocumentID, firstResp.DocumentID)
	}
	if secondResp.ParseTriggered {
		t.Fatal("PUT #2 expected ParseTriggered=false")
	}
	if env.store.PutCalls() != 1 {
		t.Fatalf("PUT #2 unexpectedly wrote to storage: putCalls=%d, want 1", env.store.PutCalls())
	}
	if env.publisher.Count() != 1 {
		t.Fatalf("PUT #2 unexpectedly re-enqueued parse: tasks=%d, want 1", env.publisher.Count())
	}
	if env.docEngine.updateMetaCalls != 1 {
		t.Fatalf("PUT #2 unexpectedly updated metadata: calls=%d, want 1", env.docEngine.updateMetaCalls)
	}
}

// UP-02: Meta-only calls SetDocumentMetadata (0 MinIO put, 0 re-parse); content change always purges old chunks even when auto_parse=false.
func TestUpsertMetaOnlyAndContentChangeAutoParseFalseAndTrue(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	ctx := actorCtx("user-1", "tenant-1")

	mdV1 := "# Version 1\nBody"
	created, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "doc-up02",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "atlas",
			Filename:        "doc.md",
			ContentMarkdown: strPtr(mdV1),
			MetaFields:      map[string]any{"role_scope": "bql"},
			AutoParse:       boolPtr(false),
		},
	})
	if err != nil || created.Status != StatusCreated {
		t.Fatalf("seed PUT failed: resp=%+v err=%v", created, err)
	}

	// Simulate existing parsed chunks & KB counters.
	if err := env.db.Model(&entity.Document{}).Where("id = ?", created.DocumentID).Updates(map[string]any{
		"chunk_num": 5,
		"token_num": 420,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := env.db.Model(&entity.Knowledgebase{}).Where("id = ?", "ds-1").Updates(map[string]any{
		"chunk_num": 5,
		"token_num": 420,
	}).Error; err != nil {
		t.Fatal(err)
	}

	// 2a: Metadata-only change -> SetDocumentMetadata called, 0 storage put, 0 parse, 0 chunk delete.
	metaResp, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "doc-up02",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "atlas",
			Filename:        "doc.md",
			ContentMarkdown: strPtr(mdV1),
			MetaFields:      map[string]any{"role_scope": "bql,accountant", "locale": "vi-VN"},
			AutoParse:       boolPtr(true),
		},
	})
	if err != nil {
		t.Fatalf("meta-only PUT failed: %v", err)
	}
	if metaResp.Status != StatusUpdated || metaResp.ParseTriggered {
		t.Fatalf("meta-only resp=%+v, want updated + parse_triggered=false", metaResp)
	}
	if env.store.PutCalls() != 1 {
		t.Fatalf("meta-only PUT wrote blob: putCalls=%d, want 1", env.store.PutCalls())
	}
	if env.publisher.Count() != 0 {
		t.Fatalf("meta-only PUT triggered parse: tasks=%d, want 0", env.publisher.Count())
	}
	if env.docEngine.updateMetaCalls != 2 {
		t.Fatalf("meta-only updateMetaCalls=%d, want 2", env.docEngine.updateMetaCalls)
	}
	if env.docEngine.deleteChunksCalls != 0 {
		t.Fatalf("meta-only unexpectedly deleted chunks: calls=%d", env.docEngine.deleteChunksCalls)
	}

	// 2a-clear: Clearing meta_fields to empty map deletes stored metadata with 0 storage put & 0 re-parse.
	clearMetaResp, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "doc-up02",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "atlas",
			Filename:        "doc.md",
			ContentMarkdown: strPtr(mdV1),
			MetaFields:      map[string]any{},
			AutoParse:       boolPtr(true),
		},
	})
	if err != nil || clearMetaResp.Status != StatusUpdated || clearMetaResp.ParseTriggered {
		t.Fatalf("meta-clear PUT resp=%+v err=%v, want updated + parse_triggered=false", clearMetaResp, err)
	}
	if env.store.PutCalls() != 1 || env.publisher.Count() != 0 || env.docEngine.deleteMetaCalls != 1 {
		t.Fatalf("meta-clear side effects: puts=%d tasks=%d deleteMeta=%d", env.store.PutCalls(), env.publisher.Count(), env.docEngine.deleteMetaCalls)
	}

	// 2b: Content change with auto_parse=false -> MUST clear old chunks & counters, 0 new parse task.
	mdV2 := "# Version 2\nUpdated body"
	contentFalseResp, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "doc-up02",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "atlas",
			Filename:        "doc.md",
			ContentMarkdown: strPtr(mdV2),
			MetaFields:      map[string]any{"role_scope": "bql,accountant"},
			AutoParse:       boolPtr(false),
		},
	})
	if err != nil {
		t.Fatalf("content change auto_parse=false failed: %v", err)
	}
	if contentFalseResp.Status != StatusUpdated || contentFalseResp.ParseTriggered {
		t.Fatalf("content change auto_parse=false resp=%+v", contentFalseResp)
	}
	if env.publisher.Count() != 0 {
		t.Fatalf("auto_parse=false triggered parse: tasks=%d, want 0", env.publisher.Count())
	}
	if env.docEngine.deleteChunksCalls == 0 {
		t.Fatal("content change with auto_parse=false MUST delete stale chunks")
	}
	var docAfter entity.Document
	if err := env.db.Where("id = ?", created.DocumentID).Take(&docAfter).Error; err != nil {
		t.Fatal(err)
	}
	if docAfter.ChunkNum != 0 || docAfter.TokenNum != 0 {
		t.Fatalf("expected document counters cleared on content update, got chunk=%d token=%d", docAfter.ChunkNum, docAfter.TokenNum)
	}
	var kbAfter entity.Knowledgebase
	if err := env.db.Where("id = ?", "ds-1").Take(&kbAfter).Error; err != nil {
		t.Fatal(err)
	}
	if kbAfter.ChunkNum != 0 || kbAfter.TokenNum != 0 {
		t.Fatalf("expected KB counters decremented on content update, got chunk=%d token=%d", kbAfter.ChunkNum, kbAfter.TokenNum)
	}
	// Superseded blob should be cleaned up so only 1 blob remains.
	if env.store.ObjectCount() != 1 {
		t.Fatalf("expected superseded blob removed, remaining objects=%d", env.store.ObjectCount())
	}

	// 2c: Content change with auto_parse=true -> clears old chunks AND enqueues parse task.
	prevDeletes := env.docEngine.deleteChunksCalls
	mdV3 := "# Version 3\nReparse body"
	contentTrueResp, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "doc-up02",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "atlas",
			Filename:        "doc.md",
			ContentMarkdown: strPtr(mdV3),
			MetaFields:      map[string]any{"role_scope": "bql,accountant"},
			AutoParse:       boolPtr(true),
		},
	})
	if err != nil {
		t.Fatalf("content change auto_parse=true failed: %v", err)
	}
	if contentTrueResp.Status != StatusUpdated || !contentTrueResp.ParseTriggered {
		t.Fatalf("content change auto_parse=true resp=%+v", contentTrueResp)
	}
	if env.docEngine.deleteChunksCalls <= prevDeletes {
		t.Fatalf("expected auto_parse=true rerun to clear prior chunks: before=%d after=%d", prevDeletes, env.docEngine.deleteChunksCalls)
	}
	if env.publisher.Count() != 1 {
		t.Fatalf("expected 1 parse task published, got %d", env.publisher.Count())
	}

	// 2d: Running ingestion task blocks content replacement safely (no false unchanged/commit).
	if err := env.db.Model(&entity.IngestionTask{}).Where("document_id = ?", created.DocumentID).Update("status", common.RUNNING).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "doc-up02",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "atlas",
			Filename:        "doc.md",
			ContentMarkdown: strPtr("# Version 4\nWhile running"),
			MetaFields:      map[string]any{"role_scope": "bql,accountant"},
			AutoParse:       boolPtr(false),
		},
	}); err == nil {
		t.Fatal("expected content update while task is RUNNING to return error")
	}
}

// UP-03: 10 concurrent goroutines calling PUT on the same key create at most 1 document with 0 duplicate-key errors.
func TestUpsertConcurrentSameKeySerializesWithoutDuplicateError(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	ctx := actorCtx("user-1", "tenant-1")

	const workers = 10
	var wg gosync.WaitGroup
	results := make([]*UpsertExternalDocumentResponse, workers)
	errs := make([]error, workers)

	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			results[idx], errs[idx] = env.svc.Upsert(ctx, UpsertExternalDocumentInput{
				DatasetID:     "ds-1",
				PathSourceKey: "concurrent-key-01",
				Body: UpsertExternalDocumentRequest{
					SourceNamespace: "evidence_atlas_docgen",
					Filename:        "concurrent.md",
					ContentMarkdown: strPtr("# Concurrent upsert\nIdentical body"),
					MetaFields:      map[string]any{"batch": "race"},
					AutoParse:       boolPtr(false),
				},
			})
		}(i)
	}
	close(start)
	wg.Wait()

	createdCount := 0
	unchangedCount := 0
	var firstDocID string
	for i := 0; i < workers; i++ {
		if errs[i] != nil {
			t.Fatalf("goroutine %d returned error: %v", i, errs[i])
		}
		if results[i] == nil {
			t.Fatalf("goroutine %d returned nil response", i)
		}
		if firstDocID == "" {
			firstDocID = results[i].DocumentID
		} else if results[i].DocumentID != firstDocID {
			t.Fatalf("goroutine %d docID=%q != %q", i, results[i].DocumentID, firstDocID)
		}
		switch results[i].Status {
		case StatusCreated:
			createdCount++
		case StatusUnchanged:
			unchangedCount++
		default:
			t.Fatalf("goroutine %d unexpected status=%q", i, results[i].Status)
		}
	}

	if createdCount != 1 || unchangedCount != workers-1 {
		t.Fatalf("created=%d unchanged=%d, want 1 and %d", createdCount, unchangedCount, workers-1)
	}

	var docCount int64
	if err := env.db.Model(&entity.Document{}).Where("kb_id = ?", "ds-1").Count(&docCount).Error; err != nil {
		t.Fatal(err)
	}
	if docCount != 1 {
		t.Fatalf("documents in DB=%d, want 1", docCount)
	}

	var mapCount int64
	if err := env.db.Model(&extschema.ExternalDocumentSyncMap{}).Where("dataset_id = ?", "ds-1").Count(&mapCount).Error; err != nil {
		t.Fatal(err)
	}
	if mapCount != 1 {
		t.Fatalf("sync map rows in DB=%d, want 1", mapCount)
	}
}

// UP-04: Validation boundaries & filename sanitization against path traversal.
func TestValidationAndFilenameSanitization(t *testing.T) {
	if got := SanitizeExternalFilename("../../etc/passwd", "", "fallback"); got != "passwd.md" {
		t.Fatalf("SanitizeExternalFilename(../../etc/passwd) = %q, want passwd.md", got)
	}
	if got := SanitizeExternalFilename(`..\..\windows\win.ini`, "", "fallback"); got != "win.ini.md" {
		t.Fatalf("SanitizeExternalFilename(windows traversal) = %q, want win.ini.md", got)
	}
	if got := SanitizeExternalFilename("../../..", "Quy trình BQL", "key-1"); strings.ContainsAny(got, `/\`) || strings.Contains(got, "..") || !strings.HasSuffix(got, ".md") {
		t.Fatalf("SanitizeExternalFilename(traversal fallback) = %q, expected safe .md", got)
	}

	validMD := "# Hello"
	validSHA := ComputeContentSHA256(validMD)

	invalidCases := []struct {
		name string
		in   UpsertExternalDocumentInput
	}{
		{
			name: "body source_key mismatches path",
			in: UpsertExternalDocumentInput{
				DatasetID:     "ds-1",
				PathSourceKey: "path-key",
				Body: UpsertExternalDocumentRequest{
					SourceKey:       "other-key",
					ContentMarkdown: strPtr(validMD),
				},
			},
		},
		{
			name: "source_key exceeds 255 bytes",
			in: UpsertExternalDocumentInput{
				DatasetID:     "ds-1",
				PathSourceKey: strings.Repeat("k", 256),
				Body: UpsertExternalDocumentRequest{
					ContentMarkdown: strPtr(validMD),
				},
			},
		},
		{
			name: "source_namespace exceeds 96 bytes",
			in: UpsertExternalDocumentInput{
				DatasetID:     "ds-1",
				PathSourceKey: "ok-key",
				Body: UpsertExternalDocumentRequest{
					SourceNamespace: strings.Repeat("n", 97),
					ContentMarkdown: strPtr(validMD),
				},
			},
		},
		{
			name: "source_namespace contains slash",
			in: UpsertExternalDocumentInput{
				DatasetID:     "ds-1",
				PathSourceKey: "ok-key",
				Body: UpsertExternalDocumentRequest{
					SourceNamespace: "bad/ns",
					ContentMarkdown: strPtr(validMD),
				},
			},
		},
		{
			name: "connector_id exceeds 64 bytes",
			in: UpsertExternalDocumentInput{
				DatasetID:     "ds-1",
				PathSourceKey: "ok-key",
				Body: UpsertExternalDocumentRequest{
					ConnectorID:     strPtr(strings.Repeat("c", 65)),
					ContentMarkdown: strPtr(validMD),
				},
			},
		},
		{
			name: "content_sha256 mismatch",
			in: UpsertExternalDocumentInput{
				DatasetID:     "ds-1",
				PathSourceKey: "ok-key",
				Body: UpsertExternalDocumentRequest{
					ContentMarkdown: strPtr(validMD),
					ContentSHA256:   strings.Repeat("0", 64),
				},
			},
		},
		{
			name: "content_sha256 malformed",
			in: UpsertExternalDocumentInput{
				DatasetID:     "ds-1",
				PathSourceKey: "ok-key",
				Body: UpsertExternalDocumentRequest{
					ContentMarkdown: strPtr(validMD),
					ContentSHA256:   validSHA[:10],
				},
			},
		},
		{
			name: "content_sha256 whitespace only",
			in: UpsertExternalDocumentInput{
				DatasetID:     "ds-1",
				PathSourceKey: "ok-key",
				Body: UpsertExternalDocumentRequest{
					ContentMarkdown: strPtr(validMD),
					ContentSHA256:   "   ",
				},
			},
		},
		{
			name: "missing content_markdown",
			in: UpsertExternalDocumentInput{
				DatasetID:     "ds-1",
				PathSourceKey: "ok-key",
				Body:          UpsertExternalDocumentRequest{},
			},
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validateAndNormalizeUpsert(tc.in)
			var valErr *ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("expected *ValidationError, got %v", err)
			}
		})
	}
}

// UP-06: RestAPIConnector coexistence converges DocumentID via DocumentIDResolver + connector2kb verification.
func TestUpsertConnectorCoexistenceAndValidation(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	ctx := actorCtx("user-1", "tenant-1")

	// Seed linked rest_api connector in tenant-1.
	linkedConn := entity.Connector{
		ID:        "conn-rest-1",
		UserID:    "user-1",
		TenantID:  "tenant-1",
		Name:      "Atlas Feed 1",
		Source:    "rest_api",
		InputType: "poll",
		Config:    entity.ConnectorConfig{},
		Status:    "schedule",
	}
	if err := env.db.Create(&linkedConn).Error; err != nil {
		t.Fatal(err)
	}
	if err := env.db.Create(&entity.Connector2Kb{
		ID:          "c2k-1",
		ConnectorID: linkedConn.ID,
		KbID:        "ds-1",
		AutoParse:   "1",
	}).Error; err != nil {
		t.Fatal(err)
	}

	// Unlinked connector in same tenant.
	unlinkedConn := entity.Connector{
		ID:        "conn-unlinked",
		UserID:    "user-1",
		TenantID:  "tenant-1",
		Name:      "Unlinked",
		Source:    "rest_api",
		InputType: "poll",
		Config:    entity.ConnectorConfig{},
		Status:    "schedule",
	}
	if err := env.db.Create(&unlinkedConn).Error; err != nil {
		t.Fatal(err)
	}

	// Foreign-tenant connector.
	foreignConn := entity.Connector{
		ID:        "conn-foreign",
		UserID:    "user-2",
		TenantID:  "tenant-2",
		Name:      "Foreign",
		Source:    "rest_api",
		InputType: "poll",
		Config:    entity.ConnectorConfig{},
		Status:    "schedule",
	}
	if err := env.db.Create(&foreignConn).Error; err != nil {
		t.Fatal(err)
	}

	// 6a: Unlinked connector -> ValidationError (400).
	_, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "atlas-doc-1",
		Body: UpsertExternalDocumentRequest{
			ConnectorID:     strPtr("conn-unlinked"),
			ContentMarkdown: strPtr("# Body"),
		},
	})
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("unlinked connector expected ValidationError, got %v", err)
	}

	// 6b: Foreign-tenant connector -> ConnectorForbiddenError (403).
	_, err = env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "atlas-doc-1",
		Body: UpsertExternalDocumentRequest{
			ConnectorID:     strPtr("conn-foreign"),
			ContentMarkdown: strPtr("# Body"),
		},
	})
	var forbErr *ConnectorForbiddenError
	if !errors.As(err, &forbErr) {
		t.Fatalf("foreign connector expected ConnectorForbiddenError, got %v", err)
	}

	// 6c: Linked rest_api connector converges exact ID with RestAPIConnector + DocumentIDResolver.
	sourceKey := "atlas-doc-100"
	expectedSourceID := service.Hash128("rest_api:" + sourceKey)
	expectedSourceType := service.SourceType("rest_api", linkedConn.ID)
	expectedDocID := service.Hash128("ds-1:" + linkedConn.ID + ":" + expectedSourceID)
	md := "# Shared Atlas Document\nContent identical between Pull and Push."

	resp, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: sourceKey,
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "evidence_atlas_docgen",
			ConnectorID:     strPtr(linkedConn.ID),
			Filename:        "shared.md",
			ContentMarkdown: strPtr(md),
			MetaFields:      map[string]any{"source_origin": "EVIDENCE_ATLAS"},
			AutoParse:       boolPtr(false),
		},
	})
	if err != nil {
		t.Fatalf("linked connector PUT failed: %v", err)
	}
	if resp.Status != StatusCreated || resp.DocumentID != expectedDocID {
		t.Fatalf("got status=%q docID=%q, want created + %q", resp.Status, resp.DocumentID, expectedDocID)
	}

	// Verify RestAPIConnector's DocumentIDResolver sees the exact document and matching xxh3 fingerprint.
	resolver := service.NewDocumentIDResolver(service.NewGormDocumentStore())
	resolved, err := resolver.Resolve(ctx, "ds-1", linkedConn.ID, expectedSourceType, expectedSourceID)
	if err != nil {
		t.Fatalf("resolver.Resolve failed: %v", err)
	}
	if resolved.DocID != expectedDocID {
		t.Fatalf("resolved.DocID=%q, want %q", resolved.DocID, expectedDocID)
	}
	if resolved.StoredFingerprint != xxh3Hex([]byte(md)) {
		t.Fatalf("resolved.StoredFingerprint=%q, want xxh3 %q", resolved.StoredFingerprint, xxh3Hex([]byte(md)))
	}

	// 6d: Reverse direction — document pre-created by RestAPIConnector (legacy ID) without sync map row.
	legacyKey := "atlas-legacy-200"
	legacySourceID := service.Hash128("rest_api:" + legacyKey)
	legacyDocID := service.Hash128(linkedConn.ID + ":" + legacySourceID)
	legacyMD := "# Pre-existing RestAPI Pull doc"
	legacyHash := xxh3Hex([]byte(legacyMD))
	legacyName := "legacy.md"
	legacyLoc := "sync/rest_api/legacy.md"
	status := "1"
	if err := env.db.Create(&entity.Document{
		ID:           legacyDocID,
		KbID:         "ds-1",
		UserID:       "user-1",
		CreatedBy:    "user-1",
		ParserID:     "naive",
		ParserConfig: entity.JSONMap{},
		SourceType:   expectedSourceType,
		Type:         "doc",
		Name:         &legacyName,
		Location:     &legacyLoc,
		ContentHash:  &legacyHash,
		Suffix:       "md",
		Status:       &status,
	}).Error; err != nil {
		t.Fatal(err)
	}

	putCallsBefore := env.store.PutCalls()
	convergeResp, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: legacyKey,
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "evidence_atlas_docgen",
			ConnectorID:     strPtr(linkedConn.ID),
			Filename:        "legacy.md",
			ContentMarkdown: strPtr(legacyMD),
			MetaFields:      map[string]any{"synced_via": "upsert_api"},
			AutoParse:       boolPtr(true),
		},
	})
	if err != nil {
		t.Fatalf("converge PUT on legacy RestAPI doc failed: %v", err)
	}
	if convergeResp.DocumentID != legacyDocID {
		t.Fatalf("converge docID=%q, want legacy %q", convergeResp.DocumentID, legacyDocID)
	}
	if convergeResp.Status != StatusUpdated || convergeResp.ParseTriggered {
		t.Fatalf("converge resp=%+v, want updated + parse_triggered=false (same blob)", convergeResp)
	}
	if env.store.PutCalls() != putCallsBefore {
		t.Fatalf("converge PUT unexpectedly rewrote identical blob: before=%d after=%d", putCallsBefore, env.store.PutCalls())
	}

	var docCount int64
	if err := env.db.Model(&entity.Document{}).Where("kb_id = ? AND source_type = ?", "ds-1", expectedSourceType).Count(&docCount).Error; err != nil {
		t.Fatal(err)
	}
	if docCount != 2 {
		t.Fatalf("expected 2 converged documents (no duplicates), got %d", docCount)
	}

	// 6e: Switching an existing standalone external key onto a linked connector cleans up the old standalone document (0 orphan duplicates).
	switchKey := "atlas-switch-300"
	standaloneResp, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: switchKey,
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "evidence_atlas_docgen",
			Filename:        "switch.md",
			ContentMarkdown: strPtr("# Standalone first"),
			AutoParse:       boolPtr(false),
		},
	})
	if err != nil || standaloneResp.Status != StatusCreated {
		t.Fatalf("standalone PUT failed: resp=%+v err=%v", standaloneResp, err)
	}
	attachedResp, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: switchKey,
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "evidence_atlas_docgen",
			ConnectorID:     strPtr(linkedConn.ID),
			Filename:        "switch.md",
			ContentMarkdown: strPtr("# Standalone first"),
			AutoParse:       boolPtr(false),
		},
	})
	if err != nil {
		t.Fatalf("attach connector PUT failed: %v", err)
	}
	if attachedResp.DocumentID == standaloneResp.DocumentID {
		t.Fatalf("expected connector-converged document ID distinct from standalone ID %q", standaloneResp.DocumentID)
	}
	var oldDocCount int64
	if err := env.db.Model(&entity.Document{}).Where("id = ?", standaloneResp.DocumentID).Count(&oldDocCount).Error; err != nil {
		t.Fatal(err)
	}
	if oldDocCount != 0 {
		t.Fatalf("expected superseded standalone document %s to be cleaned up, remaining=%d", standaloneResp.DocumentID, oldDocCount)
	}
}

// UP-07: Manually deleted document leaves dangling sync map row -> PUT recreates (created), DELETE cleans map row (200).
func TestDanglingSyncMapRowRecoveryOnPutAndDelete(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	ctx := actorCtx("user-1", "tenant-1")

	md := "# Resilient document"
	created, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "dangling-key",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "atlas",
			Filename:        "resilient.md",
			ContentMarkdown: strPtr(md),
			MetaFields:      map[string]any{"tag": "v1"},
			AutoParse:       boolPtr(false),
		},
	})
	if err != nil || created.Status != StatusCreated {
		t.Fatalf("seed PUT failed: resp=%+v err=%v", created, err)
	}

	// Manually delete document row leaving dangling row in external_document_sync_map.
	if err := env.db.Where("id = ?", created.DocumentID).Delete(&entity.Document{}).Error; err != nil {
		t.Fatal(err)
	}

	// PUT with identical payload must NOT falsely return unchanged; it must recreate the document.
	recreated, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "dangling-key",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "atlas",
			Filename:        "resilient.md",
			ContentMarkdown: strPtr(md),
			MetaFields:      map[string]any{"tag": "v1"},
			AutoParse:       boolPtr(false),
		},
	})
	if err != nil {
		t.Fatalf("recreate PUT failed: %v", err)
	}
	if recreated.Status != StatusCreated {
		t.Fatalf("recreate PUT status=%q, want %q", recreated.Status, StatusCreated)
	}
	var doc entity.Document
	if err := env.db.Where("id = ?", recreated.DocumentID).Take(&doc).Error; err != nil {
		t.Fatalf("recreated document missing from DB: %v", err)
	}

	// Delete document row manually again, then call DELETE -> must clean dangling map row and return 200 not_found_idempotent.
	if err := env.db.Where("id = ?", recreated.DocumentID).Delete(&entity.Document{}).Error; err != nil {
		t.Fatal(err)
	}
	delResp, err := env.svc.Delete(ctx, DeleteExternalDocumentInput{
		DatasetID:       "ds-1",
		PathSourceKey:   "dangling-key",
		SourceNamespace: "atlas",
	})
	if err != nil {
		t.Fatalf("dangling DELETE failed: %v", err)
	}
	if delResp.Status != StatusNotFoundIdempotent {
		t.Fatalf("dangling DELETE status=%q, want %q", delResp.Status, StatusNotFoundIdempotent)
	}
	var remaining int64
	if err := env.db.Model(&extschema.ExternalDocumentSyncMap{}).
		Where("dataset_id = ? AND source_namespace = ? AND source_key = ?", "ds-1", "atlas", "dangling-key").
		Count(&remaining).Error; err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("dangling sync map row was not cleaned up: remaining=%d", remaining)
	}
}

// UP-08: DELETE purges document, chunks, metadata, file links, MinIO blob, and sync map row; repeat & unknown key return not_found_idempotent.
func TestDeleteIdempotentFullCleanup(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	ctx := actorCtx("user-1", "tenant-1")

	created, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "del-key-01",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "evidence_atlas_docgen",
			Filename:        "to-delete.md",
			ContentMarkdown: strPtr("# Delete me"),
			MetaFields:      map[string]any{"k": "v"},
			AutoParse:       boolPtr(false),
		},
	})
	if err != nil || created.Status != StatusCreated {
		t.Fatalf("seed PUT failed: %+v err=%v", created, err)
	}
	if env.store.ObjectCount() != 1 {
		t.Fatalf("expected 1 stored blob before delete, got %d", env.store.ObjectCount())
	}

	// First DELETE removes all assets.
	del1, err := env.svc.Delete(ctx, DeleteExternalDocumentInput{
		DatasetID:       "ds-1",
		PathSourceKey:   "del-key-01",
		SourceNamespace: "evidence_atlas_docgen",
	})
	if err != nil {
		t.Fatalf("DELETE #1 failed: %v", err)
	}
	if del1.Status != StatusDeleted || del1.DocumentID != created.DocumentID {
		t.Fatalf("DELETE #1 resp=%+v, want deleted + docID=%q", del1, created.DocumentID)
	}

	var docCount, mapCount, f2dCount int64
	_ = env.db.Model(&entity.Document{}).Where("id = ?", created.DocumentID).Count(&docCount).Error
	_ = env.db.Model(&extschema.ExternalDocumentSyncMap{}).Where("dataset_id = ? AND source_key = ?", "ds-1", "del-key-01").Count(&mapCount).Error
	_ = env.db.Model(&entity.File2Document{}).Where("document_id = ?", created.DocumentID).Count(&f2dCount).Error
	if docCount != 0 || mapCount != 0 || f2dCount != 0 {
		t.Fatalf("leftover DB rows after DELETE: docs=%d maps=%d f2d=%d", docCount, mapCount, f2dCount)
	}
	if env.store.ObjectCount() != 0 {
		t.Fatalf("leftover MinIO blobs after DELETE: %d", env.store.ObjectCount())
	}
	if env.docEngine.deleteChunksCalls == 0 {
		t.Fatal("expected docEngine.DeleteChunks to be called during DELETE")
	}
	if env.docEngine.deleteMetaCalls == 0 {
		t.Fatal("expected docEngine.DeleteMetadata to be called during DELETE")
	}

	// Second DELETE on same key -> not_found_idempotent.
	del2, err := env.svc.Delete(ctx, DeleteExternalDocumentInput{
		DatasetID:       "ds-1",
		PathSourceKey:   "del-key-01",
		SourceNamespace: "evidence_atlas_docgen",
	})
	if err != nil || del2.Status != StatusNotFoundIdempotent {
		t.Fatalf("DELETE #2 resp=%+v err=%v, want not_found_idempotent", del2, err)
	}

	// DELETE on unknown key -> not_found_idempotent.
	delUnknown, err := env.svc.Delete(ctx, DeleteExternalDocumentInput{
		DatasetID:       "ds-1",
		PathSourceKey:   "never-existed-key",
		SourceNamespace: "evidence_atlas_docgen",
	})
	if err != nil || delUnknown.Status != StatusNotFoundIdempotent {
		t.Fatalf("DELETE unknown resp=%+v err=%v, want not_found_idempotent", delUnknown, err)
	}
}

// INV-4: Verify explicit GORM parameter binding and MySQL ON DUPLICATE KEY UPDATE via DryRun.
func TestExplicitGORMParameterBindingAndMySQLOnConflictDryRun(t *testing.T) {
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

	const uuidDatasetID = "88b17c7a-ds-uuid"
	var row extschema.ExternalDocumentSyncMap
	selectTx := querySyncMapByCompositeKey(mysqlDB, uuidDatasetID, "evidence_atlas_docgen", "doc/key-1", &row)
	if selectTx.Error != nil {
		t.Fatalf("dry-run select err: %v", selectTx.Error)
	}
	selectSQL := selectTx.Statement.SQL.String()
	if !strings.Contains(selectSQL, "WHERE dataset_id = ? AND source_namespace = ? AND source_key = ?") {
		t.Fatalf("expected explicit placeholders in select SQL, got: %s", selectSQL)
	}
	if strings.Contains(selectSQL, uuidDatasetID) {
		t.Fatalf("dataset_id leaked raw into SQL: %s", selectSQL)
	}

	upsertRow := extschema.ExternalDocumentSyncMap{
		ID:               "88b17c7a-map-id",
		DatasetID:        uuidDatasetID,
		SourceNamespace:  "evidence_atlas_docgen",
		SourceKey:        "doc/key-1",
		DocumentID:       "88b17c7a-doc-id",
		ContentSHA256:    strings.Repeat("a", 64),
		MetaFieldsSHA256: strings.Repeat("b", 64),
		CreateTime:       1735430400000,
		UpdateTime:       1735430400000,
	}
	upsertTx := upsertSyncMapQuery(mysqlDB, &upsertRow)
	if upsertTx.Error != nil {
		t.Fatalf("dry-run upsert err: %v", upsertTx.Error)
	}
	upsertSQL := upsertTx.Statement.SQL.String()
	if !strings.Contains(upsertSQL, "ON DUPLICATE KEY UPDATE") {
		t.Fatalf("expected MySQL ON DUPLICATE KEY UPDATE, got: %s", upsertSQL)
	}
}

// AI-RETRO-1B-03b: Verify resolveMaxUpsertBodyBytes clamping and service-level content_markdown ceiling.
func TestResolveMaxUpsertBodyBytesAndContentLimit(t *testing.T) {
	// Explicit positive override takes precedence over env.
	t.Setenv(EnvExternalUpsertMaxBodyBytes, "999999999")
	if got := resolveMaxUpsertBodyBytes(4096); got != 4096 {
		t.Fatalf("override=%d, want 4096", got)
	}

	cases := []struct {
		name string
		env  string
		want int64
	}{
		{"invalid fallback", "not-a-number", DefaultMaxUpsertBodyBytes},
		{"zero fallback", "0", DefaultMaxUpsertBodyBytes},
		{"negative fallback", "-10", DefaultMaxUpsertBodyBytes},
		{"clamp low", "1024", MinMaxUpsertBodyBytes},
		{"clamp high", "999999999", MaxAllowedUpsertBodyBytes},
		{"valid mid", "1048576", 1048576},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(EnvExternalUpsertMaxBodyBytes, tc.env)
			if got := resolveMaxUpsertBodyBytes(0); got != tc.want {
				t.Fatalf("env=%q got=%d, want %d", tc.env, got, tc.want)
			}
		})
	}

	_, err := validateAndNormalizeUpsertWithLimit(UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "k-large",
		Body: UpsertExternalDocumentRequest{
			ContentMarkdown: strPtr(strings.Repeat("a", 300)),
		},
	}, 256)
	var tooLarge *PayloadTooLargeError
	if !errors.As(err, &tooLarge) {
		t.Fatalf("expected *PayloadTooLargeError, got %v", err)
	}
}
