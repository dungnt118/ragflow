# Gói Đặc Tả Bàn Giao Kỹ Thuật (Cross-Repo Handoff Spec) — EvidenceAtlas (`Giai đoạn 1 · Luồng 1`)

- **Dự án đích thực thi:** `e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS` (`atlas.demego.vn`)
- **Phiên Đầu não điều phối & thẩm định:** `d:\PROJECTS\RagFlowMaster` (Epic: `epic-phase1-atlas-dagflow-docgen-sync`)
- **Phạm vi bàn giao:** Story 1 (`P1-REQ-01..03`) & Story 2 (`P1-REQ-04..06`) — 100% thuộc `[🤖 AI-CODING]` trên kho `EVIDENCE-ATLAS`.
- **Chuẩn bắt buộc phải tuân thủ tại `EVIDENCE-ATLAS`:** `AGENTS.md`, `EDSEA-CHARTER-2026-V1`, `D1–D11` (Zero-Hardcode), `AD-10` (`packages/contracts` `deletions === 0`), append-only migrations (không sửa `001..115`), và kiểm chứng `atlas-human-uat-like` trên cụm Docker Desktop chính duy nhất `http://localhost:3071` kèm `collect-defect-radar = 0`.

---

## 1. Bối Cảnh & 5 Ràng Buộc Bất Biến (Đọc Trước Khi Viết Code)

1. **KHÔNG ĐƯỢC BÍT `?status=DRAFT|ALL` (`INV-1`):**
   - Việc `GET /api/v1/project/documents` cho phép client truyền `?status=DRAFT` hoặc `?status=ALL` là **chủ đích thiết kế** để phục vụ nhiều hệ tính năng khác trên nền tảng.
   - **Cấm** khóa hoặc trả `403` với `?status=DRAFT|ALL`. Giữ nguyên mặc định `status = 'APPROVED'`; phía DagFlow (`RestAPIConnector`) sẽ chủ động truyền `?status=APPROVED`.
2. **URL MEDIA PHẢI TẤT ĐỊNH THEO REVISION (`INV-2`):**
   - `RestAPIConnector` của DagFlow tính `Fingerprint = contentFingerprint(blob)` trên toàn bộ `content_markdown` (`RagFlowMaster/internal/syncer/connector/rest_api.go:1828`).
   - **Cấm** nhúng timestamp hết hạn động (`?exp=now+15m`) vào URL ảnh/video trong `content_markdown` vì mỗi lần gọi Feed sẽ đổi chữ ký, làm lệch Fingerprint và kích hoạt re-embed + re-Wiki vô ích.
   - Bắt buộc dùng **Deterministic Revision-Bound HMAC Token** (`?rev=<revisionId>&sig=<hmacSha256>`), bất biến 100% khi `(projectId, revisionId, artifactId)` không đổi, nhưng **tự động thu hồi tức thì (`403/404`)** ở phía server khi tài liệu bị Archive, hạ về Draft, Soft-Delete hoặc lên revision mới.
3. **PHÂN TÁCH CƠ CHẾ ẢNH VS VIDEO ĐÚNG CHUẨN RAGFLOW (`INV-3`):**
   - **Ảnh (`.png`/`.jpg`/`.jpeg`/`.webp`/`.gif`):** RAGFlow `MarkdownParser` tự tải bytes về lưu vĩnh viễn trong MinIO của RAGFlow (`img_id = <kb_id>-<chunk_id>`) rồi xóa URL gốc khỏi text chunk, nhưng **mỗi paragraph chỉ giữ 1 `img_id` đầu tiên** (`findBlockImage`). Do đó, **mỗi ảnh phải được cô lập trên 1 paragraph riêng có `\n\n` trước và sau**.
   - **Video (`.mp4`/`.webm`):** RAGFlow **0% hỗ trợ parse/lưu trữ video** (`maybeDispatchVideo` trả lỗi cứng) và sanitizer chặn `<video>`. Hiện EvidenceAtlas đang chèn video dạng ảnh `![caption](/api/admin/.../video.mp4)` (`docgen-conversational-orchestrator.ts:3931`). Khi xuất ra Feed 1, **bắt buộc đổi sang hyperlink Markdown `[▶ ${caption}](https://...)` KHÔNG có dấu `!` phía trước**, và endpoint `/api/v1/public-media/...` phải hỗ trợ **`Range: bytes=...` (`206 Partial Content`)**.
