---
title: '[PACK-1B · M2] Frontend Auth Bridge reactive (1 replay/turn), Wildcard Origin & AI-RETRO-02'
type: feature
ticket: 6
created: '2026-12-30'
status: built
baseline_revision: '2f8c1a3f46366a42b7230956b7ab882a45d1a08c'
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
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md
  - web/src/ext/index.ts
  - web/src/ext/__tests__/ext-seam-boundary.test.ts
  - web/src/hooks/use-dynamic-mcp-auth-bridge.ts
  - web/src/hooks/__tests__/use-dynamic-mcp-auth-bridge.test.ts
  - web/src/hooks/use-send-message.ts
  - web/src/pages/agent/chat/use-send-agent-message.ts
  - web/src/pages/agent/hooks/use-send-shared-message.ts
  - web/src/components/embed-dialog/index.tsx
  - web/vite.config.ts
warnings: [oversized]
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-11, REQ-12, INV-2, INV-3, INV-5, OKR-1, OKR-3

**Problem:** Frontend Auth Bridge hiện chưa lắng nghe sự kiện SSE `mcp_auth_expired` / `mcp_auth_cleared` để làm mới token phản ứng tối đa 1 lần/lượt, `isAllowedParentOrigin` và `embed-dialog` còn khóa cứng trần `20` origin mà không hỗ trợ wildcard `https://*.qltn.vn` đồng bộ với Backend Story 3, đồng thời `ext-seam-boundary.test.ts` chưa kiểm tra thứ tự alias `web/vite.config.ts` (`AI-RETRO-02`).

**Approach:** Cô lập bộ chuẩn hóa/so khớp single-label wildcard origin (cap `500`, chọn target `postMessage` an toàn không truyền pattern wildcard) trong `web/src/ext/origin-matcher.ts` và bộ điều phối reactive auth bridge (chờ `SET_AUTH` tối đa `4s`, backoff `200ms`, hard cap `1` replay/turn, xóa RAM khi `mcp_auth_cleared`) trong `web/src/ext/mcp-auth-bridge.ts`, nối bằng các thin hooks `<= 15` dòng vào các hook gửi tin và `embed-dialog`, đồng thời khóa kiểm tra alias `web/vite.config.ts` trong `ext-seam-boundary.test.ts`.

## Boundaries & Constraints

**Always:**
- `INV-2` (`rfx1-thin-seam-boundary`): Cô lập logic mới trong `web/src/ext/`; mọi tệp xương sống (`use-send-message.ts`, `use-send-agent-message.ts`, `use-send-shared-message.ts`, `embed-dialog/index.tsx`) giữ số dòng thêm mới `<= 15`; mọi tệp TS mới mang header bản quyền Apache-2.0; tuân thủ `web/AGENTS.md` (oxfmt, oxlint, PascalCase cho top-level constants/enums, không inline handler trên JSX mới).
- `INV-3` (`zero-token-leak-and-no-widget-v2`): `0` dòng sửa `web/src/components/floating-chat-widget.tsx`; tuyệt đối chỉ giữ MCP JWT trong RAM (không lưu `localStorage`/`sessionStorage`/URL query); không phát hoặc log token/raw body; không bao giờ truyền pattern wildcard `"https://*.qltn.vn"` vào `window.parent.postMessage`.
- `INV-5` (`preserve-nine-custom-clusters`): Giữ nguyên thứ tự alias `@/ee` -> `@/ext` -> `@`, tương thích ngược `RAGFLOW_WIDGET_AUTH_ACK` khi nhận `CLEAR_AUTH`, giữ export `parseAllowedParentOrigins` từ `embed-dialog/index.tsx` (cho `web/src/pages/agent/index.tsx`) và các export hiện hữu của `use-dynamic-mcp-auth-bridge.ts`.

