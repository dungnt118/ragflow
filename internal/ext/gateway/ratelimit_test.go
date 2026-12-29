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
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"ragflow/internal/common"
)

const testLuaTokenBucketScript = `
	local key       = KEYS[1]
	local capacity  = tonumber(ARGV[1])
	local rate      = tonumber(ARGV[2])
	local now       = tonumber(ARGV[3])
	local cost      = tonumber(ARGV[4])

	local data = redis.call("HMGET", key, "tokens", "timestamp")
	local tokens = tonumber(data[1])
	local last_ts = tonumber(data[2])

	if tokens == nil then
		tokens = capacity
		last_ts = now
	end

	local delta = math.max(0, now - last_ts)
	tokens = math.min(capacity, tokens + delta * rate)

	if tokens < cost then
		return {0, tokens}
	end

	tokens = tokens - cost

	redis.call("HMSET", key,
		"tokens", tokens,
		"timestamp", now
	)

	redis.call("EXPIRE", key, math.ceil(capacity / rate * 2))

	return {1, tokens}
`

type miniRedisTokenBucketEvaluator struct {
	client *redis.Client
	script *redis.Script
	nowFn  func() time.Time
}

func newMiniRedisEvaluator(t *testing.T, nowFn func() time.Time) (*miniRedisTokenBucketEvaluator, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis.Run: %v", err)
	}
	t.Cleanup(mr.Close)

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	if nowFn == nil {
		nowFn = time.Now
	}
	return &miniRedisTokenBucketEvaluator{
		client: rdb,
		script: redis.NewScript(testLuaTokenBucketScript),
		nowFn:  nowFn,
	}, mr
}

func (e *miniRedisTokenBucketEvaluator) EvalTokenBucketStrict(
	ctx context.Context, key string, capacity, rate float64,
) (bool, error) {
	now := float64(e.nowFn().Unix())
	res, err := e.script.Run(ctx, e.client, []string{key}, capacity, rate, now, 1.0).Result()
	if err != nil {
		return false, err
	}
	values, ok := res.([]interface{})
	if !ok || len(values) < 1 {
		return false, fmt.Errorf("malformed reply")
	}
	allowedI, ok := values[0].(int64)
	if !ok {
		return false, fmt.Errorf("malformed reply")
	}
	return allowedI == 1, nil
}

