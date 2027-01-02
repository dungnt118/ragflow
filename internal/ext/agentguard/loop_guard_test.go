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

package agentguard

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/model"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

type fakeTool struct {
	name      string
	result    string
	callCount int
}

func (f *fakeTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{Name: f.name, Desc: "fake tool"}, nil
}

func (f *fakeTool) InvokableRun(_ context.Context, _ string, _ ...einotool.Option) (string, error) {
	f.callCount++
	return f.result, nil
}

// stubbornLoopChatModel simulates a model that keeps trying to call a tool
// every turn unless ToolChoiceForbidden is honored (or even ignores it when
// ignoreForbidden=true).
type stubbornLoopChatModel struct {
	toolName        string
	queryFn         func(turn int) string
	ignoreForbidden bool
	turns           int
	sawForbidden    bool
}

func (m *stubbornLoopChatModel) WithTools(_ []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	return m, nil
}

func (m *stubbornLoopChatModel) makeResponse(opts []model.Option) *schema.Message {
	m.turns++
	co := model.GetCommonOptions(nil, opts...)
	forbidden := co != nil && co.ToolChoice != nil && *co.ToolChoice == schema.ToolChoiceForbidden
	if forbidden {
		m.sawForbidden = true
		if !m.ignoreForbidden {
			return &schema.Message{
				Role:    schema.Assistant,
				Content: "Xin lỗi, tôi không tìm thấy thông tin này trong Kho Tri thức.",
			}
		}
	}
	q := "giá vàng hôm nay"
	if m.queryFn != nil {
		q = m.queryFn(m.turns)
	}
	return &schema.Message{
		Role: schema.Assistant,
		ToolCalls: []schema.ToolCall{
			{
				ID:   "call-" + string(rune('0'+m.turns)),
				Type: "function",
				Function: schema.FunctionCall{
					Name:      m.toolName,
					Arguments: `{"query":"` + q + `"}`,
				},
			},
		},
	}
}

func (m *stubbornLoopChatModel) Generate(_ context.Context, _ []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return m.makeResponse(opts), nil
}

func (m *stubbornLoopChatModel) Stream(_ context.Context, _ []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	msg := m.makeResponse(opts)
	r, w := schema.Pipe[*schema.Message](1)
	go func() {
		defer w.Close()
		w.Send(msg, nil)
	}()
	return r, nil
}

func runReAct(t *testing.T, cm model.ToolCallingChatModel, tools []einotool.BaseTool, maxSteps int, prompt string) (*schema.Message, error) {
	t.Helper()
	agent, err := react.NewAgent(t.Context(), &react.AgentConfig{
		ToolCallingModel: cm,
		ToolsConfig:      compose.ToolsNodeConfig{Tools: tools},
		MaxStep:          maxSteps,
	})
	if err != nil {
		t.Fatalf("react.NewAgent: %v", err)
	}
	stream, err := agent.Stream(t.Context(), []*schema.Message{schema.UserMessage(prompt)})
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	var chunks []*schema.Message
	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if msg != nil {
			chunks = append(chunks, msg)
		}
	}
	return schema.ConcatMessages(chunks)
}

func TestA5_SoloKBOutOfScopeExitsWithinTwoSteps(t *testing.T) {
	retTool := &fakeTool{
		name:   "search_my_dateset",
		result: `{"formalized_content":"","chunks":[]}`,
	}
	cm := &stubbornLoopChatModel{toolName: "search_my_dateset"}

	wrappedModel, wrappedTools := WrapReActLoop(cm, []einotool.BaseTool{retTool}, "Giá vàng SJC hôm nay bao nhiêu?", 5)
	msg, err := runReAct(t, wrappedModel, wrappedTools, 11, "Giá vàng SJC hôm nay bao nhiêu?")
	if err != nil {
		t.Fatalf("expected clean exit, got error: %v", err)
	}
	if retTool.callCount != 1 {
		t.Fatalf("expected <= 1 empty KB retrieval call on solo-KB agent, got %d", retTool.callCount)
	}
	if cm.turns != 2 {
		t.Fatalf("expected exit in 2 model turns (<= 2 steps), got %d", cm.turns)
	}
	if !cm.sawForbidden {
		t.Fatal("expected ToolChoiceForbidden to be enforced on final turn")
	}
	if strings.TrimSpace(msg.Content) == "" {
		t.Fatal("expected non-empty polite refusal")
	}
}

