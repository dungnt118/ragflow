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
	"os"
	"testing"
)

func TestLoadWikiPresetByID_AndSOPQLTN(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err = os.Chdir("../.."); err != nil {
		t.Fatalf("chdir to repo root: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWd) })

	svc := NewCompilationTemplateService()
	presets, err := svc.LoadWikiPresets()
	if err != nil {
		t.Fatalf("LoadWikiPresets: %v", err)
	}
	foundSOP := false
	for i, p := range presets {
		if i > 0 && presets[i-1].ID > p.ID {
			t.Fatalf("LoadWikiPresets not sorted: %q > %q", presets[i-1].ID, p.ID)
		}
		if p.ID == "sop_qltn" {
			foundSOP = true
		}
	}
	if !foundSOP {
		t.Fatal("expected sop_qltn preset in LoadWikiPresets()")
	}

	sop, err := LoadWikiPresetByID("sop_qltn")
	if err != nil {
		t.Fatalf("LoadWikiPresetByID(sop_qltn): %v", err)
	}
	if sop.Topic != "sop_qltn" || sop.Instruction == "" || sop.Example == "" {
		t.Fatalf("unexpected sop_qltn preset: %+v", sop)
	}

	if _, err := LoadWikiPresetByID("../wiki"); err == nil {
		t.Fatal("expected traversal preset id to fail")
	}
	if _, err := LoadWikiPresetByID("does_not_exist"); err == nil {
		t.Fatal("expected missing preset id to fail")
	}

	wikiBuiltin, err := LoadBuiltinTemplateByID("wiki")
	if err != nil {
		t.Fatalf("LoadBuiltinTemplateByID(wiki): %v", err)
	}
	if wikiBuiltin.Kind != "wiki" || wikiBuiltin.Config == nil {
		t.Fatalf("unexpected builtin wiki template: %+v", wikiBuiltin)
	}
}
