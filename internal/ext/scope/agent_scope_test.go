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

package scope

import (
	"context"
	"reflect"
	"testing"

	"ragflow/internal/common"
)

type customJSONMap map[string]any

func TestSL01_ServerLockedDocIDsCannotBeOverriddenByUserInput(t *testing.T) {
	dsl := map[string]any{
		"locked_doc_ids": []any{"doc-a"},
	}
	root := map[string]any{"canvas_id": "canvas-1"}
	PopulateRootScopeFromDSL(root, dsl)

	userInput := map[string]any{
		"query":          "hello",
		"locked_doc_ids": []any{"doc-evil"},
	}
	ctx := ResolveAgentEnforcedDocScope(context.Background(), root, dsl, userInput, nil)
	got, ok := common.EnforcedDocScopeFromContext(ctx)
	if !ok {
		t.Fatal("expected enforced doc scope to be set")
	}
	want := []string{"doc-a"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("enforced scope = %#v, want %#v", got, want)
	}
}

func TestSL01_GlobalsScopeLoadedAndMutationSafe(t *testing.T) {
	dsl := map[string]any{
		"globals": customJSONMap{
			"locked_doc_ids":        []any{"doc-global-1", " doc-global-2 "},
			"strict_metadata_scope": true,
		},
	}
	root := map[string]any{
		RootKeyServerLockedDocIDs: []string{"forged-doc"},
	}
	PopulateRootScopeFromDSL(root, dsl)

	// Mutate original DSL slice after PopulateRootScopeFromDSL to verify defensive copy.
	dsl["globals"].(customJSONMap)["locked_doc_ids"].([]any)[0] = "mutated-evil"

	ctx := ResolveAgentEnforcedDocScope(context.Background(), root, nil, map[string]any{
		"locked_doc_ids": []any{"doc-evil"},
	}, nil)
	got, ok := common.EnforcedDocScopeFromContext(ctx)
	if !ok {
		t.Fatal("expected enforced doc scope from globals")
	}
	want := []string{"doc-global-1", "doc-global-2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("enforced scope = %#v, want %#v", got, want)
	}
}

