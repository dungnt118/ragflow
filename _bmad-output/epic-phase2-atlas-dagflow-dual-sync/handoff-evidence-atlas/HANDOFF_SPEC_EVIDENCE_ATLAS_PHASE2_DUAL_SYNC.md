# Đặc Tả Kỹ Thuật Bàn Giao — Giai Đoạn 2: Dual-Sync (Push + Pull) & Pull Feed 2 Cho Kho `EvidenceAtlas`

> **Tài liệu này** dành cho Coding-Agent thực thi trực tiếp trong kho **`e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS`** (baseline HEAD `5f8a493`, migration mới nhất `127_e03_issue_destination_and_auto_push.sql`).
> **Mục tiêu:** Mở khóa đồng thời cả **PULL (Feed 2 cho Tri thức ngoài)** lẫn **PUSH (Outbox Push/Revoke thật sang RAGFlow/DagFlow)** — cho phép Admin linh hoạt chọn `PULL_ONLY`, `PUSH_ONLY`, hoặc `DUAL_PUSH_PULL` (chạy song song 0% trùng chunk) cho cả **DocGen** lẫn **External KB**.

---

## 1. Quy chuẩn bắt buộc & Bất biến (Invariants)

1. **Tuân thủ nội quy repo `EVIDENCE-ATLAS`:** `AGENTS.md`, `EDSEA-CHARTER-2026-V1`, `D1–D11`, `AD-10`, Zero-Hardcode principle, và `atlas-human-uat-like` (deploy & verify trực tiếp trên cụm Docker Desktop `:3071`).
2. **Migration append-only:** Chỉ tạo mới **`db/migrations/128_external_kb_feed2_and_dual_sync_destinations.sql`** (idempotent, chạy 2 lần 0 lỗi). **CẤM sửa `001..127`**. Tái tạo schema-manifest nếu gate repo yêu cầu.
3. **`packages/contracts`:** `deletions === 0` (`git diff --numstat -- packages/contracts` không được xóa dòng nào — chỉ bổ sung thêm kiểu/mã lỗi).
4. **`INV-1` (Giữ mở `?status=DRAFT|PENDING_REVIEW|ALL`):** Tuyệt đối KHÔNG khóa hay bỏ khả năng đọc `?status=DRAFT|PENDING_REVIEW|REJECTED|ARCHIVED|ALL` trên Feed 2 (mặc định là `status=APPROVED`). **CẤM** cấp signed media/file URL hoặc auto-push các bản ghi không phải `APPROVED`.
5. **Giữ nguyên C3 / C5b & Auto-Approval Gate:** Các thao tác duyệt/xuất bản/xóa tài liệu đã duyệt tiếp tục đi qua `assertC3ExternalKnowledgeAuthority` và `assertHumanMutationNotExternalAgent` hiện có.
6. **Zero Secret Leak:** `bearer_token` của `destinations` bắt buộc mã hóa qua `ConnectorSecretStore` (`destinations.secret_ref`). **CẤM** trả token plaintext trong bất kỳ API `GET` hay log nào — chỉ trả `has_secret: boolean` và `secret_masked` (VD: `ragflow-****abcd`).
7. **Tái dùng tối đa code có sẵn (Zero Duplicate):**
   - Tái dùng `redactPiiAndSecrets()` tại `apps/server/src/suggestion-vault-engine.ts:86`.
   - Tái dùng `rewriteCanonicalMarkdownForExternalFeed()` (đã có từ GĐ1) cho DocGen Push.
   - Tái dùng cơ chế `X-API-KEY` (`guides:read`), microsecond keyset cursor (`to_char`), `ETag`/`If-None-Match` (`304`) của Feed 1.
   - Tái dùng `ConnectorSecretStore` và `createPinnedSafeFetch` (chống SSRF).

---

## 2. Nhóm A — Pull Feed 2 Cho Kho Tri Thức Ngoài (`P2-REQ-01` .. `P2-REQ-03`)

