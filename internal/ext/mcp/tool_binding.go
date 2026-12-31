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
	"encoding/json"
	"fmt"
	"strings"

	mcpclient "ragflow/internal/mcp/client"
)

const maxVisibleToolNameLen = 64

// SanitizeVisibleToolName produces a model-facing MCP tool name matching both
// OpenAI's `^[a-zA-Z0-9_-]+$` and Gemini's `^[a-zA-Z_][a-zA-Z0-9_-]*$` limits
// (<= 64 chars) while preserving a unique `_<index>` suffix. The underlying
// wire name sent over JSON-RPC `tools/call` remains untouched on the adapter.
func SanitizeVisibleToolName(rawName string, toolIndex int) string {
	trimmed := strings.TrimSpace(rawName)
	var b strings.Builder
	b.Grow(len(trimmed))
	for _, r := range trimmed {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	sanitized := b.String()
	if sanitized == "" {
		sanitized = "mcp_tool"
	}
	first := sanitized[0]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || first == '_') {
		sanitized = "_" + sanitized
	}

	suffix := fmt.Sprintf("_%d", toolIndex)
	maxPrefix := maxVisibleToolNameLen - len(suffix)
	if maxPrefix <= 0 {
		if len(suffix) > maxVisibleToolNameLen {
			return suffix[len(suffix)-maxVisibleToolNameLen:]
		}
		return suffix
	}
	if len(sanitized) > maxPrefix {
		sanitized = sanitized[:maxPrefix]
	}
	return sanitized + suffix
}

// ResolveFallbackServerTools extracts cached tool descriptors from
// mcp_server.variables["tools"] when an Agent's saved MCP selection leaves its
// per-agent `tools` map empty. Both JSON object-map and array shapes are handled.
func ResolveFallbackServerTools(serverVariables map[string]any) map[string]mcpclient.Tool {
	if len(serverVariables) == 0 {
		return nil
	}
	rawTools, ok := serverVariables["tools"]
	if !ok || rawTools == nil {
		return nil
	}
	data, err := json.Marshal(rawTools)
	if err != nil {
		return nil
	}

	var toolMap map[string]mcpclient.Tool
	if err := json.Unmarshal(data, &toolMap); err == nil {
		out := make(map[string]mcpclient.Tool, len(toolMap))
		for key, tool := range toolMap {
			k := strings.TrimSpace(key)
			if k == "" {
				continue
			}
			if strings.TrimSpace(tool.Name) == "" {
				tool.Name = k
			}
			out[k] = tool
		}
		if len(out) == 0 {
			return nil
		}
		return out
	}

	var toolSlice []mcpclient.Tool
	if err := json.Unmarshal(data, &toolSlice); err == nil {
		out := make(map[string]mcpclient.Tool, len(toolSlice))
		for _, tool := range toolSlice {
			name := strings.TrimSpace(tool.Name)
			if name == "" {
				continue
			}
			tool.Name = name
			out[name] = tool
		}
		if len(out) == 0 {
			return nil
		}
		return out
	}

	return nil
}
