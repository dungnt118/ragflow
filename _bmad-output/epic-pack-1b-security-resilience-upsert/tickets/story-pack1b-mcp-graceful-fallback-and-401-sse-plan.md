---
title: '[PACK-1B · M2] MCP Graceful Fallback, phân loại 401 SSE, bypass T0 Cache & cổng local http://'
type: feature
ticket: '5'
created: '2026-12-30'
status: built
baseline_revision: '2f8c1a3f46366a42b7230956b7ab882a45d1a08c'
route: full
route_source: pinned
risk: high
review: thorough
review_source: pinned
lenses_ran:
  - blind-hunter
  - edge-case-hunter
  - verification-gap
  - intent-alignment
review_loop_iteration: 0
followup_review_recommended: false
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
warnings:
  - oversized
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-09, REQ-10, INV-2, INV-3, INV-5, OKR-1, OKR-3

**Problem:** Hiện `MCPToolAdapter.InvokableRun` trả Go `error` làm sập Eino `ToolsNode` khi outbound MCP gặp timeout, `5xx`/`503`, `429`, DNS/TCP lỗi, JSON-RPC error hoặc static `isError=true`; `checkMCPHTTPStatus` chưa phân loại `errorCode` chuẩn `CONTRACT-01` hay `Retry-After` và đọc raw body `5xx`/`429` vào `.Error()`; `agent.go` chưa phát tín hiệu SSE `mcp_auth_expired` / `mcp_auth_cleared`; `t0Eligible` chưa bypass T0 cache khi có `X-MCP-Authorization`; và `CallTool` chặn cả cổng cleartext `http://` ở môi trường Local Docker (`AllowPrivateHosts && !RequireHTTPS`).

**Approach:** Tạo gói mở rộng `internal/ext/mcp/` (`signal.go`, `fallback.go`, `fallback_test.go`) hoàn toàn cô lập (`0` import cycle), mở rộng phân loại lỗi an toàn không rò raw body tại `internal/mcp/client/`, mở cổng `http://` có điều kiện tại `mcp_call.go`, và gắn các thin hook `<= 12` dòng vào `internal/agent/tool/mcp.go`, `internal/service/agent.go` và `internal/service/chat_pipeline.go`.

## Boundaries & Constraints

**Always:**
- `INV-2` (`rfx1-thin-seam-boundary`): Cô lập logic mới trong `internal/ext/mcp/` (chỉ phụ thuộc `internal/mcp/client`, `internal/common`, `go.uber.org/zap`, stdlib; `0` import cycle). Giữ thin hook trên `internal/service/agent.go` `<= 12` dòng thêm mới so với bản sau S1 và giữ nguyên 100% 2 điểm móc S1 (`scope.PopulateRootScopeFromDSL`, `withAgentEnforcedDocScope`).
- `INV-3` (`zero-token-leak-and-no-widget-v2`): Tuyệt đối `0` rò token hay raw response body của `401`/`403`/`429`/`5xx` ra `.Error()`, tool-text, SSE payload, logs, DB hay T0 cache. Giữ xanh `TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak`.
- `INV-5` (`preserve-nine-custom-clusters`): Giữ nguyên tương thích ngược `IsUpstreamAuthRejection`, hành vi raw error của `mcpclient.CallTool`, hành vi `MCPToolAdapter` không URL (`not yet implemented`) và `marshalArguments`.
- Mọi tệp Go tạo mới mang header bản quyền Apache-2.0. Hợp đồng SSE cố định khớp Story 6 (`ticket 6`): `event: "mcp_auth_expired" | "mcp_auth_cleared"`, `data: {"error_code": "<ALLOWLIST_CODE>", "tool": "<tool_name>"}`.

