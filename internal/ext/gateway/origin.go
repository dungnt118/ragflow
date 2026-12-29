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

package gateway

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// MaxAllowedParentOrigins caps the number of explicit or single-label wildcard
// origins permitted in widget_auth_config.allowed_parent_origins.
const MaxAllowedParentOrigins = 500

// NormalizeOriginPattern validates and normalizes an allowed origin pattern.
// Supported forms:
//   - Exact origin: http(s)://host[:port]
//   - Single-label DNS wildcard: http(s)://*.domain.tld[:port]
//
// Bare "*" is rejected here because callers treat it as a list-level sentinel.
// Paths, queries, fragments, userinfo, multi-label/partial wildcards, single-label
// TLD wildcards (e.g. https://*.com), and IP wildcards are rejected.
func NormalizeOriginPattern(raw string) (string, error) {
	if hasControlChars(raw) {
		return "", fmt.Errorf("origin %q contains control characters", raw)
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("origin cannot be empty")
	}
	if hasDisallowedOriginChars(trimmed) {
		return "", fmt.Errorf("origin %q contains whitespace or control characters", raw)
	}
	if strings.ContainsAny(trimmed, "?#") {
		return "", fmt.Errorf("origin %q must contain only scheme://host[:port] without path, query, or fragment", raw)
	}

	parsed, err := url.Parse(trimmed)
	if err != nil || parsed == nil {
		return "", fmt.Errorf("malformed origin %q", raw)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("origin %q must use http:// or https://", raw)
	}
	if parsed.User != nil || strings.Contains(parsed.Host, "@") {
		return "", fmt.Errorf("origin %q must not contain credentials", raw)
	}
	if parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.ForceQuery {
		return "", fmt.Errorf("origin %q must contain only scheme://host[:port] without path, query, or fragment", raw)
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("origin %q missing host", raw)
	}
	port, err := validatePort(parsed.Host, parsed.Port(), raw)
	if err != nil {
		return "", err
	}

	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	if host == "" {
		return "", fmt.Errorf("origin %q missing host", raw)
	}
	if err := validateOriginPatternHost(host, raw); err != nil {
		return "", err
	}
	return formatOrigin(scheme, host, port), nil
}

// ExtractNormalizedOrigin extracts and normalizes scheme://host[:port] from a
// runtime HTTP Origin or Referer header value. Wildcard hosts are rejected so
// callers cannot spoof a literal "*.domain.tld" Origin header.
func ExtractNormalizedOrigin(raw string) (string, error) {
	if hasControlChars(raw) {
		return "", fmt.Errorf("origin %q contains control characters", raw)
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("origin cannot be empty")
	}

	parsed, err := url.Parse(trimmed)
	if err != nil || parsed == nil {
		return "", fmt.Errorf("malformed origin %q", raw)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("origin %q must use http:// or https://", raw)
	}
	if parsed.User != nil || strings.Contains(parsed.Host, "@") {
		return "", fmt.Errorf("origin %q must not contain credentials", raw)
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("origin %q missing host", raw)
	}
	port, err := validatePort(parsed.Host, parsed.Port(), raw)
	if err != nil {
		return "", err
	}

	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	if host == "" {
		return "", fmt.Errorf("origin %q missing host", raw)
	}
	if strings.Contains(host, "*") {
		return "", fmt.Errorf("origin %q must not contain wildcard", raw)
	}
	if err := validateExactHost(host, raw); err != nil {
		return "", err
	}
	return formatOrigin(scheme, host, port), nil
}

// MatchOrigin reports whether rawCandidate (Origin or Referer URL) matches
// pattern (exact origin or single-label wildcard http(s)://*.domain.tld[:port]).
func MatchOrigin(pattern, rawCandidate string) bool {
	cScheme, cHost, cPort, ok := parseCandidateOrigin(rawCandidate)
	if !ok {
		return false
	}
	return matchPatternAgainstParts(pattern, cScheme, cHost, cPort)
}

// MatchOriginList reports whether rawCandidate (Origin or Referer URL) matches
// any pattern in patterns.
func MatchOriginList(patterns []string, rawCandidate string) bool {
	if len(patterns) == 0 {
		return false
	}
	cScheme, cHost, cPort, ok := parseCandidateOrigin(rawCandidate)
	if !ok {
		return false
	}
	for _, pattern := range patterns {
		if matchPatternAgainstParts(pattern, cScheme, cHost, cPort) {
			return true
		}
	}
	return false
}

// MatchStrictOriginList reports whether a strict HTTP Origin header value (no
// path, query, fragment, userinfo, or wildcard) matches any pattern in patterns.
func MatchStrictOriginList(patterns []string, rawOrigin string) bool {
	if len(patterns) == 0 {
		return false
	}
	cScheme, cHost, cPort, ok := parseStrictCandidateOrigin(rawOrigin)
	if !ok {
		return false
	}
	for _, pattern := range patterns {
		if matchPatternAgainstParts(pattern, cScheme, cHost, cPort) {
			return true
		}
	}
	return false
}

