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

package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// AuthMode selects static persisted credentials or ephemeral per-request runtime authorization.
type AuthMode string

const (
	AuthModeStatic  AuthMode = "static"
	AuthModeDynamic AuthMode = "dynamic"
)

// AuthScheme controls how the runtime credential is formatted into TargetHeader.
type AuthScheme string

const (
	AuthSchemePassthrough AuthScheme = "passthrough"
	AuthSchemeBearer      AuthScheme = "bearer"
)

const (
	DefaultTargetHeader = "Authorization"
	AuthPolicyVarKey    = "auth_policy"
)

var (
	ErrMCPAuthRequired        = errors.New("mcp runtime authorization header required")
	ErrMCPDynamicAuthDisabled = errors.New("mcp dynamic authorization is disabled")
	ErrMCPRedirectBlocked     = errors.New("mcp outbound redirect blocked")
	ErrMCPCrossOriginEndpoint = errors.New("mcp SSE endpoint origin mismatch")
	ErrMCPInvalidAuthPolicy   = errors.New("invalid mcp auth policy")
)

// UpstreamAuthError records a non-2xx HTTP 401/403 authorization rejection from an
// upstream MCP server without exposing the raw response body or tokens.
type UpstreamAuthError struct {
	StatusCode int
	Method     string
}

func (e *UpstreamAuthError) Error() string {
	if e == nil {
		return "MCP server rejected authorization"
	}
	if e.Method != "" {
		return fmt.Sprintf("MCP server returned HTTP %d for %s (upstream authorization rejected)", e.StatusCode, e.Method)
	}
	return fmt.Sprintf("MCP server returned HTTP %d (upstream authorization rejected)", e.StatusCode)
}

// IsUpstreamAuthRejection returns the upstream HTTP status code if err wraps UpstreamAuthError (401/403).
func IsUpstreamAuthRejection(err error) (int, bool) {
	var authErr *UpstreamAuthError
	if errors.As(err, &authErr) && authErr != nil {
		return authErr.StatusCode, true
	}
	return 0, false
}

// AuthPolicy stores additive outbound authentication behavior under MCPServer.Variables["auth_policy"].
type AuthPolicy struct {
	Mode         AuthMode   `json:"mode"`
	TargetHeader string     `json:"target_header,omitempty"`
	Scheme       AuthScheme `json:"scheme,omitempty"`
	AuthScope    string     `json:"auth_scope,omitempty"`
}

var rfc7230TokenRegex = regexp.MustCompile(`^[A-Za-z0-9!#$%&'*+\-.^_` + "`" + `|~]{1,64}$`)

// forbiddenTargetHeaders blocks hop-by-hop, transport-framing, proxy, and MCP
// protocol headers from being overwritten by TargetHeader configuration.
var forbiddenTargetHeaders = map[string]struct{}{
	"host":              {},
	"content-length":    {},
	"transfer-encoding": {},
	"connection":        {},
	"keep-alive":        {},
	"upgrade":           {},
	"te":                {},
	"trailer":           {},
	"proxy-connection":  {},
	"content-type":      {},
	"accept":            {},
	"mcp-session-id":    {},
	"origin":            {},
	"referer":           {},
	"cookie":            {},
	"x-forwarded-for":   {},
	"x-real-ip":         {},
}

// ValidateTargetHeader checks that targetHeader is a valid RFC 7230 HTTP header name
// and is not a forbidden hop-by-hop/protocol header. Empty input defaults to "Authorization".
func ValidateTargetHeader(targetHeader string) (string, error) {
	trimmed := strings.TrimSpace(targetHeader)
	if trimmed == "" {
		return DefaultTargetHeader, nil
	}
	if !rfc7230TokenRegex.MatchString(trimmed) {
		return "", fmt.Errorf("%w: target_header must be a valid RFC 7230 header name", ErrMCPInvalidAuthPolicy)
	}
	if _, forbidden := forbiddenTargetHeaders[strings.ToLower(trimmed)]; forbidden {
		return "", fmt.Errorf("%w: target_header %q is reserved and cannot be used", ErrMCPInvalidAuthPolicy, trimmed)
	}
	return trimmed, nil
}

// DefaultAuthPolicy returns the backward-compatible static authentication policy.
func DefaultAuthPolicy() AuthPolicy {
	return AuthPolicy{
		Mode:         AuthModeStatic,
		TargetHeader: DefaultTargetHeader,
		Scheme:       AuthSchemePassthrough,
	}
}