**Never:**
- Không sửa `internal/service/bot_completion.go`, `internal/service/agentic_pipeline.go` (S4), `tools/local-ai-hub/` (S4), `web/` (S6, ticket 6), `internal/migration/v000*.go`, `tickets.toml`, `epic-*.md`, `.agents/skills/bmad*`, `_bmad/config.toml`.
- Không làm mềm assertion của `TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak` hay các test raw error của `mcpclient.CallTool`.
- Không phát `mcp_auth_expired` / `mcp_auth_cleared` cho static mode, `403`, `429`, `5xx`/`503`, timeout hay lỗi kết nối.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| REQ-09 | Timeout `>10s`, DNS/TCP reset, `500`/`502`/`504`, `503 AUTH_INFRASTRUCTURE_UNAVAILABLE` (`MCP-01`) | Outbound MCP fail với timeout / transport error / HTTP `5xx` hoặc JSON-RPC error | `InvokableRun` trả `(structuredFallbackText, nil)` (`0` crash Eino), `0` SSE auth event | Ghi `common.Warn` sạch, hướng dẫn LLM dùng Kho tri thức; riêng `ctx.Err() == context.Canceled` giữ hủy phiên |
| REQ-09 | Static & Dynamic `isError=true` kèm bí mật (`MCP-02`) | `tools/call` trả `isError=true` chứa `Bearer secret-xyz` và chuỗi UTF-8 dài `>8192` bytes | Cả static lẫn dynamic đều trả `(sanitizedStructuredText, nil)` cắt đúng biên UTF-8, `0` `secret-xyz` | Không trả Go `error`; `TestMCPToolAdapter_InvokableRunIsError` cập nhật khớp |
| REQ-10 | Dynamic `401 TOKEN_EXPIRED` vs nhóm thu hồi (`MCP-03`) | `AuthModeDynamic` gặp `401` JSON `errorCode` (`TOKEN_EXPIRED` hoặc `CREDENTIAL_REVOKED`/`ACCOUNT_DISABLED`/`IDENTITY_NOT_FOUND`/`INVALID_OAUTH_CLAIMS`) hoặc `WWW-Authenticate: Bearer error="invalid_token"` | `TOKEN_EXPIRED` phát SSE `mcp_auth_expired`; nhóm thu hồi phát SSE `mcp_auth_cleared` với `{"error_code":"<CODE>","tool":"<tool>"}`; `InvokableRun` trả fallback text + `nil` | Static `401` không phát SSE; vẫn trả fallback text + `nil` |
| REQ-09 | `403 INSUFFICIENT_SCOPE` & `429` kèm `Retry-After: 5` (`MCP-04`) | Upstream trả `403` (JSON `errorCode`) hoặc `429` với header `Retry-After: 5` | Trả tool-text hướng dẫn mềm (nêu mã lỗi allowlist cho `403` và thời gian retry cho `429`) + `nil` error; `0` SSE auth event | Không nhúng raw body; `Retry-After` được sanitize an toàn |
| INV-3 | Chống rò raw body `401`/`403`/`429`/`5xx` (`MCP-06`) | Upstream trả `401`/`403`/`429`/`500`/`503` chứa secret trong raw body | `checkMCPHTTPStatus` đọc tối đa `4096` bytes chỉ trích allowlisted `errorCode`; `.Error()`, tool-text, SSE, logs có `0` raw body/secret | `TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak` PASS |
| REQ-10 | Bypass T0 Cache khi có Dynamic MCP Auth (`MCP-07`) | `t0Eligible` gọi với `mcpclient.WithRuntimeAuth(ctx, "Bearer ...")` khi `DefaultT0Cache().Enabled() == true` | Trả `false` (`0` T0 cache read/write) | Không có runtime auth vẫn giữ nguyên hành vi T0 cache hiện tại |
| REQ-10 | Cổng cleartext `http://` theo 3 tổ hợp cờ (`MCP-08`) | `CallTool` tới `http://` kèm credential header với (`AllowPrivateHosts=true, RequireHTTPS=false`), (`false, false`), (`true, true`) | Chỉ tổ hợp `(true, false)` cho phép gửi; 2 tổ hợp còn lại từ chối cứng | Trả lỗi từ chối cleartext / strict TLS |

</intent-contract>

## Code Map

