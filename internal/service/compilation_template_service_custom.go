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

package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ragflow/internal/utility"

	"gopkg.in/yaml.v3"
)

func wikiPresetsDir() string {
	return filepath.Join(utility.GetProjectBaseDirectory(), "internal", "ingestion", "knowledge_compile", "templates", "wiki")
}

func parseWikiPresetFile(id, path string) (*WikiPreset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc map[string]interface{}
	if yerr := yaml.Unmarshal(data, &doc); yerr != nil {
		return nil, yerr
	}
	if doc == nil {
		return nil, fmt.Errorf("wiki preset %q is empty", id)
	}
	return &WikiPreset{
		ID:          id,
		Topic:       strings.TrimSpace(yamlStr(doc["topic"])),
		Instruction: yamlStr(doc["instruction"]),
		Example:     yamlStr(doc["example"]),
	}, nil
}

// LoadWikiPresetByID loads a single wiki page-structure preset YAML by ID.
func LoadWikiPresetByID(presetID string) (*WikiPreset, error) {
	id := strings.TrimSpace(presetID)
	if id == "" || strings.ContainsAny(id, "/\\") || strings.Contains(id, "..") || filepath.Base(id) != id {
		return nil, fmt.Errorf("invalid wiki preset id %q", presetID)
	}
	dir := wikiPresetsDir()
	for _, ext := range []string{".yaml", ".yml"} {
		candidate := filepath.Join(dir, id+ext)
		if _, err := os.Stat(candidate); err == nil {
			return parseWikiPresetFile(id, candidate)
		}
	}
	return nil, fmt.Errorf("wiki preset %q not found in %s", id, dir)
}

// LoadBuiltinTemplateByID loads one built-in template definition by ID from the
// templates directory without requiring a tenant context or LLM default fill.
func LoadBuiltinTemplateByID(id string) (*BuiltinTemplate, error) {
	target := strings.TrimSpace(id)
	if target == "" {
		return nil, errors.New("builtin template id is required")
	}
	templates, err := loadBuiltinTemplates()
	if err != nil {
		return nil, err
	}
	for _, tmpl := range templates {
		if tmpl != nil && strings.EqualFold(tmpl.ID, target) {
			return tmpl, nil
		}
	}
	return nil, fmt.Errorf("builtin template %q not found", target)
}