// ParseAuthPolicy validates and normalizes variables["auth_policy"]. Absence yields static defaults.
func ParseAuthPolicy(variables map[string]any) (AuthPolicy, error) {
	def := DefaultAuthPolicy()
	if len(variables) == 0 {
		return def, nil
	}
	raw, exists := variables[AuthPolicyVarKey]
	if !exists || raw == nil {
		return def, nil
	}

	var decoded AuthPolicy
	switch v := raw.(type) {
	case AuthPolicy:
		decoded = v
	case *AuthPolicy:
		if v == nil {
			return def, nil
		}
		decoded = *v
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return def, nil
		}
		if err := json.Unmarshal([]byte(trimmed), &decoded); err != nil {
			return AuthPolicy{}, fmt.Errorf("%w: malformed auth_policy JSON", ErrMCPInvalidAuthPolicy)
		}
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return AuthPolicy{}, fmt.Errorf("%w: invalid auth_policy object", ErrMCPInvalidAuthPolicy)
		}
		if err := json.Unmarshal(b, &decoded); err != nil {
			return AuthPolicy{}, fmt.Errorf("%w: invalid auth_policy fields", ErrMCPInvalidAuthPolicy)
		}
	}

	mode := AuthMode(strings.ToLower(strings.TrimSpace(string(decoded.Mode))))
	if mode == "" {
		mode = AuthModeStatic
	}
	if mode != AuthModeStatic && mode != AuthModeDynamic {
		return AuthPolicy{}, fmt.Errorf("%w: unsupported mode %q (only \"static\" or \"dynamic\" allowed)", ErrMCPInvalidAuthPolicy, decoded.Mode)
	}

	scheme := AuthScheme(strings.ToLower(strings.TrimSpace(string(decoded.Scheme))))
	if scheme == "" {
		scheme = AuthSchemePassthrough
	}
	if scheme != AuthSchemePassthrough && scheme != AuthSchemeBearer {
		return AuthPolicy{}, fmt.Errorf("%w: unsupported scheme %q (only \"passthrough\" or \"bearer\" allowed)", ErrMCPInvalidAuthPolicy, decoded.Scheme)
	}

	header, err := ValidateTargetHeader(decoded.TargetHeader)
	if err != nil {
		return AuthPolicy{}, err
	}

	authScope := strings.TrimSpace(decoded.AuthScope)
	if len(authScope) > 64 || strings.ContainsAny(authScope, "\r\n\x00") {
		return AuthPolicy{}, fmt.Errorf("%w: invalid auth_scope", ErrMCPInvalidAuthPolicy)
	}

	return AuthPolicy{
		Mode:         mode,
		TargetHeader: header,
		Scheme:       scheme,
		AuthScope:    authScope,
	}, nil
}

// ExtractAuthPolicy parses auth_policy and safely falls back to static if variables has no valid policy.
func ExtractAuthPolicy(variables map[string]any) AuthPolicy {
	policy, err := ParseAuthPolicy(variables)
	if err != nil {
		return DefaultAuthPolicy()
	}
	return policy
}

// HasValidRuntimeAuthForPolicy reports whether ctx carries a non-empty runtime
// credential satisfying policy.AuthScope and policy.Scheme (rejecting bare
// "Bearer" with no token payload for bearer scheme so omission applies cleanly).
func HasValidRuntimeAuthForPolicy(ctx context.Context, policy AuthPolicy) bool {
	raw, ok := RuntimeAuthForScope(ctx, policy.AuthScope)
	if !ok {
		return false
	}
	scheme := AuthScheme(strings.ToLower(strings.TrimSpace(string(policy.Scheme))))
	if scheme == "" {
		scheme = AuthSchemePassthrough
	}
	_, err := formatRuntimeAuthHeaderValue(raw, scheme)
	return err == nil
}

// ExtractTemplateVariables converts scalar MCP variable values to template strings
// with exact jsonValueString parity ("True"/"False"/"None"/FormatFloat), skipping
// metadata keys ("tools", "auth_policy") and compound map/slice values.
func ExtractTemplateVariables(values map[string]any) map[string]string {
	out := map[string]string{}
	for key, value := range values {
		if key == "tools" || key == AuthPolicyVarKey {
			continue
		}
		if text, ok := ScalarVariableString(value); ok {
			out[key] = text
		}
	}
	return out
}

