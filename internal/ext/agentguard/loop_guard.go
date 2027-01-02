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

// Package agentguard isolates ReAct anti-loop guards for out-of-KB queries
// (PACK-P2-4 / A5). It ensures out-of-scope Knowledge Base questions stop
// cleanly within <= 2 steps with a polite refusal instead of looping until
// Eino's MaxStep limit returns "**ERROR**: [GraphRunError] exceeds max steps".
package agentguard

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"unicode"

	"github.com/cloudwego/eino/components/model"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

const (
	noKBResultDirectiveSolo = "[NO_KB_RESULTS] Không tìm thấy tài liệu nào trong Kho Tri thức khớp với câu hỏi này. Hãy dừng tìm kiếm ngay và trả lời từ chối lịch sự rằng thông tin này nằm ngoài phạm vi tài liệu hiện có."
	noKBResultDirectiveFlex = "[NO_KB_RESULTS] Không tìm thấy tài liệu phù hợp trong Kho Tri thức. Không lặp lại truy vấn tìm kiếm tương tự trên Kho Tri thức; nếu câu hỏi không thuộc dữ liệu vận hành hệ thống của các công cụ hiện có, hãy trả lời từ chối lịch sự ngay lập tức."
	forceFinalizePrompt     = "No matching documents were found in the Knowledge Base for this question, or the tool step budget is reached. Do NOT call any more tools. Reply immediately with a brief, polite refusal stating clearly that this information is not available in the current Knowledge Base / supported scope. Match the user's language (Vietnamese if the user asked in Vietnamese)."
	defaultRefusalVI        = "Xin lỗi, tôi không tìm thấy thông tin phù hợp trong Kho Tri thức hiện có để trả lời câu hỏi này. Vui lòng đặt câu hỏi liên quan đến tài liệu hoặc phạm vi nghiệp vụ được hỗ trợ."
	defaultRefusalEN        = "Sorry, I could not find relevant information in the current Knowledge Base to answer this question. Please ask about topics covered in the available documents or supported operations."
)

// LoopGuard tracks per-run retrieval emptiness and tool rounds so out-of-KB
// questions exit cleanly within <= 2 steps and never trip ErrExceedMaxSteps.
type LoopGuard struct {
	mu                  sync.Mutex
	userPrompt          string
	maxToolRounds       int
	hasNonRetrievalTool bool

	modelCalls          int
	emptyRetrievalCalls int
	foundAnyKBChunks    bool
	usedNonRetrieval    bool
	lastEmptyQueries    map[string]struct{}
	forceFinalize       bool
	stopByEmptyKB       bool
}

// WrapReActLoop decorates the Agent's chat model and tools with an anti-loop
// guard for out-of-KB questions. maxToolRounds is the number of tool rounds
// allowed before the reserved final answer turn (e.g. maxSteps / 2).
func WrapReActLoop(
	chatModel model.ToolCallingChatModel,
	tools []einotool.BaseTool,
	userPrompt string,
	maxToolRounds int,
) (model.ToolCallingChatModel, []einotool.BaseTool) {
	if chatModel == nil || len(tools) == 0 {
		return chatModel, tools
	}
	if maxToolRounds <= 0 {
		maxToolRounds = 1
	}

	hasRetrieval := false
	hasNonRetrieval := false
	toolNames := make([]string, len(tools))
	for i, t := range tools {
		if t == nil {
			continue
		}
		info, err := t.Info(context.Background())
		name := ""
		if err == nil && info != nil {
			name = info.Name
		}
		toolNames[i] = name
		if isRetrievalToolName(name) {
			hasRetrieval = true
		} else if strings.TrimSpace(name) != "" {
			hasNonRetrieval = true
		}
	}

	guard := &LoopGuard{
		userPrompt:          strings.TrimSpace(userPrompt),
		maxToolRounds:       maxToolRounds,
		hasNonRetrievalTool: hasNonRetrieval,
		lastEmptyQueries:    make(map[string]struct{}),
	}

	wrappedTools := make([]einotool.BaseTool, len(tools))
	copy(wrappedTools, tools)
	if hasRetrieval || hasNonRetrieval {
		for i, t := range tools {
			inv, ok := t.(einotool.InvokableTool)
			if !ok {
				continue
			}
			name := toolNames[i]
			wrappedTools[i] = &guardedTool{
				InvokableTool: inv,
				name:          name,
				isRetrieval:   isRetrievalToolName(name),
				guard:         guard,
			}
		}
	}

	wrappedModel := &guardedChatModel{
		ToolCallingChatModel: chatModel,
		guard:                guard,
	}
	return wrappedModel, wrappedTools
}

