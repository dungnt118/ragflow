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

package entity

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

const (
	MaxWidgetAllowedParentOrigins = 20
	MaxToolNarrationPromptLength  = 2000
)

var ErrInvalidWidgetAuthConfig = errors.New("invalid widget_auth_config")

// WidgetAuthConfig stores opt-in dynamic outbound MCP authorization and
// intermediate tool-call narration settings at top-level
// user_canvas.dsl["widget_auth_config"].
// Empty AllowedParentOrigins represents Allow-All-Origin ('*') per DEC-03.
type WidgetAuthConfig struct {
	DynamicMCPAuthEnabled bool     `json:"dynamic_mcp_auth_enabled"`
	AllowedParentOrigins  []string `json:"allowed_parent_origins"`
	StrictOriginCheck     bool     `json:"strict_origin_check,omitempty"`
	StreamToolNarration   *bool    `json:"stream_tool_narration,omitempty"`
	ToolNarrationPrompt   string   `json:"tool_narration_prompt,omitempty"`
}

// EffectiveStreamToolNarration returns whether intermediate tool-call
// narration is enabled (default true when unset).
func (c *WidgetAuthConfig) EffectiveStreamToolNarration() bool {
	if c == nil || c.StreamToolNarration == nil {
		return true
	}
	return *c.StreamToolNarration
}

// DefaultWidgetAuthConfig returns opt-in disabled settings with Allow-All default.
func DefaultWidgetAuthConfig() *WidgetAuthConfig {
	defaultNarration := true
	return &WidgetAuthConfig{
		DynamicMCPAuthEnabled: false,
		AllowedParentOrigins:  []string{},
		StreamToolNarration:   &defaultNarration,
	}
}

// ExtractWidgetAuthConfig reads top-level dsl["widget_auth_config"].
func ExtractWidgetAuthConfig(container map[string]any) *WidgetAuthConfig {
	if len(container) == 0 {
		return nil
	}
	raw, ok := container["widget_auth_config"]
	if !ok || raw == nil {
		return nil
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var cfg WidgetAuthConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil
	}
	if cfg.AllowedParentOrigins == nil {
		cfg.AllowedParentOrigins = []string{}
	}
	return &cfg
}

// ValidateWidgetAuthConfig validates and normalizes a WidgetAuthConfig payload:
//   - [] or ["*"] normalizes to [] (Allow-All-Origin '*').
//   - Mixing "*" with explicit origins is rejected.
//   - At most 20 explicit origins, trimmed and deduped, strictly matching http(s)://host[:port].
func ValidateWidgetAuthConfig(cfg *WidgetAuthConfig) (*WidgetAuthConfig, error) {
	if cfg == nil {
		return nil, nil
	}
	seen := make(map[string]struct{})
	hasWildcard := false
	normalized := make([]string, 0, len(cfg.AllowedParentOrigins))

	for _, rawOrigin := range cfg.AllowedParentOrigins {
		trimmed := strings.TrimSpace(rawOrigin)
		if trimmed == "" {
			continue
		}
		if trimmed == "*" {
			hasWildcard = true
			continue
		}
		origin, err := normalizeStrictOrigin(trimmed)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidWidgetAuthConfig, err)
		}
		if _, exists := seen[origin]; exists {
			continue
		}
		seen[origin] = struct{}{}
		normalized = append(normalized, origin)
		if len(normalized) > MaxWidgetAllowedParentOrigins {
			return nil, fmt.Errorf("%w: allowed_parent_origins exceeds %d entries", ErrInvalidWidgetAuthConfig, MaxWidgetAllowedParentOrigins)
		}
	}

	if hasWildcard && len(normalized) > 0 {
		return nil, fmt.Errorf("%w: cannot mix '*' with explicit allowed_parent_origins", ErrInvalidWidgetAuthConfig)
	}
	if hasWildcard {
		normalized = []string{}
	}
	if cfg.StrictOriginCheck && len(normalized) == 0 {
		return nil, fmt.Errorf("%w: strict_origin_check requires at least one explicit allowed_parent_origins entry", ErrInvalidWidgetAuthConfig)
	}
	trimmedPrompt := strings.TrimSpace(cfg.ToolNarrationPrompt)
	if utf8.RuneCountInString(trimmedPrompt) > MaxToolNarrationPromptLength {
		return nil, fmt.Errorf("%w: tool_narration_prompt exceeds %d characters", ErrInvalidWidgetAuthConfig, MaxToolNarrationPromptLength)
	}
	var streamCopy *bool
	if cfg.StreamToolNarration != nil {
		v := *cfg.StreamToolNarration
		streamCopy = &v
	}
	return &WidgetAuthConfig{
		DynamicMCPAuthEnabled: cfg.DynamicMCPAuthEnabled,
		AllowedParentOrigins:  normalized,
		StrictOriginCheck:     cfg.StrictOriginCheck,
		StreamToolNarration:   streamCopy,
		ToolNarrationPrompt:   trimmedPrompt,
	}, nil
}