// ScalarVariableString renders scalar JSON values into template substitution strings
// matching Python's string.Template.safe_substitute conventions.
func ScalarVariableString(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case json.Number:
		return v.String(), true
	case bool:
		if v {
			return "True", true
		}
		return "False", true
	case nil:
		return "None", true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32), true
	case int:
		return strconv.Itoa(v), true
	case int8:
		return strconv.FormatInt(int64(v), 10), true
	case int16:
		return strconv.FormatInt(int64(v), 10), true
	case int32:
		return strconv.FormatInt(int64(v), 10), true
	case int64:
		return strconv.FormatInt(v, 10), true
	case uint:
		return strconv.FormatUint(uint64(v), 10), true
	case uint8:
		return strconv.FormatUint(uint64(v), 10), true
	case uint16:
		return strconv.FormatUint(uint64(v), 10), true
	case uint32:
		return strconv.FormatUint(uint64(v), 10), true
	case uint64:
		return strconv.FormatUint(v, 10), true
	default:
		return "", false
	}
}

// ValidateDynamicServerURL enforces optional HTTPS and host allowlist hardening
// configured for dynamic MCP servers.
func ValidateDynamicServerURL(rawURL string, allowedHosts []string, requireHTTPS bool) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed == nil || strings.TrimSpace(parsed.Hostname()) == "" {
		return errors.New("invalid MCP server URL")
	}
	if requireHTTPS && !strings.EqualFold(parsed.Scheme, "https") {
		return fmt.Errorf("%w: dynamic MCP server URL must use https when strict TLS is required", ErrMCPInvalidAuthPolicy)
	}
	if len(allowedHosts) > 0 {
		host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
		matched := false
		for _, pattern := range allowedHosts {
			p := strings.ToLower(strings.TrimSpace(pattern))
			if p == "" {
				continue
			}
			if strings.HasPrefix(p, "*.") {
				suffix := p[1:] // ".domain.tld"
				if len(host) > len(suffix) && strings.HasSuffix(host, suffix) {
					matched = true
					break
				}
			} else if host == p {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("%w: host %q is not in dynamic MCP allowed hosts", ErrMCPInvalidAuthPolicy, host)
		}
	}
	return nil
}

// ResolveOutboundHeaders computes the exact HTTP headers sent to an upstream MCP server.
// Static mode preserves legacy template substitution; dynamic mode injects runtime
// context credentials into TargetHeader (normalized per Scheme) and strips any matching
// static header or authorization_token variable.
func ResolveOutboundHeaders(ctx context.Context, rawHeaders, rawVars map[string]string, policy AuthPolicy) (map[string]string, error) {
	mode := AuthMode(strings.ToLower(strings.TrimSpace(string(policy.Mode))))
	if mode == "" || mode == AuthModeStatic {
		return renderHeaders(rawHeaders, rawVars)
	}
	if mode != AuthModeDynamic {
		return nil, fmt.Errorf("%w: unsupported mode %q", ErrMCPInvalidAuthPolicy, policy.Mode)
	}

	targetHeader, err := ValidateTargetHeader(policy.TargetHeader)
	if err != nil {
		return nil, err
	}
	scheme := AuthScheme(strings.ToLower(strings.TrimSpace(string(policy.Scheme))))
	if scheme == "" {
		scheme = AuthSchemePassthrough
	}
	if scheme != AuthSchemePassthrough && scheme != AuthSchemeBearer {
		return nil, fmt.Errorf("%w: unsupported scheme %q", ErrMCPInvalidAuthPolicy, policy.Scheme)
	}

	sanitizedVars := make(map[string]string, len(rawVars))
	for k, v := range rawVars {
		if strings.EqualFold(k, "authorization_token") {
			continue
		}
		sanitizedVars[k] = v
	}

	rendered, err := renderHeaders(rawHeaders, sanitizedVars)
	if err != nil {
		return nil, err
	}
	for k := range rendered {
		if strings.EqualFold(k, targetHeader) {
			delete(rendered, k)
		}
	}

	rawAuth, ok := RuntimeAuthForScope(ctx, policy.AuthScope)
	if !ok {
		return nil, ErrMCPAuthRequired
	}
	formattedAuth, err := formatRuntimeAuthHeaderValue(rawAuth, scheme)
	if err != nil {
		return nil, err
	}
	rendered[targetHeader] = formattedAuth
	return rendered, nil
}

