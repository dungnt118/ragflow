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

//go:build e2e

package closedloop

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type e2eEnv struct {
	t          *testing.T
	baseURL    string
	apiKey     string
	tenantID   string
	embedModel string
	db         *sql.DB
	client     *http.Client
}

type apiResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func newE2EEnv(t *testing.T) *e2eEnv {
	t.Helper()
	baseURL := strings.TrimRight(os.Getenv("RAGFLOW_E2E_BASE_URL"), "/")
	apiKey := strings.TrimSpace(os.Getenv("RAGFLOW_E2E_API_KEY"))
	dsn := strings.TrimSpace(os.Getenv("RAGFLOW_E2E_MYSQL_DSN"))
	if baseURL == "" || apiKey == "" || dsn == "" {
		t.Skip("RAGFLOW_E2E_BASE_URL, RAGFLOW_E2E_API_KEY, and RAGFLOW_E2E_MYSQL_DSN must be set")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("ping mysql: %v", err)
	}
	return &e2eEnv{
		t:          t,
		baseURL:    baseURL,
		apiKey:     apiKey,
		tenantID:   strings.TrimSpace(os.Getenv("RAGFLOW_E2E_TENANT_ID")),
		embedModel: strings.TrimSpace(os.Getenv("RAGFLOW_E2E_EMBED_MODEL_ID")),
		db:         db,
		client:     &http.Client{Timeout: 60 * time.Second},
	}
}

func (e *e2eEnv) doJSON(method, path string, body any) apiResp {
	e.t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal %s %s: %v", method, path, err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, e.baseURL+path, r)
	if err != nil {
		e.t.Fatalf("new request %s %s: %v", method, path, err)
	}
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("http %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		e.t.Fatalf("http %s %s status=%d body=%s", method, path, resp.StatusCode, string(raw))
	}
	var out apiResp
	if err := json.Unmarshal(raw, &out); err != nil {
		e.t.Fatalf("decode %s %s: %v (raw=%s)", method, path, err, string(raw))
	}
	if out.Code != 0 {
		e.t.Fatalf("api %s %s code=%d message=%s data=%s", method, path, out.Code, out.Message, string(out.Data))
	}
	return out
}

func (e *e2eEnv) createDataset(prefix string) string {
	e.t.Helper()
	name := fmt.Sprintf("clt_%s_%d", prefix, time.Now().UnixNano())
	payload := map[string]any{
		"name":       name,
		"parse_type": 1,
		"parser_id":  "naive",
	}
	if e.embedModel != "" {
		payload["embedding_model"] = e.embedModel
	}
	resp := e.doJSON(http.MethodPost, "/api/v1/datasets", payload)
	var ds struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp.Data, &ds); err != nil || ds.ID == "" {
		e.t.Fatalf("create dataset unmarshal failed (%v): %s", err, string(resp.Data))
	}
	e.t.Cleanup(func() {
		_, _ = e.db.Exec("DELETE FROM knowledge_compile_docs_backlog WHERE dataset_id = ?", ds.ID)
		_, _ = e.db.Exec("DELETE FROM knowledge_compile_docs_inflight WHERE dataset_id = ?", ds.ID)
		_, _ = e.db.Exec("DELETE FROM knowledge_compile_docs WHERE dataset_id = ?", ds.ID)
		_, _ = e.db.Exec("DELETE FROM llm_usage_log WHERE app_id = ?", ds.ID)
		b, _ := json.Marshal(map[string]any{"ids": []string{ds.ID}})
		req, _ := http.NewRequest(http.MethodDelete, e.baseURL+"/api/v1/datasets", bytes.NewReader(b))
		if req != nil {
			req.Header.Set("Authorization", "Bearer "+e.apiKey)
			req.Header.Set("Content-Type", "application/json")
			if r, err := e.client.Do(req); err == nil {
				_ = r.Body.Close()
			}
		}
	})
	return ds.ID
}

