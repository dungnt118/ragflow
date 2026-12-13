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
	"ragflow/internal/service"
)

type flushT0CacheRequest struct {
	AppType string `json:"app_type"`
	AppID   string `json:"app_id"`
}

// GetT0CacheStats GET /api/v1/cache/t0/stats
func (h *TenantHandler) GetT0CacheStats(c *gin.Context) {
	tenantID, code, msg := resolveHandlerTenantID(c)
	if code != common.CodeSuccess {
		common.RespondError(c, code, msg)
		return
	}
	stats := service.DefaultT0Cache().Stats(c.Request.Context(), tenantID)
	common.RespondSuccess(c, stats, "success")
}

// FlushT0Cache POST /api/v1/cache/t0/flush
func (h *TenantHandler) FlushT0Cache(c *gin.Context) {
	tenantID, code, msg := resolveHandlerTenantID(c)
	if code != common.CodeSuccess {
		common.RespondError(c, code, msg)
		return
	}
	var req flushT0CacheRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			common.Respond(c, http.StatusBadRequest, common.CodeArgumentError, nil, err.Error())
			return
		}
	}
	appID := strings.TrimSpace(req.AppID)
	appType := strings.TrimSpace(req.AppType)
	if appID != "" {
		if appType == "" {
			appType = "chat"
		}
		service.DefaultT0Cache().FlushApp(c.Request.Context(), tenantID, appType, appID)
	} else {
		service.DefaultT0Cache().FlushTenant(c.Request.Context(), tenantID)
	}
	common.RespondSuccess(c, gin.H{
		"flushed":   true,
		"tenant_id": tenantID,
		"app_type":  appType,
		"app_id":    appID,
	}, "success")
}
