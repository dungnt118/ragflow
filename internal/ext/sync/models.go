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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"ragflow/internal/utility"
)

const (
	// DefaultSourceNamespace is applied when a caller omits source_namespace.
	DefaultSourceNamespace = "default"

	// Column width ceilings matching external_document_sync_map (RFX-02).
	MaxDatasetIDLen       = 64
	MaxSourceNamespaceLen = 96
	MaxSourceKeyLen       = 255
	MaxConnectorIDLen     = 64

	// Payload size guardrails protecting Go handler/service memory on UPSERT_API.
	EnvExternalUpsertMaxBodyBytes  = "RAGFLOW_EXTERNAL_UPSERT_MAX_BODY_BYTES"
	DefaultMaxUpsertBodyBytes      = int64(20 << 20)
	MinMaxUpsertBodyBytes          = int64(64 << 10)
	MaxAllowedUpsertBodyBytes      = int64(128 << 20)
	DefaultMaxContentMarkdownBytes = 16 << 20

	// Observable UPSERT_API operation statuses (CONTRACT-02 Section 2).
	StatusCreated            = "created"
	StatusUpdated            = "updated"
	StatusUnchanged          = "unchanged"
	StatusDeleted            = "deleted"
	StatusNotFoundIdempotent = "not_found_idempotent"
)

var unsafeFilenameCharsRE = regexp.MustCompile(`[\\/:*?"<>|]+`)

// ValidationError signals invalid client input mapped to HTTP 400 Bad Request.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// ConnectorForbiddenError signals cross-tenant connector access mapped to HTTP 403.
type ConnectorForbiddenError struct {
	Message string
}

func (e *ConnectorForbiddenError) Error() string { return e.Message }

// PayloadTooLargeError signals an oversized UPSERT_API request or content_markdown mapped to HTTP 413.
type PayloadTooLargeError struct {
	Message string
}

func (e *PayloadTooLargeError) Error() string { return e.Message }

// DocumentBusyError signals a document whose ingestion task is still running,
// mapped to HTTP 409. Nothing was changed; the caller can retry once it ends.
type DocumentBusyError struct {
	DocumentID string
	TaskStatus string
}

func (e *DocumentBusyError) Error() string {
	return fmt.Sprintf("document %s is being ingested (task is %s); retry after it finishes", e.DocumentID, e.TaskStatus)
}

// resolveMaxUpsertBodyBytes resolves the HTTP body cap for PUT UPSERT_API.
// Explicit positive overrides are used verbatim (for unit tests); otherwise the
// environment variable is parsed and clamped to [64 KiB, 128 MiB].
func resolveMaxUpsertBodyBytes(override int64) int64 {
	if override > 0 {
		return override
	}
	raw, ok := os.LookupEnv(EnvExternalUpsertMaxBodyBytes)
	if !ok {
		return DefaultMaxUpsertBodyBytes
	}
	parsed, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || parsed <= 0 {
		return DefaultMaxUpsertBodyBytes
	}
	if parsed < MinMaxUpsertBodyBytes {
		return MinMaxUpsertBodyBytes
	}
	if parsed > MaxAllowedUpsertBodyBytes {
		return MaxAllowedUpsertBodyBytes
	}
	return parsed
}

// UpsertExternalDocumentRequest is the JSON payload for
// PUT /api/v1/datasets/:dataset_id/documents/external/:source_key.
type UpsertExternalDocumentRequest struct {
	SourceKey       string         `json:"source_key"`
	SourceNamespace string         `json:"source_namespace"`
	ConnectorID     *string        `json:"connector_id,omitempty"`
	Filename        string         `json:"filename"`
	Title           string         `json:"title"`
	ContentMarkdown *string        `json:"content_markdown"`
	ContentSHA256   string         `json:"content_sha256"`
	MetaFields      map[string]any `json:"meta_fields"`
	AutoParse       *bool          `json:"auto_parse"`
}

// UpsertExternalDocumentInput carries path and body inputs into Service.Upsert.
type UpsertExternalDocumentInput struct {
	DatasetID     string
	PathSourceKey string
	Body          UpsertExternalDocumentRequest
}

// UpsertExternalDocumentResponse is returned in data for PUT external upsert.
type UpsertExternalDocumentResponse struct {
	Status           string  `json:"status"`
	DatasetID        string  `json:"dataset_id"`
	DocumentID       string  `json:"document_id"`
	SourceNamespace  string  `json:"source_namespace"`
	SourceKey        string  `json:"source_key"`
	ConnectorID      *string `json:"connector_id,omitempty"`
	ContentSHA256    string  `json:"content_sha256"`
	MetaFieldsSHA256 string  `json:"meta_fields_sha256"`
	AutoParse        bool    `json:"auto_parse"`
	ParseTriggered   bool    `json:"parse_triggered"`
}

// DeleteExternalDocumentInput carries path and query inputs into Service.Delete.
type DeleteExternalDocumentInput struct {
	DatasetID       string
	PathSourceKey   string
	SourceNamespace string
	ConnectorID     string
}

