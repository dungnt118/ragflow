---
id: 3
type: story
title: "[PACK-1B · M2] Gateway Backend: Rate Limit 429 & Wildcard Origin *.qltn.vn đồng bộ Chatbot/Agentbot/CORS"
parent: epic-pack-1b-security-resilience-upsert
covers: [REQ-05, REQ-06]
okrs: [OKR-1, OKR-3]
invariants: [INV-2, INV-5]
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
after: []
refined: true
hitl: false
risk: high
---

# [PACK-1B · M2] Gateway Backend: Rate Limit 429 & Wildcard Origin *.qltn.vn đồng bộ Chatbot/Agentbot/CORS

## Description

Tạo leaf package `internal/ext/gateway/` (KHÔNG import `internal/entity`, `internal/service`, `internal/handler` để tránh import cycle) cùng helper `internal/service/bot_custom.go` và thin hooks `<= 15` dòng tại các tệp lõi:

1. **Wildcard Origin (`internal/ext/gateway/origin.go`):**
   - Nâng trần `MaxAllowedParentOrigins` từ `20` lên `500`.
   - Hỗ trợ pattern `http(s)://*.domain.tld[:port]` theo chuẩn **single-label DNS subdomain** (`^[a-z0-9-]+$`, không phân biệt hoa thường): khớp `https://toa-nha-25.qltn.vn`; từ chối `http://toa-nha-25.qltn.vn`, apex `https://qltn.vn` (nếu không liệt kê riêng), multi-label `https://a.b.qltn.vn`, `https://evil-qltn.vn`, `https://qltn.vn.evil.com`, lệch port, wildcard trần `https://*`, TLD đơn `https://*.com`, `*.*.qltn.vn`, `foo*.qltn.vn`, IP wildcard, path/query/userinfo.
   - Delegate từ `internal/entity/widget_auth.go` và `internal/router/cors.go` (`RAGFLOW_CORS_ALLOWED_ORIGINS`).
   - Áp `enforceWidgetOrigin` đồng bộ cho **cả Chatbot lẫn Agentbot**: `ChatbotInfo`, `ChatbotCompletion` (bổ sung cả `enforceBotScope`), `ChatbotFeedback`, `AgentbotInputs`, `AgentbotCompletion`, `AgentbotFeedback`, `GetAgentbotLogs` (dùng `ChatbotWidgetAuthConfig` đặt trong `internal/service/bot_custom.go`).
   - Validate `prompt_config["widget_auth_config"]` trong `internal/service/chat.go` (`validatePromptConfigParameters`).
2. **Rate Limiting Công Cộng (`internal/ext/gateway/ratelimit.go`):**
   - Gắn `gateway.PublicCompletionRateLimitMiddleware(scope)` trực tiếp trên 3 tuyến tại `internal/router/router.go:205, 209, 329`: `/api/v1/chatbots/:dialog_id/completions`, `/api/v1/agentbots/:agent_id/completions`, `/api/v1/openai/:chat_id/chat/completions` (chỉ ~4 dòng thêm trong `router.go`).
   - Dùng `kvrocks.Get().EvalTokenBucketStrict` (timeout 500ms) và tự fallback sang bounded thread-safe in-memory token bucket (tự dọn bucket cũ) khi Kvrocks nil hoặc lỗi.
   - Mặc định `RAGFLOW_PUBLIC_RATE_LIMIT_ENABLED=true`, `RAGFLOW_PUBLIC_RATE_LIMIT_RPM=60`, `RAGFLOW_PUBLIC_RATE_LIMIT_BURST=20`. Khóa bucket theo `route_group + resource_id + c.ClientIP()` (tin `TrustedProxies`, chống giả mạo `X-Forwarded-For`).
   - Khi vượt ngưỡng: trả `HTTP 429` + header `Retry-After` (số nguyên dương giây) + `X-RateLimit-Limit` + `X-RateLimit-Remaining: 0` + JSON error envelope.

## Requirements

