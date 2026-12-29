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
	"sync/atomic"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	"ragflow/internal/agentic_rag"
	"ragflow/internal/common"
	"ragflow/internal/entity/models"
	"ragflow/internal/tokenizer"
)

type budgetTestDriver struct {
	models.ModelDriver
	name string
	chat func(context.Context, []models.Message, *models.ChatConfig) (*models.ChatResponse, error)
}

func (d *budgetTestDriver) Name() string { return d.name }

func (d *budgetTestDriver) ChatWithMessages(
	ctx context.Context,
	_ string,
	messages []models.Message,
	_ *models.APIConfig,
	config *models.ChatConfig,
	_ *common.ModelUsage,
) (*models.ChatResponse, error) {
	return d.chat(ctx, messages, config)
}

func (d *budgetTestDriver) ChatStreamlyWithSender(
	ctx context.Context,
	_ string,
	messages []models.Message,
	_ *models.APIConfig,
	config *models.ChatConfig,
	_ *common.ModelUsage,
	sender func(*string, *string) error,
) error {
	resp, err := d.chat(ctx, messages, config)
	if err != nil {
		return err
	}
	if resp.Usage != nil && config != nil {
		config.UsageResult = resp.Usage
	}
	if len(resp.ToolCalls) > 0 && config != nil {
		config.ToolCallsResult = &resp.ToolCalls
		return nil
	}
	return sender(resp.Answer, resp.ReasonContent)
}

func newBudgetTestEinoModel(driver models.ModelDriver) *models.EinoChatModel {
	name := driver.Name()
	return models.NewEinoChatModel(models.NewChatModel(driver, &name, &models.APIConfig{}), nil)
}

// TestAgenticBudgetDefaultAndEnvOverrides covers M5-01: default 64_000 matches
// common.DefaultAgenticTokenBudget, positive env overrides apply, 0 disables
// the ceiling, and malformed env values fall back safely to 64_000.
func TestAgenticBudgetDefaultAndEnvOverrides(t *testing.T) {
	if defaultAgenticTokenBudget != int(common.DefaultAgenticTokenBudget) {
		t.Fatalf("defaultAgenticTokenBudget = %d, want %d", defaultAgenticTokenBudget, common.DefaultAgenticTokenBudget)
	}
	if defaultAgenticTokenBudget != 64_000 {
		t.Fatalf("defaultAgenticTokenBudget = %d, want 64000", defaultAgenticTokenBudget)
	}

	cases := []struct {
		name           string
		envVal         string
		wantResolved   int
		wantLimitOnCtx int64
	}{
		{
			name:           "unset defaults to 64000",
			envVal:         "",
			wantResolved:   64_000,
			wantLimitOnCtx: 64_000,
		},
		{
			name:           "explicit positive override 12000",
			envVal:         "12000",
			wantResolved:   12_000,
			wantLimitOnCtx: 12_000,
		},
		{
			name:           "zero disables ceiling",
			envVal:         "0",
			wantResolved:   0,
			wantLimitOnCtx: 0,
		},
		{
			name:           "negative disables ceiling",
			envVal:         "-1",
			wantResolved:   -1,
			wantLimitOnCtx: 0,
		},
		{
			name:           "malformed value falls back to 64000",
			envVal:         "not-a-number",
			wantResolved:   64_000,
			wantLimitOnCtx: 64_000,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(common.EnvAgenticTokenBudget, tc.envVal)

			got := resolveAgenticTokenBudget()
			if got != tc.wantResolved {
				t.Fatalf("resolveAgenticTokenBudget() = %d, want %d", got, tc.wantResolved)
			}

			runCtx := context.Background()
			if got > 0 {
				runCtx = common.WithTokenBudget(runCtx, int64(got))
			}
			if lim := common.TokenBudgetLimit(runCtx); lim != tc.wantLimitOnCtx {
				t.Fatalf("TokenBudgetLimit = %d, want %d", lim, tc.wantLimitOnCtx)
			}
			if tc.wantLimitOnCtx == 0 {
				common.ChargeTokens(runCtx, 200_000)
				if err := runCtx.Err(); err != nil {
					t.Fatalf("disabled ceiling cancelled context: %v", err)
				}
			}
		})
	}
}

