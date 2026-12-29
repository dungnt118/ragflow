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
	"errors"
	"fmt"
	"testing"
)

func TestWidgetAuthConfig_StrictOriginValidationAndEnforcement(t *testing.T) {
	// Strict origin check with empty allowlist must be rejected.
	if _, err := ValidateWidgetAuthConfig(&WidgetAuthConfig{
		StrictOriginCheck:    true,
		AllowedParentOrigins: []string{},
	}); !errors.Is(err, ErrInvalidWidgetAuthConfig) {
		t.Fatalf("expected ErrInvalidWidgetAuthConfig for strict empty origins, got %v", err)
	}

	// Wildcard '*' also conflicts with strict_origin_check.
	if _, err := ValidateWidgetAuthConfig(&WidgetAuthConfig{
		StrictOriginCheck:    true,
		AllowedParentOrigins: []string{"*"},
	}); !errors.Is(err, ErrInvalidWidgetAuthConfig) {
		t.Fatalf("expected ErrInvalidWidgetAuthConfig for strict wildcard, got %v", err)
	}

	valid, err := ValidateWidgetAuthConfig(&WidgetAuthConfig{
		DynamicMCPAuthEnabled: true,
		StrictOriginCheck:     true,
		AllowedParentOrigins:  []string{"HTTPS://Portal.Demego.VN/"},
	})
	if err == nil {
		t.Fatalf("expected error for origin with path, got %+v", valid)
	}

	valid, err = ValidateWidgetAuthConfig(&WidgetAuthConfig{
		DynamicMCPAuthEnabled: true,
		StrictOriginCheck:     true,
		AllowedParentOrigins:  []string{"HTTPS://Portal.Demego.VN:8443"},
		ToolNarrationPrompt:   "private prompt",
	})
	if err != nil {
		t.Fatalf("ValidateWidgetAuthConfig failed: %v", err)
	}

	sanitized := SanitizePublicWidgetAuthConfig(valid)
	if !sanitized.StrictOriginCheck || sanitized.ToolNarrationPrompt != "" {
		t.Fatalf("unexpected sanitized config: %+v", sanitized)
	}
	if warn := WidgetOriginWarning(sanitized); warn != "" {
		t.Fatalf("expected empty warning when explicit origin exists, got %q", warn)
	}
	if warn := WidgetOriginWarning(DefaultWidgetAuthConfig()); warn == "" {
		t.Fatal("expected non-empty warning when allowed_parent_origins is empty")
	}

	if ok, _ := IsOriginAllowed(sanitized, "https://portal.demego.vn:8443"); !ok {
		t.Fatal("expected matching origin to be allowed case-insensitively")
	}
	if ok, _ := IsOriginAllowed(sanitized, "https://portal.demego.vn:8443/embed/page"); !ok {
		t.Fatal("expected matching Referer URL to extract origin cleanly")
	}
	if ok, _ := IsOriginAllowed(sanitized, "https://evil.example.com"); ok {
		t.Fatal("expected unlisted origin to be rejected")
	}
	if ok, _ := IsOriginAllowed(sanitized, ""); ok {
		t.Fatal("expected empty origin header to be rejected in strict mode")
	}
	if ok, _ := IsOriginAllowed(DefaultWidgetAuthConfig(), "https://anything.example"); !ok {
		t.Fatal("non-strict config should allow origins by default")
	}
}

func TestWidgetAuthConfig_WildcardAndMax500Origins_GW01_GW02(t *testing.T) {
	if MaxWidgetAllowedParentOrigins != 500 {
		t.Fatalf("MaxWidgetAllowedParentOrigins = %d, want 500", MaxWidgetAllowedParentOrigins)
	}

	// GW-01: Single-label wildcard normalizes, dedupes, and satisfies strict_origin_check.
	cfg, err := ValidateWidgetAuthConfig(&WidgetAuthConfig{
		DynamicMCPAuthEnabled: true,
		StrictOriginCheck:     true,
		AllowedParentOrigins:  []string{"HTTPS://*.QLTN.VN", "https://*.qltn.vn"},
	})
	if err != nil {
		t.Fatalf("ValidateWidgetAuthConfig wildcard failed: %v", err)
	}
	if len(cfg.AllowedParentOrigins) != 1 || cfg.AllowedParentOrigins[0] != "https://*.qltn.vn" {
		t.Fatalf("unexpected normalized wildcard origins: %+v", cfg.AllowedParentOrigins)
	}

	for _, allowed := range []string{
		"https://toa-nha-25.qltn.vn",
		"HTTPS://TOA-NHA-25.QLTN.VN",
		"https://toa-nha-25.qltn.vn/embed/chat?id=1",
	} {
		if ok, reason := IsOriginAllowed(cfg, allowed); !ok {
			t.Fatalf("expected %q to be allowed, rejected: %s", allowed, reason)
		}
	}
	for _, rejected := range []string{
		"http://toa-nha-25.qltn.vn",
		"https://qltn.vn",
		"https://a.b.qltn.vn",
		"https://evil-qltn.vn",
		"https://qltn.vn.evil.com",
		"https://toa-nha-25.qltn.vn:8443",
		"https://*.qltn.vn",
	} {
		if ok, _ := IsOriginAllowed(cfg, rejected); ok {
			t.Fatalf("expected %q to be rejected by https://*.qltn.vn", rejected)
		}
	}

	for _, badPattern := range []string{
		"https://*",
		"https://*.com",
		"https://*.*.qltn.vn",
		"https://foo*.qltn.vn",
		"https://*.168.1.1",
		"https://*.qltn.vn/path",
		"https://user@*.qltn.vn",
	} {
		if _, err := ValidateWidgetAuthConfig(&WidgetAuthConfig{
			AllowedParentOrigins: []string{badPattern},
		}); !errors.Is(err, ErrInvalidWidgetAuthConfig) {
			t.Fatalf("pattern %q expected ErrInvalidWidgetAuthConfig, got %v", badPattern, err)
		}
	}

	// Mixing '*' with wildcard or explicit origin must be rejected.
	if _, err := ValidateWidgetAuthConfig(&WidgetAuthConfig{
		AllowedParentOrigins: []string{"*", "https://*.qltn.vn"},
	}); !errors.Is(err, ErrInvalidWidgetAuthConfig) {
		t.Fatalf("mixing '*' with wildcard expected ErrInvalidWidgetAuthConfig, got %v", err)
	}

	// GW-02: 500 origins PASS, 501 origins REJECT.
	origins500 := make([]string, 500)
	for i := range origins500 {
		origins500[i] = fmt.Sprintf("https://toa-nha-%d.qltn.vn", i+1)
	}
	validated500, err := ValidateWidgetAuthConfig(&WidgetAuthConfig{
		StrictOriginCheck:    true,
		AllowedParentOrigins: origins500,
	})
	if err != nil || len(validated500.AllowedParentOrigins) != 500 {
		t.Fatalf("500 origins should pass: len=%d err=%v", len(validated500.AllowedParentOrigins), err)
	}

	origins501 := append(append([]string{}, origins500...), "https://toa-nha-501.qltn.vn")
	if _, err := ValidateWidgetAuthConfig(&WidgetAuthConfig{
		StrictOriginCheck:    true,
		AllowedParentOrigins: origins501,
	}); !errors.Is(err, ErrInvalidWidgetAuthConfig) {
		t.Fatalf("501 origins expected ErrInvalidWidgetAuthConfig, got %v", err)
	}
}
