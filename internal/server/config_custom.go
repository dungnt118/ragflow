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

package server

import (
	"os"
	"strings"
)

// MCPDynamicAuthEnabled controls whether outbound dynamic MCP authorization is
// active. Defaults to true (every MCP server & widget remains opt-in), and acts
// as an instant kill-switch when set to "false", "0", "no", or "off".
func MCPDynamicAuthEnabled() bool {
	raw, exists := os.LookupEnv("RAGFLOW_MCP_DYNAMIC_AUTH_ENABLED")
	if !exists {
		return true
	}
	trimmed := strings.TrimSpace(strings.ToLower(raw))
	if trimmed == "" {
		return true
	}
	switch trimmed {
	case "false", "0", "no", "off":
		return false
	default:
		return true
	}
}

// MCPDynamicAuthRequireHTTPS reports whether dynamic MCP server URLs must use
// https:// (RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS). Defaults to false to keep
// local/staging testing frictionless and can be enabled strictly in production.
func MCPDynamicAuthRequireHTTPS() bool {
	raw, exists := os.LookupEnv("RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS")
	if !exists {
		return false
	}
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "true", "1", "yes", "on":
		return true
	default:
		return false
	}
}

// MCPDynamicAuthAllowedHosts returns an optional comma-separated host allowlist
// (RAGFLOW_MCP_DYNAMIC_AUTH_ALLOWED_HOSTS) for dynamic MCP servers.
func MCPDynamicAuthAllowedHosts() []string {
	raw := strings.TrimSpace(os.Getenv("RAGFLOW_MCP_DYNAMIC_AUTH_ALLOWED_HOSTS"))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.ToLower(strings.TrimSpace(p)); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