4. **APPEND-ONLY MIGRATION & CONTRACTS (`INV-5`):**
   - Migration mới nhất hiện tại là `db/migrations/115_ai_gateway_model_health_cache.sql`. Mọi thay đổi DB cho gói này phải đặt ở **`db/migrations/116_document_soft_delete_and_feed_sync_indexes.sql`** (idempotent, cấm sửa `001..115`).
   - Nếu bổ sung DTO/kiểu dùng chung trong `packages/contracts/src/`, tạo submodule lá và append export (`git diff --numstat -- packages/contracts` bắt buộc `deletions === 0`).
5. **ZERO-HARDCODE (`D1–D11`):** Không hardcode `project_id`, `doc_id`, domain cứng (`atlas.demego.vn` phải lấy từ `resolvePublicRequestOrigin(req)`), hay chuỗi secret cố định.

---

## 2. Đặc Tả Kỹ Thuật Chi Tiết Từng Hạng Mục

### Phần A — Nâng Cấp Pull Feed 1 (`Story 1`: `P1-REQ-01..03`)

**File trọng tâm:**
- `apps/server/src/index.ts` (hàm `handlePublicListDocuments` quanh dòng `13375-13566`)
- `apps/admin/src/components/IntegrationApiDocDrawer.tsx` (quanh dòng `105-198`)

**Yêu cầu cụ thể:**
1. **Giữ nguyên tương thích ngược:**
   - Mặc định `status = 'APPROVED'`, tiếp tục hỗ trợ `?status=DRAFT`, `?status=ALL`, `?status=APPROVED,ARCHIVED` và phân trang cũ `?page=&limit=` khi không truyền `cursor` / `pagination=cursor`.
   - Mọi truy vấn `documents` lọc cứng `d.deleted_at IS NULL`.
2. **Hỗ trợ Keyset Cursor Pagination (`?pagination=cursor` hoặc `?cursor=<token>`):**
   - Định dạng `cursor`: `base64url(JSON.stringify({ u: isoTimestamp, id: documentId }))`.
   - Validate chặt `cursor`: nếu decode lỗi, thiếu `u`/`id` hoặc `u` không phải ngày hợp lệ → trả HTTP **`400`** với code **`INVALID_CURSOR`**.
   - Sắp xếp tăng dần ổn định: `ORDER BY d.updated_at ASC, d.document_id ASC`.
   - Khi có `cursor`: thêm điều kiện `(d.updated_at, d.document_id) > ($cursorTs::timestamptz, $cursorId::text)`.
   - Truy vấn `LIMIT (limit + 1)`: nếu có hơn `limit` bản ghi → `has_more = true`, cắt về `limit` bản ghi, sinh `next_cursor` từ phần tử cuối; ngược lại `has_more = false`, `next_cursor = null`.
   - Khi dùng chế độ `page` cũ: vẫn trả `next_cursor: null` để schema envelope nhất quán.
3. **Tham số lọc Drift tùy chọn (`?exclude_breaking_drift=true`):**
   - Mặc định `false` (tương thích ngược). Khi `true` (`'1'`, `'true'`): thêm điều kiện `UPPER(COALESCE(d.stale_severity, 'FRESH')) <> 'BREAKING_DRIFT'`.
4. **Bổ sung trường trên `items[]` & HTTP `ETag`:**
   - SELECT thêm từ `document_revisions r` và `documents d`:
     - `canonical_digest: r.canonical_digest ?? null`
     - `revision_number: Number(r.revision_number ?? 1)`
     - `stale_severity: String(d.stale_severity ?? 'FRESH')`
   - Tính `ETag = W/"<sha256_hex_32>"` từ `(effectiveProjectId, statusParam, excludeBreakingDrift, paginationMode, cursor, page, limit, items.map(i => [i.document_id, i.revision_id, i.canonical_digest, i.updated_at]))`.
   - Trả header `ETag` trên response `200`. Nếu `req.headers['if-none-match'] === etag` → trả ngay **`304 Not Modified`** (không cần gửi body, vẫn giữ header `ETag`).
