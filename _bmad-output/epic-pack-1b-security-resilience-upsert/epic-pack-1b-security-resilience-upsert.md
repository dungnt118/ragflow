---
type: epic
title: "PACK-1B (Giai đoạn 1 · Mốc M2): Vá Scope Lock, MCP Graceful Fallback, UPSERT_API, Rate Limit 429, Wildcard *.qltn.vn & Trần Mode 5 64K"
okrs: [OKR-1, OKR-2, OKR-3]
invariants: [INV-1, INV-2, INV-3, INV-4, INV-5, INV-6]
sources:
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md
  - _bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md
  - _bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation-retrospective.md
  - docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md
  - AGENTS.md
  - web/AGENTS.md
companions:
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md
after: []
refined: true
risk: high
status: in-progress
---

# PACK-1B (Giai đoạn 1 · Mốc M2): Vá Scope Lock, MCP Graceful Fallback, UPSERT_API, Rate Limit 429, Wildcard *.qltn.vn & Trần Mode 5 64K

## Description

Thực thi trọn gói **Tiểu gói `PACK-1B` (Mốc M2)** trên `d:\PROJECTS\RagFlowMaster` nối tiếp nền móng `RFX-1` của `PACK-1A` (`f91a70d42`), gồm 5 hạng mục bảo mật & chịu lỗi cốt lõi được cô lập trong các gói extension `internal/ext/{scope,sync,gateway,mcp}/`, `internal/router/custom_routes.go` và `web/src/ext/` (mỗi tệp xương sống upstream chỉ sửa `<= 15` dòng hook, `0` file `internal/migration/v000*.go`, `0` dòng sửa `floating-chat-widget.tsx`):

1. **Vá `withAgentEnforcedDocScope` (`internal/ext/scope/` + thin hook `agent.go`):** Nạp khóa phạm vi server-side từ Canvas DSL vào `root`, cấm `userInput` ghi đè/nới rộng, fallback thu thập `dataset_ids` từ components và fail-closed khi `strict_metadata_scope` không khớp.
2. **Bọc `MCP Graceful Fallback` & xử lý `401 TOKEN_EXPIRED` (`internal/ext/mcp/`, `web/src/ext/mcp-auth-bridge.ts`):** Phân loại mã lỗi chuẩn `CONTRACT-01 v1.1.0`, chuyển lỗi timeout/5xx/503/429/403/`isError=true` thành tool-text có cấu trúc đã redact (0 crash Eino `ToolsNode`), phát SSE `mcp_auth_expired` / `mcp_auth_cleared`, bypass T0 Cache khi có runtime auth, và nối reactive refresh tối đa 1 replay/turn trên Frontend.
3. **Mở cổng `UPSERT_API` Idempotent (`internal/ext/sync/` + `custom_routes.go`):** `PUT/DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key` tái sử dụng bảng `external_document_sync_map` từ `PACK-1A`, hội tụ định danh với `RestAPIConnector` (`DocumentIDResolver`) để đạt `0%` trùng lặp chunk.
4. **Rate Limiting `429` & Wildcard Origin `https://*.qltn.vn` (`internal/ext/gateway/` + đồng bộ FE):** Token-bucket Kvrocks + fallback in-memory bảo vệ 3 tuyến completion công cộng (`HTTP 429` + `Retry-After`, mặc định `60 RPM`, burst `20`), nâng trần `20 -> 500` origins, khớp single-label subdomain, áp đồng bộ cho Chatbot, Agentbot và CORS.
5. **Trần Mode 5 `64_000` & Mock Faults (`agentic_pipeline.go`, `tools/local-ai-hub/main.go`):** Hạ mặc định `defaultAgenticTokenBudget` từ `500_000` về `64_000` và bổ sung giả lập `401 TOKEN_EXPIRED`, `401 CREDENTIAL_REVOKED`, `403`, `429`, `503`, `timeout 12s`, `isError=true` giữ nguyên tương thích `GATE-09`.

## Outcome

Đầu Não nhận được PR `PACK-1B` và `RETURN_EVIDENCE_BUNDLE_PACK1B.md` tuân thủ tuyệt đối chuẩn `RFX-1`, vượt qua toàn bộ Go CGO unit suite, Frontend diff-scoped checks + build, `GATE-01..09` không hồi quy và đủ 6 kịch bản kiểm chứng sống trên Docker Desktop `:3060` + `ragflow-local-ai-hub :18000`, sẵn sàng ghép 4-Stack Mesh tại Mốc M3.