**Never:**
- Không sửa `web/src/components/floating-chat-widget.tsx`, `web/vite.config.ts`, `web/src/components/ui/`, `web/package.json`, bất kỳ file Go nào, `tickets.toml`, `epic-*.md`, `.agents/skills/bmad*`, `_bmad/config.toml`.
- Không tự sửa 68 lỗi `tsc` tiền nhiệm ngoài phạm vi PACK-1B; không triển khai Docker hay chạy `tickets.py mark`/`note` (thuộc Story 7 `LIVE GATE M2`).

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| REQ-12 | GW-02 Cap 500 & wildcard validation | `parseAllowedParentOrigins` với 500 origins + `https://*.qltn.vn` vs 501 origins, trộn `*`, `https://*`, `https://*.com`, `*.*.qltn.vn`, `foo*.qltn.vn`, `*.168.1.1`, path/query/fragment/userinfo/control chars | 500 origins & wildcard hợp lệ PASS và chuẩn hóa chữ thường; 501, trộn `*`, mọi wildcard sai bị REJECT | Trả `{ origins: [], error }` rõ ràng; `FormSchema` chặn submit |
| REQ-12 | GW-03 Wildcard matching & safe `postMessage` | `isAllowedParentOrigin` với `https://toa-nha-25.qltn.vn`, `HTTPS://TOA-NHA-25.QLTN.VN`, `http://...`, `https://qltn.vn`, `https://a.b.qltn.vn`, `https://evil-qltn.vn`, `https://qltn.vn.evil.com`, port lệch, literal `https://*.qltn.vn`; gửi `AUTH_READY` khi allowlist chứa wildcard (`referrer` khớp, `referrer` lạ, `referrer` rỗng) | Khớp chính xác single-label case-insensitive; `postMessage` không bao giờ nhận `"https://*.qltn.vn"` (0 `SyntaxError`); `ACK`/`AUTH_EXPIRED`/`AUTH_CLEARED` ghim đúng `lastVerifiedParentOrigin` | Từ chối origin sai (`false`, không nhận token); `referrer` sai không phát `AUTH_READY` |
| REQ-11 | MCP-03 Clear auth từ Parent & SSE `mcp_auth_cleared` | (a) Parent gửi `RAGFLOW_WIDGET_CLEAR_AUTH`; (b) SSE phát `event: mcp_auth_cleared` với `{"error_code":"CREDENTIAL_REVOKED","tool":"qltn_debt"}` | (a) Xóa RAM token + `expiresAt`, gọi `onClearAuth`, phát cả `RAGFLOW_WIDGET_AUTH_CLEARED` và `RAGFLOW_WIDGET_AUTH_ACK`; (b) Xóa RAM token + hủy waiter đang chờ, phát `RAGFLOW_WIDGET_AUTH_CLEARED`, `0` retry, giữ nguyên luồng KB fallback | Không gửi `AUTH_CLEARED` nếu không có target origin an toàn |
| REQ-11 | MCP-05 Reactive refresh `mcp_auth_expired` (a/b/c) | SSE phát `event: mcp_auth_expired` với `{"error_code":"TOKEN_EXPIRED","tool":"qltn_debt"}`: (a) `SET_AUTH` mới về `<4s`; (b) replay nhận `mcp_auth_expired` lần 2; (c) timeout `>4s` | (a) Phát `RAGFLOW_WIDGET_AUTH_EXPIRED`, abort stream cũ, chờ backoff `200ms`, replay đúng `1` lần với token mới; (b) Không replay lần 2, giữ KB fallback; (c) Không abort/crash, giữ KB fallback | Unmount, đổi lượt mới hoặc `CLEAR_AUTH` hủy sạch timer & waiter đang chờ |
| REQ-12 | AI-RETRO-02 Alias precedence `vite.config.ts` | `ext-seam-boundary.test.ts` đọc `web/vite.config.ts` | Khẳng định thứ tự `'@/ee' < '@/ext' < '@'` và đích `./src/ee-stub`, `./src/ext`, `./src` đủ 5/5 toolchain (Jest, TS, Tailwind, Storybook, Vite) | Fail test ngay nếu thứ tự hoặc đích alias sai |

