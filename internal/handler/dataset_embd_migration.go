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
	"strings"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	"ragflow/internal/service/dataset"
)

// InspectLegacyEmbdIDs GET /api/v1/datasets/embd-migration/inspect
func (h *DatasetsHandler) InspectLegacyEmbdIDs(c *gin.Context) {
	tenantID, code, msg := resolveHandlerTenantID(c)
	if code != common.CodeSuccess {
		common.RespondError(c, code, msg)
		return
	}
	var datasetIDs []string
	if raw := strings.TrimSpace(c.Query("dataset_ids")); raw != "" {
		for _, id := range strings.Split(raw, ",") {
			if id = strings.TrimSpace(id); id != "" {
				datasetIDs = append(datasetIDs, id)
			}
		}
	}
	verifyDim := strings.EqualFold(strings.TrimSpace(c.Query("verify_dimension")), "true")
	summary, err := h.datasetsService.InspectLegacyEmbdIDs(c.Request.Context(), tenantID, datasetIDs, verifyDim)
	if err != nil {
		common.RespondError(c, common.CodeServerError, err.Error())
		return
	}
	common.RespondSuccess(c, summary, "success")
}

// ApplyLegacyEmbdMigration POST /api/v1/datasets/embd-migration/apply
func (h *DatasetsHandler) ApplyLegacyEmbdMigration(c *gin.Context) {
	tenantID, code, msg := resolveHandlerTenantID(c)
	if code != common.CodeSuccess {
		common.RespondError(c, code, msg)
		return
	}
	var req dataset.MigrateEmbdIDRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			common.Respond(c, http.StatusBadRequest, common.CodeArgumentError, nil, err.Error())
			return
		}
	}
	summary, err := h.datasetsService.MigrateLegacyEmbdIDs(c.Request.Context(), tenantID, req)
	if err != nil {
		common.RespondError(c, common.CodeServerError, err.Error())
		return
	}
	common.RespondSuccess(c, summary, "success")
}