## OKRs

| ID | Measure | Baseline | Passable | Good | Excellent | How Measured | Owning Stories |
| --- | --- | --- | --- | --- | --- | --- | --- |
| OKR-1 | Bảo mật Scope Lock, chịu lỗi MCP, Rate Limit `429` & Wildcard `*.qltn.vn` | `RunAgent` thiếu nạp DSL scope & bị `userInput` đè; `MCPToolAdapter` crash khi lỗi/timeout/`isError`; thiếu `429` & `enforceWidgetOrigin` trên Chatbot; cap `20` origin | Vá kín 3 lỗ hổng scope, `0` Eino crash với timeout/5xx/503/`isError`, `429` + `Retry-After`, single-label `*.qltn.vn` tới `500` origin | Đồng bộ đầy đủ FE `RAGFLOW_WIDGET_AUTH_EXPIRED` (1 replay/turn), `RAGFLOW_WIDGET_AUTH_CLEARED`, CORS & `embed-dialog`, bypass T0 Cache | `0` rò token trong tool-text/SSE/logs/DB, `0` sửa `floating-chat-widget.tsx`, PASS đủ `SL-*`, `MCP-*`, `GW-*` | Go CGO unit tests, Jest bridge/origin tests, live probes `:3060` + `:18000` | S1, S3, S5, S6, S7 |
| OKR-2 | `UPSERT_API` Idempotent, trần Mode 5 `64_000` & Mock Hub `CONTRACT-01` | Chưa có route `PUT/DELETE .../external/:source_key`; `agentic_pipeline.go` mặc định `500_000`; `local-ai-hub` chưa giả lập fault `CONTRACT-01` | `PUT` `201 created` -> `200 unchanged` (`0` re-embed), `DELETE` `200` idempotent; Mode 5 `64_000`; mock `401/503/timeout12s` | Hội tụ khóa với `RestAPIConnector` (`connector2kb` + `DocumentIDResolver`), `auto_parse=false` vẫn xóa chunk cũ, metadata-only không re-embed | PASS `UP-01..08`, `M5-01..03`, `GATE-09` không hồi quy | `internal/ext/sync` tests, `tools/local-ai-hub` `go test`, live probes `:3060` + `:18000` | S2, S4, S7 |
| OKR-3 | Tuân thủ `RFX-1` & Bằng chứng sống Mốc M2 (`:3060` + `:18000`) | Baseline `PACK-1A` (`f91a70d42`), `0` vi phạm `RFX-02`, invasive ratio `78.2%` | `0` file `internal/migration/v000*.go`, spine hooks `<= 15` dòng, backup MySQL `backup_pre_pack1b.sql` | PASS `./build.sh --test ./internal/...`, `--help` exit `0`, FE diff-scoped + `npm run build`, `GATE-01..09` | Nộp nguyên văn `RETURN_EVIDENCE_BUNDLE_PACK1B.md` đủ 5 mục `SPEC.md §3` + khóa `vite.config.ts` (`AI-RETRO-02`) | `audit_upstream_delta.ps1 -SkipFetch`, `git diff --numstat`, Docker `:3060`/`:18000`, Evidence Bundle | S1, S2, S3, S4, S5, S6, S7 |

## Invariants

- **INV-1 — zero-custom-migration-slot:** The repository shall contain zero custom files in `internal/migration/v000*.go` and reuse `external_document_sync_map` from `internal/ext/schema/ensure.go`.
- **INV-2 — rfx1-thin-seam-boundary:** PACK-1B shall isolate new code under `internal/ext/`, `*_custom.go`, `custom_routes.go`, and `web/src/ext/`, keeping spine hooks at most 15 lines.
- **INV-3 — zero-token-leak-and-no-widget-v2:** The server and bridge shall never log, persist, or T0-cache `X-MCP-Authorization` tokens while leaving `floating-chat-widget.tsx` untouched.
- **INV-4 — gorm-explicit-binding:** New GORM queries on string identifiers shall bind parameters explicitly using `Where("id = ?", id)` or named column clauses.
- **INV-5 — preserve-nine-custom-clusters:** PACK-1B shall preserve `@/ee` alias resolution, `GATE-01..09`, and all nine existing custom clusters without regression.
- **INV-6 — mandatory-backup-and-live-m2:** Before deploying PACK-1B to Docker `:3060`, the run shall back up MySQL `rag_flow` and execute all six live scenarios.

