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
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func (e *e2eEnv) doJSONRaw(method, path string, headers map[string]string, body any) (int, []byte) {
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
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("http %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func (e *e2eEnv) ensureOpenAICompatProvider() string {
	e.t.Helper()
	var userID string
	if err := e.db.QueryRow(
		`SELECT user_id FROM user_tenant WHERE tenant_id = ? AND status = '1' LIMIT 1`, e.tenantID,
	).Scan(&userID); err != nil || userID == "" {
		userID = e.tenantID
	}
	var providerID string
	err := e.db.QueryRow(
		`SELECT id FROM tenant_model_provider WHERE provider_name = 'OpenAI-API-Compatible' AND tenant_id = ? LIMIT 1`,
		e.tenantID,
	).Scan(&providerID)
	if err == nil && providerID != "" {
		return providerID
	}
	providerID = randomHex32(e.t)
	nowMs := time.Now().UnixMilli()
	if _, perr := e.db.Exec(
		`INSERT INTO tenant_model_provider (id, user_id, provider_name, tenant_id, create_time, update_time)
		 VALUES (?, ?, 'OpenAI-API-Compatible', ?, ?, ?)`,
		providerID, userID, e.tenantID, nowMs, nowMs,
	); perr != nil {
		e.t.Fatalf("insert temp provider: %v", perr)
	}
	e.t.Cleanup(func() {
		_, _ = e.db.Exec("DELETE FROM tenant_model_provider WHERE id = ?", providerID)
	})
	return providerID
}

func (e *e2eEnv) registerTempModel(providerID, modelName, baseURL string, modelType int) string {
	e.t.Helper()
	instanceID := randomHex32(e.t)
	modelID := randomHex32(e.t)
	extraBytes, _ := json.Marshal(map[string]string{"base_url": baseURL})
	nowMs := time.Now().UnixMilli()
	if _, err := e.db.Exec(
		`INSERT INTO tenant_model_instance (id, instance_name, provider_id, api_key, status, extra, create_time, update_time)
		 VALUES (?, ?, ?, 'clt-mock-key', 'active', ?, ?, ?)`,
		instanceID, "clt_inst_"+instanceID[:8], providerID, string(extraBytes), nowMs, nowMs,
	); err != nil {
		e.t.Fatalf("insert temp instance: %v", err)
	}
	if _, err := e.db.Exec(
		`INSERT INTO tenant_model (id, model_name, provider_id, instance_id, model_type, status, extra, create_time, update_time)
		 VALUES (?, ?, ?, ?, ?, 'active', '{}', ?, ?)`,
		modelID, modelName, providerID, instanceID, modelType, nowMs, nowMs,
	); err != nil {
		e.t.Fatalf("insert temp model %s: %v", modelName, err)
	}
	e.t.Cleanup(func() {
		_, _ = e.db.Exec("DELETE FROM tenant_model WHERE id = ?", modelID)
		_, _ = e.db.Exec("DELETE FROM tenant_model_instance WHERE id = ?", instanceID)
	})
	return modelID
}

func (e *e2eEnv) createTempChat(prefix, dsID, llmID, rerankID string) string {
	e.t.Helper()
	payload := map[string]any{
		"name":                 fmt.Sprintf("clt_%s_%d", prefix, time.Now().UnixNano()),
		"dataset_ids":          []string{dsID},
		"llm_id":               llmID,
		"similarity_threshold": 0.0,
		"prompt_config": map[string]any{
			"refine_multiturn": false,
			"keyword":          false,
			"empty_response":   "",
		},
	}
	if rerankID != "" {
		payload["rerank_id"] = rerankID
	}
	resp := e.doJSON(http.MethodPost, "/api/v1/chats", payload)
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp.Data, &out); err != nil || out.ID == "" {
		e.t.Fatalf("create chat failed (%v): %s", err, string(resp.Data))
	}
	e.t.Cleanup(func() {
		_, _ = e.db.Exec("DELETE FROM llm_usage_log WHERE app_id = ?", out.ID)
		_, _ = e.db.Exec("DELETE FROM conversation_reference WHERE conversation_id IN (SELECT id FROM conversation WHERE dialog_id = ?)", out.ID)
		_, _ = e.db.Exec("DELETE FROM conversation_message WHERE conversation_id IN (SELECT id FROM conversation WHERE dialog_id = ?)", out.ID)
		_, _ = e.db.Exec("DELETE FROM conversation WHERE dialog_id = ?", out.ID)
		_, _ = e.doJSONRaw(http.MethodDelete, "/api/v1/chats", nil, map[string]any{"ids": []string{out.ID}})
		_, _ = e.db.Exec("DELETE FROM dialog WHERE id = ?", out.ID)
	})
	return out.ID
}