### `P2-REQ-01` · Migration 128 & Vòng đời `external_knowledge_sources`
1. Bổ sung các cột idempotent (`ADD COLUMN IF NOT EXISTS`) trên `public.external_knowledge_sources`:
   - `deleted_at TIMESTAMPTZ NULL`
   - `deleted_by VARCHAR(128) NULL`
   - `sensitivity_level VARCHAR(32) NOT NULL DEFAULT 'internal'` *(giá trị hợp lệ: `public`, `internal`, `restricted`)*
   - `external_url TEXT NULL`
   - `locale VARCHAR(16) NOT NULL DEFAULT 'vi-VN'`
   - `source_origin VARCHAR(128) NULL`
   - `pii_redaction_enabled BOOLEAN NOT NULL DEFAULT TRUE`
   - `pii_scrubbed BOOLEAN NOT NULL DEFAULT FALSE`
2. Tạo 2 partial index idempotent:
   - `idx_ext_know_src_feed_sync` trên `(project_id, updated_at ASC, source_id ASC) WHERE approval_status = 'APPROVED' AND deleted_at IS NULL`
   - `idx_ext_know_src_tombstones` trên `(project_id, updated_at ASC, source_id ASC) WHERE deleted_at IS NOT NULL OR approval_status = 'ARCHIVED'`
3. Cập nhật `apps/server/src/external-knowledge-source-service.ts` và `apps/server/src/external-knowledge-source-routes.ts`:
   - Đọc/ghi đầy đủ `effective_from`, `effective_until`, `sensitivity_level`, `external_url`, `locale`, `source_origin`, `pii_redaction_enabled` ở `create`, `import`, `update`, và `list` (validate `effective_until >= effective_from` nếu cả hai khác `NULL`, trả HTTP `400 INVALID_REQUEST` nếu sai).
   - Chuyển `DELETE /api/admin/projects/:projectId/external-knowledge-sources/:sourceId` sang **soft-delete** (`deleted_at = NOW()`, `deleted_by = sess.userId`, `approval_status = 'ARCHIVED'`), vẫn giữ kiểm tra C3/C5b và gọi `purgeExternalKnowledgeSourceChunks` + kích hoạt Revoke Outbox (xem `P2-REQ-06`).
   - Lọc `deleted_at IS NULL` tại tất cả truy vấn đọc chuẩn (`listExternalKnowledgeSources`, `knowledge-index-service.ts` nếu có đọc `external_knowledge_sources`, `qa-bot-and-mcp-routes.ts`).
   - Cập nhật đồng bộ `ensureExternalKnowledgeSourcesSchemaOnDemand()` cho khớp migration 128.

### `P2-REQ-02` · Che PII tại nguồn (tái dùng `redactPiiAndSecrets`)
- Tại `external-knowledge-source-service.ts`, trong `sanitizeExternalKnowledgeText()` (hoặc wrapper nhận `{ pii_redaction_enabled?: boolean }`):
  - Nếu `pii_redaction_enabled !== false` (mặc định `true`): gọi **`redactPiiAndSecrets()`** từ `apps/server/src/suggestion-vault-engine.ts` để che SĐT/CCCD/email/secret trước khi lưu `content_markdown`, và gán `pii_scrubbed = true`.
  - Nếu caller chủ động đặt `pii_redaction_enabled = false`: không che PII và gán **`pii_scrubbed = false`** trung thực (tuyệt đối không giả cờ `true`).
  - Tính lại `content_sha256` trên văn bản **sau** khi xử lý sanitize/redact.
  - Khi xuất dữ liệu trên Feed 2 hoặc Push Outbox: nếu bản ghi cũ (trước migration 128) có `pii_redaction_enabled = true` nhưng `pii_scrubbed = false`, tự chạy `redactPiiAndSecrets()` trên nội dung trả ra và đánh dấu `pii_scrubbed: "true"` ở payload trả về.

### `P2-REQ-03` · Public Pull Feed 2 + Tombstones + Pull Status
1. Mở route công khai (`X-API-KEY` quyền `guides:read`, dùng chung helper auth Feed 1) tại `apps/server/src/index.ts`:
   - `GET /api/v1/project/external-knowledge-sources` và `GET /api/v1/projects/:projectId/external-knowledge-sources`
   - `GET /api/v1/project/external-knowledge-sources/tombstones?since=<ISO>` và `GET /api/v1/projects/:projectId/external-knowledge-sources/tombstones?since=<ISO>`
