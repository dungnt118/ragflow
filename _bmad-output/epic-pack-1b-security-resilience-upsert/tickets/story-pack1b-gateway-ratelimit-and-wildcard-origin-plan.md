---
title: '[PACK-1B · M2] Gateway Backend: Rate Limit 429 & Wildcard Origin *.qltn.vn đồng bộ Chatbot/Agentbot/CORS'
type: feature
ticket: 3
created: '2026-12-30'
status: built
baseline_revision: '92efb62517a9f76cc95c1518efb8850903140433'
route: full
route_source: pinned
risk: high
review: thorough
review_source: pinned
lenses_ran: [blind-hunter, edge-case-hunter, verification-gap, intent-alignment]
review_loop_iteration: 0
followup_review_recommended: false
context:
  - _bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - internal/entity/widget_auth.go
  - internal/entity/widget_auth_test.go
  - internal/router/router.go
  - internal/router/cors.go
  - internal/router/cors_test.go
  - internal/handler/bot.go
  - internal/service/bot.go
  - internal/service/chat.go
warnings: [oversized]
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-05, REQ-06, INV-2, INV-5, OKR-1, OKR-3

**Problem:** Các tuyến completion công cộng chưa có Rate Limiting `HTTP 429`, giới hạn `allowed_parent_origins` còn bị khóa cứng ở `20` entries không hỗ trợ wildcard `https://*.qltn.vn`, và `enforceWidgetOrigin` cùng `enforceBotScope` mới chỉ áp một phần trên Agentbot mà thiếu đồng bộ trên Chatbot, Agentbot logs/feedback và CORS.

**Approach:** Xây dựng leaf package `internal/ext/gateway` (Origin wildcard single-label tới `500` entries + Token-Bucket Rate Limit Kvrocks/in-memory) cùng `internal/service/bot_custom.go`, sau đó gắn thin hooks `<= 15` dòng vào `widget_auth.go`, `cors.go`, `router.go`, `bot.go`, và `chat.go` để áp đồng bộ trên toàn bộ bề mặt Chatbot, Agentbot, OpenAI completion và CORS.

## Boundaries & Constraints

**Always:**
- `INV-2` (`rfx1-thin-seam-boundary`): Cô lập logic mới trong `internal/ext/gateway/` và `internal/service/bot_custom.go`; mỗi tệp xương sống (`router.go`, `cors.go`, `bot.go`, `widget_auth.go`, `chat.go`) thêm mới `<= 15` dòng; `0` dòng sửa `internal/service/bot.go`; mọi file Go mới mang header bản quyền Apache-2.0.
- `INV-5` (`preserve-nine-custom-clusters`): Bảo toàn nguyên vẹn `MCPDynamicAuthMiddleware`, các route custom, hợp đồng JSON/HTTP hiện hữu và không làm mềm assertion test cũ.
- `internal/ext/gateway` là leaf package, KHÔNG import `internal/entity`, `internal/service`, `internal/handler`.