// SanitizePublicWidgetAuthConfig returns a safe copy for public /inputs responses.
// Internal tool_narration_prompt instructions are stripped so private system
// prompts are never leaked over public endpoints.
func SanitizePublicWidgetAuthConfig(cfg *WidgetAuthConfig) *WidgetAuthConfig {
	if cfg == nil {
		return DefaultWidgetAuthConfig()
	}
	validated, err := ValidateWidgetAuthConfig(cfg)
	if err != nil || validated == nil {
		return DefaultWidgetAuthConfig()
	}
	effectiveNarration := validated.EffectiveStreamToolNarration()
	return &WidgetAuthConfig{
		DynamicMCPAuthEnabled: validated.DynamicMCPAuthEnabled,
		AllowedParentOrigins:  validated.AllowedParentOrigins,
		StrictOriginCheck:     validated.StrictOriginCheck,
		StreamToolNarration:   &effectiveNarration,
		ToolNarrationPrompt:   "",
	}
}

// WidgetOriginWarning returns an advisory warning when AllowedParentOrigins is
// unset/wildcard so publish UIs can alert operators to configure an allowlist.
func WidgetOriginWarning(cfg *WidgetAuthConfig) string {
	if cfg == nil || len(cfg.AllowedParentOrigins) == 0 {
		return "allowed_parent_origins is empty (wildcard '*'): consider adding explicit origins and enabling strict_origin_check before production widget embed."
	}
	return ""
}

// IsOriginAllowed enforces StrictOriginCheck against AllowedParentOrigins.
// Accepts raw Origin or Referer URLs and extracts scheme://host[:port].
func IsOriginAllowed(cfg *WidgetAuthConfig, rawOrigin string) (bool, string) {
	if cfg == nil || !cfg.StrictOriginCheck {
		return true, ""
	}
	if len(cfg.AllowedParentOrigins) == 0 {
		return false, "strict_origin_check enabled with empty allowed_parent_origins"
	}
	trimmed := strings.TrimSpace(rawOrigin)
	if trimmed == "" {
		return false, "missing Origin/Referer header"
	}
	origin, err := extractNormalizedOrigin(trimmed)
	if err != nil {
		return false, err.Error()
	}
	for _, allowed := range cfg.AllowedParentOrigins {
		if strings.EqualFold(strings.TrimSpace(allowed), origin) {
			return true, ""
		}
	}
	return false, fmt.Sprintf("origin %q is not in allowed_parent_origins", origin)
}

func extractNormalizedOrigin(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed == nil {
		return "", fmt.Errorf("malformed origin %q", raw)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("origin %q must use http:// or https://", raw)
	}
	if parsed.User != nil {
		return "", fmt.Errorf("origin %q must not contain credentials", raw)
	}
	host := strings.TrimSpace(parsed.Hostname())
	if host == "" {
		return "", fmt.Errorf("origin %q missing host", raw)
	}
	port := parsed.Port()
	if port != "" {
		return fmt.Sprintf("%s://%s:%s", scheme, strings.ToLower(host), port), nil
	}
	return fmt.Sprintf("%s://%s", scheme, strings.ToLower(host)), nil
}

func normalizeStrictOrigin(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed == nil {
		return "", fmt.Errorf("malformed origin %q", raw)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("origin %q must use http:// or https://", raw)
	}
	if parsed.User != nil {
		return "", fmt.Errorf("origin %q must not contain credentials", raw)
	}
	host := strings.TrimSpace(parsed.Hostname())
	if host == "" {
		return "", fmt.Errorf("origin %q missing host", raw)
	}
	if parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("origin %q must contain only scheme://host[:port] without path, query, or fragment", raw)
	}
	port := parsed.Port()
	if port != "" {
		return fmt.Sprintf("%s://%s:%s", scheme, strings.ToLower(host), port), nil
	}
	return fmt.Sprintf("%s://%s", scheme, strings.ToLower(host)), nil
}
