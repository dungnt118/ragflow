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

	"ragflow/internal/entity"
)

// RequeueRecoveredTask republishes a task that stale-RUNNING recovery
// transitioned back to SCHEDULED onto its resolved ingestion priority lane.
func (s *IngestionTaskService) RequeueRecoveredTask(ctx context.Context, task *entity.IngestionTask) error {
	if s == nil || task == nil {
		return fmt.Errorf("requeue recovered task: nil service or task")
	}
	_, err := s.enqueueTask(ctx, task, nil)
	return err
}
