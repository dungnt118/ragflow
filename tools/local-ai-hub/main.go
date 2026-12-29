package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

type hubCounters struct {
	Rerank    atomic.Int64 `json:"rerank"`
	Embed     atomic.Int64 `json:"embed"`
	Chat      atomic.Int64 `json:"chat"`
	MCP       atomic.Int64 `json:"mcp"`
	MCPFaults atomic.Int64 `json:"mcp_faults"`
	Sitemap   atomic.Int64 `json:"sitemap"`
	Webhook   atomic.Int64 `json:"webhook"`
}

const (
	defaultMCPTimeoutFaultDelay = 12 * time.Second
	maxMCPTimeoutFaultDelay     = 60 * time.Second
	mcpToolErrorRedactionSecret = "Bearer dummy-secret-for-redaction-test"
)

type webhookEvent struct {
	Timestamp string            `json:"timestamp"`
	Headers   map[string]string `json:"headers,omitempty"`
	Body      json.RawMessage   `json:"body"`
}

type aiHub struct {
	ollamaBaseURL     string
	ollamaModel       string
	httpClient        *http.Client
	timeoutFaultDelay time.Duration
	counters          hubCounters

	mu     sync.Mutex
	events []webhookEvent
}

func newAIHub() *aiHub {
	base := strings.TrimRight(os.Getenv("OLLAMA_BASE_URL"), "/")
	if base == "" {
		base = "http://host.docker.internal:11434"
	}
	model := strings.TrimSpace(os.Getenv("OLLAMA_EMBED_MODEL"))
	if model == "" {
		model = "bge-m3:latest"
	}
	return &aiHub{
		ollamaBaseURL:     base,
		ollamaModel:       model,
		httpClient:        &http.Client{Timeout: 30 * time.Second},
		timeoutFaultDelay: defaultMCPTimeoutFaultDelay,
	}
}