- `internal/ext/mcp/signal.go` (tạo mới, Apache-2.0) -- Định nghĩa `EventAuthExpired`, `EventAuthCleared`, `AuthSignalPayload`, `AuthSignalEmitter`, `WithAuthSignalEmitter`, `EmitAuthSignal`, `ClassifyAuth401Event`.
- `internal/ext/mcp/fallback.go` (tạo mới, Apache-2.0) -- Định nghĩa `HandleCallError`, `HandleToolResult` cho `MCPToolAdapter`, phân loại `UpstreamAuthError` / `UpstreamHTTPError` / timeout / transport / JSON-RPC / `isError=true`, redact secret và phát SSE signal khi `AuthModeDynamic` gặp `401`.
- `internal/ext/mcp/fallback_test.go` (tạo mới, Apache-2.0) -- Unit tests cho `MCP-01..MCP-04`, `MCP-06`, static vs dynamic `401`, `context.Canceled`, UTF-8 truncation, zero secret leak.
- `internal/mcp/client/auth_policy.go` -- Bổ sung `ErrorCode string` vào `UpstreamAuthError`, thêm `UpstreamHTTPError{StatusCode, ErrorCode, RetryAfter, Method}`, helper `ParseUpstreamAuthError`, `ParseUpstreamHTTPError`, allowlist `errorCode` chuẩn `CONTRACT-01`, parser `WWW-Authenticate` và sanitizer `Retry-After`.
- `internal/mcp/client/mcp_client.go` -- Cập nhật `checkMCPHTTPStatus` (dòng `871-889`) đọc tối đa `4096` bytes trích allowlisted `errorCode` + `Retry-After`, không nhúng raw body của `401`/`403`/`429`/`5xx` vào `.Error()`.
- `internal/mcp/client/mcp_call.go` -- Cập nhật cổng cleartext `http://` (dòng `105-110`): chỉ cho phép khi `opts.AllowPrivateHosts && !opts.RequireHTTPS` (so khớp scheme case-insensitive).
- `internal/mcp/client/auth_test.go` -- Giữ nguyên `TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak`, bổ sung tests cho `MCP-03` (JSON `errorCode` + `WWW-Authenticate`), `MCP-04` (`403`, `429` + `Retry-After`), `MCP-06` (`403`/`429`/`5xx` body leak guard), `MCP-08` (3 tổ hợp `http://`).
- `internal/agent/tool/mcp.go` -- Thay khối xử lý `err` & `res` sau `mcpclient.CallTool` (dòng `180-200`) bằng thin hook gọi `extmcp.HandleCallError` và `extmcp.HandleToolResult`.
- `internal/agent/tool/mcp_test.go` -- Cập nhật `TestMCPToolAdapter_InvokableRunIsError` theo đặc tả mới (static + dynamic `isError=true` trả sanitized text + `nil` error), bổ sung tests adapter với timeout/`503`/`401` SSE/`429`/`403`.
- `internal/service/agent.go` -- Thêm thin hook `+2` dòng (`import extmcp` + `ctx2 = extmcp.WithAuthSignalEmitter(ctx2, emit)` ngay sau dòng `2688` `withAgentEnforcedDocScope`), giữ nguyên 100% 2 điểm móc S1.
- `internal/service/chat_pipeline.go` -- Thêm import `mcpclient` và chốt `if mcpclient.HasRuntimeAuth(ctx) { return false }` ở đầu `t0Eligible` (dòng `5874`).
- `internal/service/chat_pipeline_t0_auth_test.go` (tạo mới, Apache-2.0) -- Kiểm chứng `MCP-07` (`t0Eligible` trả `false` khi có `WithRuntimeAuth` và `true` khi không có, đồng thời xác nhận `WriteChatbotRunEvent` serialize `mcp_auth_expired`/`mcp_auth_cleared` khớp hợp đồng S6).

## Tasks & Acceptance

