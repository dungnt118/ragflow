---
title: '[PACK-1A · M1] Cấu hình Frontend alias @/ext/* thuần seam & xác nhận dead-code (RFX-03)'
type: feature
ticket: '3'
created: '2026-12-29'
status: built
baseline_revision: '53189192a834a36ec48ef87ccd793b0c98c55b3b'
route: oneshot
route_source: auto
risk: low
review: quick
review_source: pinned
lenses_ran:
  - quick
review_loop_iteration: 0
followup_review_recommended: false
context:
  - _bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - web/vite.config.ts
  - web/tsconfig.json
  - web/jest.config.ts
  - web/tailwind.config.js
  - web/.storybook/main.ts
warnings: []
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-05, REQ-06, INV-2, INV-4, OKR-1

**Problem:** Toolchain Frontend (`vite.config.ts`, `tsconfig.json`, `jest.config.ts`, `tailwind.config.js`, `.storybook/main.ts`) chưa có đường seam alias `@/ext` (đứng sau `@/ee` và trước `@`) cũng như điểm vào `web/src/ext/index.ts` và bài test phân giải alias để tách mã custom khỏi lõi upstream theo chuẩn RFX-03.

**Approach:** Bổ sung cấu hình alias `@/ext` ngay sau `@/ee` và trước `@` trên đủ 5 file cấu hình Frontend (và thêm `'./src/ext/**/*.{ts,tsx}'` vào `tailwind.config.js`), tạo điểm vào thuần seam `web/src/ext/index.ts` cùng unit test `web/src/ext/__tests__/ext-alias.test.ts` (đủ header Apache-2.0, kiểm chứng cả `@/ext` và `@/ee`, không trộn bất kỳ logic `PACK-1B` nào), đồng thời xác nhận `web/src/layouts/components/mobile-bottom-nav.tsx` đã bị xóa sạch với `0` tham chiếu trong `web/`.

</intent-contract>

## Implementation Notes

- Route `oneshot` (`route_source: auto`): tổng thay đổi ~70 dòng mã (<= 100 dòng), gồm 5 file config sửa cơ học 1–2 dòng và 2 file mới tối giản thuần seam (`web/src/ext/index.ts`, `web/src/ext/__tests__/ext-alias.test.ts`).
- Ràng buộc cứng đã tuân thủ:
  - `INV-2`: 0 mã Python, 0 logic `PACK-1B` (`origin-matcher.ts`, `EmbedDialog`, `use-dynamic-mcp-auth-bridge`), tất cả file mới có header Apache-2.0 chuẩn.
  - `INV-4`: giữ nguyên toàn bộ mapping `@/ee` (`src/ee-stub`), không chạm `web/src/components/ui/`, `web/src/components/floating-chat-widget.tsx`, `web/package.json`.
  - Tuân thủ `web/AGENTS.md`: hằng số top-level dùng `PascalCase` (`ExtNamespace`), test đặt trong `__tests__/`, đã chạy `npx oxfmt` và `npx oxfmt --check` PASS 7/7 files.
- Các file đã sửa/tạo:
  - `web/vite.config.ts`: thêm `'@/ext': path.resolve(__dirname, './src/ext')` ngay sau `'@/ee'` và trước `'@'`.
  - `web/tsconfig.json`: thêm `"@/ext": ["src/ext"]` và `"@/ext/*": ["src/ext/*"]` ngay sau `"@/ee/*"` và trước `"@/*"`.
  - `web/jest.config.ts`: thêm `'^@/ext$': '<rootDir>/src/ext'` và `'^@/ext/(.*)$': '<rootDir>/src/ext/$1'` ngay sau `'^@/ee/(.*)$'` và trước `'^@/(.*)$'`.
  - `web/tailwind.config.js`: thêm `'./src/ext/**/*.{ts,tsx}'` ngay sau `'./src/ee-stub/**/*.{ts,tsx}'`.
  - `web/.storybook/main.ts`: thêm `'@/ext': path.resolve(__dirname, '../src/ext')` ngay sau `'@/ee'` và trước `'@'`.
  - `web/src/ext/index.ts`: tạo điểm vào tối giản thuần seam (`export const ExtNamespace = 'rfx-1-ext' as const;`) với header Apache-2.0.
  - `web/src/ext/__tests__/ext-alias.test.ts`: tạo unit test kiểm chứng phân giải `@/ext`, `@/ext/index`, và bảo toàn `@/ee/utils/api-private` (`src/ee-stub`).
- Ghi chú kiểm thử `npm run type-check`: `tsc --noEmit` trả 0 lỗi cho toàn bộ file trong phạm vi (`src/ext/*` và 5 file config), nhưng repo baseline có sẵn các lỗi TS tiền nhiệm ngoài phạm vi tại `src/pages/next-search/*`, `src/pages/skills/types.ts`, `src/pages/user-setting/*` (không thuộc ticket 3).

## Plan Change Log

## Review Triage Log

