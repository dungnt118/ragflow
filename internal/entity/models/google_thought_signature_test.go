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
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"google.golang.org/genai"
)

func TestGoogleThoughtSignatureRoundTripThroughEinoToolCalls(t *testing.T) {
	sig := []byte("sig-round-1")
	resp := &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{{
			Content: &genai.Content{
				Role: genai.RoleModel,
				Parts: []*genai.Part{
					{
						FunctionCall:     &genai.FunctionCall{Name: "mcp_guide_overview_0", Args: map[string]any{"q": "1"}},
						ThoughtSignature: sig,
					},
					{
						FunctionCall: &genai.FunctionCall{Name: "core_content_count_1", Args: map[string]any{"s": "a"}},
					},
				},
			},
		}},
	}

	rawCalls := googleToolCallsFromResponse(resp)
	if len(rawCalls) != 2 {
		t.Fatalf("len(rawCalls) = %d, want 2", len(rawCalls))
	}
	id1, _ := rawCalls[0]["id"].(string)
	id2, _ := rawCalls[1]["id"].(string)
	if id1 == "" || id2 == "" || id1 == id2 {
		t.Fatalf("expected distinct non-empty IDs, got %q and %q", id1, id2)
	}

	// Ensure a second round with an empty ID does not collide with Round 1 IDs.
	round2Resp := &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{{
			Content: &genai.Content{
				Role: genai.RoleModel,
				Parts: []*genai.Part{
					{
						FunctionCall:     &genai.FunctionCall{Name: "mcp_guide_overview_0", Args: map[string]any{"q": "2"}},
						ThoughtSignature: []byte("sig-round-2"),
					},
				},
			},
		}},
	}
	round2Calls := googleToolCallsFromResponse(round2Resp)
	if len(round2Calls) != 1 {
		t.Fatalf("len(round2Calls) = %d, want 1", len(round2Calls))
	}
	round2ID, _ := round2Calls[0]["id"].(string)
	if round2ID == "" || round2ID == id1 || round2ID == id2 {
		t.Fatalf("round2 ID %q collided with round1 (%q, %q)", round2ID, id1, id2)
	}

	// Round-trip through Eino's schema.ToolCall (which strips extra map keys).
	einoCalls := toolCallsFromInternal(rawCalls)
	replayedCalls := toolCallsToInternal(einoCalls)

	contents := googleChatContentsForModel([]Message{
		{Role: "assistant", ToolCalls: replayedCalls},
		{Role: "tool", ToolCallID: id1, Content: `{"ok":true}`},
		{Role: "tool", ToolCallID: id2, Content: `{"count":1}`},
	}, "gemini-3.8-flash")

	if len(contents) != 2 {
		t.Fatalf("len(contents) = %d, want 2 (assistant + merged tool responses)", len(contents))
	}
	if len(contents[0].Parts) != 2 {
		t.Fatalf("len(contents[0].Parts) = %d, want 2", len(contents[0].Parts))
	}
	if !bytes.Equal(contents[0].Parts[0].ThoughtSignature, sig) {
		t.Fatalf("Parts[0].ThoughtSignature = %q, want %q", contents[0].Parts[0].ThoughtSignature, sig)
	}
	if len(contents[0].Parts[1].ThoughtSignature) != 0 {
		t.Fatalf("Parts[1].ThoughtSignature = %q, want empty", contents[0].Parts[1].ThoughtSignature)
	}
	if contents[1].Role != genai.RoleUser || len(contents[1].Parts) != 2 {
		t.Fatalf("expected 2 merged FunctionResponse parts in one user Content, got role=%s len=%d", contents[1].Role, len(contents[1].Parts))
	}
	if contents[1].Parts[0].FunctionResponse == nil || contents[1].Parts[1].FunctionResponse == nil {
		t.Fatalf("expected both merged parts to be FunctionResponse: %#v", contents[1].Parts)
	}
}

func TestGoogleThoughtSignatureFallbackSentinelOnlyForGemini3Plus(t *testing.T) {
	msgs := []Message{
		{
			Role: "assistant",
			ToolCalls: []map[string]interface{}{{
				"id":   "uncached-missing-sig-call",
				"type": "function",
				"function": map[string]interface{}{
					"name":      "search_my_dataset",
					"arguments": `{"query":"test"}`,
				},
			}},
		},
	}

	for _, tc := range []struct {
		model string
		want  []byte
	}{
		{model: "gemini-3.8-flash", want: []byte(googleSkipThoughtSignatureValidator)},
		{model: "models/gemini-4-pro", want: []byte(googleSkipThoughtSignatureValidator)},
		{model: "gemini-2.5-flash", want: nil},
	} {
		contents := googleChatContentsForModel(msgs, tc.model)
		if len(contents) != 1 || len(contents[0].Parts) != 1 {
			t.Fatalf("%s: unexpected contents %#v", tc.model, contents)
		}
		got := contents[0].Parts[0].ThoughtSignature
		if !bytes.Equal(got, tc.want) {
			t.Fatalf("%s: ThoughtSignature = %q, want %q", tc.model, got, tc.want)
		}
	}
}