- **REQ-05 (OKR-1) — public-completion-rate-limit:** WHEN public requests to chatbot, agentbot, or OpenAI completion routes exceed configured token-bucket limits, the gateway shall return HTTP `429` with `Retry-After`.
- **REQ-06 (OKR-1) — wildcard-origin-and-chatbot-parity:** The gateway shall permit up to `500` origins with single-label `https://*.qltn.vn` wildcards and enforce origin checks across Chatbot, Agentbot, and CORS.

## Invariants & Boundaries

- Binding invariants: `INV-2` (`rfx1-thin-seam-boundary`), `INV-5` (`preserve-nine-custom-clusters`).
- Must not change: Không tạo import cycle (`internal/ext/gateway` không import `internal/entity`/`internal/service`/`internal/handler`); giữ mỗi file xương sống (`router.go`, `cors.go`, `bot.go`, `widget_auth.go`, `chat.go`) thay đổi `<= 15` dòng; không sửa Frontend (`web/` được làm ở Story 6).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| GW-01 | Ma trận `https://*.qltn.vn` dương/âm (`toa-nha-25.qltn.vn`, `TOA-NHA-25.QLTN.VN`, `http://...`, `qltn.vn`, `a.b.qltn.vn`, `evil-qltn.vn`, `qltn.vn.evil.com`, `:8443`, `https://*.com`, `https://*`) | Chỉ single-label HTTPS đúng port được ALLOW; toàn bộ biến thể giả mạo/apex/multi-label/TLD đơn bị REJECT (`403` / validate error) | `internal/ext/gateway/origin_test.go`, `internal/entity/widget_auth_test.go` |
| GW-02 | Danh sách `500` origins vs `501` origins | `500` PASS, `501` REJECT; validate từ chối trộn `*` với origin cụ thể | `widget_auth_test.go` |
| GW-04 | Gọi Chatbot (`info`, `completions`, `feedback`) & Agentbot (`inputs`, `completions`, `logs`, `feedback`) với origin hợp lệ / `https://evil.com`; `CORS` preflight `OPTIONS` với `https://*.qltn.vn` | Đồng bộ `403` cho origin sai trên cả Chatbot, Agentbot và CORS; `ChatbotCompletion` áp `enforceBotScope` | `internal/handler/bot_origin_test.go`, `internal/router/cors_test.go` |
| GW-05 | Bắn burst vượt ngưỡng trên cả 3 tuyến `/chatbots/:id/completions`, `/agentbots/:id/completions`, `/openai/:id/chat/completions` | Trả `HTTP 429` + `Retry-After` dương + `X-RateLimit-Remaining: 0`, abort trước LLM handler | `internal/ext/gateway/ratelimit_test.go` |
| GW-06 | Xoay vòng `X-Forwarded-For: 10.0.0.1..99` từ cùng một IP thực không tin cậy | Không bypass được Rate Limit (dùng `c.ClientIP()` qua `TrustedProxies`) | `ratelimit_test.go` |
| GW-07 | Mô phỏng `miniredis` bình thường và trường hợp Kvrocks nil/down | Hoạt động chính xác trên `miniredis`, fallback bounded in-memory không panic / không `500` khi Kvrocks lỗi | `ratelimit_test.go` |

Verify: `./build.sh --test ./internal/ext/gateway/... ./internal/entity/... ./internal/router/... ./internal/handler/... ./internal/service/...` PASS 100%, mỗi spine hook `<= 15` dòng.

## References

- parent — `_bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md`, Requirements REQ-05..06
- spec — `_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md`, Section 2 (PACK-1B item 4)

## Notes

- Tạo mới: `internal/ext/gateway/origin.go`, `internal/ext/gateway/ratelimit.go`, `internal/ext/gateway/origin_test.go`, `internal/ext/gateway/ratelimit_test.go`, `internal/service/bot_custom.go`, `internal/handler/bot_origin_test.go`.
- Giữ `0` dòng sửa trên `internal/service/bot.go` bằng cách đặt `ChatbotWidgetAuthConfig` trong `internal/service/bot_custom.go`.