func (h *aiHub) checkOllamaReady() bool {
	resp, err := h.httpClient.Get(h.ollamaBaseURL + "/api/tags")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (h *aiHub) embedWithOllama(texts []string) ([][]float64, bool, error) {
	if len(texts) == 0 {
		return nil, false, nil
	}
	payload, _ := json.Marshal(map[string]any{
		"model": h.ollamaModel,
		"input": texts,
	})
	resp, err := h.httpClient.Post(h.ollamaBaseURL+"/api/embed", "application/json", bytes.NewReader(payload))
	if err != nil {
		return h.deterministicEmbeddings(texts), false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return h.deterministicEmbeddings(texts), false, fmt.Errorf("ollama status=%d body=%s", resp.StatusCode, string(raw))
	}
	var out struct {
		Embeddings [][]float64 `json:"embeddings"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || len(out.Embeddings) != len(texts) {
		return h.deterministicEmbeddings(texts), false, fmt.Errorf("ollama decode mismatch: %v", err)
	}
	return out.Embeddings, true, nil
}

func (h *aiHub) deterministicEmbeddings(texts []string) [][]float64 {
	const dim = 1024
	out := make([][]float64, len(texts))
	for i, txt := range texts {
		vec := make([]float64, dim)
		sum := sha256.Sum256([]byte(txt))
		seed := binary.LittleEndian.Uint64(sum[:8])
		var normSq float64
		for d := 0; d < dim; d++ {
			seed ^= seed << 13
			seed ^= seed >> 7
			seed ^= seed << 17
			v := float64(int64(seed%2000)-1000) / 1000.0
			vec[d] = v
			normSq += v * v
		}
		norm := math.Sqrt(normSq)
		if norm > 0 {
			for d := range vec {
				vec[d] /= norm
			}
		}
		out[i] = vec
	}
	return out
}

func cosineSimilarity(a, b []float64) float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	if n == 0 {
		return 0
	}
	var dot, na, nb float64
	for i := 0; i < n; i++ {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	denom := math.Sqrt(na) * math.Sqrt(nb)
	if denom == 0 {
		return 0
	}
	return dot / denom
}

func tokenizeWords(s string) map[string]struct{} {
	s = strings.ToLower(s)
	out := make(map[string]struct{})
	var cur strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur.WriteRune(r)
		} else if cur.Len() > 0 {
			out[cur.String()] = struct{}{}
			cur.Reset()
		}
	}
	if cur.Len() > 0 {
		out[cur.String()] = struct{}{}
	}
	return out
}

func lexicalOverlap(query, doc string) float64 {
	qt := tokenizeWords(query)
	dt := tokenizeWords(doc)
	if len(qt) == 0 || len(dt) == 0 {
		return 0
	}
	var hits int
	for k := range qt {
		if _, ok := dt[k]; ok {
			hits++
		}
	}
	return float64(hits) / float64(len(qt))
}

func estimateTokens(s string) int {
	n := len(strings.Fields(s))
	if n == 0 {
		return 1
	}
	return int(math.Ceil(float64(n) * 1.4))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *aiHub) handleHealth(w http.ResponseWriter, r *http.Request) {
	ollamaReady := h.checkOllamaReady()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "ok",
		"service":      "ragflow-local-ai-hub",
		"ollama_ready": ollamaReady,
		"ollama_url":   h.ollamaBaseURL,
		"ollama_model": h.ollamaModel,
		"counters": map[string]int64{
			"rerank":     h.counters.Rerank.Load(),
			"embed":      h.counters.Embed.Load(),
			"chat":       h.counters.Chat.Load(),
			"mcp":        h.counters.MCP.Load(),
			"mcp_faults": h.counters.MCPFaults.Load(),
			"sitemap":    h.counters.Sitemap.Load(),
			"webhook":    h.counters.Webhook.Load(),
		},
	})
}

func (h *aiHub) handleModels(w http.ResponseWriter, r *http.Request) {
	now := time.Now().Unix()
	models := []string{
		"bge-reranker-v2-m3",
		"bge-reranker-v2-m3-backup",
		"bge-reranker-fault-inject",
		"bge-m3",
		"local-smartcity-chat-backup",
		"local-smartcity-chat-fast",
	}
	data := make([]map[string]any, 0, len(models))
	for _, id := range models {
		data = append(data, map[string]any{
			"id":       id,
			"object":   "model",
			"created":  now,
			"owned_by": "ragflow-local-ai-hub",
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"object": "list",
		"data":   data,
	})
}

func (h *aiHub) handleRerank(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	h.counters.Rerank.Add(1)
	var req struct {
		Model     string   `json:"model"`
		Query     string   `json:"query"`
		Documents []string `json:"documents"`
		TopN      int      `json:"top_n"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if strings.EqualFold(strings.TrimSpace(req.Model), "bge-reranker-fault-inject") {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"error": map[string]any{
				"message": "injected fault for rerank failover verification",
				"type":    "service_unavailable",
			},
		})
		return
	}
	if len(req.Documents) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{
			"id":      fmt.Sprintf("rerank-%d", time.Now().UnixNano()),
			"results": []any{},
			"usage":   map[string]int{"prompt_tokens": 0, "total_tokens": 0},
		})
		return
	}

	inputs := make([]string, 0, 1+len(req.Documents))
	inputs = append(inputs, req.Query)
	inputs = append(inputs, req.Documents...)
	embs, usedOllama, _ := h.embedWithOllama(inputs)

	type scored struct {
		index int
		score float64
	}
	scoredDocs := make([]scored, len(req.Documents))
	qVec := embs[0]
	totalChars := len(req.Query)
	for i, doc := range req.Documents {
		totalChars += len(doc)
		lex := lexicalOverlap(req.Query, doc)
		cos := cosineSimilarity(qVec, embs[i+1])
		// Map cosine [-1,1] cleanly to [0,1] then blend with lexical overlap.
		cosScaled := math.Max(0, math.Min(1, (cos+1)/2))
		var combined float64
		if usedOllama {
			combined = 0.72*cosScaled + 0.28*lex
		} else {
			combined = 0.20*cosScaled + 0.80*lex
		}
		if combined <= 0 {
			combined = 0.001
		}
		if combined > 1 {
			combined = 1
		}
		scoredDocs[i] = scored{index: i, score: math.Round(combined*10000) / 10000}
	}
	sort.SliceStable(scoredDocs, func(i, j int) bool {
		return scoredDocs[i].score > scoredDocs[j].score
	})
	limit := len(scoredDocs)
	if req.TopN > 0 && req.TopN < limit {
		limit = req.TopN
	}
	results := make([]map[string]any, 0, limit)
	for _, s := range scoredDocs[:limit] {
		results = append(results, map[string]any{
			"index":           s.index,
			"relevance_score": s.score,
		})
	}
	tokens := max(1, totalChars/4)
	writeJSON(w, http.StatusOK, map[string]any{
		"id":      fmt.Sprintf("rerank-%d", time.Now().UnixNano()),
		"results": results,
		"usage": map[string]int{
			"prompt_tokens": tokens,
			"total_tokens":  tokens,
		},
	})
}

