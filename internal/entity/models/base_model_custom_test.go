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

package models

import (
	"fmt"
	"net/http"
	"testing"

	"google.golang.org/genai"
)

func TestIsRequestRejectedRecognizesGenaiErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"400 value", genai.APIError{Code: http.StatusBadRequest, Status: "INVALID_ARGUMENT", Message: "bad tool name"}, true},
		{"400 pointer", &genai.APIError{Code: http.StatusBadRequest, Status: "INVALID_ARGUMENT", Message: "bad tool name"}, true},
		{"429 rate limit", genai.APIError{Code: http.StatusTooManyRequests, Status: "RESOURCE_EXHAUSTED"}, false},
		{"wrapped 400", fmt.Errorf("gemini: %w", genai.APIError{Code: http.StatusBadRequest, Status: "INVALID_ARGUMENT"}), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsRequestRejected(tc.err); got != tc.want {
				t.Fatalf("IsRequestRejected(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestIsInvalidRequestError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"openai invalid_request_error", &APIStatusError{Status: 400, Body: `{"error":{"type":"invalid_request_error","code":"invalid_value"}}`}, true},
		{"openai tool_choice error", &APIStatusError{Status: 400, Body: `'tool_choice' is only allowed when 'tools' are specified`}, true},
		{"openai pattern mismatch", &APIStatusError{Status: 400, Body: `string does not match pattern`}, true},
		{"gemini INVALID_ARGUMENT", genai.APIError{Code: 400, Status: "INVALID_ARGUMENT", Message: "bad schema"}, true},
		{"generic 400 without schema token", &APIStatusError{Status: 400, Body: "bad request"}, false},
		{"429 even with token", &APIStatusError{Status: 429, Body: "invalid_request_error"}, false},
		{"503 unavailable", &APIStatusError{Status: 503, Body: "service down"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsInvalidRequestError(tc.err); got != tc.want {
				t.Fatalf("IsInvalidRequestError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestBuildChatRequestBodyOmitsToolChoiceWithoutTools(t *testing.T) {
	none := "none"
	msgs := []Message{{Role: "user", Content: "hello"}}

	t.Run("nil tools omits tool_choice", func(t *testing.T) {
		body := buildRequestBody(&ChatConfig{Tools: nil, ToolChoice: &none}, "gpt-4.1-mini", msgs, false)
		if _, hasTools := body["tools"]; hasTools {
			t.Fatalf("expected no tools key, got %#v", body["tools"])
		}
		if _, hasChoice := body["tool_choice"]; hasChoice {
			t.Fatalf("expected no tool_choice key when tools is nil, got %#v", body["tool_choice"])
		}
	})

	t.Run("empty tools slice omits tool_choice", func(t *testing.T) {
		body := buildRequestBody(&ChatConfig{Tools: []map[string]any{}, ToolChoice: &none}, "gpt-4.1-mini", msgs, false)
		if _, hasTools := body["tools"]; hasTools {
			t.Fatalf("expected no tools key for empty slice, got %#v", body["tools"])
		}
		if _, hasChoice := body["tool_choice"]; hasChoice {
			t.Fatalf("expected no tool_choice key when tools is empty, got %#v", body["tool_choice"])
		}
	})

	t.Run("non-empty tools preserves tool_choice", func(t *testing.T) {
		tools := []map[string]any{{"type": "function", "function": map[string]any{"name": "mcp_guide_overview_0"}}}
		body := buildRequestBody(&ChatConfig{Tools: tools, ToolChoice: &none}, "gpt-4.1-mini", msgs, false)
		if body["tools"] == nil {
			t.Fatal("expected tools key to be set")
		}
		if body["tool_choice"] != "none" {
			t.Fatalf("tool_choice = %#v, want none", body["tool_choice"])
		}
	})
}
