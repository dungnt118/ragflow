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
	"slices"
	"strings"

	"ragflow/internal/common"
)

const (
	// RootKeyServerScopeLoaded marks that PopulateRootScopeFromDSL initialized
	// the authoritative server-side scope snapshot on root.
	RootKeyServerScopeLoaded = "__server_scope_loaded__"
	// RootKeyServerLockedDocIDs stores server-side locked_doc_ids from Canvas DSL.
	RootKeyServerLockedDocIDs = "__server_locked_doc_ids__"
	// RootKeyServerLockedMetaDataFilter stores server-side locked_meta_data_filter from Canvas DSL.
	RootKeyServerLockedMetaDataFilter = "__server_locked_meta_data_filter__"
	// RootKeyServerStrictMetadataScope stores server-side strict_metadata_scope from Canvas DSL.
	RootKeyServerStrictMetadataScope = "__server_strict_metadata_scope__"
	// RootKeyServerDSLDatasetIDs stores fallback dataset/KB IDs collected from DSL components.
	RootKeyServerDSLDatasetIDs = "__server_dsl_dataset_ids__"
	// RootKeyEmbedWeb optionally marks root as originating from public embed_web.
	RootKeyEmbedWeb = "__server_embed_web__"

	// NoMatchDocIDSentinel mirrors service.NoMatchDocIDSentinel so metadata
	// filter evaluators returning the sentinel fail closed to an empty scope.
	NoMatchDocIDSentinel = "-999"

	keyLockedDocIDs         = "locked_doc_ids"
	keyLockedMetaDataFilter = "locked_meta_data_filter"
	keyStrictMetadataScope  = "strict_metadata_scope"
	maxComponentWalkDepth   = 16
)

// MetadataFilterEvaluator resolves a metadata filter configuration against
// target knowledge-base IDs into an allowed document ID slice.
// Returning nil means the filter did not narrow; returning []string{} or
// []string{NoMatchDocIDSentinel} means zero documents matched.
type MetadataFilterEvaluator func(ctx context.Context, filter map[string]any, kbIDs []string) []string

type embedWebContextKey struct{}

// WithEmbedWeb marks ctx as originating from a public embed_web endpoint when
// enabled is true. Passing enabled=false preserves any existing flag so a
// public embed_web context can never be downgraded to trusted.
func WithEmbedWeb(ctx context.Context, enabled bool) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if !enabled {
		return ctx
	}
	return context.WithValue(ctx, embedWebContextKey{}, true)
}

// IsEmbedWeb reports whether ctx originated from a public embed_web endpoint.
func IsEmbedWeb(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(embedWebContextKey{}).(bool)
	return v
}

// PopulateRootScopeFromDSL loads server-authoritative scope lock keys and
// fallback component dataset IDs from dsl (checking top-level dsl and
// dsl["globals"]) into reserved root keys. Any pre-existing reserved server
// scope keys on root are cleared first so stale or forged keys cannot persist.
func PopulateRootScopeFromDSL(root map[string]any, dsl map[string]any) {
	if root == nil {
		return
	}
	delete(root, RootKeyServerScopeLoaded)
	delete(root, RootKeyServerLockedDocIDs)
	delete(root, RootKeyServerLockedMetaDataFilter)
	delete(root, RootKeyServerStrictMetadataScope)
	delete(root, RootKeyServerDSLDatasetIDs)

	root[RootKeyServerScopeLoaded] = true
	if len(dsl) == 0 {
		return
	}

	if rawDocIDs, ok := extractServerDocIDs(dsl); ok {
		root[RootKeyServerLockedDocIDs] = cloneAnyValue(rawDocIDs)
	}
	if rawFilter, ok := extractServerMetaDataFilter(dsl); ok {
		root[RootKeyServerLockedMetaDataFilter] = cloneAnyValue(rawFilter)
	}
	if strict, ok := extractServerStrictScope(dsl); ok && strict {
		root[RootKeyServerStrictMetadataScope] = true
	}
	if kbIDs := CollectDSLDatasetIDs(dsl); len(kbIDs) > 0 {
		root[RootKeyServerDSLDatasetIDs] = kbIDs
	}
}

