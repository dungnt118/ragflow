---
id: 6
type: story
title: "[PACK-1B · M2] Frontend Auth Bridge reactive (1 replay/turn), Wildcard Origin & AI-RETRO-02"
parent: epic-pack-1b-security-resilience-upsert
covers: [REQ-11, REQ-12]
okrs: [OKR-1, OKR-3]
invariants: [INV-2, INV-3, INV-5]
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
after: [3]
refined: true
hitl: false
risk: high
---

# [PACK-1B · M2] Frontend Auth Bridge reactive (1 replay/turn), Wildcard Origin & AI-RETRO-02

## Description

Triển khai toàn bộ phía Frontend cho `CONTRACT-01` Section 4, Wildcard Origin `https://*.qltn.vn` và Action Item `AI-RETRO-02` từ Retrospective `PACK-1A` — cô lập logic mới trong `web/src/ext/` (header Apache-2.0) và **KHÔNG chạm 1 dòng nào vào `web/src/components/floating-chat-widget.tsx`** (cả widget nổi lẫn share page đều đi qua `useSendNextSharedMessage`):

1. **Tạo `web/src/ext/origin-matcher.ts` (+ test):**
   - `MaxAllowedParentOrigins = 500`.
   - Khớp single-label DNS subdomain `https://*.qltn.vn` (đồng bộ 100% quy tắc với Backend Story 3: khớp `https://toa-nha-25.qltn.vn`, từ chối `http://`, apex trừ khi liệt kê riêng, `a.b.qltn.vn`, `evil-qltn.vn`, `qltn.vn.evil.com`, port lệch, `https://*`, `https://*.com`, path/query/userinfo).
   - Hàm chọn target origin cụ thể an toàn cho `window.parent.postMessage` (từ `lastVerifiedOrigin` hoặc `document.referrer` khớp allowlist — **tuyệt đối không truyền pattern wildcard `"https://*.qltn.vn"` vào `postMessage`** gây `SyntaxError`).
2. **Tạo `web/src/ext/mcp-auth-bridge.ts` (+ re-export qua `web/src/ext/index.ts`, + test):**
   - Hằng & kiểu message chuẩn: `RAGFLOW_WIDGET_AUTH_READY`, `RAGFLOW_WIDGET_SET_AUTH` (đọc `expiresAt`), `RAGFLOW_WIDGET_AUTH_ACK`, `RAGFLOW_WIDGET_AUTH_EXPIRED`, `RAGFLOW_WIDGET_CLEAR_AUTH`, `RAGFLOW_WIDGET_AUTH_CLEARED`.
   - Bộ điều phối reactive wait (`waitForFreshAuth(timeoutMs = 4000)`) kèm hard cap **tối đa `1` retry/turn** + backoff ngắn (`200ms`).
3. **Nối thin hooks (`<= 15` dòng mỗi file):**
   - `web/src/hooks/use-dynamic-mcp-auth-bridge.ts`: dùng `@/ext/origin-matcher` và `@/ext/mcp-auth-bridge`; lưu `lastVerifiedParentOriginRef`; phát `RAGFLOW_WIDGET_AUTH_CLEARED` khi nhận `CLEAR_AUTH` (giữ `RAGFLOW_WIDGET_AUTH_ACK` tương thích ngược) và khi backend báo `mcp_auth_cleared`; phát `RAGFLOW_WIDGET_AUTH_EXPIRED` khi backend báo `mcp_auth_expired`.
   - `web/src/hooks/use-send-message.ts` (`~4` dòng callback `onEvent`) -> `web/src/pages/agent/chat/use-send-agent-message.ts` (`~3` dòng passthrough) -> `web/src/pages/agent/hooks/use-send-shared-message.ts` (`~12` dòng: nhận `mcp_auth_expired` chờ tối đa `4s` để replay đúng `1` lần nếu có token mới, còn không giữ câu trả lời KB fallback; nhận `mcp_auth_cleared` xóa RAM token và không retry).
   - `web/src/components/embed-dialog/index.tsx`: nâng trần `20 -> 500` và validate bằng `@/ext/origin-matcher` thay `new URL(item)`.
4. **Đóng `AI-RETRO-02`:** Bổ sung kiểm tra thứ tự alias `'@/ee' < '@/ext' < '@'` của `web/vite.config.ts` vào `web/src/ext/__tests__/ext-seam-boundary.test.ts` (khóa đủ 5/5 toolchain Frontend).

## Requirements

- **REQ-11 (OKR-1) — frontend-reactive-auth-bridge:** WHEN SSE emits `mcp_auth_expired`, the frontend bridge shall post `RAGFLOW_WIDGET_AUTH_EXPIRED`, wait up to `4s` for `SET_AUTH`, and replay at most once per turn.
- **REQ-12 (OKR-1) — frontend-wildcard-origin-and-cap:** `origin-matcher.ts`, `use-dynamic-mcp-auth-bridge.ts`, and `embed-dialog/index.tsx` shall enforce single-label wildcards up to `500` origins and verify `vite.config.ts` alias precedence.