func TestA5_HybridAgentOutOfScopeNeverHitsMaxStepsEvenWhenModelIgnoresForbidden(t *testing.T) {
	retTool := &fakeTool{
		name:   "search_my_dateset",
		result: `{"formalized_content":"","chunks":[]}`,
	}
	mcpTool := &fakeTool{
		name:   "mcp_guide_overview",
		result: `{"regcode":"ML"}`,
	}
	cm := &stubbornLoopChatModel{
		toolName:        "search_my_dateset",
		ignoreForbidden: true,
		queryFn: func(turn int) string {
			if turn == 1 {
				return "giá vàng hôm nay"
			}
			return "tỷ giá vàng sjc mới nhất"
		},
	}

	wrappedModel, wrappedTools := WrapReActLoop(cm, []einotool.BaseTool{retTool, mcpTool}, "Giá vàng SJC hôm nay bao nhiêu?", 4)
	msg, err := runReAct(t, wrappedModel, wrappedTools, 9, "Giá vàng SJC hôm nay bao nhiêu?")
	if err != nil {
		t.Fatalf("expected zero ErrExceedMaxSteps even when provider ignores ToolChoiceForbidden, got: %v", err)
	}
	if retTool.callCount > 2 {
		t.Fatalf("expected <= 2 retrieval attempts before hard stop, got %d", retTool.callCount)
	}
	if mcpTool.callCount != 0 {
		t.Fatalf("unexpected MCP call count = %d", mcpTool.callCount)
	}
	if !strings.Contains(msg.Content, "Xin lỗi") {
		t.Fatalf("expected Vietnamese polite refusal fallback, got %q", msg.Content)
	}
}

func TestA5_HybridAgentDuplicateEmptyQueryShortCircuitsWithoutExtraSearch(t *testing.T) {
	retTool := &fakeTool{
		name:   "search_my_dateset",
		result: `{"formalized_content":"","chunks":[]}`,
	}
	mcpTool := &fakeTool{
		name:   "core_content_count",
		result: `{"count":42}`,
	}
	cm := &stubbornLoopChatModel{
		toolName: "search_my_dateset",
		queryFn:  func(int) string { return "thời tiết hà nội" },
	}

	wrappedModel, wrappedTools := WrapReActLoop(cm, []einotool.BaseTool{retTool, mcpTool}, "Thời tiết Hà Nội hôm nay?", 4)
	msg, err := runReAct(t, wrappedModel, wrappedTools, 9, "Thời tiết Hà Nội hôm nay?")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if retTool.callCount != 1 {
		t.Fatalf("duplicate empty query should short-circuit without re-running retrieval, got %d calls", retTool.callCount)
	}
	if strings.TrimSpace(msg.Content) == "" {
		t.Fatal("expected refusal content")
	}
}

func TestA5_InScopeRetrievalWithChunksIsNotBlocked(t *testing.T) {
	retTool := &fakeTool{
		name:   "search_my_dateset",
		result: `{"formalized_content":"Giờ thi công 8h-17h","chunks":[{"id":"c1","content":"Giờ thi công 8h-17h"}]}`,
	}
	turns := 0
	var cm model.ToolCallingChatModel = &scriptedChatModel{
		fn: func(opts []model.Option) *schema.Message {
			turns++
			if turns == 1 {
				return &schema.Message{
					Role: schema.Assistant,
					ToolCalls: []schema.ToolCall{{
						ID:   "c1",
						Type: "function",
						Function: schema.FunctionCall{
							Name:      "search_my_dateset",
							Arguments: `{"query":"giờ thi công"}`,
						},
					}},
				}
			}
			co := model.GetCommonOptions(nil, opts...)
			if co != nil && co.ToolChoice != nil && *co.ToolChoice == schema.ToolChoiceForbidden {
				t.Errorf("in-scope KB retrieval with chunks must not force ToolChoiceForbidden early")
			}
			return &schema.Message{Role: schema.Assistant, Content: "Giờ thi công là 8h-17h."}
		},
	}

	wrappedModel, wrappedTools := WrapReActLoop(cm, []einotool.BaseTool{retTool}, "Giờ thi công căn hộ?", 4)
	msg, err := runReAct(t, wrappedModel, wrappedTools, 9, "Giờ thi công căn hộ?")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg.Content != "Giờ thi công là 8h-17h." {
		t.Fatalf("unexpected content: %q", msg.Content)
	}
}

type scriptedChatModel struct {
	fn func(opts []model.Option) *schema.Message
}

func (s *scriptedChatModel) WithTools(_ []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	return s, nil
}
func (s *scriptedChatModel) Generate(_ context.Context, _ []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return s.fn(opts), nil
}
func (s *scriptedChatModel) Stream(_ context.Context, _ []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	msg := s.fn(opts)
	r, w := schema.Pipe[*schema.Message](1)
	go func() {
		defer w.Close()
		w.Send(msg, nil)
	}()
	return r, nil
}
