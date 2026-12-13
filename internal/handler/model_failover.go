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
	"ragflow/internal/permission"
	"ragflow/internal/service"
)

func resolveHandlerTenantID(c *gin.Context) (string, common.ErrorCode, string) {
	user, code, msg := GetUser(c)
	if code != common.CodeSuccess {
		return "", code, msg
	}
	tenantID := strings.TrimSpace(permission.TenantIDFromContext(c.Request.Context()))
	if tenantID == "" && user != nil {
		tenantID = strings.TrimSpace(user.ID)
	}
	if tenantID == "" {
		return "", common.CodeAuthenticationError, "tenant_id is required"
	}
	return tenantID, common.CodeSuccess, ""
}

// GetModelFailover GET /api/v1/models/failover
func (h *TenantHandler) GetModelFailover(c *gin.Context) {
	tenantID, code, msg := resolveHandlerTenantID(c)
	if code != common.CodeSuccess {
		common.RespondError(c, code, msg)
		return
	}
	status := service.DefaultOSSModelFailover().GetStatus(c.Request.Context(), tenantID)
	common.RespondSuccess(c, status, "success")
}

// UpdateModelFailover PUT /api/v1/models/failover
func (h *TenantHandler) UpdateModelFailover(c *gin.Context) {
	tenantID, code, msg := resolveHandlerTenantID(c)
	if code != common.CodeSuccess {
		common.RespondError(c, code, msg)
		return
	}
	var req service.OSSFailoverConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Respond(c, http.StatusBadRequest, common.CodeArgumentError, nil, err.Error())
		return
	}
	saved, err := service.DefaultOSSModelFailover().SaveConfig(c.Request.Context(), tenantID, req)
	if err != nil {
		common.Respond(c, http.StatusBadRequest, common.CodeArgumentError, nil, err.Error())
		return
	}
	common.RespondSuccess(c, saved, "success")
}

// ResetModelFailover POST /api/v1/models/failover/reset
func (h *TenantHandler) ResetModelFailover(c *gin.Context) {
	tenantID, code, msg := resolveHandlerTenantID(c)
	if code != common.CodeSuccess {
		common.RespondError(c, code, msg)
		return
	}
	cleared := service.DefaultOSSModelFailover().ResetCircuitBreakers(c.Request.Context(), tenantID)
	common.RespondSuccess(c, gin.H{"cleared": cleared}, "success")
}
