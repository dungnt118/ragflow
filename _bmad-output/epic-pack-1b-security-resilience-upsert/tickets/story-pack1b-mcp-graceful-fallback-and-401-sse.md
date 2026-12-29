---
id: 5
type: story
title: "[PACK-1B · M2] MCP Graceful Fallback, phân loại 401 SSE, bypass T0 Cache & cổng local http://"
parent: epic-pack-1b-security-resilience-upsert
covers: [REQ-09, REQ-10]
okrs: [OKR-1, OKR-3]
invariants: [INV-2, INV-3, INV-5]
context:
  - _bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md
  - internal/mcp/client/auth_policy.go
  - internal/mcp/client/mcp_client.go
  - internal/mcp/client/mcp_call.go
  - internal/mcp/client/auth_test.go
  - internal/agent/tool/mcp.go
  - internal/agent/tool/mcp_test.go
  - internal/service/agent.go
  - internal/service/chat_pipeline.go
after: [1]
refined: true
hitl: false
risk: high
---

# [PACK-1B · M2] MCP Graceful Fallback, phân loại 401 SSE, bypass T0 Cache & cổng local http://

## Description

Tạo gói mở rộng mới `internal/ext/mcp/` (`signal.go`, `fallback.go`, `fallback_test.go`, header Apache-2.0, chỉ phụ thuộc `internal/mcp/client`, `internal/common`, `zap`, stdlib — `0` import cycle) và gắn thin hooks `<= 12` dòng vào các tệp xương sống:

1. **Phân loại mã lỗi chuẩn `CONTRACT-01` (`internal/mcp/client/auth_policy.go`, `mcp_client.go`):**
   - Bổ sung `ErrorCode string` vào `UpstreamAuthError` và kiểu `UpstreamHTTPError{StatusCode, ErrorCode, RetryAfter, Method}`.
   - Trong `checkMCPHTTPStatus` (`mcp_client.go:874-889`), đọc tối đa `4096` bytes **chỉ để trích xuất allowlisted JSON `errorCode`** (và fallback `WWW-Authenticate` `error="invalid_token"` + header `Retry-After`). Tuyệt đối **không nhúng raw response body** của `401`/`403`/`429`/`5xx` vào `.Error()` (giữ xanh `TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak`).
2. **Cổng cleartext `http://` cho Local Docker (`internal/mcp/client/mcp_call.go:108-114`):**
   - Cho phép gửi credential header qua `http://` **CHỈ KHI `opts.AllowPrivateHosts && !opts.RequireHTTPS`**; khi `AllowPrivateHosts=false` hoặc `RequireHTTPS=true` (Production) vẫn chặn cứng HTTPS 100%.
3. **Graceful Fallback & Redaction (`internal/ext/mcp/fallback.go` + hook `internal/agent/tool/mcp.go:175-196`):**
   - Khi outbound MCP gặp timeout (`>10s`), `5xx`, `503 AUTH_INFRASTRUCTURE_UNAVAILABLE`, `429`, `403`, lỗi DNS/TCP, JSON-RPC error, hoặc **static lẫn dynamic `isError=true`**: KHÔNG trả Go `error` làm sập Eino `ToolsNode`; luôn scrub `Bearer`/`Basic`/runtime secrets và trả tool-text có cấu trúc + `nil` error để LLM chuyển sang trả lời bằng Kho tri thức.
   - Cập nhật `TestMCPToolAdapter_InvokableRunIsError` (`internal/agent/tool/mcp_test.go:400-427`) theo yêu cầu mới (giữ nguyên test `CallTool` raw error).
4. **Phát tín hiệu SSE `401` (`internal/ext/mcp/signal.go` + hook ~5 dòng `internal/service/agent.go:2688`):**
   - Khi `AuthModeDynamic` gặp `401 TOKEN_EXPIRED` -> phát SSE `event: "mcp_auth_expired"`, `data: {"error_code":"TOKEN_EXPIRED","tool":"..."}`.
   - Khi `AuthModeDynamic` gặp `401` với `CREDENTIAL_REVOKED`, `ACCOUNT_DISABLED`, `IDENTITY_NOT_FOUND`, `INVALID_OAUTH_CLAIMS` -> phát SSE `event: "mcp_auth_cleared"`, `data: {"error_code":"<CODE>","tool":"..."}`.
5. **Chặn T0 Cache khi có Dynamic MCP Auth (`internal/service/chat_pipeline.go:5874`):**
   - Thêm chốt `if mcpclient.HasRuntimeAuth(ctx) { return false }` trong `shouldUseChatT0Cache` (`~3` dòng) để đảm bảo `0%` lưu/trả cache chéo phiên có `X-MCP-Authorization`.