func (h *aiHub) handleEmbeddings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	h.counters.Embed.Add(1)
	var req struct {
		Model string          `json:"model"`
		Input json.RawMessage `json:"input"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	var texts []string
	if err := json.Unmarshal(req.Input, &texts); err != nil {
		var single string
		if err2 := json.Unmarshal(req.Input, &single); err2 == nil {
			texts = []string{single}
		} else {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "input must be string or []string"})
			return
		}
	}
	vecs, _, _ := h.embedWithOllama(texts)
	data := make([]map[string]any, 0, len(vecs))
	var tok int
	for i, v := range vecs {
		tok += estimateTokens(texts[i])
		data = append(data, map[string]any{
			"object":    "embedding",
			"index":     i,
			"embedding": v,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"object": "list",
		"model":  req.Model,
		"data":   data,
		"usage": map[string]int{
			"prompt_tokens": tok,
			"total_tokens":  tok,
		},
	})
}

type chatReqMsg struct {
	Role       string          `json:"role"`
	Content    json.RawMessage `json:"content"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
}

func extractMsgText(raw json.RawMessage) string {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	var parts []map[string]any
	if err := json.Unmarshal(raw, &parts); err == nil {
		var b strings.Builder
		for _, p := range parts {
			if t, ok := p["text"].(string); ok {
				b.WriteString(t)
				b.WriteByte(' ')
			}
		}
		return strings.TrimSpace(b.String())
	}
	return string(raw)
}

func pickToolCall(tools []map[string]any, userQuery string) (string, string, bool) {
	ql := strings.ToLower(userQuery)
	for _, t := range tools {
		fn, _ := t["function"].(map[string]any)
		if fn == nil {
			continue
		}
		name, _ := fn["name"].(string)
		nl := strings.ToLower(name)
		switch {
		case strings.Contains(nl, "lookup_apartment_fee") && (strings.Contains(ql, "phí") || strings.Contains(ql, "căn hộ") || strings.Contains(ql, "a1204") || strings.Contains(ql, "fee")):
			return name, `{"apartment_code":"A-1204"}`, true
		case strings.Contains(nl, "check_incident_ticket") && (strings.Contains(ql, "sự cố") || strings.Contains(ql, "ticket") || strings.Contains(ql, "inc-") || strings.Contains(ql, "thang máy")):
			return name, `{"ticket_id":"INC-2026-089"}`, true
		case strings.Contains(nl, "inspect_caller_auth") && (strings.Contains(ql, "auth") || strings.Contains(ql, "token") || strings.Contains(ql, "quyền")):
			return name, `{}`, true
		}
	}
	for _, t := range tools {
		fn, _ := t["function"].(map[string]any)
		if fn == nil {
			continue
		}
		name, _ := fn["name"].(string)
		if strings.Contains(strings.ToLower(name), "retrieval") || strings.Contains(strings.ToLower(name), "search") {
			qBytes, _ := json.Marshal(map[string]string{"query": userQuery})
			return name, string(qBytes), true
		}
	}
	if len(tools) > 0 {
		if fn, _ := tools[0]["function"].(map[string]any); fn != nil {
			if name, _ := fn["name"].(string); name != "" {
				return name, `{}`, true
			}
		}
	}
	return "", "", false
}

