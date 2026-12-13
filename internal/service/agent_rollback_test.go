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
	"testing"
	"time"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
)

func TestRollbackLiveVersion_PromotesVersionUpdatesDraftAndFlushesCache(t *testing.T) {
	setupAgentSessionServiceTest(t)
	ctx := serviceTestContext(t, "user-1", "user-1")
	tenantID := "user-1"

	current := entity.UserCanvas{
		ID:       "canvas-rollback-1",
		UserID:   "user-1",
		TenantID: &tenantID,
		Release:  true,
		DSL:      entity.JSONMap{"components": map[string]interface{}{}, "revision": "v2"},
	}
	if err := dao.DB.Create(&current).Error; err != nil {
		t.Fatal(err)
	}
	t1 := int64(1000)
	v1 := entity.UserCanvasVersion{
		ID:           "version-1",
		UserCanvasID: current.ID,
		Release:      true,
		DSL:          entity.JSONMap{"components": map[string]interface{}{}, "revision": "v1"},
		BaseModel:    entity.BaseModel{CreateTime: &t1, UpdateTime: &t1},
	}
	t2 := int64(2000)
	v2 := entity.UserCanvasVersion{
		ID:           "version-2",
		UserCanvasID: current.ID,
		Release:      true,
		DSL:          current.DSL,
		BaseModel:    entity.BaseModel{CreateTime: &t2, UpdateTime: &t2},
	}
	for i := range []*entity.UserCanvasVersion{&v1, &v2} {
		row := []*entity.UserCanvasVersion{&v1, &v2}[i]
		if err := dao.DB.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}

	// Seed T0 cache entry for this agent app; RollbackLiveVersion must flush it.
	cacheKey := DefaultT0Cache().BuildKey(ctx, T0CacheKeyInput{
		TenantID: tenantID,
		AppType:  "agent",
		AppID:    current.ID,
		Query:    "hello",
	})
	DefaultT0Cache().Set(ctx, cacheKey, T0CacheEntry{Answer: "cached v2"}, time.Minute)
	if _, hit := DefaultT0Cache().Get(ctx, tenantID, cacheKey); !hit {
		t.Fatal("expected seeded agent T0 cache entry to hit")
	}

	svc := NewAgentService()
	rolled, err := svc.RollbackLiveVersion(ctx, current.ID, v1.ID)
	if err != nil {
		t.Fatalf("RollbackLiveVersion failed: %v", err)
	}
	if rolled == nil || rolled.ID != v1.ID || !rolled.Release {
		t.Fatalf("unexpected rolled version: %+v", rolled)
	}

	// Verify GetLatestReleased now resolves v1.
	latestRel, err := svc.versionDAO.GetLatestReleased(ctx, dao.DB, current.ID)
	if err != nil {
		t.Fatalf("GetLatestReleased: %v", err)
	}
	if latestRel.ID != v1.ID {
		t.Fatalf("GetLatestReleased = %q, want %q", latestRel.ID, v1.ID)
	}

	// Verify live draft DSL also reflects v1.
	var canvasAfter entity.UserCanvas
	if err := dao.DB.Where("id = ?", current.ID).Take(&canvasAfter).Error; err != nil {
		t.Fatal(err)
	}
	if canvasAfter.DSL["revision"] != "v1" {
		t.Fatalf("draft DSL revision = %v, want v1", canvasAfter.DSL["revision"])
	}

	// Verify T0 cache entry was flushed.
	if _, hit := DefaultT0Cache().Get(ctx, tenantID, cacheKey); hit {
		t.Fatal("expected agent T0 cache entry to be invalidated after RollbackLiveVersion")
	}
}

func TestResolveTokenBudget_DefaultsEnvAndOverrides(t *testing.T) {
	t.Setenv("RAGFLOW_AGENTIC_TOKEN_BUDGET", "")
	if got := resolveAgentTokenBudget(nil); got != common.DefaultAgenticTokenBudget {
		t.Fatalf("default agent budget = %d, want %d", got, common.DefaultAgenticTokenBudget)
	}
	t.Setenv("RAGFLOW_AGENTIC_TOKEN_BUDGET", "12000")
	if got := resolveAgentTokenBudget(nil); got != 12000 {
		t.Fatalf("env agent budget = %d, want 12000", got)
	}
	if got := resolveAgentTokenBudget(map[string]any{"token_budget": 500}); got != 500 {
		t.Fatalf("DSL top-level override budget = %d, want 500", got)
	}
	if got := resolveAgentTokenBudget(map[string]any{"globals": map[string]any{"token_budget": 750}}); got != 750 {
		t.Fatalf("DSL globals override budget = %d, want 750", got)
	}
}