5. **Cập nhật hướng dẫn UI (`IntegrationApiDocDrawer.tsx`):**
   - Cập nhật `ragflowConfigRows` và `curlListDocuments` khớp 100% hợp đồng mới:
     - `Query Params`: `status=APPROVED`, `exclude_breaking_drift=true`, `pagination=cursor`, `limit=50`
     - `Content Format` (`config.content_format`): **`markdown`** (nhấn mạnh không dùng `text`)
     - `Title Field` (`config.title_field`): `title`
     - `Content Fields` (`config.content_fields`): `content_markdown`
     - `Metadata Fields`: `logical_slug,doc_type,locale,role_scope,revision_id,revision_number,canonical_digest,stale_severity,web_url`
     - `Pagination Type`: `cursor` (`cursor_param: cursor`, `next_cursor_path: $.next_cursor`, `has_next_page_field: has_more`)
     - `Sync Deleted Files`: bật `OpenPrune`.

---

### Phần B — Deterministic Media Bridge & Soft-Delete Tombstone (`Story 2`: `P1-REQ-04..06`)

**File trọng tâm:**
- `db/migrations/116_document_soft_delete_and_feed_sync_indexes.sql` *(tạo mới)*
- `apps/server/src/public-media-bridge.ts` *(tạo mới — module tách sạch cho signing, markdown rewrite & HTTP serving)*
- `apps/server/src/index.ts` (đăng ký route `GET /api/v1/public-media/projects/:projectId/artifacts/:artifactFile`, route `GET /api/v1/project/documents/tombstones`, tích hợp rewrite vào `handlePublicListDocuments`, và đổi `DELETE /documents/:id` quanh dòng `11368-11400` sang soft-delete)
- `apps/server/src/artifact-store-service.ts` (sửa path thiếu route `/api/admin/projects/:pid/artifacts/:aid` quanh dòng `1334` về `/api/admin/projects/:pid/playground/browser-artifacts/:aid`)

**Yêu cầu cụ thể:**
1. **Migration `116_document_soft_delete_and_feed_sync_indexes.sql` (idempotent):**
   - Thêm cột `deleted_at TIMESTAMPTZ NULL`, `deleted_by VARCHAR(128) NULL` trên bảng `documents`.
   - Tạo index:
     - `idx_documents_feed_sync ON documents (project_id, lifecycle_status, updated_at ASC, document_id ASC) WHERE deleted_at IS NULL`
     - `idx_documents_tombstones ON documents (project_id, deleted_at DESC) WHERE deleted_at IS NOT NULL`
   - Rà soát mọi query `FROM documents` liên quan đến danh sách/đọc/public/MCP/search trong `apps/server/src/` để thêm `deleted_at IS NULL` (không làm tài liệu đã xóa sống lại trên UI hay Feed!).
2. **Soft-Delete & Tombstones Endpoint:**
   - `DELETE /api/admin/projects/:pid/documents/:id` (`index.ts:11368-11400`):
     - Giữ nguyên toàn bộ kiểm tra quyền C3 và chặn C5b (`assertHumanMutationNotExternalAgent` + `assertCognitiveScope`).
     - Đổi câu lệnh SQL sang:
       ```sql
       UPDATE documents
          SET deleted_at = NOW(),
              deleted_by = $3,
              lifecycle_status = 'ARCHIVED',
              updated_at = NOW()
        WHERE project_id = $1 AND document_id = $2 AND deleted_at IS NULL
       ```
     - Giữ nguyên ghi `outbox_events` (`action: 'DELETE'`), `removeDocumentFromKnowledgeIndex`, `invalidateProjectKnowledgeRamCache`, và `recordAuditEvent`.
   - Thêm `GET /api/v1/project/documents/tombstones` (và `/api/v1/projects/:projectId/documents/tombstones`) xác thực bằng `verifyMcpBearerAuth` + scope `guides:read`:
     - Nhận `?since=<ISO>` (tùy chọn) và `?limit=100` (max 500).
     - Trả danh sách các tài liệu thuộc `effectiveProjectId` có `deleted_at IS NOT NULL` hoặc `lifecycle_status = 'ARCHIVED'` (updated/deleted sau `since`), gồm `{ document_id, lifecycle_status, deleted_at, updated_at, reason: deleted_at ? 'DELETED' : 'ARCHIVED' }`.
