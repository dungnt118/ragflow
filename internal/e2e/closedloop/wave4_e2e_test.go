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
	"regexp"
	"strings"
	"testing"
)

func TestWave4_GATE08_CustomFeaturesAndGovernanceParity(t *testing.T) {
	env := newE2EEnv(t)

	// 1. Verify root SPA HTML & freshly built Wave 4 entry bundle are served.
	rootResp, err := env.client.Get(env.baseURL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	rootBytes, _ := io.ReadAll(rootResp.Body)
	_ = rootResp.Body.Close()
	if rootResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / status=%d body=%s", rootResp.StatusCode, string(rootBytes))
	}
	rootHTML := string(rootBytes)
	if !strings.Contains(strings.ToLower(rootHTML), "<html") {
		t.Fatalf("GET / expected HTML root document, got prefix=%q", rootHTML[:min(len(rootHTML), 200)])
	}
	bundleRe := regexp.MustCompile(`/(?:entry|assets)/js/index-[^"']+\.js`)
	bundlePath := bundleRe.FindString(rootHTML)
	if bundlePath == "" {
		t.Fatalf("GET / missing Vite entry bundle script reference in HTML")
	}
	jsResp, err := env.client.Get(env.baseURL + bundlePath)
	if err != nil {
		t.Fatalf("GET %s: %v", bundlePath, err)
	}
	_ = jsResp.Body.Close()
	if jsResp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s status=%d", bundlePath, jsResp.StatusCode)
	}

	// 2. Verify all 9 custom & governance endpoints return HTTP 200 and code=0.
	readEndpoints := []string{
		"/api/v1/system/token-usage/dashboard",
		"/api/v1/system/token-usage/logs?page=1&page_size=5",
		"/api/v1/feedback/sessions?page=1&page_size=5",
		"/api/v1/models/failover",
		"/api/v1/cache/t0/stats",
		"/api/v1/datasets/embd-migration/inspect",
		"/api/v1/mcp/servers",
		"/api/v1/chat-channels",
		"/api/v1/connectors",
	}
	for _, ep := range readEndpoints {
		_ = env.doJSON(http.MethodGet, ep, nil)
	}

	// 3. Verify Dataset self-serve routes: compilation status/pause/resume, resync, embd dry-run.
	dsID := env.createDataset("w4")
	_ = env.doJSON(http.MethodGet, "/api/v1/datasets/"+dsID+"/compilation/status", nil)
	_ = env.doJSON(http.MethodPost, "/api/v1/datasets/"+dsID+"/compilation/pause", map[string]any{
		"reason": "gate08-e2e-pause",
	})
	_ = env.doJSON(http.MethodPost, "/api/v1/datasets/"+dsID+"/compilation/resume", nil)
	_ = env.doJSON(http.MethodPost, "/api/v1/datasets/"+dsID+"/documents/resync", map[string]any{
		"delete": true,
	})
	_ = env.doJSON(http.MethodPost, "/api/v1/datasets/embd-migration/apply", map[string]any{
		"dry_run":     true,
		"dataset_ids": []string{dsID},
	})

	// 4. Verify Agent widget_auth_config (strict_origin_check), token_budget, and rollback-live parity.
	dsl := map[string]any{
		"token_budget": 32000,
		"widget_auth_config": map[string]any{
			"dynamic_mcp_auth_enabled": true,
			"strict_origin_check":      true,
			"allowed_parent_origins":   []string{"https://erp.demego.vn"},
			"stream_tool_narration":    true,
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
							"prologue": "GATE-08 agent parity",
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
						"prologue": "GATE-08 agent parity",
						"mode":     "conversational",
					},
				},
			},
		},
		"path": []any{"begin_0"},
	}
	canvasID := env.createTempAgent("w4_parity", dsl)

	detailResp := env.doJSON(http.MethodGet, "/api/v1/agents/"+canvasID, nil)
	var detail struct {
		DSL struct {
			TokenBudget      int `json:"token_budget"`
			WidgetAuthConfig struct {
				StrictOriginCheck bool `json:"strict_origin_check"`
			} `json:"widget_auth_config"`
		} `json:"dsl"`
	}
	if err := json.Unmarshal(detailResp.Data, &detail); err != nil {
		t.Fatalf("unmarshal agent detail: %v", err)
	}
	if detail.DSL.TokenBudget != 32000 || !detail.DSL.WidgetAuthConfig.StrictOriginCheck {
		t.Fatalf("agent DSL parity mismatch: token_budget=%d strict_origin_check=%v", detail.DSL.TokenBudget, detail.DSL.WidgetAuthConfig.StrictOriginCheck)
	}

	pubResp := env.doJSON(http.MethodPost, "/api/v1/agents/"+canvasID+"/publish", map[string]any{
		"title": "clt_w4_v1",
		"dsl":   dsl,
	})
	var v1Row struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(pubResp.Data, &v1Row); err != nil || v1Row.ID == "" {
		t.Fatalf("publish version unmarshal failed (%v): %s", err, string(pubResp.Data))
	}
	_ = env.doJSON(http.MethodGet, "/api/v1/agents/"+canvasID+"/versions", nil)
	_ = env.doJSON(http.MethodPost, "/api/v1/agents/"+canvasID+"/versions/"+v1Row.ID+"/rollback-live", nil)
}