2. Query params của Feed 2:
   - `status`: mặc định `APPROVED`; hỗ trợ `DRAFT`, `PENDING_REVIEW`, `APPROVED`, `REJECTED`, `ARCHIVED`, `ALL` (giữ `INV-1`).
   - `active_only`: mặc định `true` khi `status=APPROVED` (`false` cho các status khác). Khi `true`, lọc thêm `(effective_from IS NULL OR effective_from <= NOW()) AND (effective_until IS NULL OR effective_until >= NOW())`.
   - `category`: lọc tùy chọn theo `category`.
   - `pagination=cursor`, `cursor=<base64url>` (microsecond keyset `ORDER BY updated_at ASC, source_id ASC`; cursor lỗi trả HTTP `400 INVALID_CURSOR`), vẫn hỗ trợ `?page=&limit=` cũ.
   - HTTP `ETag` + `If-None-Match` trả `304 Not Modified`.
3. Định dạng từng item (phẳng, khớp trực tiếp 8 trường Metadata Config của `DataSet 2` `071cc0d948074f2e86479feb37baecb1` trên DagFlow):
   ```json
   {
     "source_id": "eks_...",
     "title": "...",
     "content_markdown": "...",
     "content_sha256": "...",
     "category": "POLICY_PROCESS",
     "approval_status": "APPROVED",
     "effective_from": null,
     "effective_until": null,
     "source_type": "POLICY_PROCESS",
     "source_origin": "MANUAL",
     "role_scope": "bql,accountant",
     "locale": "vi-VN",
     "sensitivity_level": "internal",
     "pii_scrubbed": "true",
     "external_url": "",
     "updated_at": "2026-12-25T01:00:00.123456Z"
   }
   ```
   *(Trong đó `role_scope` nối chuỗi `applicable_roles.join(',') || 'all'`; `source_origin` lấy `source_origin || origin_kind`; `pii_scrubbed` là `'true'` hoặc `'false'` khớp enum `DS2`.)*
4. Mở rộng `GET /api/admin/projects/:projectId/destinations/pull-status` (hoặc thêm trường `external_knowledge_feed` tương thích ngược, không phá field hiện có của Feed 1) trả thống kê: `ready_count`, `approved_count`, `expired_count`, `tombstone_count`, `last_feed_read`, `last_feed_error`.

---

## 3. Nhóm B — Dual-Mode Push + Pull Outbox & RAGFlow Adapter (`P2-REQ-04` .. `P2-REQ-06`)