**Never:**
- Không sửa Frontend `web/` (thuộc Story `6`), `internal/router/custom_routes.go` (thuộc Story `2`), `internal/service/agent.go` (thuộc Story `1`), `internal/service/bot.go`, `internal/migration/v000*.go`, `tickets.toml`, `epic-*.md`, `_bmad/config.toml`.
- Không đọc trực tiếp header `X-Forwarded-For` / `X-Real-IP` cho rate-limit key; không chấp nhận wildcard trần `https://*`, TLD đơn `https://*.com`, multi-label `a.b.qltn.vn`, apex khi không khai báo riêng, hay IP wildcard.
- Không thêm mã Python; không chạy `tickets.py mark`/`note` hay deploy Docker dùng chung (`:3060`/`:18000`).

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| REQ-06 | GW-01 Wildcard positive & case-insensitive | Pattern `https://*.qltn.vn`; candidate `https://toa-nha-25.qltn.vn`, `HTTPS://TOA-NHA-25.QLTN.VN`, Referer `https://toa-nha-25.qltn.vn/embed` | `NormalizeOriginPattern` trả `https://*.qltn.vn`; `MatchOrigin` & `IsOriginAllowed` ALLOW | Không có lỗi |
| REQ-06 | GW-01 Wildcard negative & pattern rejection | Scheme `http://`, apex `https://qltn.vn`, multi-label `https://a.b.qltn.vn`, `https://evil-qltn.vn`, `https://qltn.vn.evil.com`, lệch port `:8443`, literal `Origin: https://*.qltn.vn`, patterns `https://*`, `https://*.com`, `https://*.*.qltn.vn`, `https://foo*.qltn.vn`, `https://*.168.1.1`, path/query/userinfo | Reject pattern khi validate (`ErrInvalidWidgetAuthConfig`); reject candidate khi match (`false` / HTTP `403`) | Trả `ErrInvalidWidgetAuthConfig` hoặc HTTP `403` `CodePermissionError` |
| REQ-06 | GW-02 Cap 500 vs 501 & mix `*` | 500 origins hợp lệ vs 501 origins; `["*", "https://a.qltn.vn"]`; `strict_origin_check=true` với `[]`/`["*"]` | 500 PASS; 501, trộn `*`, strict rỗng bị REJECT | `ErrInvalidWidgetAuthConfig` |
| REQ-06 | GW-04 Parity Chatbot/Agentbot & CORS | 7 endpoints (`ChatbotInfo`, `ChatbotCompletion`, `ChatbotFeedback`, `AgentbotInputs`, `AgentbotCompletion`, `AgentbotFeedback`, `GetAgentbotLogs`) + `OPTIONS` CORS với `RAGFLOW_CORS_ALLOWED_ORIGINS=https://*.qltn.vn`; `ChatbotCompletion` với token `agent_id` lệch | Origin hợp lệ ALLOW; `https://evil.com` -> HTTP `403`; token lệch trên `ChatbotCompletion`/`ChatbotInfo` -> `401` + `X-RAGFlow-Error-Scope: public_bot_scope`; CORS `OPTIONS` echo origin khớp + `Vary: Origin`, sai -> `403` | HTTP `403` trước LLM; `?release=true` không có bản release fallback về draft (chống fail-open) |
| REQ-05 | GW-05 Public completion burst 429 | Burst vượt `RAGFLOW_PUBLIC_RATE_LIMIT_BURST` trên `/chatbots/:id/completions`, `/agentbots/:id/completions`, `/openai/:id/chat/completions` | Abort trước handler, trả HTTP `429`, `Retry-After` >= 1, `X-RateLimit-Limit`, `X-RateLimit-Remaining: 0`, JSON `{code: 107, message}` | HTTP `429` JSON envelope |
| REQ-05 | GW-06 Anti X-Forwarded-For spoofing | Client không tin cậy (`RemoteAddr=203.0.113.5:1234`, `TrustedProxies` loopback) xoay `X-Forwarded-For: 10.0.0.1..99` | Bucket khóa theo `c.ClientIP()` thực (`203.0.113.5`), vượt burst trả `429` | Không thể bypass rate limit |
| REQ-05 | GW-07 Kvrocks miniredis & nil/down fallback | Evaluator `miniredis` bình thường; `miniredis` đóng kết nối (lỗi transport); `kvrocks.Get() == nil` | `miniredis` chặn chính xác theo token bucket; khi lỗi/nil tự fallback sang bounded in-memory limiter (tự dọn entry cũ, `0` panic, `0` HTTP `500`) | Warn log không lộ token, tiếp tục enforcing bằng in-memory |

</intent-contract>

## Code Map