</intent-contract>

## Code Map

- `internal/ext/gateway/origin.go` (chỉ đọc) -- Chuẩn tham chiếu 1:1 từ Story 3 (`MaxAllowedParentOrigins = 500`, `NormalizeOriginPattern`, `ExtractNormalizedOrigin`, `MatchOrigin`).
- `web/src/ext/origin-matcher.ts` (tạo mới) -- Bộ parser/validator/matcher wildcard single-label chuẩn 1:1 với Go + `parseAllowedParentOrigins` (cap `500`) + `resolveSafeReadyTargets` / `resolveSafeParentOrigin`.
- `web/src/ext/mcp-auth-bridge.ts` (tạo mới) -- Enum/constants thông điệp `RAGFLOW_WIDGET_*` & SSE `mcp_auth_*`, validate header + `expiresAt`, `createMcpAuthRefreshCoordinator` (`waitForFreshAuth(4000)`, backoff `200ms`, cap `1` replay/turn) và `createSharedTurnAuthController`.
- `web/src/ext/index.ts` (sửa) -- Re-export `origin-matcher` và `mcp-auth-bridge` qua `@/ext`.
- `web/src/ext/__tests__/origin-matcher.test.ts` (tạo mới) -- Unit test đầy đủ ma trận `GW-02` & `GW-03` khớp 1:1 `origin_test.go`.
- `web/src/ext/__tests__/mcp-auth-bridge.test.ts` (tạo mới) -- Unit test `MCP-03` & `MCP-05` (a/b/c, backoff `200ms`, abort stream cũ, hủy khi đổi lượt/unmount/clear).
- `web/src/ext/__tests__/ext-seam-boundary.test.ts` (sửa) -- Thêm kiểm tra `web/vite.config.ts` (`'@/ee' < '@/ext' < '@'`) đóng `AI-RETRO-02`.
- `web/src/hooks/use-dynamic-mcp-auth-bridge.ts` (sửa) -- Dùng `@/ext/origin-matcher` & `@/ext/mcp-auth-bridge`, lưu `lastVerifiedParentOriginRef` & `expiresAtRef`, bổ sung `notifyAuthExpired`, `notifyAuthCleared`, `waitForFreshAuth`.
- `web/src/hooks/__tests__/use-dynamic-mcp-auth-bridge.test.ts` (sửa) -- Mở rộng test cho wildcard `*.qltn.vn`, `referrer` pinning, `AUTH_CLEARED` + `AUTH_ACK`, `AUTH_EXPIRED` + `waitForFreshAuth`, `expiresAt`.
- `web/src/hooks/use-send-message.ts:124-130,224-255` (sửa, `<= 15` dòng) -- Thêm `options.onEvent` nhận `{ event, data }`; bỏ qua push vào `answerList` khi callback trả `true`.
- `web/src/pages/agent/chat/use-send-agent-message.ts:242-277,639-663` (sửa, `<= 15` dòng) -- Passthrough `onSseEvent` xuống `useSendMessageBySSE` và trả thêm `clearAnswerListImmediately`.
- `web/src/pages/agent/hooks/use-send-shared-message.ts:110-185` (sửa, `<= 15` dòng) -- Nối `createSharedTurnAuthController` xử lý `mcp_auth_expired` (chờ `<=4s`, abort + backoff `200ms` + replay tối đa 1 lần) và `mcp_auth_cleared` (xóa RAM, `0` retry).
- `web/src/components/embed-dialog/index.tsx:64-127,595-640` (sửa, `<= 15` dòng thêm) -- Thay `MAX_ALLOWED_PARENT_ORIGINS = 20` và `parseAllowedParentOrigins` bằng `@/ext/origin-matcher`, cập nhật tooltip/placeholder `500` + `https://*.qltn.vn`.
- `web/src/components/embed-dialog/__tests__/index.test.tsx` (sửa) -- Thêm test `GW-02` xác nhận UI/schema chấp nhận `500` origins & `https://*.qltn.vn`, từ chối `501` & `https://*.com`.