func synthesizeReply(messages []chatReqMsg) string {
	var systemCtx, toolCtx, userText strings.Builder
	for _, m := range messages {
		txt := strings.TrimSpace(extractMsgText(m.Content))
		if txt == "" {
			continue
		}
		switch m.Role {
		case "system":
			systemCtx.WriteString(txt)
			systemCtx.WriteByte('\n')
		case "tool":
			toolCtx.WriteString(txt)
			toolCtx.WriteByte('\n')
		case "user":
			userText.Reset()
			userText.WriteString(txt)
		}
	}
	u := strings.TrimSpace(userText.String())
	sys := systemCtx.String()
	tc := strings.TrimSpace(toolCtx.String())

	// Support Agent Categorize prompts (expecting a category key/label cleanly).
	if strings.Contains(sys, "categorize") || strings.Contains(sys, "Categorize") || strings.Contains(sys, "categories") {
		ul := strings.ToLower(u)
		switch {
		case strings.Contains(ul, "phí") || strings.Contains(ul, "hóa đơn") || strings.Contains(ul, "xe") || strings.Contains(ul, "tiền"):
			return "Phí quản lý"
		case strings.Contains(ul, "sự cố") || strings.Contains(ul, "hỏng") || strings.Contains(ul, "thang máy") || strings.Contains(ul, "pccc"):
			return "Sự cố kỹ thuật"
		default:
			return "Quy định chung"
		}
	}

	if tc != "" {
		excerpt := tc
		if len([]rune(excerpt)) > 520 {
			excerpt = string([]rune(excerpt)[:520]) + "..."
		}
		return fmt.Sprintf("Dựa trên dữ liệu truy xuất từ hệ thống nội bộ:\n%s\n\nTóm tắt phản hồi cho yêu cầu \"%s\": thông tin đã được đối chiếu và xác thực qua Local AI Hub (Ollama bge-m3 + Rerank).", excerpt, u)
	}

	// Ground answer with knowledge excerpts injected in system prompt if available.
	lines := strings.Split(strings.TrimSpace(sys), "\n")
	var snippet []string
	for _, line := range lines {
		l := strings.TrimSpace(line)
		if len(l) > 20 && !strings.HasPrefix(l, "#") && !strings.HasPrefix(strings.ToLower(l), "you are") {
			snippet = append(snippet, l)
			if len(snippet) >= 4 {
				break
			}
		}
	}
	if len(snippet) > 0 {
		joined := strings.Join(snippet, " ")
		if len([]rune(joined)) > 480 {
			joined = string([]rune(joined)[:480]) + "..."
		}
		return fmt.Sprintf("Phản hồi từ Local SmartCity Assistant cho \"%s\": %s", u, joined)
	}
	return fmt.Sprintf("Local SmartCity Assistant (local-ai-hub) đã tiếp nhận yêu cầu: %s", u)
}

