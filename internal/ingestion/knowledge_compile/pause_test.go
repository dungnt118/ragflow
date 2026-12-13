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

package knowledge_compile

import (
	"context"
	"errors"
	"testing"

	"ragflow/internal/common"
	kccommon "ragflow/internal/ingestion/component/knowledge_compiler/common"
)

type failing402Deduper struct{}

func (failing402Deduper) Dedup(context.Context, []kccommon.Product) ([]kccommon.Product, error) {
	return nil, errors.New("chat completion failed: status 402 payment required (insufficient balance)")
}

func (failing402Deduper) Decide(context.Context, kccommon.Product, kccommon.Product, float64) (kccommon.Product, bool, error) {
	return kccommon.Product{}, false, nil
}

func (failing402Deduper) DecideBatch(context.Context, []MergeGroup) ([]MergeGroup, error) {
	return nil, nil
}

func TestIsTerminalCompileError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"deadline", context.DeadlineExceeded, false},
		{"canceled", context.Canceled, false},
		{"429 rate limit", errors.New("status code: 429 too many requests"), false},
		{"503 unavailable", errors.New("http 503 service unavailable"), false},
		{"timeout", errors.New("request timeout after 30s"), false},
		{"401 unauthorized", errors.New("openai error status 401 unauthorized"), true},
		{"402 payment required", errors.New("api error HTTP 402: insufficient balance"), true},
		{"402 quota", errors.New("status code: 402 insufficient_quota"), true},
		{"403 forbidden", errors.New("status 403 forbidden"), true},
		{"invalid key", errors.New("invalid_api_key provided"), true},
		{"missing default model", errors.New("llm_id is empty and no tenant default chat model available"), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsTerminalCompileError(tc.err); got != tc.want {
				t.Fatalf("IsTerminalCompileError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestConsumerPausesOnTerminal402Error_ZeroRetryLoop(t *testing.T) {
	ctx := context.Background()
	sched := NewFakeScheduler()
	eng := &fakeEngine{}

	consumer := NewConsumer(sched,
		WithStorage(eng, nil),
		WithDeduperFactory(func(ctx context.Context, tenant string) (Deduper, error) {
			if meta, ok := common.ModelUsageMetaFromContext(ctx); !ok || meta.AppType != "ingestion" || meta.AppID != "kb-pause" {
				t.Fatalf("expected ingestion ModelUsageMeta in processClaim ctx, got (%+v, %v)", meta, ok)
			}
			return nil, errors.New("HTTP 402 Payment Required: insufficient balance")
		}),
	)

	if err := sched.Publish(ctx, "t1", "kb-pause", "doc-1", string(EventTypeCompleted), []string{"structure"}, []string{"Graph"}); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	consumer.tryClaimAndProcess(ctx)

	if got := sched.State("kb-pause"); got != DatasetStatePaused {
		t.Fatalf("state after 402 = %q, want %q (error_msg=%q)", got, DatasetStatePaused, sched.ErrorMsg("kb-pause"))
	}
	if !IsTerminalCompileError(errors.New(sched.ErrorMsg("kb-pause"))) {
		t.Fatalf("expected error_msg to preserve 402 reason, got %q", sched.ErrorMsg("kb-pause"))
	}
	if sched.BacklogLen("kb-pause") != 1 {
		t.Fatalf("expected failed batch requeued to backlog, got backlog len %d", sched.BacklogLen("kb-pause"))
	}

	// Simulate repeated poll/reclaim cycles: paused dataset must NEVER be claimed again.
	for i := 0; i < 5; i++ {
		if _, ok, err := sched.TryClaim(ctx); err != nil || ok {
			t.Fatalf("cycle %d: expected ok=false on paused dataset, got ok=%v err=%v", i, ok, err)
		}
		if _, ok, err := sched.Claim(ctx, "kb-pause"); err != nil || ok {
			t.Fatalf("cycle %d: Claim must not acquire paused dataset, got ok=%v err=%v", i, ok, err)
		}
	}

	// Publishing another document while paused must keep state paused (zero loop).
	if err := sched.Publish(ctx, "t1", "kb-pause", "doc-2", string(EventTypeCompleted), []string{"wiki"}, []string{"Wiki"}); err != nil {
		t.Fatalf("Publish while paused: %v", err)
	}
	if got := sched.State("kb-pause"); got != DatasetStatePaused {
		t.Fatalf("state after publish while paused = %q, want %q", got, DatasetStatePaused)
	}

	// Explicit ResumeDataset moves paused -> pending and allows claiming again.
	if err := sched.ResumeDataset(ctx, "kb-pause"); err != nil {
		t.Fatalf("ResumeDataset: %v", err)
	}
	if got := sched.State("kb-pause"); got != DatasetStatePending {
		t.Fatalf("state after ResumeDataset = %q, want %q", got, DatasetStatePending)
	}
	if sched.ErrorMsg("kb-pause") != "" {
		t.Fatalf("expected error_msg cleared on resume, got %q", sched.ErrorMsg("kb-pause"))
	}
	if _, ok, err := sched.TryClaim(ctx); err != nil || !ok {
		t.Fatalf("expected resumed dataset to be claimable, got ok=%v err=%v", ok, err)
	}
}