func isRetrievalToolName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return false
	}
	return lower == "search_my_dateset" ||
		strings.HasPrefix(lower, "search_my_dateset") ||
		lower == "retrieval" ||
		strings.HasPrefix(lower, "retrieval_") ||
		strings.HasPrefix(lower, "retrieval:")
}

func normalizeQuery(q string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(q)), " "))
}

func extractQueryFromArgs(argsJSON string) string {
	if strings.TrimSpace(argsJSON) == "" {
		return ""
	}
	var m map[string]any
	if json.Unmarshal([]byte(argsJSON), &m) != nil {
		return ""
	}
	if q, ok := m["query"].(string); ok {
		return normalizeQuery(q)
	}
	return ""
}

func isEmptyRetrievalEnvelope(result string) (bool, map[string]any) {
	trimmed := strings.TrimSpace(result)
	if trimmed == "" {
		return true, nil
	}
	var env map[string]any
	if err := json.Unmarshal([]byte(trimmed), &env); err != nil {
		return false, nil
	}
	if errVal, hasErr := env["_ERROR"]; hasErr && strings.TrimSpace(asString(errVal)) != "" {
		return false, env
	}
	if rawChunks, ok := env["chunks"]; ok && rawChunks != nil {
		if arr, ok := rawChunks.([]any); ok && len(arr) > 0 {
			return false, env
		}
	}
	// Empty chunks array or omitted chunks field: treat as empty retrieval.
	return true, env
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func (g *LoopGuard) beforeRetrievalCall(normQuery string) (shortCircuit bool, directive string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.forceFinalize {
		return true, noKBResultDirectiveSolo
	}
	if !g.foundAnyKBChunks && g.emptyRetrievalCalls >= 1 && normQuery != "" {
		if _, dup := g.lastEmptyQueries[normQuery]; dup {
			g.emptyRetrievalCalls++
			g.forceFinalize = true
			g.stopByEmptyKB = true
			return true, noKBResultDirectiveSolo
		}
	}
	return false, ""
}

func (g *LoopGuard) recordRetrievalResult(normQuery string, empty bool) (directive string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !empty {
		g.foundAnyKBChunks = true
		return ""
	}
	g.emptyRetrievalCalls++
	if normQuery != "" {
		g.lastEmptyQueries[normQuery] = struct{}{}
	}
	if !g.foundAnyKBChunks && !g.usedNonRetrieval {
		// Solo-KB agent (no MCP/other live tools): 1 empty KB retrieval is
		// conclusive -> stop in <= 2 steps (Search -> Polite Refusal).
		if !g.hasNonRetrievalTool {
			g.forceFinalize = true
			g.stopByEmptyKB = true
			return noKBResultDirectiveSolo
		}
		// Hybrid agent (KB + MCP): 1st empty retrieval guides the model not to
		// repeat KB queries; a 2nd empty KB retrieval without using MCP hard-stops
		// so out-of-KB queries exit cleanly in <= 2 retrieval steps.
		if g.emptyRetrievalCalls >= 2 {
			g.forceFinalize = true
			g.stopByEmptyKB = true
			return noKBResultDirectiveSolo
		}
		return noKBResultDirectiveFlex
	}
	return ""
}

func (g *LoopGuard) recordNonRetrievalCall() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.usedNonRetrieval = true
}

func (g *LoopGuard) nextModelTurn() (forceStop bool, emptyKB bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.modelCalls++
	if g.forceFinalize {
		return true, g.stopByEmptyKB
	}
	if g.modelCalls > g.maxToolRounds {
		g.forceFinalize = true
		return true, g.stopByEmptyKB
	}
	return false, false
}

func (g *LoopGuard) fallbackRefusal() string {
	if looksVietnamese(g.userPrompt) {
		return defaultRefusalVI
	}
	return defaultRefusalEN
}

