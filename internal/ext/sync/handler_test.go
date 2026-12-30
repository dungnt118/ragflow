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
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	gosync "sync"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"ragflow/internal/common"
	"ragflow/internal/entity"
	extschema "ragflow/internal/ext/schema"
	"ragflow/internal/permission"
)

type apiEnvelope struct {
	Code    common.ErrorCode `json:"code"`
	Message string           `json:"message"`
	Data    json.RawMessage  `json:"data"`
}

func newTestSyncGinEngine(t *testing.T, svc *Service, authMiddleware gin.HandlerFunc) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	origLogger := common.Logger
	common.Logger = zap.NewNop()
	t.Cleanup(func() { common.Logger = origLogger })

	h := NewHandler(svc)
	engine := gin.New()
	group := engine.Group("/api/v1/datasets")
	if authMiddleware != nil {
		group.Use(authMiddleware)
	}
	group.PUT("/:dataset_id/documents/external/:source_key", h.UpsertExternalDocument)
	group.DELETE("/:dataset_id/documents/external/:source_key", h.DeleteExternalDocument)
	return engine
}

func headerAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			common.Respond(c, http.StatusUnauthorized, common.CodeUnauthorized, nil, "Missing Authorization header")
			c.Abort()
			return
		}
		userID := c.GetHeader("X-Test-User")
		tenantID := c.GetHeader("X-Test-Tenant")
		if userID != "" {
			c.Request = c.Request.WithContext(permission.WithIdentity(c.Request.Context(), userID, tenantID))
		}
		c.Next()
	}
}

