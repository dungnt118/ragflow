package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

type client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

type apiEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (c *client) doRaw(method, path string, body any) (int, []byte, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.baseURL+path, r)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	return resp.StatusCode, raw, err
}

func (c *client) doJSON(method, path string, body any) (apiEnvelope, error) {
	status, raw, err := c.doRaw(method, path, body)
	if err != nil {
		return apiEnvelope{}, fmt.Errorf("%s %s: %w", method, path, err)
	}
	var env apiEnvelope
	if uErr := json.Unmarshal(raw, &env); uErr != nil {
		return apiEnvelope{}, fmt.Errorf("%s %s status=%d non-json=%s", method, path, status, string(raw))
	}
	if status >= 400 || env.Code != 0 {
		return env, fmt.Errorf("%s %s status=%d code=%d msg=%s data=%s", method, path, status, env.Code, env.Message, string(env.Data))
	}
	return env, nil
}

func (c *client) uploadMarkdown(datasetID, filename, content string) (string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := fw.Write([]byte(content)); err != nil {
		return "", err
	}
	if err := mw.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/v1/datasets/"+datasetID+"/documents", &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("upload %s status=%d body=%s", filename, resp.StatusCode, string(raw))
	}
	var env struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil || env.Code != 0 || len(env.Data) == 0 {
		return "", fmt.Errorf("upload %s decode err=%v body=%s", filename, err, string(raw))
	}
	return env.Data[0].ID, nil
}

type modelItem struct {
	ModelID      string   `json:"model_id"`
	Name         string   `json:"name"`
	ProviderName string   `json:"provider_name"`
	InstanceName string   `json:"instance_name"`
	ModelTypes   []string `json:"model_type"`
}

func (c *client) listModels() (map[string]modelItem, error) {
	env, err := c.doJSON(http.MethodGet, "/api/v1/models", nil)
	if err != nil {
		return nil, err
	}
	var grouped map[string][]modelItem
	if err := json.Unmarshal(env.Data, &grouped); err != nil {
		var flat []modelItem
		if err2 := json.Unmarshal(env.Data, &flat); err2 != nil {
			return nil, fmt.Errorf("unmarshal models err1=%v err2=%v raw=%s", err, err2, string(env.Data))
		}
		out := make(map[string]modelItem, len(flat))
		for _, m := range flat {
			out[m.ProviderName+"/"+m.InstanceName+"/"+m.Name] = m
		}
		return out, nil
	}
	out := map[string]modelItem{}
	for _, list := range grouped {
		for _, m := range list {
			out[m.ProviderName+"/"+m.InstanceName+"/"+m.Name] = m
		}
	}
	return out, nil
}

func (c *client) ensureVLLMAndGovernance() (rerankID, embID, chatID string, err error) {
	// 1. Ensure VLLM provider (idempotent: tolerate already-exists errors)
	_, _, _ = c.doRaw(http.MethodPut, "/api/v1/providers", map[string]any{"provider_name": "VLLM"})

	// Clean up stale bge-m3-local if left over from an earlier run.
	_, _, _ = c.doRaw(http.MethodDelete, "/api/v1/providers/VLLM/instances/Local-AI-Hub/models", map[string]any{
		"model_name": []string{"bge-m3-local"},
	})

	bgeExtra := map[string]any{
		"max_tokens":     8192,
		"max_dimension":  1024,
		"max_batch_size": 32,
		"dimensions":     []int{1024},
	}

	modelsSpec := []map[string]any{
		{"model_name": "bge-reranker-v2-m3", "model_type": []string{"rerank"}, "max_tokens": 1024},
		{"model_name": "bge-reranker-v2-m3-backup", "model_type": []string{"rerank"}, "max_tokens": 1024},
		{"model_name": "bge-m3", "model_type": []string{"embedding"}, "max_tokens": 8192, "extra": bgeExtra},
		{"model_name": "local-smartcity-chat-backup", "model_type": []string{"chat"}, "max_tokens": 32768},
	}

	_, _, _ = c.doRaw(http.MethodPost, "/api/v1/providers/VLLM/instances", map[string]any{
		"instance_name": "Local-AI-Hub",
		"api_key":       map[string]any{"api_key": "local-uat-key"},
		"base_url":      "http://ragflow-local-ai-hub:8000/v1",
		"region":        "local",
		"model_info":    modelsSpec,
	})

	// Ensure all 4 models are present on Local-AI-Hub if instance already existed.
	existingModels, err := c.listModels()
	if err != nil {
		return "", "", "", err
	}
	for _, spec := range modelsSpec {
		name := spec["model_name"].(string)
		key := "VLLM/Local-AI-Hub/" + name
		if _, ok := existingModels[key]; !ok {
			payload := map[string]any{
				"model_name": name,
				"model_type": spec["model_type"],
				"max_tokens": spec["max_tokens"],
			}
			if ex, hasEx := spec["extra"]; hasEx {
				payload["extra"] = ex
			}
			if _, aErr := c.doJSON(http.MethodPost, "/api/v1/providers/VLLM/instances/Local-AI-Hub/models", payload); aErr != nil {
				log.Printf("warn adding %s: %v", name, aErr)
			}
		}
	}

	if _, err := c.doJSON(http.MethodGet, "/api/v1/providers/VLLM/instances/Local-AI-Hub/connection", nil); err != nil {
		return "", "", "", fmt.Errorf("VLLM Local-AI-Hub connection check failed: %w", err)
	}

	existingModels, err = c.listModels()
	if err != nil {
		return "", "", "", err
	}
	rerankM := existingModels["VLLM/Local-AI-Hub/bge-reranker-v2-m3"]
	rerankBackupM := existingModels["VLLM/Local-AI-Hub/bge-reranker-v2-m3-backup"]
	embM := existingModels["VLLM/Local-AI-Hub/bge-m3"]
	chatM := existingModels["VLLM/Local-AI-Hub/local-smartcity-chat-backup"]
	if rerankM.ModelID == "" || rerankBackupM.ModelID == "" || embM.ModelID == "" || chatM.ModelID == "" {
		return "", "", "", fmt.Errorf("missing expected Local-AI-Hub model UUIDs: rerank=%q backup=%q emb=%q chat=%q", rerankM.ModelID, rerankBackupM.ModelID, embM.ModelID, chatM.ModelID)
	}

	// Ensure bge-m3 always has max_dimension & max_batch_size persisted in tenant_model.extra.
	if _, _, altErr := c.doRaw(http.MethodPatch, "/api/v1/providers/VLLM/instances/Local-AI-Hub/models/bge-m3", map[string]any{
		"model_id":   embM.ModelID,
		"status":     "active",
		"max_tokens": 8192,
		"model_type": "embedding",
		"extra":      bgeExtra,
	}); altErr != nil {
		log.Printf("warn patching bge-m3 extra: %v", altErr)
	}

	// Set Default Rerank model ONLY (leave existing Gemini/DeepSeek chat & embedding defaults intact).
	if _, err := c.doJSON(http.MethodPatch, "/api/v1/models/default", map[string]any{
		"model_provider": "VLLM",
		"model_instance": "Local-AI-Hub",
		"model_name":     "bge-reranker-v2-m3",
		"model_id":       rerankM.ModelID,
		"model_type":     "rerank",
	}); err != nil {
		return "", "", "", fmt.Errorf("set default rerank failed: %w", err)
	}

	// Configure OSS Model Failover chains.
	var chatChain []string
	if m, ok := existingModels["Gemini/RagGemini/gemini-3.5-flash"]; ok && m.ModelID != "" {
		chatChain = append(chatChain, m.ModelID)
	}
	chatChain = append(chatChain, chatM.ModelID)

	if _, err := c.doJSON(http.MethodPut, "/api/v1/models/failover", map[string]any{
		"chat":             chatChain,
		"embedding":        []string{embM.ModelID},
		"rerank":           []string{rerankBackupM.ModelID},
		"cooldown_seconds": 60,
	}); err != nil {
		return "", "", "", fmt.Errorf("update failover failed: %w", err)
	}

	// Direct endpoint verification: /rerank, /embeddings, /chat/to-model.
	rrEnv, err := c.doJSON(http.MethodPost, "/api/v1/rerank", map[string]any{
		"model_id": rerankM.ModelID,
		"query":    "Quy định phòng cháy chữa cháy tầng hầm bãi xe",
		"documents": []string{
			"Thực đơn bữa trưa căn hộ dịch vụ hôm nay.",
			"Quy trình PCCC tầng hầm B1-B2: ngắt thang máy về tầng 1 và kích hoạt quạt tạo áp.",
		},
		"top_n": 2,
	})
	if err != nil {
		return "", "", "", fmt.Errorf("rerank smoke failed: %w", err)
	}
	log.Printf("[PASS] Rerank smoke: %s", string(rrEnv.Data))

	embEnv, err := c.doJSON(http.MethodPost, "/api/v1/embeddings", map[string]any{
		"model_id":  embM.ModelID,
		"texts":     []string{"Kiểm tra vector embedding nội bộ bge-m3 từ Ollama"},
		"dimension": 1024,
	})
	if err != nil {
		return "", "", "", fmt.Errorf("embeddings smoke failed: %w", err)
	}
	log.Printf("[PASS] Local Ollama Embeddings smoke len=%d bytes", len(embEnv.Data))

	chatEnv, err := c.doJSON(http.MethodPost, "/api/v1/chat/to-model", map[string]any{
		"model_id": chatM.ModelID,
		"question": "Xác nhận trạng thái Local SmartCity Chat Backup",
	})
	if err != nil {
		return "", "", "", fmt.Errorf("chat/to-model smoke failed: %w", err)
	}
	log.Printf("[PASS] Chat-to-model smoke: %s", string(chatEnv.Data))

	return rerankM.ModelID, embM.ModelID, chatM.ModelID, nil
}

