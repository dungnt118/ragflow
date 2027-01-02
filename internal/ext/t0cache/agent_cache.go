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

// Package t0cache isolates the Agent Canvas FAQ T0 response cache (PACK-P2-4).
//
// Security & Isolation Invariants (CONTRACT-04 / G2-INV-04):
//   - NEVER cache any turn that invoked a User-MCP tool (or any non-KB live
//     tool), emitted an MCP auth signal, or returned an error/empty answer.
//   - Cache keys are strictly scoped by:
//       (canvas_id, kb_ids_hash, kb_revision, normalized_query)
//     plus release_version_id, dsl_hash, enforced_doc_scope, mcp_mode, and
//     private KB owner when applicable.
//   - KB updates (Atlas UPSERT_API, document deletion, ingestion completion)
//     immediately invalidate cached FAQ answers via BumpKBRevision + DB state.
package t0cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"gorm.io/gorm"

	"ragflow/internal/common"
	"ragflow/internal/engine/kvrocks"
	"ragflow/internal/entity"
	"ragflow/internal/ext/scope"
	mcpclient "ragflow/internal/mcp/client"
)

const kbRevKeyPrefix = "ragflow:t0cache:kb_rev:v1:"

var (
	kbRevMu  sync.RWMutex
	kbRevMem = make(map[string]int64)
)

// ExecutionTrace tracks tool and retrieval activity during a single Agent run.
// Any MCP or non-KB live tool invocation permanently poisons the trace so the
// turn's answer can never be written into the shared FAQ T0 cache.
type ExecutionTrace struct {
	mcpCalled      atomic.Bool
	authSignal     atomic.Bool
	liveToolCalled atomic.Bool
}

type traceContextKey struct{}

// WithExecutionTrace installs a fresh ExecutionTrace on ctx.
func WithExecutionTrace(ctx context.Context) (context.Context, *ExecutionTrace) {
	if ctx == nil {
		ctx = context.Background()
	}
	tr := &ExecutionTrace{}
	return context.WithValue(ctx, traceContextKey{}, tr), tr
}

// TraceFromContext returns the active ExecutionTrace, or nil when absent.
func TraceFromContext(ctx context.Context) *ExecutionTrace {
	if ctx == nil {
		return nil
	}
	tr, _ := ctx.Value(traceContextKey{}).(*ExecutionTrace)
	return tr
}

// MarkMCPToolCalled marks the current Agent turn as having invoked an MCP tool.
// Called via a 1-line thin seam at the start of MCPToolAdapter.InvokableRun.
func MarkMCPToolCalled(ctx context.Context, _ string) {
	if tr := TraceFromContext(ctx); tr != nil {
		tr.mcpCalled.Store(true)
	}
}

// MarkAuthSignal marks the current Agent turn as having emitted a dynamic MCP
// auth SSE event (mcp_auth_expired / mcp_auth_cleared).
func MarkAuthSignal(ctx context.Context) {
	if tr := TraceFromContext(ctx); tr != nil {
		tr.authSignal.Store(true)
	}
}

// MarkLiveToolCalled marks that a non-KB live tool ran during this turn.
func MarkLiveToolCalled(ctx context.Context) {
	if tr := TraceFromContext(ctx); tr != nil {
		tr.liveToolCalled.Store(true)
	}
}

// MCPCalled reports whether any MCP tool was invoked during the tracked run.
func (t *ExecutionTrace) MCPCalled() bool {
	return t != nil && t.mcpCalled.Load()
}

// AuthSignalEmitted reports whether any MCP auth SSE signal fired.
func (t *ExecutionTrace) AuthSignalEmitted() bool {
	return t != nil && t.authSignal.Load()
}

// LiveToolCalled reports whether any non-KB live tool was invoked.
func (t *ExecutionTrace) LiveToolCalled() bool {
	return t != nil && t.liveToolCalled.Load()
}

// BumpKBRevision immediately advances the O(1) revision counter for kbID in
// Kvrocks and local memory so all Agent FAQ T0 cache keys referencing kbID
// miss on the very next request.
func BumpKBRevision(ctx context.Context, kbID string) {
	kbID = strings.TrimSpace(kbID)
	if kbID == "" {
		return
	}
	key := kbRevKeyPrefix + kbID
	kbRevMu.Lock()
	kbRevMem[kbID]++
	kbRevMu.Unlock()

	if kv := kvrocks.Get(); kv != nil {
		if ctx == nil {
			ctx = context.Background()
		}
		_, _ = kv.IncrBy(ctx, key, 1)
	}
}