## Tasks & Acceptance

**Execution:**
- [x] `web/src/ext/origin-matcher.ts` -- Tạo module validator/matcher single-label wildcard (`MaxAllowedParentOrigins = 500`), `parseAllowedParentOrigins`, `isAllowedParentOrigin`, `resolveSafeReadyTargets`, `resolveSafeParentOrigin` khớp 1:1 `internal/ext/gateway/origin.go` -- Hội tụ 1 nguồn chân lý origin cho FE (REQ-12, INV-2, INV-3).
- [x] `web/src/ext/mcp-auth-bridge.ts` & `web/src/ext/index.ts` -- Tạo constants/enums, validator header + `expiresAt`, parser SSE `mcp_auth_expired`/`mcp_auth_cleared`, `createMcpAuthRefreshCoordinator` và `createSharedTurnAuthController` (`4000ms` wait, `200ms` backoff, cap `1` replay/turn); re-export qua `web/src/ext/index.ts` -- Cô lập toàn bộ state machine reactive refresh trong `web/src/ext/` (REQ-11, INV-2, INV-3).
- [x] `web/src/hooks/use-dynamic-mcp-auth-bridge.ts` -- Nối `@/ext/origin-matcher` và `@/ext/mcp-auth-bridge`; ghim `lastVerifiedParentOriginRef`; đọc `expiresAt` vào RAM; phát `RAGFLOW_WIDGET_AUTH_CLEARED` (+ giữ `RAGFLOW_WIDGET_AUTH_ACK` cho `CLEAR_AUTH`) và `RAGFLOW_WIDGET_AUTH_EXPIRED`; expose `waitForFreshAuth`, `handleSseAuthExpired`, `handleSseAuthCleared` -- Hoàn thiện bridge postMessage không truyền wildcard pattern (REQ-11, REQ-12, INV-3, INV-5).
- [x] `web/src/hooks/use-send-message.ts`, `web/src/pages/agent/chat/use-send-agent-message.ts`, `web/src/pages/agent/hooks/use-send-shared-message.ts` -- Thêm thin hooks (`<= 15` dòng mỗi file) chuyển tiếp SSE `onEvent`, expose `clearAnswerListImmediately`, và nối `createSharedTurnAuthController` cho luồng shared/widget mà không chạm `floating-chat-widget.tsx` -- Hoàn thiện reactive replay 1 lần/lượt và clear auth trên cả share page lẫn floating widget (REQ-11, INV-2, INV-3).
- [x] `web/src/components/embed-dialog/index.tsx` -- Ủy quyền `parseAllowedParentOrigins` và `MaxAllowedParentOrigins` sang `@/ext/origin-matcher` (re-export `parseAllowedParentOrigins` cho `agent/index.tsx`), cập nhật hướng dẫn UI 500 origins + wildcard (`<= 15` dòng thêm) -- Nâng trần 20 -> 500 và chấp nhận wildcard hợp lệ trên UI cấu hình (REQ-12, INV-2, INV-5).
- [x] `web/src/ext/__tests__/origin-matcher.test.ts`, `web/src/ext/__tests__/mcp-auth-bridge.test.ts`, `web/src/ext/__tests__/ext-seam-boundary.test.ts`, `web/src/hooks/__tests__/use-dynamic-mcp-auth-bridge.test.ts`, `web/src/components/embed-dialog/__tests__/index.test.tsx` -- Viết và chạy bộ test phủ đủ `GW-02`, `GW-03`, `MCP-03`, `MCP-05`, `AI-RETRO-02` -- Chứng minh chất lượng bề mặt, 0 regression và đủ 5/5 toolchain alias (REQ-11, REQ-12, OKR-1, OKR-3).