### `P2-REQ-04` · Schema Destinations Dual-Mode, Secret Ref & Test Connection
1. Mở rộng bảng `public.destinations` trong Migration 128 (`ADD COLUMN IF NOT EXISTS`):
   - `sync_mode VARCHAR(32) NOT NULL DEFAULT 'PUSH_ONLY'` (`CHECK IN ('PULL_ONLY', 'PUSH_ONLY', 'DUAL_PUSH_PULL')`)
   - `content_scope VARCHAR(32) NOT NULL DEFAULT 'DOCGEN'` (`CHECK IN ('DOCGEN', 'EXTERNAL_KB', 'BOTH')`)
   - `push_protocol VARCHAR(32) NOT NULL DEFAULT 'AUTO'` (`CHECK IN ('AUTO', 'UPSERT_API', 'MULTIPART_CLASSIC')`)
   - `ragflow_connector_id VARCHAR(128) NULL`
   - `auto_push_on_approve BOOLEAN NOT NULL DEFAULT FALSE`
   - `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
2. Tạo bảng mới idempotent `public.external_knowledge_publications` *(không đụng FK của `publication_requests` vốn chỉ trỏ vào `documents`/`document_revisions`)*:
   - Cột chính: `project_id`, `publication_id` (PK `(project_id, publication_id)`), `source_id`, `destination_id`, `idempotency_key`, `content_sha256`, `status` (`CHECK IN ('PENDING','RETRYABLE','CONFIRMED','FAILED','REVOKED','UNKNOWN')`), `external_doc_id`, `attempt_count`, `last_error_code`, `last_safe_error`, `next_retry_at`, `created_by`, `created_at`, `updated_at`.
   - Unique index `(project_id, source_id, destination_id)`.
3. Cập nhật `GET/POST/PUT /api/admin/projects/:projectId/destinations` (`apps/server/src/index.ts:12637-12715`):
   - Nhận & lưu các cột mới + tùy chọn `bearer_token` (mã hóa vào `secret_ref` qua `ConnectorSecretStore`; khi `PUT` không gửi `bearer_token` thì giữ nguyên secret cũ; khi gửi `clear_secret: true` thì xóa).
   - Khi `GET`, trả thêm `has_secret: boolean`, `secret_masked: string | null`, tuyệt đối không lộ `bearer_token` hay raw secret.
   - **Coexistence Safety Guard:** Nếu `destination_kind === 'RAGFLOW_DATASET'` VÀ `sync_mode === 'DUAL_PUSH_PULL'` VÀ (`push_protocol === 'MULTIPART_CLASSIC'` HOẶC `!ragflow_connector_id?.trim()`), **từ chối HTTP `400`** với mã lỗi **`DUAL_MODE_REQUIRES_UPSERT_AND_CONNECTOR_ID`** (kèm thông báo tiếng Việt rõ lý do: *chế độ Push+Pull song song bắt buộc dùng `UPSERT_API` và cung cấp `ragflow_connector_id` dùng chung để tránh nhân đôi tài liệu*).
4. Thêm endpoint `POST /api/admin/projects/:projectId/destinations/:destinationId/test`:
   - Kiểm tra SSRF qua `assertSafePublicationDestinationUrl()`.
   - Với `RAGFLOW_DATASET`: gọi `GET <base_url>/api/v1/datasets/:dataset_id` kèm `Authorization: Bearer <secret>` (nếu có). Trả `{ ok, http_status, latency_ms, dataset_name, message_vi }`.
   - Với `WEBHOOK`: gọi `HEAD` (fallback `OPTIONS`) kèm header xác thực nếu có, trả kết quả chẩn đoán rõ ràng.

### `P2-REQ-05` · Nâng cấp `packages/connectors/src/publication-dispatcher.ts` (Push + Revoke thật cho RAGFlow)
1. **Giữ nguyên 100% nhánh `destination_kind === 'WEBHOOK'`** (`POST JSON` kèm `Idempotency-Key`, Bearer token).
2. **Hỗ trợ thật `destination_kind === 'RAGFLOW_DATASET'`** (bắt buộc qua `createPinnedSafeFetch` + `Authorization: Bearer <bearerSecret>`):
   - **Chuẩn hóa URL gốc:** hỗ trợ Admin nhập cả `https://faq.demego.vn` lẫn `https://faq.demego.vn/api/v1` (strip trailing `/api/v1` trước khi ghép `/api/v1/datasets/:dataset_id/...`).
   - **Giao thức `UPSERT_API`** *(chuẩn chính cho `DUAL_PUSH_PULL` và khi DagFlow đã bật endpoint Upsert)*:
     - **Push:** `PUT <origin>/api/v1/datasets/:dataset_id/documents/external/:source_key`
       ```json
       {
         "source_key": "<document_id hoặc source_id>",
         "source_namespace": "evidence_atlas_docgen | evidence_atlas_external_kb",
         "connector_id": "<ragflow_connector_id hoặc null>",
         "filename": "<safe_slug>.md",
         "title": "<title>",
         "content_markdown": "<markdown đã rewrite media / redact PII>",
         "content_sha256": "<sha256>",
         "meta_fields": { "...": "..." },
         "auto_parse": true
       }
       ```
       Kỳ vọng HTTP `200/201`, đọc `externalDocId` từ `data.document_id ?? data.id`.
     - **Revoke:** `DELETE <origin>/api/v1/datasets/:dataset_id/documents/external/:source_key` *(kèm query `?connector_id=...` nếu có)*. HTTP `200`/`404` coi như `CONFIRMED`.
   - **Giao thức `MULTIPART_CLASSIC`** *(chạy được NGAY trên API Production hiện tại của DagFlow)*:
     - **Push:**
       1. Nếu có `previousExternalDocId`: gọi `DELETE <origin>/api/v1/datasets/:dataset_id/documents` với body `{ "ids": [previousExternalDocId] }` trước (tránh `UniqueFileName` đẻ ra `doc(1).md`).
       2. `POST <origin>/api/v1/datasets/:dataset_id/documents` bằng **`FormData`** (`Blob([contentMarkdown], { type: 'text/markdown' })`, field `file`, tên `<safe_slug>.md`) → lấy `docId = json.data[0].id`.
       3. `PATCH <origin>/api/v1/datasets/:dataset_id/documents/:docId` với `{ "meta_fields": metaFields }`.
       4. `POST <origin>/api/v1/datasets/:dataset_id/documents/parse` với `{ "document_ids": [docId] }`.
     - **Revoke:** `DELETE <origin>/api/v1/datasets/:dataset_id/documents` với `{ "ids": [externalDocId] }` (HTTP `200`/`404` → `CONFIRMED`).
   - **Giao thức `AUTO`:**
     - Nếu `sync_mode === 'PUSH_ONLY'`: thử `UPSERT_API` trước; nếu nhận HTTP **`404`**, tự động chuyển mượt sang `MULTIPART_CLASSIC` (không tạo duplicate vì đã nhớ `previousExternalDocId`).
     - Nếu `sync_mode === 'DUAL_PUSH_PULL'`: **CẤM fallback** sang `MULTIPART_CLASSIC` — trả lỗi rõ ràng `RAGFLOW_UPSERT_ENDPOINT_REQUIRED_FOR_DUAL_MODE` nếu đích trả `404`.