// DeleteExternalDocumentResponse is returned in data for DELETE external revoke.
type DeleteExternalDocumentResponse struct {
	Status          string  `json:"status"`
	DatasetID       string  `json:"dataset_id"`
	DocumentID      string  `json:"document_id,omitempty"`
	SourceNamespace string  `json:"source_namespace"`
	SourceKey       string  `json:"source_key"`
	ConnectorID     *string `json:"connector_id,omitempty"`
}

type normalizedUpsertInput struct {
	datasetID        string
	sourceNamespace  string
	sourceKey        string
	connectorID      *string
	filename         string
	contentMarkdown  string
	contentSHA256    string
	metaFields       map[string]any
	metaFieldsSHA256 string
	autoParse        bool
}

type normalizedDeleteInput struct {
	datasetID       string
	sourceNamespace string
	sourceKey       string
	connectorID     *string
}

func validateAndNormalizeUpsert(in UpsertExternalDocumentInput) (*normalizedUpsertInput, error) {
	return validateAndNormalizeUpsertWithLimit(in, DefaultMaxContentMarkdownBytes)
}

func validateAndNormalizeUpsertWithLimit(in UpsertExternalDocumentInput, maxContentBytes int) (*normalizedUpsertInput, error) {
	if maxContentBytes <= 0 {
		maxContentBytes = DefaultMaxContentMarkdownBytes
	}
	datasetID, err := validateDatasetID(in.DatasetID)
	if err != nil {
		return nil, err
	}
	sourceKey, err := validateSourceKey(in.PathSourceKey)
	if err != nil {
		return nil, err
	}
	if in.Body.SourceKey != "" && in.Body.SourceKey != sourceKey {
		return nil, &ValidationError{Message: "body source_key must match path :source_key"}
	}

	sourceNamespace, err := validateSourceNamespace(in.Body.SourceNamespace)
	if err != nil {
		return nil, err
	}

	var rawConnectorID string
	if in.Body.ConnectorID != nil {
		rawConnectorID = *in.Body.ConnectorID
	}
	connectorID, err := validateOptionalConnectorID(rawConnectorID)
	if err != nil {
		return nil, err
	}

	if in.Body.ContentMarkdown == nil || strings.TrimSpace(*in.Body.ContentMarkdown) == "" {
		return nil, &ValidationError{Message: "content_markdown is required and must not be empty"}
	}
	contentMarkdown := *in.Body.ContentMarkdown
	if len(contentMarkdown) > maxContentBytes {
		return nil, &PayloadTooLargeError{Message: fmt.Sprintf("content_markdown exceeds maximum allowed size of %d bytes", maxContentBytes)}
	}
	computedContentSHA := ComputeContentSHA256(contentMarkdown)

	if in.Body.ContentSHA256 != "" {
		normalizedSupplied := strings.ToLower(strings.TrimSpace(in.Body.ContentSHA256))
		if !isHexSHA256(normalizedSupplied) {
			return nil, &ValidationError{Message: "content_sha256 must be a 64-character hex SHA-256 digest"}
		}
		if normalizedSupplied != computedContentSHA {
			return nil, &ValidationError{Message: "content_sha256 does not match content_markdown"}
		}
	}

	metaFieldsSHA, err := CanonicalMetaFieldsSHA256(in.Body.MetaFields)
	if err != nil {
		return nil, &ValidationError{Message: fmt.Sprintf("invalid meta_fields: %v", err)}
	}

	autoParse := true
	if in.Body.AutoParse != nil {
		autoParse = *in.Body.AutoParse
	}

	filename := SanitizeExternalFilename(in.Body.Filename, in.Body.Title, sourceKey)

	return &normalizedUpsertInput{
		datasetID:        datasetID,
		sourceNamespace:  sourceNamespace,
		sourceKey:        sourceKey,
		connectorID:      connectorID,
		filename:         filename,
		contentMarkdown:  contentMarkdown,
		contentSHA256:    computedContentSHA,
		metaFields:       in.Body.MetaFields,
		metaFieldsSHA256: metaFieldsSHA,
		autoParse:        autoParse,
	}, nil
}

func validateAndNormalizeDelete(in DeleteExternalDocumentInput) (*normalizedDeleteInput, error) {
	datasetID, err := validateDatasetID(in.DatasetID)
	if err != nil {
		return nil, err
	}
	sourceKey, err := validateSourceKey(in.PathSourceKey)
	if err != nil {
		return nil, err
	}
	sourceNamespace, err := validateSourceNamespace(in.SourceNamespace)
	if err != nil {
		return nil, err
	}
	connectorID, err := validateOptionalConnectorID(in.ConnectorID)
	if err != nil {
		return nil, err
	}
	return &normalizedDeleteInput{
		datasetID:       datasetID,
		sourceNamespace: sourceNamespace,
		sourceKey:       sourceKey,
		connectorID:     connectorID,
	}, nil
}