**Acceptance Criteria:**
- REQ-11: WHEN SSE phát `mcp_auth_expired`, bridge phải gửi `RAGFLOW_WIDGET_AUTH_EXPIRED` tới origin cha đã xác thực, chờ `RAGFLOW_WIDGET_SET_AUTH` tối đa `4000ms`, abort stream cũ và replay sau backoff `200ms` tối đa `1` lần/lượt (giữ nguyên câu trả lời KB fallback nếu timeout hoặc lỗi lặp lần 2); WHEN SSE phát `mcp_auth_cleared` hoặc Parent gửi `RAGFLOW_WIDGET_CLEAR_AUTH`, bridge xóa sạch RAM token và phát `RAGFLOW_WIDGET_AUTH_CLEARED` với `0` lần retry.
- REQ-12: WHEN người dùng cấu hình hoặc nhúng iframe với tối đa `500` origins gồm wildcard single-label `https://*.qltn.vn`, `origin-matcher.ts`, `use-dynamic-mcp-auth-bridge.ts`, và `embed-dialog/index.tsx` phải khớp/từ chối đúng chuẩn Story 3, không bao giờ truyền `"https://*.qltn.vn"` vào `postMessage`, và `ext-seam-boundary.test.ts` xác nhận thứ tự alias `'@/ee' < '@/ext' < '@'` của `web/vite.config.ts`.
- INV-2, INV-3 & OKR-3: WHEN kiểm tra `git diff --numstat`, `floating-chat-widget.tsx` và `vite.config.ts` có `0` dòng thay đổi, mỗi tệp xương sống thêm mới `<= 15` dòng, mọi kiểm tra `oxfmt --check`, `oxlint`, `tsc --noEmit` (0 lỗi trên tệp chạm/mới), Jest mục tiêu và `npm run build` đều PASS 100%.

## Implementation Notes

- Cô lập toàn bộ parser/matcher single-label wildcard (`MaxAllowedParentOrigins = 500`, khớp 1:1 `internal/ext/gateway/origin.go`) trong `web/src/ext/origin-matcher.ts` và bộ điều phối reactive auth bridge (`4000ms` wait, `200ms` backoff, cap `1` replay/turn, xóa RAM khi `mcp_auth_cleared`, `useSharedTurnAuthReplay`) trong `web/src/ext/mcp-auth-bridge.ts`, re-export qua `web/src/ext/index.ts`.
- Giữ giới hạn `<= 15` dòng thêm mới trên toàn bộ tệp xương sống: `web/src/hooks/use-send-message.ts` (`+9/-0`), `web/src/pages/agent/chat/use-send-agent-message.ts` (`+7/-1`), `web/src/pages/agent/hooks/use-send-shared-message.ts` (`+14/-6`), `web/src/components/embed-dialog/index.tsx` (`+10/-64`); `0` dòng sửa trên `web/src/components/floating-chat-widget.tsx` và `web/vite.config.ts`.
- Đóng `AI-RETRO-02` trong `web/src/ext/__tests__/ext-seam-boundary.test.ts`: xác minh đủ 5/5 toolchain (`jest.config.ts`, `tsconfig.json`, `tailwind.config.js`, `.storybook/main.ts`, `vite.config.ts`) giữ nguyên thứ tự alias `'@/ee' < '@/ext' < '@'`.

## Plan Change Log

## Review Triage Log

