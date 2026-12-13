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

// MetadataSearchRunner executes search_metadata on behalf of canvas agents.
// Wired at server bootstrap so internal/agent/tool stays decoupled from
// internal/agentic_rag.
type MetadataSearchRunner func(ctx context.Context, tenantID string, datasetIDs []string, argsJSON string) (string, error)

var (
	metadataSearchRunnerMu sync.RWMutex
	metadataSearchRunner   MetadataSearchRunner
)

// SetMetadataSearchRunner installs the runner used by the canvas search_metadata tool.
func SetMetadataSearchRunner(fn MetadataSearchRunner) {
	metadataSearchRunnerMu.Lock()
	metadataSearchRunner = fn
	metadataSearchRunnerMu.Unlock()
}

// GetMetadataSearchRunner returns the installed canvas search_metadata runner.
func GetMetadataSearchRunner() MetadataSearchRunner {
	metadataSearchRunnerMu.RLock()
	fn := metadataSearchRunner
	metadataSearchRunnerMu.RUnlock()
	return fn
}

type canvasMetadataSearchArgs struct {
	DatasetIDs []string `json:"dataset_ids,omitempty"`
}

// CanvasMetadataSearchTool exposes search_metadata as a first-class tool in
// Agent Canvas workflows while reusing the hardened agentic_rag backend and
// canvas dependency/scope enforcement.
type CanvasMetadataSearchTool struct {
	defaultDatasetIDs []string
}

// NewCanvasMetadataSearchTool returns a canvas-compatible search_metadata tool.
func NewCanvasMetadataSearchTool(defaultDatasetIDs ...string) *CanvasMetadataSearchTool {
	return &CanvasMetadataSearchTool{defaultDatasetIDs: append([]string(nil), defaultDatasetIDs...)}
}

func buildCanvasMetadataSearchTool(params map[string]any) (einotool.BaseTool, error) {
	return NewCanvasMetadataSearchTool(extractStringSliceParam(params, "dataset_ids", "kb_ids")...), nil
}

func (t *CanvasMetadataSearchTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	schemaJSON := `{
  "type": "object",
  "properties": {
    "filters": {
      "type": "array",
      "description": "REQUIRED: 1-10 metadata conditions. Each: {key, op, value}. key is a metadata field name; op is one of contains | = | != (≠) | > | < | >= (≥) | <= (≤) | start with | end with | not contains | in | not in | empty | not empty.",
      "items": {
        "type": "object",
        "properties": {
          "key": { "type": "string" },
          "op": { "type": "string" },
          "value": {}
        },
        "required": ["key", "op"]
      },
      "minItems": 1,
      "maxItems": 10
    },
    "logic": {
      "type": "string",
      "description": "How multiple filters combine: and (default) or or.",
      "enum": ["and", "or"]
    },
    "dataset_ids": {
      "type": "array",
      "description": "Optional dataset ids to restrict to (at most 10). When omitted, the canvas bound datasets are used.",
      "items": { "type": "string" },
      "maxItems": 10
    }
  },
  "required": ["filters"]
}`
	s := &jsonschema.Schema{}
	if err := json.Unmarshal([]byte(schemaJSON), s); err != nil {
		return nil, fmt.Errorf("search_metadata: parse schema: %w", err)
	}
	return &schema.ToolInfo{
		Name:        "search_metadata",
		Desc:        "Filter bound datasets by document metadata conditions and return matching doc_ids.",
		ParamsOneOf: schema.NewParamsOneOfByJSONSchema(s),
	}, nil
}

func (t *CanvasMetadataSearchTool) InvokableRun(ctx context.Context, argumentsInJSON string, _ ...einotool.Option) (string, error) {
	var args canvasMetadataSearchArgs
	if argumentsInJSON != "" {
		if err := json.Unmarshal([]byte(argumentsInJSON), &args); err != nil {
			return "", fmt.Errorf("search_metadata: parse arguments: %w", err)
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
		out, _ := json.Marshal(map[string]any{
			"kind":    "search_metadata",
			"doc_ids": []string{},
			"note":    "No documents are available within the enforced access scope.",
		})
		return string(out), nil
	}
	runner := GetMetadataSearchRunner()
	if runner == nil {
		out, _ := json.Marshal(map[string]any{
			"kind":    "search_metadata",
			"doc_ids": []string{},
			"note":    "search_metadata runner not configured",
		})
		return string(out), nil
	}
	return runner(ctx, tenantID, datasetIDs, argumentsInJSON)
}

func extractStringSliceParam(params map[string]any, keys ...string) []string {
	if len(params) == 0 {
		return nil
	}
	for _, key := range keys {
		raw, ok := params[key]
		if !ok || raw == nil {
			continue
		}
		switch v := raw.(type) {
		case []string:
			if len(v) > 0 {
				return append([]string(nil), v...)
			}
		case []any:
			out := make([]string, 0, len(v))
			for _, item := range v {
				if s, ok := item.(string); ok && s != "" {
					out = append(out, s)
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	return nil
}