// UP-01 & UP-08 via HTTP layer: PUT 201 -> PUT 200 unchanged -> DELETE 200 deleted -> DELETE 200 not_found_idempotent.
func TestHandlerPutAndDeleteHTTPStatuses(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	engine := newTestSyncGinEngine(t, env.svc, headerAuthMiddleware())

	md := "# SOP Vận Hành\nNội dung chuẩn."
	sha := ComputeContentSHA256(md)

	// PUT #1 with URL-encoded source_key ("doc:guide 01" -> "doc%3Aguide%2001") and traversal filename.
	payload1 := map[string]any{
		"source_key":       "doc:guide 01",
		"source_namespace": "evidence_atlas_docgen",
		"filename":         "../../etc/passwd",
		"content_markdown": md,
		"content_sha256":   sha,
		"meta_fields":      map[string]any{"b": "2", "a": "1"},
		"auto_parse":       false,
	}
	bodyBytes1, _ := json.Marshal(payload1)
	req1 := httptest.NewRequest(http.MethodPut, "/api/v1/datasets/ds-1/documents/external/doc%3Aguide%2001", bytes.NewReader(bodyBytes1))
	req1.Header.Set("Authorization", "Bearer valid-key")
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("X-Test-User", "user-1")
	req1.Header.Set("X-Test-Tenant", "tenant-1")

	rec1 := httptest.NewRecorder()
	engine.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("PUT #1 HTTP status=%d body=%s, want 201", rec1.Code, rec1.Body.String())
	}
	var env1 apiEnvelope
	if err := json.Unmarshal(rec1.Body.Bytes(), &env1); err != nil {
		t.Fatalf("decode PUT #1 response: %v", err)
	}
	var data1 UpsertExternalDocumentResponse
	if err := json.Unmarshal(env1.Data, &data1); err != nil {
		t.Fatalf("decode PUT #1 data: %v", err)
	}
	if data1.Status != StatusCreated || data1.SourceKey != "doc:guide 01" {
		t.Fatalf("PUT #1 data=%+v, want created + decoded source_key", data1)
	}

	// Verify filename was sanitized to safe basename without path traversal.
	var storedDoc entity.Document
	if err := env.db.Where("id = ?", data1.DocumentID).Take(&storedDoc).Error; err != nil {
		t.Fatal(err)
	}
	if storedDoc.Name == nil || *storedDoc.Name != "passwd.md" {
		t.Fatalf("stored filename=%v, want passwd.md", storedDoc.Name)
	}
	if storedDoc.Location == nil || strings.Contains(*storedDoc.Location, "..") {
		t.Fatalf("unsafe stored location=%v", storedDoc.Location)
	}

	// PUT #2 with reordered JSON keys -> HTTP 200 unchanged.
	rawPayload2 := `{"source_key":"doc:guide 01","source_namespace":"evidence_atlas_docgen","filename":"../../etc/passwd","content_markdown":"# SOP Vận Hành\nNội dung chuẩn.","content_sha256":"` + sha + `","meta_fields":{"a":"1","b":"2"},"auto_parse":false}`
	req2 := httptest.NewRequest(http.MethodPut, "/api/v1/datasets/ds-1/documents/external/doc%3Aguide%2001", strings.NewReader(rawPayload2))
	req2.Header.Set("Authorization", "Bearer valid-key")
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-Test-User", "user-1")
	req2.Header.Set("X-Test-Tenant", "tenant-1")

	rec2 := httptest.NewRecorder()
	engine.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("PUT #2 HTTP status=%d body=%s, want 200", rec2.Code, rec2.Body.String())
	}
	var env2 apiEnvelope
	_ = json.Unmarshal(rec2.Body.Bytes(), &env2)
	var data2 UpsertExternalDocumentResponse
	_ = json.Unmarshal(env2.Data, &data2)
	if data2.Status != StatusUnchanged || data2.DocumentID != data1.DocumentID {
		t.Fatalf("PUT #2 data=%+v, want unchanged + docID=%q", data2, data1.DocumentID)
	}

	// DELETE #1 -> HTTP 200 deleted.
	delReq1 := httptest.NewRequest(http.MethodDelete, "/api/v1/datasets/ds-1/documents/external/doc%3Aguide%2001?source_namespace=evidence_atlas_docgen", nil)
	delReq1.Header.Set("Authorization", "Bearer valid-key")
	delReq1.Header.Set("X-Test-User", "user-1")
	delReq1.Header.Set("X-Test-Tenant", "tenant-1")
	delRec1 := httptest.NewRecorder()
	engine.ServeHTTP(delRec1, delReq1)
	if delRec1.Code != http.StatusOK {
		t.Fatalf("DELETE #1 HTTP status=%d body=%s, want 200", delRec1.Code, delRec1.Body.String())
	}
	var delEnv1 apiEnvelope
	_ = json.Unmarshal(delRec1.Body.Bytes(), &delEnv1)
	var delData1 DeleteExternalDocumentResponse
	_ = json.Unmarshal(delEnv1.Data, &delData1)
	if delData1.Status != StatusDeleted {
		t.Fatalf("DELETE #1 data=%+v, want deleted", delData1)
	}

	// DELETE #2 -> HTTP 200 not_found_idempotent.
	delReq2 := httptest.NewRequest(http.MethodDelete, "/api/v1/datasets/ds-1/documents/external/doc%3Aguide%2001?source_namespace=evidence_atlas_docgen", nil)
	delReq2.Header.Set("Authorization", "Bearer valid-key")
	delReq2.Header.Set("X-Test-User", "user-1")
	delReq2.Header.Set("X-Test-Tenant", "tenant-1")
	delRec2 := httptest.NewRecorder()
	engine.ServeHTTP(delRec2, delReq2)
	if delRec2.Code != http.StatusOK {
		t.Fatalf("DELETE #2 HTTP status=%d body=%s, want 200", delRec2.Code, delRec2.Body.String())
	}
	var delEnv2 apiEnvelope
	_ = json.Unmarshal(delRec2.Body.Bytes(), &delEnv2)
	var delData2 DeleteExternalDocumentResponse
	_ = json.Unmarshal(delEnv2.Data, &delData2)
	if delData2.Status != StatusNotFoundIdempotent {
		t.Fatalf("DELETE #2 data=%+v, want not_found_idempotent", delData2)
	}
}

