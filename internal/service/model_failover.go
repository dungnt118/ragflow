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
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"ragflow/internal/agent/component"
	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/engine/kvrocks"
	"ragflow/internal/entity"
	modelModule "ragflow/internal/entity/models"
	"ragflow/internal/permission"
	"ragflow/internal/service/nlp"
)

const (
	defaultOSSFailoverCooldownSeconds = 60
	minOSSFailoverCooldownSeconds     = 5
	maxOSSFailoverCooldownSeconds     = 3600

	ossFailoverCfgPrefix   = "ragflow:oss_failover:cfg:v1:"
	ossFailoverCBPrefix    = "ragflow:oss_failover:cb:v1:"
	ossFailoverStatsPrefix = "ragflow:oss_failover:stats:v1:"
)

// OSSFailoverConfig holds per-tenant ordered backup model ID lists per model type
// and the circuit-breaker cooldown window.
type OSSFailoverConfig struct {
	Chat            []string `json:"chat"`
	Embedding       []string `json:"embedding"`
	Rerank          []string `json:"rerank"`
	CooldownSeconds int      `json:"cooldown_seconds"`
}

// TrippedModelState describes a model temporarily bypassed by the circuit breaker.
type TrippedModelState struct {
	ModelID      string `json:"model_id"`
	Reason       string `json:"reason"`
	TrippedAt    int64  `json:"tripped_at"`
	ExpiresAt    int64  `json:"expires_at"`
	RemainingSec int64  `json:"remaining_seconds"`
}

// OSSFailoverStats tracks cumulative failover activations for a tenant.
type OSSFailoverStats struct {
	FailoverCount  int64  `json:"failover_count"`
	LastFailoverAt int64  `json:"last_failover_at,omitempty"`
	LastFromModel  string `json:"last_from_model,omitempty"`
	LastToModel    string `json:"last_to_model,omitempty"`
}

// OSSFailoverStatus is returned by GET /api/v1/models/failover.
type OSSFailoverStatus struct {
	Config  OSSFailoverConfig   `json:"config"`
	Tripped []TrippedModelState `json:"tripped"`
	Stats   OSSFailoverStats    `json:"stats"`
}

type ossBreakerRecord struct {
	ModelID   string `json:"model_id"`
	Reason    string `json:"reason"`
	TrippedAt int64  `json:"tripped_at"`
	ExpiresAt int64  `json:"expires_at"`
}

// OSSModelFailoverManager coordinates tenant-scoped model fallback chains and
// circuit breakers in open-source builds, backed by Kvrocks with an in-memory
// fallback store for uninitialized/unit-test environments.
type OSSModelFailoverManager struct {
	kvFn func() *kvrocks.Client

	mu      sync.RWMutex
	configs map[string]OSSFailoverConfig
	tripped map[string]ossBreakerRecord
	stats   map[string]OSSFailoverStats
}

var defaultOSSModelFailover = NewOSSModelFailoverManager(kvrocks.Get)

// DefaultOSSModelFailover returns the process-wide OSS failover manager.
func DefaultOSSModelFailover() *OSSModelFailoverManager {
	return defaultOSSModelFailover
}

// NewOSSModelFailoverManager constructs an OSSModelFailoverManager with the
// given Kvrocks accessor (nil uses in-memory storage only).
func NewOSSModelFailoverManager(kvFn func() *kvrocks.Client) *OSSModelFailoverManager {
	if kvFn == nil {
		kvFn = func() *kvrocks.Client { return nil }
	}
	return &OSSModelFailoverManager{
		kvFn:    kvFn,
		configs: make(map[string]OSSFailoverConfig),
		tripped: make(map[string]ossBreakerRecord),
		stats:   make(map[string]OSSFailoverStats),
	}
}