- `internal/ext/gateway/origin.go` (tạo mới) -- Leaf validator/matcher chuẩn single-label wildcard DNS (`MaxAllowedParentOrigins = 500`, `NormalizeOriginPattern`, `ExtractNormalizedOrigin`, `MatchOrigin`, `MatchOriginList`).
- `internal/ext/gateway/ratelimit.go` (tạo mới) -- Middleware `PublicCompletionRateLimitMiddleware(scope)` dùng `kvrocks.Client.EvalTokenBucketStrict` (timeout `500ms`) + bounded thread-safe in-memory token bucket fallback; đọc env `RAGFLOW_PUBLIC_RATE_LIMIT_{ENABLED,RPM,BURST}` (mặc định `true`, `60`, `20`).
- `internal/entity/widget_auth.go:29,110,183-253` -- Nâng `MaxWidgetAllowedParentOrigins = gateway.MaxAllowedParentOrigins`, delegate `NormalizeOriginPattern` và `ExtractNormalizedOrigin`/`MatchOriginList`, xóa helper URL trùng lặp.
- `internal/router/cors.go:33-125` -- Delegate `resolveCORSPolicy` & `CORSMiddleware` sang `gateway.NormalizeOriginPattern` và `gateway.MatchOriginList` (giữ trim `/` cuối cho env, thêm `Retry-After` vào `corsExposeHeaders`).
- `internal/router/router.go:205,209,329` -- Gắn `gateway.PublicCompletionRateLimitMiddleware` lên 3 tuyến completion công cộng (giữ nguyên `MCPDynamicAuthMiddleware` trên `/agentbots/:agent_id/completions`).
- `internal/service/bot_custom.go` (tạo mới) -- Đặt `BotService.ChatbotWidgetAuthConfig`, `BotService.BotWidgetAuthConfig` (tránh sửa `internal/service/bot.go`) và `validatePromptConfigWidgetAuth` cho `chat.go`.
- `internal/service/chat.go:1107-1151` -- Hook `validatePromptConfigWidgetAuth(promptConfig)` trong `validatePromptConfigParameters` để validate & normalize `prompt_config["widget_auth_config"]` trên Create/Update/Patch.
- `internal/handler/bot.go:71-97,269-340,375-485` -- Hook `enforceBotGate` (`enforceBotScope` + `enforceWidgetOrigin`) vào `ChatbotInfo`, `ChatbotCompletion`, `ChatbotFeedback`, `GetAgentbotLogs`, `AgentbotFeedback` (`<= 15` dòng thêm).

## Tasks & Acceptance

**Execution:**
- [x] `internal/ext/gateway/origin.go` -- Tạo leaf package chuẩn hóa và khớp wildcard single-label origin (tối đa `500`, cấm IP wildcard/apex/multi-label/TLD đơn/literal `*` ở candidate) -- Phục vụ đồng nhất cho `entity`, `router/cors`, `handler/bot` (REQ-06, INV-2).
- [x] `internal/ext/gateway/ratelimit.go` -- Tạo `PublicCompletionRateLimitMiddleware(scope)` dùng `EvalTokenBucketStrict` (`500ms`) + bounded in-memory fallback + `HTTP 429` headers & JSON envelope -- Bảo vệ 3 tuyến completion công cộng (REQ-05, INV-2).
- [x] `internal/entity/widget_auth.go` -- Nâng cap lên `gateway.MaxAllowedParentOrigins` (`500`) và delegate validate/match sang `internal/ext/gateway`, xóa helper trùng lặp (`<= 15` dòng thêm) -- Hội tụ 1 nguồn chân lý origin (REQ-06, INV-2).
- [x] `internal/router/cors.go` -- Delegate parse/match `RAGFLOW_CORS_ALLOWED_ORIGINS` sang `internal/ext/gateway` và expose `Retry-After` (`<= 15` dòng thêm) -- Hỗ trợ wildcard trên CORS preflight/request (REQ-06, INV-2).
- [x] `internal/router/router.go` -- Gắn `gateway.PublicCompletionRateLimitMiddleware` cho 3 tuyến `/chatbots/:dialog_id/completions`, `/agentbots/:agent_id/completions`, `/openai/:chat_id/chat/completions` (`4` dòng thêm) -- Thực thi rate limit trước LLM handler (REQ-05, INV-2, INV-5).
- [x] `internal/service/bot_custom.go` & `internal/service/chat.go` -- Thêm `ChatbotWidgetAuthConfig`, `BotWidgetAuthConfig` (agent `?release=true` fallback draft tránh bypass), `validatePromptConfigWidgetAuth`; gọi hook từ `validatePromptConfigParameters` (`<= 15` dòng thêm ở `chat.go`, `0` dòng ở `bot.go`) -- Đồng bộ lưu & đọc `widget_auth_config` cho Chatbot và Agentbot (REQ-06, INV-2).
- [x] `internal/handler/bot.go` -- Thêm `enforceBotGate` áp `enforceBotScope` + `enforceWidgetOrigin` đồng bộ cho `ChatbotInfo`, `ChatbotCompletion`, `ChatbotFeedback`, `GetAgentbotLogs`, `AgentbotFeedback` (`<= 15` dòng thêm) -- Đạt parity kiểm soát origin & scope trên cả 7 bot endpoints (REQ-06, INV-2, INV-5).
- [x] `internal/ext/gateway/origin_test.go`, `internal/ext/gateway/ratelimit_test.go`, `internal/entity/widget_auth_test.go`, `internal/router/cors_test.go`, `internal/handler/bot_origin_test.go` -- Viết bộ unit & integration tests phủ trọn `GW-01`, `GW-02`, `GW-04`, `GW-05`, `GW-06`, `GW-07`, cả real `BotService` + SQLite và `miniredis` -- Chứng minh hành vi bề mặt HTTP và không hồi quy (REQ-05, REQ-06, OKR-1, OKR-3).