## Requirements

- **REQ-01 (OKR-1) — server-dsl-scope-loading:** WHEN `RunAgent` builds `root`, the server shall load server-side `locked_doc_ids`, `locked_meta_data_filter`, `strict_metadata_scope`, and fallback canvas dataset IDs from DSL.
- **REQ-02 (OKR-1) — block-client-scope-override:** WHEN server locks, `strict_metadata_scope`, or public `embed_web` apply, `withAgentEnforcedDocScope` shall ignore `userInput` scope keys and fail closed on empty strict matches.
- **REQ-03 (OKR-2) — external-document-upsert:** WHEN a caller invokes `PUT /api/v1/datasets/:dataset_id/documents/external/:source_key`, the server shall enforce update ACL, map sync keys with `RestAPIConnector` coexistence, and return `201` or `200`.
- **REQ-04 (OKR-2) — external-document-delete:** WHEN a caller invokes `DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key`, the server shall enforce delete ACL, purge matched assets, and return HTTP `200` idempotently.
- **REQ-05 (OKR-1) — public-completion-rate-limit:** WHEN public requests to chatbot, agentbot, or OpenAI completion routes exceed configured token-bucket limits, the gateway shall return HTTP `429` with `Retry-After`.
- **REQ-06 (OKR-1) — wildcard-origin-and-chatbot-parity:** The gateway shall permit up to `500` origins with single-label `https://*.qltn.vn` wildcards and enforce origin checks across Chatbot, Agentbot, and CORS.
- **REQ-07 (OKR-2) — mode5-token-budget-64k:** WHEN `RAGFLOW_AGENTIC_TOKEN_BUDGET` is unset, `agentic_pipeline.go` shall enforce a default budget of `64_000` tokens while keeping environment overrides intact.
- **REQ-08 (OKR-2) — local-ai-hub-fault-mocks:** `tools/local-ai-hub/main.go` shall simulate `401 TOKEN_EXPIRED`, `401 CREDENTIAL_REVOKED`, `403`, `429`, `503`, `12s` timeout, and `isError=true` faults without breaking `GATE-09`.
- **REQ-09 (OKR-1) — mcp-fallback-and-redaction:** WHEN an outbound MCP call fails with timeout, `5xx`, `503`, `429`, `403`, or `isError=true`, `MCPToolAdapter` shall return redacted text with `nil` error.
- **REQ-10 (OKR-1) — mcp-401-sse-t0-and-local-http:** WHEN dynamic MCP returns `401`, the server shall emit typed SSE auth events, bypass T0 cache, and gate local `http://` headers.
- **REQ-11 (OKR-1) — frontend-reactive-auth-bridge:** WHEN SSE emits `mcp_auth_expired`, the frontend bridge shall post `RAGFLOW_WIDGET_AUTH_EXPIRED`, wait up to `4s` for `SET_AUTH`, and replay at most once per turn.
- **REQ-12 (OKR-1) — frontend-wildcard-origin-and-cap:** `origin-matcher.ts`, `use-dynamic-mcp-auth-bridge.ts`, and `embed-dialog/index.tsx` shall enforce single-label wildcards up to `500` origins and verify `vite.config.ts` alias precedence.
- **REQ-13 (OKR-3) — live-docker-m2-verification:** WHEN PACK-1B deploys to Docker `:3060` and `local-ai-hub :18000`, live probes shall verify all six `SPEC.md` scenarios and zero regression across `GATE-01..09`.
- **REQ-14 (OKR-3) — pack1b-return-evidence-bundle:** WHEN PACK-1B verification completes, the run shall write `RETURN_EVIDENCE_BUNDLE_PACK1B.md` containing verbatim all five mandatory evidence sections from `SPEC.md`.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Wave 1 (`PACK-1B`): Vá `withAgentEnforcedDocScope` trong `internal/ext/scope/` + thin hook `agent.go` | REQ-01, REQ-02 | INV-2, INV-5 | OKR-1, OKR-3 |
| **S2** | Wave 1 (`PACK-1B`): Mở `UPSERT_API` idempotent (`internal/ext/sync/` + `custom_routes.go`) | REQ-03, REQ-04 | INV-1, INV-2, INV-4, INV-5 | OKR-2, OKR-3 |
| **S3** | Wave 1 (`PACK-1B`): Gateway Rate Limit `429` & Wildcard `*.qltn.vn` (`internal/ext/gateway/` + thin hooks) | REQ-05, REQ-06 | INV-2, INV-5 | OKR-1, OKR-3 |
| **S4** | Wave 1 (`PACK-1B`): Hạ trần Mode 5 `64_000` & mở rộng mock fault `local-ai-hub` | REQ-07, REQ-08 | INV-2, INV-5 | OKR-2, OKR-3 |
| **S5** | Wave 2 (`PACK-1B`, `after: [1]`): MCP Fallback, `401` SSE, bypass T0 Cache & cổng local `http://` | REQ-09, REQ-10 | INV-2, INV-3, INV-5 | OKR-1, OKR-3 |
| **S6** | Wave 2 (`PACK-1B`, `after: [3]`): Frontend Auth Bridge reactive + Wildcard Origin + `embed-dialog` 500 + `AI-RETRO-02` | REQ-11, REQ-12 | INV-2, INV-3, INV-5 | OKR-1, OKR-3 |
| **S7** | Wave 3 (`LIVE GATE M2`, `after: [1..6]`): Backup MySQL, Full Build/Test, Deploy `:3060`/`:18000`, `GATE-01..09` & Return Evidence Bundle | REQ-13, REQ-14 | INV-1, INV-2, INV-3, INV-4, INV-5, INV-6 | OKR-1, OKR-2, OKR-3 |