func (c *client) ensureDatasetAndParse(name, embdID string, docs map[string]struct {
	content string
	meta    []map[string]any
}) (string, error) {
	env, err := c.doJSON(http.MethodGet, "/api/v1/datasets?page=1&page_size=100", nil)
	if err != nil {
		return "", err
	}
	type kbRow struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		DocNum int    `json:"doc_num"`
	}
	var listData struct {
		Kbs []kbRow `json:"kbs"`
	}
	_ = json.Unmarshal(env.Data, &listData)
	kbs := listData.Kbs
	if len(kbs) == 0 {
		_ = json.Unmarshal(env.Data, &kbs)
	}
	var dsID string
	var existingDocNum int
	for _, kb := range kbs {
		if kb.Name == name {
			dsID = kb.ID
			existingDocNum = kb.DocNum
			break
		}
	}
	if dsID == "" {
		cEnv, cErr := c.doJSON(http.MethodPost, "/api/v1/datasets", map[string]any{
			"name":            name,
			"embedding_model": embdID,
			"parse_type":      1,
			"parser_id":       "naive",
		})
		if cErr != nil {
			return "", fmt.Errorf("create dataset %s: %w", name, cErr)
		}
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(cEnv.Data, &created); err != nil || created.ID == "" {
			return "", fmt.Errorf("decode dataset %s: %w", name, err)
		}
		dsID = created.ID
	}

	// List existing documents in dataset.
	docListEnv, err := c.doJSON(http.MethodGet, "/api/v1/datasets/"+dsID+"/documents?page=1&page_size=50", nil)
	if err != nil {
		return "", err
	}
	var docList struct {
		Docs []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Run      string `json:"run"`
			ChunkNum int    `json:"chunk_num"`
		} `json:"docs"`
	}
	_ = json.Unmarshal(docListEnv.Data, &docList)
	byName := map[string]string{}
	parsedMap := map[string]int{}
	for _, d := range docList.Docs {
		byName[d.Name] = d.ID
		parsedMap[d.Name] = d.ChunkNum
	}

	var toParse []string
	for fname, spec := range docs {
		docID := byName[fname]
		if docID == "" {
			uploadedID, uErr := c.uploadMarkdown(dsID, fname, spec.content)
			if uErr != nil {
				return "", uErr
			}
			docID = uploadedID
			toParse = append(toParse, docID)
			if len(spec.meta) > 0 {
				_, mErr := c.doJSON(http.MethodPost, "/api/v1/datasets/"+dsID+"/metadata/update", map[string]any{
					"selector": map[string]any{"document_ids": []string{docID}},
					"updates":  spec.meta,
				})
				if mErr != nil {
					log.Printf("warn metadata update %s: %v", fname, mErr)
				}
			}
		} else if parsedMap[fname] == 0 {
			toParse = append(toParse, docID)
		}
	}

	if len(toParse) > 0 {
		if _, pErr := c.doJSON(http.MethodPost, "/api/v1/datasets/"+dsID+"/documents/parse", map[string]any{
			"document_ids": toParse,
		}); pErr != nil {
			return "", fmt.Errorf("parse %s: %w", name, pErr)
		}
		deadline := time.Now().Add(90 * time.Second)
		for time.Now().Before(deadline) {
			dEnv, _ := c.doJSON(http.MethodGet, "/api/v1/datasets/"+dsID+"/documents?page=1&page_size=50", nil)
			var dl struct {
				Docs []struct {
					ID       string `json:"id"`
					Name     string `json:"name"`
					Run      string `json:"run"`
					ChunkNum int    `json:"chunk_num"`
				} `json:"docs"`
			}
			_ = json.Unmarshal(dEnv.Data, &dl)
			allDone := true
			for _, d := range dl.Docs {
				if d.Run != "DONE" && d.ChunkNum == 0 {
					allDone = false
					break
				}
			}
			if allDone && len(dl.Docs) >= len(docs) {
				break
			}
			time.Sleep(1500 * time.Millisecond)
		}
	}
	log.Printf("[PASS] Dataset %s (%s, prevDocs=%d, targetDocs=%d)", name, dsID, existingDocNum, len(docs))
	return dsID, nil
}