**Acceptance Criteria:**
- REQ-05: WHEN burst công cộng vượt giới hạn trên 3 tuyến completion (`/chatbots/:dialog_id/completions`, `/agentbots/:agent_id/completions`, `/openai/:chat_id/chat/completions`), hệ thống phải chặn trước handler và trả HTTP `429` kèm `Retry-After` > 0, `X-RateLimit-Limit`, `X-RateLimit-Remaining: 0`, kể cả khi Kvrocks down/nil hoặc caller giả mạo `X-Forwarded-For`.
- REQ-06: WHEN cấu hình `allowed_parent_origins` hoặc `RAGFLOW_CORS_ALLOWED_ORIGINS` chứa pattern `https://*.qltn.vn` (tối đa `500` entries), hệ thống phải cho phép đúng single-label HTTPS subdomain khớp port và từ chối HTTP `403` mọi biến thể sai trên đủ 7 tuyến Chatbot/Agentbot và CORS.
- INV-2 & OKR-3: WHEN kiểm tra `git diff --numstat`, mỗi tệp lõi (`router.go`, `cors.go`, `bot.go`, `widget_auth.go`, `chat.go`) có số dòng thêm mới `<= 15`, `internal/service/bot.go` có `0` thay đổi, không có import cycle và toàn bộ unit test 5 package PASS 100%.

## Implementation Notes

- Hoàn tất triển khai leaf package `internal/ext/gateway` (`origin.go`, `ratelimit.go`, không import `entity`/`service`/`handler`) và `internal/service/bot_custom.go` (`0` dòng sửa `internal/service/bot.go`).
- Đạt giới hạn `<= 15` dòng thêm mới trên toàn bộ tệp xương sống: `internal/entity/widget_auth.go` (`+7/-57`), `internal/router/cors.go` (`+12/-6`), `internal/router/router.go` (`+4/-3`), `internal/handler/bot.go` (`+14/-3`), `internal/service/chat.go` (`+4/-1`).
- Phát hiện và vá ngay trong quá trình test đầu tiên: `NormalizeOriginPattern` & `ExtractNormalizedOrigin` kiểm tra control chars (`\r\n`, `< 0x20`, `0x7f`) trên chuỗi gốc trước `strings.TrimSpace` để chặn CRLF injection.
- **Ghi chú chuyển giao cho Story 6 (`web/src/ext/origin-matcher.ts`, `embed-dialog/index.tsx`):** Chuẩn wildcard single-label đã khóa tại `internal/ext/gateway/origin.go` gồm: (1) trần `MaxAllowedParentOrigins = 500`, cấm trộn `*` với origin khác; (2) wildcard hợp lệ duy nhất dạng `http(s)://*.domain.tld[:port]` với base domain >= 2 DNS labels, TLD không thuần số (cấm `https://*`, `https://*.com`, `*.*.qltn.vn`, `foo*.qltn.vn`, `*.168.1.1`, path/query/fragment/userinfo/control chars); (3) subdomain khớp case-insensitive một nhãn DNS duy nhất `^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$` (cấm apex `https://qltn.vn` khi không khai báo riêng, cấm multi-label `a.b.qltn.vn`, cấm lệch scheme/port, cấm literal `https://*.qltn.vn` ở Origin).

## Plan Change Log

## Review Triage Log

