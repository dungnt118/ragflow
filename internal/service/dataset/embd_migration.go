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

package dataset

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/engine"
	"ragflow/internal/engine/types"
	"ragflow/internal/entity"
	modelModule "ragflow/internal/entity/models"
	"ragflow/internal/permission"
	"ragflow/internal/service"
)

// EmbdMigrationItem describes the legacy-to-UUID embedding assessment for one dataset.
type EmbdMigrationItem struct {
	DatasetID           string `json:"dataset_id"`
	DatasetName         string `json:"dataset_name"`
	CurrentEmbdID       string `json:"current_embd_id"`
	CurrentTenantEmbdID string `json:"current_tenant_embd_id,omitempty"`
	TargetModelID       string `json:"target_model_id,omitempty"`
	TargetModelName     string `json:"target_model_name,omitempty"`
	TargetProviderName  string `json:"target_provider_name,omitempty"`
	IndexedDimension    int    `json:"indexed_dimension,omitempty"`
	TargetDimension     int    `json:"target_dimension,omitempty"`
	ChunkNum            int64  `json:"chunk_num"`
	Status              string `json:"status"` // "already_migrated" | "ready" | "unmatched" | "dimension_mismatch" | "migrated"
	Reason              string `json:"reason,omitempty"`
}

// MigrateEmbdIDRequest configures legacy embd_id inspection/migration.
type MigrateEmbdIDRequest struct {
	DryRun          *bool    `json:"dry_run"`
	DatasetIDs      []string `json:"dataset_ids"`
	VerifyDimension bool     `json:"verify_dimension"`
}

// EmbdMigrationSummary summarizes an inspection or migration run.
type EmbdMigrationSummary struct {
	DryRun  bool                `json:"dry_run"`
	Total   int                 `json:"total"`
	Ready   int                 `json:"ready"`
	Updated int                 `json:"updated"`
	Skipped int                 `json:"skipped"`
	Items   []EmbdMigrationItem `json:"items"`
}

type embeddingCandidate struct {
	ModelID      string
	ModelName    string
	InstanceName string
	ProviderName string
	Dimension    int
}

// InspectLegacyEmbdIDs audits active datasets of tenantID and reports which
// legacy embd_id values map cleanly to tenant_model UUIDs without reindexing.
func (d *DatasetService) InspectLegacyEmbdIDs(ctx context.Context, tenantID string, datasetIDs []string, verifyDimension bool) (*EmbdMigrationSummary, error) {
	return inspectLegacyEmbdIDsWithDB(ctx, dao.DB, d.docEngine, tenantID, datasetIDs, verifyDimension)
}

// MigrateLegacyEmbdIDs inspects and (when DryRun is false) atomically updates
// eligible legacy datasets' embd_id and tenant_embd_id to their matching UUID
// without mutating documents or chunks or triggering reindexing.
func (d *DatasetService) MigrateLegacyEmbdIDs(ctx context.Context, tenantID string, req MigrateEmbdIDRequest) (*EmbdMigrationSummary, error) {
	return migrateLegacyEmbdIDsWithDB(ctx, dao.DB, d.docEngine, tenantID, req)
}