## Invariants & Boundaries

- Binding invariants: `INV-2` (`rfx1-thin-seam-boundary`), `INV-3` (`zero-token-leak-and-no-widget-v2`), `INV-5` (`preserve-nine-custom-clusters`).
- Must not change: **0 dòng sửa `web/src/components/floating-chat-widget.tsx`** và **`web/vite.config.ts`** (chỉ đọc kiểm tra trong `ext-seam-boundary.test.ts`); không lưu MCP JWT vào `localStorage`/`sessionStorage`/URL query string; không sửa `web/src/components/ui/`.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| GW-02 | `embed-dialog` nhận `500` origins + `https://*.qltn.vn` vs `501` origins / `https://*.com` | `500` & wildcard hợp lệ được chấp nhận; `501` & wildcard sai bị từ chối rõ ràng | Jest test cho `origin-matcher.test.ts` / `embed-dialog` |
| GW-03 | `isAllowedParentOrigin("https://toa-nha-25.qltn.vn", ["https://*.qltn.vn"])`, `evil-qltn.vn`, `a.b.qltn.vn`; gửi `AUTH_READY` khi allowlist chứa wildcard | Match single-label chính xác; `postMessage` không bao giờ truyền `"https://*.qltn.vn"` (0 `SyntaxError`); `ACK`/`AUTH_EXPIRED` ghim đúng `event.origin` đã xác thực | `origin-matcher.test.ts`, `use-dynamic-mcp-auth-bridge.test.ts` |
| MCP-03 | SSE phát `mcp_auth_cleared` và Parent gửi `RAGFLOW_WIDGET_CLEAR_AUTH` | RAM token bị xóa sạch, phát `RAGFLOW_WIDGET_AUTH_CLEARED` (`CLEAR_AUTH` giữ thêm `AUTH_ACK`), `0` retry | `mcp-auth-bridge.test.ts`, `use-dynamic-mcp-auth-bridge.test.ts` |
| MCP-05 | SSE phát `mcp_auth_expired`: (a) token mới về trong `<4s`, (b) nhận thêm `mcp_auth_expired` ở lần replay, (c) timeout `>4s` | (a) abort stream cũ và replay đúng `1` lần với token mới; (b) không replay lần 2, giữ KB fallback; (c) giữ KB fallback không crash | `mcp-auth-bridge.test.ts`, `use-dynamic-mcp-auth-bridge.test.ts` |
| AI-RETRO-02 | Chạy `ext-seam-boundary.test.ts` đọc `web/vite.config.ts` | Xác nhận thứ tự `'@/ee' < '@/ext' < '@'` và đích `./src/ext` đủ 5/5 toolchain | `web/src/ext/__tests__/ext-seam-boundary.test.ts` |

Verify: Trong `web/`, chạy `npx oxfmt --check <touched>`, `npx oxlint <touched>`, kiểm tra `tsc --noEmit` có `0` lỗi trên toàn bộ tệp chạm/mới của S6, `npx jest src/ext/__tests__/ src/hooks/__tests__/use-dynamic-mcp-auth-bridge.test.ts` PASS 100%, và `npm run build` exit `0`.

## References

- parent — `_bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md`, Requirements REQ-11..12
- contract — `_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md`, Section 4

## Notes

- Tạo mới: `web/src/ext/origin-matcher.ts`, `web/src/ext/mcp-auth-bridge.ts`, `web/src/ext/__tests__/origin-matcher.test.ts`, `web/src/ext/__tests__/mcp-auth-bridge.test.ts`.
- Baseline repo hiện có sẵn 68 lỗi `tsc --noEmit` trên 40 file cũ ngoài phạm vi `PACK-1B`; cổng Story 6 yêu cầu `0` lỗi `tsc` mới trên mọi tệp S6 chạm/tạo và `npm run build` exit `0`.
- Schema event SSE từ Story 5: `event: "mcp_auth_expired" | "mcp_auth_cleared"`, `data: {"error_code": "<CODE>", "tool": "<tool_name>"}`.
- Story 6 (web/src/ext/origin-matcher.ts & embed-dialog/index.tsx) can khop 1:1 chuan internal/ext/gateway/origin.go: cap 500 origins, cam tron '*', wildcard hop le duy nhat http(s)://*.domain.tld[:port] voi base >=2 nhan DNS & TLD khong thuan so (cam https://*, https://*.com, *.*.qltn.vn, foo*.qltn.vn, *.168.1.1, path/query/fragment/userinfo/control chars), subdomain single-label case-insensitive ^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$ (cam apex neu khong liet ke rieng, cam multi-label a.b.qltn.vn, cam lech scheme/port, cam literal https://*.qltn.vn o Origin).