3. **Deterministic Media Signing & Endpoint `GET /api/v1/public-media/projects/:projectId/artifacts/:artifactFile`:**
   - Route đặt **TRƯỚC** các guard Admin Session (tương tự `/api/public/embed/*`), không yêu cầu Cookie hay `X-API-KEY` để `fetchImage` của RAGFlow (GET ẩn danh) và trình duyệt khách hàng xem Video truy cập trực tiếp.
   - Secret ký: `process.env.ATLAS_MEDIA_SIGNING_SECRET?.trim()` hoặc dẫn xuất HMAC cố định từ master secret của `secretVault` (`HMAC-SHA256(masterKey, 'evidence-atlas:public-media:v1')`).
   - Chuỗi ký: `v1:${projectId}:${revisionId}:${artifactId}` (trong đó `artifactId` đã bỏ đuôi `.png/.jpg/.jpeg/.webp/.gif/.mp4/.webm/.vtt`).
   - So sánh `sig` bằng `crypto.timingSafeEqual` (so độ dài buffer trước khi gọi `timingSafeEqual` để tránh throw!).
   - Xác thực DB (chặn cứng rò dữ liệu chưa duyệt/đã gỡ):
     1. `SELECT * FROM browser_artifacts WHERE project_id = $1 AND artifact_id = $2` → phải tồn tại & `redaction_status === 'REDACTED_VERIFIED'` (nếu không → `403`).
     2. `SELECT d.document_id, r.content_markdown FROM documents d JOIN document_revisions r ON r.project_id = d.project_id AND r.revision_id = d.current_revision_id WHERE d.project_id = $1 AND d.current_revision_id = $2 AND d.lifecycle_status = 'APPROVED' AND d.deleted_at IS NULL LIMIT 1` → phải tồn tại và `content_markdown` của revision đó thực sự có tham chiếu `artifactId` (hoặc `pinned_assets` chứa `artifactId`), nếu không → `403 MEDIA_REVOKED_OR_UNPUBLISHED`.
   - Đọc bytes qua `readArtifactBytesFromStore(art)`, thiết lập `Content-Type` chuẩn (`image/png`, `video/mp4`, `video/webm`, `text/vtt`...), hỗ trợ đầy đủ **`Range: bytes=start-end` → `206 Partial Content`** + `Accept-Ranges: bytes` + `Cache-Control: public, max-age=300` + `X-Content-Type-Options: nosniff`.
4. **Hàm Rewrite Markdown (`rewriteCanonicalMarkdownForExternalFeed`):**
   - Áp dụng trên `content_markdown` trả ra ở `handlePublicListDocuments` (khi `row.lifecycle_status === 'APPROVED'` và có `revision_id`; với bản `DRAFT` giữ nguyên path nội bộ hoặc không cấp public-media token vì endpoint `/public-media` chỉ phục vụ bản `APPROVED`!).
   - Regex bắt sạch cả 2 dạng path nội bộ (có hoặc không có origin phía trước):
     `(?:https?:\/\/[^/\s)]+)?\/api\/admin\/projects\/([^/\s)]+)\/(?:playground\/browser-artifacts|artifacts)\/([^/?#\s)]+)`
   - **Với Video** (đuôi `.mp4` hoặc `.webm`):
     - Nếu đang ở cú pháp ảnh `![caption](<url>)` → thay thành `\n\n[▶ ${caption || 'Xem video hướng dẫn'}](${publicMediaUrl})\n\n` (tuyệt đối bỏ dấu `!`).
     - Nếu đang ở cú pháp link `[label](<url>)` → thay URL bên trong thành `${publicMediaUrl}`.
   - **Với Ảnh** (đuôi `.png`, `.jpg`, `.jpeg`, `.webp`, `.gif` hoặc không có đuôi → mặc định `.png`):
     - Thay `![alt](<url>)` → `\n\n![${alt}](${publicMediaUrl})\n\n` (chuẩn hóa tối đa 2 dòng trống `\n\n` để không tạo khoảng trắng thừa nhưng **bảo đảm 100% mỗi ảnh đứng riêng 1 paragraph** cho `findBlockImage` của RAGFlow).
   - **Kiểm tra tính bất biến:** Gọi `rewriteCanonicalMarkdownForExternalFeed` 2 lần trên cùng `(projectId, revisionId, markdown)` phải trả chuỗi giống nhau từng ký tự (`===`).