3. **Quan trọng:** Tuyệt đối **không** gửi JSON payload thô vào `POST /api/v1/datasets/:id/documents` của RAGFlow nữa (API đó bắt buộc `multipart/form-data`).

### `P2-REQ-06` · Outbox Enqueue & Worker Dispatch Thống Nhất (DocGen + External KB + Revoke)
1. Hỗ trợ 4 loại `outbox_events.event_type`:
   - `PUBLISH_DOCUMENT_REVISION` *(đã có — nâng cấp gọi adapter mới, áp `rewriteCanonicalMarkdownForExternalFeed()` cho `RAGFLOW_DATASET`)*
   - `REVOKE_DOCUMENT` *(mới — gọi adapter Revoke khi DocGen bị hạ `DRAFT`, `ARCHIVED` hoặc soft-delete)*
   - `PUBLISH_EXTERNAL_KNOWLEDGE` *(mới — gọi adapter Push, áp `redactPiiAndSecrets()` nếu `pii_redaction_enabled=true` + đủ 8 `meta_fields` DS2)*
   - `REVOKE_EXTERNAL_KNOWLEDGE` *(mới — gọi adapter Revoke khi External KB bị `DRAFT`, `REJECTED`, `ARCHIVED`, soft-delete hoặc `effective_until < NOW()`)*
2. Tự động enqueue khi chuyển trạng thái (chỉ chọn các đích `status = 'ACTIVE'`, `auto_push_on_approve = true`, `sync_mode IN ('PUSH_ONLY', 'DUAL_PUSH_PULL')`, và khớp `content_scope` — `DOCGEN`/`BOTH` cho DocGen, `EXTERNAL_KB`/`BOTH` cho External KB):
   - Khi duyệt / xuất bản (`APPROVED`) hoặc C3 sửa bản đang `APPROVED`.
   - Khi thu hồi (`DRAFT`, `REJECTED`, `ARCHIVED`, `DELETE`) mà trước đó đã có bản ghi `CONFIRMED` ở đích đó.
3. Mở endpoint Push thủ công:
   - `POST /api/admin/projects/:projectId/external-knowledge-sources/:sourceId/push` (chấp nhận `{ destination_ids?: string[] }`, yêu cầu C3 hoặc quyền `MAINTAIN` với bản đã `APPROVED` — chặn C5b).
   - Cập nhật danh sách `GET /api/admin/projects/:projectId/destinations` trả thêm `external_publications` (từ bảng `external_knowledge_publications`).
   - Đảm bảo `apps/worker/src/g02-publication-outbox-processor.ts` xử lý đủ cả 4 loại event (giữ nguyên fencing token, retry exponential backoff, recheck trước lúc dispatch cho DocGen).

---

## 4. Nhóm C — Giao diện Admin (`P2-REQ-07`) & Kiểm chứng `:3071` (`P2-REQ-08`)