### 2026-12-30 — Review pass 1 (thorough: blind-hunter, edge-case-hunter, verification-gap, intent-alignment)
- verdicts: 12 findings — high 0, medium 3, low 2, false 7, maybe-false 0
- findings:
  - `[medium]` `[patch]` `internal/router/cors.go:108` + `internal/ext/gateway/origin.go` — `CORSMiddleware` dùng `MatchOriginList` (cho phép path/query như Referer) khiến `Origin: https://toa-nha-25.qltn.vn/evil` khớp và bị echo vào `Access-Control-Allow-Origin`. Đã vá bằng `MatchStrictOriginList` chặn path/query/fragment/wildcard cho HTTP Origin và bổ sung test tại `origin_test.go`, `cors_test.go`.
  - `[medium]` `[patch]` `internal/router/cors.go:60-68` — Khi `RAGFLOW_CORS_ALLOWED_ORIGINS` chỉ gồm pattern không hợp lệ (`https://*.com, https://*`), `len(allowed) == 0` chuyển về `disabled: true` khiến `OPTIONS` bỏ qua `403` và `Vary: Origin`. Đã vá bằng cờ `hasEntries` giữ fail-closed `403` + `Vary: Origin` và bổ sung assertion trong `cors_test.go`.
  - `[medium]` `[patch]` `internal/router/cors_test.go:291-318` — `TestRouterSetup_PublicCompletionRateLimitWired_GW05` chỉ kiểm tra route tồn tại mà không khẳng định `PublicCompletionRateLimitMiddleware` có trong handler chain. Đã vá bằng observer đọc `c.HandlerNames()` kiểm chứng cả 3 tuyến completion và bảo toàn `MCPDynamicAuthMiddleware`.
  - `[low]` `[patch]` `internal/ext/gateway/ratelimit.go:255-262` — Khi map in-memory đạt `maxEntries`, mọi request cho key đã tồn tại đều quét O(N) `sweepIdleLocked`. Đã vá chỉ quét theo chu kỳ `memorySweepInterval` hoặc khi chèn key mới lúc chạm trần.
  - `[low]` `[patch]` `internal/ext/gateway/ratelimit.go:155-169` — Request đã bị client hủy context vẫn ghi cảnh báo lỗi Kvrocks và tiêu tốn token in-memory fallback. Đã vá kiểm tra `c.Request.Context().Err() != nil` để `c.Abort()` sớm và thêm test tương ứng trong `ratelimit_test.go`.
  - `[false]` `[reject]` `internal/handler/bot.go:394,444` (`enforceBotGate` trước fallback `permission.WithIdentity` ở `ChatbotFeedback`/`AgentbotFeedback`) — Đã kiểm chứng `internal/handler/auth.go:109,123,139,213-218`: cả 3 nhánh của `BetaAuthMiddleware` đều gọi `setAuthIdentity` nạp `permission.WithIdentity` vào `c.Request.Context()` trước khi vào handler.
  - `[false]` `[reject]` `internal/ext/gateway/origin.go:199` (port mặc định `:443`/`:80`) — Trình duyệt chuẩn RFC 6454 bỏ port mặc định trên `Origin` và logic gốc `widget_auth.go` so khớp port tường minh không tự lược `:443`/`:80`.
  - `[false]` `[reject]` `internal/handler/bot.go:79` (rò rỉ tồn tại dialog cho tenant lạ ở `ChatbotInfo`) — `ChatbotWidgetAuthConfig` chạy `permission.CheckResource` trước và trả `nil` khi không có quyền, để `ChatbotInfo` trả `NotFound` ẩn danh (đã kiểm chứng SQLite).
  - `[false]` `[reject]` `internal/service/chat.go:292` (`Create` không gán lại `req["prompt_config"]`) — `mapFromValue` (`chat.go:699-709`) trả trực tiếp reference map gốc nên cập nhật `promptConfig["widget_auth_config"]` có hiệu lực in-place.
  - `[false]` `[reject]` `internal/ext/gateway/origin.go:265` (DNS label đơn ký tự / dấu gạch nối) — `isValidDNSLabel` cho phép `[a-z0-9]` 1 ký tự và cấm `-` đầu/cuối đúng chuẩn RFC 1035/1123 và Story 3.
  - `[false]` `[reject]` `internal/ext/gateway/ratelimit.go:177` (giá trị header `X-RateLimit-Limit`) — Đặt theo `cfg.RPM` (`60` mặc định) đúng đặc tả Story 3.
  - `[false]` `[reject]` `internal/handler/bot.go:217-225` (`AgentbotCompletion` lỗi khi `release=true`) — Nhánh hiện hữu đã giữ nguyên chặn `enforceWidgetOrigin` và trả lỗi khi thiếu bản release.

