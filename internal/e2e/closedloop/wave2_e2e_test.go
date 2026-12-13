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
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func (e *e2eEnv) createDatasetWithConfig(prefix, parserID string, parserConfig map[string]any) string {
	e.t.Helper()
	name := fmt.Sprintf("clt_%s_%d", prefix, time.Now().UnixNano())
	payload := map[string]any{
		"name":       name,
		"parse_type": 1,
		"parser_id":  parserID,
	}
	if e.embedModel != "" {
		payload["embedding_model"] = e.embedModel
	}
	if len(parserConfig) > 0 {
		payload["parser_config"] = parserConfig
	}
	resp := e.doJSON(http.MethodPost, "/api/v1/datasets", payload)
	var ds struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp.Data, &ds); err != nil || ds.ID == "" {
		e.t.Fatalf("create dataset %q unmarshal failed (%v): %s", name, err, string(resp.Data))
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

func (e *e2eEnv) uploadBytesDoc(datasetID, filename string, data []byte) string {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		e.t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := fw.Write(data); err != nil {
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

func (e *e2eEnv) listDocChunks(datasetID, docID string) []string {
	e.t.Helper()
	resp := e.doJSON(http.MethodGet, fmt.Sprintf("/api/v1/datasets/%s/documents/%s/chunks?page=1&page_size=100", datasetID, docID), nil)
	var payload struct {
		Chunks []map[string]any `json:"chunks"`
	}
	if err := json.Unmarshal(resp.Data, &payload); err != nil {
		e.t.Fatalf("decode chunks response: %v (raw=%s)", err, string(resp.Data))
	}
	out := make([]string, 0, len(payload.Chunks))
	for _, ck := range payload.Chunks {
		if s, _ := ck["content"].(string); s != "" {
			out = append(out, s)
			continue
		}
		if s, _ := ck["content_with_weight"].(string); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func randomHex32(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}
	return hex.EncodeToString(b)
}

func discoverContainerIPv4(t *testing.T) string {
	t.Helper()
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Fatalf("net.Interfaces: %v", err)
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipNet, ok := a.(*net.IPNet); ok {
				if ip4 := ipNet.IP.To4(); ip4 != nil && !ip4.IsLoopback() {
					return ip4.String()
				}
			}
		}
	}
	t.Fatal("could not find non-loopback IPv4 address for mock vision server")
	return ""
}

// buildMinimalBlankPDF generates a valid 1-page PDF 1.4 with an empty page
// stream (0 text operators) so DeepDoc extracts 0 characters while pdfium can
// render the page to an image for AutoOCROnEmptyScan Vision fallback.
func buildMinimalBlankPDF() []byte {
	objects := []string{
		"1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n",
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n",
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R >>\nendobj\n",
		"4 0 obj\n<< /Length 0 >>\nstream\n\nendstream\nendobj\n",
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = buf.Len()
		buf.WriteString(obj)
	}
	xrefOffset := buf.Len()
	buf.WriteString(fmt.Sprintf("xref\n0 %d\n", len(objects)+1))
	buf.WriteString("0000000000 65535 f \n")
	for i := 1; i <= len(objects); i++ {
		buf.WriteString(fmt.Sprintf("%010d 00000 n \n", offsets[i]))
	}
	buf.WriteString(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xrefOffset))
	return buf.Bytes()
}

// buildMinimalXLSXTable creates an in-memory .xlsx workbook with a 2-row
// merged header (row 1 unstyled group header, row 2 bold sub-headers) so
// spreadsheet header detection selects row 2 (HeaderRows == 2) followed by 14
// unstyled data rows carrying ROW_01..ROW_14 markers.
func buildMinimalXLSXTable(t *testing.T) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()

	const sheet = "Sheet1"
	if err := f.SetCellValue(sheet, "A1", "Hạng mục dịch vụ"); err != nil {
		t.Fatalf("set A1: %v", err)
	}
	if err := f.SetCellValue(sheet, "B1", "Biểu giá"); err != nil {
		t.Fatalf("set B1: %v", err)
	}
	if err := f.MergeCell(sheet, "A1", "A2"); err != nil {
		t.Fatalf("merge A1:A2: %v", err)
	}
	if err := f.MergeCell(sheet, "B1", "C1"); err != nil {
		t.Fatalf("merge B1:C1: %v", err)
	}

	boldStyle, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		t.Fatalf("create bold style: %v", err)
	}
	if err := f.SetCellValue(sheet, "B2", "Đơn giá"); err != nil {
		t.Fatalf("set B2: %v", err)
	}
	if err := f.SetCellValue(sheet, "C2", "Đơn vị"); err != nil {
		t.Fatalf("set C2: %v", err)
	}
	if err := f.SetCellStyle(sheet, "B2", "C2", boldStyle); err != nil {
		t.Fatalf("style B2:C2: %v", err)
	}

	for i := 1; i <= 14; i++ {
		r := i + 2
		if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", r), fmt.Sprintf("Dich vu %02d ROW_%02d", i, i)); err != nil {
			t.Fatalf("set A%d: %v", r, err)
		}
		if err := f.SetCellValue(sheet, fmt.Sprintf("B%d", r), (10+i)*1000); err != nil {
			t.Fatalf("set B%d: %v", r, err)
		}
		if err := f.SetCellValue(sheet, fmt.Sprintf("C%d", r), "VND/m2"); err != nil {
			t.Fatalf("set C%d: %v", r, err)
		}
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("write xlsx buffer: %v", err)
	}
	return buf.Bytes()
}

