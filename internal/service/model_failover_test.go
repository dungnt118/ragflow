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
	"errors"
	"net/http"
	"testing"

	"ragflow/internal/common"
	"ragflow/internal/entity"
	modelModule "ragflow/internal/entity/models"
)

func TestShouldFailoverModelError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"canceled", context.Canceled, false},
		{"token budget", common.ErrTokenBudget, false},
		{"http 400 bad request", &modelModule.APIStatusError{Status: http.StatusBadRequest, Body: "bad input"}, false},
		{"http 402 payment required", &modelModule.APIStatusError{Status: http.StatusPaymentRequired, Body: "insufficient balance"}, true},
		{"http 429 rate limit", &modelModule.APIStatusError{Status: http.StatusTooManyRequests, Body: "rate limit"}, true},
		{"http 503 unavailable", &modelModule.APIStatusError{Status: http.StatusServiceUnavailable, Body: "down"}, true},
		{"deadline exceeded", context.DeadlineExceeded, true},
		{"wrapped 402 text", errors.New("upstream returned HTTP 402 insufficient balance"), true},
	}
	for _, tc := range cases {
		if got := ShouldFailoverModelError(tc.err); got != tc.want {
			t.Errorf("%s: ShouldFailoverModelError(%v) = %v, want %v", tc.name, tc.err, got, tc.want)
		}
	}
}

type fakeFailoverTarget struct {
	id string
}

func TestOSSModelFailover_CircuitBreakerAndStats(t *testing.T) {
	ctx := context.Background()
	mgr := NewOSSModelFailoverManager(nil)
	if _, err := mgr.SaveConfig(ctx, "t1", OSSFailoverConfig{
		Chat:            []string{"m-backup"},
		CooldownSeconds: 30,
	}); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	var calls []string
	var sawFailoverFrom string
	err := invokeWithOSSFailoverUsing(mgr, ctx, "t1", entity.ModelTypeChat, "m-primary",
		func(context.Context) (fakeFailoverTarget, error) {
			return fakeFailoverTarget{id: "m-primary"}, nil
		},
		func(_ context.Context, ref string) (fakeFailoverTarget, error) {
			return fakeFailoverTarget{id: ref}, nil
		},
		func(callCtx context.Context, target fakeFailoverTarget) error {
			calls = append(calls, target.id)
			if target.id == "m-primary" {
				return &modelModule.APIStatusError{Status: http.StatusPaymentRequired, Body: "402 quota"}
			}
			if meta, ok := common.ModelUsageMetaFromContext(callCtx); ok {
				sawFailoverFrom = meta.FailoverFromModelID
			}
			return nil
		},
		func(target fakeFailoverTarget) string { return target.id },
		nil,
	)
	if err != nil {
		t.Fatalf("first failover call failed: %v", err)
	}
	if len(calls) != 2 || calls[0] != "m-primary" || calls[1] != "m-backup" {
		t.Fatalf("unexpected call order: %v", calls)
	}
	if sawFailoverFrom != "m-primary" {
		t.Fatalf("FailoverFromModelID = %q, want m-primary", sawFailoverFrom)
	}
	if !mgr.IsTripped(ctx, "t1", "m-primary") {
		t.Fatal("expected m-primary to be tripped in circuit breaker")
	}

	// Second call skips tripped primary and hits backup first!
	calls = nil
	err = invokeWithOSSFailoverUsing(mgr, ctx, "t1", entity.ModelTypeChat, "m-primary",
		func(context.Context) (fakeFailoverTarget, error) {
			return fakeFailoverTarget{id: "m-primary"}, nil
		},
		func(_ context.Context, ref string) (fakeFailoverTarget, error) {
			return fakeFailoverTarget{id: ref}, nil
		},
		func(_ context.Context, target fakeFailoverTarget) error {
			calls = append(calls, target.id)
			return nil
		},
		func(target fakeFailoverTarget) string { return target.id },
		nil,
	)
	if err != nil {
		t.Fatalf("second call failed: %v", err)
	}
	if len(calls) != 1 || calls[0] != "m-backup" {
		t.Fatalf("expected tripped primary to be bypassed for m-backup, got calls=%v", calls)
	}

	status := mgr.GetStatus(ctx, "t1")
	if status.Stats.FailoverCount != 2 || len(status.Tripped) != 1 {
		t.Fatalf("unexpected status: %+v", status)
	}
	if cleared := mgr.ResetCircuitBreakers(ctx, "t1"); cleared != 1 {
		t.Fatalf("ResetCircuitBreakers cleared=%d, want 1", cleared)
	}
	if mgr.IsTripped(ctx, "t1", "m-primary") {
		t.Fatal("m-primary should no longer be tripped after reset")
	}
}

func TestOSSModelFailover_NonFailover400DoesNotRetryOrTrip(t *testing.T) {
	ctx := context.Background()
	mgr := NewOSSModelFailoverManager(nil)
	_, _ = mgr.SaveConfig(ctx, "t1", OSSFailoverConfig{Chat: []string{"m-backup"}})

	var calls int
	err := invokeWithOSSFailoverUsing(mgr, ctx, "t1", entity.ModelTypeChat, "m-primary",
		func(context.Context) (fakeFailoverTarget, error) { return fakeFailoverTarget{id: "m-primary"}, nil },
		func(_ context.Context, ref string) (fakeFailoverTarget, error) { return fakeFailoverTarget{id: ref}, nil },
		func(_ context.Context, _ fakeFailoverTarget) error {
			calls++
			return &modelModule.APIStatusError{Status: http.StatusBadRequest, Body: "bad prompt"}
		},
		func(target fakeFailoverTarget) string { return target.id },
		nil,
	)
	if err == nil || calls != 1 {
		t.Fatalf("expected single failed attempt for HTTP 400, calls=%d err=%v", calls, err)
	}
	if mgr.IsTripped(ctx, "t1", "m-primary") {
		t.Fatal("HTTP 400 must not trip primary breaker")
	}
}