func normalizeFailoverConfig(cfg OSSFailoverConfig) OSSFailoverConfig {
	normalizeIDs := func(in []string) []string {
		out := make([]string, 0, len(in))
		seen := make(map[string]struct{}, len(in))
		for _, id := range in {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, id)
		}
		return out
	}
	cfg.Chat = normalizeIDs(cfg.Chat)
	cfg.Embedding = normalizeIDs(cfg.Embedding)
	cfg.Rerank = normalizeIDs(cfg.Rerank)
	if cfg.CooldownSeconds <= 0 {
		cfg.CooldownSeconds = defaultOSSFailoverCooldownSeconds
	}
	if cfg.CooldownSeconds < minOSSFailoverCooldownSeconds {
		cfg.CooldownSeconds = minOSSFailoverCooldownSeconds
	}
	if cfg.CooldownSeconds > maxOSSFailoverCooldownSeconds {
		cfg.CooldownSeconds = maxOSSFailoverCooldownSeconds
	}
	return cfg
}

func (m *OSSModelFailoverManager) kvClient() *kvrocks.Client {
	if m == nil || m.kvFn == nil {
		return nil
	}
	return m.kvFn()
}

// GetConfig returns the normalized failover chain config for tenantID.
func (m *OSSModelFailoverManager) GetConfig(ctx context.Context, tenantID string) OSSFailoverConfig {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return normalizeFailoverConfig(OSSFailoverConfig{})
	}
	if kv := m.kvClient(); kv != nil {
		var cfg OSSFailoverConfig
		if kv.GetObj(ctx, ossFailoverCfgPrefix+tenantID, &cfg) {
			return normalizeFailoverConfig(cfg)
		}
	}
	m.mu.RLock()
	cfg, ok := m.configs[tenantID]
	m.mu.RUnlock()
	if !ok {
		return normalizeFailoverConfig(OSSFailoverConfig{})
	}
	return normalizeFailoverConfig(cfg)
}

// SaveConfig validates and stores the tenant failover configuration. When dao.DB
// is initialized, every configured model ID is verified to belong to tenantID
// with matching ModelType capability.
func (m *OSSModelFailoverManager) SaveConfig(ctx context.Context, tenantID string, cfg OSSFailoverConfig) (OSSFailoverConfig, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return OSSFailoverConfig{}, fmt.Errorf("tenant_id is required")
	}
	cfg = normalizeFailoverConfig(cfg)
	if dao.DB != nil {
		checks := []struct {
			modelType entity.ModelType
			ids       []string
			label     string
		}{
			{entity.ModelTypeChat, cfg.Chat, "chat"},
			{entity.ModelTypeEmbedding, cfg.Embedding, "embedding"},
			{entity.ModelTypeRerank, cfg.Rerank, "rerank"},
		}
		for _, chk := range checks {
			for _, id := range chk.ids {
				if err := validateTenantOwnedModel(ctx, tenantID, id, chk.modelType); err != nil {
					return OSSFailoverConfig{}, fmt.Errorf("failover.%s model %q: %w", chk.label, id, err)
				}
			}
		}
	}
	m.mu.Lock()
	m.configs[tenantID] = cfg
	m.mu.Unlock()

	if kv := m.kvClient(); kv != nil {
		_ = kv.SetObj(ctx, ossFailoverCfgPrefix+tenantID, cfg, 0)
	}
	return cfg, nil
}

func validateTenantOwnedModel(ctx context.Context, tenantID, modelID string, wantType entity.ModelType) error {
	var tm entity.TenantModel
	if err := dao.DB.WithContext(ctx).Where("id = ?", modelID).Take(&tm).Error; err != nil {
		return fmt.Errorf("model not found: %w", err)
	}
	var prov entity.TenantModelProvider
	if err := dao.DB.WithContext(ctx).Where("id = ?", tm.ProviderID).Take(&prov).Error; err != nil {
		return fmt.Errorf("provider not found: %w", err)
	}
	if strings.TrimSpace(prov.TenantID) != tenantID {
		return fmt.Errorf("does not belong to tenant %s", tenantID)
	}
	if tm.Status != "active" {
		return fmt.Errorf("model status is %q, expected active", tm.Status)
	}
	if wantType != 0 && (tm.ModelType&int(wantType)) == 0 {
		return fmt.Errorf("model does not support capability %s", wantType.String())
	}
	return nil
}

