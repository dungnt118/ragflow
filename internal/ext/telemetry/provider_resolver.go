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

// Package telemetry isolates provider_name & model_name resolution for
// llm_usage_log so models configured by tenant_model UUID or resolved to bare
// model names record their real provider (Gemini, Cohere, DeepSeek, OpenAI, …)
// instead of "Unknown" (PACK-P2-4).
package telemetry

import (
	"context"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/entity/models"
)

const resolverCacheTTL = 60 * time.Second

type cacheKey struct {
	tenantID   string
	instanceID string
	modelName  string
	modelType  string
}

type cacheEntry struct {
	providerName string
	modelName    string
	expiresAt    time.Time
}

var (
	cacheMu    sync.RWMutex
	cacheItems = make(map[cacheKey]cacheEntry)
)

// ClearCache clears the in-memory provider resolution cache (used in tests).
func ClearCache() {
	cacheMu.Lock()
	cacheItems = make(map[cacheKey]cacheEntry)
	cacheMu.Unlock()
}

// BuildChatModelInfo builds a minimal *models.ModelInfo for Agent/LLM chat
// drivers so prepareModelUsage populates ProviderName at call time.
func BuildChatModelInfo(driver, modelName, tenantID string) *models.ModelInfo {
	prov := strings.TrimSpace(driver)
	if prov == "" || strings.EqualFold(prov, "dummy") {
		return nil
	}
	return &models.ModelInfo{
		ProviderName: prov,
		Name:         strings.TrimSpace(modelName),
		TenantID:     strings.TrimSpace(tenantID),
	}
}

// ResolveProviderAndModel resolves missing/"Unknown" provider_name and
// tenant_model UUID references into canonical (providerName, modelName) pairs
// before persisting llm_usage_log.
func ResolveProviderAndModel(
	ctx context.Context,
	db *gorm.DB,
	tenantID string,
	instanceID string,
	providerName string,
	modelName string,
	modelType string,
) (string, string) {
	prov := strings.TrimSpace(providerName)
	mdl := strings.TrimSpace(modelName)
	tid := strings.TrimSpace(tenantID)
	iid := strings.TrimSpace(instanceID)
	mtype := strings.ToLower(strings.TrimSpace(modelType))

	// Split composite names ("model@provider" or "model@instance@provider")
	if strings.Contains(mdl, "@") {
		parts := strings.Split(mdl, "@")
		if len(parts) >= 2 {
			if isUnknownProvider(prov) {
				prov = strings.TrimSpace(parts[len(parts)-1])
			}
			mdl = strings.TrimSpace(parts[0])
		}
	}

	needLookup := isUnknownProvider(prov) || looksLikeUUID(mdl)
	if !needLookup {
		return prov, mdl
	}

	key := cacheKey{
		tenantID:   tid,
		instanceID: iid,
		modelName:  mdl,
		modelType:  mtype,
	}
	if cached, ok := getCached(key); ok {
		outProv := prov
		if isUnknownProvider(outProv) && !isUnknownProvider(cached.providerName) {
			outProv = cached.providerName
		}
		outModel := mdl
		if looksLikeUUID(outModel) && cached.modelName != "" {
			outModel = cached.modelName
		}
		return normalizeFinal(outProv, outModel)
	}

	resolvedProv := prov
	resolvedModel := mdl

	if db != nil {
		// 1. Direct lookup by tenant_model.id (UUID).
		if looksLikeUUID(resolvedModel) {
			if p, m, ok := lookupByTenantModelID(ctx, db, resolvedModel); ok {
				if isUnknownProvider(resolvedProv) && p != "" {
					resolvedProv = p
				}
				if m != "" {
					resolvedModel = m
				}
			}
		}

		// 2. Lookup by tenant_model_instance.id if carried on usage.
		if isUnknownProvider(resolvedProv) && iid != "" {
			if p, ok := lookupByInstanceID(ctx, db, iid); ok && p != "" {
				resolvedProv = p
			}
		}

		// 3. Lookup by (tenant_id, model_name, model_type) in tenant_model + tenant_model_provider.
		if isUnknownProvider(resolvedProv) && resolvedModel != "" && !strings.EqualFold(resolvedModel, "unknown") {
			if p, ok := lookupByTenantAndModelName(ctx, db, tid, resolvedModel, mtype); ok && p != "" {
				resolvedProv = p
			}
		}

		// 4. Fallback to legacy tenant_llm table if present.
		if isUnknownProvider(resolvedProv) && tid != "" && resolvedModel != "" && !strings.EqualFold(resolvedModel, "unknown") {
			if p, ok := lookupLegacyTenantLLM(ctx, db, tid, resolvedModel); ok && p != "" {
				resolvedProv = p
			}
		}
	}

	// 5. Fallback to built-in provider catalog or deterministic model prefix.
	if isUnknownProvider(resolvedProv) && resolvedModel != "" {
		if p := inferProviderFromCatalogOrPrefix(resolvedModel); p != "" {
			resolvedProv = p
		}
	}

	finalProv, finalModel := normalizeFinal(resolvedProv, resolvedModel)
	if !isUnknownProvider(finalProv) {
		setCached(key, cacheEntry{
			providerName: finalProv,
			modelName:    finalModel,
			expiresAt:    time.Now().Add(resolverCacheTTL),
		})
	}
	return finalProv, finalModel
}

