# Master Prompt Bàn Giao Cho Phiên Agent Phát Triển Tại Dự Án `EvidenceAtlas` (`Giai đoạn 1 · Luồng 1`)

> **Hướng dẫn cho Người dùng:** Mở một phiên Agent mới với thư mục làm việc tại `e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS`, sao chép nguyên văn khối prompt bên dưới và dán vào. Khi Agent đó hoàn thành và trả về **Return Evidence Bundle**, hãy dán/chuyển kết quả đó lại phiên Đầu não này (`RagFlowMaster`) để tôi kiểm tra chéo độc lập trước khi sang bước cấu hình `[H1]`.

---

```markdown
Bạn là Coding-Agent phụ trách thực thi **Giai đoạn 1 — Luồng 1 (Pull Feed 1, Deterministic Media Bridge Ảnh/Video & Soft-Delete Tombstone)** trực tiếp trong kho mã **EvidenceAtlas** (`e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS`) theo đặc tả bàn giao từ Phiên Đầu não điều phối (`RagFlowMaster`).

### 1. Tài liệu bắt buộc đọc đầy đủ trước khi lập kế hoạch hoặc sửa mã
1. Đọc toàn văn Đặc tả Kỹ thuật Bàn giao tại:
   `d:\PROJECTS\RagFlowMaster\_bmad-output\epic-phase1-atlas-dagflow-docgen-sync\handoff-evidence-atlas\HANDOFF_SPEC_EVIDENCE_ATLAS_PHASE1.md`
2. Đọc `AGENTS.md` và `.agents/skills/atlas-human-uat-like/SKILL.md` của kho `EVIDENCE-ATLAS` để tuân thủ tuyệt đối `EDSEA-CHARTER-2026-V1`, `D1–D11`, `AD-10`, và quy chuẩn kiểm chứng cụm Docker Desktop `:3071`.
3. Đọc trực tiếp các file hiện hành trước khi sửa:
   - `apps/server/src/index.ts` (vùng `handlePublicListDocuments` ~13375–13566, `browser-artifacts` ~8535–8612, `DELETE /documents/:id` ~11340–11401)
   - `apps/server/src/artifact-store-service.ts` (nhất là dòng ~1334 sinh path `/artifacts/:aid`)
   - `apps/server/src/public-origin-helper.ts`
   - `apps/admin/src/components/IntegrationApiDocDrawer.tsx` (~105–205)
   - `db/migrations/` (xác nhận migration mới nhất là `115_*`, chỉ tạo mới `116_document_soft_delete_and_feed_sync_indexes.sql`).

### 2. Phạm vi thực hiện bắt buộc (2 Story: P1-REQ-01 .. P1-REQ-06)
- **Story 1 — Nâng cấp Pull Feed 1 (`GET /api/v1/project/documents`):**
  - **RÀNG BUỘC CỨNG (`INV-1`):** TUYỆT ĐỐI KHÔNG chặn hay xóa `?status=DRAFT`, `?status=ALL` hay chế độ `?page=&limit=` cũ (đây là thiết kế có chủ đích cho nhiều tính năng khác; DagFlow sẽ tự truyền `?status=APPROVED`).
  - Bổ sung phân trang keyset cursor (`?pagination=cursor` hoặc `?cursor=<token>`) sắp xếp `ORDER BY d.updated_at ASC, d.document_id ASC`, trả `next_cursor` (`base64url` hoặc `null`) và `has_more` tương thích 100% với `RestAPIConnector` (`next_cursor_path: "$.next_cursor"`, `has_next_page_field: "has_more"`). Cursor hỏng trả HTTP `400 INVALID_CURSOR`.
  - Bổ sung `?exclude_breaking_drift=true` (mặc định `false`), bổ sung các trường `canonical_digest`, `revision_number`, `stale_severity` trên mỗi item, và hỗ trợ HTTP `ETag` + `If-None-Match` (`304 Not Modified`).
  - Cập nhật `apps/admin/src/components/IntegrationApiDocDrawer.tsx` theo đúng cấu hình DagFlow mới (`content_format: "markdown"`, `pagination_type: "cursor"`, `next_cursor_path: "$.next_cursor"`, `query_params: status=APPROVED&exclude_breaking_drift=true&pagination=cursor&limit=50`).

- **Story 2 — Deterministic Media Bridge (Ảnh vs Video) & Migration 116 Soft-Delete Tombstone:**
  - Tạo migration append-only idempotent `db/migrations/116_document_soft_delete_and_feed_sync_indexes.sql` thêm `deleted_at`, `deleted_by` trên `documents` + index `idx_documents_feed_sync`, `idx_documents_tombstones` (CẤM sửa `001..115`).
  - Chuyển `DELETE /api/admin/projects/:pid/documents/:id` sang soft-delete (`deleted_at = NOW()`, `lifecycle_status = 'ARCHIVED'`), giữ nguyên chốt C3/C5b và outbox xóa RAG nội bộ; lọc `deleted_at IS NULL` ở các truy vấn đọc chuẩn; mở thêm `GET /api/v1/project/documents/tombstones?since=<ISO>` (API Key `guides:read`).
  - Xây endpoint công khai có chữ ký `GET /api/v1/public-media/projects/:projectId/artifacts/:artifactFile?rev=<revisionId>&sig=<hex>`:
    - Chữ ký **tất định** `HMAC-SHA256(secret, "v1:${projectId}:${revisionId}:${artifactId}")` kiểm tra bằng `crypto.timingSafeEqual` (CẤM dùng `?exp=now+N` biến thiên làm thay đổi `content_markdown` giữa các lần sync!).
    - Xác thực DB: artifact tồn tại đúng project + `redaction_status = 'REDACTED_VERIFIED'` + tồn tại tài liệu `APPROVED` (`deleted_at IS NULL`) có `current_revision_id = rev` thực sự tham chiếu artifact này (nếu bài bị Archive/Draft/Delete → tự động trả `403/404`).
    - Hỗ trợ đầy đủ HTTP `Range` (`206 Partial Content` + `Accept-Ranges: bytes`) cho video `.mp4`/`.webm`.
  - Xây hàm `rewriteCanonicalMarkdownForExternalFeed` cho `handlePublicListDocuments` (áp dụng với tài liệu `APPROVED`):
    - **Ảnh (`.png/.jpg/.jpeg/.webp/.gif` hoặc không đuôi):** rewrite về URL tuyệt đối `/api/v1/public-media/...` và **cô lập mỗi ảnh trên 1 paragraph riêng có `\n\n` trước/sau** (vì RAGFlow `findBlockImage` chỉ lấy 1 `img_id`/block).
    - **Video (`.mp4/.webm`):** rewrite từ cú pháp ảnh `![caption](...mp4)` sang **hyperlink Markdown `[▶ ${caption}](https://.../api/v1/public-media/...mp4?rev=...&sig=...)` KHÔNG có dấu `!`** (vì RAGFlow không parse video và chặn `<video>`).
    - Sửa luôn path thiếu route `/api/admin/projects/:pid/artifacts/:aid` tại `artifact-store-service.ts:1334`.

### 3. Quy trình triển khai & Kiểm chứng bắt buộc
1. Viết đầy đủ unit/integration tests cho toàn bộ 6 yêu cầu (`P1-REQ-01..06`), bao gồm: bảo toàn `?status=DRAFT|ALL`, cursor nhiều trang + cursor lỗi `400`, `ETag`/`304`, rewrite đa ảnh + đổi cú pháp video, tính bất biến SHA-256 giữa 2 lần gọi liên tiếp, `/public-media` (`200` ảnh, `206` video Range, `403` sai chữ ký / chưa redact / sau archive-delete), migration `116` idempotent.
2. Chạy đầy đủ cổng kiểm soát:
   - `npm run verify:disciplines` (bắt buộc `0` vi phạm)
   - `npm run typecheck` và `npm run build`
   - `git diff --numstat -- packages/contracts` (bắt buộc `deletions === 0`)
3. Deploy và kiểm chứng thực tế trên cụm Docker Desktop chính `http://localhost:3071` theo `atlas-human-uat-like` + chạy `collect-defect-radar --since <iso>` (`0` lỗi ngoài phạm vi).

### 4. Đầu ra bắt buộc nộp lại cho Phiên Đầu não (Return Evidence Bundle)
Kết thúc phiên làm việc, trả về báo cáo **Return Evidence Bundle** gồm đủ 7 mục nguyên văn (không tóm tắt miệng):
1. `git status --short` & `git diff --numstat` (chứng minh `001..115` không đổi, `packages/contracts` `deletions === 0`).
2. Output thực tế của `npm run verify:disciplines`, `npm run typecheck`, `npm run build`.
3. Output chạy toàn bộ unit/integration test mới.
4. Output `curl` thực tế trên `:3071` cho: (a) `?status=APPROVED&exclude_breaking_drift=true&pagination=cursor&limit=2` (trang 1, trang 2, `304`); (b) `?status=DRAFT` trả `200`; (c) `curl -I` ẩn danh URL ảnh (`200`) & `curl -r 0-1023 -I` URL video (`206`) & sai chữ ký (`403`); (d) SHA-256 `content_markdown` ở 2 lần gọi liên tiếp khớp 100%; (e) Soft-delete/Archive 1 bài test tạm → biến mất khỏi `?status=APPROVED`, xuất hiện ở `/tombstones`, URL media cũ trả `403/404`.
5. Output `collect-defect-radar --since <iso>` trên `:3071`.
6. Xác nhận cập nhật `IntegrationApiDocDrawer.tsx`.
7. Ghi chú biến môi trường (`ATLAS_MEDIA_SIGNING_SECRET`) & điểm cần lưu ý cho bước `[H1]` trên DagFlow.
```
