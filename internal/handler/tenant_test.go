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

package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"ragflow/internal/entity"
	"ragflow/internal/service"
)

func TestTenantHandler_RemoveTenantMemberAcceptsUserIDAndLegacyUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &TenantHandler{tenantService: &service.TenantService{}}
	eng := gin.New()
	eng.Use(func(c *gin.Context) {
		c.Set("user", &entity.User{ID: "u1"})
		c.Next()
	})
	eng.DELETE("/tenants/:tenant_id/users", h.RemoveTenantMember)

	for _, tc := range []struct {
		name         string
		body         string
		wantBadReq   bool
		wantMsgMatch string
	}{
		{"snake_case_user_id", `{"user_id":"u1"}`, false, "userTenantDAO not initialized"},
		{"legacy_camelCase_userId", `{"userId":"u1"}`, false, "userTenantDAO not initialized"},
		{"empty_body", `{}`, true, "user_id is required"},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/tenants/t1/users", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		eng.ServeHTTP(w, req)

		body := w.Body.String()
		if tc.wantBadReq && w.Code != http.StatusBadRequest {
			t.Fatalf("%s: status=%d, want 400 (body=%s)", tc.name, w.Code, body)
		}
		if !tc.wantBadReq && w.Code == http.StatusBadRequest {
			t.Fatalf("%s: unexpected 400 bad request (body=%s)", tc.name, body)
		}
		if !strings.Contains(body, tc.wantMsgMatch) {
			t.Fatalf("%s: body=%s does not contain %q", tc.name, body, tc.wantMsgMatch)
		}
	}
}
