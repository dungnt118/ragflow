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
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	permissionresponse "ragflow/internal/permission/response"
	docsvc "ragflow/internal/service/document"
)

// Handler exposes HTTP endpoints for CONTRACT-02 external document upsert/delete.
type Handler struct {
	once         sync.Once
	service      *Service
	initFn       func() *Service
	maxBodyBytes int64
}

// HandlerOption customizes optional Handler settings (primarily for tests).
type HandlerOption func(*Handler)

// WithMaxBodyBytes overrides the maximum HTTP request body size (in bytes)
// accepted by UpsertExternalDocument.
func WithMaxBodyBytes(limit int64) HandlerOption {
	return func(h *Handler) { h.maxBodyBytes = limit }
}

// NewHandler creates a Handler wired to an explicit Service instance.
func NewHandler(svc *Service, opts ...HandlerOption) *Handler {
	h := &Handler{service: svc}
	for _, opt := range opts {
		if opt != nil {
			opt(h)
		}
	}
	return h
}

// NewDefaultHandler creates a lazily-initialized Handler for Router.Setup() so
// route registration in unit tests never touches dao.DB or message-queue globals.
func NewDefaultHandler() *Handler {
	return &Handler{
		initFn: func() *Service {
			return NewService(docsvc.NewDocumentService())
		},
	}
}

func (h *Handler) resolveService() *Service {
	if h == nil {
		return nil
	}
	h.once.Do(func() {
		if h.service == nil && h.initFn != nil {
			h.service = h.initFn()
		}
	})
	return h.service
}

// UpsertExternalDocument handles PUT /api/v1/datasets/:dataset_id/documents/external/:source_key.
func (h *Handler) UpsertExternalDocument(c *gin.Context) {
	svc := h.resolveService()
	if svc == nil {
		common.Respond(c, http.StatusInternalServerError, common.CodeServerError, nil, "external sync service unavailable")
		return
	}

	maxBytes := resolveMaxUpsertBodyBytes(h.maxBodyBytes)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)

	var body UpsertExternalDocumentRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			common.Respond(
				c,
				http.StatusRequestEntityTooLarge,
				common.ErrorCode(http.StatusRequestEntityTooLarge),
				nil,
				fmt.Sprintf("request body exceeds maximum allowed size of %d bytes", maxBytes),
			)
			return
		}
		common.Respond(c, http.StatusBadRequest, common.CodeBadRequest, nil, "invalid JSON request body: "+err.Error())
		return
	}

	resp, err := svc.Upsert(c.Request.Context(), UpsertExternalDocumentInput{
		DatasetID:     c.Param("dataset_id"),
		PathSourceKey: c.Param("source_key"),
		Body:          body,
	})
	if err != nil {
		respondSyncError(c, err)
		return
	}

	httpStatus := http.StatusOK
	if resp.Status == StatusCreated {
		httpStatus = http.StatusCreated
	}
	common.Respond(c, httpStatus, common.CodeSuccess, resp, resp.Status)
}

// DeleteExternalDocument handles DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key.
func (h *Handler) DeleteExternalDocument(c *gin.Context) {
	svc := h.resolveService()
	if svc == nil {
		common.Respond(c, http.StatusInternalServerError, common.CodeServerError, nil, "external sync service unavailable")
		return
	}

	resp, err := svc.Delete(c.Request.Context(), DeleteExternalDocumentInput{
		DatasetID:       c.Param("dataset_id"),
		PathSourceKey:   c.Param("source_key"),
		SourceNamespace: c.Query("source_namespace"),
		ConnectorID:     c.Query("connector_id"),
	})
	if err != nil {
		respondSyncError(c, err)
		return
	}

	common.Respond(c, http.StatusOK, common.CodeSuccess, resp, resp.Status)
}

func respondSyncError(c *gin.Context, err error) {
	var valErr *ValidationError
	if errors.As(err, &valErr) {
		common.Respond(c, http.StatusBadRequest, common.CodeBadRequest, nil, valErr.Error())
		return
	}

	var tooLargeErr *PayloadTooLargeError
	if errors.As(err, &tooLargeErr) {
		common.Respond(c, http.StatusRequestEntityTooLarge, common.ErrorCode(http.StatusRequestEntityTooLarge), nil, tooLargeErr.Error())
		return
	}

	var busyErr *DocumentBusyError
	if errors.As(err, &busyErr) {
		c.Header("Retry-After", "10")
		common.Respond(c, http.StatusConflict, common.CodeConflict, nil, busyErr.Error())
		return
	}

	var connForbidden *ConnectorForbiddenError
	if errors.As(err, &connForbidden) {
		common.Respond(c, http.StatusForbidden, common.CodeForbidden, nil, connForbidden.Error())
		return
	}

	if permissionresponse.IsPermissionError(err) {
		code, normalized := permissionresponse.Normalize(err)
		httpStatus := http.StatusInternalServerError
		switch code {
		case common.CodeUnauthorized:
			httpStatus = http.StatusUnauthorized
		case common.CodeForbidden:
			httpStatus = http.StatusForbidden
		case common.CodeNotFound:
			httpStatus = http.StatusNotFound
		}
		common.Respond(c, httpStatus, code, nil, normalized.Error())
		return
	}

	common.Respond(c, http.StatusInternalServerError, common.CodeServerError, nil, err.Error())
}