func TestSL03_CaseWhitespaceNestedFilterAndEmbedWebVariantsIgnored(t *testing.T) {
	serverFilter := map[string]any{
		"method":      "manual",
		"logic":       "and",
		"dataset_ids": []any{"kb-server"},
		"manual": []any{
			map[string]any{"key": "tenant", "op": "is", "value": "t1"},
		},
	}

	maliciousInputs := []struct {
		name  string
		input any
	}{
		{
			name:  "uppercase key",
			input: map[string]any{"LOCKED_DOC_IDS": []any{"doc-evil"}},
		},
		{
			name:  "trailing whitespace key",
			input: map[string]any{"locked_doc_ids ": []any{"doc-evil"}},
		},
		{
			name: "nested inputs map",
			input: map[string]any{
				"inputs": map[string]any{"locked_doc_ids": []any{"doc-evil"}},
			},
		},
		{
			name: "forged server root key in userInput",
			input: map[string]any{
				RootKeyServerLockedDocIDs: []any{"doc-evil"},
			},
		},
		{
			name: "filter logic or override",
			input: map[string]any{
				"locked_meta_data_filter": map[string]any{
					"method": "manual",
					"logic":  "or",
					"manual": []any{map[string]any{"key": "x", "op": "not empty", "value": ""}},
				},
			},
		},
		{
			name: "filter method disabled override",
			input: map[string]any{
				"locked_meta_data_filter": map[string]any{"method": "disabled"},
				"strict_metadata_scope":   false,
			},
		},
	}

	t.Run("server lock present", func(t *testing.T) {
		dsl := map[string]any{"locked_meta_data_filter": serverFilter}
		root := map[string]any{}
		PopulateRootScopeFromDSL(root, dsl)

		for _, tc := range maliciousInputs {
			t.Run(tc.name, func(t *testing.T) {
				evalCalls := 0
				ctx := ResolveAgentEnforcedDocScope(context.Background(), root, dsl, tc.input, func(_ context.Context, filter map[string]any, kbIDs []string) []string {
					evalCalls++
					if filter["logic"] != "and" || filter["method"] != "manual" {
						t.Fatalf("client filter leaked into evalMeta: %#v", filter)
					}
					if !reflect.DeepEqual(kbIDs, []string{"kb-server"}) {
						t.Fatalf("kbIDs = %#v, want [kb-server]", kbIDs)
					}
					return []string{"doc-allowed"}
				})
				if evalCalls != 1 {
					t.Fatalf("evalCalls = %d, want 1", evalCalls)
				}
				got, ok := common.EnforcedDocScopeFromContext(ctx)
				if !ok || !reflect.DeepEqual(got, []string{"doc-allowed"}) {
					t.Fatalf("scope = (%#v, %v), want ([doc-allowed], true)", got, ok)
				}
			})
		}
	})

	t.Run("strict_metadata_scope without server docs ignores client input", func(t *testing.T) {
		dsl := map[string]any{"strict_metadata_scope": true}
		root := map[string]any{}
		PopulateRootScopeFromDSL(root, dsl)

		for _, tc := range maliciousInputs {
			t.Run(tc.name, func(t *testing.T) {
				ctx := ResolveAgentEnforcedDocScope(context.Background(), root, dsl, tc.input, nil)
				got, ok := common.EnforcedDocScopeFromContext(ctx)
				if !ok || len(got) != 0 {
					t.Fatalf("strict scope = (%#v, %v), want ([], true)", got, ok)
				}
			})
		}
	})

	t.Run("public embed_web ignores client input even without server lock", func(t *testing.T) {
		dsl := map[string]any{}
		root := map[string]any{}
		PopulateRootScopeFromDSL(root, dsl)

		embedCtx := WithEmbedWeb(context.Background(), true)
		// Verify WithEmbedWeb(ctx, false) never downgrades an embed_web context.
		embedCtx = WithEmbedWeb(embedCtx, false)
		if !IsEmbedWeb(embedCtx) {
			t.Fatal("expected embed_web context flag to stay true")
		}

		for _, tc := range maliciousInputs {
			t.Run(tc.name, func(t *testing.T) {
				evalCalled := false
				ctx := ResolveAgentEnforcedDocScope(embedCtx, root, dsl, tc.input, func(context.Context, map[string]any, []string) []string {
					evalCalled = true
					return []string{"doc-evil"}
				})
				if evalCalled {
					t.Fatal("evalMeta must not be called for client filter on embed_web")
				}
				if got, ok := common.EnforcedDocScopeFromContext(ctx); ok || got != nil {
					t.Fatalf("embed_web unlocked scope = (%#v, %v), want (nil, false)", got, ok)
				}
			})
		}
		// Direct locked_doc_ids on embed_web must also be ignored.
		ctx := ResolveAgentEnforcedDocScope(embedCtx, root, dsl, map[string]any{"locked_doc_ids": []any{"doc-evil"}}, nil)
		if got, ok := common.EnforcedDocScopeFromContext(ctx); ok || got != nil {
			t.Fatalf("embed_web direct locked_doc_ids = (%#v, %v), want (nil, false)", got, ok)
		}
	})
}

func TestSL04_EmptyOrNullClientPayloadCannotClearServerLock(t *testing.T) {
	dsl := map[string]any{
		"locked_doc_ids": []any{"doc-a", "doc-b"},
	}
	root := map[string]any{}
	PopulateRootScopeFromDSL(root, dsl)

	attempts := []map[string]any{
		{"locked_doc_ids": []any{}},
		{"locked_doc_ids": []string{}},
		{"locked_doc_ids": nil},
		{"locked_meta_data_filter": map[string]any{}},
		{"locked_doc_ids": nil, "locked_meta_data_filter": map[string]any{}},
	}

	for i, input := range attempts {
		ctx := ResolveAgentEnforcedDocScope(context.Background(), root, dsl, input, nil)
		got, ok := common.EnforcedDocScopeFromContext(ctx)
		if !ok {
			t.Fatalf("attempt %d: server lock cleared to unrestricted", i)
		}
		want := []string{"doc-a", "doc-b"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("attempt %d: scope = %#v, want %#v", i, got, want)
		}
	}
}