func looksVietnamese(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if r > 127 && unicode.IsLetter(r) {
			// Vietnamese diacritics or common non-ASCII letters used in VN prompts.
			if (r >= 0x00C0 && r <= 0x024F) || (r >= 0x1E00 && r <= 0x1EFF) {
				return true
			}
		}
	}
	lower := strings.ToLower(s)
	for _, kw := range []string{"không", "khong", "bao nhieu", "nhu the nao", "quy dinh", "gio ", "phi ", "can ho", "toa nha", "xin chao"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

type guardedTool struct {
	einotool.InvokableTool
	name        string
	isRetrieval bool
	guard       *LoopGuard
}

func (t *guardedTool) InvokableRun(ctx context.Context, argsJSON string, opts ...einotool.Option) (string, error) {
	if !t.isRetrieval {
		t.guard.recordNonRetrievalCall()
		return t.InvokableTool.InvokableRun(ctx, argsJSON, opts...)
	}

	normQuery := extractQueryFromArgs(argsJSON)
	if shortCircuit, directive := t.guard.beforeRetrievalCall(normQuery); shortCircuit {
		return marshalEmptyDirective(nil, directive), nil
	}

	res, err := t.InvokableTool.InvokableRun(ctx, argsJSON, opts...)
	if err != nil {
		return res, err
	}

	empty, env := isEmptyRetrievalEnvelope(res)
	if directive := t.guard.recordRetrievalResult(normQuery, empty); directive != "" {
		return marshalEmptyDirective(env, directive), nil
	}
	return res, nil
}

func marshalEmptyDirective(env map[string]any, directive string) string {
	out := map[string]any{
		"formalized_content": directive,
		"chunks":             []any{},
		"no_kb_results":      true,
	}
	if env != nil {
		if prev := strings.TrimSpace(asString(env["formalized_content"])); prev != "" {
			out["formalized_content"] = prev + "\n\n" + directive
		}
	}
	b, err := json.Marshal(out)
	if err != nil {
		return `{"formalized_content":"` + directive + `","chunks":[],"no_kb_results":true}`
	}
	return string(b)
}

type guardedChatModel struct {
	model.ToolCallingChatModel
	guard    *LoopGuard
	hasTools bool
}

func (m *guardedChatModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	bound, err := m.ToolCallingChatModel.WithTools(tools)
	if err != nil {
		return nil, err
	}
	return &guardedChatModel{
		ToolCallingChatModel: bound,
		guard:                m.guard,
		hasTools:             len(tools) > 0,
	}, nil
}

func (m *guardedChatModel) prepareCall(input []*schema.Message, opts []model.Option) ([]*schema.Message, []model.Option, bool) {
	forceStop, emptyKB := m.guard.nextModelTurn()
	if !forceStop {
		return input, opts, false
	}
	finalInput := input
	if emptyKB {
		finalInput = make([]*schema.Message, 0, len(input)+1)
		finalInput = append(finalInput, input...)
		finalInput = append(finalInput, schema.SystemMessage(forceFinalizePrompt))
	}

	finalOpts := append([]model.Option(nil), opts...)
	hasTools := m.hasTools || len(model.GetCommonOptions(nil, opts...).Tools) > 0
	if hasTools {
		finalOpts = append(finalOpts, model.WithToolChoice(schema.ToolChoiceForbidden))
	}
	return finalInput, finalOpts, true
}

func (m *guardedChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	finalInput, finalOpts, forceStop := m.prepareCall(input, opts)
	resp, err := m.ToolCallingChatModel.Generate(ctx, finalInput, finalOpts...)
	if err != nil || resp == nil {
		return resp, err
	}
	if forceStop && len(resp.ToolCalls) > 0 {
		// Defensive backstop: strip stubborn provider tool_calls on the forced
		// final turn so Eino's graph terminates cleanly instead of failing with
		// compose.ErrExceedMaxSteps.
		cp := *resp
		cp.ToolCalls = nil
		if strings.TrimSpace(cp.Content) == "" {
			cp.Content = m.guard.fallbackRefusal()
		}
		return &cp, nil
	}
	return resp, nil
}

func (m *guardedChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	finalInput, finalOpts, forceStop := m.prepareCall(input, opts)
	stream, err := m.ToolCallingChatModel.Stream(ctx, finalInput, finalOpts...)
	if err != nil || !forceStop {
		return stream, err
	}

	reader, writer := schema.Pipe[*schema.Message](4)
	go func() {
		defer writer.Close()
		defer stream.Close()
		sawContent := false
		strippedToolCall := false
		for {
			chunk, rerr := stream.Recv()
			if errors.Is(rerr, io.EOF) {
				if !sawContent && strippedToolCall {
					writer.Send(&schema.Message{
						Role:    schema.Assistant,
						Content: m.guard.fallbackRefusal(),
					}, nil)
				}
				return
			}
			if rerr != nil {
				writer.Send(nil, rerr)
				return
			}
			if chunk == nil {
				continue
			}
			outChunk := chunk
			if len(chunk.ToolCalls) > 0 {
				strippedToolCall = true
				cp := *chunk
				cp.ToolCalls = nil
				outChunk = &cp
			}
			if strings.TrimSpace(outChunk.Content) != "" {
				sawContent = true
			}
			if outChunk.Content == "" && outChunk.ReasoningContent == "" && outChunk.ResponseMeta == nil && strippedToolCall {
				continue
			}
			if writer.Send(outChunk, nil) {
				return
			}
		}
	}()
	return reader, nil
}
