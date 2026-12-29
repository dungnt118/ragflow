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

package mcp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"ragflow/internal/common"
	mcpclient "ragflow/internal/mcp/client"
)

const (
	maxFallbackToolTextBytes = 8192
	maxToolErrorBodyBytes    = 7680
	maxMCPErrorDetailBytes   = 512
)

// HandleCallError converts outbound MCP failures into redacted structured tool text
// with nil error so Eino ToolsNode never crashes the turn, while emitting typed SSE
// auth signals for dynamic HTTP 401 rejections.
func HandleCallError(ctx context.Context, toolName string, policy mcpclient.AuthPolicy, err error) (string, error) {
	if err == nil {
		return "", nil
	}
	if ctx != nil && errors.Is(ctx.Err(), context.Canceled) {
		return "", ctx.Err()
	}

	safeTool := strings.TrimSpace(toolName)
	if safeTool == "" {
		safeTool = "mcp_tool"
	}

	if authErr, ok := mcpclient.ParseUpstreamAuthError(err); ok {
		code := mcpclient.NormalizeAllowlistedErrorCode(authErr.ErrorCode)
		if authErr.StatusCode == http.StatusUnauthorized {
			if policy.Mode == mcpclient.AuthModeDynamic {
				event, normalized := ClassifyAuth401Event(code)
				EmitAuthSignal(ctx, event, normalized, safeTool)
				common.Warn("mcp tool dynamic authorization rejected",
					zap.String("tool", safeTool),
					zap.Int("status", authErr.StatusCode),
					zap.String("error_code", normalized),
					zap.String("sse_event", event),
				)
				if event == EventAuthCleared {
					return fmt.Sprintf(
						"[MCP_FALLBACK] tool=%q status=401 code=%q action=\"auth_cleared\": MCP tool is unavailable because session authorization was revoked or invalidated. Do not retry this tool; answer using the Knowledge Base and inform the user softly if live data is required.",
						safeTool, normalized,
					), nil
				}
				return fmt.Sprintf(
					"[MCP_FALLBACK] tool=%q status=401 code=%q action=\"auth_expired\": MCP tool is temporarily unavailable because session authorization has expired. Answer using the Knowledge Base while the host refreshes the session.",
					safeTool, normalized,
				), nil
			}
			common.Warn("mcp tool static authorization rejected",
				zap.String("tool", safeTool),
				zap.Int("status", authErr.StatusCode),
				zap.String("error_code", code),
			)
			return fmt.Sprintf(
				"[MCP_FALLBACK] tool=%q status=401 category=\"auth_rejected\": MCP tool is temporarily unavailable due to upstream authorization failure. Answer using the Knowledge Base.",
				safeTool,
			), nil
		}

		// HTTP 403 Forbidden: never emit mcp_auth_expired / mcp_auth_cleared.
		common.Warn("mcp tool access forbidden",
			zap.String("tool", safeTool),
			zap.Int("status", authErr.StatusCode),
			zap.String("error_code", code),
		)
		if code != "" {
			return fmt.Sprintf(
				"[MCP_FALLBACK] tool=%q status=403 code=%q category=\"forbidden\": Access to this MCP tool is not permitted for the current account or scope. Answer using the Knowledge Base and explain the permission limitation softly.",
				safeTool, code,
			), nil
		}
		return fmt.Sprintf(
			"[MCP_FALLBACK] tool=%q status=403 category=\"forbidden\": Access to this MCP tool is not permitted for the current session. Answer using the Knowledge Base.",
			safeTool,
		), nil
	}

	if httpErr, ok := mcpclient.ParseUpstreamHTTPError(err); ok {
		code := mcpclient.NormalizeAllowlistedErrorCode(httpErr.ErrorCode)
		retryAfter := strings.TrimSpace(httpErr.RetryAfter)
		common.Warn("mcp tool upstream HTTP error; returning graceful fallback",
			zap.String("tool", safeTool),
			zap.Int("status", httpErr.StatusCode),
			zap.String("error_code", code),
			zap.String("retry_after", retryAfter),
		)
		if httpErr.StatusCode == http.StatusTooManyRequests {
			retryHint := "a few seconds"
			if retryAfter != "" && retryAfter != "0" {
				retryHint = retryAfter + "s"
			}
			return fmt.Sprintf(
				"[MCP_FALLBACK] tool=%q status=429 retry_after=%q category=\"rate_limited\": MCP service is temporarily rate-limited; advise the user to retry after %s and answer with Knowledge Base context if helpful.",
				safeTool, retryAfter, retryHint,
			), nil
		}
		if httpErr.StatusCode >= http.StatusInternalServerError {
			var parts []string
			parts = append(parts, fmt.Sprintf("tool=%q", safeTool))
			parts = append(parts, fmt.Sprintf("status=%d", httpErr.StatusCode))
			if code != "" {
				parts = append(parts, fmt.Sprintf("code=%q", code))
			}
			if retryAfter != "" {
				parts = append(parts, fmt.Sprintf("retry_after=%q", retryAfter))
			}
			parts = append(parts, `category="upstream_unavailable"`)
			return fmt.Sprintf(
				"[MCP_FALLBACK] %s: MCP service is temporarily unavailable. Continue answering using the Knowledge Base and note that live tool data could not be retrieved right now.",
				strings.Join(parts, " "),
			), nil
		}
		return fmt.Sprintf(
			"[MCP_FALLBACK] tool=%q status=%d category=\"http_error\": MCP tool request could not be completed. Continue answering using the Knowledge Base.",
			safeTool, httpErr.StatusCode,
		), nil
	}

	category := classifyTransportOrProtocolError(err)
	if category == "mcp_error" {
		detail := mcpclient.SanitizeDynamicToolText(ctx, err.Error(), maxMCPErrorDetailBytes)
		common.Warn("mcp tool call returned error; returning graceful fallback",
			zap.String("tool", safeTool),
			zap.String("category", category),
			zap.String("detail", detail),
		)
		msg := fmt.Sprintf(
			"[MCP_FALLBACK] tool=%q category=%q: %s. Continue answering using the Knowledge Base.",
			safeTool, category, detail,
		)
		return mcpclient.SanitizeDynamicToolText(ctx, msg, maxFallbackToolTextBytes), nil
	}

	common.Warn("mcp tool call failed; returning graceful fallback",
		zap.String("tool", safeTool),
		zap.String("category", category),
	)
	return fmt.Sprintf(
		"[MCP_FALLBACK] tool=%q category=%q: MCP tool could not be reached in time or encountered a transport/configuration error. Continue answering using the Knowledge Base.",
		safeTool, category,
	), nil
}