// CurrentKBRevisionEpoch returns the monotonic revision epoch for kbID.
func CurrentKBRevisionEpoch(ctx context.Context, kbID string) int64 {
	kbID = strings.TrimSpace(kbID)
	if kbID == "" {
		return 0
	}
	var rev int64
	kbRevMu.RLock()
	rev = kbRevMem[kbID]
	kbRevMu.RUnlock()

	if kv := kvrocks.Get(); kv != nil {
		if ctx == nil {
			ctx = context.Background()
		}
		if raw, err := kv.Get(ctx, kbRevKeyPrefix+kbID); err == nil && strings.TrimSpace(raw) != "" {
			if n, perr := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); perr == nil && n > rev {
				rev = n
			}
		}
	}
	return rev
}

// ResetKBRevisionsForTest resets in-memory KB revision epochs for unit tests.
func ResetKBRevisionsForTest() {
	kbRevMu.Lock()
	kbRevMem = make(map[string]int64)
	kbRevMu.Unlock()
}

// PlanInput captures all read-time inputs required to decide whether an Agent
// Canvas turn is eligible for FAQ T0 Cache lookup and to construct its key.
type PlanInput struct {
	TenantID         string
	UserID           string
	CanvasID         string
	ReleaseVersionID string
	DSL              map[string]any
	UserInput        any
	Query            string
	PriorHistoryLen  int
	HasFiles         bool
	IsResume         bool
	HasWebhook       bool
	DB               *gorm.DB
}

// Plan describes an eligible Agent FAQ T0 Cache lookup/write plan.
type Plan struct {
	EligibleRead     bool
	EligibleWrite    bool
	TenantID         string
	CanvasID         string
	ReleaseVersionID string
	KBIDs            []string
	KBIDsHash        string
	KBStateTokens    []string
	ScopeParts       []string
	NormalizedQuery  string
	MCPMode          string
}

// NormalizeQuery normalizes user questions consistently across reads and writes
// (UTF-8 lowercase + whitespace folding).
func NormalizeQuery(q string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(q)), " "))
}

// PreparePlan evaluates Agent FAQ T0 Cache eligibility and computes the
// strictly scoped key dimensions:
// (canvas_id, kb_ids_hash, kb_revision, normalized_query) + isolation scopes.
func PreparePlan(ctx context.Context, in PlanInput) Plan {
	var plan Plan
	if strings.TrimSpace(in.CanvasID) == "" || strings.TrimSpace(in.TenantID) == "" {
		return plan
	}
	if in.IsResume || in.HasFiles || in.HasWebhook {
		return plan
	}
	if isBypassCacheRequested(in.UserInput) {
		return plan
	}
	normQuery := NormalizeQuery(in.Query)
	if normQuery == "" {
		return plan
	}
	if len(in.DSL) == 0 || hasUnsafeNonFAQComponents(in.DSL) {
		return plan
	}

	kbIDs := scope.CollectDSLDatasetIDs(in.DSL)
	if len(kbIDs) == 0 {
		// No KB attached to this Canvas -> cannot be a pure-KB FAQ branch.
		return plan
	}
	sortedKBs := slices.Clone(kbIDs)
	sort.Strings(sortedKBs)

	kbTokens, hasPrivateKB := buildKBRevisionTokens(ctx, in.DB, sortedKBs)
	kbIDsHash := shortSHA256(strings.Join(sortedKBs, ","))

	mcpMode := "none"
	if dslHasMCP(in.DSL) {
		if mcpclient.HasRuntimeAuth(ctx) {
			mcpMode = "auth"
		} else {
			mcpMode = "no_auth"
		}
	}

	scopeParts := []string{
		"canvas:" + strings.TrimSpace(in.CanvasID),
		"kb_ids_hash:" + kbIDsHash,
		"dsl_hash:" + hashDSL(in.DSL),
		"mcp_mode:" + mcpMode,
	}
	if hasPrivateKB && strings.TrimSpace(in.UserID) != "" {
		scopeParts = append(scopeParts, "private_user:"+strings.TrimSpace(in.UserID))
	}
	if enforced, ok := common.EnforcedDocScopeFromContext(ctx); ok {
		sortedEnforced := slices.Clone(enforced)
		sort.Strings(sortedEnforced)
		scopeParts = append(scopeParts, "enforced_scope:"+strings.Join(sortedEnforced, ","))
	}

	// Reading from cache on turn > 1 is only allowed for non-trivial standalone
	// FAQ queries (already proven to be standalone KB FAQs at turn 1 when
	// written). Writing to cache is restricted to turn 1 (PriorHistoryLen == 0)
	// so context-dependent follow-ups never pollute the shared cache.
	eligibleRead := in.PriorHistoryLen == 0 || len(strings.Fields(normQuery)) >= 3
	eligibleWrite := in.PriorHistoryLen == 0

	return Plan{
		EligibleRead:     eligibleRead,
		EligibleWrite:    eligibleWrite,
		TenantID:         strings.TrimSpace(in.TenantID),
		CanvasID:         strings.TrimSpace(in.CanvasID),
		ReleaseVersionID: strings.TrimSpace(in.ReleaseVersionID),
		KBIDs:            sortedKBs,
		KBIDsHash:        kbIDsHash,
		KBStateTokens:    kbTokens,
		ScopeParts:       scopeParts,
		NormalizedQuery:  normQuery,
		MCPMode:          mcpMode,
	}
}

