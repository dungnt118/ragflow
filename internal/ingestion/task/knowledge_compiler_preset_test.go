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

package task

import (
	"context"
	"os"
	"strings"
	"testing"

	"ragflow/internal/entity"

	"gorm.io/gorm"
)

func chdirRepoRootForTemplateTests(t *testing.T) {
	t.Helper()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err = os.Chdir("../../.."); err != nil {
		t.Fatalf("chdir to repo root: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWd) })
}

func TestKnowledgeCompilerTemplateResolver_DirectWikiPreset(t *testing.T) {
	chdirRepoRootForTemplateTests(t)

	dbLookupCalled := false
	resolver := resolveKnowledgeCompilerTemplateWithLoader(func(context.Context, *gorm.DB, string, string) (*entity.CompilationTemplate, error) {
		dbLookupCalled = true
		return nil, gorm.ErrRecordNotFound
	})

	for _, tc := range []struct {
		selector  string
		wantTopic string
	}{
		{"wiki_preset:sop_qltn", "sop_qltn"},
		{"builtin:wiki:engineering", "engineering"},
	} {
		info, err := resolver(t.Context(), nil, "tenant-1", tc.selector)
		if err != nil {
			t.Fatalf("resolver(%q): %v", tc.selector, err)
		}
		if dbLookupCalled {
			t.Fatalf("resolver(%q) should not call DB lookup", tc.selector)
		}
		if info.Kind != "wiki" {
			t.Errorf("resolver(%q) kind = %q, want wiki", tc.selector, info.Kind)
		}
		if gotTopic, _ := info.Config["topic"].(string); gotTopic != tc.wantTopic {
			t.Errorf("resolver(%q) topic = %q, want %q", tc.selector, gotTopic, tc.wantTopic)
		}
		if example, _ := info.Config["example"].(string); strings.TrimSpace(example) == "" || strings.TrimSpace(example) == wikiDefaultPlaceholderExample {
			t.Errorf("resolver(%q) example was not populated from preset: %q", tc.selector, example)
		}
		if _, hasEntity := info.Config["entity"]; !hasEntity {
			t.Errorf("resolver(%q) lost base wiki.yaml entity schema", tc.selector)
		}
	}

	if _, err := resolver(t.Context(), nil, "tenant-1", "wiki_preset:does_not_exist"); err == nil {
		t.Fatal("expected error for missing wiki preset")
	}
}

func TestKnowledgeCompilerTemplateResolver_DBTemplateWithWikiPreset(t *testing.T) {
	chdirRepoRootForTemplateTests(t)

	resolver := resolveKnowledgeCompilerTemplateWithLoader(func(_ context.Context, _ *gorm.DB, _, templateID string) (*entity.CompilationTemplate, error) {
		return &entity.CompilationTemplate{
			ID:   templateID,
			Kind: "wiki",
			Config: entity.JSONMap{
				"kind":        "wiki",
				"wiki_preset": "sop_qltn",
				"example":     wikiDefaultPlaceholderExample,
			},
		}, nil
	})

	info, err := resolver(t.Context(), nil, "tenant-1", "db-tpl-1")
	if err != nil {
		t.Fatalf("resolver(db-tpl-1): %v", err)
	}
	if info.ID != "db-tpl-1" || info.Kind != "wiki" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if topic, _ := info.Config["topic"].(string); topic != "sop_qltn" {
		t.Fatalf("topic = %q, want sop_qltn", topic)
	}
	if example, _ := info.Config["example"].(string); !strings.Contains(example, "SLA") {
		t.Fatalf("expected sop_qltn example in merged config, got %q", example)
	}
}