**Execution:**
- [x] `internal/mcp/client/auth_policy.go` -- Mở rộng `UpstreamAuthError.ErrorCode`, thêm `UpstreamHTTPError`, `ParseUpstreamAuthError`, `ParseUpstreamHTTPError`, allowlist `errorCode` `CONTRACT-01`, `WWW-Authenticate` fallback và `Retry-After` sanitizer -- Chuẩn hóa phân loại lỗi không rò raw body (`REQ-09`, `REQ-10`, `INV-3`).
- [x] `internal/mcp/client/mcp_client.go` -- Cập nhật `checkMCPHTTPStatus` đọc tối đa `4096` bytes trích allowlisted `errorCode` và `Retry-After`, trả `UpstreamAuthError` (`401`/`403`) hoặc `UpstreamHTTPError` (`429`/`5xx`/non-2xx) không chứa raw body -- Chống rò rỉ dữ liệu ở tầng HTTP client (`REQ-09`, `REQ-10`, `INV-3`).
- [x] `internal/mcp/client/mcp_call.go` -- Cho phép gửi credential header qua `http://` chỉ khi `opts.AllowPrivateHosts && !opts.RequireHTTPS` -- Mở cổng kiểm thử Local Docker mà giữ chặn cứng Production (`REQ-10`).
- [x] `internal/ext/mcp/signal.go` -- Tạo mới gói tín hiệu SSE (`EventAuthExpired`, `EventAuthCleared`, `AuthSignalPayload`, `WithAuthSignalEmitter`, `EmitAuthSignal`, `ClassifyAuth401Event`) kèm Apache-2.0 -- Cô lập hợp đồng SSE với Story 6 không tạo import cycle (`REQ-10`, `INV-2`, `INV-3`).
- [x] `internal/ext/mcp/fallback.go` -- Tạo mới bộ xử lý Graceful Fallback (`HandleCallError`, `HandleToolResult`) cho mọi lỗi MCP và `isError=true`, redact secret và phát SSE cho dynamic `401` -- Đảm bảo `0` crash Eino `ToolsNode` và `0` rò token (`REQ-09`, `REQ-10`, `INV-2`, `INV-3`).
- [x] `internal/agent/tool/mcp.go` -- Gắn thin hook gọi `extmcp.HandleCallError` và `extmcp.HandleToolResult` trong `InvokableRun` (giữ nguyên validate URL rỗng và `marshalArguments`) -- Kết nối adapter với gói mở rộng (`REQ-09`, `REQ-10`, `INV-2`, `INV-5`).
- [x] `internal/service/agent.go` -- Gắn thin hook `+2` dòng `extmcp.WithAuthSignalEmitter(ctx2, emit)` sau `withAgentEnforcedDocScope` trong `buildRunFunc` -- Nối tín hiệu SSE từ tool về stream `events` (`REQ-10`, `INV-2`, `INV-5`).
- [x] `internal/service/chat_pipeline.go` -- Thêm chốt `if mcpclient.HasRuntimeAuth(ctx) { return false }` ở đầu `t0Eligible` -- Chặn tuyệt đối T0 cache khi phiên mang `X-MCP-Authorization` (`REQ-10`, `INV-3`).
- [x] `internal/ext/mcp/fallback_test.go`, `internal/mcp/client/auth_test.go`, `internal/agent/tool/mcp_test.go`, `internal/service/chat_pipeline_t0_auth_test.go` -- Viết và cập nhật đầy đủ unit tests phủ `MCP-01..MCP-04`, `MCP-06..MCP-08` và hợp đồng SSE -- Chứng minh toàn bộ yêu cầu và bất biến (`REQ-09`, `REQ-10`, `INV-2`, `INV-3`, `INV-5`, `OKR-1`, `OKR-3`).

**Acceptance Criteria:**
- REQ-09: WHEN an outbound MCP call fails with timeout, DNS/TCP error, `5xx`, `503 AUTH_INFRASTRUCTURE_UNAVAILABLE`, `429`, `403`, JSON-RPC error, or static/dynamic `isError=true`, `MCPToolAdapter.InvokableRun` shall return a sanitized structured fallback string and `nil` error without leaking tokens or raw upstream bodies.
- REQ-10: WHEN a dynamic MCP call receives HTTP `401`, the server shall emit SSE `mcp_auth_expired` for `TOKEN_EXPIRED` (or `WWW-Authenticate` `invalid_token`) and `mcp_auth_cleared` for `CREDENTIAL_REVOKED`/`ACCOUNT_DISABLED`/`IDENTITY_NOT_FOUND`/`INVALID_OAUTH_CLAIMS` with JSON `{"error_code":"<CODE>","tool":"<tool>"}`, `t0Eligible` shall return `false` whenever `mcpclient.HasRuntimeAuth(ctx)` is true, and `CallTool` shall allow credential headers over `http://` only when `AllowPrivateHosts && !RequireHTTPS`.
- INV-2 / INV-3 / INV-5 / OKR-3: WHEN `./build.sh --test ./internal/ext/mcp/... ./internal/mcp/client/... ./internal/agent/tool/... ./internal/service/...` runs in `ragflow-go-builder:wave6`, all tests (including `TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak` and `CallTool` raw error tests) shall pass, `internal/service/agent.go` shall keep both S1 hooks intact with `<= 12` added lines, and `internal/ext/mcp` shall have zero import cycles.

## Implementation Notes

