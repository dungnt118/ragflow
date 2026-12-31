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

package mcp

import (
	"regexp"
	"strings"
	"testing"
)

var validVisibleToolNameRE = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]*$`)

func TestSanitizeVisibleToolName(t *testing.T) {
	cases := []struct {
		name      string
		rawName   string
		index     int
		wantExact string
	}{
		{"simple backward compat route", "route", 0, "route_0"},
		{"simple backward compat search", "search", 1, "search_1"},
		{"dotted QLTN tool", "mcp.guide.overview", 0, "mcp_guide_overview_0"},
		{"dotted QLTN tool with index", "core.content.aggregate", 12, "core_content_aggregate_12"},
		{"special chars slash colon space unicode", "ns/tool:name v2.é", 3, "ns_tool_name_v2___3"},
		{"leading digit", "123.tool", 4, "_123_tool_4"},
		{"leading hyphen", "-tool.name", 5, "_-tool_name_5"},
		{"empty fallback", "   ", 6, "mcp_tool_6"},
		{"keep hyphen and underscore", "my-mcp_tool-v1", 7, "my-mcp_tool-v1_7"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SanitizeVisibleToolName(tc.rawName, tc.index)
			if got != tc.wantExact {
				t.Fatalf("SanitizeVisibleToolName(%q, %d) = %q, want %q", tc.rawName, tc.index, got, tc.wantExact)
			}
			if len(got) > maxVisibleToolNameLen {
				t.Fatalf("len(%q) = %d > %d", got, len(got), maxVisibleToolNameLen)
			}
			if !validVisibleToolNameRE.MatchString(got) {
				t.Fatalf("name %q does not match %s", got, validVisibleToolNameRE.String())
			}
		})
	}

	t.Run("long dotted name truncated to 64 preserving unique suffix", func(t *testing.T) {
		longName := "qltn.enterprise.operations.super.long.module.name." + strings.Repeat("segment.", 10) + "action"
		got17 := SanitizeVisibleToolName(longName, 17)
		got18 := SanitizeVisibleToolName(longName, 18)
		if len(got17) != maxVisibleToolNameLen {
			t.Fatalf("len(%q) = %d, want %d", got17, len(got17), maxVisibleToolNameLen)
		}
		if !strings.HasSuffix(got17, "_17") {
			t.Fatalf("got %q, want suffix _17", got17)
		}
		if !strings.HasSuffix(got18, "_18") {
			t.Fatalf("got %q, want suffix _18", got18)
		}
		if got17 == got18 {
			t.Fatalf("truncated names collided: %q", got17)
		}
		if !validVisibleToolNameRE.MatchString(got17) || !validVisibleToolNameRE.MatchString(got18) {
			t.Fatalf("truncated names invalid: %q / %q", got17, got18)
		}
	})
}

func TestResolveFallbackServerTools(t *testing.T) {
	t.Run("nil or empty variables", func(t *testing.T) {
		if got := ResolveFallbackServerTools(nil); got != nil {
			t.Fatalf("expected nil, got %+v", got)
		}
		if got := ResolveFallbackServerTools(map[string]any{}); got != nil {
			t.Fatalf("expected nil, got %+v", got)
		}
		if got := ResolveFallbackServerTools(map[string]any{"tools": map[string]any{}}); got != nil {
			t.Fatalf("expected nil for empty map, got %+v", got)
		}
	})

	t.Run("object map shape matching mcp_server.variables.tools", func(t *testing.T) {
		vars := map[string]any{
			"tools": map[string]any{
				"mcp.guide.overview": map[string]any{
					"description": "Overview tool",
					"inputSchema": map[string]any{"type": "object"},
				},
				"core.schema.list": map[string]any{
					"name":        "core.schema.list",
					"description": "List schemas",
				},
				"   ": map[string]any{"description": "ignored blank key"},
			},
		}
		got := ResolveFallbackServerTools(vars)
		if len(got) != 2 {
			t.Fatalf("len = %d, want 2 (%+v)", len(got), got)
		}
		if got["mcp.guide.overview"].Name != "mcp.guide.overview" {
			t.Fatalf("missing backfilled Name on mcp.guide.overview: %+v", got["mcp.guide.overview"])
		}
		if got["core.schema.list"].Description != "List schemas" {
			t.Fatalf("unexpected core.schema.list: %+v", got["core.schema.list"])
		}
	})

	t.Run("array slice shape", func(t *testing.T) {
		vars := map[string]any{
			"tools": []any{
				map[string]any{"name": "mcp.guide.overview", "description": "Overview"},
				map[string]any{"name": "  ", "description": "Ignored"},
				map[string]any{"name": "core.content.count", "description": "Count"},
			},
		}
		got := ResolveFallbackServerTools(vars)
		if len(got) != 2 {
			t.Fatalf("len = %d, want 2 (%+v)", len(got), got)
		}
		if got["core.content.count"].Name != "core.content.count" {
			t.Fatalf("unexpected core.content.count: %+v", got["core.content.count"])
		}
	})
}