### 2026-12-30 — Review pass 1 (thorough: blind-hunter, edge-case-hunter, verification-gap, intent-alignment)
- verdicts: 10 findings — high 0, medium 2, low 2, false 6, maybe-false 0
- findings:
  - `[medium]` `[patch]` `web/src/ext/mcp-auth-bridge.ts:509` — `useSharedTurnAuthReplay` trả object literal mới mỗi render làm `handleBridgeClear`, `ok`, `onPressEnter` và `useEffect` task-mode grace timer bị chạy lại mỗi render. Đã vá bằng `useMemo` ổn định tham chiếu và thêm unit test kiểm chứng trong `mcp-auth-bridge.test.ts`.
  - `[medium]` `[patch]` `web/src/hooks/use-send-message.ts:264-271` (verification gap) — Chưa có Jest test chạy `useSendMessageBySSE` với SSE stream thật (`event: mcp_auth_expired` & `event: mcp_auth_cleared`) để chứng minh `value.event` tới được `options.onEvent` và không làm bẩn `answerList`. Đã bổ sung test tích hợp `useSendMessageBySSE` trong `web/src/ext/__tests__/mcp-auth-bridge.test.ts`.
  - `[low]` `[patch]` `web/src/ext/mcp-auth-bridge.ts:413-420` — Trùng lặp khối JSDoc trên `dropAbortedAssistantTail`. Đã xóa khối JSDoc trùng.
  - `[low]` `[patch]` `web/src/hooks/use-dynamic-mcp-auth-bridge.ts:119-128` — `postAck` gọi `extractNormalizedOrigin(targetOrigin)` 2 lần không cần thiết. Đã rút gọn gọi 1 lần.
  - `[false]` `[reject]` `web/src/hooks/use-dynamic-mcp-auth-bridge.ts:235-242` (`CLEAR_AUTH` trước `configLoaded` không phát `AUTH_CLEARED`) — Cố ý fail-closed: trước khi `/inputs` tải xong chưa biết `allowedParentOrigins`/`enabled`, không được gửi thông điệp tới origin chưa xác thực.
  - `[false]` `[reject]` `web/src/hooks/use-send-message.ts:284` (độ tươi của `options.onEvent`) — `options` nằm sẵn trong dependency array của `send` và `turn.handleSseEvent` ổn định qua `useCallback`.
  - `[false]` `[reject]` `web/src/pages/agent/hooks/use-send-shared-message.ts:171` (`beginTurn` gọi sau `handlePressEnter()`) — `handlePressEnter()` chỉ bắt đầu `fetch` bất đồng bộ (tối thiểu 1 microtask) và trả `false` khi không gửi, nên `beginTurn` luôn chạy đồng bộ trước mọi frame SSE và không ghi đè lượt cũ khi draft rỗng.
  - `[false]` `[reject]` `web/src/hooks/use-dynamic-mcp-auth-bridge.ts:372-386` (`requestAuthRefresh` khi `target === null`) — Không chặn stream KB fallback và vẫn cho phép cập nhật token thủ công trong cửa sổ 4s.
  - `[false]` `[reject]` `web/src/ext/origin-matcher.ts:522-531` (`isAllowedParentOrigin` với origin rỗng/`null`/port `:443`) — Đã xác minh: chuỗi rỗng/`null` bị `parseCandidateParts` từ chối, còn port tường minh `:443` khớp 1:1 chuẩn `internal/ext/gateway/origin.go`.
  - `[false]` `[reject]` `web/src/ext/origin-matcher.ts:456` (chuẩn hóa IPv6) — `isValidIpv6` kiểm tra cú pháp qua `URL` nhưng giữ nguyên host đã tách, khớp 1:1 Go `origin.go`.

### 2026-12-30 — Follow-up review pass 2 (converged)
- verdicts: 0 new findings — high 0, medium 0, low 0, false 0, maybe-false 0 (6 findings `false` từ pass 1 giữ nguyên `carried`).
- findings:
  - Toàn bộ 4 bản vá của Pass 1 đã được kiểm chứng lại trên unified diff `dev-6-diff.patch` (95.66 kB), 6/6 Jest suites (25/25 tests) PASS, `tsc` 0 lỗi trên tệp S6, `oxfmt`/`oxlint` 0 lỗi, `npm run build` exit 0. Không phát hiện khiếm khuyết mới; `followup_review_recommended` hội tụ về `false`.

