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

package gateway

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"ragflow/internal/common"
	"ragflow/internal/engine/kvrocks"
)

const (
	EnvPublicRateLimitEnabled = "RAGFLOW_PUBLIC_RATE_LIMIT_ENABLED"
	EnvPublicRateLimitRPM     = "RAGFLOW_PUBLIC_RATE_LIMIT_RPM"
	EnvPublicRateLimitBurst   = "RAGFLOW_PUBLIC_RATE_LIMIT_BURST"

	DefaultPublicRateLimitRPM   = 60
	DefaultPublicRateLimitBurst = 20

	defaultRateLimitTimeout       = 500 * time.Millisecond
	defaultMemoryBucketMaxEntries = 10000
	defaultMemoryBucketIdleTTL    = 10 * time.Minute
	memorySweepInterval           = time.Minute
)

// PublicRateLimitConfig controls token-bucket rate limiting on public
// completion routes.
type PublicRateLimitConfig struct {
	Enabled bool
	RPM     int
	Burst   int
}

// ResolvePublicRateLimitConfig reads rate-limit settings from environment
// variables, applying safe defaults when unset or invalid.
func ResolvePublicRateLimitConfig() PublicRateLimitConfig {
	cfg := PublicRateLimitConfig{
		Enabled: true,
		RPM:     DefaultPublicRateLimitRPM,
		Burst:   DefaultPublicRateLimitBurst,
	}
	if raw, ok := os.LookupEnv(EnvPublicRateLimitEnabled); ok {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "false", "0", "off", "no":
			cfg.Enabled = false
		}
	}
	if raw, ok := os.LookupEnv(EnvPublicRateLimitRPM); ok {
		if v, err := strconv.Atoi(strings.TrimSpace(raw)); err == nil && v > 0 {
			cfg.RPM = v
		}
	}
	if raw, ok := os.LookupEnv(EnvPublicRateLimitBurst); ok {
		if v, err := strconv.Atoi(strings.TrimSpace(raw)); err == nil && v > 0 {
			cfg.Burst = v
		}
	}
	return cfg
}

type tokenBucketEvaluator interface {
	EvalTokenBucketStrict(ctx context.Context, key string, capacity, rate float64) (bool, error)
}

var _ tokenBucketEvaluator = (*kvrocks.Client)(nil)

func defaultKvrocksEvaluator() tokenBucketEvaluator {
	if rdb := kvrocks.Get(); rdb != nil {
		return rdb
	}
	return nil
}

// PublicCompletionRateLimitMiddleware enforces a per-(route_group, resource_id,
// client_ip) token bucket using Kvrocks EvalTokenBucketStrict with a 500ms
// timeout and automatic fallback to a bounded thread-safe in-memory limiter.
// Client IP is always derived via Gin's TrustedProxies-aware c.ClientIP().
func PublicCompletionRateLimitMiddleware(scope string) gin.HandlerFunc {
	fallback := newMemoryTokenBucketLimiter(defaultMemoryBucketMaxEntries, defaultMemoryBucketIdleTTL, time.Now)
	return newPublicCompletionRateLimitMiddleware(scope, defaultKvrocksEvaluator, fallback)
}

func newPublicCompletionRateLimitMiddleware(
	scope string,
	getEval func() tokenBucketEvaluator,
	fallback *memoryTokenBucketLimiter,
) gin.HandlerFunc {
	normalizedScope := strings.TrimSpace(scope)
	if normalizedScope == "" {
		normalizedScope = "public"
	}
	if fallback == nil {
		fallback = newMemoryTokenBucketLimiter(defaultMemoryBucketMaxEntries, defaultMemoryBucketIdleTTL, time.Now)
	}
	return func(c *gin.Context) {
		cfg := ResolvePublicRateLimitConfig()
		if !cfg.Enabled {
			c.Next()
			return
		}

		ratePerSec := float64(cfg.RPM) / 60.0
		capacity := float64(cfg.Burst)
		resourceID := resolveRateLimitResourceID(c, normalizedScope)
		clientIP := strings.TrimSpace(c.ClientIP())
		if clientIP == "" {
			clientIP = "unknown"
		}
		key := fmt.Sprintf("rl:pub:%s:%s:%s", normalizedScope, resourceID, clientIP)

		var (
			allowed    bool
			retryAfter int
			usedRedis  bool
		)
		if getEval != nil {
			if eval := getEval(); eval != nil {
				rlCtx, cancel := context.WithTimeout(c.Request.Context(), defaultRateLimitTimeout)
				ok, err := eval.EvalTokenBucketStrict(rlCtx, key, capacity, ratePerSec)
				cancel()
				if err == nil {
					usedRedis = true
					allowed = ok
					if !allowed {
						retryAfter = retryAfterSeconds(1.0, ratePerSec)
					}
				} else {
					if c.Request.Context().Err() != nil {
						c.Abort()
						return
					}
					common.Warn("public rate limit kvrocks fallback to in-memory",
						zap.String("scope", normalizedScope),
						zap.String("resource_id", resourceID),
						zap.Error(err),
					)
				}
			}
		}
		if !usedRedis {
			allowed, retryAfter = fallback.Allow(key, capacity, ratePerSec)
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(cfg.RPM))
		if !allowed {
			if retryAfter < 1 {
				retryAfter = 1
			}
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.Header("X-RateLimit-Remaining", "0")
			common.Respond(c, http.StatusTooManyRequests, common.CodeResourceExhausted, nil, "Too many requests. Please retry later.")
			c.Abort()
			return
		}
		c.Next()
	}
}

