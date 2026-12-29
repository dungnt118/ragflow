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
	"strings"
	"testing"
)

func TestNormalizeOriginPattern_ValidAndInvalid(t *testing.T) {
	t.Parallel()

	validCases := []struct {
		raw  string
		want string
	}{
		{raw: "https://*.qltn.vn", want: "https://*.qltn.vn"},
		{raw: "  HTTPS://*.QLTN.VN  ", want: "https://*.qltn.vn"},
		{raw: "https://*.qltn.vn:8443", want: "https://*.qltn.vn:8443"},
		{raw: "http://*.app.local:3000", want: "http://*.app.local:3000"},
		{raw: "https://Portal.Demego.VN:8443", want: "https://portal.demego.vn:8443"},
		{raw: "http://localhost:3060", want: "http://localhost:3060"},
		{raw: "http://127.0.0.1:8080", want: "http://127.0.0.1:8080"},
		{raw: "http://[::1]:3000", want: "http://[::1]:3000"},
		{raw: "https://qltn.vn", want: "https://qltn.vn"},
	}
	for _, tc := range validCases {
		got, err := NormalizeOriginPattern(tc.raw)
		if err != nil {
			t.Errorf("NormalizeOriginPattern(%q) unexpected error: %v", tc.raw, err)
			continue
		}
		if got != tc.want {
			t.Errorf("NormalizeOriginPattern(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}

	invalidCases := []string{
		"",
		"   ",
		"*",
		"https://*",
		"https://*.",
		"https://*.com",
		"https://*.vn",
		"https://*.localhost",
		"https://*.*.qltn.vn",
		"https://foo*.qltn.vn",
		"https://*foo.qltn.vn",
		"https://a.*.qltn.vn",
		"https://*.168.1.1",
		"https://*.1.1.1",
		"https://*.0.0.1",
		"https://*.[::1]",
		"https://*.qltn.vn/",
		"https://*.qltn.vn/path",
		"https://*.qltn.vn?foo=1",
		"https://*.qltn.vn?",
		"https://*.qltn.vn#frag",
		"https://user:pass@*.qltn.vn",
		"https://user@portal.qltn.vn",
		"ftp://*.qltn.vn",
		"javascript:alert(1)",
		"https://*.qltn.vn:",
		"https://*.qltn.vn:0",
		"https://*.qltn.vn:65536",
		"https://*.qltn.vn:abc",
		"https://*.qltn..vn",
		"https://*.-qltn.vn",
		"https://*.qltn-.vn",
		"https://toa nha.qltn.vn",
		"https://portal.qltn.vn\r\n",
	}
	for _, raw := range invalidCases {
		if got, err := NormalizeOriginPattern(raw); err == nil {
			t.Errorf("NormalizeOriginPattern(%q) = %q, want error", raw, got)
		}
	}
}

func TestMatchOrigin_WildcardMatrixGW01(t *testing.T) {
	t.Parallel()

	longLabel := strings.Repeat("a", 64)
	cases := []struct {
		name      string
		pattern   string
		candidate string
		want      bool
	}{
		// Positive single-label HTTPS matches
		{name: "single-label building subdomain", pattern: "https://*.qltn.vn", candidate: "https://toa-nha-25.qltn.vn", want: true},
		{name: "uppercase case-insensitive", pattern: "https://*.qltn.vn", candidate: "HTTPS://TOA-NHA-25.QLTN.VN", want: true},
		{name: "single-char subdomain", pattern: "https://*.qltn.vn", candidate: "https://a.qltn.vn", want: true},
		{name: "numeric subdomain", pattern: "https://*.qltn.vn", candidate: "https://123.qltn.vn", want: true},
		{name: "referer URL with path and query", pattern: "https://*.qltn.vn", candidate: "https://toa-nha-25.qltn.vn/embed/chat?tenant=1", want: true},
		{name: "matching explicit port", pattern: "https://*.qltn.vn:8443", candidate: "https://toa-nha-25.qltn.vn:8443", want: true},
		{name: "exact apex when explicitly listed", pattern: "https://qltn.vn", candidate: "https://qltn.vn", want: true},

		// Negative security matrix (must all reject)
		{name: "wrong scheme http", pattern: "https://*.qltn.vn", candidate: "http://toa-nha-25.qltn.vn", want: false},
		{name: "apex domain not matched by wildcard", pattern: "https://*.qltn.vn", candidate: "https://qltn.vn", want: false},
		{name: "multi-label subdomain rejected", pattern: "https://*.qltn.vn", candidate: "https://a.b.qltn.vn", want: false},
		{name: "prefix hyphen spoofing rejected", pattern: "https://*.qltn.vn", candidate: "https://evil-qltn.vn", want: false},
		{name: "suffix domain spoofing rejected", pattern: "https://*.qltn.vn", candidate: "https://qltn.vn.evil.com", want: false},
		{name: "port mismatch candidate has port", pattern: "https://*.qltn.vn", candidate: "https://toa-nha-25.qltn.vn:8443", want: false},
		{name: "port mismatch pattern has port", pattern: "https://*.qltn.vn:8443", candidate: "https://toa-nha-25.qltn.vn", want: false},
		{name: "literal wildcard spoofed in Origin", pattern: "https://*.qltn.vn", candidate: "https://*.qltn.vn", want: false},
		{name: "leading hyphen label rejected", pattern: "https://*.qltn.vn", candidate: "https://-bad.qltn.vn", want: false},
		{name: "trailing hyphen label rejected", pattern: "https://*.qltn.vn", candidate: "https://bad-.qltn.vn", want: false},
		{name: "underscore label rejected", pattern: "https://*.qltn.vn", candidate: "https://bad_sub.qltn.vn", want: false},
		{name: "overlong 64-char label rejected", pattern: "https://*.qltn.vn", candidate: "https://" + longLabel + ".qltn.vn", want: false},
		{name: "empty subdomain dot rejected", pattern: "https://*.qltn.vn", candidate: "https://.qltn.vn", want: false},
		{name: "invalid wildcard pattern fails closed", pattern: "https://*.com", candidate: "https://foo.com", want: false},
		{name: "bare star pattern fails closed", pattern: "https://*", candidate: "https://qltn.vn", want: false},
		{name: "candidate with userinfo rejected", pattern: "https://*.qltn.vn", candidate: "https://user@toa-nha-25.qltn.vn", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := MatchOrigin(tc.pattern, tc.candidate); got != tc.want {
				t.Fatalf("MatchOrigin(%q, %q) = %v, want %v", tc.pattern, tc.candidate, got, tc.want)
			}
		})
	}
}

func TestMatchOriginList(t *testing.T) {
	t.Parallel()

	patterns := []string{"https://*.qltn.vn", "https://portal.demego.vn:8443"}
	if !MatchOriginList(patterns, "https://toa-nha-25.qltn.vn") {
		t.Fatal("expected wildcard match in list")
	}
	if !MatchOriginList(patterns, "https://portal.demego.vn:8443/chat") {
		t.Fatal("expected exact origin match in list")
	}
	if MatchOriginList(patterns, "https://qltn.vn") {
		t.Fatal("apex domain must not match wildcard-only list")
	}
	if MatchOriginList(patterns, "https://a.b.qltn.vn") {
		t.Fatal("multi-label subdomain must not match")
	}
	if MatchOriginList(nil, "https://toa-nha-25.qltn.vn") {
		t.Fatal("empty pattern list must not match")
	}

	// Strict HTTP Origin header matching rejects path/query/fragment/wildcard.
	if !MatchStrictOriginList(patterns, "https://toa-nha-25.qltn.vn") {
		t.Fatal("expected strict wildcard match for clean Origin header")
	}
	for _, malformedOrigin := range []string{
		"https://toa-nha-25.qltn.vn/path",
		"https://toa-nha-25.qltn.vn?x=1",
		"https://toa-nha-25.qltn.vn#frag",
		"https://*.qltn.vn",
	} {
		if MatchStrictOriginList(patterns, malformedOrigin) {
			t.Fatalf("MatchStrictOriginList must reject malformed Origin %q", malformedOrigin)
		}
	}
}