### 2026-12-30 — Follow-up review pass 2 (converged)
- verdicts: 0 new findings — high 0, medium 0, low 0, false 0, maybe-false 0 (7 findings `false` từ pass 1 được giữ nguyên `carried`).
- findings:
  - Không phát hiện khiếm khuyết mới sau 5 bản vá của Pass 1; toàn bộ test 5 package + native tests PASS 100% và mọi spine file giữ `<= 15` dòng thêm mới. Khuyến nghị follow-up hội tụ về `false`.

### 2026-12-30 — External reviewer round 1 fix (#10)
- verdicts: 1 finding — high 0, medium 1, low 0, false 0, maybe-false 0
- findings:
  - `[medium]` `[patch]` `internal/service/chat.go:1319` — `mergeJSONMap` deep-merge `widget_auth_config` khi `PATCH /api/v1/chats/:chat_id` làm dính lại `tool_narration_prompt` / `stream_tool_narration` cũ trong DB khi người dùng xóa hoặc reset về mặc định. Đã loại trừ `"widget_auth_config"` cùng `"agentic_rag"` khỏi deep-merge tại `chat.go:1319` (tổng diff `chat.go` = `+4/-1 <= 15`) và bổ sung assertion đọc trực tiếp bản ghi SQLite `dialog.PromptConfig["widget_auth_config"]` trong `internal/handler/bot_origin_test.go` (xác nhận xóa `tool_narration_prompt`, reset `stream_tool_narration`, và bảo toàn `widget_auth_config` khi patch field khác).

## Design Notes

- **Tách riêng `internal/service/bot_custom.go` và giữ `bot.go` `<= 15` dòng:** Thay vì thêm hai nhánh type assertion dài trong `internal/handler/bot.go`, `BotService` phơi bày cả `ChatbotWidgetAuthConfig(ctx, dialogID)` lẫn dispatcher `BotWidgetAuthConfig(ctx, id, isAgent, rawRelease)` trong `internal/service/bot_custom.go`; `bot.go` chỉ thêm 1 helper 4 dòng `enforceBotGate` dùng short-circuit `enforceBotScope(c, id) && (...)`.
- **Chống bypass `?release=true` trên `logs`/`feedback`:** Khi `isAgent=true` và `release=true` nhưng chưa có bản release, `BotWidgetAuthConfig` fallback về draft canvas thay vì trả `nil` (fail-open). Khi caller không có quyền đọc resource, `ChatbotWidgetAuthConfig`/`loadCanvas` trả `nil` để handler trả `NotFound` ẩn danh như cũ.
- **Tránh lỗi Go typed-nil và test pollution cho Rate Limit:** `PublicCompletionRateLimitMiddleware` khởi tạo bounded in-memory limiter riêng theo mỗi middleware instance (tối đa `10_000` bucket, dọn entry idle `> 10m` và evict 10% cũ nhất khi chạm trần) và kiểm tra `rdb := kvrocks.Get(); if rdb != nil` trước khi gán interface `tokenBucketEvaluator`.
- **Chú ý cho Story 6 (FE):** Quy tắc single-label DNS subdomain (`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`, cấm apex/multi-label/TLD đơn/IP wildcard/literal `*`, tối đa `500` entries, không cho trộn `*`) trong `internal/ext/gateway/origin.go` là hợp đồng chuẩn mà `web/src/ext/origin-matcher.ts` ở Story 6 cần khớp 1:1.

## Verification

**Commands:**
- `docker buildx build --progress=plain --build-arg CACHE_BUST=$(Get-Date -Format yyyyMMddHHmmss) -f "D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.test-dev3" "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-3"` -- expected: `./build.sh --test ./internal/ext/gateway/... ./internal/entity/... ./internal/router/... ./internal/handler/... ./internal/service/...` PASS 100% (0 FAIL).
- `git diff --numstat` -- expected: mỗi file `router.go`, `cors.go`, `bot.go`, `widget_auth.go`, `chat.go` có dòng thêm `<= 15`, `bot.go` (`service`) không xuất hiện.

## Auto Run Result

Status: built