## Design Notes

- **Parser origin thuần JS không phụ thuộc quirk `new URL()`:** `new URL('https://*.qltn.vn/')` trong WHATWG URL chuẩn hóa `pathname === '/'` giống hệt không có slash và tự lược port mặc định `:443`/`:80`, còn `hostname` có thể mã hóa `*`. `origin-matcher.ts` tách `scheme://authority` trực tiếp bằng chuỗi giống 1:1 `internal/ext/gateway/origin.go`, bảo đảm từ chối mọi path/slash/query/fragment/userinfo/control-char/IP-wildcard/TLD đơn và giữ nguyên tương thích ngược cho entry cũ không chứa `*` có dấu `/` cuối trong `isAllowedParentOrigin`.
- **Chiến lược chọn `targetOrigin` cho `postMessage` (`GW-03`):**
  - `AUTH_READY` (không chứa bí mật): ưu tiên `[lastVerifiedParentOrigin]` -> `[referrerOrigin]` nếu `document.referrer` hợp lệ & khớp allowlist -> `[]` nếu `document.referrer` tồn tại nhưng KHÔNG khớp allowlist -> danh sách exact origins nếu không có wildcard -> `['*']` CHỈ khi `document.referrer` rỗng và allowlist có wildcard (không bao giờ truyền `"https://*.qltn.vn"`).
  - `AUTH_EXPIRED` / `AUTH_CLEARED` / `ACK`: chỉ gửi tới `lastVerifiedParentOrigin` (từ `event.origin` đã xác thực), hoặc fallback `referrerOrigin` khớp allowlist, hoặc exact single origin; không bao giờ truyền pattern wildcard.
- **Tránh race `resetAnswerList` khi abort & replay:** `useSendMessageBySSE` chạy `finally { setDone(true); resetAnswerList(); }` trên microtask sau khi `stopOutputMessage()` abort stream cũ. `createSharedTurnAuthController` đợi backoff `200ms` rồi mới gọi `clearAnswerListImmediately()` (xóa `timer.current` của stream cũ) trước khi replay `sendMessage`, đồng thời gắn `turnId` để hủy ngay nếu người dùng gửi lượt mới, logout hoặc unmount.

## Verification

**Commands:**
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-6\web"; npx oxfmt --check <touched>` -- expected: exit 0.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-6\web"; npx oxlint <touched>` -- expected: 0 errors, exit 0.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-6\web"; npx tsc --noEmit` -- expected: 0 errors on all files touched/created by Story 6.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-6\web"; npx jest src/ext/__tests__/ src/hooks/__tests__/use-dynamic-mcp-auth-bridge.test.ts src/components/embed-dialog/__tests__/index.test.tsx` -- expected: 100% PASS.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-6\web"; npm run build` -- expected: exit 0.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-6"; git diff --numstat` -- expected: 0 changes in `floating-chat-widget.tsx` & `vite.config.ts`, spine files added lines `<= 15`.

## Auto Run Result

Status: built

