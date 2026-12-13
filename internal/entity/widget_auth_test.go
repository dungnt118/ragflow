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
