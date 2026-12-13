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

package common

import (
	"context"
	"fmt"
	"strings"
)

type enforcedDocScopeContextKey struct{}

// WithEnforcedDocScope attaches a backend-enforced document whitelist to ctx.
// Passing nil leaves document access unrestricted; passing a non-nil slice
// (including an empty []string{}) enforces strict scoping where an empty slice
// permits zero documents and blocks unfiltered fallback.
func WithEnforcedDocScope(ctx context.Context, docIDs []string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if docIDs == nil {
		return context.WithValue(ctx, enforcedDocScopeContextKey{}, ([]string)(nil))
	}
	cp := make([]string, 0, len(docIDs))
	seen := make(map[string]struct{}, len(docIDs))
	for _, id := range docIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		cp = append(cp, id)
	}
	return context.WithValue(ctx, enforcedDocScopeContextKey{}, cp)
}

// EnforcedDocScopeFromContext returns the strict backend document scope if one
// was attached (even when empty).
func EnforcedDocScopeFromContext(ctx context.Context) ([]string, bool) {
	if ctx == nil {
		return nil, false
	}
	bound, ok := ctx.Value(enforcedDocScopeContextKey{}).([]string)
	if !ok || bound == nil {
		return nil, false
	}
	return bound, true
}

// HasEnforcedDocScope reports whether ctx carries a non-nil backend document scope.
func HasEnforcedDocScope(ctx context.Context) bool {
	_, ok := EnforcedDocScopeFromContext(ctx)
	return ok
}

// IntersectDocScopes returns the intersection of two non-nil scopes, or the
// non-nil one when the other is nil.
func IntersectDocScopes(a, b []string) []string {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	allowed := make(map[string]struct{}, len(b))
	for _, id := range b {
		allowed[id] = struct{}{}
	}
	out := make([]string, 0, len(a))
	for _, id := range a {
		if _, ok := allowed[id]; ok {
			out = append(out, id)
		}
	}
	return out
}

// IntersectEnforcedDocScope narrows ids against any backend-enforced scope on ctx.
func IntersectEnforcedDocScope(ctx context.Context, ids []string) []string {
	bound, ok := EnforcedDocScopeFromContext(ctx)
	if !ok {
		return ids
	}
	return IntersectDocScopes(ids, bound)
}

// ResolveEnforcedDocScope enforces the bound scope against caller/LLM requested doc IDs.
func ResolveEnforcedDocScope(ctx context.Context, requested []string) ([]string, error) {
	bound, ok := EnforcedDocScopeFromContext(ctx)
	if !ok {
		return requested, nil
	}
	if len(requested) == 0 {
		return bound, nil
	}
	allowed := make(map[string]struct{}, len(bound))
	for _, id := range bound {
		allowed[id] = struct{}{}
	}
	for _, id := range requested {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, exists := allowed[id]; !exists {
			return nil, fmt.Errorf("doc_id %q is outside the conversation's enforced scope", id)
		}
	}
	return requested, nil
}