## Done when

- `audit_upstream_delta.ps1 -SkipFetch` báo `RFX-02 custom slot violations : 0` (`INV-1`), `git diff --numstat` xác nhận code mới nằm gọn trong `internal/ext/`, `*_custom.go`, `custom_routes.go`, `web/src/ext/` và spine hooks `<= 15` dòng (`INV-2`), `0` dòng sửa `web/src/components/floating-chat-widget.tsx` (`INV-3`).
- Full Go CGO unit suite (`./build.sh --test ./internal/...` trên `ragflow-go-builder:wave6`), `tools/local-ai-hub` `go test ./...`, `/ragflow/bin/ragflow_server --help` (exit `0`, `0` panic), cùng Frontend diff-scoped `oxfmt --check`, `oxlint`, `tsc` (`0` lỗi mới trên tệp chạm), Jest mục tiêu (bao gồm `vite.config.ts` alias precedence `AI-RETRO-02`) và `npm run build` (`exit 0`) đều PASS.
- Đã sao lưu live MySQL `.bmad-loop/cache/backup_pre_pack1b.sql`, rebuild và deploy `dungnt118/freepbx:ragflow` (`:3060`) và `ragflow-local-ai-hub:local` (`:18000`), xác nhận `GATE-01..09` không hồi quy và đủ 6 kịch bản kiểm chứng sống `SPEC.md §3.4` đều PASS (`INV-5`, `INV-6`).
- Tệp `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` nộp nguyên văn đủ 5 mục bằng chứng bắt buộc tại `SPEC.md §3`.

## Boundaries

- Non-goal: Không nâng cấp UI Widget v2 (`web/src/components/floating-chat-widget.tsx` — thuộc Giai đoạn 2).
- Non-goal: Không sửa `internal/ext/schema/ensure.go` hoặc `internal/migration/v000*.go` (`external_document_sync_map` từ `PACK-1A` đã đủ 10/10 cột + `idx_ext_doc_sync_key`).
- Non-goal: Không sửa `internal/service/chat.go:338` để tự thừa kế `user_tenant.rerank_id` (Rerank + failover degrade-to-RRF đã hoạt động & được kiểm chứng qua `GATE-09`).
- Non-goal: Không tự ý sửa 68 lỗi `tsc` tiền nhiệm hoặc 23/312 Jest suites lỗi tiền nhiệm ngoài phạm vi `PACK-1B` trên `web/` (chỉ áp cổng diff-scoped + full `npm run build`).
- Non-goal: Không thêm mã Python, không sửa `portainer-stack.yaml` / `portainer.env`, không sửa `_bmad/config.toml` hay sổ cái liên kho `_bmad-output/program-phase1-ecosystem-foundation/tickets/tickets.toml`.

## References

