---
id: 3
type: story
title: "[PACK-1A · M1] Cấu hình Frontend alias @/ext/* thuần seam & xác nhận dead-code (RFX-03)"
parent: epic-pack-1a-rfx1-foundation
covers: [REQ-05, REQ-06]
okrs: [OKR-1]
invariants: [INV-2, INV-4]
context:
  - _bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - web/vite.config.ts
  - web/tsconfig.json
  - web/jest.config.ts
  - web/tailwind.config.js
  - web/.storybook/main.ts
after: []
refined: true
hitl: false
risk: low
---

# [PACK-1A · M1] Cấu hình Frontend alias @/ext/* thuần seam & xác nhận dead-code (RFX-03)

## Description

Thiết lập cấu hình alias `@/ext` đứng trước `@` (giữ nguyên `@/ee`) trên toàn bộ toolchain Frontend (`vite.config.ts`, `tsconfig.json`, `jest.config.ts`, `tailwind.config.js`, `.storybook/main.ts`), tạo điểm vào tối giản `web/src/ext/index.ts` kèm unit test kiểm chứng phân giải alias, và xác nhận `web/src/layouts/components/mobile-bottom-nav.tsx` có `0` reference — giữ PR Mốc M1 sạch 100% không trộn logic `PACK-1B`.

## Requirements

- **REQ-05 (OKR-1) — web-ext-alias-precedence:** The Vite, TypeScript, Jest, Tailwind, and Storybook configs shall resolve `@/ext` before `@` while keeping `@/ee` resolution intact.
- **REQ-06 — web-ext-entry-and-dead-code-check:** The frontend shall provide `web/src/ext/index.ts` with alias tests and confirm zero references to deleted `mobile-bottom-nav.tsx`.

## Invariants & Boundaries

- Binding invariants: `INV-2` (`rfx1-thin-seam-and-go-only`), `INV-4` (`preserve-ee-alias-and-nine-clusters`).
- Must not change: Không làm hỏng `@/ee` (`src/ee-stub`); không chỉnh sửa `web/src/components/floating-chat-widget.tsx` hay `web/src/components/ui/`; không thêm bất kỳ logic nghiệp vụ `PACK-1B` nào (`origin-matcher`, `EmbedDialog`, `use-dynamic-mcp-auth-bridge`).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| REQ-05 | Đặt `@/ext` ngay sau `@/ee` và trước `@` trong 5 file config, thêm `'./src/ext/**/*.{ts,tsx}'` vào `tailwind.config.js` | `npm run type-check`, `npm run lint`, `npx oxfmt --check`, `npm run build` đều PASS 0 lỗi; `@/ee` giữ nguyên hành vi | `cd web; npm run lint; npm run type-check; npm run build` |
| REQ-06 | Chạy `web/src/ext/__tests__/ext-alias.test.ts` import qua `@/ext` & kiểm tra `git grep` cho `mobile-bottom-nav` / `MobileBottomNav` | Jest resolve sạch `@/ext` và `@/ee`; `Test-Path web/src/layouts/components/mobile-bottom-nav.tsx` = `False` và `0` reference trong `web/` | `cd web; npx jest src/ext/__tests__/ext-alias.test.ts` + `git grep` |

Verify: `cd web; npx oxfmt --check src/ext; npm run lint; npm run type-check; npx jest src/ext/__tests__/ext-alias.test.ts; npm run build` PASS 100%.

## References

- parent — `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`, section Requirements
- architecture — `docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md`, section 2 (RFX-03)
- rules — `web/AGENTS.md`, Enterprise Overlays & Pre-commit Format Validation

## Notes

- Tạo mới `web/src/ext/index.ts` và `web/src/ext/__tests__/ext-alias.test.ts` (header Apache-2.0 chuẩn, tuân thủ `web/AGENTS.md` quy ước `__tests__/` và `oxfmt`).
- Ghi nhận ground truth: `web/src/layouts/components/mobile-bottom-nav.tsx` đã bị xóa sẵn từ commit `12245315d`.