func isUnknownProvider(p string) bool {
	p = strings.TrimSpace(p)
	return p == "" || strings.EqualFold(p, "unknown") || strings.EqualFold(p, "dummy")
}

func normalizeFinal(prov, mdl string) (string, string) {
	prov = strings.TrimSpace(prov)
	mdl = strings.TrimSpace(mdl)
	if prov == "" {
		prov = "Unknown"
	}
	if mdl == "" {
		mdl = "unknown"
	}
	return prov, mdl
}

func looksLikeUUID(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) == 32 {
		return isHexString(s)
	}
	if len(s) == 36 && s[8] == '-' && s[13] == '-' && s[18] == '-' && s[23] == '-' {
		compact := strings.ReplaceAll(s, "-", "")
		return len(compact) == 32 && isHexString(compact)
	}
	return false
}

func isHexString(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return false
		}
	}
	return len(s) > 0
}

func getCached(key cacheKey) (cacheEntry, bool) {
	cacheMu.RLock()
	item, ok := cacheItems[key]
	cacheMu.RUnlock()
	if !ok {
		return cacheEntry{}, false
	}
	if time.Now().After(item.expiresAt) {
		cacheMu.Lock()
		delete(cacheItems, key)
		cacheMu.Unlock()
		return cacheEntry{}, false
	}
	return item, true
}

func setCached(key cacheKey, entry cacheEntry) {
	cacheMu.Lock()
	if len(cacheItems) > 2048 {
		now := time.Now()
		for k, v := range cacheItems {
			if now.After(v.expiresAt) {
				delete(cacheItems, k)
			}
		}
	}
	cacheItems[key] = entry
	cacheMu.Unlock()
}

func lookupByTenantModelID(ctx context.Context, db *gorm.DB, modelID string) (providerName, modelName string, ok bool) {
	var row struct {
		ModelName    string `gorm:"column:model_name"`
		ProviderName string `gorm:"column:provider_name"`
	}
	err := db.WithContext(ctx).
		Table("tenant_model AS m").
		Select("m.model_name, p.provider_name").
		Joins("JOIN tenant_model_provider AS p ON p.id = m.provider_id").
		Where("m.id = ?", modelID).
		Limit(1).
		Scan(&row).Error
	if err != nil || strings.TrimSpace(row.ProviderName) == "" {
		return "", "", false
	}
	return strings.TrimSpace(row.ProviderName), strings.TrimSpace(row.ModelName), true
}

func lookupByInstanceID(ctx context.Context, db *gorm.DB, instanceID string) (string, bool) {
	var row struct {
		ProviderName string `gorm:"column:provider_name"`
	}
	err := db.WithContext(ctx).
		Table("tenant_model_instance AS i").
		Select("p.provider_name").
		Joins("JOIN tenant_model_provider AS p ON p.id = i.provider_id").
		Where("i.id = ?", instanceID).
		Limit(1).
		Scan(&row).Error
	if err != nil || strings.TrimSpace(row.ProviderName) == "" {
		return "", false
	}
	return strings.TrimSpace(row.ProviderName), true
}

