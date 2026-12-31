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

package knowledge_compile

import (
	"context"
)

// PauseDataset pauses compilation for datasetID (manual operator pause or
// recovery control), moving inflight items back to backlog and clearing the claim.
func PauseDataset(ctx context.Context, datasetID, reason string) error {
	if pauser, ok := defaultClaimer.(Pauser); ok {
		return pauser.PauseDataset(ctx, datasetID, reason)
	}
	return nil
}

// ResumeDataset resumes a paused dataset back to pending (when backlog is non-empty)
// or idle, clears error_msg, and triggers worker notification.
func ResumeDataset(ctx context.Context, datasetID string) error {
	if pauser, ok := defaultClaimer.(Pauser); ok {
		return pauser.ResumeDataset(ctx, datasetID)
	}
	return nil
}