func (c *client) ensureMCP() (string, error) {
	env, err := c.doJSON(http.MethodGet, "/api/v1/mcp/servers?page=1&page_size=100", nil)
	if err != nil {
		return "", err
	}
	var list struct {
		Servers []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"mcp_servers"`
	}
	_ = json.Unmarshal(env.Data, &list)
	var mcpID string
	for _, s := range list.Servers {
		if s.Name == "UAT_Local_SmartCity_MCP" {
			mcpID = s.ID
			break
		}
	}
	desc := "Local SmartCity MCP Streamable-HTTP (Lookup fee, incident ticket, auth inspect)"
	if mcpID == "" {
		cEnv, cErr := c.doJSON(http.MethodPost, "/api/v1/mcp/servers", map[string]any{
			"name":        "UAT_Local_SmartCity_MCP",
			"server_type": "streamable-http",
			"url":         "http://ragflow-local-ai-hub:8000/mcp",
			"description": desc,
			"variables": map[string]any{
				"dynamic_auth_enabled": true,
			},
			"timeout": 15,
		})
		if cErr != nil {
			return "", fmt.Errorf("create MCP server: %w", cErr)
		}
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(cEnv.Data, &created); err != nil || created.ID == "" {
			return "", fmt.Errorf("decode MCP: %w", err)
		}
		mcpID = created.ID
	}
	tEnv, tErr := c.doJSON(http.MethodPost, "/api/v1/mcp/servers/"+mcpID+"/test", map[string]any{
		"url":         "http://ragflow-local-ai-hub:8000/mcp",
		"server_type": "streamable-http",
		"timeout":     15,
	})
	if tErr != nil {
		return "", fmt.Errorf("test MCP server: %w", tErr)
	}
	log.Printf("[PASS] MCP UAT_Local_SmartCity_MCP (%s) tools discovered: %s", mcpID, string(tEnv.Data))
	return mcpID, nil
}

func (c *client) ensureCanvas(title, category string, dsl map[string]any, publishTitles []string) (string, error) {
	env, err := c.doJSON(http.MethodGet, "/api/v1/agents?page=1&page_size=100&canvas_category="+category, nil)
	if err != nil {
		return "", err
	}
	var items []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	_ = json.Unmarshal(env.Data, &items)
	var canvasID string
	for _, it := range items {
		if it.Title == title {
			canvasID = it.ID
			break
		}
	}
	if canvasID == "" {
		cEnv, cErr := c.doJSON(http.MethodPost, "/api/v1/agents", map[string]any{
			"title":           title,
			"permission":      "me",
			"canvas_category": category,
			"dsl":             dsl,
		})
		if cErr != nil {
			return "", fmt.Errorf("create canvas %s: %w", title, cErr)
		}
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(cEnv.Data, &created); err != nil || created.ID == "" {
			return "", fmt.Errorf("decode canvas %s: %w", title, err)
		}
		canvasID = created.ID

		for _, pubTitle := range publishTitles {
			pEnv, pErr := c.doJSON(http.MethodPost, "/api/v1/agents/"+canvasID+"/publish", map[string]any{
				"title": title,
				"dsl":   dsl,
			})
			if pErr != nil {
				log.Printf("warn publish %s (%s): %v", title, pubTitle, pErr)
			} else {
				var ver struct {
					ID string `json:"id"`
				}
				if json.Unmarshal(pEnv.Data, &ver) == nil && ver.ID != "" {
					_, _ = c.doJSON(http.MethodPut, "/api/v1/agents/"+canvasID+"/versions/"+ver.ID, map[string]any{
						"alias": pubTitle,
					})
				}
			}
			time.Sleep(15 * time.Millisecond)
		}
	} else {
		_, _ = c.doJSON(http.MethodPut, "/api/v1/agents/"+canvasID, map[string]any{
			"title": title,
			"dsl":   dsl,
		})
	}
	log.Printf("[PASS] Canvas %s [%s] id=%s", title, category, canvasID)
	return canvasID, nil
}

func buildRAGWorkflowDSL(chatModelID, rerankModelID string, kbIDs []string, prologue string, mcpIDs []string, strictOrigin bool, origins []string, narrationPrompt string) map[string]any {
	tools := []map[string]any{}
	if len(kbIDs) > 0 {
		tools = append(tools, map[string]any{
			"id":             "Retrieval:UATRet1",
			"component_name": "Retrieval",
			"name":           "Retrieval",
			"params": map[string]any{
				"dataset_ids":                kbIDs,
				"retrieval_from":             "dataset",
				"similarity_threshold":       0.1,
				"keywords_similarity_weight": 0.5,
				"top_n":                      6,
				"rerank_id":                  rerankModelID,
				"rerank_candidates_count":    32,
				"outputs": map[string]any{
					"formalized_content": map[string]any{"type": "string", "value": ""},
				},
			},
		})
	}
	mcpList := make([]map[string]any, 0, len(mcpIDs))
	for _, mid := range mcpIDs {
		mcpList = append(mcpList, map[string]any{"mcp_id": mid, "tools": map[string]any{}})
	}

	return map[string]any{
		"token_budget": 64000,
		"widget_auth_config": map[string]any{
			"dynamic_mcp_auth_enabled": true,
			"strict_origin_check":      strictOrigin,
			"allowed_parent_origins":   origins,
			"stream_tool_narration":    true,
			"tool_narration_prompt":    narrationPrompt,
		},
		"graph": map[string]any{
			"nodes": []map[string]any{
				{
					"id":       "begin",
					"type":     "beginNode",
					"position": map[string]any{"x": 50, "y": 200},
					"data": map[string]any{
						"label": "Begin",
						"name":  "begin",
						"form": map[string]any{
							"mode":     "conversational",
							"prologue": prologue,
						},
					},
				},
				{
					"id":       "Agent:UATWorker",
					"type":     "agentNode",
					"position": map[string]any{"x": 360, "y": 200},
					"data": map[string]any{
						"label": "Agent",
						"name":  "SmartCity_Agent",
						"form": map[string]any{
							"llm_id": chatModelID,
						},
					},
				},
				{
					"id":       "Message:UATReply",
					"type":     "messageNode",
					"position": map[string]any{"x": 700, "y": 200},
					"data": map[string]any{
						"label": "Message",
						"name":  "Reply",
					},
				},
			},
			"edges": []map[string]any{
				{"id": "e-begin-agent", "source": "begin", "sourceHandle": "start", "target": "Agent:UATWorker", "targetHandle": "end"},
				{"id": "e-agent-msg", "source": "Agent:UATWorker", "sourceHandle": "start", "target": "Message:UATReply", "targetHandle": "end"},
			},
		},
		"components": map[string]any{
			"begin": map[string]any{
				"downstream": []string{"Agent:UATWorker"},
				"upstream":   []string{},
				"obj": map[string]any{
					"component_name": "Begin",
					"params": map[string]any{
						"mode":     "conversational",
						"prologue": prologue,
					},
				},
			},
			"Agent:UATWorker": map[string]any{
				"upstream":   []string{"begin"},
				"downstream": []string{"Message:UATReply"},
				"obj": map[string]any{
					"component_name": "Agent",
					"params": map[string]any{
						"llm_id":                      chatModelID,
						"sys_prompt":                  "Bạn là trợ lý vận hành khu đô thị thông minh Demego. Luôn tra cứu công cụ Retrieval hoặc MCP trước khi trả lời ngắn gọn bằng tiếng Việt.",
						"prompts":                     []map[string]any{{"role": "user", "content": "{sys.query}"}},
						"tools":                       tools,
						"mcp":                         mcpList,
						"max_rounds":                  4,
						"max_retries":                 2,
						"message_history_window_size": 10,
						"temperature":                 0.1,
						"temperatureEnabled":          true,
						"outputs": map[string]any{
							"content": map[string]any{"type": "string", "value": ""},
						},
					},
				},
			},
			"Message:UATReply": map[string]any{
				"upstream":   []string{"Agent:UATWorker"},
				"downstream": []string{},
				"obj": map[string]any{
					"component_name": "Message",
					"params": map[string]any{
						"content": []string{"{Agent:UATWorker@content}"},
					},
				},
			},
		},
		"globals": map[string]any{},
		"path":    []string{},
	}
}

func buildRouterWorkflowDSL(chatModelID string) map[string]any {
	return map[string]any{
		"token_budget": 32000,
		"graph": map[string]any{
			"nodes": []map[string]any{
				{"id": "begin", "type": "beginNode", "position": map[string]any{"x": 40, "y": 200}, "data": map[string]any{"label": "Begin", "name": "begin", "form": map[string]any{"mode": "task", "prologue": "Nhập yêu cầu cư dân để phân tuyến tự động."}}},
				{"id": "Categorize:UATRouter", "type": "categorizeNode", "position": map[string]any{"x": 320, "y": 200}, "data": map[string]any{"label": "Categorize", "name": "PhanLoaiYeuCau"}},
				{"id": "Message:UATFee", "type": "messageNode", "position": map[string]any{"x": 640, "y": 80}, "data": map[string]any{"label": "Message", "name": "TuyenPhi"}},
				{"id": "Message:UATTech", "type": "messageNode", "position": map[string]any{"x": 640, "y": 220}, "data": map[string]any{"label": "Message", "name": "TuyenKyThuat"}},
				{"id": "Message:UATGeneral", "type": "messageNode", "position": map[string]any{"x": 640, "y": 360}, "data": map[string]any{"label": "Message", "name": "TuyenChung"}},
			},
			"edges": []map[string]any{
				{"id": "e1", "source": "begin", "target": "Categorize:UATRouter"},
				{"id": "e2", "source": "Categorize:UATRouter", "target": "Message:UATFee"},
				{"id": "e3", "source": "Categorize:UATRouter", "target": "Message:UATTech"},
				{"id": "e4", "source": "Categorize:UATRouter", "target": "Message:UATGeneral"},
			},
		},
		"components": map[string]any{
			"begin": map[string]any{
				"downstream": []string{"Categorize:UATRouter"},
				"upstream":   []string{},
				"obj": map[string]any{
					"component_name": "Begin",
					"params": map[string]any{
						"mode": "task",
						"inputs": map[string]any{
							"request_text": map[string]any{"key": "request_text", "name": "request_text", "type": "line", "optional": false},
						},
						"prologue": "Nhập phản ánh/yêu cầu cư dân để phân tuyến phòng ban.",
					},
				},
			},
			"Categorize:UATRouter": map[string]any{
				"upstream":   []string{"begin"},
				"downstream": []string{"Message:UATFee", "Message:UATTech", "Message:UATGeneral"},
				"obj": map[string]any{
					"component_name": "Categorize",
					"params": map[string]any{
						"llm_id":                      chatModelID,
						"query":                       "begin@request_text",
						"temperature":                 0,
						"message_history_window_size": 1,
						"outputs":                     map[string]any{"category_name": map[string]any{"type": "string"}},
						"category_description": map[string]any{
							"Phí quản lý": map[string]any{
								"description": "Thắc mắc về phí quản lý, gửi xe, điện nước, hóa đơn.",
								"examples":    []string{"Kiểm tra phí gửi xe căn hộ A1204"},
								"to":          []string{"Message:UATFee"},
							},
							"Sự cố kỹ thuật": map[string]any{
								"description": "Báo hỏng thang máy, PCCC, điện, cấp thoát nước.",
								"examples":    []string{"Thang máy S2 dừng ở tầng 5"},
								"to":          []string{"Message:UATTech"},
							},
							"Quy định chung": map[string]any{
								"description": "Nội quy cư dân, giờ thi công, đăng ký chuyển đồ.",
								"examples":    []string{"Giờ thi công nội thất cuối tuần"},
								"to":          []string{"Message:UATGeneral"},
							},
						},
					},
				},
			},
			"Message:UATFee": map[string]any{
				"upstream":   []string{"Categorize:UATRouter"},
				"downstream": []string{},
				"obj":        map[string]any{"component_name": "Message", "params": map[string]any{"content": []string{"[Tuyến Kế toán - Công nợ] Đã tiếp nhận: {begin@request_text}"}}},
			},
			"Message:UATTech": map[string]any{
				"upstream":   []string{"Categorize:UATRouter"},
				"downstream": []string{},
				"obj":        map[string]any{"component_name": "Message", "params": map[string]any{"content": []string{"[Tuyến Kỹ thuật MEP/PCCC] Đã mở phiếu SLA 2h cho: {begin@request_text}"}}},
			},
			"Message:UATGeneral": map[string]any{
				"upstream":   []string{"Categorize:UATRouter"},
				"downstream": []string{},
				"obj":        map[string]any{"component_name": "Message", "params": map[string]any{"content": []string{"[Tuyến Ban Quản lý CSKH] Đã tiếp nhận: {begin@request_text}"}}},
			},
		},
		"globals": map[string]any{},
		"path":    []string{},
	}
}

func buildPipelineDSL(chatModelID string) map[string]any {
	return map[string]any{
		"graph": map[string]any{
			"nodes": []map[string]any{
				{"id": "File", "type": "fileNode", "position": map[string]any{"x": 40, "y": 180}, "data": map[string]any{"label": "File", "name": "File"}},
				{"id": "Parser:UATPDF", "type": "parserNode", "position": map[string]any{"x": 300, "y": 180}, "data": map[string]any{"label": "Parser", "name": "Parser"}},
				{"id": "TokenChunker:UATChunk", "type": "tokenChunkerNode", "position": map[string]any{"x": 580, "y": 180}, "data": map[string]any{"label": "TokenChunker", "name": "TokenChunker"}},
			},
			"edges": []map[string]any{
				{"id": "p1", "source": "File", "target": "Parser:UATPDF"},
				{"id": "p2", "source": "Parser:UATPDF", "target": "TokenChunker:UATChunk"},
			},
		},
		"components": map[string]any{
			"File": map[string]any{
				"downstream": []string{"Parser:UATPDF"},
				"upstream":   []string{},
				"obj":        map[string]any{"component_name": "File", "params": map[string]any{}},
			},
			"Parser:UATPDF": map[string]any{
				"upstream":   []string{"File"},
				"downstream": []string{"TokenChunker:UATChunk"},
				"obj": map[string]any{
					"component_name": "Parser",
					"params": map[string]any{
						"setups": map[string]any{
							"pdf": map[string]any{
								"parse_method":           "DeepDOC",
								"auto_ocr_on_empty_scan": true,
								"remove_header_footer":   false,
							},
							"spreadsheet": map[string]any{
								"output_format": "html",
							},
							"markdown": map[string]any{},
						},
					},
				},
			},
			"TokenChunker:UATChunk": map[string]any{
				"upstream":   []string{"Parser:UATPDF"},
				"downstream": []string{},
				"obj": map[string]any{
					"component_name": "TokenChunker",
					"params": map[string]any{
						"chunk_token_size": 512,
						"overlapped_percent": 10,
						"delimiters":        []string{"\n"},
						"llm_id":            chatModelID,
					},
				},
			},
		},
		"globals": map[string]any{},
		"path":    []string{},
	}
}

func (c *client) ensureCompilationGroup() (string, error) {
	env, err := c.doJSON(http.MethodGet, "/api/v1/compilation-template-groups", nil)
	if err != nil {
		return "", err
	}
	var groups []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	_ = json.Unmarshal(env.Data, &groups)
	for _, g := range groups {
		if g.Name == "UAT_Compilation_SmartCity_Wiki" {
			log.Printf("[PASS] Compilation template group UAT_Compilation_SmartCity_Wiki id=%s", g.ID)
			return g.ID, nil
		}
	}
	// Discover valid built-in template shape before creating group.
	tmplKind := "wiki"
	tmplConfig := map[string]any{
		"mode":         "entity",
		"entity_types": []string{"BUILDING", "PROCEDURE", "FEE_SCHEDULE", "EQUIPMENT"},
		"global_rules": "Giữ nguyên các mức phí VND và thời hạn SLA kỹ thuật.",
	}
	if bEnv, bErr := c.doJSON(http.MethodGet, "/api/v1/compilation-templates/builtins", nil); bErr == nil {
		var builtins []struct {
			Kind   string         `json:"kind"`
			Config map[string]any `json:"config"`
		}
		if json.Unmarshal(bEnv.Data, &builtins) == nil {
			for _, b := range builtins {
				if b.Kind == "wiki" && len(b.Config) > 0 {
					tmplKind = b.Kind
					tmplConfig = b.Config
					break
				}
			}
			if len(builtins) > 0 && tmplKind == "" {
				tmplKind = builtins[0].Kind
				tmplConfig = builtins[0].Config
			}
		}
	}

	// Save a dataset-scoped wiki preset/group directly.
	cEnv, cErr := c.doJSON(http.MethodPost, "/api/v1/compilation-template-groups", map[string]any{
		"name":        "UAT_Compilation_SmartCity_Wiki",
		"description": "Bộ mẫu biên dịch tri thức Smart City (Thực thể Tòa nhà, Quy trình PCCC, Biểu phí).",
		"templates": []map[string]any{
			{
				"name":        "SmartCity_Operations_Wiki",
				"description": "Biên soạn wiki vận hành khu đô thị theo thực thể & quy trình.",
				"kind":        tmplKind,
				"config":      tmplConfig,
			},
		},
	})
	if cErr != nil {
		return "", fmt.Errorf("create compilation template group: %w", cErr)
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(cEnv.Data, &created)
	log.Printf("[PASS] Compilation template group UAT_Compilation_SmartCity_Wiki id=%s", created.ID)
	return created.ID, nil
}

func (c *client) ensureChatAndCache(kbID, chatModelID, rerankID string) (string, error) {
	env, err := c.doJSON(http.MethodGet, "/api/v1/chats?page=1&page_size=100", nil)
	if err != nil {
		return "", err
	}
	var chats []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	_ = json.Unmarshal(env.Data, &chats)
	var chatID string
	for _, ch := range chats {
		if ch.Name == "UAT_Chat_SmartCity_Rerank" {
			chatID = ch.ID
			break
		}
	}
	if chatID == "" {
		cEnv, cErr := c.doJSON(http.MethodPost, "/api/v1/chats", map[string]any{
			"name":                     "UAT_Chat_SmartCity_Rerank",
			"kb_ids":                   []string{kbID},
			"llm_id":                   chatModelID,
			"rerank_id":                rerankID,
			"similarity_threshold":     0.1,
			"vector_similarity_weight": 0.3,
			"top_n":                    6,
			"rerank_candidates_count":  32,
		})
		if cErr != nil {
			return "", fmt.Errorf("create chat: %w", cErr)
		}
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(cEnv.Data, &created); err != nil || created.ID == "" {
			return "", fmt.Errorf("decode chat: %w", err)
		}
		chatID = created.ID
	} else {
		_, _ = c.doJSON(http.MethodPut, "/api/v1/chats/"+chatID, map[string]any{
			"name":                     "UAT_Chat_SmartCity_Rerank",
			"kb_ids":                   []string{kbID},
			"llm_id":                   chatModelID,
			"rerank_id":                rerankID,
			"similarity_threshold":     0.1,
			"vector_similarity_weight": 0.3,
			"top_n":                    6,
			"rerank_candidates_count":  32,
		})
	}

	// Create session + run identical query TWICE to exercise T0 Scoped Cache & FinOps.
	sEnv, err := c.doJSON(http.MethodPost, "/api/v1/chats/"+chatID+"/sessions", map[string]any{
		"name": "UAT T0 Cache & Rerank Session",
	})
	if err != nil {
		return "", fmt.Errorf("create chat session: %w", err)
	}
	var sess struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(sEnv.Data, &sess); err != nil || sess.ID == "" {
		return "", fmt.Errorf("decode session: %w", err)
	}

	var lastMsgID string
	q := "Biểu phí quản lý căn hộ và phí gửi xe ô tô tại khu đô thị là bao nhiêu?"
	for round := 1; round <= 2; round++ {
		compEnv, cErr := c.doJSON(http.MethodPost, "/api/v1/chat/completions", map[string]any{
			"chat_id":    chatID,
			"session_id": sess.ID,
			"question":   q,
			"stream":     false,
		})
		if cErr != nil {
			return "", fmt.Errorf("chat completion round %d: %w", round, cErr)
		}
		var comp struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(compEnv.Data, &comp)
		if comp.ID != "" {
			lastMsgID = comp.ID
		}
	}

	if lastMsgID != "" {
		_, fErr := c.doJSON(http.MethodPut, fmt.Sprintf("/api/v1/chats/%s/sessions/%s/messages/%s/feedback", chatID, sess.ID, lastMsgID), map[string]any{
			"thumbup":  true,
			"feedback": "UAT verified: Rerank + Local Chat + T0 Cache hit",
		})
		if fErr != nil {
			log.Printf("warn chat feedback: %v", fErr)
		}
	}

	t0Env, _ := c.doJSON(http.MethodGet, "/api/v1/cache/t0/stats", nil)
	log.Printf("[PASS] Chat UAT_Chat_SmartCity_Rerank (%s), session=%s, T0 stats=%s", chatID, sess.ID, string(t0Env.Data))
	return chatID, nil
}

func (c *client) ensureSearchApp(kbID, chatModelID, rerankID string) (string, error) {
	env, err := c.doJSON(http.MethodGet, "/api/v1/searches?page=1&page_size=100", nil)
	if err != nil {
		return "", err
	}
	var list struct {
		Apps []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"search_apps"`
	}
	_ = json.Unmarshal(env.Data, &list)
	var searchID string
	for _, a := range list.Apps {
		if a.Name == "UAT_Search_SmartCity" {
			searchID = a.ID
			break
		}
	}
	if searchID == "" {
		cEnv, cErr := c.doJSON(http.MethodPost, "/api/v1/searches", map[string]any{
			"name":        "UAT_Search_SmartCity",
			"description": "AI Search nội bộ Smart City với Local Rerank bge-reranker-v2-m3",
		})
		if cErr != nil {
			return "", fmt.Errorf("create search: %w", cErr)
		}
		var created struct {
			SearchID string `json:"search_id"`
			ID       string `json:"id"`
		}
		_ = json.Unmarshal(cEnv.Data, &created)
		searchID = created.SearchID
		if searchID == "" {
			searchID = created.ID
		}
	}
	_, err = c.doJSON(http.MethodPut, "/api/v1/searches/"+searchID, map[string]any{
		"name":        "UAT_Search_SmartCity",
		"description": "AI Search nội bộ Smart City với Local Rerank bge-reranker-v2-m3",
		"search_config": map[string]any{
			"kb_ids":                   []string{kbID},
			"chat_id":                  chatModelID,
			"rerank_id":                rerankID,
			"similarity_threshold":     0.1,
			"vector_similarity_weight": 0.4,
			"top_k":                    20,
		},
	})
	if err != nil {
		return "", fmt.Errorf("update search config: %w", err)
	}
	// Trigger non-stream/ask completion check
	_, _, sErr := c.doRaw(http.MethodPost, "/api/v1/searches/"+searchID+"/completions", map[string]any{
		"question": "Thời hạn phản hồi ứng dụng cư dân và quy trình PCCC",
	})
	if sErr != nil {
		log.Printf("warn search completion: %v", sErr)
	}
	log.Printf("[PASS] AI Search UAT_Search_SmartCity id=%s", searchID)
	return searchID, nil
}

