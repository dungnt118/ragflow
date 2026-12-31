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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	"ragflow/internal/entity"
	extschema "ragflow/internal/ext/schema"
	docsvc "ragflow/internal/service/document"
)

func putBusyFixture(t *testing.T, env *syncTestEnv, connectorID *string, content string, autoParse bool) (*UpsertExternalDocumentResponse, error) {
	t.Helper()
	return env.svc.Upsert(actorCtx("user-1", "tenant-1"), UpsertExternalDocumentInput{
		DatasetID:     "ds-1",
		PathSourceKey: "busy-key",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "atlas",
			ConnectorID:     connectorID,
			Filename:        "busy.md",
			ContentMarkdown: strPtr(content),
			AutoParse:       boolPtr(autoParse),
		},
	})
}

func setBusyTask(t *testing.T, env *syncTestEnv, docID, status string) {
	t.Helper()
	res := env.db.Model(&entity.IngestionTask{}).Where("document_id = ?", docID).Update("status", status)
	if res.Error != nil || res.RowsAffected != 1 {
		t.Fatalf("set task status %s: rows=%d err=%v", status, res.RowsAffected, res.Error)
	}
}

func countRows(t *testing.T, env *syncTestEnv, model any, query string, args ...any) int64 {
	t.Helper()
	var count int64
	if err := env.db.Model(model).Where(query, args...).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	return count
}

func TestDeleteWhileTaskActiveIsRejectedWithoutChanges(t *testing.T) {
	for _, status := range []string{common.RUNNING, common.STOPPING} {
		t.Run(status, func(t *testing.T) {
			env := setupExtSyncTestEnv(t)
			ctx := actorCtx("user-1", "tenant-1")
			created, err := putBusyFixture(t, env, nil, "# Body", true)
			if err != nil {
				t.Fatal(err)
			}
			setBusyTask(t, env, created.DocumentID, status)
			chunkDeletes := env.docEngine.deleteChunksCalls
			in := DeleteExternalDocumentInput{DatasetID: "ds-1", PathSourceKey: "busy-key", SourceNamespace: "atlas"}

			_, err = env.svc.Delete(ctx, in)
			var busy *DocumentBusyError
			if !errors.As(err, &busy) || busy.DocumentID != created.DocumentID || busy.TaskStatus != status {
				t.Fatalf("DELETE error = %v, want DocumentBusyError", err)
			}
			if env.docEngine.deleteChunksCalls != chunkDeletes ||
				countRows(t, env, &entity.Document{}, "id = ?", created.DocumentID) != 1 ||
				countRows(t, env, &entity.IngestionTask{}, "document_id = ? AND status = ?", created.DocumentID, status) != 1 ||
				countRows(t, env, &extschema.ExternalDocumentSyncMap{}, "document_id = ?", created.DocumentID) != 1 {
				t.Fatal("a rejected DELETE changed the document, its task, chunks or sync map row")
			}

			setBusyTask(t, env, created.DocumentID, common.COMPLETED)
			deleted, err := env.svc.Delete(ctx, in)
			if err != nil || deleted.Status != StatusDeleted {
				t.Fatalf("retry after the task ended = %+v, %v", deleted, err)
			}
			if env.docEngine.deleteChunksCalls <= chunkDeletes ||
				countRows(t, env, &entity.Document{}, "id = ?", created.DocumentID) != 0 ||
				countRows(t, env, &entity.IngestionTask{}, "document_id = ?", created.DocumentID) != 0 ||
				countRows(t, env, &extschema.ExternalDocumentSyncMap{}, "document_id = ?", created.DocumentID) != 0 {
				t.Fatal("the retried DELETE left data behind")
			}
		})
	}
}

func TestPutWhileTaskActiveLeavesDocumentUntouched(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	created, err := putBusyFixture(t, env, nil, "# Version 1", true)
	if err != nil {
		t.Fatal(err)
	}
	setBusyTask(t, env, created.DocumentID, common.RUNNING)
	var before, after entity.Document
	if err := env.db.Where("id = ?", created.DocumentID).Take(&before).Error; err != nil {
		t.Fatal(err)
	}
	blobs := env.store.ObjectCount()

	_, err = putBusyFixture(t, env, nil, "# Version 2", true)
	var busy *DocumentBusyError
	if !errors.As(err, &busy) {
		t.Fatalf("PUT error = %v, want DocumentBusyError", err)
	}
	if err := env.db.Where("id = ?", created.DocumentID).Take(&after).Error; err != nil {
		t.Fatal(err)
	}
	if *after.Location != *before.Location || *after.ContentHash != *before.ContentHash || env.store.ObjectCount() != blobs {
		t.Fatal("a rejected PUT changed the document or stored a blob")
	}
}

func TestPutMovingKeyWaitsForPreviousDocumentTask(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	seedLinkedRestConnector(t, env, "conn-busy")
	first, err := putBusyFixture(t, env, nil, "# Body", true)
	if err != nil {
		t.Fatal(err)
	}
	setBusyTask(t, env, first.DocumentID, common.RUNNING)

	_, err = putBusyFixture(t, env, strPtr("conn-busy"), "# Body", true)
	var busy *DocumentBusyError
	if !errors.As(err, &busy) || busy.DocumentID != first.DocumentID {
		t.Fatalf("PUT error = %v, want DocumentBusyError for %s", err, first.DocumentID)
	}
	if n := countRows(t, env, &entity.Document{}, "kb_id = ?", "ds-1"); n != 1 {
		t.Fatalf("documents after the rejected move = %d, want 1", n)
	}

	setBusyTask(t, env, first.DocumentID, common.COMPLETED)
	moved, err := putBusyFixture(t, env, strPtr("conn-busy"), "# Body", true)
	if err != nil || moved.DocumentID == first.DocumentID {
		t.Fatalf("retried move = %+v, %v", moved, err)
	}
	if countRows(t, env, &entity.Document{}, "id = ?", first.DocumentID) != 0 ||
		countRows(t, env, &entity.Document{}, "kb_id = ?", "ds-1") != 1 {
		t.Fatal("the previous document outlived the move")
	}
}

