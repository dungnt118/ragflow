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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"ragflow/internal/common"
	"ragflow/internal/engine/kvrocks"
)

const (
	defaultT0CacheTTLSeconds = 300
	t0CacheKeyPrefix         = "ragflow:t0cache:v1:"
	t0CacheEpochPrefix       = "ragflow:t0cache:epoch:v1:"
	t0CacheHitsKeyPrefix     = "ragflow:t0cache:hits:v1:"
	t0CacheMissKeyPrefix     = "ragflow:t0cache:misses:v1:"
)

// T0CacheKeyInput carries all dimensions needed to scope a cached response so
// no cross-tenant, cross-KB-version, cross-metadata-scope, or cross-config leak
// can ever occur.
type T0CacheKeyInput struct {
	TenantID         string
	AppType          string
	AppID            string
	ReleaseVersionID string
	KBStateTokens    []string
	ScopeParts       []string
	Query            string
}

// T0CacheEntry is the serialized response stored in T0 Kvrocks cache.
type T0CacheEntry struct {
	Answer     string                 `json:"answer"`
	Reference  map[string]interface{} `json:"reference,omitempty"`
	Attachment map[string]interface{} `json:"attachment,omitempty"`
	CreatedAt  float64                `json:"created_at"`
	CachedAt   int64                  `json:"cached_at"`
}

// T0CacheStats reports cache configuration and hit/miss counters for a tenant.
type T0CacheStats struct {
	Enabled    bool    `json:"enabled"`
	TTLSeconds int     `json:"ttl_seconds"`
	Hits       int64   `json:"hits"`
	Misses     int64   `json:"misses"`
	HitRate    float64 `json:"hit_rate"`
}

type t0MemEntry struct {
	entry     T0CacheEntry
	expiresAt time.Time
}

// T0CacheService implements a Kvrocks-backed scoped semantic/exact response
// cache with O(1) epoch invalidation and an in-memory fallback for tests.
type T0CacheService struct {
	kvFn func() *kvrocks.Client

	mu     sync.RWMutex
	mem    map[string]t0MemEntry
	epochs map[string]int64
	hits   map[string]int64
	misses map[string]int64
}

var defaultT0Cache = NewT0CacheService(kvrocks.Get)

// DefaultT0Cache returns the process-wide T0 cache service.
func DefaultT0Cache() *T0CacheService {
	return defaultT0Cache
}

// NewT0CacheService constructs a T0CacheService using kvFn (nil => in-memory only).
func NewT0CacheService(kvFn func() *kvrocks.Client) *T0CacheService {
	if kvFn == nil {
		kvFn = func() *kvrocks.Client { return nil }
	}
	return &T0CacheService{
		kvFn:   kvFn,
		mem:    make(map[string]t0MemEntry),
		epochs: make(map[string]int64),
		hits:   make(map[string]int64),
		misses: make(map[string]int64),
	}
}

func (c *T0CacheService) Enabled() bool {
	if c == nil {
		return false
	}
	if v := strings.TrimSpace(os.Getenv("RAGFLOW_T0_CACHE_ENABLED")); v != "" {
		return !strings.EqualFold(v, "false") && v != "0" && !strings.EqualFold(v, "off")
	}
	return true
}

func (c *T0CacheService) TTL() time.Duration {
	if raw := strings.TrimSpace(os.Getenv("RAGFLOW_T0_CACHE_TTL_SECONDS")); raw != "" {
		if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
			return time.Duration(secs) * time.Second
		}
	}
	return defaultT0CacheTTLSeconds * time.Second
}

func (c *T0CacheService) kvClient() *kvrocks.Client {
	if c == nil || c.kvFn == nil {
		return nil
	}
	return c.kvFn()
}

func normalizeCacheSegment(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "_"
	}
	return strings.ReplaceAll(v, ":", "_")
}

func normalizeCacheQuery(q string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(q)), " "))
}

func shortHashStrings(parts []string) string {
	cloned := append([]string(nil), parts...)
	sort.Strings(cloned)
	sum := sha256.Sum256([]byte(strings.Join(cloned, "\n")))
	return hex.EncodeToString(sum[:])[:16]
}

func fullHashString(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func (c *T0CacheService) epochForKey(ctx context.Context, epochKey string) int64 {
	if kv := c.kvClient(); kv != nil {
		if raw, err := kv.Get(ctx, epochKey); err == nil && strings.TrimSpace(raw) != "" {
			if n, perr := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); perr == nil {
				return n
			}
		}
	}
	c.mu.RLock()
	val := c.epochs[epochKey]
	c.mu.RUnlock()
	return val
}