func (e *e2eEnv) createTempAgent(prefix string, dsl map[string]any) string {
	e.t.Helper()
	title := fmt.Sprintf("clt_%s_%d", prefix, time.Now().UnixNano())
	resp := e.doJSON(http.MethodPost, "/api/v1/agents", map[string]any{
		"title":           title,
		"permission":      "me",
		"canvas_category": "agent_canvas",
		"dsl":             dsl,
	})
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp.Data, &out); err != nil || out.ID == "" {
		e.t.Fatalf("create agent failed (%v): %s", err, string(resp.Data))
	}
	e.t.Cleanup(func() {
		_, _ = e.doJSONRaw(http.MethodDelete, "/api/v1/agents/"+out.ID, nil, nil)
		_, _ = e.db.Exec("DELETE FROM api_4_conversation_reference WHERE conversation_id IN (SELECT id FROM api_4_conversation WHERE dialog_id = ?)", out.ID)
		_, _ = e.db.Exec("DELETE FROM api_4_conversation_message WHERE conversation_id IN (SELECT id FROM api_4_conversation WHERE dialog_id = ?)", out.ID)
		_, _ = e.db.Exec("DELETE FROM api_4_conversation WHERE dialog_id = ?", out.ID)
		_, _ = e.db.Exec("DELETE FROM user_canvas_version WHERE user_canvas_id = ?", out.ID)
		_, _ = e.db.Exec("DELETE FROM user_canvas WHERE id = ?", out.ID)
		_, _ = e.db.Exec("DELETE FROM llm_usage_log WHERE app_id = ?", out.ID)
	})
	return out.ID
}

func writeOpenAIMockChatResponse(w http.ResponseWriter, bodyBytes []byte, modelName, answer string, promptTok, compTok int) {
	var reqMap map[string]any
	_ = json.Unmarshal(bodyBytes, &reqMap)
	stream, _ := reqMap["stream"].(bool)
	total := promptTok + compTok
	if stream {
		w.Header().Set("Content-Type", "text/event-stream")
		chunk1, _ := json.Marshal(map[string]any{
			"id":      "chatcmpl-clt",
			"object":  "chat.completion.chunk",
			"created": time.Now().Unix(),
			"model":   modelName,
			"choices": []map[string]any{
				{"index": 0, "delta": map[string]any{"role": "assistant", "content": answer}},
			},
		})
		chunk2, _ := json.Marshal(map[string]any{
			"id":      "chatcmpl-clt",
			"object":  "chat.completion.chunk",
			"created": time.Now().Unix(),
			"model":   modelName,
			"choices": []map[string]any{
				{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"},
			},
			"usage": map[string]any{
				"prompt_tokens":     promptTok,
				"completion_tokens": compTok,
				"total_tokens":      total,
			},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: %s\n\ndata: [DONE]\n\n", chunk1, chunk2)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":      "chatcmpl-clt",
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   modelName,
		"choices": []map[string]any{
			{
				"index":         0,
				"message":       map[string]any{"role": "assistant", "content": answer},
				"finish_reason": "stop",
			},
		},
		"usage": map[string]any{
			"prompt_tokens":     promptTok,
			"completion_tokens": compTok,
			"total_tokens":      total,
		},
	})
}

func startWave3MockServer(t *testing.T, handler http.Handler) string {
	t.Helper()
	ln, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatalf("listen mock server: %v", err)
	}
	srv := &http.Server{Handler: handler}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	})
	hostIP := discoverContainerIPv4(t)
	tcpAddr := ln.Addr().(*net.TCPAddr)
	return fmt.Sprintf("http://%s:%d", hostIP, tcpAddr.Port)
}

