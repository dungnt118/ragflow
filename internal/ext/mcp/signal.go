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

package mcp

import (
	"context"
	"encoding/json"
	"strings"

	extt0 "ragflow/internal/ext/t0cache"
	mcpclient "ragflow/internal/mcp/client"
)

const (
	// EventAuthExpired signals the widget to perform a bounded reactive token refresh.
	EventAuthExpired = "mcp_auth_expired"
	// EventAuthCleared signals the widget that the session token was revoked/invalidated.
	EventAuthCleared = "mcp_auth_cleared"
)

// AuthSignalPayload is the strict SSE data contract shared with the frontend bridge.
// It carries only an allowlisted error code and tool name (never tokens or raw bodies).
type AuthSignalPayload struct {
	ErrorCode string `json:"error_code"`
	Tool      string `json:"tool"`
}

// AuthSignalEmitter forwards an SSE event type and JSON data string to the active run stream.
type AuthSignalEmitter func(event, jsonData string)

type authSignalEmitterKey struct{}

// WithAuthSignalEmitter attaches an SSE event emitter to ctx for dynamic MCP auth signals.
func WithAuthSignalEmitter(ctx context.Context, emit AuthSignalEmitter) context.Context {
	if ctx == nil || emit == nil {
		return ctx
	}
	return context.WithValue(ctx, authSignalEmitterKey{}, emit)
}

// EmitAuthSignal emits an allowlisted auth SSE event when an emitter is registered on ctx.
func EmitAuthSignal(ctx context.Context, event, errorCode, toolName string) {
	if ctx == nil {
		return
	}
	if event != EventAuthExpired && event != EventAuthCleared {
		return
	}
	extt0.MarkAuthSignal(ctx)
	emit, ok := ctx.Value(authSignalEmitterKey{}).(AuthSignalEmitter)
	if !ok || emit == nil {
		return
	}
	code := mcpclient.NormalizeAllowlistedErrorCode(errorCode)
	if code == "" {
		if event == EventAuthExpired {
			code = "TOKEN_EXPIRED"
		} else {
			code = "CREDENTIAL_REVOKED"
		}
	}
	payload, err := json.Marshal(AuthSignalPayload{
		ErrorCode: code,
		Tool:      strings.TrimSpace(toolName),
	})
	if err != nil {
		return
	}
	emit(event, string(payload))
}

// ClassifyAuth401Event maps an upstream HTTP 401 CONTRACT-01 errorCode into the
// required SSE event name and canonical allowlisted error code.
func ClassifyAuth401Event(errorCode string) (event string, normalizedCode string) {
	code := mcpclient.NormalizeAllowlistedErrorCode(errorCode)
	switch code {
	case "CREDENTIAL_REVOKED", "ACCOUNT_DISABLED", "IDENTITY_NOT_FOUND", "INVALID_OAUTH_CLAIMS":
		return EventAuthCleared, code
	case "TOKEN_EXPIRED", "":
		return EventAuthExpired, "TOKEN_EXPIRED"
	default:
		return EventAuthExpired, "TOKEN_EXPIRED"
	}
}
