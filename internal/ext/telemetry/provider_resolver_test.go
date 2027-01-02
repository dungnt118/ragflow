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

package telemetry

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"ragflow/internal/entity"
)

func setupTelemetryTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&entity.TenantModelProvider{}, &entity.TenantModelInstance{}, &entity.TenantModel{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	now := int64(1798600000000)
	providers := []entity.TenantModelProvider{
		{ID: "prov-gemini", TenantID: "t1", UserID: "u1", ProviderName: "Gemini"},
		{ID: "prov-cohere", TenantID: "t1", UserID: "u1", ProviderName: "Cohere"},
		{ID: "prov-deepseek", TenantID: "t1", UserID: "u1", ProviderName: "DeepSeek"},
		{ID: "prov-vllm", TenantID: "t1", UserID: "u1", ProviderName: "VLLM"},
	}
	for _, p := range providers {
		if err := db.Create(&p).Error; err != nil {
			t.Fatalf("seed provider: %v", err)
		}
	}
	instances := []entity.TenantModelInstance{
		{ID: "inst-gemini", ProviderID: "prov-gemini", InstanceName: "RAG-Gemini", Status: "active"},
		{ID: "inst-cohere", ProviderID: "prov-cohere", InstanceName: "Cohere-Vercel", Status: "active"},
		{ID: "inst-deepseek", ProviderID: "prov-deepseek", InstanceName: "RAG-DEEPSEEK", Status: "active"},
		{ID: "inst-vllm", ProviderID: "prov-vllm", InstanceName: "Local-AI-Hub", Status: "active"},
	}
	for _, ins := range instances {
		if err := db.Create(&ins).Error; err != nil {
			t.Fatalf("seed instance: %v", err)
		}
	}
	models := []entity.TenantModel{
		{ID: "9bb8cdc6b819487f862afabf14c412ff", ModelName: "gemini-2.5-flash", ProviderID: "prov-gemini", InstanceID: "inst-gemini", ModelType: int(entity.ModelTypeChat), Status: "active", BaseModel: entity.BaseModel{UpdateTime: &now}},
		{ID: "1d22ae0886b24d1db7d0cb4bd869aa91", ModelName: "rerank-v3.5", ProviderID: "prov-cohere", InstanceID: "inst-cohere", ModelType: int(entity.ModelTypeRerank), Status: "active", BaseModel: entity.BaseModel{UpdateTime: &now}},
		{ID: "3f0b5a5a176e4659b7bc41596aa9c74d", ModelName: "deepseek/deepseek-v4.1-flash-1017", ProviderID: "prov-deepseek", InstanceID: "inst-deepseek", ModelType: int(entity.ModelTypeChat), Status: "active", BaseModel: entity.BaseModel{UpdateTime: &now}},
		{ID: "69159b22cd0e4c9f9e25b0d32471ddaa", ModelName: "local-smartcity-chat-backup", ProviderID: "prov-vllm", InstanceID: "inst-vllm", ModelType: int(entity.ModelTypeChat), Status: "active", BaseModel: entity.BaseModel{UpdateTime: &now}},
	}
	for _, m := range models {
		if err := db.Create(&m).Error; err != nil {
			t.Fatalf("seed model: %v", err)
		}
	}
	return db
}

func TestResolveProviderAndModel_ByTenantModelUUID(t *testing.T) {
	ClearCache()
	db := setupTelemetryTestDB(t)

	prov, mdl := ResolveProviderAndModel(t.Context(), db, "t1", "", "Unknown", "9bb8cdc6b819487f862afabf14c412ff", "chat")
	if prov != "Gemini" || mdl != "gemini-2.5-flash" {
		t.Fatalf("got (%q, %q), want (Gemini, gemini-2.5-flash)", prov, mdl)
	}

	prov, mdl = ResolveProviderAndModel(t.Context(), db, "t1", "", "", "1d22ae0886b24d1db7d0cb4bd869aa91", "rerank")
	if prov != "Cohere" || mdl != "rerank-v3.5" {
		t.Fatalf("got (%q, %q), want (Cohere, rerank-v3.5)", prov, mdl)
	}
}

func TestResolveProviderAndModel_ByBareModelNameAndInstanceID(t *testing.T) {
	ClearCache()
	db := setupTelemetryTestDB(t)

	prov, mdl := ResolveProviderAndModel(t.Context(), db, "t1", "", "", "deepseek/deepseek-v4.1-flash-1017", "chat")
	if prov != "DeepSeek" || mdl != "deepseek/deepseek-v4.1-flash-1017" {
		t.Fatalf("got (%q, %q), want (DeepSeek, deepseek/deepseek-v4.1-flash-1017)", prov, mdl)
	}

	prov, mdl = ResolveProviderAndModel(t.Context(), db, "t1", "", "Unknown", "local-smartcity-chat-backup", "chat")
	if prov != "VLLM" || mdl != "local-smartcity-chat-backup" {
		t.Fatalf("got (%q, %q), want (VLLM, local-smartcity-chat-backup)", prov, mdl)
	}

	prov, mdl = ResolveProviderAndModel(t.Context(), db, "t1", "inst-cohere", "", "custom-rerank", "rerank")
	if prov != "Cohere" || mdl != "custom-rerank" {
		t.Fatalf("got (%q, %q), want (Cohere, custom-rerank)", prov, mdl)
	}
}

func TestResolveProviderAndModel_FallbackPrefixWithoutDB(t *testing.T) {
	ClearCache()

	prov, mdl := ResolveProviderAndModel(t.Context(), nil, "t1", "", "Unknown", "gemini-3.8-flash", "chat")
	if prov != "Gemini" || mdl != "gemini-3.8-flash" {
		t.Fatalf("got (%q, %q), want (Gemini, gemini-3.8-flash)", prov, mdl)
	}

	prov, mdl = ResolveProviderAndModel(t.Context(), nil, "t1", "", "", "gpt-4o-mini", "chat")
	if prov != "OpenAI" || mdl != "gpt-4o-mini" {
		t.Fatalf("got (%q, %q), want (OpenAI, gpt-4o-mini)", prov, mdl)
	}
}

func TestBuildChatModelInfo_SkipsDummy(t *testing.T) {
	if info := BuildChatModelInfo("dummy", "echo", "t1"); info != nil {
		t.Fatalf("expected nil ModelInfo for dummy driver, got %+v", info)
	}
	info := BuildChatModelInfo("Gemini", "gemini-2.5-flash", "t1")
	if info == nil || info.ProviderName != "Gemini" || info.Name != "gemini-2.5-flash" || info.TenantID != "t1" {
		t.Fatalf("unexpected ModelInfo: %+v", info)
	}
}
