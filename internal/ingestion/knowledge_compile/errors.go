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
	"strings"
)

// IsTerminalCompileError reports whether err represents a non-transient model
// account/quota/permission/configuration failure (e.g. HTTP 401/402/403 or
// missing model config) that will fail identically on blind lease-reclaim retries
// and should pause dataset compilation until the operator resolves it and resumes.
func IsTerminalCompileError(err error) bool {
	if err == nil {
		return false
	}
	// Context cancellation/timeout and explicit transient errors remain retryable.
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, marker := range transientCompileErrorMarkers {
		if strings.Contains(msg, marker) {
			return false
		}
	}
	for _, marker := range terminalCompileErrorMarkers {
		if strings.Contains(msg, marker) {
			return true
		}
	}
	return false
}

var transientCompileErrorMarkers = []string{
	"429",
	"too many requests",
	"rate limit",
	"status 500",
	"status 502",
	"status 503",
	"status 504",
	"http 500",
	"http 502",
	"http 503",
	"http 504",
	"timeout",
	"deadline exceeded",
	"connection reset",
	"connection refused",
	"unexpected eof",
}

var terminalCompileErrorMarkers = []string{
	"status 401",
	"status code: 401",
	"http 401",
	" 401 ",
	"401:",
	"unauthorized",
	"invalid api key",
	"invalid_api_key",
	"incorrect api key",
	"authentication failed",
	"status 402",
	"status code: 402",
	"http 402",
	" 402 ",
	"402:",
	"payment required",
	"insufficient balance",
	"insufficient_quota",
	"insufficient quota",
	"credit balance",
	"status 403",
	"status code: 403",
	"http 403",
	" 403 ",
	"403:",
	"forbidden",
	"permission denied",
	"model_not_found",
	"model not found",
	"no default model configured",
	"llm_id is empty and no tenant default chat model available",
	"api key is empty",
}