- Tạo gói mở rộng `internal/ext/mcp/` (`signal.go`, `fallback.go`, `fallback_test.go`, Apache-2.0) chỉ phụ thuộc `internal/mcp/client`, `internal/common`, `go.uber.org/zap`, stdlib (`0` import cycle).
- Mở rộng `internal/mcp/client/auth_policy.go` (`UpstreamAuthError.ErrorCode`, `UpstreamHTTPError`, `ParseUpstreamAuthError`, `ParseUpstreamHTTPError`, `NormalizeAllowlistedErrorCode`, `extractAllowlistedErrorCode`, `sanitizeRetryAfter`), cập nhật `checkMCPHTTPStatus` tại `internal/mcp/client/mcp_client.go` đọc tối đa `4096` bytes không nhúng raw body vào `.Error()`, và mở cổng `http://` có điều kiện `opts.AllowPrivateHosts && !opts.RequireHTTPS` tại `internal/mcp/client/mcp_call.go`.
- Gắn thin hooks: `internal/agent/tool/mcp.go` (`+3/-20`), `internal/service/agent.go` (`+2/-0`, giữ nguyên 100% 2 điểm móc S1 `scope.PopulateRootScopeFromDSL` và `withAgentEnforcedDocScope`), `internal/service/chat_pipeline.go` (`+4/-0` chặn T0 cache trong `t0Eligible` khi `mcpclient.HasRuntimeAuth(ctx)`).
- Cập nhật `internal/agent/tool/mcp_test.go` (`TestMCPToolAdapter_InvokableRunIsError` + `TestMCPToolAdapter_InvokableRunGracefulFallbackAndSSE`) và `internal/service/agent_tool_history_test.go` (chuyển subtest MCP HTTP `500` sang kiểm chứng Graceful Fallback `REQ-09`, đồng thời bổ sung subtest `tool_hard_error` với JSON arguments lỗi để bảo toàn 100% độ phủ không lưu memory khi tool trả hard error).
- Bổ sung `internal/service/chat_pipeline_t0_auth_test.go` kiểm chứng `MCP-07` (`t0Eligible`), hợp đồng SSE `WriteChatbotRunEvent`, và end-to-end `TestRunAgent_DynamicMCP401EmitsSSEAndFallsBack` chạy thật qua `AgentService.RunAgent` (`agent.go:2689`).
- Lưu ý cho Story 6 (`ticket 6`) & Story 7 (`ticket 7`): hợp đồng SSE đã kiểm chứng end-to-end là `event: "mcp_auth_expired"` / `"mcp_auth_cleared"` với `data: {"error_code": "<ALLOWLIST_CODE>", "tool": "<tool_name>"}`; khi triển khai Docker Local `:3060` + `:18000` (Story 7), đảm bảo `ALLOW_ANY_HOST=true` (`AllowPrivateHosts=true`) và `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false` để gọi `http://` tới `local-ai-hub :18000`.
- Hậu tích hợp Wave 2A (`#28`/`#29`): cập nhật 2 chuỗi fallback dynamic `401` trong `internal/ext/mcp/fallback.go` (`EventAuthCleared` và `EventAuthExpired`) giữ nguyên tiền tố cấu trúc `[MCP_FALLBACK] tool=%q status=401 code=%q action=...` đồng thời bao gồm từ `"unavailable"` để bảo toàn 100% assertion hiện hữu tại `internal/agent/component/agent_mcp_dynamic_test.go:191-192` mà không làm mềm test cũ.

## Plan Change Log

## Review Triage Log

