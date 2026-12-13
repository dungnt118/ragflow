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
	"reflect"
	"testing"
)

func TestEnforcedDocScope_UnrestrictedVsStrictEmptyVsSubset(t *testing.T) {
	ctx := context.Background()
	if ids, ok := EnforcedDocScopeFromContext(ctx); ok || ids != nil {
		t.Fatalf("expected no enforced scope by default, got (%v, %v)", ids, ok)
	}

	nilCtx := WithEnforcedDocScope(ctx, nil)
	if ids, ok := EnforcedDocScopeFromContext(nilCtx); ok || ids != nil {
		t.Fatalf("expected nil scope to stay unrestricted, got (%v, %v)", ids, ok)
	}

	emptyCtx := WithEnforcedDocScope(ctx, []string{})
	ids, ok := EnforcedDocScopeFromContext(emptyCtx)
	if !ok || len(ids) != 0 {
		t.Fatalf("expected strict empty scope, got (%v, %v)", ids, ok)
	}
	if got := IntersectEnforcedDocScope(emptyCtx, []string{"d1", "d2"}); len(got) != 0 {
		t.Fatalf("expected strict empty scope intersection to yield empty slice, got %v", got)
	}

	scopedCtx := WithEnforcedDocScope(ctx, []string{"d1", "d2", "d1", " "})
	gotIntersect := IntersectEnforcedDocScope(scopedCtx, []string{"d2", "d3"})
	if !reflect.DeepEqual(gotIntersect, []string{"d2"}) {
		t.Fatalf("IntersectEnforcedDocScope = %v, want [d2]", gotIntersect)
	}

	resolved, err := ResolveEnforcedDocScope(scopedCtx, nil)
	if err != nil || !reflect.DeepEqual(resolved, []string{"d1", "d2"}) {
		t.Fatalf("ResolveEnforcedDocScope(nil) = (%v, %v), want [d1 d2]", resolved, err)
	}
	if _, err := ResolveEnforcedDocScope(scopedCtx, []string{"d3"}); err == nil {
		t.Fatal("expected error when requesting doc_id outside enforced scope")
	}
}
