---
id: 2
type: story
title: "[AI-CODING · Hand off → EvidenceAtlas] Media Bridge Tất Định (Ảnh MinIO / Video Range 206) & Migration 116 Soft-Delete Tombstone"
parent: epic-phase1-atlas-dagflow-docgen-sync
covers: [P1-REQ-04, P1-REQ-05, P1-REQ-06]
okrs: []
invariants: [INV-2, INV-3, INV-4, INV-5]
context:
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/epic-phase1-atlas-dagflow-docgen-sync.md
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync.md
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/handoff-evidence-atlas/HANDOFF_SPEC_EVIDENCE_ATLAS_PHASE1.md
  - internal/parser/parser/markdown_parser.go
  - internal/parser/parser/fetch_image.go
  - internal/ingestion/component/image_uploader.go
  - internal/ingestion/component/media_dispatch.go
after: [1]
blocks: [3, 4]
refined: true
hitl: false
risk: high
plan_checkpoint: true
---

# [AI-CODING · Hand off → EvidenceAtlas] Media Bridge Tất Định (Ảnh MinIO / Video Range 206) & Migration 116 Soft-Delete Tombstone

## Description

Bàn giao cho phiên Agent tại kho `e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS` giải quyết 2 blocker lớn nhất của Luồng 1: (1) xây cầu phân phối Media công khai có chữ ký HMAC tất định theo `revision_id` để ảnh được RAGFlow tự tải vào MinIO (`img_id`, tách 1 ảnh/đoạn) còn Video giữ Origin Link dạng hyperlink có HTTP 206 Range streaming và tự thu hồi khi unpublish; (2) tạo migration `116` chuyển `DELETE` tài liệu sang soft-delete tombstone hỗ trợ `OpenPrune` và audit.

- **Chủ sở hữu duy nhất:** `[🤖 AI-CODING]` *(thực thi tại phiên Agent kho `EVIDENCE-ATLAS`, thẩm định bởi Đầu não `RagFlowMaster`)*.
- **Handoff:** After `[1]` | Blocks `[3, 4]`.

## Requirements (Atomic EARS)

- **P1-REQ-04a:** WHEN an anonymous HTTP client sends `GET /api/v1/public-media/projects/:projectId/artifacts/:artifactFile?rev=<revisionId>&sig=<hex>`, THE system SHALL verify `sig` with `crypto.timingSafeEqual` over `HMAC-SHA256(secret, "v1:${projectId}:${revisionId}:${artifactId}")`, verify `browser_artifacts.redaction_status = 'REDACTED_VERIFIED'`, and verify that an `APPROVED` non-deleted document in `projectId` currently points to `revisionId` before returning `200 OK` (or `206 Partial Content` with `Accept-Ranges: bytes` when `Range` header is present).
- **P1-REQ-04b:** IF `sig` is missing/invalid, the artifact is not `REDACTED_VERIFIED`, OR the linked document is archived, reverted to `DRAFT`, soft-deleted (`deleted_at IS NOT NULL`), or superseded to a newer revision without that artifact, THEN THE system SHALL reject with HTTP `403` or `404` without streaming bytes.
- **P1-REQ-04c:** THE system SHALL fix the broken relative path `/api/admin/projects/:pid/artifacts/:aid` emitted in `apps/server/src/artifact-store-service.ts:1334` to match the canonical artifact path convention.
- **P1-REQ-05a:** WHEN `handlePublicListDocuments` serializes `content_markdown`, THE system SHALL rewrite every internal image reference (`/api/admin/projects/:pid/(playground/browser-artifacts|artifacts)/:aid` for `.png/.jpg/.jpeg/.webp/.gif` or extensionless) into the deterministic absolute URL `${publicOrigin}/api/v1/public-media/projects/:pid/artifacts/:aid.png?rev=:rev&sig=:sig` AND SHALL isolate every `![alt](url)` image onto its own blank-line-separated paragraph (`\n\n![...](...)\n\n`).
- **P1-REQ-05b:** WHEN `handlePublicListDocuments` encounters an internal video reference (`![caption](/api/admin/.../:aid.(mp4|webm))` or `[label](/api/admin/.../:aid.(mp4|webm))`), THE system SHALL emit a Markdown hyperlink `[▶ ${caption}](${publicOrigin}/api/v1/public-media/projects/:pid/artifacts/:aid.<ext>?rev=:rev&sig=:sig)` with NO leading `!`, so RAGFlow preserves the clickable Origin Link verbatim.
- **P1-REQ-05c:** WHEN the same unchanged `APPROVED` revision is fetched twice in a row, THE system SHALL emit byte-identical `content_markdown` (`SHA-256` identical) so DagFlow `contentFingerprint(blob)` remains unchanged.
- **P1-REQ-06a:** THE system SHALL add append-only idempotent migration `db/migrations/116_document_soft_delete_and_feed_sync_indexes.sql` adding `deleted_at TIMESTAMPTZ`, `deleted_by VARCHAR(128)` on `documents` and partial indexes `idx_documents_feed_sync` & `idx_documents_tombstones`, WITHOUT modifying `db/migrations/001..115`.
- **P1-REQ-06b:** WHEN `DELETE /api/admin/projects/:pid/documents/:id` runs, THE system SHALL soft-delete (`SET deleted_at = NOW(), deleted_by = $user, lifecycle_status = 'ARCHIVED', updated_at = NOW()`), exclude `deleted_at IS NOT NULL` from all standard document list/get queries, keep internal Atlas RAG delete outbox intact, and expose `GET /api/v1/project/documents/tombstones?since=<ISO>` (API Key `guides:read`).

