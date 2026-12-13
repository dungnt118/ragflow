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

package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/eino-contrib/jsonschema"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/permission"
)

// StructureNavRunner executes navigate_structure on behalf of canvas agents.
// Wired at server bootstrap so internal/agent/tool stays decoupled from
// internal/agentic_rag.
type StructureNavRunner func(ctx context.Context, tenantID string, datasetIDs []string, argsJSON string) (string, error)

var (
	structureNavRunnerMu sync.RWMutex
	structureNavRunner   StructureNavRunner
)

// SetStructureNavRunner installs the runner used by the canvas navigate_structure tool.
func SetStructureNavRunner(fn StructureNavRunner) {
	structureNavRunnerMu.Lock()
	structureNavRunner = fn
	structureNavRunnerMu.Unlock()
}

// GetStructureNavRunner returns the installed canvas navigate_structure runner.
func GetStructureNavRunner() StructureNavRunner {
	structureNavRunnerMu.RLock()
	fn := structureNavRunner
	structureNavRunnerMu.RUnlock()
	return fn
}

type canvasNavigateStructureArgs struct {
	DatasetIDs []string `json:"dataset_ids,omitempty"`
}

// CanvasNavigateStructureTool exposes navigate_structure inside Agent Canvas
// workflows while enforcing canvas dependencies and backend document scope.
type CanvasNavigateStructureTool struct {
	defaultDatasetIDs []string
}

// NewCanvasNavigateStructureTool returns a canvas-compatible navigate_structure tool.
func NewCanvasNavigateStructureTool(defaultDatasetIDs ...string) *CanvasNavigateStructureTool {
	return &CanvasNavigateStructureTool{defaultDatasetIDs: append([]string(nil), defaultDatasetIDs...)}
}

func buildCanvasNavigateStructureTool(params map[string]any) (einotool.BaseTool, error) {
	return NewCanvasNavigateStructureTool(extractStringSliceParam(params, "dataset_ids", "kb_ids")...), nil
}

func (t *CanvasNavigateStructureTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	schemaJSON := `{
  "type": "object",
  "properties": {
    "query": {
      "type": "string",
      "description": "REQUIRED: question or keywords to match compiled entity/relation structure."
    },
    "doc_id": {
      "type": "string",
      "description": "Optional single document id to inspect."
    },
    "doc_ids": {
      "type": "array",
      "description": "Optional document ids to restrict drill-down to.",
      "items": { "type": "string" },
      "maxItems": 10
    },
    "kind": {
      "type": "string",
      "description": "Optional structure kind filter (tree | graph | pageindex | mindmap | timeline)."
    },
    "keywords": {
      "type": "string",
      "description": "Optional comma-separated keywords to refine outline matching."
    },
    "dataset_ids": {
      "type": "array",
      "description": "Optional dataset ids to restrict to.",
      "items": { "type": "string" },
      "maxItems": 10
    }
  },
  "required": ["query"]
}`
	s := &jsonschema.Schema{}
	if err := json.Unmarshal([]byte(schemaJSON), s); err != nil {
		return nil, fmt.Errorf("navigate_structure: parse schema: %w", err)
	}
	return &schema.ToolInfo{
		Name:        "navigate_structure",
		Desc:        "Drill into documents' compiled structure (entity/relation/TOC outline) and return relevant chunk pointers.",
		ParamsOneOf: schema.NewParamsOneOfByJSONSchema(s),
	}, nil
}

func (t *CanvasNavigateStructureTool) InvokableRun(ctx context.Context, argumentsInJSON string, _ ...einotool.Option) (string, error) {
	var args canvasNavigateStructureArgs
	if argumentsInJSON != "" {
		if err := json.Unmarshal([]byte(argumentsInJSON), &args); err != nil {
			return "", fmt.Errorf("navigate_structure: parse arguments: %w", err)
		}
	}
	tenantID := canvasTenantID(ctx)
	requested := args.DatasetIDs
	if len(requested) == 0 && len(t.defaultDatasetIDs) > 0 {
		requested = t.defaultDatasetIDs
	}
	datasetIDs := canvasDatasetIDs(ctx, requested)
	if len(datasetIDs) > 0 {
		if err := CheckCanvasDependencies(ctx, dao.DB, permission.ResourceKindDataset, datasetIDs); err != nil {
			return "", err
		}
	}
	if enforced, strict := common.EnforcedDocScopeFromContext(ctx); strict && len(enforced) == 0 {
		return `<structure_navigation count="0" error="no documents in the conversation scope"/>`, nil
	}
	runner := GetStructureNavRunner()
	if runner == nil {
		return `<structure_navigation count="0" error="navigate_structure runner not configured"/>`, nil
	}
	return runner(ctx, tenantID, datasetIDs, argumentsInJSON)
}