### 2026-12-30 — Review pass (pass 1, thorough)
- verdicts: 10 findings — high 0, medium 2, low 3, false 5, maybe-false 0
- findings:
  - `[medium]` `[patch]` `internal/mcp/client/auth_policy.go`: `extractAllowlistedErrorCode` chỉ đọc `WWW-Authenticate` khi `statusCode == 401`, khiến nhánh `case "insufficient_scope"` bị dead-code trên `HTTP 403` — đã mở rộng điều kiện cho `401 || 403` (riêng `invalid_token` chỉ map trên `401`) và thêm test `403 WWW-Authenticate insufficient_scope` tại `internal/mcp/client/auth_test.go`.
  - `[medium]` `[patch]` `verification-gap` (`internal/service/agent.go:2689`): chưa có test chạy end-to-end qua `AgentService.RunAgent` xác nhận `extmcp.WithAuthSignalEmitter(ctx2, emit)` đẩy `mcp_auth_expired`/`mcp_auth_cleared` lên kênh `events` — đã bổ sung `TestRunAgent_DynamicMCP401EmitsSSEAndFallsBack` (`TOKEN_EXPIRED` & `CREDENTIAL_REVOKED`) tại `internal/service/chat_pipeline_t0_auth_test.go` và xác minh PASS.
  - `[low]` `[patch]` `internal/ext/mcp/fallback.go`: `Retry-After: "0"` tạo văn bản `"retry after 0s"` — đã sửa điều kiện `retryAfter != "" && retryAfter != "0"` để fallback `"a few seconds"`.
  - `[low]` `[patch]` `internal/mcp/client/auth_policy.go`: JSON body có UTF-8 BOM (`\xEF\xBB\xBF`) làm `json.Unmarshal` thất bại — đã dùng `bytes.TrimPrefix` bỏ BOM trước khi parse.
  - `[low]` `[patch]` `internal/ext/mcp/fallback.go`: `io.EOF` / `io.ErrUnexpectedEOF` trực tiếp rơi vào `mcp_error` thay vì `network_error` — đã bổ sung kiểm tra `errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)` trả `"network_error"`.
  - `[false]` `[reject]` `checkMCPHTTPStatus` không drain hết body > 4096 bytes — phản chứng: cả `streamableSend` và `requestSSE` đều `defer resp.Body.Close()` ngay khi nhận lỗi, giới hạn 4096 bytes là chủ ý chống DoS memory exhaustion.
  - `[false]` `[reject]` `FetchTools` chưa có chặn cleartext `http://` giống `CallTool` — phản chứng: phạm vi Story 5 chỉ định `mcp_call.go:108-114`, và test upstream `TestFetchToolsStreamableHTTPJSON` chủ động gọi `FetchTools` qua `http://` với `Authorization` header không đặt `AllowPrivateHosts`.
  - `[false]` `[reject]` `HasRuntimeAuth` chỉ kiểm `RuntimeAuthFromContext` có thể bỏ sót `scopedAuthorizations` — phản chứng: `internal/mcp/client/auth_context.go` chỉ có duy nhất `WithRuntimeAuth` luôn điền `state.authorization`, không có constructor nào tạo `scopedAuthorizations` khi `authorization` rỗng.
  - `[false]` `[reject]` `checkMCPHTTPStatus` đọc `4096` bytes có thể làm rò chuỗi bí mật — phản chứng: chỉ trích trường JSON đối chiếu nghiêm ngặt `contract01AllowlistedErrorCodes` và không bao giờ đưa raw body vào `.Error()`.
  - `[false]` `[reject]` Deletion check `checkMCPHTTPStatus` bỏ nhúng raw body HTTP `429`/`5xx` vào `.Error()` — phản chứng: là hành vi chủ đích theo `INV-3` & `MCP-06`; toàn bộ 19 packages PASS không phụ thuộc raw body trong `.Error()`.

### 2026-12-30 — Review pass (follow-up pass 2, thorough)
- verdicts: 5 findings — high 0, medium 0, low 0, false 5, maybe-false 0
- findings:
  - `[false]` `[reject]` `checkMCPHTTPStatus` không drain hết body > 4096 bytes — carried: giữ nguyên phản chứng pass 1.
  - `[false]` `[reject]` `FetchTools` không chặn cleartext `http://` — carried: giữ nguyên phản chứng pass 1.
  - `[false]` `[reject]` `HasRuntimeAuth` với `scopedAuthorizations` — carried: giữ nguyên phản chứng pass 1.
  - `[false]` `[reject]` `checkMCPHTTPStatus` đọc `4096` bytes rò bí mật — carried: giữ nguyên phản chứng pass 1.
  - `[false]` `[reject]` Deletion check bỏ nhúng raw body `429`/`5xx` — carried: giữ nguyên phản chứng pass 1; toàn bộ 5 bản vá pass 1 sạch `0` hồi quy và `0` khoảng trống kiểm chứng mới.

## Design Notes