func appEpochKey(tenantID, appType, appID string) string {
	return fmt.Sprintf("%s%s:%s:%s", t0CacheEpochPrefix,
		normalizeCacheSegment(tenantID),
		normalizeCacheSegment(appType),
		normalizeCacheSegment(appID))
}

func tenantEpochKey(tenantID string) string {
	return fmt.Sprintf("%s%s", t0CacheEpochPrefix, normalizeCacheSegment(tenantID))
}

// BuildKey constructs the normalized, version- and scope-isolated Kvrocks key:
// ragflow:t0cache:v1:<tenant_id>:<app_type>:<app_id>:<kb_versions_hash>:<scope_hash>:<sha256(normalized_query)>
func (c *T0CacheService) BuildKey(ctx context.Context, in T0CacheKeyInput) string {
	tenantSeg := normalizeCacheSegment(in.TenantID)
	appTypeSeg := normalizeCacheSegment(in.AppType)
	appIDSeg := normalizeCacheSegment(in.AppID)

	kbHash := shortHashStrings(in.KBStateTokens)

	scope := append([]string(nil), in.ScopeParts...)
	scope = append(scope,
		"tenant_epoch:"+strconv.FormatInt(c.epochForKey(ctx, tenantEpochKey(in.TenantID)), 10),
		"app_epoch:"+strconv.FormatInt(c.epochForKey(ctx, appEpochKey(in.TenantID, in.AppType, in.AppID)), 10),
	)
	if strings.TrimSpace(in.ReleaseVersionID) != "" {
		scope = append(scope, "release_version:"+strings.TrimSpace(in.ReleaseVersionID))
	}
	scopeHash := shortHashStrings(scope)
	queryHash := fullHashString(normalizeCacheQuery(in.Query))

	return fmt.Sprintf("%s%s:%s:%s:%s:%s:%s",
		t0CacheKeyPrefix, tenantSeg, appTypeSeg, appIDSeg, kbHash, scopeHash, queryHash)
}

func (c *T0CacheService) recordHit(ctx context.Context, tenantID string, hit bool) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return
	}
	c.mu.Lock()
	if hit {
		c.hits[tenantID]++
	} else {
		c.misses[tenantID]++
	}
	c.mu.Unlock()

	if kv := c.kvClient(); kv != nil {
		if hit {
			_, _ = kv.IncrBy(ctx, t0CacheHitsKeyPrefix+tenantID, 1)
		} else {
			_, _ = kv.IncrBy(ctx, t0CacheMissKeyPrefix+tenantID, 1)
		}
	}
}

// Get fetches a cached entry for key, recording hit/miss metrics against tenantID.
func (c *T0CacheService) Get(ctx context.Context, tenantID, key string) (*T0CacheEntry, bool) {
	if !c.Enabled() || strings.TrimSpace(key) == "" {
		return nil, false
	}
	if kv := c.kvClient(); kv != nil {
		raw, err := kv.Get(ctx, key)
		if err == nil && strings.TrimSpace(raw) != "" {
			var entry T0CacheEntry
			if json.Unmarshal([]byte(raw), &entry) == nil && entry.Answer != "" {
				c.recordHit(ctx, tenantID, true)
				return &entry, true
			}
		}
	}

	now := time.Now()
	c.mu.Lock()
	memItem, ok := c.mem[key]
	if ok && now.After(memItem.expiresAt) {
		delete(c.mem, key)
		ok = false
	}
	c.mu.Unlock()
	if ok && memItem.entry.Answer != "" {
		c.recordHit(ctx, tenantID, true)
		cp := memItem.entry
		return &cp, true
	}

	c.recordHit(ctx, tenantID, false)
	return nil, false
}

// Set caches a completed non-error response under key.
func (c *T0CacheService) Set(ctx context.Context, key string, entry T0CacheEntry, ttl time.Duration) {
	if !c.Enabled() || strings.TrimSpace(key) == "" {
		return
	}
	if strings.TrimSpace(entry.Answer) == "" || strings.HasPrefix(entry.Answer, "**ERROR**") {
		return
	}
	if ttl <= 0 {
		ttl = c.TTL()
	}
	if entry.CachedAt <= 0 {
		entry.CachedAt = time.Now().Unix()
	}

	c.mu.Lock()
	c.mem[key] = t0MemEntry{
		entry:     entry,
		expiresAt: time.Now().Add(ttl),
	}
	c.mu.Unlock()

	if kv := c.kvClient(); kv != nil {
		if encoded, err := json.Marshal(entry); err == nil {
			_ = kv.Set(ctx, key, string(encoded), ttl)
		}
	}
}

