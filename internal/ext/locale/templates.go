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

// Package locale overlays fork-owned localized texts on upstream's built-in
// agent and ingestion templates, so the upstream template JSON stays untouched.
package locale

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"

	"ragflow/internal/entity"
)

// templateText holds the texts that replace or extend a template's own ones,
// keyed by language code.
type templateText struct {
	Title       map[string]string `json:"title"`
	Description map[string]string `json:"description"`
}

//go:embed agent_templates.json
var agentTemplatesJSON []byte

//go:embed pipeline_templates.json
var pipelineTemplatesJSON []byte

var (
	agentTexts    = mustLoad("agent_templates.json", agentTemplatesJSON)
	pipelineTexts = mustLoad("pipeline_templates.json", pipelineTemplatesJSON)
)

func mustLoad(name string, raw []byte) map[string]templateText {
	out := map[string]templateText{}
	if err := json.Unmarshal(raw, &out); err != nil {
		panic(fmt.Sprintf("locale: invalid embedded %s: %v", name, err))
	}
	return out
}

// ApplyAgentTemplates overlays localized texts on the listed agent templates,
// matched by template ID. Templates without an overlay are left as they are.
func ApplyAgentTemplates(templates []*entity.CanvasTemplate) []*entity.CanvasTemplate {
	for _, template := range templates {
		if template == nil {
			continue
		}
		if text, ok := agentTexts[template.ID]; ok {
			template.Title = overlay(template.Title, text.Title)
			template.Description = overlay(template.Description, text.Description)
		}
	}
	return templates
}

// PipelineTexts returns the localized titles and descriptions of a built-in
// pipeline template, matched by its asset filename.
func PipelineTexts(filename string) (titles, descriptions map[string]string) {
	text := pipelineTexts[filename]
	return text.Title, text.Description
}

func overlay[M ~map[string]any](base M, texts map[string]string) M {
	if len(texts) == 0 {
		return base
	}
	out := maps.Clone(base)
	if out == nil {
		out = M{}
	}
	for language, text := range texts {
		out[language] = text
	}
	return out
}