- **Allowlist `errorCode` chống rò dữ liệu (`auth_policy.go`):** Chỉ chấp nhận danh sách mã chuẩn `CONTRACT-01` sau khi chuẩn hóa `strings.ToUpper(strings.TrimSpace(...))`; bất kỳ trường JSON lạ hay thông điệp tự do nào từ upstream đều bị bỏ qua hoàn toàn. Với `WWW-Authenticate` trên `401`, tách tham số `error="..."` và `error_description="..."` không để nguyên chuỗi header lọt vào `.Error()` (chỉ xuất mã allowlist `TOKEN_EXPIRED` / `CREDENTIAL_REVOKED` / `ACCOUNT_DISABLED`). Với `Retry-After`, chỉ giữ số giây nguyên dương (vd `"5"`) hoặc quy đổi HTTP-date chuẩn sang số giây không âm.
- **Phân biệt hủy phiên người dùng và timeout MCP (`fallback.go`):** Khi `ctx != nil && errors.Is(ctx.Err(), context.Canceled)` (client hủy yêu cầu chủ động), `HandleCallError` trả `"", ctx.Err()` để dừng turn sạch; ngược lại, khi call timeout (`context.DeadlineExceeded`, kể cả từ `connectCtx` 10s của `CallTool` hay `net.Error` timeout), luôn kích hoạt Graceful Fallback trả `(fallbackText, nil)`.
- **Tối giản hook trên `agent.go` (`+2` dòng):** Tái sử dụng trực tiếp closure `emit(typ, data string)` đã tồn tại trong `buildRunFunc`:
```go
ctx2 = s.withAgentEnforcedDocScope(ctx2, root, dsl, userInput)
ctx2 = extmcp.WithAuthSignalEmitter(ctx2, emit)
```
  `WriteChatbotRunEvent` trong `bot_completion.go` tự unmarshal `ev.Data` thành JSON object và xuất `{"event":"mcp_auth_expired","data":{"error_code":"TOKEN_EXPIRED","tool":"..."},...}`.
- **Tên hàm T0 cache trên codebase:** Hàm tại `internal/service/chat_pipeline.go:5864-5874` có tên thực tế là `t0Eligible` (được gọi duy nhất tại dòng `821` trước cả `Get` lẫn gán `t0Key` cho `Set` tại dòng `491`). Chặn `mcpclient.HasRuntimeAuth(ctx)` ngay đầu `t0Eligible` đảm bảo `0` T0 cache hit và `0` T0 cache write.

## Verification

**Commands:**
- `docker buildx build --progress=plain --build-arg CACHE_BUST=$(Get-Date -Format yyyyMMddHHmmss) -f "D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.test-dev5" "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-5"` -- expected: `./build.sh --test ./internal/ext/mcp/... ./internal/mcp/client/... ./internal/agent/tool/... ./internal/service/...` PASS 100%, exit code `0`.
- `git diff --numstat -- internal/service/agent.go` -- expected: `<= 12` dòng thêm mới, 2 điểm móc S1 còn nguyên vẹn.

## Auto Run Result

