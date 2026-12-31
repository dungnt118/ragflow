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

package pipeline

import (
	"maps"
	"strings"

	"ragflow/internal/ext/locale"
)

// applyLocalizedTexts overlays the fork's localized texts on the shipped
// templates. Registries built from a caller-supplied directory are not touched.
func applyLocalizedTexts(r *Registry) {
	if r == nil {
		return
	}
	for _, tpl := range r.templates {
		localizeMeta(&tpl.BuiltinPipelineMeta)
	}
	for _, meta := range r.list {
		localizeMeta(meta)
	}
}

func localizeMeta(meta *BuiltinPipelineMeta) {
	titles, descriptions := locale.PipelineTexts(meta.Filename)
	meta.Titles = mergeTexts(meta.Titles, titles)
	meta.Descriptions = mergeTexts(meta.Descriptions, descriptions)
	if title := titles["en"]; title != "" {
		meta.Title = title
	}
	if description := descriptions["en"]; description != "" {
		meta.Description = description
	}
}

func mergeTexts(base, texts map[string]string) map[string]string {
	if len(texts) == 0 {
		return base
	}
	out := make(map[string]string, len(base)+len(texts))
	maps.Copy(out, base)
	maps.Copy(out, texts)
	return out
}

func cloneBuiltinPipelineMeta(m BuiltinPipelineMeta) BuiltinPipelineMeta {
	if len(m.Titles) > 0 {
		titles := make(map[string]string, len(m.Titles))
		for k, v := range m.Titles {
			titles[k] = v
		}
		m.Titles = titles
	}
	if len(m.Descriptions) > 0 {
		descs := make(map[string]string, len(m.Descriptions))
		for k, v := range m.Descriptions {
			descs[k] = v
		}
		m.Descriptions = descs
	}
	return m
}

func localizedTextMap(v any) map[string]string {
	rawMap, ok := v.(map[string]any)
	if !ok || len(rawMap) == 0 {
		return nil
	}
	out := make(map[string]string, len(rawMap))
	for k, raw := range rawMap {
		if s, ok := raw.(string); ok && strings.TrimSpace(s) != "" {
			out[strings.TrimSpace(k)] = strings.TrimSpace(s)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