// StoreCandidate contains post-execution evidence checked by ShouldStore before
// writing an Agent response into T0 Cache.
type StoreCandidate struct {
	Plan             Plan
	Trace            *ExecutionTrace
	Answer           string
	Reference        map[string]any
	StateSnapshot    map[string]map[string]any
	HasDownloadOrAtt bool
}

// ShouldStore enforces the iron invariant: ONLY pure-KB FAQ turns with 0 MCP
// tool calls, 0 non-KB live tools, 0 auth signals, and real KB retrieval chunks
// may be stored in T0 Cache.
func ShouldStore(cand StoreCandidate) bool {
	if !cand.Plan.EligibleWrite {
		return false
	}
	if cand.HasDownloadOrAtt {
		return false
	}
	ans := strings.TrimSpace(cand.Answer)
	if ans == "" || strings.HasPrefix(ans, "**ERROR**") {
		return false
	}
	// Layer 1: runtime execution trace hooks (MCP adapter + SSE auth signal).
	if cand.Trace != nil {
		if cand.Trace.MCPCalled() || cand.Trace.AuthSignalEmitted() || cand.Trace.LiveToolCalled() {
			return false
		}
	}
	// Layer 2: inspect recorded tool_invocations / tool_calls across all nodes.
	if stateSnapshotHasNonRetrievalTools(cand.StateSnapshot) {
		return false
	}
	// Layer 3: require positive KB retrieval evidence (at least 1 KB chunk in
	// reference) so we never cache tool-less refusals, greetings, or failed
	// live-data fallbacks.
	if !referenceHasKBChunks(cand.Reference) {
		return false
	}
	return true
}

func stateSnapshotHasNonRetrievalTools(snapshot map[string]map[string]any) bool {
	for _, bucket := range snapshot {
		if bucket == nil {
			continue
		}
		if rawInv, ok := bucket["tool_invocations"]; ok {
			if listContainsNonRetrievalTool(rawInv, "tool_name") {
				return true
			}
		}
		if rawCalls, ok := bucket["tool_calls"]; ok {
			if listContainsNonRetrievalTool(rawCalls, "name") {
				return true
			}
		}
	}
	return false
}

func listContainsNonRetrievalTool(raw any, nameField string) bool {
	checkMap := func(m map[string]any) bool {
		name, _ := m[nameField].(string)
		if name == "" {
			name, _ = m["name"].(string)
		}
		if name == "" {
			name, _ = m["tool_name"].(string)
		}
		if strings.TrimSpace(name) == "" {
			return false
		}
		return !isPureKBRetrievalToolName(name)
	}
	switch items := raw.(type) {
	case []map[string]any:
		for _, item := range items {
			if checkMap(item) {
				return true
			}
		}
	case []any:
		for _, item := range items {
			if m, ok := item.(map[string]any); ok && checkMap(m) {
				return true
			}
		}
	}
	return false
}

func isPureKBRetrievalToolName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	return lower == "search_my_dateset" ||
		strings.HasPrefix(lower, "search_my_dateset") ||
		lower == "retrieval" ||
		strings.HasPrefix(lower, "retrieval_") ||
		strings.HasPrefix(lower, "retrieval:")
}

func referenceHasKBChunks(ref map[string]any) bool {
	if len(ref) == 0 {
		return false
	}
	raw, ok := ref["chunks"]
	if !ok || raw == nil {
		return false
	}
	switch c := raw.(type) {
	case []any:
		return len(c) > 0
	case []map[string]any:
		return len(c) > 0
	default:
		return false
	}
}