- **Summary:** Hoàn tất triển khai Frontend Auth Bridge reactive (chờ `SET_AUTH` tối đa `4s`, backoff `200ms`, hard cap `1` replay/turn, xử lý `mcp_auth_cleared` không retry), bộ chuẩn hóa/so khớp single-label wildcard origin `https://*.qltn.vn` tới `500` entries đồng bộ 1:1 với Backend Story 3 (`internal/ext/gateway/origin.go`), cập nhật `embed-dialog/index.tsx`, và đóng `AI-RETRO-02` kiểm tra thứ tự alias `web/vite.config.ts` đủ 5/5 toolchain.
- **Files changed:**
  - `web/src/ext/origin-matcher.ts` — Bộ chuẩn hóa/so khớp single-label wildcard origin (`MaxAllowedParentOrigins = 500`), `parseAllowedParentOrigins`, `isAllowedParentOrigin`, `resolveSafeReadyTargets`, `resolveSafeParentOrigin`.
  - `web/src/ext/mcp-auth-bridge.ts` — Enum/constants `CONTRACT-01`, validator header + `expiresAt`, parser SSE `mcp_auth_expired`/`mcp_auth_cleared`, `createMcpAuthRefreshCoordinator`, `createSharedTurnAuthController`, `useSharedTurnAuthReplay`.
  - `web/src/ext/index.ts` — Re-export `origin-matcher` và `mcp-auth-bridge` qua `@/ext`.
  - `web/src/hooks/use-dynamic-mcp-auth-bridge.ts` — Ghim `lastVerifiedParentOriginRef`, lưu RAM `expiresAt`, phát `RAGFLOW_WIDGET_AUTH_CLEARED` (+ giữ `RAGFLOW_WIDGET_AUTH_ACK`), `RAGFLOW_WIDGET_AUTH_EXPIRED`, không bao giờ truyền pattern wildcard vào `postMessage`.
  - `web/src/hooks/use-send-message.ts` — Thêm callback `options.onEvent` chuyển tiếp SSE `event:` & `data` và không đẩy control events vào `answerList` (`+9/-0`).
  - `web/src/pages/agent/chat/use-send-agent-message.ts` — Passthrough `onSseEvent` và expose `clearAnswerListImmediately` (`+7/-1`).
  - `web/src/pages/agent/hooks/use-send-shared-message.ts` — Nối `useSharedTurnAuthReplay` cho luồng share page & floating widget mà không chạm `floating-chat-widget.tsx` (`+14/-6`).
  - `web/src/components/embed-dialog/index.tsx` — Nâng trần `20 -> 500`, ủy quyền `parseAllowedParentOrigins` sang `@/ext/origin-matcher` và re-export giữ tương thích (`+10/-64`).
  - `web/src/ext/__tests__/origin-matcher.test.ts`, `web/src/ext/__tests__/mcp-auth-bridge.test.ts`, `web/src/ext/__tests__/ext-seam-boundary.test.ts`, `web/src/hooks/__tests__/use-dynamic-mcp-auth-bridge.test.ts`, `web/src/components/embed-dialog/__tests__/index.test.tsx` — Bộ kiểm thử phủ đủ `GW-02`, `GW-03`, `MCP-03`, `MCP-05`, `AI-RETRO-02`.
- **Review findings breakdown:** Pass 1 (4 lenses: `blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`): 4 patched (`medium: 2`, `low: 2`), 0 deferred, 6 rejected (`false` kèm bằng chứng). Pass 2 (follow-up): 0 phát hiện mới (`high: 0`, `medium: 0`, `low: 0`).
- **Follow-up review recommendation:** `false` (đã chạy follow-up pass 2 và hội tụ 0 phát hiện mới).
- **Verification performed:**
  - `npx oxfmt --check <13 touched files>`: PASS (exit 0).
  - `npx oxlint <13 touched files>`: PASS (0 errors, exit 0).
  - `npx jest src/ext/__tests__/ src/hooks/__tests__/use-dynamic-mcp-auth-bridge.test.ts src/components/embed-dialog/__tests__/index.test.tsx`: PASS 6/6 suites, 25/25 tests.
  - `npx tsc --noEmit` (lọc tệp S6): 0 lỗi `tsc` trên toàn bộ tệp chạm/mới của S6.
  - `npm run build` (`vite build`): PASS (`✓ built in 1m 18s`, exit 0).
  - `git diff --numstat`: `floating-chat-widget.tsx` (`0`), `vite.config.ts` (`0`), mọi spine file `<= 15` dòng thêm mới.
- **Residual risks:** Kiểm chứng E2E sống giữa Frontend widget `:3060` và Backend SSE `mcp_auth_expired` / `mcp_auth_cleared` (Story 5) được thực hiện tổng thể tại Story 7 (`LIVE GATE M2`).