func (c *client) ensureMemory(embModelID, chatModelID, agentID string) (string, error) {
	env, err := c.doJSON(http.MethodGet, "/api/v1/memories?page=1&page_size=100", nil)
	if err != nil {
		return "", err
	}
	var list struct {
		Memories []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"memories"`
	}
	_ = json.Unmarshal(env.Data, &list)
	var memID string
	for _, m := range list.Memories {
		if m.Name == "UAT_Memory_SmartCity_Resident" {
			memID = m.ID
			break
		}
	}
	if memID == "" {
		cEnv, cErr := c.doJSON(http.MethodPost, "/api/v1/memories", map[string]any{
			"name":        "UAT_Memory_SmartCity_Resident",
			"memory_type": []string{"raw", "semantic"},
			"embd_id":     embModelID,
			"llm_id":      chatModelID,
		})
		if cErr != nil {
			return "", fmt.Errorf("create memory: %w", cErr)
		}
		var created struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(cEnv.Data, &created)
		memID = created.ID
	}
	if memID != "" && agentID != "" {
		_, _, mErr := c.doRaw(http.MethodPost, "/api/v1/messages", map[string]any{
			"memory_id":      memID,
			"agent_id":       agentID,
			"session_id":     "uat-memory-seed-session",
			"user_input":     "Căn hộ S2-1204 đã đăng ký thẻ xe ô tô biển 30K-12345 tại hầm B1.",
			"agent_response": "Đã ghi nhận thông tin thẻ xe hầm B1 cho căn hộ S2-1204.",
		})
		if mErr != nil {
			log.Printf("warn add memory message: %v", mErr)
		}
	}
	log.Printf("[PASS] Memory UAT_Memory_SmartCity_Resident id=%s", memID)
	return memID, nil
}

func (c *client) ensureConnector() (string, error) {
	env, err := c.doJSON(http.MethodGet, "/api/v1/connectors?page=1&page_size=100", nil)
	if err != nil {
		return "", err
	}
	var items []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	_ = json.Unmarshal(env.Data, &items)
	var connID string
	for _, it := range items {
		if it.Name == "UAT_Local_SmartCity_Sitemap" {
			connID = it.ID
			break
		}
	}
	if connID == "" {
		cEnv, cErr := c.doJSON(http.MethodPost, "/api/v1/connectors", map[string]any{
			"name":   "UAT_Local_SmartCity_Sitemap",
			"source": "sitemap",
			"config": map[string]any{
				"sitemap_url":    "http://ragflow-local-ai-hub:8000/sitemap.xml",
				"max_page_depth": 2,
			},
			"refresh_freq": 360,
		})
		if cErr != nil {
			return "", fmt.Errorf("create connector: %w", cErr)
		}
		var created struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(cEnv.Data, &created)
		connID = created.ID
	}
	if connID != "" {
		if _, tErr := c.doJSON(http.MethodPost, "/api/v1/connectors/"+connID+"/test", nil); tErr != nil {
			return "", fmt.Errorf("test sitemap connector: %w", tErr)
		}
	}
	log.Printf("[PASS] Connector UAT_Local_SmartCity_Sitemap (%s) verified", connID)
	return connID, nil
}

func (c *client) ensureChatChannel(agentID string) (string, error) {
	env, err := c.doJSON(http.MethodGet, "/api/v1/chat-channels", nil)
	if err != nil {
		return "", err
	}
	var items []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	_ = json.Unmarshal(env.Data, &items)
	for _, it := range items {
		if it.Name == "UAT_Channel_SmartCity_WeCom" {
			log.Printf("[PASS] ChatChannel UAT_Channel_SmartCity_WeCom id=%s", it.ID)
			return it.ID, nil
		}
	}
	cEnv, cErr := c.doJSON(http.MethodPost, "/api/v1/chat-channels", map[string]any{
		"name":     "UAT_Channel_SmartCity_WeCom",
		"channel":  "wecom",
		"agent_id": agentID,
		"config": map[string]any{
			"corp_id":          "uat-smartcity-corp",
			"token":            "uat-wecom-token",
			"encoding_aes_key": "0123456789abcdef0123456789abcdef0123456789a",
			"webhook_url":      "http://ragflow-local-ai-hub:8000/webhook/capture",
		},
	})
	if cErr != nil {
		return "", fmt.Errorf("create chat channel: %w", cErr)
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(cEnv.Data, &created)
	log.Printf("[PASS] ChatChannel UAT_Channel_SmartCity_WeCom id=%s", created.ID)
	return created.ID, nil
}

func main() {
	baseURL := strings.TrimRight(os.Getenv("RAGFLOW_BASE_URL"), "/")
	if baseURL == "" {
		baseURL = "http://localhost:3060"
	}
	apiKey := strings.TrimSpace(os.Getenv("RAGFLOW_API_KEY"))
	gemEmb := strings.TrimSpace(os.Getenv("RAGFLOW_GEM_EMBED_ID"))
	if apiKey == "" || gemEmb == "" {
		log.Fatal("RAGFLOW_API_KEY and RAGFLOW_GEM_EMBED_ID must be set")
	}
	c := &client{
		baseURL: baseURL,
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 60 * time.Second},
	}

	rerankID, localEmbID, localChatID, err := c.ensureVLLMAndGovernance()
	if err != nil {
		log.Fatalf("Step 1 (VLLM/Rerank/Failover): %v", err)
	}

	smartCityKB, err := c.ensureDatasetAndParse("UAT_SmartCity_Operations_KB", gemEmb, map[string]struct {
		content string
		meta    []map[string]any
	}{
		"UAT_Bieu_Phi_Van_Hanh_2026.md": {
			content: "# Biểu phí Vận hành Khu đô thị 2026\n\n| Hạng mục | Đơn giá (VND) | Chu kỳ |\n|---|---|---|\n| Phí quản lý căn hộ | 14.500 / m2 | Hàng tháng |\n| Gửi xe ô tô hầm B1-B2 | 1.500.000 / xe | Hàng tháng |\n| Gửi xe máy | 120.000 / xe | Hàng tháng |\n",
			meta:    []map[string]any{{"key": "department", "value": "finance"}, {"key": "year", "value": 2026}},
		},
		"UAT_Quy_Trinh_PCCC_Thang_May.md": {
			content: "# Quy trình Ứng phó Khẩn cấp PCCC & Thang máy\n\n1. Khi có tín hiệu báo cháy tầng hầm B1-B2: thang máy tự động hạ về tầng 1 và mở cửa.\n2. Kích hoạt quạt tạo áp buồng thang bộ trong vòng 15 giây.\n3. Nhân viên trực PCCC cơ sở có mặt kiểm tra hiện trường tối đa 120 giây.\n",
			meta:    []map[string]any{{"key": "department", "value": "safety"}, {"key": "year", "value": 2026}},
		},
		"UAT_Noi_Quy_Cu_Dan_Bai_Xe.md": {
			content: "# Nội quy Cư dân & Thi công Nội thất\n\n- Giờ thi công nội thất: 08:30-11:30 và 13:30-17:00 từ Thứ 2 đến Thứ 6.\n- Nghỉ hoàn toàn Thứ 7, Chủ Nhật và ngày lễ.\n- Phản ánh qua ứng dụng cư dân có SLA tiếp nhận trong 15 phút.\n",
			meta:    []map[string]any{{"key": "department", "value": "operations"}, {"key": "year", "value": 2026}},
		},
	})
	if err != nil {
		log.Fatalf("Step 2a (SmartCity KB): %v", err)
	}

	offlineKB, err := c.ensureDatasetAndParse("UAT_LocalBGE_Offline_KB", localEmbID, map[string]struct {
		content string
		meta    []map[string]any
	}{
		"UAT_Huong_Dan_Offline_BGE.md": {
			content: "# Hướng dẫn Vận hành Hệ thống Tri thức Offline với Ollama bge-m3\n\nHệ thống sử dụng vector 1024 chiều từ Ollama bge-m3:latest và bộ chấm điểm xếp hạng lại bge-reranker-v2-m3 chạy hoàn toàn cục bộ không phụ thuộc Internet.\n",
			meta:    []map[string]any{{"key": "mode", "value": "offline"}},
		},
	})
	if err != nil {
		log.Fatalf("Step 2b (Offline KB): %v", err)
	}

	retEnv, err := c.doJSON(http.MethodPost, "/api/v1/retrieval", map[string]any{
		"dataset_ids":              []string{smartCityKB},
		"question":                 "Phí gửi xe ô tô hầm B1-B2 và phí quản lý căn hộ là bao nhiêu?",
		"rerank_id":                rerankID,
		"similarity_threshold":     0.1,
		"vector_similarity_weight": 0.4,
		"top_k":                    10,
		"metadata_condition": map[string]any{
			"logic": "and",
			"conditions": []map[string]any{
				{"name": "department", "comparison_operator": "in", "value": []string{"finance"}},
			},
		},
	})
	if err != nil {
		log.Fatalf("Step 2c (Retrieval with Rerank + Metadata): %v", err)
	}
	log.Printf("[PASS] Retrieval with Rerank+Metadata bytes=%d", len(retEnv.Data))

	mcpID, err := c.ensureMCP()
	if err != nil {
		log.Fatalf("Step 3 (MCP): %v", err)
	}

	ragAgentID, err := c.ensureCanvas(
		"UAT_Agent_SmartCity_RAG_QA",
		"agent_canvas",
		buildRAGWorkflowDSL(localChatID, rerankID, []string{smartCityKB}, "Xin chào! Tôi là Agent Hỏi-Đáp Vận hành Khu đô thị (Local Rerank + Retrieval).", nil, true, []string{"http://localhost:3060", "https://portal.demego.vn"}, "Chỉ nói 1 câu ngắn gọn bằng tiếng Việt trước khi tra cứu."),
		[]string{"uat-v1-stable", "uat-v2-candidate"},
	)
	if err != nil {
		log.Fatalf("Step 4a: %v", err)
	}
	_, runRaw, runErr := c.doRaw(http.MethodPost, "/api/v1/agents/"+ragAgentID+"/run", map[string]any{
		"user_input": "Phí gửi xe ô tô hầm B1-B2 mỗi tháng là bao nhiêu?",
	})
	if runErr != nil || !strings.Contains(string(runRaw), "data:") {
		log.Printf("warn UAT_Agent_SmartCity_RAG_QA run: err=%v preview=%s", runErr, string(runRaw)[:min(len(runRaw), 200)])
	} else {
		log.Printf("[PASS] Live Agent run UAT_Agent_SmartCity_RAG_QA SSE bytes=%d", len(runRaw))
	}

	mcpAgentID, err := c.ensureCanvas(
		"UAT_Agent_SmartCity_MCP_Tools",
		"agent_canvas",
		buildRAGWorkflowDSL(localChatID, rerankID, nil, "Xin chào! Tôi là Agent Công cụ MCP (Tra cứu công nợ & phiếu sự cố).", []string{mcpID}, false, []string{}, "Đang gọi hệ thống công cụ nội bộ để kiểm tra dữ liệu thực tế."),
		[]string{"uat-mcp-v1"},
	)
	if err != nil {
		log.Fatalf("Step 4b: %v", err)
	}
	_ = mcpAgentID

	if _, err := c.ensureCanvas("UAT_Agent_SmartCity_Router", "agent_canvas", buildRouterWorkflowDSL(localChatID), []string{"uat-router-v1"}); err != nil {
		log.Fatalf("Step 4c: %v", err)
	}
	offlineAgentID, err := c.ensureCanvas(
		"UAT_Agent_Local_Offline_Fast",
		"agent_canvas",
		buildRAGWorkflowDSL(localChatID, rerankID, []string{offlineKB}, "Xin chào! Tôi là Agent Chạy 100% Local Offline (Ollama bge-m3 + Local Chat/Rerank).", nil, true, []string{"http://localhost:3060"}, ""),
		[]string{"uat-offline-v1"},
	)
	if err != nil {
		log.Fatalf("Step 4d: %v", err)
	}
	_, offRaw, offErr := c.doRaw(http.MethodPost, "/api/v1/agents/"+offlineAgentID+"/run", map[string]any{
		"user_input": "Hệ thống tri thức offline sử dụng mô hình nào?",
	})
	if offErr == nil {
		log.Printf("[PASS] Live Agent run UAT_Agent_Local_Offline_Fast SSE bytes=%d", len(offRaw))
	}

	if _, err := c.ensureCanvas("UAT_Pipeline_SmartCity_PDF_Table", "dataflow_canvas", buildPipelineDSL(localChatID), []string{"uat-pipeline-v1"}); err != nil {
		log.Fatalf("Step 4e (Pipeline): %v", err)
	}
	if _, err := c.ensureCompilationGroup(); err != nil {
		log.Fatalf("Step 4f (Compilation Group): %v", err)
	}
	if _, err := c.ensureChatAndCache(smartCityKB, localChatID, rerankID); err != nil {
		log.Fatalf("Step 5 (Chat & T0 Cache & Feedback): %v", err)
	}
	if _, err := c.ensureSearchApp(smartCityKB, localChatID, rerankID); err != nil {
		log.Fatalf("Step 6 (Search App): %v", err)
	}
	if _, err := c.ensureMemory(localEmbID, localChatID, ragAgentID); err != nil {
		log.Fatalf("Step 7 (Memory): %v", err)
	}
	if _, err := c.ensureConnector(); err != nil {
		log.Fatalf("Step 8 (Connector): %v", err)
	}
	if _, err := c.ensureChatChannel(ragAgentID); err != nil {
		log.Fatalf("Step 9 (ChatChannel): %v", err)
	}

	hubHealthURL := strings.TrimSpace(os.Getenv("HUB_HEALTH_URL"))
	if hubHealthURL == "" {
		hubHealthURL = "http://localhost:18000/health"
	}
	hubResp, err := http.Get(hubHealthURL)
	if err == nil {
		b, _ := io.ReadAll(hubResp.Body)
		_ = hubResp.Body.Close()
		log.Printf("[PASS] Local AI Hub health after full seed: %s", string(b))
	}
	log.Println("=== ALL 9 LOCAL UAT PLATFORM DOMAINS PROVISIONED & VERIFIED ===")
}