---

## 3. Yêu Cầu Kiểm Chứng & Định Dạng Bằng Chứng Bàn Giao Về Đầu Não (Return Evidence Bundle)

Trước khi báo hoàn thành, Agent `EVIDENCE-ATLAS` bắt buộc chạy triển khai cục bộ trên cụm Docker Desktop chính `:3071` (`atlas-human-uat-like`) và xuất **Return Evidence Bundle** theo đúng 7 mục sau để Đầu não (`RagFlowMaster`) thẩm định độc lập:

1. **Danh sách thay đổi Git (`git status --short` & `git diff --numstat`):** Xác nhận `db/migrations/001..115` `0` thay đổi; `packages/contracts` có `deletions === 0`.
2. **Kết quả Cổng Tĩnh & Kỷ luật:** Output thật của `npm run verify:disciplines` (`0` vi phạm), `npm run typecheck`, `npm run build`.
3. **Kết quả Unit/Integration Tests mới:** Tên file test + lệnh chạy + số case PASS/FAIL phủ đủ: `?status=DRAFT|ALL` vẫn 200, `?status=APPROVED&exclude_breaking_drift=true&pagination=cursor`, cursor lỗi → `400`, `If-None-Match` → `304`, rewrite đa ảnh tách `\n\n`, rewrite video bỏ `!`, tính bất biến SHA-256 của `content_markdown`, `/public-media` (`200` ảnh, `206` video Range, `403` sai chữ ký / chưa redact / bài đã archive hoặc soft-delete), migration `116` idempotent 2 lần.
4. **Bằng chứng Live trên `:3071`:**
   - Output `curl` của `GET /api/v1/project/documents?status=APPROVED&exclude_breaking_drift=true&pagination=cursor&limit=2` (trang 1 + trang 2 + `304`).
   - Output `curl` của `GET /api/v1/project/documents?status=DRAFT` (chứng minh không bị khóa).
   - Output `curl -I` ẩn danh (không Cookie, không `X-API-KEY`) vào 1 URL ảnh (trả `200 image/png`) và `curl -r 0-1023 -I` vào 1 URL video (trả `206 Partial Content`) + `curl -I` với chữ ký bị sửa 1 ký tự (trả `403`).
   - Hash SHA-256 của `content_markdown` ở 2 lần `curl` cách nhau ≥ 2 giây (bằng nhau 100%).
   - Test vòng đời Soft-Delete / Archive trên 1 bài test tạm (rồi khôi phục hoặc dùng bài test riêng): chứng minh biến mất khỏi `?status=APPROVED`, xuất hiện trên `/tombstones`, và URL `/public-media` cũ trả `403/404`.
5. **Defect Radar trên `:3071`:** Output `node .agents/skills/atlas-human-uat-like/scripts/uat-env-manager.mjs collect-defect-radar --since <iso>` = `0` lỗi ngoài phạm vi.
6. **Xác nhận UI:** `IntegrationApiDocDrawer.tsx` đã cập nhật đúng hướng dẫn `content_format: markdown` và `pagination_type: cursor`.
7. **Tóm tắt rủi ro còn lại / biến môi trường cần lưu ý (`ATLAS_MEDIA_SIGNING_SECRET`)** cho bước `[👤 HUMAN · H1]` tiếp theo.
