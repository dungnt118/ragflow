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

package router

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	extsync "ragflow/internal/ext/sync"
)

func TestPack1B_S2_CustomRoutesExposeExternalUpsertAndDeleteEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	r := &Router{}
	r.registerCustomRoutes(engine.Group("/api/v1"), engine.Group("/api/v1"))

	var hasPut, hasDelete bool
	for _, rt := range engine.Routes() {
		if rt.Path == "/api/v1/datasets/:dataset_id/documents/external/:source_key" {
			switch rt.Method {
			case http.MethodPut:
				hasPut = true
			case http.MethodDelete:
				hasDelete = true
			}
		}
	}
	if !hasPut || !hasDelete {
		t.Fatalf("expected PUT and DELETE external upsert routes registered via custom_routes.go, got put=%v delete=%v", hasPut, hasDelete)
	}
}

func TestPack1B_S2_ExternalUpsertHandlerRejectsMalformedJSONWith400(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	h := extsync.NewHandler(extsync.NewService(nil))
	engine.PUT("/api/v1/datasets/:dataset_id/documents/external/:source_key", h.UpsertExternalDocument)

	req := httptest.NewRequest(
		http.MethodPut,
		"/api/v1/datasets/ds-pack1b/documents/external/src-key-1",
		bytes.NewBufferString(`{invalid-json`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed JSON PUT status = %d, want 400 (body=%s)", rec.Code, rec.Body.String())
	}
	var resp struct {
		Code    common.ErrorCode `json:"code"`
		Message string           `json:"message"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	if resp.Code != common.CodeBadRequest {
		t.Fatalf("error code = %d, want %d", resp.Code, common.CodeBadRequest)
	}
}