// FlushApp invalidates all cached entries for (tenantID, appType, appID) in O(1)
// by advancing its epoch counter and best-effort deleting matching keys.
func (c *T0CacheService) FlushApp(ctx context.Context, tenantID, appType, appID string) {
	if c == nil || strings.TrimSpace(tenantID) == "" {
		return
	}
	epKey := appEpochKey(tenantID, appType, appID)
	c.mu.Lock()
	c.epochs[epKey]++
	prefix := fmt.Sprintf("%s%s:%s:%s:", t0CacheKeyPrefix,
		normalizeCacheSegment(tenantID),
		normalizeCacheSegment(appType),
		normalizeCacheSegment(appID))
	for k := range c.mem {
		if strings.HasPrefix(k, prefix) {
			delete(c.mem, k)
		}
	}
	c.mu.Unlock()

	if kv := c.kvClient(); kv != nil {
		_, _ = kv.IncrBy(ctx, epKey, 1)
		c.deleteKeysByPattern(ctx, kv, prefix+"*")
	}
	common.InfoCtx(ctx, "t0 cache flushed for app",
		zap.String("tenant_id", tenantID),
		zap.String("app_type", appType),
		zap.String("app_id", appID))
}

// FlushTenant invalidates all T0 cache entries for tenantID via epoch bump + key scan.
func (c *T0CacheService) FlushTenant(ctx context.Context, tenantID string) {
	if c == nil || strings.TrimSpace(tenantID) == "" {
		return
	}
	epKey := tenantEpochKey(tenantID)
	c.mu.Lock()
	c.epochs[epKey]++
	prefix := fmt.Sprintf("%s%s:", t0CacheKeyPrefix, normalizeCacheSegment(tenantID))
	for k := range c.mem {
		if strings.HasPrefix(k, prefix) {
			delete(c.mem, k)
		}
	}
	c.mu.Unlock()

	if kv := c.kvClient(); kv != nil {
		_, _ = kv.IncrBy(ctx, epKey, 1)
		c.deleteKeysByPattern(ctx, kv, prefix+"*")
	}
	common.InfoCtx(ctx, "t0 cache flushed for tenant", zap.String("tenant_id", tenantID))
}

func (c *T0CacheService) deleteKeysByPattern(ctx context.Context, kv *kvrocks.Client, pattern string) {
	if kv == nil {
		return
	}
	rc := kv.GetClient()
	if rc == nil {
		return
	}
	var cursor uint64
	for {
		keys, next, err := rc.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return
		}
		if len(keys) > 0 {
			_ = kv.DeleteMany(ctx, keys...)
		}
		cursor = next
		if cursor == 0 {
			return
		}
	}
}

// Stats returns cache enablement, TTL, hits, misses, and hit rate for tenantID.
func (c *T0CacheService) Stats(ctx context.Context, tenantID string) T0CacheStats {
	tenantID = strings.TrimSpace(tenantID)
	stats := T0CacheStats{
		Enabled:    c.Enabled(),
		TTLSeconds: int(c.TTL().Seconds()),
	}
	if c == nil || tenantID == "" {
		return stats
	}
	c.mu.RLock()
	stats.Hits = c.hits[tenantID]
	stats.Misses = c.misses[tenantID]
	c.mu.RUnlock()

	if kv := c.kvClient(); kv != nil {
		if raw, err := kv.Get(ctx, t0CacheHitsKeyPrefix+tenantID); err == nil && raw != "" {
			if n, perr := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); perr == nil && n > stats.Hits {
				stats.Hits = n
			}
		}
		if raw, err := kv.Get(ctx, t0CacheMissKeyPrefix+tenantID); err == nil && raw != "" {
			if n, perr := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); perr == nil && n > stats.Misses {
				stats.Misses = n
			}
		}
	}
	total := stats.Hits + stats.Misses
	if total > 0 {
		stats.HitRate = float64(stats.Hits) / float64(total)
	}
	return stats
}