func lookupByTenantAndModelName(ctx context.Context, db *gorm.DB, tenantID, modelName, modelType string) (string, bool) {
	type matchRow struct {
		ProviderName string `gorm:"column:provider_name"`
		ModelType    uint32 `gorm:"column:model_type"`
		Status       string `gorm:"column:status"`
	}

	queryRows := func(withTenant bool) []matchRow {
		q := db.WithContext(ctx).
			Table("tenant_model AS m").
			Select("p.provider_name, m.model_type, m.status").
			Joins("JOIN tenant_model_provider AS p ON p.id = m.provider_id").
			Where("m.model_name = ?", modelName)
		if withTenant && tenantID != "" {
			q = q.Where("p.tenant_id = ?", tenantID)
		}
		var rows []matchRow
		if err := q.Order("CASE WHEN m.status = 'active' THEN 0 ELSE 1 END, m.update_time DESC").Limit(10).Scan(&rows).Error; err != nil {
			return nil
		}
		return rows
	}

	rows := queryRows(true)
	if len(rows) == 0 && tenantID != "" {
		rows = queryRows(false)
	}
	if len(rows) == 0 {
		return "", false
	}

	wantBit := modelTypeBit(modelType)
	if wantBit != 0 {
		for _, r := range rows {
			if strings.EqualFold(strings.TrimSpace(r.Status), "active") && entity.ModelType(r.ModelType).Has(wantBit) && strings.TrimSpace(r.ProviderName) != "" {
				return strings.TrimSpace(r.ProviderName), true
			}
		}
		for _, r := range rows {
			if entity.ModelType(r.ModelType).Has(wantBit) && strings.TrimSpace(r.ProviderName) != "" {
				return strings.TrimSpace(r.ProviderName), true
			}
		}
	}
	for _, r := range rows {
		if strings.TrimSpace(r.ProviderName) != "" {
			return strings.TrimSpace(r.ProviderName), true
		}
	}
	return "", false
}

func modelTypeBit(modelType string) entity.ModelType {
	switch strings.ToLower(strings.TrimSpace(modelType)) {
	case "chat":
		return entity.ModelTypeChat
	case "embedding":
		return entity.ModelTypeEmbedding
	case "rerank":
		return entity.ModelTypeRerank
	case "ocr", "image2text":
		return entity.ModelTypeImage2Text
	case "tts":
		return entity.ModelTypeTTS
	case "speech2text", "asr":
		return entity.ModelTypeSpeech2Text
	default:
		return 0
	}
}

func lookupLegacyTenantLLM(ctx context.Context, db *gorm.DB, tenantID, modelName string) (string, bool) {
	if !db.Migrator().HasTable("tenant_llm") {
		return "", false
	}
	var row struct {
		LLMFactory string `gorm:"column:llm_factory"`
	}
	err := db.WithContext(ctx).
		Table("tenant_llm").
		Select("llm_factory").
		Where("tenant_id = ? AND (llm_name = ? OR llm_name LIKE ?)", tenantID, modelName, modelName+"@%").
		Limit(1).
		Scan(&row).Error
	if err != nil || strings.TrimSpace(row.LLMFactory) == "" {
		return "", false
	}
	return strings.TrimSpace(row.LLMFactory), true
}

func inferProviderFromCatalogOrPrefix(modelName string) string {
	lower := strings.ToLower(strings.TrimSpace(modelName))
	if lower == "" {
		return ""
	}
	// Check static provider catalog first when loaded.
	if mgr := dao.GetModelProviderManager(); mgr != nil {
		if providers, err := mgr.ListProviders(); err == nil {
			for _, prov := range providers {
				provName, _ := prov["name"].(string)
				if strings.TrimSpace(provName) == "" {
					continue
				}
				if _, merr := mgr.GetModelByName(provName, modelName); merr == nil {
					return strings.TrimSpace(provName)
				}
			}
		}
	}
	switch {
	case strings.HasPrefix(lower, "gemini-") || strings.HasPrefix(lower, "google/gemini"):
		return "Gemini"
	case strings.HasPrefix(lower, "cohere/") || strings.HasPrefix(lower, "rerank-") || strings.HasPrefix(lower, "command-") || strings.HasPrefix(lower, "embed-v"):
		return "Cohere"
	case strings.HasPrefix(lower, "deepseek/") || strings.HasPrefix(lower, "deepseek-"):
		return "DeepSeek"
	case strings.HasPrefix(lower, "gpt-") || strings.HasPrefix(lower, "openai/") || strings.HasPrefix(lower, "o1-") || strings.HasPrefix(lower, "o3-") || strings.HasPrefix(lower, "o4-") || strings.HasPrefix(lower, "text-embedding-"):
		return "OpenAI"
	case strings.HasPrefix(lower, "claude-") || strings.HasPrefix(lower, "anthropic/"):
		return "Anthropic"
	case strings.HasPrefix(lower, "qwen"):
		return "Tongyi-Qianwen"
	case strings.HasPrefix(lower, "bge-"):
		return "VLLM"
	default:
		return ""
	}
}