// GetFallbackChain returns deduplicated backup model IDs for (tenantID, modelType),
// combining optional per-model extra["fallback_model_ids"] with the tenant config
// and excluding primaryModelID.
func (m *OSSModelFailoverManager) GetFallbackChain(ctx context.Context, tenantID string, modelType entity.ModelType, primaryModelID string) []string {
	if m == nil {
		return nil
	}
	tenantID = strings.TrimSpace(tenantID)
	primaryModelID = strings.TrimSpace(primaryModelID)
	if tenantID == "" {
		return nil
	}

	var raw []string
	if primaryModelID != "" && dao.DB != nil {
		var tm entity.TenantModel
		if err := dao.DB.WithContext(ctx).Where("id = ?", primaryModelID).Take(&tm).Error; err == nil && strings.TrimSpace(tm.Extra) != "" {
			var extra map[string]any
			if json.Unmarshal([]byte(tm.Extra), &extra) == nil {
				if fbRaw, ok := extra["fallback_model_ids"].([]any); ok {
					for _, item := range fbRaw {
						if s, ok := item.(string); ok {
							raw = append(raw, s)
						}
					}
				}
			}
		}
	}

	cfg := m.GetConfig(ctx, tenantID)
	switch modelType {
	case entity.ModelTypeChat:
		raw = append(raw, cfg.Chat...)
	case entity.ModelTypeEmbedding:
		raw = append(raw, cfg.Embedding...)
	case entity.ModelTypeRerank:
		raw = append(raw, cfg.Rerank...)
	}

	out := make([]string, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, id := range raw {
		id = strings.TrimSpace(id)
		if id == "" || (primaryModelID != "" && id == primaryModelID) {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func breakerKey(tenantID, modelID string) string {
	return ossFailoverCBPrefix + tenantID + ":" + modelID
}

func truncateFailoverReason(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes])
}

// MarkTripped trips the circuit breaker for (tenantID, modelID) for the configured cooldown.
func (m *OSSModelFailoverManager) MarkTripped(ctx context.Context, tenantID, modelID string, err error) {
	if m == nil {
		return
	}
	tenantID = strings.TrimSpace(tenantID)
	modelID = strings.TrimSpace(modelID)
	if tenantID == "" || modelID == "" {
		return
	}
	cfg := m.GetConfig(ctx, tenantID)
	cooldown := time.Duration(cfg.CooldownSeconds) * time.Second
	now := time.Now()
	reason := ""
	if err != nil {
		reason = truncateFailoverReason(err.Error(), 240)
	}
	rec := ossBreakerRecord{
		ModelID:   modelID,
		Reason:    reason,
		TrippedAt: now.Unix(),
		ExpiresAt: now.Add(cooldown).Unix(),
	}

	m.mu.Lock()
	m.tripped[breakerKey(tenantID, modelID)] = rec
	m.mu.Unlock()

	if kv := m.kvClient(); kv != nil {
		_ = kv.SetObj(ctx, breakerKey(tenantID, modelID), rec, cooldown)
	}
}

// IsTripped reports whether modelID is currently bypassed by the circuit breaker.
func (m *OSSModelFailoverManager) IsTripped(ctx context.Context, tenantID, modelID string) bool {
	if m == nil {
		return false
	}
	tenantID = strings.TrimSpace(tenantID)
	modelID = strings.TrimSpace(modelID)
	if tenantID == "" || modelID == "" {
		return false
	}
	nowUnix := time.Now().Unix()
	key := breakerKey(tenantID, modelID)
	if kv := m.kvClient(); kv != nil {
		var rec ossBreakerRecord
		if kv.GetObj(ctx, key, &rec) {
			return rec.ExpiresAt > nowUnix
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.tripped[key]
	if !ok {
		return false
	}
	if rec.ExpiresAt <= nowUnix {
		delete(m.tripped, key)
		return false
	}
	return true
}

// ResetCircuitBreakers clears all tripped circuit breakers for tenantID.
func (m *OSSModelFailoverManager) ResetCircuitBreakers(ctx context.Context, tenantID string) int {
	if m == nil {
		return 0
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return 0
	}
	prefix := ossFailoverCBPrefix + tenantID + ":"
	cleared := 0

	m.mu.Lock()
	for k := range m.tripped {
		if strings.HasPrefix(k, prefix) {
			delete(m.tripped, k)
			cleared++
		}
	}
	m.mu.Unlock()

	if kv := m.kvClient(); kv != nil {
		if rc := kv.GetClient(); rc != nil {
			var cursor uint64
			var keys []string
			for {
				batch, next, scanErr := rc.Scan(ctx, cursor, prefix+"*", 100).Result()
				if scanErr != nil {
					break
				}
				keys = append(keys, batch...)
				cursor = next
				if cursor == 0 {
					break
				}
			}
			if len(keys) > 0 {
				_ = kv.DeleteMany(ctx, keys...)
				if len(keys) > cleared {
					cleared = len(keys)
				}
			}
		}
	}
	return cleared
}

// RecordFailoverEvent increments failover counters for tenantID.
func (m *OSSModelFailoverManager) RecordFailoverEvent(ctx context.Context, tenantID, fromModel, toModel string) {
	if m == nil {
		return
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return
	}
	m.mu.Lock()
	st := m.stats[tenantID]
	if kv := m.kvClient(); kv != nil && st.FailoverCount == 0 {
		var stored OSSFailoverStats
		if kv.GetObj(ctx, ossFailoverStatsPrefix+tenantID, &stored) {
			st = stored
		}
	}
	st.FailoverCount++
	st.LastFailoverAt = time.Now().Unix()
	st.LastFromModel = fromModel
	st.LastToModel = toModel
	m.stats[tenantID] = st
	m.mu.Unlock()

	if kv := m.kvClient(); kv != nil {
		_ = kv.SetObj(ctx, ossFailoverStatsPrefix+tenantID, st, 0)
	}
}

// GetStatus returns the tenant's failover configuration, active tripped breakers, and stats.
func (m *OSSModelFailoverManager) GetStatus(ctx context.Context, tenantID string) OSSFailoverStatus {
	tenantID = strings.TrimSpace(tenantID)
	cfg := m.GetConfig(ctx, tenantID)
	nowUnix := time.Now().Unix()
	prefix := ossFailoverCBPrefix + tenantID + ":"

	trippedMap := make(map[string]ossBreakerRecord)
	m.mu.Lock()
	for k, rec := range m.tripped {
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		if rec.ExpiresAt <= nowUnix {
			delete(m.tripped, k)
			continue
		}
		trippedMap[rec.ModelID] = rec
	}
	st := m.stats[tenantID]
	m.mu.Unlock()

	if kv := m.kvClient(); kv != nil {
		if rc := kv.GetClient(); rc != nil {
			var cursor uint64
			for {
				keys, next, scanErr := rc.Scan(ctx, cursor, prefix+"*", 100).Result()
				if scanErr != nil {
					break
				}
				for _, k := range keys {
					var rec ossBreakerRecord
					if kv.GetObj(ctx, k, &rec) && rec.ExpiresAt > nowUnix {
						trippedMap[rec.ModelID] = rec
					}
				}
				cursor = next
				if cursor == 0 {
					break
				}
			}
		}
		var storedStats OSSFailoverStats
		if kv.GetObj(ctx, ossFailoverStatsPrefix+tenantID, &storedStats) {
			if storedStats.FailoverCount > st.FailoverCount {
				st = storedStats
			}
		}
	}

	tripped := make([]TrippedModelState, 0, len(trippedMap))
	for _, rec := range trippedMap {
		rem := rec.ExpiresAt - nowUnix
		if rem < 0 {
			rem = 0
		}
		tripped = append(tripped, TrippedModelState{
			ModelID:      rec.ModelID,
			Reason:       rec.Reason,
			TrippedAt:    rec.TrippedAt,
			ExpiresAt:    rec.ExpiresAt,
			RemainingSec: rem,
		})
	}
	slices.SortFunc(tripped, func(a, b TrippedModelState) int {
		return strings.Compare(a.ModelID, b.ModelID)
	})
	return OSSFailoverStatus{
		Config:  cfg,
		Tripped: tripped,
		Stats:   st,
	}
}

// ShouldFailoverModelError reports whether err indicates a provider/account/transport
// outage that warrants failing over to a backup model (401/402/403/408/429/5xx/network).
// Request-level rejections (e.g. 400 invalid argument) and caller cancellations
// do not trigger failover.
func ShouldFailoverModelError(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, common.ErrTokenBudget) {
		return false
	}
	if modelModule.IsRequestRejected(err) {
		return false
	}
	var statusErr *modelModule.APIStatusError
	if errors.As(err, &statusErr) {
		s := statusErr.Status
		return s == http.StatusUnauthorized ||
			s == http.StatusPaymentRequired ||
			s == http.StatusForbidden ||
			s == http.StatusRequestTimeout ||
			s == http.StatusTooManyRequests ||
			s >= http.StatusInternalServerError
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, token := range []string{
		"402", "payment required", "insufficient balance", "insufficient_quota",
		"429", "rate limit", "too many requests",
		"status 500", "status 502", "status 503", "status 504",
		"http 500", "http 502", "http 503", "http 504",
		"connection reset", "connection refused", "unexpected eof", "i/o timeout",
	} {
		if strings.Contains(msg, token) {
			return true
		}
	}
	return false
}

// InvokeWithOSSFailover executes a non-group model invocation against the primary
// target and fails over sequentially across the tenant's configured backup chain
// on failover-worthy errors. When primaryRef is a gp- group reference, it runs
// resolvePrimary + invoke once so dao.InvokeWithGroupFailover retains full ownership.
func InvokeWithOSSFailover[T any](
	ctx context.Context,
	tenantID string,
	modelType entity.ModelType,
	primaryRef string,
	resolvePrimary func(context.Context) (T, error),
	resolveByRef func(context.Context, string) (T, error),
	invoke func(context.Context, T) error,
	getModelID func(T) string,
	canRetry func(error) bool,
) error {
	return invokeWithOSSFailoverUsing(defaultOSSModelFailover, ctx, tenantID, modelType, primaryRef, resolvePrimary, resolveByRef, invoke, getModelID, canRetry)
}

func invokeWithOSSFailoverUsing[T any](
	mgr *OSSModelFailoverManager,
	ctx context.Context,
	tenantID string,
	modelType entity.ModelType,
	primaryRef string,
	resolvePrimary func(context.Context) (T, error),
	resolveByRef func(context.Context, string) (T, error),
	invoke func(context.Context, T) error,
	getModelID func(T) string,
	canRetry func(error) bool,
) error {
	if resolvePrimary == nil {
		return fmt.Errorf("oss failover: resolvePrimary is required")
	}
	if _, isGroup := common.ParseGroupModelRef(primaryRef); isGroup || mgr == nil || strings.TrimSpace(tenantID) == "" || resolveByRef == nil {
		m, err := resolvePrimary(ctx)
		if err != nil {
			return err
		}
		return invoke(ctx, m)
	}

	primaryModel, err := resolvePrimary(ctx)
	if err != nil {
		// If resolving the configured primary fails (e.g., disabled), attempt backups directly.
		backups := mgr.GetFallbackChain(ctx, tenantID, modelType, strings.TrimSpace(primaryRef))
		for _, backupID := range backups {
			bm, berr := resolveByRef(ctx, backupID)
			if berr != nil {
				continue
			}
			callCtx := common.WithModelUsageMeta(ctx, common.ModelUsageMeta{FailoverFromModelID: strings.TrimSpace(primaryRef)})
			if callErr := invoke(callCtx, bm); callErr == nil {
				mgr.RecordFailoverEvent(ctx, tenantID, strings.TrimSpace(primaryRef), backupID)
				return nil
			}
		}
		return err
	}

	primaryID := ""
	if getModelID != nil {
		primaryID = strings.TrimSpace(getModelID(primaryModel))
	}
	if primaryID == "" {
		primaryID = strings.TrimSpace(primaryRef)
	}

	backups := mgr.GetFallbackChain(ctx, tenantID, modelType, primaryID)
	if len(backups) == 0 {
		return invoke(ctx, primaryModel)
	}

	type attempt struct {
		isPrimary bool
		ref       string
		prebuilt  T
		hasPre    bool
	}

	var untrippedBackups []attempt
	var trippedBackups []attempt
	for _, b := range backups {
		if mgr.IsTripped(ctx, tenantID, b) {
			trippedBackups = append(trippedBackups, attempt{ref: b})
		} else {
			untrippedBackups = append(untrippedBackups, attempt{ref: b})
		}
	}

	primaryAttempt := attempt{isPrimary: true, ref: primaryID, prebuilt: primaryModel, hasPre: true}
	var order []attempt
	primaryTripped := primaryID != "" && mgr.IsTripped(ctx, tenantID, primaryID)
	if primaryTripped && len(untrippedBackups) > 0 {
		order = append(order, untrippedBackups...)
		order = append(order, primaryAttempt)
		order = append(order, trippedBackups...)
	} else {
		order = append(order, primaryAttempt)
		order = append(order, untrippedBackups...)
		order = append(order, trippedBackups...)
	}

	var lastErr error
	for idx, item := range order {
		if ctx.Err() != nil {
			if lastErr != nil {
				return lastErr
			}
			return ctx.Err()
		}
		var target T
		if item.hasPre {
			target = item.prebuilt
		} else {
			var rerr error
			target, rerr = resolveByRef(ctx, item.ref)
			if rerr != nil {
				lastErr = rerr
				continue
			}
		}
		callCtx := ctx
		if !item.isPrimary && primaryID != "" {
			callCtx = common.WithModelUsageMeta(ctx, common.ModelUsageMeta{
				FailoverFromModelID: primaryID,
			})
		}
		invErr := invoke(callCtx, target)
		if invErr == nil {
			if !item.isPrimary {
				mgr.RecordFailoverEvent(ctx, tenantID, primaryID, item.ref)
				common.WarnCtx(ctx, "oss failover succeeded on backup model",
					zap.String("tenant_id", tenantID),
					zap.String("model_type", modelType.String()),
					zap.String("from_model", primaryID),
					zap.String("to_model", item.ref))
			}
			return nil
		}
		lastErr = invErr
		if canRetry != nil && !canRetry(invErr) {
			return invErr
		}
		if !ShouldFailoverModelError(invErr) {
			return invErr
		}
		triedID := item.ref
		if getModelID != nil {
			if id := strings.TrimSpace(getModelID(target)); id != "" {
				triedID = id
			}
		}
		mgr.MarkTripped(ctx, tenantID, triedID, invErr)
		if idx+1 < len(order) {
			common.WarnCtx(ctx, "oss failover tripping failed model and retrying backup",
				zap.String("tenant_id", tenantID),
				zap.String("model_type", modelType.String()),
				zap.String("failed_model", triedID),
				zap.String("next_model", order[idx+1].ref),
				zap.Error(invErr))
		}
	}
	return lastErr
}

func isRerankOwnershipOrPermissionError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, permission.ErrPermissionDenied) ||
		errors.Is(err, permission.ErrMembershipNotFound) ||
		errors.Is(err, permission.ErrResourceNotFound) ||
		errors.Is(err, permission.ErrUnauthenticated) {
		return true
	}
	return strings.Contains(err.Error(), "can use only its owner's model configuration")
}

// ResolveRerankModelBestEffort resolves rerankRef (trying OSS rerank backups
// if primary resolution fails) and degrades to nil with a warning instead of
// aborting retrieval when rerank configuration is unavailable. Authorization
// and tenant-ownership errors are still returned to callers verbatim.
func ResolveRerankModelBestEffort(ctx context.Context, factory *ModelFactory, tenantID, rerankRef string) (*modelModule.RerankModel, error) {
	rerankRef = strings.TrimSpace(rerankRef)
	if rerankRef == "" || factory == nil {
		return nil, nil
	}
	modelCtx := permission.WithTenantID(ctx, tenantID)
	m, err := factory.NewRerankModel(modelCtx, rerankRef)
	if err == nil && m != nil {
		return m, nil
	}
	if isRerankOwnershipOrPermissionError(err) {
		return nil, err
	}
	if _, isGroup := common.ParseGroupModelRef(rerankRef); !isGroup && strings.TrimSpace(tenantID) != "" {
		mgr := DefaultOSSModelFailover()
		for _, backupID := range mgr.GetFallbackChain(ctx, tenantID, entity.ModelTypeRerank, rerankRef) {
			if bm, berr := factory.NewRerankModel(modelCtx, backupID); berr == nil && bm != nil {
				mgr.RecordFailoverEvent(ctx, tenantID, rerankRef, backupID)
				common.WarnCtx(ctx, "rerank primary unavailable; using OSS backup rerank model",
					zap.String("primary", rerankRef), zap.String("backup", backupID), zap.Error(err))
				return bm, nil
			}
		}
	}
	common.WarnCtx(ctx, "rerank model unavailable; degrading gracefully to hybrid RRF score",
		zap.String("rerank_ref", rerankRef), zap.Error(err))
	return nil, nil
}

// ExecuteRetrievalWithFailoverAndRerankDegrade runs retrieval with OSS embedding
// failover (for non-group embedding refs) and graceful rerank degradation: if
// rerank fails with nlp.ErrRerankModelSide, configured OSS rerank backups are
// tried first before safely degrading to hybrid RRF scoring (nil rerank).
func ExecuteRetrievalWithFailoverAndRerankDegrade[T any](
	ctx context.Context,
	embTenantID, embRef, rerankTenantID, rerankRef string,
	factory *ModelFactory,
	initialEmb *modelModule.EmbeddingModel,
	initialRerank *modelModule.RerankModel,
	resolveEmb func(context.Context, string) (*modelModule.EmbeddingModel, error),
	runRetrieval func(context.Context, *modelModule.EmbeddingModel, *modelModule.RerankModel) (T, error),
) (T, error) {
	var zero T
	runWithRerank := func(callCtx context.Context, emb *modelModule.EmbeddingModel) (T, error) {
		res, err := runRetrieval(callCtx, emb, initialRerank)
		if err == nil || !errors.Is(err, nlp.ErrRerankModelSide) {
			return res, err
		}
		mgr := DefaultOSSModelFailover()
		failedID := strings.TrimSpace(rerankRef)
		if initialRerank != nil && strings.TrimSpace(initialRerank.ModelID) != "" {
			failedID = strings.TrimSpace(initialRerank.ModelID)
		}
		if strings.TrimSpace(rerankTenantID) != "" && failedID != "" {
			mgr.MarkTripped(callCtx, rerankTenantID, failedID, err)
			if factory != nil {
				for _, backupID := range mgr.GetFallbackChain(callCtx, rerankTenantID, entity.ModelTypeRerank, failedID) {
					bm, rerr := factory.NewRerankModel(permission.WithTenantID(callCtx, rerankTenantID), backupID)
					if rerr != nil || bm == nil {
						continue
					}
					backupCtx := common.WithModelUsageMeta(callCtx, common.ModelUsageMeta{FailoverFromModelID: failedID})
					res, berr := runRetrieval(backupCtx, emb, bm)
					if berr == nil {
						mgr.RecordFailoverEvent(callCtx, rerankTenantID, failedID, backupID)
						common.WarnCtx(callCtx, "rerank failover succeeded on backup model",
							zap.String("from_model", failedID), zap.String("to_model", backupID))
						return res, nil
					}
					if errors.Is(berr, nlp.ErrRerankModelSide) {
						mgr.MarkTripped(callCtx, rerankTenantID, backupID, berr)
					}
				}
			}
		}
		common.WarnCtx(callCtx, "rerank invocation failed; degrading gracefully to hybrid RRF score",
			zap.String("rerank_ref", rerankRef), zap.Error(err))
		return runRetrieval(callCtx, emb, nil)
	}

	if _, isGroup := common.ParseGroupModelRef(embRef); isGroup || strings.TrimSpace(embTenantID) == "" || resolveEmb == nil {
		return runWithRerank(ctx, initialEmb)
	}

	var out T
	invErr := InvokeWithOSSFailover(ctx, embTenantID, entity.ModelTypeEmbedding, embRef,
		func(context.Context) (*modelModule.EmbeddingModel, error) {
			if initialEmb != nil {
				return initialEmb, nil
			}
			if strings.TrimSpace(embRef) == "" {
				return nil, nil
			}
			return resolveEmb(ctx, embRef)
		},
		resolveEmb,
		func(callCtx context.Context, emb *modelModule.EmbeddingModel) error {
			r, err := runWithRerank(callCtx, emb)
			if err != nil {
				return err
			}
			out = r
			return nil
		},
		func(m *modelModule.EmbeddingModel) string {
			if m == nil {
				return ""
			}
			return m.ModelID
		},
		func(err error) bool {
			return errors.Is(err, nlp.ErrEmbeddingModelSide) || ShouldFailoverModelError(err)
		})
	if invErr != nil {
		return zero, invErr
	}
	return out, nil
}

func init() {
	component.RegisterOSSFailoverHooks(
		func(ctx context.Context, tenantID, primaryModelID, _ string) (bool, []component.OSSFallbackCandidate) {
			mgr := DefaultOSSModelFailover()
			primaryTripped := primaryModelID != "" && mgr.IsTripped(ctx, tenantID, primaryModelID)
			ids := mgr.GetFallbackChain(ctx, tenantID, entity.ModelTypeChat, primaryModelID)
			if len(ids) == 0 {
				return primaryTripped, nil
			}
			factory := NewModelFactory()
			modelCtx := permission.WithTenantID(ctx, tenantID)
			out := make([]component.OSSFallbackCandidate, 0, len(ids))
			for _, id := range ids {
				target, err := factory.resolveConfig(modelCtx, entity.ModelTypeChat, id)
				if err != nil || target == nil {
					continue
				}
				apiKey := ""
				baseURL := ""
				if target.APIConfig != nil {
					if target.APIConfig.ApiKey != nil {
						apiKey = *target.APIConfig.ApiKey
					}
					if target.APIConfig.BaseURL != nil {
						baseURL = *target.APIConfig.BaseURL
					}
				}
				out = append(out, component.OSSFallbackCandidate{
					ModelID:   target.ModelID,
					ModelName: target.ModelName,
					Driver:    target.ProviderName,
					APIKey:    apiKey,
					BaseURL:   baseURL,
					Tripped:   mgr.IsTripped(ctx, tenantID, target.ModelID),
				})
			}
			return primaryTripped, out
		},
		func(ctx context.Context, tenantID, failedModelID string, err error) {
			if ShouldFailoverModelError(err) {
				DefaultOSSModelFailover().MarkTripped(ctx, tenantID, failedModelID, err)
				DefaultOSSModelFailover().RecordFailoverEvent(ctx, tenantID, failedModelID, "agent_fallback")
			}
		},
	)
}