## Requirements

- **REQ-09 (OKR-1) — mcp-fallback-and-redaction:** WHEN an outbound MCP call fails with timeout, `5xx`, `503`, `429`, `403`, or `isError=true`, `MCPToolAdapter` shall return redacted text with `nil` error.
- **REQ-10 (OKR-1) — mcp-401-sse-t0-and-local-http:** WHEN dynamic MCP returns `401`, the server shall emit typed SSE auth events, bypass T0 cache, and gate local `http://` headers.

## Invariants & Boundaries

- Binding invariants: `INV-2` (`rfx1-thin-seam-boundary`), `INV-3` (`zero-token-leak-and-no-widget-v2`), `INV-5` (`preserve-nine-custom-clusters`).
- Must not change: Không sửa `internal/service/bot_completion.go` (`WriteChatbotRunEvent` đã truyền event SSE sẵn); không làm lộ bất kỳ raw `401`/`403`/`5xx` body hay token nào ra `.Error()`, logs, DB, SSE hay tool-text; không sửa `agent.go` vượt `15` dòng so với bản sau S1.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| MCP-01 | Timeout `>10s`, DNS/TCP reset, `500`/`502`/`504`, `503 AUTH_INFRASTRUCTURE_UNAVAILABLE` | `InvokableRun` trả `(structuredFallbackText, nil)` (`0` crash Eino), không phát `mcp_auth_expired` / `mcp_auth_cleared` | `internal/ext/mcp/fallback_test.go`, `internal/agent/tool/mcp_test.go` |
| MCP-02 | Static MCP `isError=true` và Dynamic MCP `isError=true` chứa `Bearer secret-xyz` | Đều trả `(sanitizedStructuredText, nil)` cắt đúng biên UTF-8, `0` chuỗi `secret-xyz` | `mcp_test.go`, `fallback_test.go` |
| MCP-03 | Dynamic `401 TOKEN_EXPIRED` vs `401 CREDENTIAL_REVOKED` / `ACCOUNT_DISABLED` / `IDENTITY_NOT_FOUND` / `INVALID_OAUTH_CLAIMS` | `TOKEN_EXPIRED` phát `mcp_auth_expired`; nhóm thu hồi phát `mcp_auth_cleared`; đều trả fallback text + `nil` error | `fallback_test.go`, `auth_test.go` |
| MCP-04 | `403 INSUFFICIENT_SCOPE` & `429` kèm `Retry-After: 5` | Trả tool-text hướng dẫn mềm (nêu thời gian retry cho `429`), `0` auth-expired event | `fallback_test.go`, `auth_test.go` |
| MCP-06 | Response `401`/`403`/`5xx` có raw body chứa token bí mật | `TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak` PASS; `0` rò raw body/token ở `.Error()`, tool-text, SSE, logs | `internal/mcp/client/auth_test.go`, `fallback_test.go` |
| MCP-07 | Gọi `shouldUseChatT0Cache` với `mcpclient.WithRuntimeAuth(ctx, ...)` | Trả `false` (`0` T0 cache hit/write) | `internal/service/chat_pipeline_t0_auth_test.go` (hoặc test trong `internal/service/`) |
| MCP-08 | `CallTool` tới `http://` kèm credential header với 3 tổ hợp: (`AllowPrivateHosts=true, RequireHTTPS=false`), (`AllowPrivateHosts=false, RequireHTTPS=false`), (`AllowPrivateHosts=true, RequireHTTPS=true`) | Chỉ tổ hợp 1 cho phép gửi local; 2 tổ hợp còn lại từ chối cứng | `internal/mcp/client/auth_test.go` |

Verify: `./build.sh --test ./internal/ext/mcp/... ./internal/mcp/client/... ./internal/agent/tool/... ./internal/service/...` PASS 100%.

## References

- parent — `_bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md`, Requirements REQ-09..10
- contract — `_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md`, Sections 3–5

## Notes

- Tạo mới: `internal/ext/mcp/signal.go`, `internal/ext/mcp/fallback.go`, `internal/ext/mcp/fallback_test.go`.
- Schema JSON event SSE khớp tuyệt đối với Story 6: `event: "mcp_auth_expired" | "mcp_auth_cleared"`, `data: {"error_code": "<CODE>", "tool": "<tool_name>"}`.
- Story 5 khi cham internal/service/agent.go can giu nguyen 2 diem moc scope.PopulateRootScopeFromDSL (sau khoi tao root trong RunAgent, uu tien versionRow.DSL khi versionRow!=nil) va withAgentEnforcedDocScope trong buildRunFunc; phan them moi tren agent.go hien la +12/-76 (luu y ngan sach spine hook <=15 khi ghep Story 5).
