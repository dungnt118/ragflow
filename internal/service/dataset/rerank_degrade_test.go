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

package dataset

import (
	"context"
	"fmt"
	"testing"

	"ragflow/internal/entity/models"
	"ragflow/internal/service"
	"ragflow/internal/service/nlp"
)

func TestExecuteRetrievalWithRerankDegrade_FallsBackToHybridRRF(t *testing.T) {
	ctx := context.Background()
	rerankStub := models.NewRerankModel(nil, nil, nil, 0)

	var calls int
	res, err := service.ExecuteRetrievalWithFailoverAndRerankDegrade(
		ctx, "", "", "t1", "bad-rerank-id", nil,
		nil, rerankStub,
		nil,
		func(_ context.Context, _ *models.EmbeddingModel, rerank *models.RerankModel) (string, error) {
			calls++
			if rerank != nil {
				return "", fmt.Errorf("%w: timeout 503", nlp.ErrRerankModelSide)
			}
			return "hybrid-rrf-ok", nil
		},
	)
	if err != nil {
		t.Fatalf("expected graceful degradation to succeed, got err: %v", err)
	}
	if calls != 2 || res != "hybrid-rrf-ok" {
		t.Fatalf("calls=%d res=%q, want 2 calls and hybrid-rrf-ok", calls, res)
	}
}