func (h *aiHub) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	h.counters.Chat.Add(1)
	var req struct {
		Model    string           `json:"model"`
		Messages []chatReqMsg     `json:"messages"`
		Stream   bool             `json:"stream"`
		Tools    []map[string]any `json:"tools"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	var hasToolReply bool
	var lastUser string
	var promptTokens int
	for _, m := range req.Messages {
		txt := extractMsgText(m.Content)
		promptTokens += estimateTokens(txt)
		if m.Role == "tool" {
			hasToolReply = true
		}
		if m.Role == "user" {
			lastUser = txt
		}
	}

	var toolName, toolArgs string
	var emitToolCall bool
	if len(req.Tools) > 0 && !hasToolReply {
		toolName, toolArgs, emitToolCall = pickToolCall(req.Tools, lastUser)
	}
	replyText := ""
	if !emitToolCall {
		replyText = synthesizeReply(req.Messages)
	}
	compTokens := max(8, estimateTokens(replyText))
	if emitToolCall {
		compTokens = 16
	}
	id := fmt.Sprintf("chatcmpl-local-%d", time.Now().UnixNano())
	created := time.Now().Unix()
	model := req.Model
	if model == "" {
		model = "local-smartcity-chat-backup"
	}

	if !req.Stream {
		msg := map[string]any{"role": "assistant"}
		finishReason := "stop"
		if emitToolCall {
			msg["content"] = nil
			msg["tool_calls"] = []map[string]any{
				{
					"id":   "call_local_1",
					"type": "function",
					"function": map[string]any{
						"name":      toolName,
						"arguments": toolArgs,
					},
				},
			}
			finishReason = "tool_calls"
		} else {
			msg["content"] = replyText
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id":      id,
			"object":  "chat.completion",
			"created": created,
			"model":   model,
			"choices": []map[string]any{
				{
					"index":         0,
					"message":       msg,
					"finish_reason": finishReason,
				},
			},
			"usage": map[string]int{
				"prompt_tokens":     promptTokens,
				"completion_tokens": compTokens,
				"total_tokens":      promptTokens + compTokens,
			},
		})
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, _ := w.(http.Flusher)

	emitSSE := func(v any) {
		b, _ := json.Marshal(v)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		if flusher != nil {
			flusher.Flush()
		}
	}

	if emitToolCall {
		emitSSE(map[string]any{
			"id":      id,
			"object":  "chat.completion.chunk",
			"created": created,
			"model":   model,
			"choices": []map[string]any{
				{
					"index": 0,
					"delta": map[string]any{
						"role": "assistant",
						"tool_calls": []map[string]any{
							{
								"index": 0,
								"id":    "call_local_1",
								"type":  "function",
								"function": map[string]any{
									"name":      toolName,
									"arguments": toolArgs,
								},
							},
						},
					},
					"finish_reason": nil,
				},
			},
		})
		emitSSE(map[string]any{
			"id":      id,
			"object":  "chat.completion.chunk",
			"created": created,
			"model":   model,
			"choices": []map[string]any{
				{"index": 0, "delta": map[string]any{}, "finish_reason": "tool_calls"},
			},
			"usage": map[string]int{
				"prompt_tokens":     promptTokens,
				"completion_tokens": compTokens,
				"total_tokens":      promptTokens + compTokens,
			},
		})
	} else {
		runes := []rune(replyText)
		step := 36
		for start := 0; start < len(runes); start += step {
			end := min(len(runes), start+step)
			delta := map[string]any{"content": string(runes[start:end])}
			if start == 0 {
				delta["role"] = "assistant"
			}
			emitSSE(map[string]any{
				"id":      id,
				"object":  "chat.completion.chunk",
				"created": created,
				"model":   model,
				"choices": []map[string]any{
					{"index": 0, "delta": delta, "finish_reason": nil},
				},
			})
		}
		emitSSE(map[string]any{
			"id":      id,
			"object":  "chat.completion.chunk",
			"created": created,
			"model":   model,
			"choices": []map[string]any{
				{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"},
			},
			"usage": map[string]int{
				"prompt_tokens":     promptTokens,
				"completion_tokens": compTokens,
				"total_tokens":      promptTokens + compTokens,
			},
		})
	}
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	if flusher != nil {
		flusher.Flush()
	}
}

func normalizeMCPFaultMode(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "401_expired":
		return "401_expired", true
	case "401_revoked":
		return "401_revoked", true
	case "403_scope":
		return "403_scope", true
	case "429":
		return "429", true
	case "503":
		return "503", true
	case "timeout12s":
		return "timeout12s", true
	case "tool_error":
		return "tool_error", true
	default:
		return "", false
	}
}

func resolveBearerFaultMode(authHeader string) string {
	parts := strings.SplitN(strings.TrimSpace(authHeader), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	tok := strings.ToLower(strings.TrimSpace(parts[1]))
	switch {
	case tok == "expired-token" || strings.HasPrefix(tok, "mock-expired-"):
		return "401_expired"
	case tok == "revoked-token" || strings.HasPrefix(tok, "mock-revoked-"):
		return "401_revoked"
	case tok == "forbidden-token" || strings.HasPrefix(tok, "mock-forbidden-"):
		return "403_scope"
	case tok == "rate-limited-token":
		return "429"
	case tok == "unavailable-token":
		return "503"
	case tok == "timeout-token":
		return "timeout12s"
	default:
		return ""
	}
}

func resolveMCPFault(r *http.Request) (mode string, explicitInvalid string) {
	if strings.HasPrefix(r.URL.Path, "/mcp/fault/") {
		raw := strings.Trim(strings.TrimPrefix(r.URL.Path, "/mcp/fault/"), "/")
		if raw == "" {
			return "", "<empty>"
		}
		if m, ok := normalizeMCPFaultMode(raw); ok {
			return m, ""
		}
		return "", raw
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("fault")); raw != "" {
		if m, ok := normalizeMCPFaultMode(raw); ok {
			return m, ""
		}
		return "", raw
	}
	if raw := strings.TrimSpace(r.Header.Get("X-Mock-MCP-Fault")); raw != "" {
		if m, ok := normalizeMCPFaultMode(raw); ok {
			return m, ""
		}
		return "", raw
	}
	return resolveBearerFaultMode(r.Header.Get("Authorization")), ""
}

func resolveMCPFaultPhase(r *http.Request) string {
	raw := strings.TrimSpace(r.URL.Query().Get("phase"))
	if raw == "" {
		raw = strings.TrimSpace(r.Header.Get("X-Mock-MCP-Phase"))
	}
	switch strings.ToLower(raw) {
	case "init":
		return "init"
	case "all":
		return "all"
	default:
		return "call"
	}
}

func mcpFaultMatchesPhase(phase, method string) bool {
	switch phase {
	case "all":
		return true
	case "init":
		return method == "initialize" || method == "notifications/initialized" || method == "tools/list"
	default:
		return method == "tools/call"
	}
}

func (h *aiHub) resolveMCPTimeoutDelay(r *http.Request) time.Duration {
	if raw := strings.TrimSpace(r.URL.Query().Get("delay_ms")); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			d := time.Duration(ms) * time.Millisecond
			if d > maxMCPTimeoutFaultDelay {
				return maxMCPTimeoutFaultDelay
			}
			return d
		}
	}
	if h.timeoutFaultDelay > 0 {
		return h.timeoutFaultDelay
	}
	return defaultMCPTimeoutFaultDelay
}

func (h *aiHub) writeMCPFault(w http.ResponseWriter, r *http.Request, mode string, rpcID any) {
	h.counters.MCPFaults.Add(1)
	switch mode {
	case "401_expired":
		w.Header().Set("WWW-Authenticate", `Bearer realm="local-smartcity-mcp", error="invalid_token", error_description="The access token expired"`)
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"status":    "error",
			"errorCode": "TOKEN_EXPIRED",
			"message":   "Mock MCP access token has expired",
		})
	case "401_revoked":
		w.Header().Set("WWW-Authenticate", `Bearer realm="local-smartcity-mcp", error="invalid_token", error_description="The credential has been revoked"`)
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"status":    "error",
			"errorCode": "CREDENTIAL_REVOKED",
			"message":   "Mock MCP credential has been revoked",
		})
	case "403_scope":
		w.Header().Set("WWW-Authenticate", `Bearer realm="local-smartcity-mcp", error="insufficient_scope", scope="mcp:read"`)
		writeJSON(w, http.StatusForbidden, map[string]any{
			"status":    "error",
			"errorCode": "INSUFFICIENT_SCOPE",
			"message":   "Mock MCP caller lacks required scope",
		})
	case "429":
		w.Header().Set("Retry-After", "5")
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"status":    "error",
			"errorCode": "RATE_LIMITED",
			"message":   "Mock MCP rate limit exceeded",
		})
	case "503":
		w.Header().Set("Retry-After", "5")
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status":    "error",
			"errorCode": "AUTH_INFRASTRUCTURE_UNAVAILABLE",
			"message":   "Mock MCP authentication infrastructure is temporarily unavailable",
		})
	case "timeout12s":
		delay := h.resolveMCPTimeoutDelay(r)
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-timer.C:
			writeJSON(w, http.StatusGatewayTimeout, map[string]any{
				"status":    "error",
				"errorCode": "UPSTREAM_TIMEOUT",
				"message":   "Mock MCP upstream timed out after simulated delay",
			})
		case <-r.Context().Done():
			return
		}
	case "tool_error":
		writeJSON(w, http.StatusOK, map[string]any{
			"jsonrpc": "2.0",
			"id":      rpcID,
			"result": map[string]any{
				"content": []map[string]any{
					{
						"type": "text",
						"text": fmt.Sprintf("Mock MCP tool execution failed: upstream rejected Authorization: %s", mcpToolErrorRedactionSecret),
					},
				},
				"isError": true,
			},
		})
	}
}

func (h *aiHub) handleMCP(w http.ResponseWriter, r *http.Request) {
	h.counters.MCP.Add(1)
	if r.Method == http.MethodDelete {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var rpc struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      any             `json:"id"`
		Method  string          `json:"method"`
		Params  json.RawMessage `json:"params"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&rpc); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	sessionID := strings.TrimSpace(r.Header.Get("Mcp-Session-Id"))
	if sessionID == "" {
		sessionID = fmt.Sprintf("mcp-sess-%d", time.Now().UnixNano())
	}
	w.Header().Set("Mcp-Session-Id", sessionID)

	faultMode, invalidFault := resolveMCPFault(r)
	if invalidFault != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"status":    "error",
			"errorCode": "INVALID_MOCK_FAULT",
			"message":   fmt.Sprintf("unsupported mock MCP fault mode %q", invalidFault),
		})
		return
	}
	if faultMode != "" && mcpFaultMatchesPhase(resolveMCPFaultPhase(r), rpc.Method) {
		h.writeMCPFault(w, r, faultMode, rpc.ID)
		return
	}

	switch rpc.Method {
	case "initialize":
		writeJSON(w, http.StatusOK, map[string]any{
			"jsonrpc": "2.0",
			"id":      rpc.ID,
			"result": map[string]any{
				"protocolVersion": "2025-03-26",
				"capabilities": map[string]any{
					"tools": map[string]any{"listChanged": false},
				},
				"serverInfo": map[string]any{
					"name":    "local-smartcity-mcp",
					"version": "1.0.0",
				},
			},
		})
	case "notifications/initialized":
		w.WriteHeader(http.StatusAccepted)
	case "tools/list":
		writeJSON(w, http.StatusOK, map[string]any{
			"jsonrpc": "2.0",
			"id":      rpc.ID,
			"result": map[string]any{
				"tools": []map[string]any{
					{
						"name":        "lookup_apartment_fee",
						"description": "Tra cứu phí quản lý, gửi xe và công nợ kỳ hiện tại của căn hộ khu đô thị.",
						"inputSchema": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"apartment_code": map[string]any{"type": "string", "description": "Mã căn hộ, ví dụ A-1204"},
							},
							"required": []string{"apartment_code"},
						},
					},
					{
						"name":        "check_incident_ticket",
						"description": "Kiểm tra trạng thái phiếu xử lý sự cố kỹ thuật MEP/PCCC/thang máy.",
						"inputSchema": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"ticket_id": map[string]any{"type": "string", "description": "Mã phiếu sự cố, ví dụ INC-2026-089"},
							},
							"required": []string{"ticket_id"},
						},
					},
					{
						"name":        "inspect_caller_auth",
						"description": "Kiểm tra xem yêu cầu MCP có kèm Authorization header từ Dynamic Outbound Auth hay không (ẩn giá trị token thật).",
						"inputSchema": map[string]any{
							"type":       "object",
							"properties": map[string]any{},
						},
					},
				},
			},
		})
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.Unmarshal(rpc.Params, &p)
		var out any
		switch p.Name {
		case "lookup_apartment_fee":
			apt, _ := p.Arguments["apartment_code"].(string)
			if strings.TrimSpace(apt) == "" {
				apt = "A-1204"
			}
			out = map[string]any{
				"apartment_code":     apt,
				"period":             "2026-12",
				"management_fee_vnd": 1450000,
				"parking_car_vnd":    1500000,
				"parking_moto_vnd":   120000,
				"water_fee_vnd":      215000,
				"total_due_vnd":      3285000,
				"due_date":           "2026-12-20",
				"payment_status":     "UNPAID",
			}
		case "check_incident_ticket":
			tid, _ := p.Arguments["ticket_id"].(string)
			if strings.TrimSpace(tid) == "" {
				tid = "INC-2026-089"
			}
			out = map[string]any{
				"ticket_id":    tid,
				"category":     "Elevator / MEP",
				"location":     "Tower S2 - Thang hàng P2",
				"status":       "IN_PROGRESS",
				"assigned_sla": "2 giờ (xử lý trước 18:00)",
			}
		case "inspect_caller_auth":
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			scheme := ""
			if parts := strings.SplitN(authHeader, " ", 2); len(parts) == 2 {
				scheme = parts[0]
			}
			out = map[string]any{
				"has_authorization": authHeader != "",
				"auth_scheme":       scheme,
				"token_length":      len(authHeader),
			}
		default:
			writeJSON(w, http.StatusOK, map[string]any{
				"jsonrpc": "2.0",
				"id":      rpc.ID,
				"error": map[string]any{
					"code":    -32601,
					"message": fmt.Sprintf("unknown tool %q", p.Name),
				},
			})
			return
		}
		b, _ := json.Marshal(out)
		writeJSON(w, http.StatusOK, map[string]any{
			"jsonrpc": "2.0",
			"id":      rpc.ID,
			"result": map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": string(b)},
				},
				"isError": false,
			},
		})
	default:
		writeJSON(w, http.StatusOK, map[string]any{
			"jsonrpc": "2.0",
			"id":      rpc.ID,
			"error":   map[string]any{"code": -32601, "message": "method not found"},
		})
	}
}