func formatRuntimeAuthHeaderValue(raw string, scheme AuthScheme) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ErrMCPAuthRequired
	}
	if strings.ContainsAny(trimmed, "\r\n\x00") {
		return "", ErrMCPInvalidAuthPolicy
	}
	switch scheme {
	case AuthSchemePassthrough, "":
		return trimmed, nil
	case AuthSchemeBearer:
		if strings.EqualFold(trimmed, "bearer") {
			return "", ErrMCPAuthRequired
		}
		if len(trimmed) >= 7 && strings.EqualFold(trimmed[:7], "bearer ") {
			bare := strings.TrimSpace(trimmed[7:])
			if bare == "" {
				return "", ErrMCPAuthRequired
			}
			return "Bearer " + bare, nil
		}
		return "Bearer " + trimmed, nil
	default:
		return "", fmt.Errorf("%w: unsupported scheme %q", ErrMCPInvalidAuthPolicy, scheme)
	}
}

var authSchemeValueRegex = regexp.MustCompile(`(?i)\b(Bearer|Basic)\s+[A-Za-z0-9\-._~+/]+=*`)

// SanitizeDynamicToolText scrubs the runtime raw/bare credential from ctx and any
// Bearer/Basic auth patterns before tool output enters the LLM prompt, and truncates
// at a valid UTF-8 rune boundary when maxBytes > 0 (passing maxBytes <= 0 retains full
// length for successful structured JSON payloads per OBSERVATION-01).
func SanitizeDynamicToolText(ctx context.Context, text string, maxBytes int) string {
	if text == "" {
		return ""
	}
	out := text
	candidates := collectRuntimeSecretCandidates(ctx)
	for _, secret := range candidates {
		out = strings.ReplaceAll(out, secret, "[REDACTED]")
	}
	out = authSchemeValueRegex.ReplaceAllString(out, "$1 [REDACTED]")

	if maxBytes > 0 && len(out) > maxBytes {
		const suffix = "…[truncated]"
		limit := maxBytes - len(suffix)
		if limit < 0 {
			limit = 0
		}
		out = truncateUTF8(out, limit) + suffix
	}
	return out
}

func collectRuntimeSecretCandidates(ctx context.Context) []string {
	if ctx == nil {
		return nil
	}
	state, ok := ctx.Value(runtimeAuthContextKey{}).(*runtimeAuthState)
	if !ok || state == nil {
		return nil
	}
	seen := map[string]struct{}{}
	addCandidate := func(val string) {
		trimmed := strings.TrimSpace(val)
		if len(trimmed) >= 8 {
			seen[trimmed] = struct{}{}
		}
		for _, prefix := range []string{"bearer ", "basic "} {
			if len(trimmed) > len(prefix) && strings.EqualFold(trimmed[:len(prefix)], prefix) {
				bare := strings.TrimSpace(trimmed[len(prefix):])
				if len(bare) >= 8 {
					seen[bare] = struct{}{}
				}
			}
		}
	}
	addCandidate(state.authorization)
	for _, val := range state.scopedAuthorizations {
		addCandidate(val)
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i]) != len(out[j]) {
			return len(out[i]) > len(out[j])
		}
		return out[i] < out[j]
	})
	return out
}

func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	if maxBytes <= 0 {
		return ""
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	if cut == 0 {
		return ""
	}
	// If the rune starting at cut extends past maxBytes, step back to before it.
	r, size := utf8.DecodeRuneInString(s[cut:])
	if r == utf8.RuneError || cut+size > maxBytes {
		return s[:cut]
	}
	return s[:cut]
}

// applyMCPClientSecurityGuards clones client and installs a strict CheckRedirect
// blocker so outbound MCP authorization headers cannot be bounced to another host.
func applyMCPClientSecurityGuards(client *http.Client) *http.Client {
	if client == nil {
		return nil
	}
	guarded := *client
	guarded.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return ErrMCPRedirectBlocked
	}
	return &guarded
}

// CloneVariablesWithDynamicRedaction copies variables cleanly for callers that need safe maps.
func CloneVariablesWithoutToolsAndPolicy(values map[string]any) map[string]string {
	return ExtractTemplateVariables(maps.Clone(values))
}