func inspectLegacyEmbdIDsWithDB(ctx context.Context, db *gorm.DB, docEngine engine.DocEngine, tenantID string, datasetIDs []string, verifyDimension bool) (*EmbdMigrationSummary, error) {
	if db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}

	q := db.WithContext(ctx).Model(&entity.Knowledgebase{}).
		Where("tenant_id = ? AND status = ?", tenantID, "1").
		Order("create_time ASC")
	if len(datasetIDs) > 0 {
		q = q.Where("id IN ?", datasetIDs)
	}
	var kbs []entity.Knowledgebase
	if err := q.Find(&kbs).Error; err != nil {
		return nil, fmt.Errorf("list knowledgebases: %w", err)
	}

	candidates, byID, err := loadTenantEmbeddingCandidates(ctx, db, tenantID)
	if err != nil {
		return nil, err
	}

	items := make([]EmbdMigrationItem, 0, len(kbs))
	readyCount := 0
	skippedCount := 0
	for i := range kbs {
		kb := &kbs[i]
		currentTenantEmbdID := ""
		if kb.TenantEmbdID != nil {
			currentTenantEmbdID = strings.TrimSpace(*kb.TenantEmbdID)
		}
		item := EmbdMigrationItem{
			DatasetID:           kb.ID,
			DatasetName:         kb.Name,
			CurrentEmbdID:       strings.TrimSpace(kb.EmbdID),
			CurrentTenantEmbdID: currentTenantEmbdID,
			ChunkNum:            kb.ChunkNum,
		}

		if currentTenantEmbdID != "" {
			if cand, ok := byID[currentTenantEmbdID]; ok && item.CurrentEmbdID == currentTenantEmbdID {
				item.TargetModelID = cand.ModelID
				item.TargetModelName = cand.ModelName
				item.TargetProviderName = cand.ProviderName
				item.Status = "already_migrated"
				skippedCount++
				items = append(items, item)
				continue
			}
		}

		if cand, ok := byID[item.CurrentEmbdID]; ok {
			item.TargetModelID = cand.ModelID
			item.TargetModelName = cand.ModelName
			item.TargetProviderName = cand.ProviderName
			item.Status = "ready"
			readyCount++
			items = append(items, item)
			continue
		}

		matches := matchLegacyEmbdCandidate(item.CurrentEmbdID, currentTenantEmbdID, candidates)
		if len(matches) == 0 {
			item.Status = "unmatched"
			item.Reason = fmt.Sprintf("no active embedding tenant_model matched %q", item.CurrentEmbdID)
			skippedCount++
			items = append(items, item)
			continue
		}
		if len(matches) > 1 {
			item.Status = "unmatched"
			item.Reason = fmt.Sprintf("ambiguous embedding reference %q matched %d active models", item.CurrentEmbdID, len(matches))
			skippedCount++
			items = append(items, item)
			continue
		}

		cand := matches[0]
		item.TargetModelID = cand.ModelID
		item.TargetModelName = cand.ModelName
		item.TargetProviderName = cand.ProviderName

		indexedDim := detectIndexedVectorDimension(ctx, docEngine, tenantID, kb.ID, kb.ChunkNum)
		targetDim := resolveTargetEmbeddingDimension(ctx, cand, verifyDimension, tenantID)
		item.IndexedDimension = indexedDim
		item.TargetDimension = targetDim
		if indexedDim > 0 && targetDim > 0 && indexedDim != targetDim {
			item.Status = "dimension_mismatch"
			item.Reason = fmt.Sprintf("indexed vector dimension (%d) != target model dimension (%d)", indexedDim, targetDim)
			skippedCount++
			items = append(items, item)
			continue
		}

		item.Status = "ready"
		readyCount++
		items = append(items, item)
	}

	return &EmbdMigrationSummary{
		DryRun:  true,
		Total:   len(items),
		Ready:   readyCount,
		Skipped: skippedCount,
		Items:   items,
	}, nil
}

func migrateLegacyEmbdIDsWithDB(ctx context.Context, db *gorm.DB, docEngine engine.DocEngine, tenantID string, req MigrateEmbdIDRequest) (*EmbdMigrationSummary, error) {
	dryRun := true
	if req.DryRun != nil {
		dryRun = *req.DryRun
	}
	summary, err := inspectLegacyEmbdIDsWithDB(ctx, db, docEngine, tenantID, req.DatasetIDs, req.VerifyDimension)
	if err != nil {
		return nil, err
	}
	summary.DryRun = dryRun
	if dryRun || summary.Ready == 0 {
		return summary, nil
	}

	updated := 0
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range summary.Items {
			item := &summary.Items[i]
			if item.Status != "ready" || item.TargetModelID == "" {
				continue
			}
			res := tx.Model(&entity.Knowledgebase{}).
				Where("id = ? AND tenant_id = ?", item.DatasetID, tenantID).
				Updates(map[string]any{
					"embd_id":        item.TargetModelID,
					"tenant_embd_id": item.TargetModelID,
				})
			if res.Error != nil {
				return res.Error
			}
			item.Status = "migrated"
			updated++
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("apply embd_id migration: %w", err)
	}

	summary.Updated = updated
	summary.Ready = 0
	return summary, nil
}