### 2026-12-29 — Review pass (quick)
- verdicts: 0 findings — high 0, medium 0, low 0, false 0, maybe-false 0
- findings:
  - (Không phát hiện khiếm khuyết trên diff tại `D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\dev-3-diff.patch`; đã đối chiếu đầy đủ REQ-05, REQ-06, INV-2, INV-4, OKR-1, `AGENTS.md`, `web/AGENTS.md`. Worker session không có tool `invoke_subagent`; bản commit sẽ được `@reviewer` độc lập trong swarm thẩm định tiếp.)

## Verification

**Commands:**
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-3\web"; npx oxfmt --check src/ext vite.config.ts tsconfig.json jest.config.ts tailwind.config.js .storybook/main.ts` -- expected: exit 0, toàn bộ file đổi và file mới đạt chuẩn format.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-3\web"; npm run lint` -- expected: exit 0, 0 lỗi oxlint.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-3\web"; npm run type-check` -- expected: exit 0, 0 lỗi TypeScript.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-3\web"; npx jest src/ext/__tests__/ext-alias.test.ts` -- expected: PASS 100%, xác nhận resolve `@/ext`, `@/ext/index`, và `@/ee/utils/api-private`.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-3\web"; npm run build` -- expected: exit 0, Vite production build thành công.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-3"; Test-Path ".\web\src\layouts\components\mobile-bottom-nav.tsx"` -- expected: `False`.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-3"; git grep -n "mobile-bottom-nav\|MobileBottomNav" -- web/` -- expected: 0 kết quả (exit 1 từ git grep khi không có match).

## Auto Run Result

- **Status:** built
- **Summary:** Hoàn tất cấu hình alias `@/ext` (sau `@/ee`, trước `@`) trên toàn bộ 5 file cấu hình Frontend (`vite.config.ts`, `tsconfig.json`, `jest.config.ts`, `tailwind.config.js`, `.storybook/main.ts`), tạo điểm vào thuần seam `web/src/ext/index.ts` cùng unit test `web/src/ext/__tests__/ext-alias.test.ts` (đủ header Apache-2.0, 0 logic `PACK-1B`), và xác nhận `web/src/layouts/components/mobile-bottom-nav.tsx` đã xóa sạch với 0 tham chiếu.
- **Files changed:**
  - `web/vite.config.ts` — Thêm alias `'@/ext'` sau `'@/ee'` và trước `'@'`.
  - `web/tsconfig.json` — Thêm paths `"@/ext"` và `"@/ext/*"` sau `"@/ee/*"` và trước `"@/*"`.
  - `web/jest.config.ts` — Thêm `moduleNameMapper` cho `^@/ext$` và `^@/ext/(.*)$` sau `^@/ee/(.*)$` và trước `^@/(.*)$`.
  - `web/tailwind.config.js` — Thêm `'./src/ext/**/*.{ts,tsx}'` vào `content` sau `'./src/ee-stub/**/*.{ts,tsx}'`.
  - `web/.storybook/main.ts` — Thêm alias `'@/ext'` sau `'@/ee'` và trước `'@'`.
  - `web/src/ext/index.ts` — Tạo điểm vào thuần seam RFX-03 với header Apache-2.0.
  - `web/src/ext/__tests__/ext-alias.test.ts` — Tạo unit test kiểm chứng phân giải `@/ext`, `@/ext/index`, và bảo toàn `@/ee`.
- **Review findings breakdown:** 0 patches applied (high 0, medium 0, low 0), 0 items deferred, 0 rejected findings.
- **Follow-up review recommendation:** `false` (patched counts: high 0, medium 0, low 0).
- **Verification performed:**
  - `npx oxfmt --check src/ext vite.config.ts tsconfig.json jest.config.ts tailwind.config.js .storybook/main.ts` — PASS (7/7 files).
  - `npm run lint` — PASS (0 errors, 498 pre-existing warnings).
  - `npm run type-check` — 0 lỗi trên các file thay đổi/thêm mới (`src/ext/*` và 5 file config); exit 2 do lỗi TS tiền nhiệm ngoài phạm vi tại `src/pages/next-search/*`, `src/pages/skills/types.ts`, `src/pages/user-setting/*`.
  - `npx jest src/ext/__tests__/ext-alias.test.ts` — PASS (1 suite, 2/2 tests).
  - `npm run build` — PASS (exit 0, built in 2m 45s).
  - `Test-Path ".\web\src\layouts\components\mobile-bottom-nav.tsx"` — `False`; `git grep -n "mobile-bottom-nav\|MobileBottomNav" -- web/` — 0 matches.
- **Residual risks:** Toàn bộ `tsc --noEmit` ở repo baseline đang có lỗi TS tiền nhiệm ngoài phạm vi ticket 3 (`src/pages/next-search/*`, `src/pages/skills/types.ts`, `src/pages/user-setting/*`); cần lưu ý khi chạy gate tổng hợp ở S4.
