---
id: 1
type: story
title: "[AI-CODING · Hand off → EvidenceAtlas] Nâng cấp Pull Feed 1 (Cursor, Digest, ETag, Drift Filter) & Giữ Nguyên Draft API"
parent: epic-phase1-atlas-dagflow-docgen-sync
covers: [P1-REQ-01, P1-REQ-02, P1-REQ-03]
okrs: []
invariants: [INV-1, INV-2, INV-4, INV-5]
context:
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/epic-phase1-atlas-dagflow-docgen-sync.md
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync.md
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/handoff-evidence-atlas/HANDOFF_SPEC_EVIDENCE_ATLAS_PHASE1.md
  - internal/syncer/connector/rest_api.go
after: []
blocks: [2, 3, 4]
refined: true
hitl: false
risk: medium
plan_checkpoint: true
---

# [AI-CODING · Hand off → EvidenceAtlas] Nâng cấp Pull Feed 1 (Cursor, Digest, ETag, Drift Filter) & Giữ Nguyên Draft API

## Description

Bàn giao cho phiên Agent phát triển tại kho `e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS` nâng cấp `GET /api/v1/project/documents` (và `/api/v1/projects/:projectId/documents`) đạt chuẩn đồng bộ gia tăng với DagFlow `RestAPIConnector` (keyset cursor ổn định, `canonical_digest`, HTTP `ETag`/`304`, tùy chọn lọc `BREAKING_DRIFT`, và cập nhật hướng dẫn UI), trong khi **bảo toàn tuyệt đối** tham số `?status=DRAFT|ALL` đang phục vụ các hệ tính năng khác của EvidenceAtlas.

- **Chủ sở hữu duy nhất:** `[🤖 AI-CODING]` *(thực thi tại phiên Agent kho `EVIDENCE-ATLAS`, thẩm định bởi Đầu não `RagFlowMaster`)*.
- **Handoff:** After `[]` | Blocks `[2, 3, 4]`.

## Requirements (Atomic EARS)

- **P1-REQ-01a:** WHEN a caller invokes `GET /api/v1/project/documents` without `status`, THE system SHALL default to `lifecycle_status = 'APPROVED'` AND SHALL continue supporting `?status=DRAFT`, `?status=ALL`, and comma-separated status lists without rejecting them.
- **P1-REQ-01b:** WHEN a caller invokes `GET /api/v1/project/documents` with legacy `?page=&limit=` and without `cursor` or `pagination=cursor`, THE system SHALL preserve backward-compatible `page/OFFSET` response fields (`project_id`, `total`, `page`, `limit`, `has_more`, `items`).
- **P1-REQ-02a:** WHEN a caller invokes `GET /api/v1/project/documents` with `?pagination=cursor` or `?cursor=<token>`, THE system SHALL order results deterministically by `d.updated_at ASC, d.document_id ASC` using keyset `(d.updated_at, d.document_id) > ($ts, $id)` and SHALL return `next_cursor` (base64url token or `null`) and `has_more` matching `RestAPIConnector` (`next_cursor_path: "$.next_cursor"`, `has_next_page_field: "has_more"`).
- **P1-REQ-02b:** IF `?cursor=<token>` is malformed or fails base64url/JSON/ISO timestamp validation, THEN THE system SHALL respond with HTTP `400` (`INVALID_CURSOR`) instead of falling back to page 1.
- **P1-REQ-02c:** WHEN `?exclude_breaking_drift=true` is supplied, THE system SHALL exclude rows where `UPPER(COALESCE(d.stale_severity, 'FRESH')) = 'BREAKING_DRIFT'`.
- **P1-REQ-02d:** THE system SHALL include `canonical_digest`, `revision_number`, and `stale_severity` on every element of `items[]`, SHALL emit a deterministic `ETag` header per page, and WHEN `If-None-Match` matches the computed `ETag`, SHALL return HTTP `304 Not Modified`.
- **P1-REQ-03:** THE system SHALL update `apps/admin/src/components/IntegrationApiDocDrawer.tsx` so the RAGFlow configuration table documents `query_params` (`status=APPROVED`, `exclude_breaking_drift=true`, `pagination=cursor`, `limit=50`), `content_format: "markdown"`, `content_fields: "content_markdown"`, `title_field: "title"`, and `pagination_type: "cursor"` (`cursor_param: "cursor"`, `next_cursor_path: "$.next_cursor"`).

## Invariants & Boundaries

- Binding invariants: `INV-1`, `INV-2`, `INV-4`, `INV-5`.
- Must not change: Không khóa hay từ chối `?status=DRAFT|ALL`; không xóa trường cũ trong JSON response; không vi phạm `AD-10` (`deletions === 0` trên `packages/contracts`).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| TC-P1-01 | `GET /api/v1/project/documents?status=DRAFT` và `?status=ALL` và `?status=APPROVED` | Cả 3 trả `200 OK`; `DRAFT` trả bản nháp; `APPROVED` chỉ trả bản duyệt chính thức | Integration test + `curl` trên `:3071` |
| TC-P1-02a | 5 bài `APPROVED` (1 bài `BREAKING_DRIFT`), gọi `?status=APPROVED&exclude_breaking_drift=true&pagination=cursor&limit=2` | 2 trang đủ 4 bài theo thứ tự `updated_at ASC, document_id ASC`, không trùng/sót, trang cuối `has_more: false, next_cursor: null`, có đủ `canonical_digest`/`revision_number` | Unit/API test |
| TC-P1-02b | Gửi `If-None-Match: <etag>` khớp & gửi `?cursor=broken_token` | `If-None-Match` trả `304`; cursor hỏng trả `400 INVALID_CURSOR` | Unit/API test |
| TC-P1-03 | Mở `IntegrationApiDocDrawer` trên `:3071` | Hiển thị đúng `content_format: markdown`, `pagination_type: cursor`, `next_cursor_path: $.next_cursor` | Build FE + UAT `:3071` |

Verify: `npm run verify:disciplines` = 0; `npm run typecheck; npm run build` sạch; `collect-defect-radar = 0` trên `:3071`.

## References

- epic — `_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/epic-phase1-atlas-dagflow-docgen-sync.md` (`P1-REQ-01..03`)
- handoff — `_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/handoff-evidence-atlas/HANDOFF_SPEC_EVIDENCE_ATLAS_PHASE1.md`