### `P2-REQ-07` · Cập nhật UI Tiếng Việt Đồng Bộ
1. **`IntegrationsAndKeysViews.tsx` (`DestinationsView`):**
   - Form Thêm/Sửa đích xuất bản cho phép chọn:
     - Loại đích: `RAGFLOW_DATASET` / `WEBHOOK`
     - Chế độ đồng bộ (`sync_mode`): `PULL_ONLY` / `PUSH_ONLY` / `DUAL_PUSH_PULL` (kèm Tooltip giải thích)
     - Phạm vi nội dung (`content_scope`): `DOCGEN` / `EXTERNAL_KB` / `BOTH`
     - Giao thức Push (`push_protocol`): `AUTO` / `UPSERT_API` / `MULTIPART_CLASSIC`
     - `ragflow_connector_id` (bắt buộc hiển thị rõ khi chọn `DUAL_PUSH_PULL` + `RAGFLOW_DATASET`)
     - `bearer_token` (ô `Input.Password`, chỉ ghi đè khi nhập mới, hiển thị badge `Đã lưu khóa` / `Chưa có khóa`)
     - Công tắc `auto_push_on_approve`
   - Thêm nút **Kiểm tra kết nối** (`POST .../destinations/:id/test`) và hiển thị bảng lịch sử xuất bản cho cả `DocGen` lẫn `External KB` (có nút `Thử lại`).
2. **`RagflowPullPanel.tsx` & `IntegrationApiDocDrawer.tsx`:**
   - Hiển thị thêm thẻ **Feed 2 — Tri thức ngoài (`GET /api/v1/project/external-knowledge-sources`)** cạnh Feed 1, kèm nút sao chép cấu hình RAGFlow chuẩn khớp 8 trường metadata `DS2` (`source_type,source_origin,role_scope,locale,sensitivity_level,pii_scrubbed,external_url,updated_at`), `cursor`, `content_format: markdown`, `OpenPrune` (`/external-knowledge-sources/tombstones`).
3. **`ExternalKnowledgeSourcesView.tsx`:**
   - Bổ sung form nhập/hiển thị `effective_from`, `effective_until`, `sensitivity_level`, `external_url`, `locale`, `source_origin`, công tắc `pii_redaction_enabled`, badge **`Đã che PII`** / **`Chưa che PII`** / **`Hết hạn`**, và nút **`Đẩy ngay tới Đích`** (cho bản `APPROVED`).

### `P2-REQ-08` · Kiểm thử & Nghiệm thu trên `:3071`
1. Unit/Integration tests mới (0 mock code đang test với logic nội bộ):
   - Feed 2: `INV-1` (`?status=DRAFT|ALL`), `active_only` lọc `effective_from/until`, cursor nhiều trang + cursor lỗi `400`, `ETag`/`304`, đủ 8 field `DS2`, soft-delete + `/tombstones`.
   - PII: tái dùng `redactPiiAndSecrets()` che SĐT/CCCD/email/secret, opt-out trung thực `pii_scrubbed=false`.
   - Destinations: lưu secret mã hóa (0 leak trên GET), `DUAL_MODE_REQUIRES_UPSERT_AND_CONNECTOR_ID` (`400`), test connection.
   - Push Adapter (dùng local HTTP capture server trong test): `UPSERT_API` (`PUT` + `DELETE`), `MULTIPART_CLASSIC` (delete cũ → `POST multipart` → `PATCH meta_fields` → `POST parse` + `DELETE`), `AUTO` fallback khi `404`, **CẤM** fallback khi `DUAL_PUSH_PULL`.
   - Outbox Worker: enqueue & dispatch cả 4 event (`PUBLISH_DOCUMENT_REVISION`, `REVOKE_DOCUMENT`, `PUBLISH_EXTERNAL_KNOWLEDGE`, `REVOKE_EXTERNAL_KNOWLEDGE`).
2. Gates repo: `npm run verify:disciplines` (0 vi phạm), `npm run typecheck`, `npm run build`, `git diff --numstat -- packages/contracts` (`deletions === 0`), migration `128` chạy idempotent 2 lần liên tiếp (0 lỗi).
3. Deploy Docker Desktop `:3071` theo `atlas-human-uat-like` + `curl` live Feed 2 (`APPROVED`, `DRAFT`, `304`, bad cursor `400`, `tombstones`) + `collect-defect-radar --since <iso>` (`0` lỗi mới).
