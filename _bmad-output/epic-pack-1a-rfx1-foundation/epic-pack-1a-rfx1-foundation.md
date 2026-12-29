---
type: epic
title: "PACK-1A (Giai đoạn 1 · Mốc M1): Dọn móng Downstream RFX-1, Seam Mở Rộng & Kiểm Chứng Sống Docker :3060"
okrs: [OKR-1, OKR-2]
invariants: [INV-1, INV-2, INV-3, INV-4, INV-5]
sources:
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md
  - _bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md
  - docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md
  - AGENTS.md
  - web/AGENTS.md
companions:
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md
after: []
refined: true
risk: high
status: done
---

# PACK-1A (Giai đoạn 1 · Mốc M1): Dọn móng Downstream RFX-1, Seam Mở Rộng & Kiểm Chứng Sống Docker :3060

## Description

Thực thi gọn, sạch và khóa dứt điểm **Tiểu gói `PACK-1A` (Mốc M1)** trên `d:\PROJECTS\RagFlowMaster` trước khi triển khai bất kỳ tính năng nào của `PACK-1B`: hoàn thiện bộ đảm bảo schema idempotent `internal/ext/schema/ensure.go` (`custom_schema_version` và `external_document_sync_map` chuẩn bị cho `UPSERT_API`, bảo toàn slot upstream `v000002_sync_log_identity.go` đã đồng bộ trên `HEAD`), dựng thin-seam `internal/router/custom_routes.go` (đúng 1 dòng hook `r.registerCustomRoutes(apiBetaAuth, v1)` tại `router.go` và 1 dòng tại `agent_routes.go`), cấu hình alias Frontend `@/ext` trước `@` (không phá `@/ee`, xác nhận `mobile-bottom-nav.tsx` đã gỡ sạch), sau đó sao lưu MySQL, rebuild & deploy Docker Desktop `:3060` để xác nhận 2 bảng mới trên live MySQL `:3066` và nộp nguyên văn `RETURN_EVIDENCE_BUNDLE_PACK1A.md`.

## Outcome

Phiên Đầu Não nhận được PR `PACK-1A` siêu gọn, `0` vi phạm `RFX-02`, đủ 3 đường seam `ext/schema` + `custom_routes.go` + `@/ext/*` và xác nhận sống 100% trên Docker Desktop `:3060` + MySQL `:3066`, sẵn sàng mở cổng Mốc M1 (`AI-105`) cho đợt `PACK-1B`.

## OKRs

| ID | Measure | Baseline | Passable | Good | Excellent | How Measured | Owning Stories |
| --- | --- | --- | --- | --- | --- | --- | --- |
| OKR-1 | RFX-1 migration safety & extension seam isolation | `v000002` custom & `mobile-bottom-nav.tsx` đã gỡ ở `12245315d`; thiếu `custom_schema_version`, `external_document_sync_map`, `custom_routes.go`, `@/ext` | `0` custom file trong `internal/migration/v000*.go`, đúng 1 dòng hook tại `router.go`, `@/ext` trước `@` | Giảm ròng xâm lấn `router.go` & `agent_routes.go`, đủ `tailwind.config.js` & `.storybook/main.ts` | PASS 100% unit tests BE/FE + `oxfmt`/`oxlint` + `audit_upstream_delta.ps1` = `0` | `audit_upstream_delta.ps1 -SkipFetch`, `git diff --numstat`, Go/FE tests | S1, S2, S3, S4 |
| OKR-2 | Live Docker `:3060` & MySQL `:3066` M1 verification | Chưa có bảng `custom_schema_version` và `external_document_sync_map` trên live MySQL `:3066` | Backup MySQL + deploy `:3060` Up/`200` + `/ragflow/bin/ragflow_server --help` exit `0` | Live MySQL `:3066` có đủ 2 bảng mới + `idx_ext_doc_sync_key`, giữ `database_version = 2` | Nộp nguyên văn `RETURN_EVIDENCE_BUNDLE_PACK1A.md` đủ 4 mục + bằng chứng live `:3060` | Docker Desktop `:3060`, `SHOW TABLES/INDEX` MySQL `:3066`, Evidence Bundle | S1, S4 |

## Invariants