// UP-04 via HTTP layer: invalid JSON, mismatched source_key, oversized fields, mismatched content_sha256 -> HTTP 400 with 0 writes.
func TestHandlerBadRequestCases(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	engine := newTestSyncGinEngine(t, env.svc, headerAuthMiddleware())

	cases := []struct {
		name string
		path string
		body string
	}{
		{
			name: "malformed JSON",
			path: "/api/v1/datasets/ds-1/documents/external/k1",
			body: "{bad-json",
		},
		{
			name: "path and body source_key mismatch",
			path: "/api/v1/datasets/ds-1/documents/external/k1",
			body: `{"source_key":"k2","content_markdown":"# Hello"}`,
		},
		{
			name: "source_key exceeds 255 bytes",
			path: "/api/v1/datasets/ds-1/documents/external/" + strings.Repeat("a", 256),
			body: `{"content_markdown":"# Hello"}`,
		},
		{
			name: "source_namespace exceeds 96 bytes",
			path: "/api/v1/datasets/ds-1/documents/external/k1",
			body: `{"source_namespace":"` + strings.Repeat("n", 97) + `","content_markdown":"# Hello"}`,
		},
		{
			name: "content_sha256 mismatch",
			path: "/api/v1/datasets/ds-1/documents/external/k1",
			body: `{"content_markdown":"# Hello","content_sha256":"` + strings.Repeat("f", 64) + `"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer valid-key")
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Test-User", "user-1")
			req.Header.Set("X-Test-Tenant", "tenant-1")

			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s, want 400", rec.Code, rec.Body.String())
			}
		})
	}

	var docCount, mapCount int64
	_ = env.db.Model(&entity.Document{}).Count(&docCount).Error
	_ = env.db.Model(&extschema.ExternalDocumentSyncMap{}).Count(&mapCount).Error
	if docCount != 0 || mapCount != 0 || env.store.PutCalls() != 0 {
		t.Fatalf("bad requests mutated state: docs=%d maps=%d puts=%d", docCount, mapCount, env.store.PutCalls())
	}
}

// UP-05: Missing token (401), foreign tenant (403), private dataset non-owner / read-only user (403), missing dataset (404) leave 0 rows mutated.
func TestHandlerAuthAndDatasetACL(t *testing.T) {
	env := setupExtSyncTestEnv(t)

	// Seed a second user in the same tenant (normal member) and a private ("me") dataset owned by user-1.
	status := string(entity.StatusValid)
	_ = env.db.Create(&entity.User{ID: "member-1", Nickname: "member-1", Email: "member-1@example.com"}).Error
	_ = env.db.Create(&entity.UserTenant{
		ID:       "member-1_tenant-1",
		UserID:   "member-1",
		TenantID: "tenant-1",
		Role:     string(permission.RoleNormal),
		Status:   &status,
	}).Error
	seedTenantAndKB(t, env.db, "user-1", "tenant-1", "ds-private", string(entity.TenantPermissionMe))
	seedTenantAndKB(t, env.db, "user-2", "tenant-2", "ds-tenant2", string(entity.TenantPermissionTeam))

	// Seed one document in ds-private owned by user-1 so unauthorized DELETE can prove 0 rows deleted.
	if _, err := env.svc.Upsert(actorCtx("user-1", "tenant-1"), UpsertExternalDocumentInput{
		DatasetID:     "ds-private",
		PathSourceKey: "protected-key",
		Body: UpsertExternalDocumentRequest{
			SourceNamespace: "atlas",
			ContentMarkdown: strPtr("# Secret"),
			AutoParse:       boolPtr(false),
		},
	}); err != nil {
		t.Fatalf("seed protected doc: %v", err)
	}

	engine := newTestSyncGinEngine(t, env.svc, headerAuthMiddleware())
	validBody := `{"source_namespace":"atlas","content_markdown":"# Attempt","auto_parse":false}`

	cases := []struct {
		name       string
		method     string
		path       string
		authHeader string
		userID     string
		tenantID   string
		wantCode   int
	}{
		{
			name:     "PUT missing auth header -> 401",
			method:   http.MethodPut,
			path:     "/api/v1/datasets/ds-private/documents/external/protected-key",
			wantCode: http.StatusUnauthorized,
		},
		{
			name:     "DELETE missing auth header -> 401",
			method:   http.MethodDelete,
			path:     "/api/v1/datasets/ds-private/documents/external/protected-key?source_namespace=atlas",
			wantCode: http.StatusUnauthorized,
		},
		{
			name:       "PUT foreign tenant -> 403",
			method:     http.MethodPut,
			path:       "/api/v1/datasets/ds-private/documents/external/protected-key",
			authHeader: "Bearer key",
			userID:     "user-2",
			tenantID:   "tenant-2",
			wantCode:   http.StatusForbidden,
		},
		{
			name:       "DELETE foreign tenant -> 403",
			method:     http.MethodDelete,
			path:       "/api/v1/datasets/ds-private/documents/external/protected-key?source_namespace=atlas",
			authHeader: "Bearer key",
			userID:     "user-2",
			tenantID:   "tenant-2",
			wantCode:   http.StatusForbidden,
		},
		{
			name:       "PUT non-owner on private dataset -> 403",
			method:     http.MethodPut,
			path:       "/api/v1/datasets/ds-private/documents/external/protected-key",
			authHeader: "Bearer key",
			userID:     "member-1",
			tenantID:   "tenant-1",
			wantCode:   http.StatusForbidden,
		},
		{
			name:       "DELETE non-owner on private dataset -> 403",
			method:     http.MethodDelete,
			path:       "/api/v1/datasets/ds-private/documents/external/protected-key?source_namespace=atlas",
			authHeader: "Bearer key",
			userID:     "member-1",
			tenantID:   "tenant-1",
			wantCode:   http.StatusForbidden,
		},
		{
			name:       "PUT nonexistent dataset -> 404",
			method:     http.MethodPut,
			path:       "/api/v1/datasets/ds-missing/documents/external/protected-key",
			authHeader: "Bearer key",
			userID:     "user-1",
			tenantID:   "tenant-1",
			wantCode:   http.StatusNotFound,
		},
		{
			name:       "DELETE nonexistent dataset -> 404",
			method:     http.MethodDelete,
			path:       "/api/v1/datasets/ds-missing/documents/external/protected-key?source_namespace=atlas",
			authHeader: "Bearer key",
			userID:     "user-1",
			tenantID:   "tenant-1",
			wantCode:   http.StatusNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bodyReader *strings.Reader
			if tc.method == http.MethodPut {
				bodyReader = strings.NewReader(validBody)
			} else {
				bodyReader = strings.NewReader("")
			}
			req := httptest.NewRequest(tc.method, tc.path, bodyReader)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			if tc.userID != "" {
				req.Header.Set("X-Test-User", tc.userID)
				req.Header.Set("X-Test-Tenant", tc.tenantID)
			}
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("status=%d body=%s, want %d", rec.Code, rec.Body.String(), tc.wantCode)
			}
		})
	}

	// Explicitly verify read-only role denying OperationUpdate & OperationDeleteContent returns 403.
	readOnlyOps := make([]permission.Operation, 0, 2)
	readOnlySvc := NewService(env.docSvc, WithDB(env.db), WithPermissionChecker(func(_ context.Context, _ string, op permission.Operation) error {
		readOnlyOps = append(readOnlyOps, op)
		return permission.ErrPermissionDenied
	}))
	readOnlyEngine := newTestSyncGinEngine(t, readOnlySvc, headerAuthMiddleware())
	for _, tc := range []struct {
		method string
		body   string
	}{
		{http.MethodPut, validBody},
		{http.MethodDelete, ""},
	} {
		req := httptest.NewRequest(tc.method, "/api/v1/datasets/ds-private/documents/external/protected-key", strings.NewReader(tc.body))
		req.Header.Set("Authorization", "Bearer ro-key")
		req.Header.Set("X-Test-User", "ro-user")
		req.Header.Set("X-Test-Tenant", "tenant-1")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		readOnlyEngine.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("read-only %s status=%d, want 403", tc.method, rec.Code)
		}
	}
	if len(readOnlyOps) != 2 || readOnlyOps[0] != permission.OperationUpdate || readOnlyOps[1] != permission.OperationDeleteContent {
		t.Fatalf("expected operations [update, delete_content], got %v", readOnlyOps)
	}

	// Verify the protected document and its sync map row remain completely untouched.
	var docCount, mapCount int64
	_ = env.db.Model(&entity.Document{}).Where("kb_id = ?", "ds-private").Count(&docCount).Error
	_ = env.db.Model(&extschema.ExternalDocumentSyncMap{}).Where("dataset_id = ?", "ds-private").Count(&mapCount).Error
	if docCount != 1 || mapCount != 1 {
		t.Fatalf("unauthorized calls mutated ds-private: docs=%d maps=%d", docCount, mapCount)
	}
}

// UP-06 via HTTP layer: unlinked connector -> 400, foreign-tenant connector -> 403,
// linked rest_api connector PUT (201) + DELETE ?connector_id=... (200 deleted).
func TestHandlerConnectorIDPutAndDelete(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	engine := newTestSyncGinEngine(t, env.svc, headerAuthMiddleware())

	linkedConn := entity.Connector{
		ID:        "conn-http-1",
		UserID:    "user-1",
		TenantID:  "tenant-1",
		Name:      "Atlas HTTP Feed",
		Source:    "rest_api",
		InputType: "poll",
		Config:    entity.ConnectorConfig{},
		Status:    "schedule",
	}
	unlinkedConn := entity.Connector{
		ID:        "conn-http-unlinked",
		UserID:    "user-1",
		TenantID:  "tenant-1",
		Name:      "Unlinked",
		Source:    "rest_api",
		InputType: "poll",
		Config:    entity.ConnectorConfig{},
		Status:    "schedule",
	}
	foreignConn := entity.Connector{
		ID:        "conn-http-foreign",
		UserID:    "user-2",
		TenantID:  "tenant-2",
		Name:      "Foreign",
		Source:    "rest_api",
		InputType: "poll",
		Config:    entity.ConnectorConfig{},
		Status:    "schedule",
	}
	for _, conn := range []entity.Connector{linkedConn, unlinkedConn, foreignConn} {
		if err := env.db.Create(&conn).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := env.db.Create(&entity.Connector2Kb{
		ID:          "c2k-http-1",
		ConnectorID: linkedConn.ID,
		KbID:        "ds-1",
		AutoParse:   "1",
	}).Error; err != nil {
		t.Fatal(err)
	}

	doReq := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer valid-key")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-User", "user-1")
		req.Header.Set("X-Test-Tenant", "tenant-1")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}

	// Unlinked connector -> HTTP 400.
	recUnlinked := doReq(http.MethodPut, "/api/v1/datasets/ds-1/documents/external/http-k1",
		`{"source_namespace":"atlas","connector_id":"conn-http-unlinked","content_markdown":"# Body","auto_parse":false}`)
	if recUnlinked.Code != http.StatusBadRequest {
		t.Fatalf("unlinked connector status=%d body=%s, want 400", recUnlinked.Code, recUnlinked.Body.String())
	}

	// Foreign-tenant connector -> HTTP 403.
	recForeign := doReq(http.MethodPut, "/api/v1/datasets/ds-1/documents/external/http-k1",
		`{"source_namespace":"atlas","connector_id":"conn-http-foreign","content_markdown":"# Body","auto_parse":false}`)
	if recForeign.Code != http.StatusForbidden {
		t.Fatalf("foreign connector status=%d body=%s, want 403", recForeign.Code, recForeign.Body.String())
	}

	// Linked connector PUT -> HTTP 201 created.
	recCreated := doReq(http.MethodPut, "/api/v1/datasets/ds-1/documents/external/http-k1",
		`{"source_namespace":"atlas","connector_id":"conn-http-1","content_markdown":"# Linked doc","auto_parse":false}`)
	if recCreated.Code != http.StatusCreated {
		t.Fatalf("linked PUT status=%d body=%s, want 201", recCreated.Code, recCreated.Body.String())
	}

	// DELETE with query connector_id -> HTTP 200 deleted with connector_id preserved.
	recDel := doReq(http.MethodDelete, "/api/v1/datasets/ds-1/documents/external/http-k1?source_namespace=atlas&connector_id=conn-http-1", "")
	if recDel.Code != http.StatusOK {
		t.Fatalf("linked DELETE status=%d body=%s, want 200", recDel.Code, recDel.Body.String())
	}
	var envDel apiEnvelope
	_ = json.Unmarshal(recDel.Body.Bytes(), &envDel)
	var delData DeleteExternalDocumentResponse
	_ = json.Unmarshal(envDel.Data, &delData)
	if delData.Status != StatusDeleted || delData.ConnectorID == nil || *delData.ConnectorID != "conn-http-1" {
		t.Fatalf("linked DELETE data=%+v, want deleted + connector_id=conn-http-1", delData)
	}
}

// Verify lazy Handler.resolveService initializes exactly once without data races under concurrent calls.
func TestHandlerLazyResolveServiceRaceFree(t *testing.T) {
	var initCalls atomic.Int32
	expected := &Service{}
	h := &Handler{
		initFn: func() *Service {
			initCalls.Add(1)
			return expected
		},
	}

	const workers = 16
	var wg gosync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if got := h.resolveService(); got != expected {
				t.Errorf("resolveService()=%p, want %p", got, expected)
			}
		}()
	}
	close(start)
	wg.Wait()

	if got := initCalls.Load(); got != 1 {
		t.Fatalf("initFn called %d times, want 1", got)
	}
}

// AI-RETRO-1B-03a: DELETE ?connector_id=... still revokes cleanly after connector unlink or deletion,
// retries idempotently (200 not_found_idempotent), and still blocks foreign-tenant (403) and
// mismatched unlinked connector_id (400) when a sync map row exists.
func TestHandlerDeleteAfterConnectorUnlinkAndDeletion(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	engine := newTestSyncGinEngine(t, env.svc, headerAuthMiddleware())

	linkedConn := entity.Connector{
		ID:        "conn-unlink-1",
		UserID:    "user-1",
		TenantID:  "tenant-1",
		Name:      "Unlinkable Feed",
		Source:    "rest_api",
		InputType: "poll",
		Config:    entity.ConnectorConfig{},
		Status:    "schedule",
	}
	otherUnlinked := entity.Connector{
		ID:        "conn-other-unlinked",
		UserID:    "user-1",
		TenantID:  "tenant-1",
		Name:      "Other Unlinked",
		Source:    "rest_api",
		InputType: "poll",
		Config:    entity.ConnectorConfig{},
		Status:    "schedule",
	}
	foreignConn := entity.Connector{
		ID:        "conn-unlink-foreign",
		UserID:    "user-2",
		TenantID:  "tenant-2",
		Name:      "Foreign",
		Source:    "rest_api",
		InputType: "poll",
		Config:    entity.ConnectorConfig{},
		Status:    "schedule",
	}
	for _, conn := range []entity.Connector{linkedConn, otherUnlinked, foreignConn} {
		if err := env.db.Create(&conn).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := env.db.Create(&entity.Connector2Kb{
		ID:          "c2k-unlink-1",
		ConnectorID: linkedConn.ID,
		KbID:        "ds-1",
		AutoParse:   "1",
	}).Error; err != nil {
		t.Fatal(err)
	}

	doReq := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer valid-key")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-User", "user-1")
		req.Header.Set("X-Test-Tenant", "tenant-1")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}

	// Seed document linked to conn-unlink-1.
	recPut := doReq(http.MethodPut, "/api/v1/datasets/ds-1/documents/external/unlink-k1",
		`{"source_namespace":"atlas","connector_id":"conn-unlink-1","content_markdown":"# Unlink test","auto_parse":false}`)
	if recPut.Code != http.StatusCreated {
		t.Fatalf("seed PUT status=%d body=%s, want 201", recPut.Code, recPut.Body.String())
	}

	// Unlink connector2kb while doc & sync map row remain.
	if err := env.db.Where("connector_id = ? AND kb_id = ?", linkedConn.ID, "ds-1").Delete(&entity.Connector2Kb{}).Error; err != nil {
		t.Fatal(err)
	}

	// Mismatched foreign connector -> 403 Forbidden (map preserved).
	recForeign := doReq(http.MethodDelete, "/api/v1/datasets/ds-1/documents/external/unlink-k1?source_namespace=atlas&connector_id=conn-unlink-foreign", "")
	if recForeign.Code != http.StatusForbidden {
		t.Fatalf("foreign DELETE status=%d body=%s, want 403", recForeign.Code, recForeign.Body.String())
	}

	// Mismatched same-tenant unlinked connector -> 400 Bad Request (map preserved).
	recMismatch := doReq(http.MethodDelete, "/api/v1/datasets/ds-1/documents/external/unlink-k1?source_namespace=atlas&connector_id=conn-other-unlinked", "")
	if recMismatch.Code != http.StatusBadRequest {
		t.Fatalf("mismatched DELETE status=%d body=%s, want 400", recMismatch.Code, recMismatch.Body.String())
	}

	// Matching unlinked connector -> 200 deleted.
	recDel1 := doReq(http.MethodDelete, "/api/v1/datasets/ds-1/documents/external/unlink-k1?source_namespace=atlas&connector_id=conn-unlink-1", "")
	if recDel1.Code != http.StatusOK {
		t.Fatalf("unlinked DELETE #1 status=%d body=%s, want 200", recDel1.Code, recDel1.Body.String())
	}
	var envDel1 apiEnvelope
	_ = json.Unmarshal(recDel1.Body.Bytes(), &envDel1)
	var dataDel1 DeleteExternalDocumentResponse
	_ = json.Unmarshal(envDel1.Data, &dataDel1)
	if dataDel1.Status != StatusDeleted || dataDel1.ConnectorID == nil || *dataDel1.ConnectorID != "conn-unlink-1" {
		t.Fatalf("unlinked DELETE #1 data=%+v, want deleted + conn-unlink-1", dataDel1)
	}

	// Second idempotent DELETE retry after peekMap is gone -> 200 not_found_idempotent.
	recDel2 := doReq(http.MethodDelete, "/api/v1/datasets/ds-1/documents/external/unlink-k1?source_namespace=atlas&connector_id=conn-unlink-1", "")
	if recDel2.Code != http.StatusOK {
		t.Fatalf("unlinked DELETE #2 status=%d body=%s, want 200", recDel2.Code, recDel2.Body.String())
	}
	var envDel2 apiEnvelope
	_ = json.Unmarshal(recDel2.Body.Bytes(), &envDel2)
	var dataDel2 DeleteExternalDocumentResponse
	_ = json.Unmarshal(envDel2.Data, &dataDel2)
	if dataDel2.Status != StatusNotFoundIdempotent {
		t.Fatalf("unlinked DELETE #2 data=%+v, want not_found_idempotent", dataDel2)
	}

	// Foreign connector with peekMap == nil -> still 403 Forbidden.
	recForeignEmpty := doReq(http.MethodDelete, "/api/v1/datasets/ds-1/documents/external/unlink-k1?source_namespace=atlas&connector_id=conn-unlink-foreign", "")
	if recForeignEmpty.Code != http.StatusForbidden {
		t.Fatalf("foreign DELETE (no map) status=%d body=%s, want 403", recForeignEmpty.Code, recForeignEmpty.Body.String())
	}

	// Re-link, seed another doc, then delete the connector row entirely -> DELETE still returns 200 deleted then 200 not_found_idempotent.
	if err := env.db.Create(&entity.Connector2Kb{
		ID:          "c2k-unlink-2",
		ConnectorID: linkedConn.ID,
		KbID:        "ds-1",
		AutoParse:   "1",
	}).Error; err != nil {
		t.Fatal(err)
	}
	recPut2 := doReq(http.MethodPut, "/api/v1/datasets/ds-1/documents/external/unlink-k2",
		`{"source_namespace":"atlas","connector_id":"conn-unlink-1","content_markdown":"# Deleted connector test","auto_parse":false}`)
	if recPut2.Code != http.StatusCreated {
		t.Fatalf("seed PUT #2 status=%d body=%s, want 201", recPut2.Code, recPut2.Body.String())
	}
	_ = env.db.Where("connector_id = ?", linkedConn.ID).Delete(&entity.Connector2Kb{}).Error
	if err := env.db.Where("id = ?", linkedConn.ID).Delete(&entity.Connector{}).Error; err != nil {
		t.Fatal(err)
	}

	recGone1 := doReq(http.MethodDelete, "/api/v1/datasets/ds-1/documents/external/unlink-k2?source_namespace=atlas&connector_id=conn-unlink-1", "")
	if recGone1.Code != http.StatusOK {
		t.Fatalf("deleted-connector DELETE #1 status=%d body=%s, want 200", recGone1.Code, recGone1.Body.String())
	}
	var envGone1 apiEnvelope
	_ = json.Unmarshal(recGone1.Body.Bytes(), &envGone1)
	var dataGone1 DeleteExternalDocumentResponse
	_ = json.Unmarshal(envGone1.Data, &dataGone1)
	if dataGone1.Status != StatusDeleted {
		t.Fatalf("deleted-connector DELETE #1 data=%+v, want deleted", dataGone1)
	}

	recGone2 := doReq(http.MethodDelete, "/api/v1/datasets/ds-1/documents/external/unlink-k2?source_namespace=atlas&connector_id=conn-unlink-1", "")
	if recGone2.Code != http.StatusOK {
		t.Fatalf("deleted-connector DELETE #2 status=%d body=%s, want 200", recGone2.Code, recGone2.Body.String())
	}
	var envGone2 apiEnvelope
	_ = json.Unmarshal(recGone2.Body.Bytes(), &envGone2)
	var dataGone2 DeleteExternalDocumentResponse
	_ = json.Unmarshal(envGone2.Data, &dataGone2)
	if dataGone2.Status != StatusNotFoundIdempotent {
		t.Fatalf("deleted-connector DELETE #2 data=%+v, want not_found_idempotent", dataGone2)
	}
}

// AI-RETRO-1B-03b: Oversized HTTP bodies return 413 with zero writes, small malformed JSON stays 400,
// and service-level content_markdown limit maps to PayloadTooLargeError (HTTP 413).
func TestHandlerMaxBodyBytesAndContentLimit(t *testing.T) {
	env := setupExtSyncTestEnv(t)
	gin.SetMode(gin.TestMode)
	origLogger := common.Logger
	common.Logger = zap.NewNop()
	t.Cleanup(func() { common.Logger = origLogger })

	limitedSvc := NewService(env.docSvc, WithDB(env.db), WithMaxContentMarkdownBytes(256))
	h := NewHandler(limitedSvc, WithMaxBodyBytes(1024))
	engine := gin.New()
	group := engine.Group("/api/v1/datasets")
	group.Use(headerAuthMiddleware())
	group.PUT("/:dataset_id/documents/external/:source_key", h.UpsertExternalDocument)

	sendPut := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/datasets/ds-1/documents/external/limit-k1", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer valid-key")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-User", "user-1")
		req.Header.Set("X-Test-Tenant", "tenant-1")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}

	// 1) HTTP body > 1024 bytes -> 413 Request Entity Too Large, 0 writes.
	oversizedBody := `{"content_markdown":"` + strings.Repeat("x", 1100) + `","auto_parse":false}`
	rec413 := sendPut(oversizedBody)
	if rec413.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body status=%d body=%s, want 413", rec413.Code, rec413.Body.String())
	}
	var env413 apiEnvelope
	_ = json.Unmarshal(rec413.Body.Bytes(), &env413)
	if env413.Code != common.ErrorCode(http.StatusRequestEntityTooLarge) {
		t.Fatalf("oversized body envelope code=%d, want 413", env413.Code)
	}

	// 2) Body <= 1024 bytes, malformed JSON -> still 400 Bad Request.
	rec400 := sendPut("{not-valid-json")
	if rec400.Code != http.StatusBadRequest {
		t.Fatalf("small malformed JSON status=%d body=%s, want 400", rec400.Code, rec400.Body.String())
	}

	// 3) Body <= 1024 bytes, valid JSON, content_markdown > 256 bytes -> 413 via PayloadTooLargeError.
	recMdTooLarge := sendPut(`{"content_markdown":"` + strings.Repeat("m", 300) + `","auto_parse":false}`)
	if recMdTooLarge.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized content_markdown status=%d body=%s, want 413", recMdTooLarge.Code, recMdTooLarge.Body.String())
	}

	var docCount, mapCount int64
	_ = env.db.Model(&entity.Document{}).Count(&docCount).Error
	_ = env.db.Model(&extschema.ExternalDocumentSyncMap{}).Count(&mapCount).Error
	if docCount != 0 || mapCount != 0 || env.store.PutCalls() != 0 {
		t.Fatalf("rejected oversized/malformed requests mutated state: docs=%d maps=%d puts=%d", docCount, mapCount, env.store.PutCalls())
	}

	// 4) Valid body <= 1024 bytes & content_markdown <= 256 bytes -> 201 Created.
	recOK := sendPut(`{"content_markdown":"` + strings.Repeat("o", 128) + `","auto_parse":false}`)
	if recOK.Code != http.StatusCreated {
		t.Fatalf("valid bounded PUT status=%d body=%s, want 201", recOK.Code, recOK.Body.String())
	}
}