// CollectDSLDatasetIDs gathers deterministic, deduplicated literal dataset/KB
// IDs from dsl["components"] (both nested obj.params and flat params, including
// recursive Agent params.tools entries). Within a single node or tool, an
// explicit non-nil dataset_ids field takes precedence over stale kb_ids.
func CollectDSLDatasetIDs(dsl map[string]any) []string {
	components, ok := asStringMap(dsl["components"])
	if !ok || len(components) == 0 {
		return nil
	}

	compKeys := make([]string, 0, len(components))
	for k := range components {
		compKeys = append(compKeys, k)
	}
	slices.Sort(compKeys)

	seen := make(map[string]struct{})
	out := make([]string, 0)
	addIDs := func(ids []string) {
		for _, id := range ids {
			if _, exists := seen[id]; exists {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}

	var walkParams func(params map[string]any, depth int)
	walkParams = func(params map[string]any, depth int) {
		if len(params) == 0 || depth > maxComponentWalkDepth {
			return
		}
		if rawDS, hasDS := params["dataset_ids"]; hasDS && rawDS != nil {
			addIDs(extractLiteralDatasetIDs(rawDS))
		} else if rawKB, hasKB := params["kb_ids"]; hasKB && rawKB != nil {
			addIDs(extractLiteralDatasetIDs(rawKB))
		}
		walkToolMap := func(toolMap map[string]any) {
			if toolParams, hasParams := asStringMap(toolMap["params"]); hasParams {
				walkParams(toolParams, depth+1)
			} else {
				walkParams(toolMap, depth+1)
			}
		}
		switch tools := params["tools"].(type) {
		case []any:
			for _, item := range tools {
				if toolMap, isMap := asStringMap(item); isMap {
					walkToolMap(toolMap)
				}
			}
		case []map[string]any:
			for _, toolMap := range tools {
				walkToolMap(toolMap)
			}
		}
	}

	for _, key := range compKeys {
		comp, isMap := asStringMap(components[key])
		if !isMap {
			continue
		}
		if obj, hasObj := asStringMap(comp["obj"]); hasObj {
			if params, hasParams := asStringMap(obj["params"]); hasParams {
				walkParams(params, 0)
				continue
			}
		}
		if params, hasParams := asStringMap(comp["params"]); hasParams {
			walkParams(params, 0)
		}
	}

	if len(out) == 0 {
		return nil
	}
	return out
}

// ResolveAgentEnforcedDocScope computes and attaches the enforced document
// whitelist onto ctx.
//
// Security rules:
//   - Server-side locks (locked_doc_ids / locked_meta_data_filter),
//     strict_metadata_scope=true, or public embed_web requests cause all
//     client-supplied userInput scope keys to be ignored completely.
//   - When locked_meta_data_filter omits dataset_ids, fallback dataset/KB IDs
//     from the Canvas DSL components are supplied to evalMeta.
//   - When strict_metadata_scope=true and evaluation yields empty, nil,
//     NoMatchDocIDSentinel, or lacks datasets/evaluator, the scope fails closed
//     with common.WithEnforcedDocScope(ctx, []string{}).
//   - Any pre-existing enforced scope on ctx is intersected, never widened.
func ResolveAgentEnforcedDocScope(
	ctx context.Context,
	root map[string]any,
	dsl map[string]any,
	userInput any,
	evalMeta MetadataFilterEvaluator,
) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}

	embedWeb := IsEmbedWeb(ctx)
	if !embedWeb && root != nil {
		if flag, ok := root[RootKeyEmbedWeb].(bool); ok && flag {
			embedWeb = true
		}
	}

	scopeLoaded := false
	if root != nil {
		scopeLoaded, _ = root[RootKeyServerScopeLoaded].(bool)
	}

	serverDocIDsRaw, hasServerDocIDs := lookupRootKey(root, RootKeyServerLockedDocIDs)
	if !hasServerDocIDs && !scopeLoaded && len(dsl) > 0 {
		serverDocIDsRaw, hasServerDocIDs = extractServerDocIDs(dsl)
	}

	serverFilterRaw, hasServerFilter := lookupRootKey(root, RootKeyServerLockedMetaDataFilter)
	if !hasServerFilter && !scopeLoaded && len(dsl) > 0 {
		serverFilterRaw, hasServerFilter = extractServerMetaDataFilter(dsl)
	}

	strictScope := false
	if rawStrict, hasStrict := lookupRootKey(root, RootKeyServerStrictMetadataScope); hasStrict {
		if parsed, ok := parseBoolFlag(rawStrict); ok {
			strictScope = parsed
		}
	} else if !scopeLoaded && len(dsl) > 0 {
		if parsed, ok := extractServerStrictScope(dsl); ok {
			strictScope = parsed
		}
	}

	var fallbackKBIDs []string
	if rawKBs, hasKBs := lookupRootKey(root, RootKeyServerDSLDatasetIDs); hasKBs {
		fallbackKBIDs = extractLiteralDatasetIDs(rawKBs)
	} else if !scopeLoaded && len(dsl) > 0 {
		fallbackKBIDs = CollectDSLDatasetIDs(dsl)
	}

	hasServerLock := hasServerDocIDs || hasServerFilter
	ignoreUserInput := hasServerLock || strictScope || embedWeb

	var (
		rawDocIDs any
		hasDocIDs bool
		rawFilter any
		hasFilter bool
	)

	if ignoreUserInput {
		rawDocIDs, hasDocIDs = serverDocIDsRaw, hasServerDocIDs
		rawFilter, hasFilter = serverFilterRaw, hasServerFilter
	} else {
		rawDocIDs, hasDocIDs = extractTrustedThenUserKey(root, userInput, keyLockedDocIDs)
		rawFilter, hasFilter = extractTrustedThenUserKey(root, userInput, keyLockedMetaDataFilter)
	}

	var lockedScope []string
	hasScope := false

	if hasDocIDs {
		hasScope = true
		lockedScope = parseLockedDocIDs(rawDocIDs)
	}

	if hasFilter {
		filterCfg, isMap := asStringMap(rawFilter)
		if !isMap {
			hasScope = true
			lockedScope = []string{}
		} else if len(filterCfg) == 0 {
			if strictScope {
				hasScope = true
				lockedScope = []string{}
			}
		} else {
			kbIDs := extractFilterDatasetIDs(filterCfg, fallbackKBIDs)
			if len(kbIDs) == 0 || evalMeta == nil {
				if strictScope {
					hasScope = true
					lockedScope = []string{}
				}
			} else {
				filtered := evalMeta(ctx, common.DeepCopyMap(filterCfg), append([]string(nil), kbIDs...))
				filtered = normalizeEvaluatedDocIDs(filtered)
				if filtered == nil {
					if strictScope {
						hasScope = true
						lockedScope = []string{}
					}
				} else {
					if !hasScope {
						lockedScope = filtered
						hasScope = true
					} else {
						lockedScope = common.IntersectDocScopes(lockedScope, filtered)
					}
				}
			}
		}
	}

	if strictScope && !hasScope {
		hasScope = true
		lockedScope = []string{}
	}

	if !hasScope {
		return ctx
	}
	if lockedScope == nil {
		lockedScope = []string{}
	}
	if existing, ok := common.EnforcedDocScopeFromContext(ctx); ok {
		lockedScope = common.IntersectDocScopes(existing, lockedScope)
	}
	return common.WithEnforcedDocScope(ctx, lockedScope)
}

