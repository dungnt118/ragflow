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
	"os"
	"strconv"
	"strings"
)

// DefaultAgenticTokenBudget is the default per-run token cap enforced across
// Agent Canvas and Chat pipelines unless overridden by config or environment.
const DefaultAgenticTokenBudget int64 = 64_000

// ResolveTokenBudget returns override when positive, otherwise reads
// RAGFLOW_AGENTIC_TOKEN_BUDGET, falling back to DefaultAgenticTokenBudget.
func ResolveTokenBudget(override int64) int64 {
	if override > 0 {
		return override
	}
	if raw := strings.TrimSpace(os.Getenv("RAGFLOW_AGENTIC_TOKEN_BUDGET")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			return parsed
		}
	}
	return DefaultAgenticTokenBudget
}

// TokenBudgetLimit reports the configured token ceiling, or 0 when unbudgeted.
func TokenBudgetLimit(ctx context.Context) int64 {
	if b := tokenBudgetFrom(ctx); b != nil {
		return b.limit
	}
	return 0
}