// racingBackend runs a hook while the wrapped operation is under way, as another
// worker or request would.
type racingBackend struct {
	ExternalDocumentBackend
	beforeWrite, afterWrite, afterDelete func()
}

func runHook(hook func()) {
	if hook != nil {
		hook()
	}
}

func (b racingBackend) UpsertExternalDocumentContent(ctx context.Context, in docsvc.ExternalDocumentContentInput) (docsvc.ExternalDocumentWriteResult, error) {
	runHook(b.beforeWrite)
	res, err := b.ExternalDocumentBackend.UpsertExternalDocumentContent(ctx, in)
	runHook(b.afterWrite)
	return res, err
}

func (b racingBackend) DeleteExternalDocument(ctx context.Context, datasetID, docID string) (bool, error) {
	deleted, err := b.ExternalDocumentBackend.DeleteExternalDocument(ctx, datasetID, docID)
	runHook(b.afterDelete)
	return deleted, err
}

func TestPutStopsQueuedTaskBeforeWriting(t *testing.T) {
	for name, moveKey := range map[string]bool{"same document": false, "key moves": true} {
		t.Run(name, func(t *testing.T) {
			env := setupExtSyncTestEnv(t)
			seedLinkedRestConnector(t, env, "conn-busy")
			first, err := putBusyFixture(t, env, nil, "# Version 1", true)
			if err != nil {
				t.Fatal(err)
			}
			env.svc.docs = racingBackend{ExternalDocumentBackend: env.svc.docs, beforeWrite: func() {
				res := env.db.Model(&entity.IngestionTask{}).
					Where("document_id = ? AND status IN ?", first.DocumentID, []string{common.CREATED, common.SCHEDULED}).
					Update("status", common.RUNNING)
				if res.Error != nil || res.RowsAffected != 0 {
					t.Errorf("a worker could start the old task during the write: rows=%d err=%v", res.RowsAffected, res.Error)
				}
			}}
			var connector *string
			if moveKey {
				connector = strPtr("conn-busy")
			}
			second, err := putBusyFixture(t, env, connector, "# Version 2", true)
			if err != nil || !second.ParseTriggered || (second.DocumentID != first.DocumentID) != moveKey {
				t.Fatalf("PUT = %+v, %v", second, err)
			}
			if n := countRows(t, env, &entity.Document{}, "kb_id = ?", "ds-1"); n != 1 {
				t.Fatalf("documents = %d, want 1", n)
			}
		})
	}
}

func TestDeleteKeepsMappingMovedByNewerPut(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	if _, err := putBusyFixture(t, env, nil, "# Body", false); err != nil {
		t.Fatal(err)
	}
	env.svc.docs = racingBackend{ExternalDocumentBackend: env.svc.docs, afterDelete: func() {
		if err := env.db.Model(&extschema.ExternalDocumentSyncMap{}).Where("source_key = ?", "busy-key").Update("document_id", "newer-doc").Error; err != nil {
			t.Error(err)
		}
	}}
	in := DeleteExternalDocumentInput{DatasetID: "ds-1", PathSourceKey: "busy-key", SourceNamespace: "atlas"}
	if _, err := env.svc.Delete(actorCtx("user-1", "tenant-1"), in); err != nil {
		t.Fatal(err)
	}
	if countRows(t, env, &extschema.ExternalDocumentSyncMap{}, "document_id = ?", "newer-doc") != 1 {
		t.Fatal("DELETE removed the mapping of a newer document")
	}
}

func TestPutFinishesBookkeepingAfterClientDisconnect(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	created, err := putBusyFixture(t, env, nil, "# Version 1", false)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(actorCtx("user-1", "tenant-1"))
	defer cancel()
	env.svc.docs = racingBackend{ExternalDocumentBackend: env.svc.docs, afterWrite: cancel}
	const text = "# Version 2"
	if _, err := env.svc.Upsert(ctx, UpsertExternalDocumentInput{DatasetID: "ds-1", PathSourceKey: "busy-key", Body: UpsertExternalDocumentRequest{
		SourceNamespace: "atlas", Filename: "busy.md", ContentMarkdown: strPtr(text), AutoParse: boolPtr(false),
	}}); err != nil {
		t.Fatal(err)
	}
	if countRows(t, env, &extschema.ExternalDocumentSyncMap{}, "document_id = ? AND content_sha256 = ?", created.DocumentID, ComputeContentSHA256(text)) != 1 {
		t.Fatal("the sync map kept the old hash")
	}
}

func TestDocumentBusyErrorMapsToConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	respondSyncError(c, &DocumentBusyError{DocumentID: "d", TaskStatus: common.RUNNING})
	if rec.Code != http.StatusConflict || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
}

func seedLinkedRestConnector(t *testing.T, env *syncTestEnv, id string) {
	t.Helper()
	for _, row := range []any{
		&entity.Connector{ID: id, UserID: "user-1", TenantID: "tenant-1", Name: id, Source: "rest_api", InputType: "poll", Config: entity.ConnectorConfig{}, Status: "schedule"},
		&entity.Connector2Kb{ID: "c2k-" + id, ConnectorID: id, KbID: "ds-1", AutoParse: "1"},
	} {
		if err := env.db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
}
