# Thiết Kế Kiến Trúc Kỹ Thuật (Epic Tech Design) — Giai đoạn 1: Liên Thông DocGen EvidenceAtlas → DataSet 1 DagFlow

- **Vai trò biên soạn:** 🏗️ Winston — System Architect (`bmad-agent-architect`)
- **Epic sở hữu:** [epic-phase1-atlas-dagflow-docgen-sync.md](file:///d:/PROJECTS/RagFlowMaster/_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/epic-phase1-atlas-dagflow-docgen-sync.md)
- **Ngày chốt hợp đồng:** `2026-12-21`
- **Phạm vi:** Hợp đồng dây chuyền (Wire Contract) giữa **EvidenceAtlas (`atlas.demego.vn`)** và **DagFlow / RAGFlow (`faq.demego.vn`)** cho Luồng 1 (DocGen chính thức → DataSet 1 & Pilot Chat BQL).

---

## 1. Kiến Trúc Tổng Thể Luồng 1 (Pull-First · Zero Custom Go Connector)

```mermaid
sequenceDiagram
    autonumber
    participant H as 👤 HUMAN (H1 & C3)
    participant EA as EvidenceAtlas (atlas.demego.vn)
    participant RF as DagFlow Go Syncer (RestAPIConnector)
    participant P as DagFlow MarkdownParser + MinIO
    participant B as Pilot Chat/Widget BQL

    H->>EA: Bấm duyệt & xuất bản tài liệu DocGen (Cổng C3)
    H->>RF: Cấu hình 1 lần RestAPIConnector (?status=APPROVED, markdown, cursor)
    RF->>EA: GET /api/v1/project/documents?status=APPROVED&exclude_breaking_drift=true&limit=50&pagination=cursor
    Note over EA: Giữ nguyên ?status=DRAFT|ALL cho các hệ tính năng khác.<br/>Rewrite Ảnh (1 ảnh/đoạn) → /api/v1/public-media/...png?rev=&sig=<br/>Rewrite Video ![...](...mp4) → [▶ Xem video](...mp4?rev=&sig=)
    EA-->>RF: 200 OK { items[], has_more, next_cursor } + ETag
    RF->>RF: Hash128(kb:conn:docID) + so contentFingerprint(blob) (bất biến theo rev!)
    RF->>P: Parse .md (MarkdownParser)
    P->>EA: GET /api/v1/public-media/.../art.png?rev=&sig= (anonymous fetchImage)
    EA-->>P: 200 image/png (xác thực HMAC + REDACTED_VERIFIED + APPROVED)
    P->>P: DefaultImageUploader lưu MinIO RAGFlow → img_id="<kb>-<chunk>" (giữ link Video [▶])
    Note over RF,EA: Khi bài bị Archive/Draft/Soft-Delete (deleted_at != NULL)
    RF->>EA: OpenPrune quét toàn bộ ?status=APPROVED
    RF->>RF: Xóa ngay chunk ES/Infinity, ảnh MinIO & Wiki cho SourceID biến mất
    B->>RF: Khách BQL hỏi (rerank_id ON, Prompt ≤15K tok)
    RF-->>B: Câu trả lời + Carousel Ảnh (từ MinIO RAGFlow) + Link Video [▶] (Origin Range 206)
```

---

## 2. Hợp Đồng REST Feed 1 (`GET /api/v1/project/documents`)

### 2.1. Tham số Query (100% tương thích ngược)

| Tham số | Giá trị mặc định | Giá trị DagFlow truyền | Ghi chú hợp đồng |
|---|---|---|---|
| `status` | `APPROVED` | `APPROVED` | **GIỮ NGUYÊN** hỗ trợ `DRAFT`, `ARCHIVED`, `ALL`, hoặc CSV `APPROVED,DRAFT` cho các tính năng khác của EvidenceAtlas (`INV-1`). |
| `pagination` | `page` | `cursor` | Nếu có `cursor=<token>` hoặc `pagination=cursor`, bật chế độ keyset tăng dần; nếu không truyền giữ nguyên `page`/`OFFSET` cũ. |
| `cursor` | *(rỗng ở trang 1)* | Tự động điền bởi `RestAPIConnector` | Token `base64url` của JSON `{"u":"<ISO8601>","id":"<document_id>"}`. |
| `limit` | `50` (max `100`) | `50` | Số item mỗi trang. |
| `exclude_breaking_drift` | `false` | `true` | Khi `true`, bổ sung điều kiện `UPPER(COALESCE(d.stale_severity, 'FRESH')) <> 'BREAKING_DRIFT'`. |
| `since` | *(tùy chọn)* | *(không cần khi `RestAPIConnector` tự lọc `poll_timestamp_field`)* | Giữ nguyên hỗ trợ cho caller khác. |

### 2.2. Truy vấn SQL Keyset Cursor (Không bao giờ trôi trang)
- Bắt buộc lọc cứng `d.deleted_at IS NULL` (loại bỏ tài liệu đã soft-delete).
- Khi `pagination=cursor` hoặc có `cursor`:
  - Sắp xếp: `ORDER BY d.updated_at ASC, d.document_id ASC`
  - Điều kiện keyset (khi có `cursor` hợp lệ): `(d.updated_at, d.document_id) > ($cursorUpdatedAt::timestamptz, $cursorDocumentId::text)`
  - Lấy `LIMIT (limit + 1)`: nếu có `limit + 1` dòng → `has_more = true`, cắt về `limit` dòng, sinh `next_cursor` từ phần tử cuối cùng; ngược lại `has_more = false`, `next_cursor = null`.
  - Nếu `cursor` bị hỏng định dạng → trả `400 INVALID_CURSOR` (không rơi về trang 1 gây lặp vô hạn `ErrSyncResumeInvalid` ở `rest_api.go:1277`).

### 2.3. JSON Response Envelope & HTTP `ETag`
Khớp trực tiếp từng trường với `d:\PROJECTS\RagFlowMaster\internal\syncer\connector\rest_api.go`:
```json
{
  "project_id": "proj_cms_orders",
  "total": 132,
  "page": 1,
  "limit": 50,
  "has_more": true,
  "next_cursor": "eyJ1IjoiMjAyNi0xMi0yMVQwNjowMDowMC4wMDBaIiwiaWQiOiJkb2NfMDEifQ",
  "items": [
    {
      "document_id": "doc_01",
      "revision_id": "rev_05",
      "revision_number": 5,
      "canonical_digest": "sha256:9f86d081884c7d659a2feaa0c55ad015...",
      "title": "Hướng dẫn mở kỳ thu phí căn hộ",
      "logical_slug": "huong-dan-mo-ky-thu-phi",
      "doc_type": "how-to",
      "locale": "vi",
      "role_scope": "Kế toán tòa nhà",
      "lifecycle_status": "APPROVED",
      "stale_status": "FRESH",
      "stale_severity": "FRESH",
      "content_markdown": "# Hướng dẫn...\n\n![Màn hình tạo kỳ thu phí](https://atlas.demego.vn/api/v1/public-media/projects/proj_cms_orders/artifacts/art_01.png?rev=rev_05&sig=a1b2c3...)\n\n## Video Minh họa Thao tác Thực tế\n\n[▶ Video hướng dẫn thao tác (5 bước · 24s)](https://atlas.demego.vn/api/v1/public-media/projects/proj_cms_orders/artifacts/art_vid_01.mp4?rev=rev_05&sig=d4e5f6...)",
      "web_url": "https://atlas.demego.vn/projects/proj_cms_orders/documents/doc_01",
      "updated_at": "2026-12-21T06:00:00.000Z",
      "created_at": "2026-12-10T03:00:00.000Z"
    }
  ]
}
```
- **HTTP `ETag`:** Tính `W/"<sha256(projectId + querySignature + items.map(id+rev+digest+updated_at))>"`. Nếu client gửi `If-None-Match` khớp → trả `304 Not Modified` (tiết kiệm băng thông cho polling/check nhẹ).

---

## 3. Thiết Kế Deterministic Revision-Bound Media Bridge (Ảnh vs Video)

### 3.1. Vì sao KHÔNG dùng Presigned URL có `exp=now+15m`?
1. Trong `RestAPIConnector` ([rest_api.go:1828](file:///d:/PROJECTS/RagFlowMaster/internal/syncer/connector/rest_api.go#L1828)), `Fingerprint = contentFingerprint(blob)` băm toàn bộ nội dung `content_markdown`. Nếu mỗi lần kéo API lại sinh chuỗi `?exp=...&sig=...` mới, fingerprint sẽ đổi liên tục gây kích hoạt `RerunWithDelete` + re-embed + re-Wiki tốn kém khi chạy resync.
2. Video **không** được RAGFlow copy về MinIO mà chạy bằng **Origin Link**; link hết hạn sau 15 phút sẽ làm toàn bộ link video trong câu trả lời CSKH bị chết!

### 3.2. Cơ chế Token Tất Định Gắn Phiên Bản (`rev` + `sig`)
- **Route công khai có chữ ký (KHÔNG yêu cầu Admin Session):**
  `GET /api/v1/public-media/projects/:projectId/artifacts/:artifactFile?rev=<revisionId>&sig=<hex64>`
  *(trong đó `:artifactFile` có thể là `art_123.png`, `art_123.jpg`, `art_123.webp`, `art_456.mp4`, `art_456.webm`, `art_456.vtt`)*
- **Công thức ký HMAC-SHA256:**
  ```ts
  const payload = `v1:${projectId}:${revisionId}:${artifactId}`;
  const sig = crypto.createHmac('sha256', mediaSigningSecret).update(payload, 'utf8').digest('hex');
  ```
  - `mediaSigningSecret`: đọc từ `process.env.ATLAS_MEDIA_SIGNING_SECRET`, fallback dẫn xuất bằng `HMAC-SHA256(secretVaultMasterKey, 'atlas-public-media-v1')` (tuyệt đối không hardcode chuỗi rỗng hay dễ đoán, xoay được khóa bằng đổi env).
- **Kiểm tra bảo mật 4 bước khi phục vụ GET:**
  1. Kiểm tra `rev` và `sig` hợp lệ bằng `crypto.timingSafeEqual` (sai/thiếu → `403 INVALID_MEDIA_SIGNATURE`).
  2. Truy vấn `browser_artifacts WHERE project_id = $1 AND artifact_id = $2`: bắt buộc tồn tại và `redaction_status = 'REDACTED_VERIFIED'` (chưa đỏ/chưa làm sạch PII → `403 ARTIFACT_NOT_REDACTED`).
  3. Truy vấn liên kết tài liệu đang xuất bản: tồn tại bản ghi trong `documents d` thỏa `d.project_id = $1 AND d.current_revision_id = $2 AND d.lifecycle_status = 'APPROVED' AND d.deleted_at IS NULL` *(lưu ý: nếu tài liệu chuyển về `ARCHIVED`/`DRAFT`, bị soft-delete, hoặc đã nâng lên revision mới không còn tham chiếu `artifact_id` đó nữa → tự động thu hồi trả `403 MEDIA_REVOKED_OR_UNPUBLISHED`)*.
  4. Phục vụ bytes từ `readArtifactBytesFromStore(art)` với `Content-Type` chuẩn, hỗ trợ **`Range: bytes=...` → `206 Partial Content`** cho video `.mp4`/`.webm`, và `Cache-Control: public, max-age=300`.
- **Tương thích tuyệt đối với `fetchImage` của RAGFlow (`fetch_image.go:65`):**
  - URL dạng `https://atlas.demego.vn/api/v1/public-media/...` **không** chứa `userinfo` (`user:pass@`), là HTTPS chuẩn → `fetchImage` tải thành công 100% ở chế độ GET ẩn danh!

### 3.3. Quy tắc Chuẩn hóa Markdown (`rewriteCanonicalMarkdownForExternalFeed`)
1. **Khớp cả 2 dạng path nội bộ Atlas:**
   - `/api/admin/projects/<pid>/playground/browser-artifacts/<aid>[.<ext>]`
   - `/api/admin/projects/<pid>/artifacts/<aid>[.<ext>]` *(đồng thời sửa nguồn sinh path lỗi ở `artifact-store-service.ts:1334`)*
2. **Nhánh Video (`.mp4` / `.webm`):**
   - Biến đổi `![<caption bất kỳ>](<atlas_video_path>)` → `\n\n[▶ <caption bất kỳ>](<public_media_url>)\n\n`
   - Biến đổi `[<label>](<atlas_video_path>)` → `[<label>](<public_media_url>)`
3. **Nhánh Ảnh (`.png` / `.jpg` / `.jpeg` / `.webp` / `.gif` hoặc không đuôi):**
   - Biến đổi `![<alt>](<atlas_image_path>)` → `\n\n![<alt>](<public_media_url>)\n\n`
   - **Bắt buộc chèn `\n\n` quanh mỗi ảnh** để đảm bảo 100% trường hợp có 2 ảnh cạnh nhau hoặc ảnh nằm chung đoạn text đều được tách thành block riêng → `findBlockImage` của RAGFlow tạo đủ `img_id` riêng cho từng ảnh, không rơi mất ảnh nào!

---

## 4. Hợp Đồng Soft-Delete Tombstone (Migration `116`) & Đồng Bộ `OpenPrune`

- **Migration mới:** `db/migrations/116_document_soft_delete_and_feed_sync_indexes.sql` (append-only, idempotent, không sửa `001..115`):
  ```sql
  ALTER TABLE documents ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ NULL;
  ALTER TABLE documents ADD COLUMN IF NOT EXISTS deleted_by VARCHAR(128) NULL;

  CREATE INDEX IF NOT EXISTS idx_documents_feed_sync
    ON documents (project_id, lifecycle_status, updated_at ASC, document_id ASC)
    WHERE deleted_at IS NULL;

  CREATE INDEX IF NOT EXISTS idx_documents_tombstones
    ON documents (project_id, deleted_at DESC)
    WHERE deleted_at IS NOT NULL;
  ```
- **Hành vi `DELETE /api/admin/projects/:pid/documents/:id`:**
  - Chuyển từ `DELETE FROM documents` sang `UPDATE documents SET deleted_at = NOW(), deleted_by = $3, lifecycle_status = 'ARCHIVED', updated_at = NOW() WHERE project_id = $1 AND document_id = $2 AND deleted_at IS NULL`.
  - Vẫn giữ nguyên outbox `DELETE` cho RAG nội bộ Atlas, xóa khỏi RAM cache và ghi audit `DOCUMENT_DELETED`.
- **Cơ chế dọn vector phía DagFlow:**
  - Khi tài liệu bị Archive, hạ về `DRAFT`, hoặc Soft-delete (`deleted_at IS NOT NULL`), tài liệu lập tức biến mất khỏi `GET /api/v1/project/documents?status=APPROVED&pagination=cursor`.
  - `RestAPIConnector.OpenPrune` (`rest_api.go:646-682`) quét toàn bộ danh sách `document_id` đang còn `APPROVED` → `sync_prune_service.go` tự động gọi `deleteDocEngineData` xóa sạch chunks trong ES/Infinity, ảnh trong MinIO RAGFlow, và bắn `doc_deleted` cho Incremental Wiki!
  - Ngoài ra Atlas mở thêm `GET /api/v1/project/documents/tombstones?since=<ISO>` trả danh sách `{ document_id, deleted_at, reason: 'DELETED' | 'ARCHIVED' }` để phục vụ đối soát audit & Event Webhook ở GĐ3.

---

## 5. Cấu Hình Chính Xác `RestAPIConnector` & Pilot BQL Trên DagFlow

### 5.1. Bảng ánh xạ cấu hình `RestAPIConnector` (Story 3 — `[👤 HUMAN · H1]`)

| Trường trên UI DagFlow (`Data Source → REST API`) | Giá trị chính xác | Bằng chứng code DagFlow |
|---|---|---|
| **URL** (`config.url`) | `https://atlas.demego.vn/api/v1/project/documents` | `rest_api.go:245` |
| **HTTP Method** (`config.method`) | `GET` | `rest_api.go:251` |
| **Query Params** (`config.query_params`) | `status=APPROVED`<br>`exclude_breaking_drift=true`<br>`pagination=cursor`<br>`limit=50` | `rest_api.go:258, 768` (gửi trên cả `ValidateLive`, `OpenSync` & `OpenPrune`) |
| **Auth Type** (`config.auth_type`) | `x-api-key` *(tự động dùng header `X-API-KEY` — UI tự ẩn ô `header_name`)* | `rest_api.go:262, 487-491`, `constant/index.tsx:2240-2269` |
| **API Key** (`credentials.api_key`) | `<da_live_...>` *(scope `guides:read`)* | `rest_api.go:496`, `constant/index.tsx:2281` |
| **Items Path** (`config.items_path`) | `items` | `rest_api.go:278, 1315` |
| **ID Field** (`config.id_field`) | `document_id` | `rest_api.go:279, 647` (bật `OpenPrune`) |
| **Title Field** (`config.title_field`) | `title` | `rest_api.go:280, 1794` |
| **Content Fields** (`config.content_fields`) | `content_markdown` | `rest_api.go:281, 1762` |
| **Content Format** (`config.content_format`) | **`markdown`** *(TUYỆT ĐỐI KHÔNG để mặc định `text`!)* | `rest_api.go:287, 1816` (lưu `.md` → kích hoạt `MarkdownParser` tải ảnh về MinIO!) |
| **Metadata Fields** (`config.metadata_fields`) | `logical_slug,doc_type,locale,role_scope,revision_id,revision_number,canonical_digest,stale_severity,web_url` | `rest_api.go:293, 1778` |
| **Pagination Type** (`config.pagination_type`) | `cursor` | `rest_api.go:299, 1268` |
| **Cursor Param** (`pagination_config.cursor_param`) | `cursor` | `rest_api.go:1157`, `constant/index.tsx:2543` |
| **Next Cursor Path** (`pagination_config.next_cursor_path`) | `$.next_cursor` | `rest_api.go:1379`, `constant/index.tsx:2552` |
| **Has Next Page Field** (`pagination_config.has_next_page_field`) | *(Tùy chọn — UI chưa render ô này; bỏ trống vẫn dừng chuẩn khi `$.next_cursor` là `null`/`""`)* | `rest_api.go:1268-1275, 1365` |
| **Advanced settings → Poll Timestamp Field** (`config.show_advanced` = ON → `config.poll_timestamp_field`) | `updated_at` | `rest_api.go:304, 1660`, `constant/index.tsx:2562-2632` |
| **Sync Deleted Files (`OpenPrune`)** | **BẬT** (ví dụ chu kỳ `prune_freq = 60` phút, `refresh_freq = 15` phút) | `rest_api.go:646-682`, `constant/index.tsx:583` |

### 5.2. Khóa Ràng Buộc DataSet 1 & P0 Pilot BQL
- **Embedding Model (`embd_id`):** Chọn 1 model chuẩn duy nhất cho DataSet 1 và ghi vào biên bản `[H1]` để GĐ2 tạo DataSet 2 chọn **cùng `embd_id`** (bắt buộc để 1 Chat/Retrieval truy xuất gộp ở GĐ3 theo `chat_pipeline.go:2620`).
- **Wiki Compiler:** Bật Incremental Wiki với preset `sop_qltn.yaml` cho DataSet 1 (Kho Lõi dùng chung 15%).
- **P0 Token & Rerank:** Bật `rerank_id` trên Dialog/Retrieval; kiểm tra System Prompt Pilot BQL **không** ép gọi `search_knowledge_articles` hay `schema-list`, giữ trần trung bình ≤ 15K tokens/lượt và Hard Cap 64K tokens/run.
- **Cô lập GĐ1 (`INV-6`):** Bot Pilot BQL dùng riêng 1 Dialog/Widget/Telegram token; **không** dùng chung với App Cư dân cho tới khi hoàn tất Customer Signed JWT (`C3`) ở GĐ3.