func lookupRootKey(root map[string]any, key string) (any, bool) {
	if root == nil {
		return nil, false
	}
	v, exists := root[key]
	if !exists || isNilValue(v) {
		return nil, false
	}
	return v, true
}

func extractTrustedThenUserKey(root map[string]any, userInput any, key string) (any, bool) {
	if v, ok := lookupRootKey(root, key); ok {
		return v, true
	}
	if m, ok := asStringMap(userInput); ok {
		if v, exists := m[key]; exists && !isNilValue(v) {
			return v, true
		}
	}
	return nil, false
}

func extractServerDocIDs(dsl map[string]any) (any, bool) {
	if v, exists := dsl[keyLockedDocIDs]; exists && !isNilValue(v) {
		return v, true
	}
	if globals, ok := asStringMap(dsl["globals"]); ok {
		if v, exists := globals[keyLockedDocIDs]; exists && !isNilValue(v) {
			return v, true
		}
	}
	return nil, false
}

func extractServerMetaDataFilter(dsl map[string]any) (any, bool) {
	if v, exists := dsl[keyLockedMetaDataFilter]; exists && !isNilValue(v) {
		if m, isMap := asStringMap(v); !isMap || len(m) > 0 {
			return v, true
		}
	}
	if globals, ok := asStringMap(dsl["globals"]); ok {
		if v, exists := globals[keyLockedMetaDataFilter]; exists && !isNilValue(v) {
			if m, isMap := asStringMap(v); !isMap || len(m) > 0 {
				return v, true
			}
		}
	}
	return nil, false
}

