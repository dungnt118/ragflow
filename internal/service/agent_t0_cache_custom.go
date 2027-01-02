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
	"time"

	"go.uber.org/zap"

	"ragflow/internal/agent/canvas"
	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	extt0 "ragflow/internal/ext/t0cache"
)

type agentT0RunState struct {
	plan  extt0.Plan
	key   string
	trace *extt0.ExecutionTrace
}

// prepareAgentT0Cache checks the Agent FAQ T0 Cache before compiling/invoking
// the Canvas workflow. On a hit, it persists the assistant turn, emits standard
// SSE frames with 0 LLM tokens, marks the run succeeded, and returns hit=true.
// On a miss, it attaches a fresh ExecutionTrace to ctx so any MCP/live tool
// invocation is recorded and prevents caching.
func (s *AgentService) prepareAgentT0Cache(
	ctx context.Context,
	canvasID string,
	sessionID string,
	messageID string,
	runID string,
	versionRow *entity.UserCanvasVersion,
	dsl map[string]any,
	root map[string]any,
	userInput any,
	state *canvas.CanvasState,
	isResume bool,
	priorHistoryLen int,
	startedAt float64,
	emit func(typ, data string),
) (context.Context, *agentT0RunState, bool, error) {
	ctx, trace := extt0.WithExecutionTrace(ctx)
	cache := DefaultT0Cache()
	if !cache.Enabled() {
		return ctx, nil, false, nil
	}

	tenantID, _ := root["tenant_id"].(string)
	userID, _ := root["user_id"].(string)
	releaseVersionID := ""
	if versionRow != nil {
		releaseVersionID = versionRow.ID
	}
	rawFiles, _ := root["files"].([]map[string]interface{})
	_, hasWebhook := root["webhook_payload"]

	plan := extt0.PreparePlan(ctx, extt0.PlanInput{
		TenantID:         tenantID,
		UserID:           userID,
		CanvasID:         canvasID,
		ReleaseVersionID: releaseVersionID,
		DSL:              dsl,
		UserInput:        userInput,
		Query:            stringifyAgentUserInput(agentRunQuery(userInput)),
		PriorHistoryLen:  priorHistoryLen,
		HasFiles:         len(rawFiles) > 0,
		IsResume:         isResume,
		HasWebhook:       hasWebhook,
		DB:               dao.DB,
	})
	if !plan.EligibleRead && !plan.EligibleWrite {
		return ctx, nil, false, nil
	}

	key := cache.BuildKey(ctx, T0CacheKeyInput{
		TenantID:         plan.TenantID,
		AppType:          "agent",
		AppID:            plan.CanvasID,
		ReleaseVersionID: plan.ReleaseVersionID,
		KBStateTokens:    plan.KBStateTokens,
		ScopeParts:       plan.ScopeParts,
		Query:            plan.NormalizedQuery,
	})
	runState := &agentT0RunState{
		plan:  plan,
		key:   key,
		trace: trace,
	}
	if !plan.EligibleRead {
		return ctx, runState, false, nil
	}

	cached, hit := cache.Get(ctx, plan.TenantID, key)
	if !hit || cached == nil {
		return ctx, runState, false, nil
	}

	// Cache HIT: serve immediately with 0 LLM calls and 0 LLM tokens.
	appendAssistantHistory(state, partialAssistantOutput(cached.Answer, nil, cached.Attachment))
	if persistErr := s.persistAgentRunSession(ctx, canvasID, sessionID, messageID, userInput, cached.Answer, "", cached.Reference, dsl, state, true); persistErr != nil {
		s.markAgentSessionFailed(ctx, canvasID, sessionID, "persist session: "+persistErr.Error())
		s.markRunFailed(ctx, runID, "persist session: "+persistErr.Error())
		return ctx, runState, true, canvas.NewInternalRunError(persistErr)
	}

	emitAgentMessageEvents(emit, cached.Answer, "", cached.Reference)
	meData, _ := json.Marshal(canvas.MessageEndEvent{
		Attachment: cached.Attachment,
		Reference:  cached.Reference,
	})
	emit("message_end", string(meData))

	now := float64(time.Now().UnixNano()) / 1e9
	wfPayload := map[string]interface{}{
		"inputs":       map[string]any{"query": userInput},
		"outputs":      workflowOutputs(cached.Answer, nil, cached.Attachment),
		"elapsed_time": now - startedAt,
		"created_at":   now,
		"t0_cache_hit": true,
		"usage": map[string]int{
			"prompt_tokens":     0,
			"completion_tokens": 0,
			"total_tokens":      0,
			"calls":             0,
		},
	}
	wfData, _ := json.Marshal(wfPayload)
	emit("workflow_finished", string(wfData))
	s.markRunSucceeded(ctx, runID)

	common.InfoCtx(ctx, "agent t0 cache hit (0 LLM tokens)",
		zap.String("canvas_id", canvasID),
		zap.String("kb_ids_hash", plan.KBIDsHash),
		zap.String("mcp_mode", plan.MCPMode))
	return ctx, runState, true, nil
}

// storeAgentT0Cache persists a completed pure-KB FAQ turn into T0 Cache when
// all strict isolation gates in internal/ext/t0cache.ShouldStore pass.
func (s *AgentService) storeAgentT0Cache(
	ctx context.Context,
	runState *agentT0RunState,
	answer string,
	reference map[string]interface{},
	state *canvas.CanvasState,
	downloads any,
	attachment map[string]any,
) {
	if runState == nil || runState.key == "" {
		return
	}
	var snapshot map[string]map[string]any
	if state != nil {
		snapshot = state.Snapshot()
	}
	cand := extt0.StoreCandidate{
		Plan:             runState.plan,
		Trace:            runState.trace,
		Answer:           answer,
		Reference:        reference,
		StateSnapshot:    snapshot,
		HasDownloadOrAtt: !emptyDownloadValue(downloads),
	}
	if !extt0.ShouldStore(cand) {
		return
	}
	DefaultT0Cache().Set(ctx, runState.key, T0CacheEntry{
		Answer:     answer,
		Reference:  reference,
		Attachment: attachment,
		CreatedAt:  float64(time.Now().UnixNano()) / 1e9,
		CachedAt:   time.Now().Unix(),
	}, 0)
}