- **INV-1 — zero-custom-migration-slot:** The repository shall contain zero custom files in `internal/migration/v000*.go` and preserve upstream `v000002_sync_log_identity.go`.
- **INV-2 — rfx1-thin-seam-and-go-only:** PACK-1A changes shall add zero Python code, carry Apache-2.0 headers, and exclude all PACK-1B feature logic.
- **INV-3 — gorm-explicit-binding:** New GORM queries on string IDs shall bind parameters with `Where("id = ?", id)` and named `uniqueIndex:` tags.
- **INV-4 — preserve-ee-alias-and-nine-clusters:** PACK-1A changes shall preserve `@/ee` alias resolution and all nine existing custom clusters without regression.
- **INV-5 — mandatory-backup-and-docker-m1:** Before deploying PACK-1A to Docker `:3060`, the run shall back up live MySQL `rag_flow` and verify startup health.

## Requirements

- **REQ-01 (OKR-1) — custom-schema-version-tracking:** WHEN `EnsureCustomSchema` executes from `cmd/ragflow_server.go`, the server shall idempotently create `custom_schema_version` while preserving `failover_from_model_id` and legacy `v000002` repair.
- **REQ-02 (OKR-2) — external-sync-map-table:** WHEN `EnsureCustomSchema` executes on startup, the server shall idempotently create `external_document_sync_map` with named `uniqueIndex:idx_ext_doc_sync_key` and explicit GORM bindings.
- **REQ-03 (OKR-1) — custom-routes-single-hook:** The router shall register custom beta and v1 routes in `internal/router/custom_routes.go` via one `r.registerCustomRoutes(apiBetaAuth, v1)` call in `router.go`.
- **REQ-04 — custom-agent-routes-hook:** The agent router shall register custom agent routes in `internal/router/custom_routes.go` via one `registerCustomAgentRoutes(g, h)` call in `agent_routes.go`.
- **REQ-05 (OKR-1) — web-ext-alias-precedence:** The Vite, TypeScript, Jest, Tailwind, and Storybook configs shall resolve `@/ext` before `@` while keeping `@/ee` resolution intact.
- **REQ-06 — web-ext-entry-and-dead-code-check:** The frontend shall provide `web/src/ext/index.ts` with alias tests and confirm zero references to deleted `mobile-bottom-nav.tsx`.
- **REQ-07 (OKR-2) — docker-3060-live-schema-deploy:** WHEN PACK-1A builds and deploys to Docker `:3060` after MySQL backup, live MySQL `:3066` shall contain both new custom tables.
- **REQ-08 (OKR-2) — pack1a-return-evidence-bundle:** WHEN PACK-1A verification completes, the run shall emit `RETURN_EVIDENCE_BUNDLE_PACK1A.md` containing verbatim all four mandatory evidence sections plus Docker proof.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Wave 1 (`PACK-1A`): Mở rộng `internal/ext/schema/ensure.go` thêm `custom_schema_version` & `external_document_sync_map` | REQ-01, REQ-02 | INV-1, INV-2, INV-3 | OKR-1, OKR-2 |
| **S2** | Wave 1 (`PACK-1A`): Tạo `internal/router/custom_routes.go` với đúng 1 dòng hook tại `router.go` & 1 dòng tại `agent_routes.go` | REQ-03, REQ-04 | INV-2, INV-4 | OKR-1 |
| **S3** | Wave 1 (`PACK-1A`): Cấu hình alias `@/ext` (Vite/TS/Jest/Tailwind/Storybook), tạo `web/src/ext/index.ts` & xác nhận dead-code = `0` | REQ-05, REQ-06 | INV-2, INV-4 | OKR-1 |
| **S4** | Wave 2 (`LIVE GATE M1`): Backup MySQL, Build/Test Go CGO & FE, Deploy Docker `:3060`, Verify live MySQL `:3066` & Nộp `RETURN_EVIDENCE_BUNDLE_PACK1A.md` | REQ-07, REQ-08 | INV-1, INV-2, INV-3, INV-4, INV-5 | OKR-1, OKR-2 |

## Done when