func TestWave2_GATE05A_TableChunkerRowsAndMultiLevelHeaders(t *testing.T) {
	env := newE2EEnv(t)
	dsID := env.createDatasetWithConfig("gate05a", "table", map[string]any{
		"TableChunker:FastFoxesJump": map[string]any{
			"rows_per_chunk": 5,
			"include_header": true,
		},
	})

	xlsxBytes := buildMinimalXLSXTable(t)
	docID := env.uploadBytesDoc(dsID, "clt_doc_multipage_table.xlsx", xlsxBytes)
	env.parseAndWait(dsID, []string{docID})

	// Wait briefly for Elasticsearch index refresh after ingestion marks progress=1.0.
	var chunks []string
	refreshDeadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(refreshDeadline) {
		chunks = env.listDocChunks(dsID, docID)
		if len(chunks) > 0 {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if len(chunks) < 3 {
		var parserID, progressMsg, parserCfg string
		var chunkNum int
		_ = env.db.QueryRow(`SELECT COALESCE(parser_id,''), COALESCE(chunk_num,0), COALESCE(progress_msg,''), COALESCE(CAST(parser_config AS CHAR),'') FROM document WHERE id = ?`, docID).Scan(&parserID, &chunkNum, &progressMsg, &parserCfg)
		t.Fatalf("GATE-05A: got %d chunks for 14 rows with rows_per_chunk=5, want >= 3 (db parser_id=%q chunk_num=%d progress_msg=%q parser_config=%s)", len(chunks), parserID, chunkNum, progressMsg, parserCfg)
	}
	combined := strings.Join(chunks, "\n")
	for i, content := range chunks {
		if !strings.Contains(content, "Hạng mục dịch vụ") ||
			!strings.Contains(content, "Biểu giá") ||
			!strings.Contains(content, "Đơn giá") ||
			!strings.Contains(content, "Đơn vị") {
			t.Fatalf("GATE-05A: chunk %d missing multi-level table header: %s", i, content)
		}
	}
	for i := 1; i <= 14; i++ {
		marker := fmt.Sprintf("ROW_%02d", i)
		if !strings.Contains(combined, marker) {
			t.Fatalf("GATE-05A: missing row marker %s across %d chunks", marker, len(chunks))
		}
	}
}

func TestWave2_GATE05B_DatasetIndexRebuild(t *testing.T) {
	env := newE2EEnv(t)
	dsID := env.createDataset("gate05b")

	docA := env.uploadTextDoc(dsID, "clt_resync_a.txt", "Quy trình vận hành thang máy khu đô thị mã RESYNC_ALPHA_77123 áp dụng trực tiếp.")
	docB := env.uploadTextDoc(dsID, "clt_resync_b.txt", "Quy định bãi đỗ xe máy khu dân cư mã RESYNC_BETA_88234 cập nhật định kỳ.")
	env.parseAndWait(dsID, []string{docA, docB})

	env.updateDocMetadata(dsID, docA, map[string]string{"project_code": "RESYNC_A"})
	env.updateDocMetadata(dsID, docB, map[string]string{"project_code": "RESYNC_B"})

	dryResp := env.doJSON(http.MethodPost, "/api/v1/datasets/"+dsID+"/documents/resync", map[string]any{
		"dry_run": true,
	})
	var resyncOut struct {
		DatasetID  string `json:"dataset_id"`
		DryRun     bool   `json:"dry_run"`
		Total      int    `json:"total"`
		Authorized int    `json:"authorized"`
		Started    int    `json:"started"`
		Failed     int    `json:"failed"`
	}
	if err := json.Unmarshal(dryResp.Data, &resyncOut); err != nil {
		t.Fatalf("decode dry_run resync: %v", err)
	}
	if !resyncOut.DryRun || resyncOut.Total != 2 || resyncOut.Authorized != 2 || resyncOut.Started != 0 {
		t.Fatalf("GATE-05B dry_run mismatch: %+v", resyncOut)
	}

	runResp := env.doJSON(http.MethodPost, "/api/v1/datasets/"+dsID+"/documents/resync", map[string]any{
		"delete": true,
	})
	resyncOut = struct {
		DatasetID  string `json:"dataset_id"`
		DryRun     bool   `json:"dry_run"`
		Total      int    `json:"total"`
		Authorized int    `json:"authorized"`
		Started    int    `json:"started"`
		Failed     int    `json:"failed"`
	}{}
	if err := json.Unmarshal(runResp.Data, &resyncOut); err != nil {
		t.Fatalf("decode resync run: %v", err)
	}
	if resyncOut.DryRun || resyncOut.Started != 2 || resyncOut.Failed != 0 {
		t.Fatalf("GATE-05B rebuild mismatch: %+v", resyncOut)
	}

	// Wait for re-ingested tasks to finish and documents to reach >= 1.0 progress with chunks rebuilt.
	completed := false
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		allDone := true
		for _, id := range []string{docA, docB} {
			var taskStatus string
			var docProgress float64
			var docChunkNum int
			err := env.db.QueryRow(
				`SELECT COALESCE(t.status,''), COALESCE(d.progress,0), COALESCE(d.chunk_num,0)
				 FROM document d
				 LEFT JOIN ingestion_task t ON t.document_id = d.id
				 WHERE d.id = ?
				 ORDER BY t.create_time DESC
				 LIMIT 1`, id,
			).Scan(&taskStatus, &docProgress, &docChunkNum)
			if err != nil {
				t.Fatalf("poll resync doc %s: %v", id, err)
			}
			if strings.EqualFold(taskStatus, "FAILED") || docProgress < 0 {
				t.Fatalf("resync doc %s failed: taskStatus=%q progress=%v", id, taskStatus, docProgress)
			}
			if !strings.EqualFold(taskStatus, "COMPLETED") || docProgress < 1.0 || docChunkNum <= 0 {
				allDone = false
				break
			}
		}
		if allDone {
			completed = true
			break
		}
		time.Sleep(1 * time.Second)
	}
	if !completed {
		t.Fatalf("GATE-05B: resync polling timed out after 90s")
	}
	time.Sleep(1500 * time.Millisecond)

	retResp := env.doJSON(http.MethodPost, "/api/v1/retrieval", map[string]any{
		"dataset_ids": []string{dsID},
		"question":    "RESYNC_ALPHA_77123 thang máy",
		"metadata_condition": map[string]any{
			"logic": "and",
			"conditions": []map[string]any{
				{"name": "project_code", "comparison_operator": "=", "value": "RESYNC_A"},
			},
		},
		"similarity_threshold": 0.0,
	})
	var retOut struct {
		Chunks []struct {
			DocID   string `json:"document_id"`
			Content string `json:"content"`
		} `json:"chunks"`
	}
	if err := json.Unmarshal(retResp.Data, &retOut); err != nil {
		t.Fatalf("decode retrieval: %v", err)
	}
	foundA := false
	for _, ck := range retOut.Chunks {
		if ck.DocID == docB {
			t.Fatalf("GATE-05B: unexpected docB chunk under RESYNC_A filter")
		}
		if ck.DocID == docA && strings.Contains(ck.Content, "RESYNC_ALPHA_77123") {
			foundA = true
		}
	}
	if !foundA {
		t.Fatalf("GATE-05B: rebuilt dataset missing docA chunk under metadata filter, got chunks=%+v", retOut.Chunks)
	}
}

func TestWave2_GATE05C_ScanPDFOCRFallbackAndWikiPresets(t *testing.T) {
	env := newE2EEnv(t)

	// 1. Verify sop_qltn wiki preset is exposed via API.
	presetsResp := env.doJSON(http.MethodGet, "/api/v1/compilation-templates/wiki-presets", nil)
	var presets []struct {
		ID          string `json:"id"`
		Topic       string `json:"topic"`
		Instruction string `json:"instruction"`
		Example     string `json:"example"`
	}
	if err := json.Unmarshal(presetsResp.Data, &presets); err != nil {
		t.Fatalf("decode wiki-presets: %v", err)
	}
	foundSOP := false
	for _, p := range presets {
		if p.ID == "sop_qltn" && p.Topic == "sop_qltn" && strings.TrimSpace(p.Instruction) != "" && strings.TrimSpace(p.Example) != "" {
			foundSOP = true
			break
		}
	}
	if !foundSOP {
		t.Fatalf("GATE-05C: sop_qltn preset missing or incomplete in /api/v1/compilation-templates/wiki-presets: %+v", presets)
	}

	// 2. Start reachable mock OpenAI-compatible Vision server for scan PDF OCR fallback.
	var mockHits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		_ = r.Body.Close()
		mockHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":      "chatcmpl-clt-scan",
			"object":  "chat.completion",
			"created": time.Now().Unix(),
			"model":   "clt-scan-vlm",
			"choices": []map[string]any{
				{
					"index": 0,
					"message": map[string]any{
						"role":    "assistant",
						"content": "BIEN_BAN_SCAN_OCR_TOKEN_98765 Noi dung ban scan da duoc nhan dien.",
					},
					"finish_reason": "stop",
				},
			},
			"usage": map[string]any{
				"prompt_tokens":     15,
				"completion_tokens": 12,
				"total_tokens":      27,
			},
		})
	})

	ln, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatalf("listen mock vision server: %v", err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	})

	hostIP := discoverContainerIPv4(t)
	tcpAddr := ln.Addr().(*net.TCPAddr)
	mockBaseURL := fmt.Sprintf("http://%s:%d/v1", hostIP, tcpAddr.Port)

	// 3. Register temporary Image2Text (model_type=8) OpenAI-API-Compatible model row pointing to mock server.
	var userID string
	if err := env.db.QueryRow(
		`SELECT user_id FROM user_tenant WHERE tenant_id = ? AND status = '1' LIMIT 1`, env.tenantID,
	).Scan(&userID); err != nil || userID == "" {
		userID = env.tenantID
	}

	var providerID string
	createdProvider := false
	err = env.db.QueryRow(
		`SELECT id FROM tenant_model_provider WHERE provider_name = 'OpenAI-API-Compatible' AND tenant_id = ? LIMIT 1`,
		env.tenantID,
	).Scan(&providerID)
	if err != nil || providerID == "" {
		providerID = randomHex32(t)
		createdProvider = true
		nowMs := time.Now().UnixMilli()
		if _, perr := env.db.Exec(
			`INSERT INTO tenant_model_provider (id, user_id, provider_name, tenant_id, create_time, update_time)
			 VALUES (?, ?, 'OpenAI-API-Compatible', ?, ?, ?)`,
			providerID, userID, env.tenantID, nowMs, nowMs,
		); perr != nil {
			t.Fatalf("insert temp provider: %v", perr)
		}
	}

	instanceID := randomHex32(t)
	modelID := randomHex32(t)
	extraBytes, _ := json.Marshal(map[string]string{"base_url": mockBaseURL})
	nowMs := time.Now().UnixMilli()
	if _, err := env.db.Exec(
		`INSERT INTO tenant_model_instance (id, instance_name, provider_id, api_key, status, extra, create_time, update_time)
		 VALUES (?, ?, ?, 'clt-mock-key', 'active', ?, ?, ?)`,
		instanceID, "clt_scan_inst_"+instanceID[:8], providerID, string(extraBytes), nowMs, nowMs,
	); err != nil {
		t.Fatalf("insert temp instance: %v", err)
	}
	if _, err := env.db.Exec(
		`INSERT INTO tenant_model (id, model_name, provider_id, instance_id, model_type, status, extra, create_time, update_time)
		 VALUES (?, 'clt-scan-vlm', ?, ?, 8, 'active', '{}', ?, ?)`,
		modelID, providerID, instanceID, nowMs, nowMs,
	); err != nil {
		t.Fatalf("insert temp model: %v", err)
	}
	t.Cleanup(func() {
		_, _ = env.db.Exec("DELETE FROM tenant_model WHERE id = ?", modelID)
		_, _ = env.db.Exec("DELETE FROM tenant_model_instance WHERE id = ?", instanceID)
		if createdProvider {
			_, _ = env.db.Exec("DELETE FROM tenant_model_provider WHERE id = ?", providerID)
		}
	})

	// 4. Ingest blank scan PDF with AutoOCROnEmptyScan pointing to the mock VLM.
	dsID := env.createDatasetWithConfig("gate05c", "naive", map[string]any{
		"Parser:HipSignsRhyme": map[string]any{
			"pdf": map[string]any{
				"parse_method":           "DeepDOC",
				"auto_ocr_on_empty_scan": true,
				"auto_ocr_model_id":      modelID,
			},
		},
	})
	docID := env.uploadBytesDoc(dsID, "clt_doc_scan_pdf.pdf", buildMinimalBlankPDF())
	env.parseAndWait(dsID, []string{docID})

	if mockHits.Load() < 1 {
		t.Fatalf("GATE-05C: expected mock VLM server to be invoked for blank scan PDF, hits=%d", mockHits.Load())
	}
	chunks := env.listDocChunks(dsID, docID)
	combined := strings.Join(chunks, "\n")
	if !strings.Contains(combined, "BIEN_BAN_SCAN_OCR_TOKEN_98765") {
		t.Fatalf("GATE-05C: scan PDF chunks missing OCR fallback token, got chunks=%v", chunks)
	}
}