// TestAgenticBudgetBoundary64K verifies the exact 64_000 cutoff boundary.
func TestAgenticBudgetBoundary64K(t *testing.T) {
	t.Setenv(common.EnvAgenticTokenBudget, "")
	limit := resolveAgenticTokenBudget()
	runCtx := common.WithTokenBudget(context.Background(), int64(limit))

	common.ChargeTokens(runCtx, 63_999)
	if err := runCtx.Err(); err != nil {
		t.Fatalf("cancelled prematurely at 63999/%d: %v", limit, err)
	}
	common.ChargeTokens(runCtx, 1)
	if !errors.Is(context.Cause(runCtx), common.ErrTokenBudget) {
		t.Fatalf("cause = %v, want common.ErrTokenBudget", context.Cause(runCtx))
	}
}

// TestAgenticBudgetExhaustionStopsLoopAndReturnsSynthesizedAnswer covers M5-02:
// consuming >= 64_000 tokens in Mode 5 cancels the run with common.ErrTokenBudget
// and returns the synthesized answer from gathered evidence without hang or panic.
func TestAgenticBudgetExhaustionStopsLoopAndReturnsSynthesizedAnswer(t *testing.T) {
	t.Setenv(common.EnvAgenticTokenBudget, "")

	limit := resolveAgenticTokenBudget()
	if limit != 64_000 {
		t.Fatalf("resolved default budget = %d, want 64000", limit)
	}

	var exploreCalls atomic.Int32
	exploreDriver := &budgetTestDriver{
		name: "mode5-explore-budget-test",
		chat: func(ctx context.Context, _ []models.Message, _ *models.ChatConfig) (*models.ChatResponse, error) {
			if exploreCalls.Add(1) > 1 {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(200 * time.Millisecond):
				}
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			narration := "Gathering evidence before reaching the 64k token ceiling."
			return &models.ChatResponse{
				Answer: &narration,
				ToolCalls: []map[string]interface{}{
					{
						"id":   "call_think_budget_1",
						"type": "function",
						"function": map[string]interface{}{
							"name":      "think",
							"arguments": `{"thought":"check evidence","next_thought_needed":false,"thought_number":1,"total_thoughts":1}`,
						},
					},
				},
				Usage: &models.TokenUsage{
					PromptTokens:     40_000,
					CompletionTokens: 24_000,
					TotalTokens:      64_000,
				},
			}, nil
		},
	}

	const wantSynthesized = "Synthesized answer from existing evidence after hitting 64k budget."
	synthDriver := &budgetTestDriver{
		name: "mode5-synth-budget-test",
		chat: func(_ context.Context, _ []models.Message, _ *models.ChatConfig) (*models.ChatResponse, error) {
			ans := wantSynthesized
			return &models.ChatResponse{
				Answer: &ans,
				Usage:  &models.TokenUsage{PromptTokens: 200, CompletionTokens: 40, TotalTokens: 240},
			}, nil
		},
	}

	parentCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	runCtx := common.WithTokenBudget(parentCtx, int64(limit))
	runCtx = tokenizer.WithRunUsage(runCtx)

	ans, err := agentic_rag.Run(runCtx, agentic_rag.Input{
		Model:      newBudgetTestEinoModel(exploreDriver),
		SynthModel: newBudgetTestEinoModel(synthDriver),
		TemplateID: "smart-reasoning",
		Template: &agentic_rag.Template{
			ID:      "smart-reasoning",
			Content: "Answer concisely using the evidence already gathered.",
		},
		Tools:         []tool.BaseTool{agentic_rag.NewThinkTool()},
		Messages:      []*schema.Message{schema.UserMessage("Summarize the building fee policy.")},
		MaxIterations: 10,
		Stream:        false,
	})
	if err != nil {
		t.Fatalf("agentic_rag.Run failed on budget stop: %v", err)
	}
	if ans != wantSynthesized {
		t.Fatalf("answer = %q, want %q", ans, wantSynthesized)
	}
	if !errors.Is(context.Cause(runCtx), common.ErrTokenBudget) {
		t.Fatalf("runCtx cause = %v, want common.ErrTokenBudget", context.Cause(runCtx))
	}
	if used := common.TokenBudgetUsed(runCtx); used < 64_000 {
		t.Fatalf("TokenBudgetUsed = %d, want >= 64000", used)
	}
	if err := parentCtx.Err(); err != nil {
		t.Fatalf("parent context should stay alive, got %v", err)
	}
}
