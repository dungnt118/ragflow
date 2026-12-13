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
	"context"
	"strings"
	"testing"
	"time"
)

func TestT0Cache_ScopedKeysHitMissAndInvalidation(t *testing.T) {
	ctx := context.Background()
	cache := NewT0CacheService(nil)

	inA := T0CacheKeyInput{
		TenantID:      "t1",
		AppType:       "chat",
		AppID:         "app1",
		KBStateTokens: []string{"kb1:v1:d2:c10:u100"},
		ScopeParts:    []string{"project_code=DU_AN_A"},
		Query:         "  Biểu phí   VND/m2? ",
	}
	inNorm := inA
	inNorm.Query = "biểu phí vnd/m2?"

	k1 := cache.BuildKey(ctx, inA)
	k2 := cache.BuildKey(ctx, inNorm)
	if k1 != k2 {
		t.Fatalf("normalized query should yield identical key: %q vs %q", k1, k2)
	}
	if !strings.HasPrefix(k1, "ragflow:t0cache:v1:t1:chat:app1:") {
		t.Fatalf("unexpected key format: %q", k1)
	}

	// Scope isolation & KB version isolation.
	inOtherScope := inA
	inOtherScope.ScopeParts = []string{"project_code=DU_AN_B"}
	if cache.BuildKey(ctx, inOtherScope) == k1 {
		t.Fatal("different scope must produce distinct T0 cache key")
	}
	inNewKBVer := inA
	inNewKBVer.KBStateTokens = []string{"kb1:v2:d2:c10:u101"}
	if cache.BuildKey(ctx, inNewKBVer) == k1 {
		t.Fatal("updated kb.Version must invalidate T0 cache key")
	}

	// Error and empty answers must not be cached.
	cache.Set(ctx, k1, T0CacheEntry{Answer: "**ERROR**: boom"}, time.Minute)
	if _, hit := cache.Get(ctx, "t1", k1); hit {
		t.Fatal("**ERROR** response must not be cached")
	}

	cache.Set(ctx, k1, T0CacheEntry{Answer: "15500 VND/m2", Reference: map[string]any{"total": 1}}, time.Minute)
	got, hit := cache.Get(ctx, "t1", k1)
	if !hit || got == nil || got.Answer != "15500 VND/m2" {
		t.Fatalf("expected cache hit with cached answer, got hit=%v entry=%+v", hit, got)
	}

	// O(1) app flush invalidates key both via map purge and epoch bump.
	cache.FlushApp(ctx, "t1", "chat", "app1")
	if _, hit := cache.Get(ctx, "t1", k1); hit {
		t.Fatal("expected cache miss after FlushApp")
	}
	kAfterFlush := cache.BuildKey(ctx, inA)
	if kAfterFlush == k1 {
		t.Fatal("expected epoch bump to change key after FlushApp")
	}

	st := cache.Stats(ctx, "t1")
	if !st.Enabled || st.Hits != 1 || st.Misses < 2 {
		t.Fatalf("unexpected cache stats: %+v", st)
	}
}
