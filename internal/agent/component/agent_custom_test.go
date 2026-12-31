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

package component

import (
	"context"
	"io"
	"strings"
	"testing"

	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
	"ragflow/internal/agent/runtime"
)

func runTwoRoundToolModelWithNarration(t *testing.T, streamNarration *bool) string {
	t.Helper()
	mdl := &textThenToolCallModel{}
	tool := &passthroughTool{name: "execute_code"}
	agent, err := react.NewAgent(t.Context(), &react.AgentConfig{
		ToolCallingModel: mdl,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: []einotool.BaseTool{tool},
		},
		StreamToolCallChecker: scanAllStreamForToolCall,
		MaxStep:               4,
	})
	if err != nil {
		t.Fatalf("react.NewAgent: %v", err)
	}

	var emitted strings.Builder
	ctx := runtime.WithAgentMessageEmitter(t.Context(), func(content, _ string) {
		emitted.WriteString(content)
	})
	if streamNarration != nil {
		ctx = runtime.WithToolNarrationOptions(ctx, runtime.ToolNarrationOptions{
			StreamToolNarration: streamNarration,
		})
	}

	opt, future := react.WithMessageFuture()
	emitDone := emitAgentModelStreams(ctx, future, false, false)

	stream, err := agent.Stream(ctx, []*schema.Message{schema.UserMessage("calculate")}, opt)
	if err != nil {
		t.Fatalf("agent.Stream: %v", err)
	}
	defer stream.Close()
	for {
		if _, recvErr := stream.Recv(); recvErr == io.EOF {
			break
		} else if recvErr != nil {
			t.Fatalf("stream.Recv: %v", recvErr)
		}
	}
	if emitErr := <-emitDone; emitErr != nil {
		t.Fatalf("emitAgentModelStreams: %v", emitErr)
	}
	return emitted.String()
}

func TestEmitAgentModelStreams_HidesIntermediateToolNarrationWhenDisabled(t *testing.T) {
	disabled := false
	got := runTwoRoundToolModelWithNarration(t, &disabled)
	if got != "2" {
		t.Fatalf("emitted=%q, want final answer %q without intermediate tool text", got, "2")
	}
}

func TestEmitAgentModelStreams_SeparatesRoundsWithNewlinesWhenEnabled(t *testing.T) {
	enabled := true
	got := runTwoRoundToolModelWithNarration(t, &enabled)
	want := "I will calculate this.\n\n2"
	if got != want {
		t.Fatalf("emitted=%q, want %q", got, want)
	}
}

func TestAgentInvoke_AppliesToolNarrationPromptOverlayOnlyWhenEnabled(t *testing.T) {
	checkCase := func(enabledVal bool, wantOverlay bool) {
		t.Helper()
		var capturedSystemPrompt string
		withAgentRunner(t, func(_ context.Context, p AgentParam) (*schema.Message, error) {
			capturedSystemPrompt = p.SystemPrompt
			return &schema.Message{Role: schema.Assistant, Content: "done"}, nil
		})
		ctx := runtime.WithToolNarrationOptions(t.Context(), runtime.ToolNarrationOptions{
			StreamToolNarration: &enabledVal,
			PromptOverlay:       "NARRATE_ONLY_IN_BUSINESS_WORDS",
		})
		agent := NewAgentComponent(AgentParam{ModelID: "stub", SystemPrompt: "Base role."})
		if _, err := agent.Invoke(ctx, nil, map[string]any{"user_prompt": "hi"}); err != nil {
			t.Fatalf("Invoke: %v", err)
		}
		hasOverlay := strings.Contains(capturedSystemPrompt, "NARRATE_ONLY_IN_BUSINESS_WORDS")
		if hasOverlay != wantOverlay {
			t.Fatalf("enabled=%v hasOverlay=%v (SystemPrompt=%q)", enabledVal, hasOverlay, capturedSystemPrompt)
		}
	}
	checkCase(true, true)
	checkCase(false, false)
}