## Invariants & Boundaries

- Binding invariants: `INV-2`, `INV-3`, `INV-4`, `INV-5`.
- Must not change: Cấm sửa `db/migrations/001..115`; cấm dùng `exp=now+N` biến thiên trong URL ảnh/video; cấm hardcode secret/domain/project_id (`D1–D11`); giữ nguyên cổng chặn C5b (`403 AGENT_SELF_APPROVAL_FORBIDDEN`) trên `DELETE` tài liệu `APPROVED`.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| TC-P1-03a | `GET` ẩn danh ảnh Signed URL (đúng `sig` vs sai `sig` vs chưa `REDACTED_VERIFIED`) | Đúng `sig` → `200 image/png`; sai `sig` hoặc chưa redact → `403` | Unit + `curl` trên `:3071` |
| TC-P1-03b | `GET` ẩn danh video Signed URL với `Range: bytes=0-1023`; kiểm tra Markdown 2 ảnh liền nhau + 1 video | Video trả `206 Partial Content` + `Accept-Ranges: bytes`; Markdown tách `\n\n` từng ảnh và video có dạng `[▶ ...](https://...)` không dấu `!` | Unit + `curl` trên `:3071` |
| TC-P1-03c | Gọi Feed 1 hai lần cách nhau ≥ 2s trên cùng revision | `SHA-256(content_markdown)` giống nhau 100% | Integration test |
| TC-P1-04 | Chạy migration `116` 2 lần; soft-delete 1 bài `APPROVED` rồi gọi Feed 1, `/tombstones` và URL `/public-media/` cũ | Migration 0 lỗi; bài biến mất khỏi `?status=APPROVED`, hiện trên `/tombstones`, URL media cũ trả `403/404` | DB + API test trên `:3071` |

Verify: `npm run verify:disciplines` = 0; `npm run typecheck; npm run build` sạch; `collect-defect-radar = 0` trên `:3071`.

## References

- epic — `_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/epic-phase1-atlas-dagflow-docgen-sync.md` (`P1-REQ-04..06`)
- handoff — `_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/handoff-evidence-atlas/HANDOFF_SPEC_EVIDENCE_ATLAS_PHASE1.md`