func TestSL05_StrictMetadataScopeFailsClosed(t *testing.T) {
	filter := map[string]any{
		"method": "manual",
		"logic":  "and",
		"manual": []any{map[string]any{"key": "dept", "op": "is", "value": "finance"}},
	}

	cases := []struct {
		name     string
		dsl      map[string]any
		evalMeta MetadataFilterEvaluator
	}{
		{
			name: "filter matches zero docs (empty slice)",
			dsl: map[string]any{
				"strict_metadata_scope":   true,
				"locked_meta_data_filter": map[string]any{"method": "manual", "dataset_ids": []any{"kb-1"}, "manual": filter["manual"]},
			},
			evalMeta: func(context.Context, map[string]any, []string) []string {
				return []string{}
			},
		},
		{
			name: "filter returns NoMatchDocIDSentinel",
			dsl: map[string]any{
				"strict_metadata_scope":   true,
				"locked_meta_data_filter": map[string]any{"method": "manual", "dataset_ids": []any{"kb-1"}, "manual": filter["manual"]},
			},
			evalMeta: func(context.Context, map[string]any, []string) []string {
				return []string{NoMatchDocIDSentinel}
			},
		},
		{
			name: "filter returns nil (e.g. disabled or unnarrowed)",
			dsl: map[string]any{
				"strict_metadata_scope":   true,
				"locked_meta_data_filter": map[string]any{"method": "disabled", "dataset_ids": []any{"kb-1"}},
			},
			evalMeta: func(context.Context, map[string]any, []string) []string {
				return nil
			},
		},
		{
			name: "missing dataset_ids and no component fallback",
			dsl: map[string]any{
				"strict_metadata_scope":   true,
				"locked_meta_data_filter": filter,
			},
			evalMeta: func(context.Context, map[string]any, []string) []string {
				t.Fatal("evalMeta should not run when no dataset_ids exist")
				return nil
			},
		},
		{
			name: "strict enabled with empty filter and no doc lock",
			dsl: map[string]any{
				"strict_metadata_scope":   "true",
				"locked_meta_data_filter": map[string]any{},
			},
			evalMeta: nil,
		},
		{
			name: "strict enabled with locked_doc_ids plus failing metadata filter fails closed",
			dsl: map[string]any{
				"strict_metadata_scope":   true,
				"locked_doc_ids":          []any{"doc-a"},
				"locked_meta_data_filter": filter,
			},
			evalMeta: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := map[string]any{}
			PopulateRootScopeFromDSL(root, tc.dsl)
			ctx := ResolveAgentEnforcedDocScope(context.Background(), root, tc.dsl, map[string]any{
				"locked_doc_ids": []any{"doc-evil"},
			}, tc.evalMeta)
			got, ok := common.EnforcedDocScopeFromContext(ctx)
			if !ok {
				t.Fatal("expected strict fail-closed scope (ok=true)")
			}
			if len(got) != 0 {
				t.Fatalf("expected 0 allowed docs, got %#v", got)
			}
		})
	}
}