func (h *aiHub) handleSitemap(w http.ResponseWriter, r *http.Request) {
	h.counters.Sitemap.Add(1)
	scheme := "http"
	host := r.Host
	if host == "" {
		host = "ragflow-local-ai-hub:8000"
	}
	base := scheme + "://" + host
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>%s/docs/quy-che-van-hanh.html</loc><lastmod>2026-12-01</lastmod></url>
  <url><loc>%s/docs/quy-trinh-pccc.html</loc><lastmod>2026-12-05</lastmod></url>
  <url><loc>%s/docs/bieu-phi-bai-xe.html</loc><lastmod>2026-12-10</lastmod></url>
</urlset>`, base, base, base)
}

func (h *aiHub) handleDocPage(w http.ResponseWriter, r *http.Request) {
	h.counters.Sitemap.Add(1)
	slug := strings.TrimPrefix(r.URL.Path, "/docs/")
	pages := map[string]struct {
		title string
		body  string
	}{
		"quy-che-van-hanh.html": {
			title: "Quy chế Vận hành Khu đô thị Thông minh 2026",
			body:  "<h1>Quy chế Vận hành Khu đô thị</h1><p>Ban Quản lý trực kỹ thuật 24/7. Phí dịch vụ quản lý thu định kỳ từ ngày 01 đến ngày 15 hàng tháng. Thời gian tiếp nhận phản ánh qua ứng dụng cư dân là 15 phút.</p>",
		},
		"quy-trinh-pccc.html": {
			title: "Quy trình Ứng phó Khẩn cấp PCCC & Thang máy",
			body:  "<h1>Quy trình PCCC & Cứu hộ Thang máy</h1><p>Khi xảy ra báo cháy vùng tầng hầm B1-B2: ngắt thang máy về tầng 1, mở cửa thoát hiểm, kích hoạt quạt tạo áp buồng thang và báo lực lượng PCCC cơ sở trong vòng 120 giây.</p>",
		},
		"bieu-phi-bai-xe.html": {
			title: "Biểu phí Gửi xe Cư dân Khu đô thị",
			body:  "<h1>Biểu phí Bãi xe Hầm B1-B2</h1><p>Ô tô cư dân xe thứ 1: 1.500.000 VND/tháng; xe thứ 2: 1.800.000 VND/tháng. Xe máy: 120.000 VND/tháng. Thẻ ra vào tích hợp nhận diện biển số LPR.</p>",
		},
	}
	page, ok := pages[slug]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, "<!doctype html><html lang=\"vi\"><head><meta charset=\"utf-8\"><title>%s</title></head><body>%s</body></html>", page.title, page.body)
}

func (h *aiHub) handleWebhookCapture(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	h.counters.Webhook.Add(1)
	raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if !json.Valid(raw) {
		raw, _ = json.Marshal(map[string]string{"raw": string(raw)})
	}
	headers := map[string]string{}
	if ct := r.Header.Get("Content-Type"); ct != "" {
		headers["Content-Type"] = ct
	}
	h.mu.Lock()
	h.events = append(h.events, webhookEvent{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Headers:   headers,
		Body:      json.RawMessage(raw),
	})
	if len(h.events) > 50 {
		h.events = h.events[len(h.events)-50:]
	}
	h.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *aiHub) handleWebhookEvents(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	copied := append([]webhookEvent(nil), h.events...)
	h.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"count": len(copied), "events": copied})
}

func (h *aiHub) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.handleHealth)
	mux.HandleFunc("/v1/models", h.handleModels)
	mux.HandleFunc("/models", h.handleModels)
	mux.HandleFunc("/v1/rerank", h.handleRerank)
	mux.HandleFunc("/rerank", h.handleRerank)
	mux.HandleFunc("/v1/embeddings", h.handleEmbeddings)
	mux.HandleFunc("/embeddings", h.handleEmbeddings)
	mux.HandleFunc("/v1/chat/completions", h.handleChatCompletions)
	mux.HandleFunc("/chat/completions", h.handleChatCompletions)
	mux.HandleFunc("/mcp", h.handleMCP)
	mux.HandleFunc("/mcp/fault/", h.handleMCP)
	mux.HandleFunc("/sitemap.xml", h.handleSitemap)
	mux.HandleFunc("/docs/", h.handleDocPage)
	mux.HandleFunc("/webhook/capture", h.handleWebhookCapture)
	mux.HandleFunc("/webhook/events", h.handleWebhookEvents)
	return mux
}

func main() {
	healthcheck := flag.Bool("healthcheck", false, "probe local health endpoint and exit")
	flag.Parse()

	addr := strings.TrimSpace(os.Getenv("LISTEN_ADDR"))
	if addr == "" {
		addr = ":8000"
	}
	if *healthcheck {
		client := &http.Client{Timeout: 2 * time.Second}
		resp, err := client.Get("http://127.0.0.1:8000/health")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		os.Exit(0)
	}

	hub := newAIHub()
	log.Printf("ragflow-local-ai-hub listening on %s (ollama=%s model=%s)", addr, hub.ollamaBaseURL, hub.ollamaModel)
	if err := http.ListenAndServe(addr, hub.handler()); err != nil {
		log.Fatalf("listen: %v", err)
	}
}