func loadTenantEmbeddingCandidates(ctx context.Context, db *gorm.DB, tenantID string) ([]embeddingCandidate, map[string]embeddingCandidate, error) {
	var providers []entity.TenantModelProvider
	if err := db.WithContext(ctx).Where("tenant_id = ?", tenantID).Find(&providers).Error; err != nil {
		return nil, nil, fmt.Errorf("list tenant providers: %w", err)
	}
	provByID := make(map[string]entity.TenantModelProvider, len(providers))
	provIDs := make([]string, 0, len(providers))
	for _, p := range providers {
		provByID[p.ID] = p
		provIDs = append(provIDs, p.ID)
	}
	if len(provIDs) == 0 {
		return nil, map[string]embeddingCandidate{}, nil
	}

	var instances []entity.TenantModelInstance
	if err := db.WithContext(ctx).Where("provider_id IN ?", provIDs).Find(&instances).Error; err != nil {
		return nil, nil, fmt.Errorf("list tenant model instances: %w", err)
	}
	instByID := make(map[string]entity.TenantModelInstance, len(instances))
	for _, inst := range instances {
		instByID[inst.ID] = inst
	}

	var models []entity.TenantModel
	if err := db.WithContext(ctx).
		Where("provider_id IN ? AND status = ?", provIDs, "active").
		Find(&models).Error; err != nil {
		return nil, nil, fmt.Errorf("list tenant models: %w", err)
	}

	candidates := make([]embeddingCandidate, 0, len(models))
	byID := make(map[string]embeddingCandidate, len(models))
	for _, m := range models {
		if (m.ModelType & int(entity.ModelTypeEmbedding)) == 0 {
			continue
		}
		prov := provByID[m.ProviderID]
		inst := instByID[m.InstanceID]
		cand := embeddingCandidate{
			ModelID:      m.ID,
			ModelName:    strings.TrimSpace(m.ModelName),
			InstanceName: strings.TrimSpace(inst.InstanceName),
			ProviderName: strings.TrimSpace(prov.ProviderName),
			Dimension:    extractDimensionFromExtra(m.Extra),
		}
		candidates = append(candidates, cand)
		byID[cand.ModelID] = cand
	}
	return candidates, byID, nil
}

func matchLegacyEmbdCandidate(embdID, tenantEmbdID string, candidates []embeddingCandidate) []embeddingCandidate {
	if tenantEmbdID != "" {
		for _, cand := range candidates {
			if cand.ModelID == tenantEmbdID {
				return []embeddingCandidate{cand}
			}
		}
	}
	raw := strings.TrimSpace(embdID)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, "@")
	switch len(parts) {
	case 3:
		name, inst, prov := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2])
		var exact []embeddingCandidate
		for _, c := range candidates {
			if strings.EqualFold(c.ModelName, name) && strings.EqualFold(c.ProviderName, prov) &&
				(inst == "" || strings.EqualFold(c.InstanceName, inst)) {
				exact = append(exact, c)
			}
		}
		return exact
	case 2:
		name, prov := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		var matched []embeddingCandidate
		for _, c := range candidates {
			if strings.EqualFold(c.ModelName, name) && strings.EqualFold(c.ProviderName, prov) {
				matched = append(matched, c)
			}
		}
		return matched
	default:
		var matched []embeddingCandidate
		for _, c := range candidates {
			if strings.EqualFold(c.ModelName, raw) {
				matched = append(matched, c)
			}
		}
		return matched
	}
}

func extractDimensionFromExtra(raw string) int {
	if strings.TrimSpace(raw) == "" {
		return 0
	}
	var extra map[string]any
	if err := json.Unmarshal([]byte(raw), &extra); err != nil {
		return 0
	}
	for _, key := range []string{"dimension", "embedding_dimension", "vector_size", "dim"} {
		if n, ok := common.GetInt(extra[key]); ok && n > 0 {
			return n
		}
	}
	return 0
}

func detectIndexedVectorDimension(ctx context.Context, docEngine engine.DocEngine, tenantID, kbID string, chunkNum int64) int {
	if docEngine == nil || chunkNum <= 0 {
		return 0
	}
	indexName := fmt.Sprintf("ragflow_%s", tenantID)
	res, err := docEngine.Search(ctx, &types.SearchRequest{
		IndexNames:         []string{indexName},
		KbIDs:              []string{kbID},
		Limit:              1,
		IncludeUnavailable: true,
	})
	if err != nil || res == nil || len(res.Chunks) == 0 {
		return 0
	}
	for k := range res.Chunks[0] {
		if strings.HasPrefix(k, "q_") && strings.HasSuffix(k, "_vec") {
			mid := strings.TrimSuffix(strings.TrimPrefix(k, "q_"), "_vec")
			if dim, convErr := strconv.Atoi(mid); convErr == nil && dim > 0 {
				return dim
			}
		}
	}
	return 0
}

func resolveTargetEmbeddingDimension(ctx context.Context, cand embeddingCandidate, verify bool, tenantID string) int {
	if cand.Dimension > 0 && !verify {
		return cand.Dimension
	}
	if !verify {
		return cand.Dimension
	}
	factory := service.NewModelFactory()
	emb, err := factory.NewEmbeddingModel(permission.WithTenantID(ctx, tenantID), cand.ModelID)
	if err != nil || emb == nil {
		return cand.Dimension
	}
	vecs, err := emb.Embed(ctx, modelModule.EmbedRequest{Texts: []string{"dimension_probe"}}, nil, nil)
	if err != nil || len(vecs) == 0 || len(vecs[0].Embedding) == 0 {
		return cand.Dimension
	}
	return len(vecs[0].Embedding)
}