- **Status:** built
- **Summary:** Đã xây dựng gói mở rộng cô lập `internal/ext/mcp/` (`signal.go`, `fallback.go`, `fallback_test.go`), chuẩn hóa phân loại lỗi `CONTRACT-01` không rò raw body trên `internal/mcp/client/`, mở cổng cleartext `http://` có điều kiện `AllowPrivateHosts && !RequireHTTPS`, gắn thin hooks vào `internal/agent/tool/mcp.go`, `internal/service/agent.go` (`+2/-0` dòng, bảo toàn 100% 2 điểm móc S1) và `internal/service/chat_pipeline.go` (`t0Eligible` bypass khi `HasRuntimeAuth`), cùng bộ unit + end-to-end tests phủ toàn bộ `MCP-01..MCP-04`, `MCP-06..MCP-08`.
- **Files changed:**
  - `internal/ext/mcp/signal.go` — Hằng số SSE `mcp_auth_expired` / `mcp_auth_cleared`, payload JSON chuẩn khớp Story 6, `WithAuthSignalEmitter`, `EmitAuthSignal`, `ClassifyAuth401Event` (Apache-2.0).
  - `internal/ext/mcp/fallback.go` — Graceful Fallback (`HandleCallError`, `HandleToolResult`) chuyển mọi lỗi MCP & static/dynamic `isError=true` thành tool-text đã redact + `nil` error, phát SSE cho dynamic `401` (Apache-2.0).
  - `internal/ext/mcp/fallback_test.go` — Unit tests phủ `MCP-01..MCP-04`, `MCP-06`, static vs dynamic `401`, `context.Canceled`, cắt UTF-8 `<= 8192` bytes, `0` rò bí mật (Apache-2.0).
  - `internal/mcp/client/auth_policy.go` — Mở rộng `UpstreamAuthError.ErrorCode`, thêm `UpstreamHTTPError`, `ParseUpstreamAuthError`, `ParseUpstreamHTTPError`, allowlist `CONTRACT-01`, `WWW-Authenticate` (`401`/`403`) + BOM-safe JSON parser và `Retry-After` sanitizer.
  - `internal/mcp/client/mcp_client.go` — `checkMCPHTTPStatus` đọc tối đa `4096` bytes chỉ trích allowlisted `errorCode` + `Retry-After`, không nhúng raw body vào `.Error()`.
  - `internal/mcp/client/mcp_call.go` — Cho phép gửi credential header qua `http://` chỉ khi `opts.AllowPrivateHosts && !opts.RequireHTTPS`.
  - `internal/mcp/client/auth_test.go` — Giữ nguyên `TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak`, bổ sung tests `MCP-03`, `MCP-04`, `MCP-06`, `MCP-08` (5 tổ hợp `http://`).
  - `internal/agent/tool/mcp.go` — Thin hook (`+3/-20`) ủy quyền xử lý lỗi và kết quả `CallTool` cho `extmcp.HandleCallError` / `extmcp.HandleToolResult`.
  - `internal/agent/tool/mcp_test.go` — Cập nhật `TestMCPToolAdapter_InvokableRunIsError` (static & dynamic `isError=true` redacted + `nil` error) và bổ sung `TestMCPToolAdapter_InvokableRunGracefulFallbackAndSSE`.
  - `internal/service/agent.go` — Thin hook (`+2/-0`) gắn `extmcp.WithAuthSignalEmitter(ctx2, emit)` ngay sau `withAgentEnforcedDocScope` trong `buildRunFunc`, giữ nguyên 100% 2 điểm móc S1.
  - `internal/service/chat_pipeline.go` — Chốt `if mcpclient.HasRuntimeAuth(ctx) { return false }` ở đầu `t0Eligible` (`+4/-0`).
  - `internal/service/chat_pipeline_t0_auth_test.go` — Unit & end-to-end tests phủ `MCP-07` (`t0Eligible`), `WriteChatbotRunEvent` SSE contract, và `TestRunAgent_DynamicMCP401EmitsSSEAndFallsBack` (`TOKEN_EXPIRED` & `CREDENTIAL_REVOKED`) (Apache-2.0).
  - `internal/service/agent_tool_history_test.go` — Cập nhật subtest HTTP `500` khớp `REQ-09` Graceful Fallback và bổ sung subtest `tool_hard_error` bảo toàn kiểm chứng không lưu memory khi tool trả hard error.
- **Review findings breakdown:**
  - Pass 1 (`blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`): 5 patched (`high: 0, medium: 2, low: 3`), 0 deferred, 5 rejected (`false` — ghi đủ phản chứng trong `## Review Triage Log`). Kích hoạt follow-up pass theo quy tắc `>= 2 medium patched`.
  - Follow-up Pass 2 (`blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`): 0 patched (`high: 0, medium: 0, low: 0`), 0 deferred, 5 carried rejected (`false`).
- **Follow-up review recommendation:** `false` (đã hoàn tất follow-up pass 2 và hội tụ với `0` patch mới; pass 1 patched: `high=0, medium=2, low=3`; pass 2 patched: `high=0, medium=0, low=0`).
- **Verification performed:**
  - `git diff --numstat -- internal/service/agent.go` -> `2 0 internal/service/agent.go` (`<= 12` dòng thêm mới, 2 điểm móc S1 nguyên vẹn).
  - Docker BuildKit CGO `ragflow-go-builder:wave6` (`Dockerfile.test-dev5`): `gofmt -l` trên toàn bộ tệp chạm trả `0` lỗi; `./build.sh --test ./internal/ext/mcp/... ./internal/mcp/client/... ./internal/agent/tool/... ./internal/service/...` PASS 100% toàn bộ 19 packages + `deepdoc/native` + `croptest` (`exit 0`); tái kiểm chứng bản vá `#29` với `./build.sh --test ./internal/ext/mcp/... ./internal/agent/component/... ./internal/agent/tool/...` PASS 100% (bao gồm `TestBuildAgentMCPTools_DynamicOmissionAndExecution`).
- **Residual risks:** Không có rủi ro mở trong phạm vi Story 5; Story 7 sẽ xác minh trực tiếp kết nối `http://` giữa `:3060` và `local-ai-hub :18000` với `ALLOW_ANY_HOST=true` và `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false`.