func resolveRateLimitResourceID(c *gin.Context, scope string) string {
	switch scope {
	case "chatbot":
		if id := strings.TrimSpace(c.Param("dialog_id")); id != "" {
			return id
		}
	case "agentbot":
		if id := strings.TrimSpace(c.Param("agent_id")); id != "" {
			return id
		}
	case "openai":
		if id := strings.TrimSpace(c.Param("chat_id")); id != "" {
			return id
		}
	}
	for _, param := range []string{"dialog_id", "agent_id", "chat_id"} {
		if id := strings.TrimSpace(c.Param(param)); id != "" {
			return id
		}
	}
	if fullPath := strings.TrimSpace(c.FullPath()); fullPath != "" {
		return fullPath
	}
	return "_"
}

func retryAfterSeconds(deficit, ratePerSec float64) int {
	if ratePerSec <= 0 {
		return 1
	}
	sec := int(math.Ceil(deficit / ratePerSec))
	if sec < 1 {
		return 1
	}
	return sec
}

type memoryBucket struct {
	tokens     float64
	lastRefill time.Time
	lastSeen   time.Time
}

type memoryTokenBucketLimiter struct {
	mu         sync.Mutex
	buckets    map[string]*memoryBucket
	maxEntries int
	idleTTL    time.Duration
	lastSweep  time.Time
	nowFn      func() time.Time
}

func newMemoryTokenBucketLimiter(maxEntries int, idleTTL time.Duration, nowFn func() time.Time) *memoryTokenBucketLimiter {
	if maxEntries <= 0 {
		maxEntries = defaultMemoryBucketMaxEntries
	}
	if idleTTL <= 0 {
		idleTTL = defaultMemoryBucketIdleTTL
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	return &memoryTokenBucketLimiter{
		buckets:    make(map[string]*memoryBucket),
		maxEntries: maxEntries,
		idleTTL:    idleTTL,
		lastSweep:  nowFn(),
		nowFn:      nowFn,
	}
}

func (l *memoryTokenBucketLimiter) Allow(key string, capacity, ratePerSec float64) (allowed bool, retryAfterSec int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.nowFn()
	if now.Sub(l.lastSweep) >= memorySweepInterval {
		l.sweepIdleLocked(now)
	}

	b, exists := l.buckets[key]
	if !exists {
		if len(l.buckets) >= l.maxEntries {
			l.sweepIdleLocked(now)
			if len(l.buckets) >= l.maxEntries {
				l.evictOldestLocked()
			}
		}
		b = &memoryBucket{
			tokens:     capacity,
			lastRefill: now,
			lastSeen:   now,
		}
		l.buckets[key] = b
	} else {
		elapsed := now.Sub(b.lastRefill).Seconds()
		if elapsed > 0 {
			b.tokens = math.Min(capacity, b.tokens+elapsed*ratePerSec)
			b.lastRefill = now
		}
		if b.tokens > capacity {
			b.tokens = capacity
		}
		b.lastSeen = now
	}

	if b.tokens >= 1.0 {
		b.tokens -= 1.0
		return true, 0
	}
	return false, retryAfterSeconds(1.0-b.tokens, ratePerSec)
}

func (l *memoryTokenBucketLimiter) sweepIdleLocked(now time.Time) {
	for k, b := range l.buckets {
		if now.Sub(b.lastSeen) > l.idleTTL {
			delete(l.buckets, k)
		}
	}
	l.lastSweep = now
}

func (l *memoryTokenBucketLimiter) evictOldestLocked() {
	if len(l.buckets) < l.maxEntries {
		return
	}
	type entry struct {
		key      string
		lastSeen time.Time
	}
	items := make([]entry, 0, len(l.buckets))
	for k, b := range l.buckets {
		items = append(items, entry{key: k, lastSeen: b.lastSeen})
	}
	slices.SortFunc(items, func(a, b entry) int {
		if a.lastSeen.Before(b.lastSeen) {
			return -1
		}
		if a.lastSeen.After(b.lastSeen) {
			return 1
		}
		return strings.Compare(a.key, b.key)
	})
	evictCount := l.maxEntries / 10
	if evictCount < 1 {
		evictCount = 1
	}
	if evictCount > len(items) {
		evictCount = len(items)
	}
	for i := 0; i < evictCount; i++ {
		delete(l.buckets, items[i].key)
	}
}
