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

package common

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

type ModelUsage struct {
	UserID         string    `json:"user_id"`
	UserEmail      string    `json:"user_email"`
	TenantID       string    `json:"tenant_id"`
	TenantEmail    string    `json:"tenant_email"`
	GroupID        string    `json:"group_id"`
	GroupName      string    `json:"group_name"`
	AppID          string    `json:"app_id"`
	AppName        string    `json:"app_name"`
	AppType        string    `json:"app_type"`
	SessionID      string    `json:"session_id"`
	ProviderName        string    `json:"provider_name"`
	InstanceID          string    `json:"instance_id"`
	FailoverFromModelID string    `json:"failover_from_model_id,omitempty"`
	APIKey              string    `json:"api_key"`
	ModelName      string    `json:"model_name"`
	Type           string    `json:"type"`
	RequestID      string    `json:"request_id"`
	StartAt        time.Time `json:"start_at"`
	ResponseTimeMS int64     `json:"response_time_ms"`
	ErrorMessage   string    `json:"error_message"`

	InputTokens  int  `json:"input_tokens"`
	OutputTokens int  `json:"output_tokens"`
	TotalTokens   int  `json:"total_tokens"`
	IsEstimated   bool `json:"is_estimated"`
	Recorded      bool `json:"-"`
	BudgetCharged bool `json:"-"`
}

func (m *ModelUsage) String() string {
	return fmt.Sprintf("%#v", m)
}

// ModelUsageMeta carries caller context (tenant, app, session) down to model wrappers.
type ModelUsageMeta struct {
	TenantID            string
	UserID              string
	AppID               string
	AppName             string
	AppType             string // "chat", "agent", "ingestion", "retrieval", "system"
	SessionID           string
	FailoverFromModelID string
}

type modelUsageMetaKey struct{}

// WithModelUsageMeta attaches ModelUsageMeta to ctx, merging with any existing meta.
func WithModelUsageMeta(ctx context.Context, meta ModelUsageMeta) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if prev, ok := ctx.Value(modelUsageMetaKey{}).(ModelUsageMeta); ok {
		if meta.TenantID == "" {
			meta.TenantID = prev.TenantID
		}
		if meta.UserID == "" {
			meta.UserID = prev.UserID
		}
		if meta.AppID == "" {
			meta.AppID = prev.AppID
		}
		if meta.AppName == "" {
			meta.AppName = prev.AppName
		}
		if meta.AppType == "" {
			meta.AppType = prev.AppType
		}
		if meta.SessionID == "" {
			meta.SessionID = prev.SessionID
		}
		if meta.FailoverFromModelID == "" {
			meta.FailoverFromModelID = prev.FailoverFromModelID
		}
	}
	return context.WithValue(ctx, modelUsageMetaKey{}, meta)
}

// ModelUsageMetaFromContext extracts ModelUsageMeta from ctx if present.
func ModelUsageMetaFromContext(ctx context.Context) (ModelUsageMeta, bool) {
	if ctx == nil {
		return ModelUsageMeta{}, false
	}
	meta, ok := ctx.Value(modelUsageMetaKey{}).(ModelUsageMeta)
	return meta, ok
}

// ModelUsageRecorder is a callback invoked whenever a model call completes.
type ModelUsageRecorder func(usage *ModelUsage)

var (
	usageRecorderMu sync.RWMutex
	usageRecorder   ModelUsageRecorder
)

// RegisterModelUsageRecorder registers the global sink for completed LLM calls.
func RegisterModelUsageRecorder(recorder ModelUsageRecorder) {
	usageRecorderMu.Lock()
	usageRecorder = recorder
	usageRecorderMu.Unlock()
}

// RecordModelUsage dispatches usage to the registered recorder at most once per ModelUsage instance.
func RecordModelUsage(usage *ModelUsage) {
	if usage == nil || usage.Recorded {
		return
	}
	if usage.TotalTokens <= 0 && usage.InputTokens <= 0 && usage.OutputTokens <= 0 {
		return
	}
	usage.Recorded = true
	usageRecorderMu.RLock()
	rec := usageRecorder
	usageRecorderMu.RUnlock()
	if rec != nil {
		cp := *usage
		rec(&cp)
	}
}

// GroupModelRefPrefix marks a model reference that points at a model group
// instead of a single model: gp-<group_id>. Stored in the tenant_*id model
// configuration columns (widened to 35 chars to fit the prefix), it makes a
// model slot resolve through the group's failover picker at call time.
const GroupModelRefPrefix = "gp-"

// GroupModelRefWidth is the storage width of a tenant_*id model-reference
// column: the gp- prefix plus a 32-char group id. len() of a string constant
// is not a compile-time constant in Go, so the value is spelled out.
const GroupModelRefWidth int64 = 35

// ParseGroupModelRef recognizes a group reference in model-ref position and
// returns the embedded group id. A gp- ref whose remainder is not a group id
// is not a group reference; it fails resolution downstream as an invalid
// model ref.
func ParseGroupModelRef(modelRef string) (string, bool) {
	if !strings.HasPrefix(modelRef, GroupModelRefPrefix) {
		return "", false
	}
	groupID := strings.TrimPrefix(modelRef, GroupModelRefPrefix)
	if !IsUUID(groupID) {
		return "", false
	}
	return groupID, true
}

func ParseCompositeModelName(compositeName string) (modelName, instanceName, providerName string, err error) {
	parts := strings.Split(compositeName, "@")
	switch len(parts) {
	case 3:
		// Format: model@instance@provider
		return parts[0], parts[1], parts[2], nil
	case 2:
		// Format: model@provider -> instance defaults to "default"
		return parts[0], "default", parts[1], nil
	case 1:
		return parts[0], "", "", fmt.Errorf("provider name missing in model name: %s", compositeName)
	}
	// len(parts) > 3: any '@' characters embedded in the leftmost modelName
	// component must be preserved in that component instead of being dropped
	// or assigned to the instance/provider fields.
	n := len(parts)
	return strings.Join(parts[:n-2], "@"), parts[n-2], parts[n-1], nil
}