func buildKBRevisionTokens(ctx context.Context, db *gorm.DB, sortedKBIDs []string) ([]string, bool) {
	type kbStats struct {
		KBID          string `gorm:"column:kb_id"`
		DocCount      int64  `gorm:"column:doc_count"`
		SumChunks     int64  `gorm:"column:sum_chunks"`
		MaxUpdateTime int64  `gorm:"column:max_update_time"`
	}

	kbRows := make(map[string]entity.Knowledgebase, len(sortedKBIDs))
	docStats := make(map[string]kbStats, len(sortedKBIDs))
	if db != nil && len(sortedKBIDs) > 0 {
		var kbs []entity.Knowledgebase
		if err := db.WithContext(ctx).Where("id IN ?", sortedKBIDs).Find(&kbs).Error; err == nil {
			for _, kb := range kbs {
				kbRows[kb.ID] = kb
			}
		}
		var stats []kbStats
		if err := db.WithContext(ctx).
			Table("document").
			Select("kb_id, COUNT(*) AS doc_count, COALESCE(SUM(chunk_num), 0) AS sum_chunks, COALESCE(MAX(update_time), 0) AS max_update_time").
			Where("kb_id IN ?", sortedKBIDs).
			Group("kb_id").
			Scan(&stats).Error; err == nil {
			for _, st := range stats {
				docStats[st.KBID] = st
			}
		}
	}

	tokens := make([]string, 0, len(sortedKBIDs))
	hasPrivate := false
	for _, kbID := range sortedKBIDs {
		epoch := CurrentKBRevisionEpoch(ctx, kbID)
		var kbVer, kbDocs, kbChunks, kbUT int64
		if kb, ok := kbRows[kbID]; ok {
			kbVer = kb.Version
			kbDocs = kb.DocNum
			kbChunks = kb.ChunkNum
			if kb.UpdateTime != nil {
				kbUT = *kb.UpdateTime
			}
			if strings.EqualFold(strings.TrimSpace(kb.Permission), "me") {
				hasPrivate = true
			}
		}
		st := docStats[kbID]
		tokens = append(tokens, fmt.Sprintf("%s:e%d:v%d:kd%d:kc%d:ku%d:dc%d:sc%d:du%d",
			kbID, epoch, kbVer, kbDocs, kbChunks, kbUT, st.DocCount, st.SumChunks, st.MaxUpdateTime))
	}
	return tokens, hasPrivate
}

func isBypassCacheRequested(userInput any) bool {
	m, ok := userInput.(map[string]any)
	if !ok || m == nil {
		return false
	}
	if b, ok := m["bypass_cache"].(bool); ok && b {
		return true
	}
	return false
}

func dslHasMCP(dsl map[string]any) bool {
	comps, ok := dsl["components"].(map[string]any)
	if !ok {
		return false
	}
	hasNonEmptyMCP := func(params map[string]any) bool {
		if params == nil {
			return false
		}
		rawMCP, exists := params["mcp"]
		if !exists || rawMCP == nil {
			return false
		}
		switch v := rawMCP.(type) {
		case []any:
			return len(v) > 0
		case []map[string]any:
			return len(v) > 0
		}
		return false
	}
	for _, raw := range comps {
		comp, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if obj, ok := comp["obj"].(map[string]any); ok && obj != nil {
			if params, ok := obj["params"].(map[string]any); ok && hasNonEmptyMCP(params) {
				return true
			}
		}
		if params, ok := comp["params"].(map[string]any); ok && hasNonEmptyMCP(params) {
			return true
		}
	}
	return false
}

func hasUnsafeNonFAQComponents(dsl map[string]any) bool {
	comps, ok := dsl["components"].(map[string]any)
	if !ok {
		return false
	}
	for _, raw := range comps {
		comp, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		obj, _ := comp["obj"].(map[string]any)
		if obj == nil {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(fmt.Sprint(obj["component_name"])))
		switch name {
		case "userfillup", "exesql", "codeexec", "invoke", "email", "crawler", "savememory":
			return true
		}
	}
	return false
}

func hashDSL(dsl map[string]any) string {
	// Exclude volatile per-session state (history, memory, path, globals["sys.*"])
	// so two sessions/users on the same Agent configuration share the exact same
	// dsl_hash, while any change to prompts/models/tools/KBs invalidates cache.
	filtered := make(map[string]any, len(dsl))
	for k, v := range dsl {
		switch k {
		case "history", "memory", "path", "messages", "retrieval":
			continue
		case "globals":
			if gm, ok := v.(map[string]any); ok {
				staticGlobals := make(map[string]any, len(gm))
				for gk, gv := range gm {
					if strings.HasPrefix(gk, "sys.") {
						continue
					}
					staticGlobals[gk] = gv
				}
				if len(staticGlobals) > 0 {
					filtered[k] = staticGlobals
				}
			}
		default:
			filtered[k] = v
		}
	}
	b, err := json.Marshal(filtered)
	if err != nil {
		return "0"
	}
	return shortSHA256(string(b))
}

func shortSHA256(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:16]
}
