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
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestFullPlatform_GATE09_RerankAgentsMCPConnectorsSearchMemory(t *testing.T) {
	env := newE2EEnv(t)

	// 1. Verify ragflow-local-ai-hub health inside ragflow_net and record baseline rerank counter.
	hubURL := "http://ragflow-local-ai-hub:8000"
	resp, err := env.client.Get(hubURL + "/health")
	if err != nil {
		t.Fatalf("GET %s/health: %v", hubURL, err)
	}
	hubRaw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("hub health status=%d body=%s", resp.StatusCode, string(hubRaw))
	}
	var hubHealth struct {
		Status      string           `json:"status"`
		OllamaReady bool             `json:"ollama_ready"`
		Counters    map[string]int64 `json:"counters"`
	}
	if err := json.Unmarshal(hubRaw, &hubHealth); err != nil || hubHealth.Status != "ok" {
		t.Fatalf("decode hub health (%v): %s", err, string(hubRaw))
	}
	initialRerankCount := hubHealth.Counters["rerank"]

	// 2. Look up Local-AI-Hub rerank + embedding model IDs from /api/v1/models.
	modelsResp := env.doJSON(http.MethodGet, "/api/v1/models", nil)
	type modelEntry struct {
		ModelID      string `json:"model_id"`
		Name         string `json:"name"`
		ProviderName string `json:"provider_name"`
		InstanceName string `json:"instance_name"`
	}
	var flat []modelEntry
	if uErr := json.Unmarshal(modelsResp.Data, &flat); uErr != nil {
		var grouped map[string][]modelEntry
		if gErr := json.Unmarshal(modelsResp.Data, &grouped); gErr != nil {
			t.Fatalf("unmarshal /api/v1/models failed: flat=%v grouped=%v raw=%s", uErr, gErr, string(modelsResp.Data))
		}
		for _, list := range grouped {
			flat = append(flat, list...)
		}
	}
	var rerankID, embID, chatID string
	for _, m := range flat {
		if m.ProviderName == "VLLM" && m.InstanceName == "Local-AI-Hub" {
			switch m.Name {
			case "bge-reranker-v2-m3":
				rerankID = m.ModelID
			case "bge-m3":
				embID = m.ModelID
			case "local-smartcity-chat-backup":
				chatID = m.ModelID
			}
		}
	}
	if rerankID == "" || embID == "" || chatID == "" {
		t.Fatalf("expected VLLM/Local-AI-Hub models, got rerank=%q emb=%q chat=%q", rerankID, embID, chatID)
	}

	// 3. Verify POST /api/v1/rerank ranks the matching Vietnamese PCCC document #1.
	rrResp := env.doJSON(http.MethodPost, "/api/v1/rerank", map[string]any{
		"model_id": rerankID,
		"query":    "Quy trình PCCC tầng hầm và điều khiển thang máy",
		"documents": []string{
			"Thông báo bảo trì hồ bơi ngoài trời vào sáng Chủ Nhật.",
			"Quy trình PCCC tầng hầm B1-B2: thang máy tự động hạ về tầng 1 và kích hoạt quạt tạo áp.",
		},
		"top_n": 2,
	})
	var rrResults []struct {
		Index          int     `json:"index"`
		RelevanceScore float64 `json:"relevance_score"`
	}
	if err := json.Unmarshal(rrResp.Data, &rrResults); err != nil || len(rrResults) < 2 {
		t.Fatalf("decode rerank response (%v): %s", err, string(rrResp.Data))
	}
	if rrResults[0].Index != 1 || rrResults[0].RelevanceScore <= rrResults[1].RelevanceScore {
		t.Fatalf("expected index 1 ranked highest, got %+v", rrResults)
	}

	// 4. Verify POST /api/v1/embeddings (1024-dim via Ollama bge-m3).
	embResp := env.doJSON(http.MethodPost, "/api/v1/embeddings", map[string]any{
		"model_id":  embID,
		"texts":     []string{"Kiểm tra embedding cục bộ 1024 chiều"},
		"dimension": 1024,
	})
	var embItems []struct {
		Embedding []float64 `json:"embedding"`
	}
	if err := json.Unmarshal(embResp.Data, &embItems); err != nil || len(embItems) != 1 || len(embItems[0].Embedding) != 1024 {
		t.Fatalf("expected 1024-dim embedding, got err=%v len=%d", err, len(embItems))
	}

	// 5. Temporary clt_fp_ Dataset + Document + Parse + Reranked Retrieval.
	dsID := env.createDataset("fp")
	docID := env.uploadTextDoc(dsID, "clt_fp_pccc.md", "# Quy trình PCCC tầng hầm B1\nKhi có báo cháy tầng hầm B1-B2, thang máy tự động đưa về tầng 1 và mở cửa.\n")
	env.parseAndWait(dsID, []string{docID})

	retResp := env.doJSON(http.MethodPost, "/api/v1/retrieval", map[string]any{
		"dataset_ids":              []string{dsID},
		"question":                 "Thang máy hoạt động thế nào khi báo cháy tầng hầm B1?",
		"rerank_id":                rerankID,
		"similarity_threshold":     0.05,
		"vector_similarity_weight": 0.3,
		"top_k":                    6,
	})
	var retData struct {
		Chunks []any `json:"chunks"`
	}
	if err := json.Unmarshal(retResp.Data, &retData); err != nil || len(retData.Chunks) == 0 {
		t.Fatalf("expected retrieval chunks with rerank, got err=%v data=%s", err, string(retResp.Data))
	}

	resp2, err := env.client.Get(hubURL + "/health")
	if err != nil {
		t.Fatalf("GET %s/health after retrieval: %v", hubURL, err)
	}
	var hubHealthAfter struct {
		Counters map[string]int64 `json:"counters"`
	}
	_ = json.NewDecoder(resp2.Body).Decode(&hubHealthAfter)
	_ = resp2.Body.Close()
	if hubHealthAfter.Counters["rerank"] <= initialRerankCount {
		t.Fatalf("expected hub rerank counter to increment (%d -> %d)", initialRerankCount, hubHealthAfter.Counters["rerank"])
	}

	// 6. Temporary clt_fp_ MCP Server + Live Tool Discovery.
	mcpCreate := env.doJSON(http.MethodPost, "/api/v1/mcp/servers", map[string]any{
		"name":        "clt_fp_mcp_server",
		"server_type": "streamable-http",
		"url":         hubURL + "/mcp",
		"timeout":     15,
	})
	var mcpRow struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(mcpCreate.Data, &mcpRow); err != nil || mcpRow.ID == "" {
		t.Fatalf("create mcp server decode (%v): %s", err, string(mcpCreate.Data))
	}
	t.Cleanup(func() {
		_, _ = env.doJSONRaw(http.MethodDelete, "/api/v1/mcp/servers/"+mcpRow.ID, nil, nil)
		_, _ = env.db.Exec("DELETE FROM mcp_server WHERE id = ?", mcpRow.ID)
	})
	mcpTest := env.doJSON(http.MethodPost, "/api/v1/mcp/servers/"+mcpRow.ID+"/test", map[string]any{
		"url":         hubURL + "/mcp",
		"server_type": "streamable-http",
		"timeout":     15,
	})
	var mcpTools []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(mcpTest.Data, &mcpTools); err != nil || len(mcpTools) < 3 {
		t.Fatalf("expected >=3 MCP tools discovered, got err=%v data=%s", err, string(mcpTest.Data))
	}

	// 7. Temporary clt_fp_ Sitemap Connector + Test.
	connCreate := env.doJSON(http.MethodPost, "/api/v1/connectors", map[string]any{
		"name":   "clt_fp_sitemap",
		"source": "sitemap",
		"config": map[string]any{
			"sitemap_url":    hubURL + "/sitemap.xml",
			"max_page_depth": 2,
		},
	})
	var connRow struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(connCreate.Data, &connRow); err != nil || connRow.ID == "" {
		t.Fatalf("create connector decode (%v): %s", err, string(connCreate.Data))
	}
	t.Cleanup(func() {
		_, _ = env.doJSONRaw(http.MethodDelete, "/api/v1/connectors/"+connRow.ID, nil, nil)
		_, _ = env.db.Exec("DELETE FROM connector WHERE id = ?", connRow.ID)
	})
	_ = env.doJSON(http.MethodPost, "/api/v1/connectors/"+connRow.ID+"/test", nil)

	// 8. Temporary All 3 Agent Types (agent_canvas, dataflow_canvas, compilation_template_group).
	wfDSL := map[string]any{
		"graph": map[string]any{
			"nodes": []any{map[string]any{"id": "begin", "type": "beginNode", "position": map[string]any{"x": 50, "y": 100}, "data": map[string]any{"label": "Begin", "name": "begin", "form": map[string]any{"mode": "conversational", "prologue": "fp"}}}},
			"edges": []any{},
		},
		"components": map[string]any{
			"begin": map[string]any{"obj": map[string]any{"component_name": "Begin", "params": map[string]any{"mode": "conversational", "prologue": "fp"}}},
		},
		"path": []any{"begin"},
	}
	wfID := env.createTempAgent("fp_workflow", wfDSL)
	pubWF := env.doJSON(http.MethodPost, "/api/v1/agents/"+wfID+"/publish", map[string]any{"title": "clt_fp_v1", "dsl": wfDSL})
	var wfVer struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(pubWF.Data, &wfVer); err != nil || wfVer.ID == "" {
		t.Fatalf("publish fp workflow (%v): %s", err, string(pubWF.Data))
	}
	_ = env.doJSON(http.MethodPost, "/api/v1/agents/"+wfID+"/versions/"+wfVer.ID+"/rollback-live", nil)

	plResp := env.doJSON(http.MethodPost, "/api/v1/agents", map[string]any{
		"title":           "clt_fp_pipeline",
		"permission":      "me",
		"canvas_category": "dataflow_canvas",
		"dsl":             wfDSL,
	})
	var plRow struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(plResp.Data, &plRow); err != nil || plRow.ID == "" {
		t.Fatalf("create fp pipeline (%v): %s", err, string(plResp.Data))
	}
	t.Cleanup(func() {
		_, _ = env.doJSONRaw(http.MethodDelete, "/api/v1/agents/"+plRow.ID, nil, nil)
		_, _ = env.db.Exec("DELETE FROM user_canvas_version WHERE user_canvas_id = ?", plRow.ID)
		_, _ = env.db.Exec("DELETE FROM user_canvas WHERE id = ?", plRow.ID)
	})
	_ = env.doJSON(http.MethodPost, "/api/v1/agents/"+plRow.ID+"/publish", map[string]any{"title": "clt_fp_pl_v1", "dsl": wfDSL})

	compResp := env.doJSON(http.MethodPost, "/api/v1/compilation-template-groups", map[string]any{
		"name":        "clt_fp_comp_group",
		"description": "temporary GATE-09 compilation group",
		"templates": []map[string]any{
			{"name": "clt_fp_wiki_tmpl", "kind": "wiki", "config": map[string]any{"mode": "entity"}},
		},
	})
	var compRow struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(compResp.Data, &compRow); err != nil || compRow.ID == "" {
		t.Fatalf("create fp compilation group (%v): %s", err, string(compResp.Data))
	}
	t.Cleanup(func() {
		_, _ = env.doJSONRaw(http.MethodDelete, "/api/v1/compilation-template-groups/"+compRow.ID, nil, nil)
		_, _ = env.db.Exec("DELETE FROM compilation_template WHERE group_id = ?", compRow.ID)
		_, _ = env.db.Exec("DELETE FROM compilation_template_group WHERE id = ?", compRow.ID)
	})
	_ = env.doJSON(http.MethodGet, "/api/v1/compilation-template-groups/"+compRow.ID, nil)

	// 9. Temporary clt_fp_ Search App & Memory cleanup parity.
	srchCreate := env.doJSON(http.MethodPost, "/api/v1/searches", map[string]any{
		"name":        "clt_fp_search",
		"description": "temporary GATE-09 search",
	})
	var srchRow struct {
		SearchID string `json:"search_id"`
		ID       string `json:"id"`
	}
	_ = json.Unmarshal(srchCreate.Data, &srchRow)
	searchID := srchRow.SearchID
	if searchID == "" {
		searchID = srchRow.ID
	}
	if searchID == "" {
		t.Fatalf("create fp search empty id: %s", string(srchCreate.Data))
	}
	t.Cleanup(func() {
		_, _ = env.doJSONRaw(http.MethodDelete, "/api/v1/searches/"+searchID, nil, nil)
		_, _ = env.db.Exec("DELETE FROM search WHERE id = ?", searchID)
	})
	_ = env.doJSON(http.MethodPut, "/api/v1/searches/"+searchID, map[string]any{
		"name": "clt_fp_search",
		"search_config": map[string]any{
			"kb_ids":    []string{dsID},
			"rerank_id": rerankID,
		},
	})

	memCreate := env.doJSON(http.MethodPost, "/api/v1/memories", map[string]any{
		"name":        "clt_fp_memory",
		"memory_type": []string{"raw"},
		"embd_id":     embID,
		"llm_id":      chatID,
	})
	var memRow struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(memCreate.Data, &memRow); err != nil || memRow.ID == "" {
		t.Fatalf("create fp memory (%v): %s", err, string(memCreate.Data))
	}
	t.Cleanup(func() {
		_, _ = env.doJSONRaw(http.MethodDelete, "/api/v1/memories/"+memRow.ID, nil, nil)
		_, _ = env.db.Exec("DELETE FROM memory WHERE id = ?", memRow.ID)
	})
}