func TestSL06_FallbackDatasetIDsCollectedFromCanvasComponents(t *testing.T) {
	dsl := map[string]any{
		"locked_meta_data_filter": map[string]any{
			"method": "manual",
			"logic":  "and",
			"manual": []any{map[string]any{"key": "site", "op": "is", "value": "hn"}},
		},
		"components": map[string]any{
			"Retrieval:1": map[string]any{
				"obj": map[string]any{
					"component_name": "Retrieval",
					"params": map[string]any{
						"dataset_ids": []any{"kb-canonical", "begin@dynamic_kb", " "},
						"kb_ids":      []any{"kb-stale-ignored"},
					},
				},
			},
			"Retrieval:2": map[string]any{
				"name": "Retrieval",
				"params": map[string]any{
					"kb_ids": []any{"kb-flat", "kb-canonical"},
				},
			},
			"Agent:1": map[string]any{
				"obj": map[string]any{
					"component_name": "Agent",
					"params": map[string]any{
						"tools": []any{
							map[string]any{
								"component_name": "Retrieval",
								"params": map[string]any{
									"kb_ids": []any{"kb-agent-tool"},
								},
							},
							map[string]any{
								"component_name": "Agent",
								"params": map[string]any{
									"tools": []any{
										map[string]any{
											"component_name": "Retrieval",
											"params": map[string]any{
												"dataset_ids": []any{"kb-nested-subagent"},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"Retrieval:empty-canonical": map[string]any{
				"obj": map[string]any{
					"component_name": "Retrieval",
					"params": map[string]any{
						"dataset_ids": []any{},
						"kb_ids":      []any{"kb-cleared-stale"},
					},
				},
			},
		},
	}

	root := map[string]any{}
	PopulateRootScopeFromDSL(root, dsl)

	var capturedKBs []string
	ctx := ResolveAgentEnforcedDocScope(context.Background(), root, dsl, nil, func(_ context.Context, _ map[string]any, kbIDs []string) []string {
		capturedKBs = append([]string(nil), kbIDs...)
		return []string{"doc-from-hn"}
	})

	wantKBs := []string{"kb-agent-tool", "kb-nested-subagent", "kb-canonical", "kb-flat"}
	if !reflect.DeepEqual(capturedKBs, wantKBs) {
		t.Fatalf("fallback kbIDs = %#v, want %#v", capturedKBs, wantKBs)
	}

	got, ok := common.EnforcedDocScopeFromContext(ctx)
	if !ok || !reflect.DeepEqual(got, []string{"doc-from-hn"}) {
		t.Fatalf("scope = (%#v, %v), want ([doc-from-hn], true)", got, ok)
	}
}

func TestResolveAgentEnforcedDocScope_IntersectAndInternalNarrowing(t *testing.T) {
	t.Run("server locked_doc_ids intersects server locked_meta_data_filter", func(t *testing.T) {
		dsl := map[string]any{
			"locked_doc_ids": []any{"doc-a", "doc-b"},
			"locked_meta_data_filter": map[string]any{
				"method":      "manual",
				"dataset_ids": []any{"kb-1"},
				"manual":      []any{map[string]any{"key": "k", "op": "is", "value": "v"}},
			},
		}
		ctx := ResolveAgentEnforcedDocScope(context.Background(), nil, dsl, nil, func(context.Context, map[string]any, []string) []string {
			return []string{"doc-b", "doc-c"}
		})
		got, ok := common.EnforcedDocScopeFromContext(ctx)
		if !ok || !reflect.DeepEqual(got, []string{"doc-b"}) {
			t.Fatalf("scope = (%#v, %v), want ([doc-b], true)", got, ok)
		}
	})

	t.Run("pre-existing outer scope is never widened", func(t *testing.T) {
		outer := common.WithEnforcedDocScope(context.Background(), []string{"doc-a"})
		dsl := map[string]any{"locked_doc_ids": []any{"doc-a", "doc-b"}}
		ctx := ResolveAgentEnforcedDocScope(outer, nil, dsl, nil, nil)
		got, ok := common.EnforcedDocScopeFromContext(ctx)
		if !ok || !reflect.DeepEqual(got, []string{"doc-a"}) {
			t.Fatalf("scope = (%#v, %v), want ([doc-a], true)", got, ok)
		}
	})

	t.Run("internal unlocked canvas allows caller narrowing", func(t *testing.T) {
		root := map[string]any{}
		PopulateRootScopeFromDSL(root, map[string]any{})
		ctx := ResolveAgentEnforcedDocScope(context.Background(), root, map[string]any{}, map[string]any{
			"locked_doc_ids": []any{"doc-internal"},
		}, nil)
		got, ok := common.EnforcedDocScopeFromContext(ctx)
		if !ok || !reflect.DeepEqual(got, []string{"doc-internal"}) {
			t.Fatalf("internal scope = (%#v, %v), want ([doc-internal], true)", got, ok)
		}
	})

	t.Run("root snapshot stays authoritative when runtime dsl globals are overwritten", func(t *testing.T) {
		authoritativeVersionDSL := map[string]any{
			"globals": map[string]any{
				"locked_doc_ids": []any{"doc-released-global"},
			},
		}
		mutatedRuntimeDSL := map[string]any{
			"globals": map[string]any{},
		}
		root := map[string]any{}
		PopulateRootScopeFromDSL(root, authoritativeVersionDSL)

		ctx := ResolveAgentEnforcedDocScope(context.Background(), root, mutatedRuntimeDSL, map[string]any{
			"locked_doc_ids": []any{"doc-evil"},
		}, nil)
		got, ok := common.EnforcedDocScopeFromContext(ctx)
		if !ok || !reflect.DeepEqual(got, []string{"doc-released-global"}) {
			t.Fatalf("released snapshot scope = (%#v, %v), want ([doc-released-global], true)", got, ok)
		}
	})

	t.Run("PopulateRootScopeFromDSL handles nil root and clears stale server keys on nil dsl", func(t *testing.T) {
		// Must not panic on nil root.
		PopulateRootScopeFromDSL(nil, map[string]any{"locked_doc_ids": []any{"doc-a"}})

		root := map[string]any{
			RootKeyServerLockedDocIDs:         []string{"stale-doc"},
			RootKeyServerLockedMetaDataFilter: map[string]any{"method": "manual"},
			RootKeyServerStrictMetadataScope:  true,
			RootKeyServerDSLDatasetIDs:        []string{"stale-kb"},
		}
		PopulateRootScopeFromDSL(root, nil)
		for _, k := range []string{
			RootKeyServerLockedDocIDs,
			RootKeyServerLockedMetaDataFilter,
			RootKeyServerStrictMetadataScope,
			RootKeyServerDSLDatasetIDs,
		} {
			if _, exists := root[k]; exists {
				t.Fatalf("expected stale key %q to be deleted on nil dsl", k)
			}
		}
		if loaded, _ := root[RootKeyServerScopeLoaded].(bool); !loaded {
			t.Fatal("expected RootKeyServerScopeLoaded to be true")
		}
	})

	t.Run("malformed locked_doc_ids or locked_meta_data_filter fails closed to empty slice", func(t *testing.T) {
		cases := []struct {
			name string
			dsl  map[string]any
		}{
			{
				name: "non-slice locked_doc_ids",
				dsl:  map[string]any{"locked_doc_ids": "doc-single-invalid"},
			},
			{
				name: "numeric locked_doc_ids",
				dsl:  map[string]any{"locked_doc_ids": 42},
			},
			{
				name: "explicit empty locked_doc_ids",
				dsl:  map[string]any{"locked_doc_ids": []any{}},
			},
			{
				name: "blank-only locked_doc_ids",
				dsl:  map[string]any{"locked_doc_ids": []any{" ", ""}},
			},
			{
				name: "non-map locked_meta_data_filter",
				dsl:  map[string]any{"locked_meta_data_filter": "corrupt-filter"},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				root := map[string]any{}
				PopulateRootScopeFromDSL(root, tc.dsl)
				ctx := ResolveAgentEnforcedDocScope(context.Background(), root, tc.dsl, map[string]any{
					"locked_doc_ids": []any{"doc-evil"},
				}, nil)
				got, ok := common.EnforcedDocScopeFromContext(ctx)
				if !ok || len(got) != 0 {
					t.Fatalf("%s: scope = (%#v, %v), want ([], true)", tc.name, got, ok)
				}
			})
		}
	})

	t.Run("typed []map[string]any tools, numeric strict flag, and typed-nil JSONMap handled safely", func(t *testing.T) {
		var nilMap customJSONMap
		dsl := map[string]any{
			"strict_metadata_scope":   float64(1),
			"locked_meta_data_filter": nilMap,
			"components": map[string]any{
				"Agent:typed": map[string]any{
					"obj": map[string]any{
						"component_name": "Agent",
						"params": map[string]any{
							"tools": []map[string]any{
								{
									"component_name": "Retrieval",
									"params": map[string]any{
										"dataset_ids": []string{"kb-typed-tool"},
									},
								},
							},
						},
					},
				},
			},
		}
		if got := CollectDSLDatasetIDs(dsl); !reflect.DeepEqual(got, []string{"kb-typed-tool"}) {
			t.Fatalf("CollectDSLDatasetIDs typed tools = %#v, want [kb-typed-tool]", got)
		}
		root := map[string]any{}
		PopulateRootScopeFromDSL(root, dsl)
		ctx := ResolveAgentEnforcedDocScope(context.Background(), root, dsl, map[string]any{
			"locked_doc_ids": []any{"doc-evil"},
		}, nil)
		got, ok := common.EnforcedDocScopeFromContext(ctx)
		if !ok || len(got) != 0 {
			t.Fatalf("numeric strict_metadata_scope=1 with typed-nil filter = (%#v, %v), want ([], true)", got, ok)
		}

		// On a non-strict unlocked canvas, typed-nil JSONMap must behave like untyped nil (unset), not corrupt filter.
		nonStrictDSL := map[string]any{"locked_meta_data_filter": nilMap}
		nonStrictRoot := map[string]any{}
		PopulateRootScopeFromDSL(nonStrictRoot, nonStrictDSL)
		openCtx := ResolveAgentEnforcedDocScope(context.Background(), nonStrictRoot, nonStrictDSL, nil, nil)
		if got, ok := common.EnforcedDocScopeFromContext(openCtx); ok || got != nil {
			t.Fatalf("typed-nil filter on non-strict canvas = (%#v, %v), want (nil, false)", got, ok)
		}
	})
}
