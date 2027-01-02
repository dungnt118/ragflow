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
	"fmt"

	"ragflow/internal/common"
	"ragflow/internal/entity"
	extrecovery "ragflow/internal/ext/recovery"
)

func (e *Ingestor) recoverStaleRunningTasksBestEffort(ctx context.Context, startup bool) {
	if err := e.recoverStaleRunningTasks(ctx, startup); err != nil {
		common.Warn(fmt.Sprintf("recover stale RUNNING ingestion tasks (startup=%v): %v", startup, err))
	}
}

// isTaskLocallyClaimed reports whether taskID is currently owned by a worker
// goroutine inside this ingestor process.
func (e *Ingestor) isTaskLocallyClaimed(taskID string) bool {
	e.tasksMu.RLock()
	_, ok := e.currentTasks[taskID]
	e.tasksMu.RUnlock()
	return ok
}

// recoverStaleRunningTasks delegates stranded RUNNING task recovery to the
// isolated internal/ext/recovery package.
func (e *Ingestor) recoverStaleRunningTasks(ctx context.Context, startup bool) error {
	if e == nil || e.deps == nil || e.deps.DB == nil || e.ingestionTaskSvc == nil {
		return nil
	}
	hooks := extrecovery.Hooks{
		DB:               e.deps.DB,
		KV:               e.deps.KV,
		IsLocallyClaimed: e.isTaskLocallyClaimed,
		BrokerIdle:       e.brokerIdle,
		RequeueTask:      e.ingestionTaskSvc.RequeueRecoveredTask,
		MarkTaskFailed: func(fctx context.Context, task *entity.IngestionTask, reason string) error {
			if err := e.ingestionTaskSvc.MarkFailed(fctx, task.ID, reason); err != nil {
				return err
			}
			e.recordTerminalPipelineLog(fctx, task, string(entity.TaskStatusFail), reason)
			return nil
		},
	}
	_, err := extrecovery.RecoverStaleRunningTasks(ctx, extrecovery.DefaultConfig(), hooks, startup)
	return err
}
