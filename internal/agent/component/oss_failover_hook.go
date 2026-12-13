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

package component

import (
	"context"
	"sync"
)

// OSSFallbackCandidate describes one resolved backup chat model for Agent Canvas
// execution without importing the service package into component.
type OSSFallbackCandidate struct {
	ModelID   string
	ModelName string
	Driver    string
	APIKey    string
	BaseURL   string
	Tripped   bool
}

type ossFailoverResolverFn func(ctx context.Context, tenantID, primaryModelID, primaryModelName string) (primaryTripped bool, backups []OSSFallbackCandidate)
type ossFailoverReporterFn func(ctx context.Context, tenantID, failedModelID string, err error)

var (
	ossFailoverHookMu sync.RWMutex
	ossResolveHook    ossFailoverResolverFn
	ossReportHook     ossFailoverReporterFn
)

// RegisterOSSFailoverHooks installs service-backed OSS tenant fallback resolution
// and circuit-breaker failure reporting for Agent Canvas components.
func RegisterOSSFailoverHooks(resolveFn ossFailoverResolverFn, reportFn ossFailoverReporterFn) {
	ossFailoverHookMu.Lock()
	defer ossFailoverHookMu.Unlock()
	ossResolveHook = resolveFn
	ossReportHook = reportFn
}

func resolveOSSFailoverCandidates(ctx context.Context, tenantID, primaryModelID, primaryModelName string) (bool, []OSSFallbackCandidate) {
	ossFailoverHookMu.RLock()
	fn := ossResolveHook
	ossFailoverHookMu.RUnlock()
	if fn == nil || tenantID == "" {
		return false, nil
	}
	return fn(ctx, tenantID, primaryModelID, primaryModelName)
}

func reportOSSModelFailure(ctx context.Context, tenantID, failedModelID string, err error) {
	ossFailoverHookMu.RLock()
	fn := ossReportHook
	ossFailoverHookMu.RUnlock()
	if fn == nil || tenantID == "" || failedModelID == "" {
		return
	}
	fn(ctx, tenantID, failedModelID, err)
}