- `audit_upstream_delta.ps1 -SkipFetch` báo `RFX-02 custom slot violations : 0` (`INV-1`, `OKR-1`), `git diff --numstat` xác nhận chỉ có đúng 1 dòng hook `r.registerCustomRoutes(apiBetaAuth, v1)` trong `internal/router/router.go` và không đưa bất kỳ logic `PACK-1B` nào vào PR (`INV-2`).
- Toàn bộ Go unit suite (`./build.sh --test ./internal/...` trong Docker BuildKit CGO cache mounts), `/ragflow/bin/ragflow_server --help` (exit `0`, `0` panic), và Frontend (`npx oxfmt --check`, `npm run lint`, `npm run type-check`, `npm run test`, `npm run build`) PASS 100% (`INV-4`).
- Đã sao lưu live MySQL `rag_flow`, rebuild và deploy `dungnt118/freepbx:ragflow` lên Docker Desktop `:3060` (`portainer-stack.yaml` + `portainer.env`), xác nhận `ragflow-server` `Up`, `GET http://localhost:3060/` trả `200`, và live MySQL `:3066` chứa đủ `custom_schema_version`, `external_document_sync_map` (`idx_ext_doc_sync_key`), `llm_usage_log.failover_from_model_id` và `database_version = 2` (`INV-5`, `OKR-2`).
- Tệp `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` nộp đủ nguyên văn 4 mục kiểm chứng của prompt `PACK-1A` kèm bằng chứng triển khai sống `:3060` / MySQL `:3066`.

## Boundaries

- Non-goal: Tuyệt đối **chưa** triển khai bất kỳ tính năng nào của `PACK-1B` (`withAgentEnforcedDocScope`, `MCP Graceful Fallback`, `UPSERT_API` handlers/service, Rate Limit `429`, Wildcard Origin `*.qltn.vn`, `origin-matcher.ts`, Budget `64_000`, `local-ai-hub` faults).
- Non-goal: Không xóa hoặc chỉnh sửa `internal/migration/v000002_sync_log_identity.go` (slot upstream chính thức đã nằm trên live DB version 2).
- Non-goal: Không sửa `internal/dao/database.go` (hook `extschema.EnsureCustomSchema` đã nằm sạch tại `cmd/ragflow_server.go:349`).
- Non-goal: Không chỉnh sửa `web/src/components/floating-chat-widget.tsx`, không thêm mã Python, không sửa sổ cái liên kho `_bmad-output/program-phase1-ecosystem-foundation/tickets/tickets.toml`.
- Touch point: `internal/migration/v000002_add_llm_usage_failover_column.go` & `web/src/layouts/components/mobile-bottom-nav.tsx` — đã bị gỡ ở commit `12245315d`, chỉ xác nhận lại bằng chứng sạch ở M1.

## References

- spec — `_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md`, sections 1, 2 (PACK-1A), 3
- contract — `_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md`, section 2.1 (rule 5)
- architecture — `docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md`, sections 1–2 (RFX-01..06)
- checklist — `_bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md`, section 1
- rules — `AGENTS.md`, `web/AGENTS.md`, `_bmad/custom/rules.toml`

## Notes

- Decision: Tách thành Standalone Epic riêng chỉ cho `PACK-1A` (`epic-pack-1a-rfx1-foundation`) nhằm giữ PR Mốc M1 gọn, sạch và chưa đưa bất kỳ tính năng `PACK-1B` nào vào (kể cả bỏ `origin-matcher.ts` khỏi `S3`) (2026-12-29).
- Decision: Giữ nhánh `feat/connect-to-atlas` và commit cục bộ các tệp `_bmad-output` & tài liệu untracked làm baseline sạch trước Vòng 2 (2026-12-29).
- Decision: Giữ nguyên điểm gọi `extschema.EnsureCustomSchema(ctx, dao.DB)` tại `cmd/ragflow_server.go:349` (ngay sau `migration.Migrate`), không di chuyển sang `internal/dao/database.go`; cấm xóa file upstream `internal/migration/v000002_sync_log_identity.go` (2026-12-29).
- Decision: Dùng đúng 1 dòng hook `r.registerCustomRoutes(apiBetaAuth, v1)` tại `internal/router/router.go` (cuối block `v1`) và 1 dòng `registerCustomAgentRoutes(g, h)` tại `internal/router/agent_routes.go` (2026-12-29).
- Decision: Bắt buộc sao lưu MySQL, rebuild và deploy Docker Desktop `:3060` (`portainer-stack.yaml` + `portainer.env`) ngay trong `PACK-1A` để xác nhận bảng `custom_schema_version` và `external_document_sync_map` trên live MySQL `:3066`; chạy Go CGO unit tests + `--help` qua Docker BuildKit cache mounts (`id=ragflow_gomod`, `id=ragflow_gobuild`, `id=ragflow_native_libs`) khớp `Dockerfile:249-277` (2026-12-29).