func TestGoogleModelMultiTurnThoughtSignatureHTTP(t *testing.T) {
	withSSRFBypass(t)
	expectedSig := []byte("real-gemini-thought-sig-123")
	expectedSigB64 := base64.StdEncoding.EncodeToString(expectedSig)

	runFlow := func(t *testing.T, stream bool) {
		t.Helper()
		var reqNum atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := reqNum.Add(1)
			bodyBytes, _ := io.ReadAll(r.Body)
			if n == 1 {
				payload := `{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"mcp_guide_overview_0","args":{"topic":"all"}},"thoughtSignature":"` + expectedSigB64 + `"}]}}]}`
				if stream {
					w.Header().Set("Content-Type", "text/event-stream")
					_, _ = w.Write([]byte("data: " + payload + "\n\n"))
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(payload))
				return
			}

			var req struct {
				Contents []struct {
					Role  string `json:"role"`
					Parts []struct {
						FunctionCall     *map[string]any `json:"functionCall"`
						ThoughtSignature string          `json:"thoughtSignature"`
					} `json:"parts"`
				} `json:"contents"`
			}
			if err := json.Unmarshal(bodyBytes, &req); err != nil {
				t.Errorf("unmarshal request %d: %v", n, err)
			}
			foundSig := ""
			for _, c := range req.Contents {
				for _, p := range c.Parts {
					if p.FunctionCall != nil {
						foundSig = p.ThoughtSignature
					}
				}
			}
			if foundSig != expectedSigB64 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":{"code":400,"message":"Function call is missing a thought_signature in functionCall parts","status":"INVALID_ARGUMENT"}}`))
				return
			}

			finalPayload := `{"candidates":[{"content":{"role":"model","parts":[{"text":"ok-with-signature"}]}}]}`
			if stream {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: " + finalPayload + "\n\n"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(finalPayload))
		}))
		defer srv.Close()

		gm := NewGoogleModel(map[string]string{"default": srv.URL}, URLSuffix{})
		apiKey := "test-api-key"
		apiCfg := &APIConfig{ApiKey: &apiKey}
		msgs1 := []Message{{Role: "user", Content: "call overview"}}

		var rawCalls []map[string]interface{}
		if stream {
			cfg := &ChatConfig{}
			err := gm.ChatStreamlyWithSender(t.Context(), "gemini-3.8-flash", msgs1, apiCfg, cfg, nil, func(_, _ *string) error { return nil })
			if err != nil {
				t.Fatalf("round 1 stream err = %v", err)
			}
			if cfg.ToolCallsResult == nil {
				t.Fatal("round 1 stream ToolCallsResult is nil")
			}
			rawCalls = *cfg.ToolCallsResult
		} else {
			resp, err := gm.ChatWithMessages(t.Context(), "gemini-3.8-flash", msgs1, apiCfg, nil, nil)
			if err != nil {
				t.Fatalf("round 1 chat err = %v", err)
			}
			rawCalls = resp.ToolCalls
		}

		// Strip extra map keys via Eino conversion to mirror the real ReAct loop.
		replayedCalls := toolCallsToInternal(toolCallsFromInternal(rawCalls))
		if len(replayedCalls) != 1 {
			t.Fatalf("len(replayedCalls) = %d, want 1", len(replayedCalls))
		}
		callID, _ := replayedCalls[0]["id"].(string)
		msgs2 := []Message{
			{Role: "user", Content: "call overview"},
			{Role: "assistant", ToolCalls: replayedCalls},
			{Role: "tool", ToolCallID: callID, Content: `{"regcode":"DA000197"}`},
		}

		if stream {
			var got strings.Builder
			err := gm.ChatStreamlyWithSender(t.Context(), "gemini-3.8-flash", msgs2, apiCfg, &ChatConfig{}, nil, func(ans, _ *string) error {
				if ans != nil {
					got.WriteString(*ans)
				}
				return nil
			})
			if err != nil {
				t.Fatalf("round 2 stream err = %v", err)
			}
			if got.String() != "ok-with-signature" {
				t.Fatalf("round 2 stream got %q, want ok-with-signature", got.String())
			}
		} else {
			resp, err := gm.ChatWithMessages(t.Context(), "gemini-3.8-flash", msgs2, apiCfg, nil, nil)
			if err != nil {
				t.Fatalf("round 2 chat err = %v", err)
			}
			if resp.Answer == nil || *resp.Answer != "ok-with-signature" {
				t.Fatalf("round 2 chat got %#v, want ok-with-signature", resp.Answer)
			}
		}
	}

	t.Run("non-streaming", func(t *testing.T) { runFlow(t, false) })
	t.Run("streaming", func(t *testing.T) { runFlow(t, true) })
}