// HandleToolResult processes a tools/call response. Both static and dynamic isError=true
// responses are scrubbed, truncated on a valid UTF-8 boundary, and returned with nil error
// so the Eino ReAct loop falls back gracefully without crashing.
func HandleToolResult(ctx context.Context, toolName string, policy mcpclient.AuthPolicy, res *mcpclient.CallResult) (string, error) {
	if res == nil {
		return "", nil
	}
	safeTool := strings.TrimSpace(toolName)
	if safeTool == "" {
		safeTool = "mcp_tool"
	}
	if res.IsError {
		common.Warn("mcp tool returned isError; returning graceful fallback",
			zap.String("tool", safeTool),
			zap.String("mode", string(policy.Mode)),
		)
		sanitizedBody := mcpclient.SanitizeDynamicToolText(ctx, strings.TrimSpace(res.Text), maxToolErrorBodyBytes)
		if sanitizedBody == "" {
			sanitizedBody = "upstream tool reported an error"
		}
		combined := fmt.Sprintf(
			"[MCP_TOOL_ERROR] tool=%q: %s (Fallback: continue answering using available Knowledge Base context if possible.)",
			safeTool, sanitizedBody,
		)
		return mcpclient.SanitizeDynamicToolText(ctx, combined, maxFallbackToolTextBytes), nil
	}
	if policy.Mode == mcpclient.AuthModeDynamic {
		return mcpclient.SanitizeDynamicToolText(ctx, res.Text, 0), nil
	}
	return res.Text, nil
}

func classifyTransportOrProtocolError(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return "timeout"
		}
		return "network_error"
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return "network_error"
	}
	var opErr *net.OpError
	var dnsErr *net.DNSError
	if errors.As(err, &opErr) || errors.As(err, &dnsErr) {
		return "network_error"
	}
	if errors.Is(err, mcpclient.ErrMCPAuthRequired) ||
		errors.Is(err, mcpclient.ErrMCPDynamicAuthDisabled) ||
		errors.Is(err, mcpclient.ErrMCPRedirectBlocked) ||
		errors.Is(err, mcpclient.ErrMCPCrossOriginEndpoint) ||
		errors.Is(err, mcpclient.ErrMCPInvalidAuthPolicy) {
		return "auth_config_error"
	}
	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline exceeded") {
		return "timeout"
	}
	if strings.Contains(lower, "connection failed") ||
		strings.Contains(lower, "connection refused") ||
		strings.Contains(lower, "connection reset") ||
		strings.Contains(lower, "no such host") ||
		strings.Contains(lower, "unexpected eof") {
		return "network_error"
	}
	return "mcp_error"
}