func parseStrictCandidateOrigin(rawOrigin string) (scheme, host, port string, ok bool) {
	normalized, err := NormalizeOriginPattern(rawOrigin)
	if err != nil {
		return "", "", "", false
	}
	parsed, err := url.Parse(normalized)
	if err != nil || parsed == nil {
		return "", "", "", false
	}
	h := strings.ToLower(parsed.Hostname())
	if strings.Contains(h, "*") {
		return "", "", "", false
	}
	return strings.ToLower(parsed.Scheme), h, parsed.Port(), true
}

func parseCandidateOrigin(rawCandidate string) (scheme, host, port string, ok bool) {
	normalized, err := ExtractNormalizedOrigin(rawCandidate)
	if err != nil {
		return "", "", "", false
	}
	parsed, err := url.Parse(normalized)
	if err != nil || parsed == nil {
		return "", "", "", false
	}
	return strings.ToLower(parsed.Scheme), strings.ToLower(parsed.Hostname()), parsed.Port(), true
}

func matchPatternAgainstParts(pattern, cScheme, cHost, cPort string) bool {
	normPattern, err := NormalizeOriginPattern(pattern)
	if err != nil {
		return false
	}
	pURL, err := url.Parse(normPattern)
	if err != nil || pURL == nil {
		return false
	}
	if strings.ToLower(pURL.Scheme) != cScheme || pURL.Port() != cPort {
		return false
	}
	pHost := strings.ToLower(pURL.Hostname())
	if strings.HasPrefix(pHost, "*.") {
		suffix := pHost[1:] // ".domain.tld"
		if !strings.HasSuffix(cHost, suffix) {
			return false
		}
		subdomain := strings.TrimSuffix(cHost, suffix)
		return isValidDNSLabel(subdomain)
	}
	return pHost == cHost
}

func validateOriginPatternHost(host, raw string) error {
	if !strings.Contains(host, "*") {
		return validateExactHost(host, raw)
	}
	if !strings.HasPrefix(host, "*.") {
		return fmt.Errorf("invalid wildcard origin %q: must use single-label *.domain.tld", raw)
	}
	base := strings.TrimPrefix(host, "*.")
	if base == "" || strings.Contains(base, "*") {
		return fmt.Errorf("invalid wildcard origin %q: multiple or bare wildcards are not allowed", raw)
	}
	if net.ParseIP(base) != nil {
		return fmt.Errorf("invalid wildcard origin %q: IP wildcards are not allowed", raw)
	}
	if strings.HasPrefix(base, ".") || strings.HasSuffix(base, ".") || strings.Contains(base, "..") {
		return fmt.Errorf("invalid wildcard origin %q: malformed base domain", raw)
	}
	labels := strings.Split(base, ".")
	if len(labels) < 2 {
		return fmt.Errorf("invalid wildcard origin %q: single-label TLD wildcard is not allowed", raw)
	}
	for _, label := range labels {
		if !isValidDNSLabel(label) {
			return fmt.Errorf("invalid wildcard origin %q: invalid domain label %q", raw, label)
		}
	}
	if isAllDigits(labels[len(labels)-1]) {
		return fmt.Errorf("invalid wildcard origin %q: numeric TLD / IP wildcard is not allowed", raw)
	}
	return nil
}

func validateExactHost(host, raw string) error {
	if net.ParseIP(host) != nil {
		return nil
	}
	if strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") || strings.Contains(host, "..") {
		return fmt.Errorf("origin %q has malformed host", raw)
	}
	labels := strings.Split(host, ".")
	for _, label := range labels {
		if !isValidDNSLabel(label) {
			return fmt.Errorf("origin %q has invalid host label %q", raw, label)
		}
	}
	return nil
}

func validatePort(rawHost, port, rawOrigin string) (string, error) {
	if strings.HasSuffix(rawHost, ":") {
		return "", fmt.Errorf("origin %q has empty port", rawOrigin)
	}
	if port == "" {
		return "", nil
	}
	if !isAllDigits(port) {
		return "", fmt.Errorf("origin %q has invalid port %q", rawOrigin, port)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("origin %q has out-of-range port %q", rawOrigin, port)
	}
	return port, nil
}

func formatOrigin(scheme, host, port string) string {
	formattedHost := host
	if strings.Contains(host, ":") {
		formattedHost = "[" + host + "]"
	}
	if port != "" {
		return fmt.Sprintf("%s://%s:%s", scheme, formattedHost, port)
	}
	return fmt.Sprintf("%s://%s", scheme, formattedHost)
}

func hasControlChars(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func hasDisallowedOriginChars(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] <= 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func isValidDNSLabel(label string) bool {
	if len(label) == 0 || len(label) > 63 {
		return false
	}
	if label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for i := 0; i < len(label); i++ {
		c := label[i]
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if !isLower && !isDigit && c != '-' {
			return false
		}
	}
	return true
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