func validateDatasetID(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return "", &ValidationError{Message: "dataset_id is required"}
	}
	if len(id) > MaxDatasetIDLen {
		return "", &ValidationError{Message: fmt.Sprintf("dataset_id exceeds %d bytes", MaxDatasetIDLen)}
	}
	if containsControlChar(id) {
		return "", &ValidationError{Message: "dataset_id contains invalid control characters"}
	}
	return id, nil
}

func validateSourceKey(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", &ValidationError{Message: "source_key is required"}
	}
	if len(raw) > MaxSourceKeyLen {
		return "", &ValidationError{Message: fmt.Sprintf("source_key exceeds %d bytes", MaxSourceKeyLen)}
	}
	if containsControlChar(raw) {
		return "", &ValidationError{Message: "source_key contains invalid control characters"}
	}
	return raw, nil
}

func validateSourceNamespace(raw string) (string, error) {
	if raw == "" {
		return DefaultSourceNamespace, nil
	}
	ns := strings.TrimSpace(raw)
	if ns == "" || ns != raw {
		return "", &ValidationError{Message: "source_namespace must not contain leading/trailing whitespace or be blank"}
	}
	if len(ns) > MaxSourceNamespaceLen {
		return "", &ValidationError{Message: fmt.Sprintf("source_namespace exceeds %d bytes", MaxSourceNamespaceLen)}
	}
	if containsControlChar(ns) || strings.Contains(ns, "/") || strings.Contains(ns, "\\") || strings.Contains(ns, "..") {
		return "", &ValidationError{Message: "source_namespace contains forbidden path or control characters"}
	}
	return ns, nil
}

func validateOptionalConnectorID(raw string) (*string, error) {
	if raw == "" {
		return nil, nil
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	if len(trimmed) > MaxConnectorIDLen {
		return nil, &ValidationError{Message: fmt.Sprintf("connector_id exceeds %d bytes", MaxConnectorIDLen)}
	}
	if containsControlChar(trimmed) || strings.Contains(trimmed, "/") || strings.Contains(trimmed, "\\") {
		return nil, &ValidationError{Message: "connector_id contains invalid characters"}
	}
	return &trimmed, nil
}

// ComputeContentSHA256 computes the lowercase hex SHA-256 digest of contentMarkdown.
func ComputeContentSHA256(contentMarkdown string) string {
	sum := sha256.Sum256([]byte(contentMarkdown))
	return hex.EncodeToString(sum[:])
}

// CanonicalMetaFieldsSHA256 computes a deterministic lowercase hex SHA-256 digest
// over canonical key-sorted JSON for metaFields. Nil and empty maps produce the
// same digest ("{}").
func CanonicalMetaFieldsSHA256(metaFields map[string]any) (string, error) {
	if len(metaFields) == 0 {
		sum := sha256.Sum256([]byte("{}"))
		return hex.EncodeToString(sum[:]), nil
	}
	normalized := normalizeCanonicalValue(metaFields)
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

func normalizeCanonicalValue(v any) any {
	switch typed := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for k, val := range typed {
			out[k] = normalizeCanonicalValue(val)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(typed))
		for k, val := range typed {
			out[fmt.Sprint(k)] = normalizeCanonicalValue(val)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, val := range typed {
			out[i] = normalizeCanonicalValue(val)
		}
		return out
	default:
		return v
	}
}

// SanitizeExternalFilename produces a safe basename without path traversal or
// directory separators and ensures a RAGFlow-supported markdown extension.
func SanitizeExternalFilename(filename, title, sourceKey string) string {
	for _, candidate := range []string{filename, title, sourceKey} {
		if cleaned := sanitizeSingleFilenameCandidate(candidate); cleaned != "" {
			return ensureMarkdownExtension(cleaned)
		}
	}
	return "document.md"
}

func sanitizeSingleFilenameCandidate(raw string) string {
	s := strings.ToValidUTF8(strings.TrimSpace(raw), "")
	if s == "" {
		return ""
	}
	s = stripControlChars(s)
	// Normalize both POSIX and Windows separators before taking the basename.
	s = strings.ReplaceAll(s, "\\", "/")
	s = strings.TrimRight(s, "/")
	if s == "" {
		return ""
	}
	base := path.Base(s)
	if base == "" || base == "." || base == ".." || base == "/" {
		return ""
	}
	base = strings.ReplaceAll(base, "..", "_")
	base = unsafeFilenameCharsRE.ReplaceAllString(base, "_")
	base = strings.Trim(base, " ._")
	if base == "" {
		return ""
	}
	return base
}

func ensureMarkdownExtension(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".md", ".markdown", ".txt":
		// Keep native markdown/plain-text extensions compatible with content_markdown.
	default:
		name += ".md"
	}
	return utility.TruncateFilename(name, 255)
}

func containsControlChar(s string) bool {
	for _, r := range s {
		if r == 0 || unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func stripControlChars(s string) string {
	return strings.Map(func(r rune) rune {
		if r == 0 || unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

func isHexSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}