func extractServerStrictScope(dsl map[string]any) (bool, bool) {
	if v, exists := dsl[keyStrictMetadataScope]; exists && !isNilValue(v) {
		if parsed, ok := parseBoolFlag(v); ok {
			return parsed, true
		}
	}
	if globals, ok := asStringMap(dsl["globals"]); ok {
		if v, exists := globals[keyStrictMetadataScope]; exists && !isNilValue(v) {
			if parsed, ok := parseBoolFlag(v); ok {
				return parsed, true
			}
		}
	}
	return false, false
}

func parseBoolFlag(v any) (bool, bool) {
	switch x := v.(type) {
	case bool:
		return x, true
	case int:
		if x == 1 || x == 0 {
			return x == 1, true
		}
	case int64:
		if x == 1 || x == 0 {
			return x == 1, true
		}
	case float64:
		if x == 1 || x == 0 {
			return x == 1, true
		}
	case string:
		switch strings.ToLower(strings.TrimSpace(x)) {
		case "true", "1":
			return true, true
		case "false", "0":
			return false, true
		}
	}
	return false, false
}

func parseLockedDocIDs(raw any) []string {
	out := make([]string, 0)
	seen := make(map[string]struct{})
	appendID := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, exists := seen[id]; exists {
			return
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}

	switch v := raw.(type) {
	case []string:
		for _, item := range v {
			appendID(item)
		}
	case []any:
		for _, item := range v {
			if id, ok := item.(string); ok {
				appendID(id)
			}
		}
	default:
		return []string{}
	}
	return out
}

func extractFilterDatasetIDs(filterCfg map[string]any, fallback []string) []string {
	if rawDS, ok := filterCfg["dataset_ids"]; ok && rawDS != nil {
		if ids := extractLiteralDatasetIDs(rawDS); len(ids) > 0 {
			return ids
		}
	}
	if rawKB, ok := filterCfg["kb_ids"]; ok && rawKB != nil {
		if ids := extractLiteralDatasetIDs(rawKB); len(ids) > 0 {
			return ids
		}
	}
	if len(fallback) == 0 {
		return nil
	}
	return append([]string(nil), fallback...)
}

func extractLiteralDatasetIDs(raw any) []string {
	out := make([]string, 0)
	seen := make(map[string]struct{})
	appendLiteral := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || strings.ContainsAny(s, "@{}") {
			return
		}
		if _, exists := seen[s]; exists {
			return
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}

	switch v := raw.(type) {
	case string:
		appendLiteral(v)
	case []string:
		for _, item := range v {
			appendLiteral(item)
		}
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok {
				appendLiteral(s)
			}
		}
	}
	return out
}

func normalizeEvaluatedDocIDs(filtered []string) []string {
	if filtered == nil {
		return nil
	}
	if len(filtered) == 1 && strings.TrimSpace(filtered[0]) == NoMatchDocIDSentinel {
		return []string{}
	}
	out := make([]string, 0, len(filtered))
	seen := make(map[string]struct{}, len(filtered))
	for _, id := range filtered {
		id = strings.TrimSpace(id)
		if id == "" || id == NoMatchDocIDSentinel {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

var anyMapType = reflect.TypeFor[map[string]any]()

func isNilValue(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Map, reflect.Slice, reflect.Pointer, reflect.Interface:
		return rv.IsNil()
	}
	return false
}

func asStringMap(v any) (map[string]any, bool) {
	if v == nil {
		return nil, false
	}
	if m, ok := v.(map[string]any); ok {
		return m, true
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Map && rv.Type().ConvertibleTo(anyMapType) {
		if rv.IsNil() {
			return nil, false
		}
		return rv.Convert(anyMapType).Interface().(map[string]any), true
	}
	return nil, false
}

func cloneAnyValue(v any) any {
	if m, ok := asStringMap(v); ok {
		return common.DeepCopyMap(m)
	}
	switch x := v.(type) {
	case []string:
		return append([]string(nil), x...)
	case []any:
		cp := make([]any, len(x))
		for i, item := range x {
			cp[i] = cloneAnyValue(item)
		}
		return cp
	default:
		return v
	}
}