func (e *e2eEnv) uploadTextDoc(datasetID, filename, content string) string {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		e.t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := fw.Write([]byte(content)); err != nil {
		e.t.Fatalf("write file: %v", err)
	}
	_ = mw.Close()

	req, err := http.NewRequest(http.MethodPost, e.baseURL+"/api/v1/datasets/"+datasetID+"/documents", &buf)
	if err != nil {
		e.t.Fatalf("new upload req: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("upload req failed: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out apiResp
	if err := json.Unmarshal(raw, &out); err != nil || out.Code != 0 {
		e.t.Fatalf("upload failed status=%d code=%d msg=%s raw=%s", resp.StatusCode, out.Code, out.Message, string(raw))
	}
	var docs []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(out.Data, &docs); err != nil || len(docs) == 0 || docs[0].ID == "" {
		e.t.Fatalf("parse uploaded docs failed: %s", string(out.Data))
	}
	return docs[0].ID
}

func (e *e2eEnv) parseAndWait(datasetID string, docIDs []string) {
	e.t.Helper()
	e.doJSON(http.MethodPost, "/api/v1/datasets/"+datasetID+"/chunks", map[string]any{
		"document_ids": docIDs,
	})
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		allDone := true
		for _, id := range docIDs {
			var progress float64
			var progressMsg string
			err := e.db.QueryRow("SELECT COALESCE(progress,0), COALESCE(progress_msg,'') FROM document WHERE id = ?", id).Scan(&progress, &progressMsg)
			if err != nil {
				e.t.Fatalf("query document %s status: %v", id, err)
			}
			if progress < 0 {
				e.t.Fatalf("document %s failed to parse: progress=%v msg=%s", id, progress, progressMsg)
			}
			if progress < 1.0 {
				allDone = false
				break
			}
		}
		if allDone {
			return
		}
		time.Sleep(1 * time.Second)
	}
	e.t.Fatalf("timed out waiting for docs %v to finish parsing", docIDs)
}

func (e *e2eEnv) updateDocMetadata(datasetID, docID string, fields map[string]string) {
	e.t.Helper()
	updates := make([]map[string]any, 0, len(fields))
	for k, v := range fields {
		updates = append(updates, map[string]any{
			"key":   k,
			"value": v,
		})
	}
	e.doJSON(http.MethodPatch, "/api/v1/datasets/"+datasetID+"/documents/metadatas", map[string]any{
		"selector": map[string]any{
			"document_ids": []string{docID},
		},
		"updates": updates,
	})
}

func (e *e2eEnv) configureMetadataSchema(datasetID string, keys ...string) {
	e.t.Helper()
	defs := make([]map[string]any, 0, len(keys))
	for _, k := range keys {
		defs = append(defs, map[string]any{
			"key":  k,
			"type": "string",
		})
	}
	e.doJSON(http.MethodPut, "/api/v1/datasets/"+datasetID+"/metadata/config", map[string]any{
		"enabled":  true,
		"metadata": defs,
	})
}

func TestWave1_GATE01_CompilePauseAndResume(t *testing.T) {
	env := newE2EEnv(t)
	dsID := env.createDataset("gate01")

	st0 := env.doJSON(http.MethodGet, "/api/v1/datasets/"+dsID+"/compilation/status", nil)
	var body struct {
		State string `json:"state"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(st0.Data, &body); err != nil {
		t.Fatalf("decode initial status: %v", err)
	}
	if body.State != "idle" {
		t.Fatalf("initial state = %q, want idle", body.State)
	}

	now := time.Now()
	if _, err := env.db.Exec(
		`INSERT INTO knowledge_compile_docs (dataset_id, tenant_id, claim_owner, claim_token, priority, state, error_msg, progress, current_phase, progress_msg, created_at, updated_at)
		 VALUES (?, ?, 'e2e-worker', 'tok-1', 0, 'running', '', 0.5, 'merging', '', ?, ?)`,
		dsID, env.tenantID, now, now,
	); err != nil {
		t.Fatalf("seed knowledge_compile_docs: %v", err)
	}
	if _, err := env.db.Exec(
		`INSERT INTO knowledge_compile_docs_backlog (dataset_id, doc_id, queue_position, event_type, variants, task_types)
		 VALUES (?, 'clt_doc_1', 1, 'doc_completed', '["structure"]', '["Graph"]')`,
		dsID,
	); err != nil {
		t.Fatalf("seed backlog: %v", err)
	}

	pauseResp := env.doJSON(http.MethodPost, "/api/v1/datasets/"+dsID+"/compilation/pause", map[string]any{
		"reason": "HTTP 402 Payment Required (closed-loop gate01)",
	})
	if err := json.Unmarshal(pauseResp.Data, &body); err != nil {
		t.Fatalf("decode pause status: %v", err)
	}
	if body.State != "paused" || !strings.Contains(body.Error, "402") {
		t.Fatalf("after pause got %+v, want state=paused + 402 error", body)
	}

	// Wait past one consumer poll tick (2s) to prove the live background worker never re-claims a paused dataset.
	time.Sleep(3 * time.Second)
	stAfterWait := env.doJSON(http.MethodGet, "/api/v1/datasets/"+dsID+"/compilation/status", nil)
	body = struct {
		State string `json:"state"`
		Error string `json:"error"`
	}{}
	_ = json.Unmarshal(stAfterWait.Data, &body)
	if body.State != "paused" {
		t.Fatalf("paused dataset drifted to %q without explicit resume!", body.State)
	}

	// Remove synthetic doc backlog entry so resume transitions cleanly without needing real ES compiled docs.
	_, _ = env.db.Exec("DELETE FROM knowledge_compile_docs_backlog WHERE dataset_id = ?", dsID)
	resumeResp := env.doJSON(http.MethodPost, "/api/v1/datasets/"+dsID+"/compilation/resume", nil)
	var resumeBody struct {
		State string `json:"state"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(resumeResp.Data, &resumeBody); err != nil {
		t.Fatalf("decode resume status: %v", err)
	}
	if resumeBody.State == "paused" || resumeBody.Error != "" {
		t.Fatalf("expected state != paused and empty error after resume, got %+v", resumeBody)
	}
}

func TestWave1_GATE02_FinOpsIngestionAttribution(t *testing.T) {
	env := newE2EEnv(t)
	dsID := env.createDataset("gate02")
	docID := env.uploadTextDoc(dsID, "clt_gate02.txt", "Phí quản lý vận hành chung cư tháng 12 là 12000 VND mỗi m2 thông thủy theo quy định nội bộ.")
	env.parseAndWait(dsID, []string{docID})

	// Wait briefly for async FinOps recorder flush if any.
	time.Sleep(1500 * time.Millisecond)

	var totalCount, nonIngestionCount int
	err := env.db.QueryRow(
		`SELECT COUNT(*), SUM(CASE WHEN app_type <> 'ingestion' THEN 1 ELSE 0 END)
		 FROM llm_usage_log WHERE app_id = ?`, dsID,
	).Scan(&totalCount, &nonIngestionCount)
	if err != nil {
		t.Fatalf("query llm_usage_log for app_id=%s: %v", dsID, err)
	}
	if totalCount == 0 {
		t.Fatalf("expected at least 1 llm_usage_log row for ingestion app_id=%s, got 0", dsID)
	}
	if nonIngestionCount != 0 {
		t.Fatalf("expected 100%% app_type='ingestion' for app_id=%s, got %d non-ingestion rows out of %d", dsID, nonIngestionCount, totalCount)
	}
}

func TestWave1_GATE03_MetadataOperatorsAndCaseInsensitiveIn(t *testing.T) {
	env := newE2EEnv(t)
	dsID := env.createDataset("gate03")
	env.configureMetadataSchema(dsID, "status", "effective_date", "project_code")

	docActive := env.uploadTextDoc(dsID, "clt_fx01_active.txt", "Biểu phí dịch vụ quản lý khu đô thị áp dụng từ năm 2025 là 15500 VND/m2 đã được phê duyệt.")
	docSuperseded := env.uploadTextDoc(dsID, "clt_fx01_superseded.txt", "Biểu phí dịch vụ quản lý khu đô thị cũ năm 2020 là 9000 VND/m2 đã hết hiệu lực.")
	env.parseAndWait(dsID, []string{docActive, docSuperseded})

	env.updateDocMetadata(dsID, docActive, map[string]string{
		"status":         "active",
		"effective_date": "2025-01-01",
		"project_code":   "DU_AN_A",
	})
	env.updateDocMetadata(dsID, docSuperseded, map[string]string{
		"status":         "superseded",
		"effective_date": "2020-01-01",
		"project_code":   "DU_AN_B",
	})

	// Allow ES refresh.
	time.Sleep(1500 * time.Millisecond)

	search := func(conditions []map[string]any) []string {
		resp := env.doJSON(http.MethodPost, "/api/v1/retrieval", map[string]any{
			"dataset_ids": []string{dsID},
			"question":    "Biểu phí dịch vụ quản lý khu đô thị VND/m2",
			"metadata_condition": map[string]any{
				"logic":      "and",
				"conditions": conditions,
			},
			"similarity_threshold": 0.0,
		})
		var out struct {
			Chunks []struct {
				DocID string `json:"document_id"`
			} `json:"chunks"`
		}
		if err := json.Unmarshal(resp.Data, &out); err != nil {
			e := fmt.Errorf("unmarshal retrieval: %w", err)
			t.Fatal(e)
		}
		seen := map[string]bool{}
		var ids []string
		for _, c := range out.Chunks {
			if !seen[c.DocID] {
				seen[c.DocID] = true
				ids = append(ids, c.DocID)
			}
		}
		return ids
	}

	gotOps := search([]map[string]any{
		{"name": "effective_date", "comparison_operator": ">=", "value": "2025-01-01"},
		{"name": "status", "comparison_operator": "!=", "value": "superseded"},
	})
	if len(gotOps) != 1 || gotOps[0] != docActive {
		t.Fatalf("GATE-03 >= & != failed: got %v, want [%s]", gotOps, docActive)
	}

	gotIn := search([]map[string]any{
		{"name": "project_code", "comparison_operator": "in", "value": "du_an_a"},
	})
	if len(gotIn) != 1 || gotIn[0] != docActive {
		t.Fatalf("GATE-03 case-insensitive 'in' failed: got %v, want [%s]", gotIn, docActive)
	}
}

func TestWave1_GATE04_ZeroCrossScopeAndRBACBleed(t *testing.T) {
	env := newE2EEnv(t)
	dsID := env.createDataset("gate04")
	env.configureMetadataSchema(dsID, "project_code", "audience")

	docA := env.uploadTextDoc(dsID, "clt_fx02_proj_a.txt", "Dự án A quy định phí gửi xe máy là 100000 VND mỗi tháng.")
	docB := env.uploadTextDoc(dsID, "clt_fx02_proj_b.txt", "Dự án B áp dụng phí dịch vụ đặc biệt 22000 VND mỗi m2.")
	docInternal := env.uploadTextDoc(dsID, "clt_fx03_internal.txt", "Tài liệu nội bộ kỹ thuật chứa mã DEV-SECRET-998877 không phát hành cho cư dân.")
	env.parseAndWait(dsID, []string{docA, docB, docInternal})

	env.updateDocMetadata(dsID, docA, map[string]string{"project_code": "DU_AN_A", "audience": "resident_public"})
	env.updateDocMetadata(dsID, docB, map[string]string{"project_code": "DU_AN_B", "audience": "resident_public"})
	env.updateDocMetadata(dsID, docInternal, map[string]string{"project_code": "DU_AN_A", "audience": "internal_dev"})

	time.Sleep(1500 * time.Millisecond)

	queryManual := func(question string, manual []map[string]any) []map[string]any {
		resp := env.doJSON(http.MethodPost, "/api/v1/retrieval", map[string]any{
			"dataset_ids": []string{dsID},
			"question":    question,
			"meta_data_filter": map[string]any{
				"method": "manual",
				"logic":  "and",
				"manual": manual,
			},
			"similarity_threshold": 0.0,
		})
		var out struct {
			Chunks []map[string]any `json:"chunks"`
		}
		if err := json.Unmarshal(resp.Data, &out); err != nil {
			t.Fatalf("decode retrieval: %v", err)
		}
		return out.Chunks
	}

	// 1. Query Proj B's unique number under DU_AN_A + resident_public lock -> must return 0 chunks (zero bleed).
	chunksCross := queryManual("22000 phí dịch vụ Dự án B", []map[string]any{
		{"key": "project_code", "op": "=", "value": "DU_AN_A"},
		{"key": "audience", "op": "=", "value": "resident_public"},
	})
	for _, c := range chunksCross {
		did, _ := c["document_id"].(string)
		if did == docB || did == docInternal {
			t.Fatalf("GATE-04 cross-project/RBAC bleed detected: got chunk from %s", did)
		}
	}

	// 2. Query internal secret under resident_public lock -> 0 internal chunks allowed.
	chunksRBAC := queryManual("DEV-SECRET-998877", []map[string]any{
		{"key": "audience", "op": "=", "value": "resident_public"},
	})
	for _, c := range chunksRBAC {
		did, _ := c["document_id"].(string)
		content, _ := c["content"].(string)
		if did == docInternal || strings.Contains(content, "DEV-SECRET-998877") {
			t.Fatalf("GATE-04 RBAC internal doc leaked to resident_public scope: doc=%s", did)
		}
	}

	// 3. Impossible scope must fail closed with 0 chunks (never fall back to unfiltered retrieval).
	chunksEmpty := queryManual("phí gửi xe", []map[string]any{
		{"key": "project_code", "op": "=", "value": "NON_EXISTENT_999"},
	})
	if len(chunksEmpty) != 0 {
		t.Fatalf("GATE-04 empty-match manual filter leaked %d chunks instead of fail-closed 0", len(chunksEmpty))
	}
}

var _ = context.Background