- spec — `_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md`, sections 1, 2 (PACK-1B), 3
- contract — `_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md`, sections 3–5 (v1.1.0)
- contract — `_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md`, section 2
- checklist — `_bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md`, section 1
- retro — `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation-retrospective.md`, Action Items `AI-RETRO-01..06`
- rules — `AGENTS.md`, `web/AGENTS.md`, `_bmad/custom/rules.toml`

## Notes

- Decision: Trong `internal/mcp/client/mcp_call.go:108-114`, cho phép gửi credential header qua cleartext `http://` CHỈ KHI `opts.AllowPrivateHosts && !opts.RequireHTTPS` (phục vụ test Local Docker `:18000` & QLTN local `:5050`); môi trường Production (`AllowPrivateHosts=false` hoặc `RequireHTTPS=true`) giữ chặn cứng HTTPS 100% (2026-12-30).
- Decision: Scope Lock bỏ qua hoàn toàn `locked_doc_ids` / `locked_meta_data_filter` / `strict_metadata_scope` từ `userInput` khi Canvas có server lock, `strict_metadata_scope=true`, hoặc request qua `embed_web` (`/agentbots/`); tự thu thập fallback `dataset_ids` từ Canvas components và fail-closed `[]string{}` khi rỗng ở chế độ strict. Wildcard `https://*.qltn.vn` chỉ khớp single-label DNS subdomain (`^[a-z0-9-]+$`), không khớp apex hay multi-label `a.b.qltn.vn`, trần `500` origins, đồng bộ Chatbot + Agentbot + CORS. `UPSERT_API` khi chỉ đổi `meta_fields` thì gọi `SetDocumentMetadata` (0 re-embed), khi đổi nội dung thì luôn xóa chunk cũ kể cả `auto_parse=false`, và `connector_id` bắt buộc xác minh liên kết `connector2kb` + hội tụ ID qua `RestAPIConnector` `DocumentIDResolver` (2026-12-30).
- Decision: Frontend `401 TOKEN_EXPIRED` phát `RAGFLOW_WIDGET_AUTH_EXPIRED` lên Parent đã xác thực origin cụ thể, chờ `RAGFLOW_WIDGET_SET_AUTH` tối đa `4s` và replay tối đa `1` lần/turn (nếu timeout thì giữ nguyên câu trả lời KB fallback); phát `RAGFLOW_WIDGET_AUTH_CLEARED` khi nhận `mcp_auth_cleared` hoặc `CLEAR_AUTH` (giữ `AUTH_ACK` tương thích ngược); giữ `0` dòng sửa `floating-chat-widget.tsx`. Giữ nguyên `chat.go:338` (`rerank_id` đã live qua `GATE-09`), chỉ hạ `defaultAgenticTokenBudget` `500_000 -> 64_000` tại `agentic_pipeline.go:76` và nâng cấp `tools/local-ai-hub/main.go` (2026-12-30).
- Decision: Tổ chức thành Standalone Epic `epic-pack-1b-security-resilience-upsert` gồm 7 Stories / 3 Waves; Rate Limit mặc định `60 RPM`, burst `20` (override qua `RAGFLOW_PUBLIC_RATE_LIMIT_*`, Kvrocks `EvalTokenBucketStrict` + bounded in-memory fallback, key `route_group + resource_id + c.ClientIP()`); đưa `AI-RETRO-02` (kiểm tra thứ tự alias `vite.config.ts` trong `ext-seam-boundary.test.ts`) vào S6; gộp 2 file M1 dirty (`RETURN_EVIDENCE_AUDIT_CHECKLIST.md`, `control-center-phase1.html`) vào commit baseline sạch sau khi user duyệt Bước 1.6; áp cổng FE diff-scoped `oxfmt`/`oxlint`/`tsc` (`0` lỗi mới trên tệp chạm) + Jest mục tiêu + full `npm run build` (`exit 0`) do baseline repo có sẵn 68 lỗi `tsc` ngoài phạm vi `PACK-1B` (2026-12-30).
- Hợp đồng SSE dùng chung giữa S5 (BE) và S6 (FE): `event: "mcp_auth_expired"` | `"mcp_auth_cleared"`, payload JSON `{"error_code": "<ALLOWLIST_CODE>", "tool": "<tool_name>"}` (tuyệt đối không đính kèm token hay raw response body).