func assertRateLimit429Response(t *testing.T, w *httptest.ResponseRecorder, wantLimit int) {
	t.Helper()
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("HTTP status = %d, want 429; body=%s", w.Code, w.Body.String())
	}
	retryAfterRaw := w.Header().Get("Retry-After")
	retryAfter, err := strconv.Atoi(retryAfterRaw)
	if err != nil || retryAfter < 1 {
		t.Fatalf("Retry-After = %q, want positive integer seconds", retryAfterRaw)
	}
	if got := w.Header().Get("X-RateLimit-Limit"); got != strconv.Itoa(wantLimit) {
		t.Fatalf("X-RateLimit-Limit = %q, want %d", got, wantLimit)
	}
	if got := w.Header().Get("X-RateLimit-Remaining"); got != "0" {
		t.Fatalf("X-RateLimit-Remaining = %q, want 0", got)
	}
	var body struct {
		Code    common.ErrorCode `json:"code"`
		Message string           `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal 429 body: %v (raw=%s)", err, w.Body.String())
	}
	if body.Code != common.CodeResourceExhausted || body.Message == "" {
		t.Fatalf("unexpected 429 envelope: %+v", body)
	}
}

func TestPublicCompletionRateLimit_AllThreeRoutesBurst429_GW05(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv(EnvPublicRateLimitEnabled, "true")
	t.Setenv(EnvPublicRateLimitRPM, "60")
	t.Setenv(EnvPublicRateLimitBurst, "3")

	fixedNow := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	routes := []struct {
		scope   string
		pattern string
		path    string
	}{
		{scope: "chatbot", pattern: "/api/v1/chatbots/:dialog_id/completions", path: "/api/v1/chatbots/dlg-1/completions"},
		{scope: "agentbot", pattern: "/api/v1/agentbots/:agent_id/completions", path: "/api/v1/agentbots/agt-1/completions"},
		{scope: "openai", pattern: "/api/v1/openai/:chat_id/chat/completions", path: "/api/v1/openai/chat-1/chat/completions"},
	}

	for _, rt := range routes {
		t.Run(rt.scope, func(t *testing.T) {
			var handlerHits atomic.Int32
			eng := gin.New()
			if err := common.ConfigureTrustedProxies(eng, nil); err != nil {
				t.Fatalf("ConfigureTrustedProxies: %v", err)
			}
			fallback := newMemoryTokenBucketLimiter(100, time.Minute, func() time.Time { return fixedNow })
			eng.POST(rt.pattern,
				newPublicCompletionRateLimitMiddleware(rt.scope, func() tokenBucketEvaluator { return nil }, fallback),
				func(c *gin.Context) {
					handlerHits.Add(1)
					c.Status(http.StatusOK)
				},
			)

			for i := 1; i <= 3; i++ {
				w := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodPost, rt.path, nil)
				req.RemoteAddr = "198.51.100.10:40000"
				eng.ServeHTTP(w, req)
				if w.Code != http.StatusOK {
					t.Fatalf("request %d status = %d, want 200", i, w.Code)
				}
			}

			wBlocked := httptest.NewRecorder()
			reqBlocked := httptest.NewRequest(http.MethodPost, rt.path, nil)
			reqBlocked.RemoteAddr = "198.51.100.10:40000"
			eng.ServeHTTP(wBlocked, reqBlocked)
			assertRateLimit429Response(t, wBlocked, 60)

			if got := handlerHits.Load(); got != 3 {
				t.Fatalf("handler executed %d times, want 3 (429 must abort before handler)", got)
			}
		})
	}
}

func TestPublicCompletionRateLimit_AntiXForwardedForSpoofing_GW06(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv(EnvPublicRateLimitEnabled, "true")
	t.Setenv(EnvPublicRateLimitRPM, "60")
	t.Setenv(EnvPublicRateLimitBurst, "2")

	fixedNow := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	eng := gin.New()
	if err := common.ConfigureTrustedProxies(eng, nil); err != nil {
		t.Fatalf("ConfigureTrustedProxies: %v", err)
	}
	fallback := newMemoryTokenBucketLimiter(100, time.Minute, func() time.Time { return fixedNow })
	eng.POST("/api/v1/agentbots/:agent_id/completions",
		newPublicCompletionRateLimitMiddleware("agentbot", func() tokenBucketEvaluator { return nil }, fallback),
		func(c *gin.Context) { c.Status(http.StatusOK) },
	)

	// Untrusted peer rotates X-Forwarded-For across 10.0.0.1..99: must NOT bypass limit.
	for i := 1; i <= 2; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/agentbots/agt-1/completions", nil)
		req.RemoteAddr = "203.0.113.5:12345"
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("10.0.0.%d", i))
		eng.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("call %d status = %d, want 200", i, w.Code)
		}
	}
	for i := 3; i <= 10; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/agentbots/agt-1/completions", nil)
		req.RemoteAddr = "203.0.113.5:12345"
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("10.0.0.%d", i))
		eng.ServeHTTP(w, req)
		assertRateLimit429Response(t, w, 60)
	}

	// Trusted loopback proxy forwarding distinct client IPs gets independent buckets.
	for _, xff := range []string{"198.51.100.21", "198.51.100.22"} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/agentbots/agt-1/completions", nil)
		req.RemoteAddr = "127.0.0.1:45678"
		req.Header.Set("X-Forwarded-For", xff)
		eng.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("trusted proxy client %s expected 200, got %d", xff, w.Code)
		}
	}
}

func TestPublicCompletionRateLimit_MiniredisAndDownFallback_GW07(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv(EnvPublicRateLimitEnabled, "true")
	t.Setenv(EnvPublicRateLimitRPM, "30")
	t.Setenv(EnvPublicRateLimitBurst, "2")

	fixedNow := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)

	t.Run("miniredis active enforces token bucket", func(t *testing.T) {
		eval, _ := newMiniRedisEvaluator(t, func() time.Time { return fixedNow })
		eng := gin.New()
		_ = common.ConfigureTrustedProxies(eng, nil)
		eng.POST("/api/v1/chatbots/:dialog_id/completions",
			newPublicCompletionRateLimitMiddleware("chatbot", func() tokenBucketEvaluator { return eval }, nil),
			func(c *gin.Context) { c.Status(http.StatusOK) },
		)

		for i := 1; i <= 2; i++ {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/chatbots/d1/completions", nil)
			req.RemoteAddr = "198.51.100.55:1111"
			eng.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("miniredis call %d status = %d, want 200", i, w.Code)
			}
		}
		wDenied := httptest.NewRecorder()
		reqDenied := httptest.NewRequest(http.MethodPost, "/api/v1/chatbots/d1/completions", nil)
		reqDenied.RemoteAddr = "198.51.100.55:1111"
		eng.ServeHTTP(wDenied, reqDenied)
		assertRateLimit429Response(t, wDenied, 30)
		// 30 RPM = 0.5 token/s -> Retry-After >= 2s.
		if retrySec, _ := strconv.Atoi(wDenied.Header().Get("Retry-After")); retrySec < 2 {
			t.Fatalf("Retry-After = %d, want >= 2 at 30 RPM", retrySec)
		}
	})

	t.Run("miniredis down falls back cleanly to in-memory without 500 or panic", func(t *testing.T) {
		eval, mr := newMiniRedisEvaluator(t, func() time.Time { return fixedNow })
		mr.Close() // simulate Kvrocks outage

		fallback := newMemoryTokenBucketLimiter(100, time.Minute, func() time.Time { return fixedNow })
		eng := gin.New()
		_ = common.ConfigureTrustedProxies(eng, nil)
		eng.POST("/api/v1/openai/:chat_id/chat/completions",
			newPublicCompletionRateLimitMiddleware("openai", func() tokenBucketEvaluator { return eval }, fallback),
			func(c *gin.Context) { c.Status(http.StatusOK) },
		)

		for i := 1; i <= 2; i++ {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/openai/c1/chat/completions", nil)
			req.RemoteAddr = "198.51.100.66:2222"
			eng.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("fallback call %d status = %d, want 200 (must not 500)", i, w.Code)
			}
		}
		wDenied := httptest.NewRecorder()
		reqDenied := httptest.NewRequest(http.MethodPost, "/api/v1/openai/c1/chat/completions", nil)
		reqDenied.RemoteAddr = "198.51.100.66:2222"
		eng.ServeHTTP(wDenied, reqDenied)
		assertRateLimit429Response(t, wDenied, 30)
	})

	t.Run("nil kvrocks uses bounded in-memory fallback and respects disabled flag", func(t *testing.T) {
		eng := gin.New()
		_ = common.ConfigureTrustedProxies(eng, nil)
		eng.POST("/api/v1/chatbots/:dialog_id/completions",
			PublicCompletionRateLimitMiddleware("chatbot"),
			func(c *gin.Context) { c.Status(http.StatusOK) },
		)

		t.Setenv(EnvPublicRateLimitEnabled, "false")
		for i := 0; i < 5; i++ {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/chatbots/d2/completions", nil)
			req.RemoteAddr = "198.51.100.77:3333"
			eng.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("disabled limiter call %d status = %d, want 200", i, w.Code)
			}
		}
	})

	t.Run("canceled request context aborts without consuming fallback bucket", func(t *testing.T) {
		eval, _ := newMiniRedisEvaluator(t, func() time.Time { return fixedNow })
		fallback := newMemoryTokenBucketLimiter(10, time.Minute, func() time.Time { return fixedNow })
		var handlerHits atomic.Int32
		eng := gin.New()
		_ = common.ConfigureTrustedProxies(eng, nil)
		eng.POST("/api/v1/chatbots/:dialog_id/completions",
			newPublicCompletionRateLimitMiddleware("chatbot", func() tokenBucketEvaluator { return eval }, fallback),
			func(c *gin.Context) {
				handlerHits.Add(1)
				c.Status(http.StatusOK)
			},
		)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/chatbots/d3/completions", nil).WithContext(ctx)
		req.RemoteAddr = "198.51.100.88:4444"
		eng.ServeHTTP(w, req)
		if handlerHits.Load() != 0 {
			t.Fatalf("canceled request must abort before handler, hits=%d", handlerHits.Load())
		}
		fallback.mu.Lock()
		bucketCount := len(fallback.buckets)
		fallback.mu.Unlock()
		if bucketCount != 0 {
			t.Fatalf("canceled request must not consume in-memory fallback bucket, count=%d", bucketCount)
		}
	})
}

func TestMemoryTokenBucketLimiter_BoundedEvictionRefillAndConcurrency(t *testing.T) {
	now := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	var mu sync.Mutex
	nowFn := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}

	limiter := newMemoryTokenBucketLimiter(5, 2*time.Minute, nowFn)

	// Fill beyond maxEntries=5 -> map must remain strictly bounded <= 5.
	for i := 0; i < 20; i++ {
		mu.Lock()
		now = now.Add(time.Second)
		mu.Unlock()
		allowed, _ := limiter.Allow(fmt.Sprintf("k-%d", i), 2, 1)
		if !allowed {
			t.Fatalf("first call for k-%d must be allowed", i)
		}
	}
	limiter.mu.Lock()
	count := len(limiter.buckets)
	limiter.mu.Unlock()
	if count > 5 {
		t.Fatalf("bucket count = %d, want <= 5", count)
	}

	// Refill after virtual time advance.
	ok, _ := limiter.Allow("refill-key", 1, 0.5) // 1 token per 2 seconds
	if !ok {
		t.Fatal("initial call must succeed")
	}
	ok, retry := limiter.Allow("refill-key", 1, 0.5)
	if ok || retry < 2 {
		t.Fatalf("second immediate call: ok=%v retry=%d, want false and >=2", ok, retry)
	}
	mu.Lock()
	now = now.Add(2 * time.Second)
	mu.Unlock()
	if ok, _ := limiter.Allow("refill-key", 1, 0.5); !ok {
		t.Fatal("call after 2s refill must succeed")
	}

	// Concurrent burst safety: exactly burst=5 goroutines succeed out of 40.
	concLimiter := newMemoryTokenBucketLimiter(100, time.Minute, nowFn)
	var wg sync.WaitGroup
	var allowedCount atomic.Int32
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _ := concLimiter.Allow("shared-key", 5, 0.01); ok {
				allowedCount.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := allowedCount.Load(); got != 5 {
		t.Fatalf("concurrent allowed = %d, want exactly 5", got)
	}
}
