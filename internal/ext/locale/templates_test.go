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

package locale

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"ragflow/internal/entity"
)

func readTemplates(t *testing.T, pattern string) map[string]map[string]any {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) == 0 {
		t.Fatalf("no templates match %s: %v", pattern, err)
	}
	out := map[string]map[string]any{}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		out[filepath.Base(file)] = data
	}
	return out
}

func TestAgentOverlayMatchesShippedTemplates(t *testing.T) {
	ids := map[string]bool{}
	for _, data := range readTemplates(t, "../../agent/templates/*.json") {
		ids[fmt.Sprint(data["id"])] = true
	}
	for id, text := range agentTexts {
		if !ids[id] {
			t.Errorf("overlay for unknown agent template %q", id)
		}
		if text.Title["vi"] == "" || text.Description["vi"] == "" {
			t.Errorf("agent template %q has no complete Vietnamese text", id)
		}
	}
}

func TestPipelineOverlayMatchesShippedTemplates(t *testing.T) {
	shipped := readTemplates(t, "../../ingestion/pipeline/template/*.json")
	for filename := range pipelineTexts {
		if shipped[filename] == nil {
			t.Errorf("overlay for unknown pipeline template %q", filename)
		}
	}
	for filename := range shipped {
		titles, descriptions := PipelineTexts(filename)
		if titles["vi"] == "" || descriptions["vi"] == "" {
			t.Errorf("pipeline template %q has no complete Vietnamese text", filename)
		}
	}
}

func TestApplyAgentTemplatesKeepsOtherLanguagesAndUnknownIDs(t *testing.T) {
	known := &entity.CanvasTemplate{ID: "11", Title: entity.JSONMap{"en": "upstream", "zh": "kept"}}
	unknown := &entity.CanvasTemplate{ID: "no-such-template", Title: entity.JSONMap{"en": "same"}}
	ApplyAgentTemplates([]*entity.CanvasTemplate{known, nil, unknown})
	if known.Title["zh"] != "kept" || known.Title["vi"] == nil || known.Description["vi"] == nil {
		t.Fatalf("overlay result = %#v / %#v", known.Title, known.Description)
	}
	if len(unknown.Title) != 1 || unknown.Description != nil {
		t.Fatalf("unknown template changed: %#v", unknown)
	}
}