- **Summary:** Hoàn tất triển khai Rate Limiting công cộng (`HTTP 429` + `Retry-After`, Kvrocks `EvalTokenBucketStrict` 500ms + bounded in-memory fallback, chống giả mạo `X-Forwarded-For`) và Wildcard Origin single-label `https://*.qltn.vn` (tối đa `500` entries) đồng bộ toàn bộ 7 tuyến Chatbot/Agentbot, validation `prompt_config["widget_auth_config"]` và CORS.
- **Files changed:**
  - `internal/ext/gateway/origin.go` — Leaf validator/matcher chuẩn single-label DNS wildcard (cap `500`, `NormalizeOriginPattern`, `ExtractNormalizedOrigin`, `MatchOrigin`, `MatchOriginList`, `MatchStrictOriginList`).
  - `internal/ext/gateway/ratelimit.go` — Middleware `PublicCompletionRateLimitMiddleware(scope)` với Kvrocks `EvalTokenBucketStrict` (500ms) + bounded thread-safe in-memory fallback + `HTTP 429`/`Retry-After`/`X-RateLimit-*`.
  - `internal/entity/widget_auth.go` — Nâng `MaxWidgetAllowedParentOrigins` lên `500` và delegate parse/match sang `internal/ext/gateway` (`+7/-57`).
  - `internal/router/cors.go` — Hỗ trợ wildcard single-label cho `RAGFLOW_CORS_ALLOWED_ORIGINS` (strict Origin header, fail-closed `403` + `Vary: Origin`, expose `Retry-After`) (`+12/-6`).
  - `internal/router/router.go` — Gắn `PublicCompletionRateLimitMiddleware` lên 3 tuyến completion công cộng (`+4/-3`).
  - `internal/service/bot_custom.go` — Thêm `BotService.ChatbotWidgetAuthConfig`, `BotService.BotWidgetAuthConfig` (fallback draft chống bypass `?release=true`) và `validatePromptConfigWidgetAuth` (`0` dòng sửa `internal/service/bot.go`).
  - `internal/service/chat.go` — Hook `validatePromptConfigWidgetAuth(promptConfig)` trong `validatePromptConfigParameters` và loại trừ `"widget_auth_config"` khỏi deep-merge trong `mergeJSONMap` (`+4/-1`).
  - `internal/handler/bot.go` — Thêm `enforceBotGate` áp đồng bộ `enforceBotScope` + `enforceWidgetOrigin` cho `ChatbotInfo`, `ChatbotCompletion`, `ChatbotFeedback`, `GetAgentbotLogs`, `AgentbotFeedback` (`+14/-3`).
  - `internal/ext/gateway/origin_test.go`, `internal/ext/gateway/ratelimit_test.go`, `internal/entity/widget_auth_test.go`, `internal/router/cors_test.go`, `internal/handler/bot_origin_test.go` — Bộ test đầy đủ phủ `GW-01`, `GW-02`, `GW-04`, `GW-05`, `GW-06`, `GW-07`, `miniredis` và SQLite `BotService`/`ChatService`.
- **Review findings breakdown:** Pass 1 (4 lenses: `blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`): 5 patched (`medium: 3`, `low: 2`), 0 deferred, 7 rejected (`false`, kèm bằng chứng đối soát mã nguồn). Pass 2 (follow-up): 0 phát hiện mới. External reviewer round 1 (#10): 1 patched (`medium: 1` tại `internal/service/chat.go:1319` + SQLite direct DB assertion trong `bot_origin_test.go`).
- **Follow-up review recommendation:** `false` (đã hoàn tất follow-up pass và xử lý trọn vẹn 1/1 phản hồi vòng 1 từ `@reviewer`).
- **Verification performed:**
  - `docker buildx build --progress=plain -f D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.test-dev3 D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-3` (`./build.sh --test ./internal/ext/gateway/... ./internal/entity/... ./internal/router/... ./internal/handler/... ./internal/service/...`): **PASS 100%** (toàn bộ 20 packages + 2 native packages `ok`, exit code `0`).
  - `git diff --numstat`: mọi tệp xương sống `<= 15` dòng thêm mới (`widget_auth.go`: 7, `cors.go`: 12, `router.go`: 4, `bot.go`: 14, `chat.go`: 4); `0` thay đổi trên `internal/service/bot.go`, `custom_routes.go`, `agent.go`, `web/`.
- **Residual risks:** Kiểm thử live trên cụm Docker Desktop dùng chung (`:3060`/`:18000`) và đồng bộ Frontend (`web/src/ext/origin-matcher.ts`, `embed-dialog/index.tsx`) nằm ngoài phạm vi Story 3 và được thực hiện lần lượt tại Story 6 và Story 7 (`LIVE GATE M2`).
