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

package mcpclient

import (
	"context"
	"strings"
)

type runtimeAuthContextKey struct{}

// runtimeAuthState keeps per-request outbound MCP authorization ephemeral inside
// context.Context. No method here writes to logs, databases, or caches.
type runtimeAuthState struct {
	authorization        string
	scopedAuthorizations map[string]string
}

// WithRuntimeAuth attaches an outbound MCP authorization header value to ctx
// for the duration of the current request/run. Blank values are ignored so legacy
// callers behave identically to having no runtime header.
func WithRuntimeAuth(ctx context.Context, authorization string) context.Context {
	if ctx == nil || strings.TrimSpace(authorization) == "" {
		return ctx
	}
	existing, _ := ctx.Value(runtimeAuthContextKey{}).(*runtimeAuthState)
	next := &runtimeAuthState{
		authorization: authorization,
	}
	if existing != nil && len(existing.scopedAuthorizations) > 0 {
		cloned := make(map[string]string, len(existing.scopedAuthorizations))
		for k, v := range existing.scopedAuthorizations {
			cloned[k] = v
		}
		next.scopedAuthorizations = cloned
	}
	return context.WithValue(ctx, runtimeAuthContextKey{}, next)
}

// RuntimeAuthFromContext returns the ephemeral runtime authorization value from ctx.
func RuntimeAuthFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	state, ok := ctx.Value(runtimeAuthContextKey{}).(*runtimeAuthState)
	if !ok || state == nil || strings.TrimSpace(state.authorization) == "" {
		return "", false
	}
	return state.authorization, true
}

// RuntimeAuthForScope resolves a scope-specific runtime token if set, falling back
// to the default X-MCP-Authorization token (preserving single-header OPT-02-A
// compatibility while keeping auth_scope extensibility ready).
func RuntimeAuthForScope(ctx context.Context, authScope string) (string, bool) {
	if ctx == nil {
		return "", false
	}
	state, ok := ctx.Value(runtimeAuthContextKey{}).(*runtimeAuthState)
	if !ok || state == nil {
		return "", false
	}
	scope := strings.TrimSpace(authScope)
	if scope != "" && len(state.scopedAuthorizations) > 0 {
		if val, exists := state.scopedAuthorizations[scope]; exists && strings.TrimSpace(val) != "" {
			return val, true
		}
	}
	if strings.TrimSpace(state.authorization) == "" {
		return "", false
	}
	return state.authorization, true
}

// HasRuntimeAuth reports whether ctx carries a non-empty outbound MCP authorization value.
func HasRuntimeAuth(ctx context.Context) bool {
	_, ok := RuntimeAuthFromContext(ctx)
	return ok
}
