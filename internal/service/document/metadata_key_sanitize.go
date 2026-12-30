//
// Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package document

import (
	"regexp"
	"sort"
	"strings"
)

var metadataKeyBracketRE = regexp.MustCompile(`\[\d+\]|\[\*\]`)

// sanitizeDocumentMetadataKey converts dotted/indexed metadata field names
// (e.g. "slug.vi", "media[*].mediaUrl") into flat keys safe for Elasticsearch
// dynamic object mapping, preventing dot-expansion collisions with scalar
// fields of the same prefix (e.g. "slug").
func sanitizeDocumentMetadataKey(key string) string {
	if !strings.ContainsAny(key, ".[]") {
		return key
	}
	cleaned := metadataKeyBracketRE.ReplaceAllString(key, "")
	cleaned = strings.ReplaceAll(cleaned, ".", "_")
	cleaned = strings.ReplaceAll(cleaned, "[", "_")
	cleaned = strings.ReplaceAll(cleaned, "]", "")
	for strings.Contains(cleaned, "__") {
		cleaned = strings.ReplaceAll(cleaned, "__", "_")
	}
	return strings.Trim(cleaned, "_")
}

// sanitizeDocumentMetadataKeys returns a copy of meta with dotted/indexed keys
// flattened via sanitizeDocumentMetadataKey. Flat keys are copied first so an
// explicit flat key (e.g. "slug_vi") always takes precedence over a synthesized
// one ("slug.vi"). Colliding sanitized keys are resolved deterministically in
// lexicographical key order. When no key needs sanitization, meta is returned
// as-is with zero allocations.
func sanitizeDocumentMetadataKeys(meta map[string]any) map[string]any {
	if len(meta) == 0 {
		return meta
	}

	needsSanitize := false
	for k := range meta {
		if strings.ContainsAny(k, ".[]") {
			needsSanitize = true
			break
		}
	}
	if !needsSanitize {
		return meta
	}

	out := make(map[string]any, len(meta))
	var dirtyKeys []string
	for k, v := range meta {
		if !strings.ContainsAny(k, ".[]") {
			out[k] = v
		} else {
			dirtyKeys = append(dirtyKeys, k)
		}
	}

	sort.Strings(dirtyKeys)
	for _, k := range dirtyKeys {
		normalized := sanitizeDocumentMetadataKey(k)
		if normalized == "" {
			continue
		}
		if _, exists := out[normalized]; !exists {
			out[normalized] = meta[k]
		}
	}
	return out
}