func TestWave3_GATE06_ModelFailoverTokenBudgetAndRerankDegrade(t *testing.T) {
	env := newE2EEnv(t)

	var primaryHits, backupHits, rerankHits, budgetHits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/primary/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		_ = r.Body.Close()
		primaryHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"error":{"message":"insufficient_quota","type":"insufficient_quota","code":"402"}}`))
	})
	mux.HandleFunc("/backup/", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		backupHits.Add(1)
		writeOpenAIMockChatResponse(w, raw, "clt-backup-chat", "FAILOVER_BACKUP_OK_55123 Noi dung QLTN da duoc tra loi qua backup.", 20, 25)
	})
	mux.HandleFunc("/rerank/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		_ = r.Body.Close()
		rerankHits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"rerank service unavailable"}`))
	})
	mux.HandleFunc("/budget/", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		budgetHits.Add(1)
		writeOpenAIMockChatResponse(w, raw, "clt-budget-chat", "BUDGET_TURN_PARTIAL", 35, 25)
	})

	base := startWave3MockServer(t, mux)
	providerID := env.ensureOpenAICompatProvider()
	primaryModelID := env.registerTempModel(providerID, "clt-primary-chat", base+"/primary/v1", 1)
	backupModelID := env.registerTempModel(providerID, "clt-backup-chat", base+"/backup/v1", 1)
	budgetModelID := env.registerTempModel(providerID, "clt-budget-chat", base+"/budget/v1", 1)
	badRerankModelID := env.registerTempModel(providerID, "clt-bad-rerank", base+"/rerank", 16)

	// Save & restore tenant failover configuration.
	origResp := env.doJSON(http.MethodGet, "/api/v1/models/failover", nil)
	var origStatus struct {
		Config map[string]any `json:"config"`
	}
	_ = json.Unmarshal(origResp.Data, &origStatus)
	t.Cleanup(func() {
		if origStatus.Config != nil {
			_, _ = env.doJSONRaw(http.MethodPut, "/api/v1/models/failover", nil, origStatus.Config)
		} else {
			_, _ = env.doJSONRaw(http.MethodPut, "/api/v1/models/failover", nil, map[string]any{"chat": []string{}, "embedding": []string{}, "rerank": []string{}})
		}
		_, _ = env.doJSONRaw(http.MethodPost, "/api/v1/models/failover/reset", nil, nil)
	})

	env.doJSON(http.MethodPut, "/api/v1/models/failover", map[string]any{
		"chat":              []string{backupModelID},
		"embedding":         []string{},
		"rerank":            []string{},
		"cooldown_seconds":  120,
		"failure_threshold": 1,
	})

	// 1. Dataset + Chat Dialog with 402 primary chat, backup chat, and 503 rerank.
	dsID := env.createDataset("gate06")
	docID := env.uploadTextDoc(dsID, "clt_gate06_failover.txt", "QLTN_FAILOVER_CHUNK_881 Quy trinh van hanh he thong PCCC toa nha so 12.")
	env.parseAndWait(dsID, []string{docID})
	time.Sleep(1500 * time.Millisecond)

	dialogID := env.createTempChat("gate06", dsID, primaryModelID, badRerankModelID)
	compResp := env.doJSON(http.MethodPost, "/api/v1/chat/completions", map[string]any{
		"chat_id":  dialogID,
		"question": "QLTN_FAILOVER_CHUNK_881 noi dung gi?",
		"stream":   false,
	})
	var compData struct {
		Answer string `json:"answer"`
	}
	if err := json.Unmarshal(compResp.Data, &compData); err != nil {
		t.Fatalf("GATE-06 decode chat completion: %v (raw=%s)", err, string(compResp.Data))
	}
	if !strings.Contains(compData.Answer, "FAILOVER_BACKUP_OK_55123") || strings.Contains(compData.Answer, "**ERROR**") {
		t.Fatalf("GATE-06 expected backup answer without user error, got answer=%q (primaryHits=%d backupHits=%d rerankHits=%d)",
			compData.Answer, primaryHits.Load(), backupHits.Load(), rerankHits.Load())
	}
	if primaryHits.Load() < 1 || backupHits.Load() < 1 || rerankHits.Load() < 1 {
		t.Fatalf("GATE-06 expected primary>=1, backup>=1, rerank>=1; got primary=%d backup=%d rerank=%d",
			primaryHits.Load(), backupHits.Load(), rerankHits.Load())
	}

	stResp := env.doJSON(http.MethodGet, "/api/v1/models/failover", nil)
	var st struct {
		Stats struct {
			FailoverCount int64 `json:"failover_count"`
		} `json:"stats"`
		Tripped []struct {
			ModelID string `json:"model_id"`
		} `json:"tripped"`
	}
	if err := json.Unmarshal(stResp.Data, &st); err != nil {
		t.Fatalf("decode failover status: %v", err)
	}
	if st.Stats.FailoverCount < 1 {
		t.Fatalf("GATE-06 expected failover_count >= 1, got %+v", st)
	}
	trippedPrimary := false
	for _, tr := range st.Tripped {
		if tr.ModelID == primaryModelID {
			trippedPrimary = true
			break
		}
	}
	if !trippedPrimary {
		t.Fatalf("GATE-06 expected primaryModelID %s to be tripped in breakers, got %+v", primaryModelID, st.Tripped)
	}

	// 2. Hard Token Budget ceiling (token_budget = 50, single mock call spends 60 tokens).
	agentDSL := map[string]any{
		"token_budget": 50,
		"components": map[string]any{
			"begin_0": map[string]any{
				"obj":        map[string]any{"component_name": "Begin", "params": map[string]any{}},
				"downstream": []any{"Agent:budget_0"},
			},
			"Agent:budget_0": map[string]any{
				"obj": map[string]any{
					"component_name": "Agent",
					"params": map[string]any{
						"llm_id":  budgetModelID,
						"prompts": []any{map[string]any{"content": "{sys.query}", "role": "user"}},
					},
				},
				"upstream":   []any{"begin_0"},
				"downstream": []any{"Message:budget_0"},
			},
			"Message:budget_0": map[string]any{
				"obj": map[string]any{
					"component_name": "Message",
					"params":         map[string]any{"content": []any{"{Agent:budget_0@content}"}},
				},
				"upstream": []any{"Agent:budget_0"},
			},
		},
		"path": []any{"begin_0", "Agent:budget_0", "Message:budget_0"},
	}
	canvasID := env.createTempAgent("gate06_budget", agentDSL)
	runStatus, sseRaw := env.doJSONRaw(http.MethodPost, "/api/v1/agents/"+canvasID+"/run", nil, map[string]any{
		"user_input": "kiem tra gioi han token budget",
	})
	if runStatus != http.StatusOK {
		t.Fatalf("GATE-06 agent run HTTP %d: %s", runStatus, string(sseRaw))
	}
	sseText := string(sseRaw)
	if !strings.Contains(sseText, "token_budget_exceeded") && !strings.Contains(sseText, "Token budget exceeded") {
		t.Fatalf("GATE-06 expected token_budget_exceeded event in SSE output, got:\n%s", sseText)
	}
	if budgetHits.Load() > 2 {
		t.Fatalf("GATE-06 budget model invoked %d times (>2), token budget did not stop execution", budgetHits.Load())
	}

	// 3. embd_id legacy-to-UUID zero-reindex migration.
	var realEmbdID, realModelName, realInstName, realProvName string
	if err := env.db.QueryRow(
		`SELECT tm.id, tm.model_name, COALESCE(tmi.instance_name,''), COALESCE(tmp.provider_name,'')
		 FROM user_tenant ut
		 JOIN tenant_model tm ON (tm.id = ut.tenant_embd_id OR tm.id = ut.embd_id)
		 JOIN tenant_model_provider tmp ON tm.provider_id = tmp.id
		 LEFT JOIN tenant_model_instance tmi ON tm.instance_id = tmi.id
		 WHERE ut.tenant_id = ? AND ut.status = '1' AND (tm.model_type & 2) <> 0 AND tm.status = 'active'
		 LIMIT 1`, env.tenantID,
	).Scan(&realEmbdID, &realModelName, &realInstName, &realProvName); err != nil || realEmbdID == "" {
		t.Fatalf("GATE-06 failed to resolve tenant active embedding model: %v", err)
	}
	legacyEmbd := realModelName + "@" + realProvName
	if realInstName != "" {
		legacyEmbd = realModelName + "@" + realInstName + "@" + realProvName
	}
	if _, err := env.db.Exec(
		`UPDATE knowledgebase SET embd_id = ?, tenant_embd_id = NULL WHERE id = ?`, legacyEmbd, dsID,
	); err != nil {
		t.Fatalf("seed legacy embd_id: %v", err)
	}

	inspResp := env.doJSON(http.MethodGet, "/api/v1/datasets/embd-migration/inspect?dataset_ids="+dsID, nil)
	var insp struct {
		Total int `json:"total"`
		Ready int `json:"ready"`
		Items []struct {
			DatasetID     string `json:"dataset_id"`
			Status        string `json:"status"`
			TargetModelID string `json:"target_model_id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(inspResp.Data, &insp); err != nil {
		t.Fatalf("decode embd inspect: %v", err)
	}
	if insp.Total != 1 || insp.Ready != 1 || len(insp.Items) != 1 || insp.Items[0].Status != "ready" || insp.Items[0].TargetModelID != realEmbdID {
		t.Fatalf("GATE-06 unexpected embd-migration inspect result: %+v", insp)
	}

	dryResp := env.doJSON(http.MethodPost, "/api/v1/datasets/embd-migration/apply", map[string]any{
		"dataset_ids": []string{dsID},
		"dry_run":     true,
	})
	var drySum struct {
		DryRun  bool `json:"dry_run"`
		Updated int  `json:"updated"`
	}
	_ = json.Unmarshal(dryResp.Data, &drySum)
	if !drySum.DryRun || drySum.Updated != 0 {
		t.Fatalf("GATE-06 dry_run expected dry_run=true updated=0, got %+v", drySum)
	}

	applyResp := env.doJSON(http.MethodPost, "/api/v1/datasets/embd-migration/apply", map[string]any{
		"dataset_ids": []string{dsID},
		"dry_run":     false,
	})
	var applySum struct {
		DryRun  bool `json:"dry_run"`
		Updated int  `json:"updated"`
	}
	_ = json.Unmarshal(applyResp.Data, &applySum)
	if applySum.DryRun || applySum.Updated != 1 {
		t.Fatalf("GATE-06 apply expected updated=1, got %+v", applySum)
	}

	var gotEmbdID string
	var gotTenantEmbdID *string
	if err := env.db.QueryRow(`SELECT embd_id, tenant_embd_id FROM knowledgebase WHERE id = ?`, dsID).Scan(&gotEmbdID, &gotTenantEmbdID); err != nil {
		t.Fatalf("verify migrated db row: %v", err)
	}
	if gotEmbdID != realEmbdID || gotTenantEmbdID == nil || *gotTenantEmbdID != realEmbdID {
		t.Fatalf("GATE-06 DB not migrated cleanly: embd_id=%q tenant_embd_id=%v want %q", gotEmbdID, gotTenantEmbdID, realEmbdID)
	}

	retResp := env.doJSON(http.MethodPost, "/api/v1/retrieval", map[string]any{
		"dataset_ids":          []string{dsID},
		"question":             "QLTN_FAILOVER_CHUNK_881 PCCC",
		"similarity_threshold": 0.0,
	})
	var retOut struct {
		Chunks []struct {
			Content string `json:"content"`
		} `json:"chunks"`
	}
	_ = json.Unmarshal(retResp.Data, &retOut)
	foundChunk := false
	for _, ck := range retOut.Chunks {
		if strings.Contains(ck.Content, "QLTN_FAILOVER_CHUNK_881") {
			foundChunk = true
			break
		}
	}
	if !foundChunk {
		t.Fatalf("GATE-06 retrieval failed after zero-reindex embd migration; chunks=%+v", retOut.Chunks)
	}
}

func TestWave3_GATE07_T0CacheLiveRollbackAndWidgetOrigin(t *testing.T) {
	env := newE2EEnv(t)

	// 1. T0 Kvrocks Scoped Response Cache (WS5A).
	var mockHits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/t0/", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		mockHits.Add(1)
		time.Sleep(250 * time.Millisecond)
		writeOpenAIMockChatResponse(w, raw, "clt-t0-chat", "T0_CACHE_ANSWER_44219 Quy dinh gui xe toa nha.", 15, 20)
	})
	base := startWave3MockServer(t, mux)
	providerID := env.ensureOpenAICompatProvider()
	t0ModelID := env.registerTempModel(providerID, "clt-t0-chat", base+"/t0/v1", 1)

	dsID := env.createDataset("gate07")
	docID := env.uploadTextDoc(dsID, "clt_gate07_t0.txt", "QLTN_T0_DOC_44219 Quy dinh gui xe ham B1 va phi giu xe.")
	env.parseAndWait(dsID, []string{docID})
	time.Sleep(1500 * time.Millisecond)

	dialogID := env.createTempChat("gate07", dsID, t0ModelID, "")
	reqBody := map[string]any{
		"chat_id":  dialogID,
		"question": "QLTN_T0_DOC_44219 quy dinh gi?",
		"stream":   false,
	}

	// Turn 1: cold miss.
	r1 := env.doJSON(http.MethodPost, "/api/v1/chat/completions", reqBody)
	var d1 struct {
		Answer string `json:"answer"`
	}
	_ = json.Unmarshal(r1.Data, &d1)
	if !strings.Contains(d1.Answer, "T0_CACHE_ANSWER_44219") || mockHits.Load() != 1 {
		t.Fatalf("GATE-07 Turn 1 expected T0_CACHE_ANSWER_44219 and hits=1, got answer=%q hits=%d", d1.Answer, mockHits.Load())
	}

	// Turn 2: identical single-turn request -> T0 cache HIT (mockHits stays 1).
	t2Start := time.Now()
	r2 := env.doJSON(http.MethodPost, "/api/v1/chat/completions", reqBody)
	t2Elapsed := time.Since(t2Start)
	var d2 struct {
		Answer string `json:"answer"`
	}
	_ = json.Unmarshal(r2.Data, &d2)
	if !strings.Contains(d2.Answer, "T0_CACHE_ANSWER_44219") || mockHits.Load() != 1 {
		t.Fatalf("GATE-07 Turn 2 expected T0 cache HIT with hits=1, got answer=%q hits=%d", d2.Answer, mockHits.Load())
	}
	if t2Elapsed >= 300*time.Millisecond {
		t.Fatalf("GATE-07 Turn 2 latency = %v, expected < 300ms on T0 hit", t2Elapsed)
	}

	statsResp := env.doJSON(http.MethodGet, "/api/v1/cache/t0/stats", nil)
	var stats struct {
		Enabled bool  `json:"enabled"`
		Hits    int64 `json:"hits"`
	}
	_ = json.Unmarshal(statsResp.Data, &stats)
	if !stats.Enabled || stats.Hits < 1 {
		t.Fatalf("GATE-07 unexpected T0 stats: %+v", stats)
	}

	// KB version bump invalidates T0 key immediately.
	if _, err := env.db.Exec(`UPDATE knowledgebase SET version = version + 1 WHERE id = ?`, dsID); err != nil {
		t.Fatalf("bump kb version: %v", err)
	}
	_ = env.doJSON(http.MethodPost, "/api/v1/chat/completions", reqBody)
	if mockHits.Load() != 2 {
		t.Fatalf("GATE-07 Turn 3 after kb.version bump expected hits=2 (miss), got hits=%d", mockHits.Load())
	}

	// Manual flush invalidates T0 key immediately.
	env.doJSON(http.MethodPost, "/api/v1/cache/t0/flush", map[string]any{"app_type": "chat", "app_id": dialogID})
	_ = env.doJSON(http.MethodPost, "/api/v1/chat/completions", reqBody)
	if mockHits.Load() != 3 {
		t.Fatalf("GATE-07 Turn 4 after /cache/t0/flush expected hits=3 (miss), got hits=%d", mockHits.Load())
	}

	// 2. Atomic <5s Live Rollback (WS5C) & Widget Origin Enforcement (WS5D / CRIT-11).
	makeCanvasDSL := func(prologue string, strictOrigin bool, origins []string) map[string]any {
		return map[string]any{
			"widget_auth_config": map[string]any{
				"dynamic_mcp_auth_enabled": false,
				"strict_origin_check":      strictOrigin,
				"allowed_parent_origins":   origins,
			},
			"graph": map[string]any{
				"nodes": []any{
					map[string]any{
						"id":       "begin_0",
						"type":     "beginNode",
						"position": map[string]any{"x": 50, "y": 200},
						"data": map[string]any{
							"label": "Begin",
							"name":  "begin",
							"form": map[string]any{
								"prologue": prologue,
								"mode":     "conversational",
							},
						},
					},
				},
				"edges": []any{},
			},
			"components": map[string]any{
				"begin_0": map[string]any{
					"obj": map[string]any{
						"component_name": "Begin",
						"params": map[string]any{
							"prologue": prologue,
							"mode":     "conversational",
						},
					},
				},
			},
			"path": []any{"begin_0"},
		}
	}

	canvasID := env.createTempAgent("gate07_rbac", makeCanvasDSL("PROLOGUE_DRAFT", false, []string{}))

	// Invalid publish: strict_origin_check=true + empty allowlist MUST fail.
	_, badPubRaw := env.doJSONRaw(http.MethodPost, "/api/v1/agents/"+canvasID+"/publish", nil, map[string]any{
		"title": "clt_invalid_strict",
		"dsl":   makeCanvasDSL("PROLOGUE_INVALID", true, []string{}),
	})
	var badPub apiResp
	_ = json.Unmarshal(badPubRaw, &badPub)
	if badPub.Code == 0 {
		t.Fatalf("GATE-07 expected publish with strict_origin_check=true & empty origins to fail, got code=0 (%s)", string(badPubRaw))
	}

	// Publish v1 & v2 with strict allowlist.
	pubV1 := env.doJSON(http.MethodPost, "/api/v1/agents/"+canvasID+"/publish", map[string]any{
		"title": "v1-safe",
		"dsl":   makeCanvasDSL("PROLOGUE_V1_SAFE", true, []string{"https://allowed.demego.vn"}),
	})
	var v1Row struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(pubV1.Data, &v1Row); err != nil || v1Row.ID == "" {
		t.Fatalf("decode publish v1: %v (%s)", err, string(pubV1.Data))
	}

	// Small 5ms gap so v2 timestamp > v1 timestamp before publishing v2.
	time.Sleep(5 * time.Millisecond)
	_ = env.doJSON(http.MethodPost, "/api/v1/agents/"+canvasID+"/publish", map[string]any{
		"title": "v2-broken",
		"dsl":   makeCanvasDSL("PROLOGUE_V2_BROKEN", true, []string{"https://allowed.demego.vn"}),
	})

	inputsPath := "/api/v1/agentbots/" + canvasID + "/inputs?release=true"

	// Allowed origin -> 200 with PROLOGUE_V2_BROKEN.
	sAllowed, bAllowed := env.doJSONRaw(http.MethodGet, inputsPath, map[string]string{"Origin": "https://allowed.demego.vn"}, nil)
	var allowedResp struct {
		Code int `json:"code"`
		Data struct {
			Prologue string `json:"prologue"`
		} `json:"data"`
	}
	_ = json.Unmarshal(bAllowed, &allowedResp)
	if sAllowed != http.StatusOK || allowedResp.Code != 0 || allowedResp.Data.Prologue != "PROLOGUE_V2_BROKEN" {
		t.Fatalf("GATE-07 allowed origin expected 200/PROLOGUE_V2_BROKEN, got status=%d body=%s", sAllowed, string(bAllowed))
	}

	// Evil origin -> HTTP 403.
	sEvil, bEvil := env.doJSONRaw(http.MethodGet, inputsPath, map[string]string{"Origin": "https://evil.example.com"}, nil)
	if sEvil != http.StatusForbidden {
		t.Fatalf("GATE-07 evil origin expected HTTP 403, got %d body=%s", sEvil, string(bEvil))
	}

	// Missing Origin/Referer -> HTTP 403.
	sMissing, bMissing := env.doJSONRaw(http.MethodGet, inputsPath, nil, nil)
	if sMissing != http.StatusForbidden {
		t.Fatalf("GATE-07 missing Origin expected HTTP 403, got %d body=%s", sMissing, string(bMissing))
	}

	// Atomic <5s Live Rollback back to v1!
	rbStart := time.Now()
	_ = env.doJSON(http.MethodPost, "/api/v1/agents/"+canvasID+"/versions/"+v1Row.ID+"/rollback-live", nil)
	rbElapsed := time.Since(rbStart)
	if rbElapsed >= 5*time.Second {
		t.Fatalf("GATE-07 rollback-live took %v, expected < 5s", rbElapsed)
	}

	// Live agentbots/inputs?release=true must immediately serve PROLOGUE_V1_SAFE.
	sAfter, bAfter := env.doJSONRaw(http.MethodGet, inputsPath, map[string]string{"Origin": "https://allowed.demego.vn"}, nil)
	var afterResp struct {
		Code int `json:"code"`
		Data struct {
			Prologue string `json:"prologue"`
		} `json:"data"`
	}
	_ = json.Unmarshal(bAfter, &afterResp)
	if sAfter != http.StatusOK || afterResp.Code != 0 || afterResp.Data.Prologue != "PROLOGUE_V1_SAFE" {
		t.Fatalf("GATE-07 after rollback expected PROLOGUE_V1_SAFE, got status=%d body=%s", sAfter, string(bAfter))
	}
}
