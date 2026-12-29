---
contract_id: CONTRACT-02
title: "Hợp đồng Liên thông Feed 1, Media Bridge Tất Định & UPSERT_API (EvidenceAtlas ↔ RAGFlow)"
version: "1.0.0"
status: FROZEN
frozen_date: "2026-12-29"
owners:
  - "PACK-1 (RagFlowMaster)"
  - "PACK-4 (EVIDENCE-ATLAS)"
change_control: "Mọi thay đổi endpoint/payload phải được Control Brain duyệt và đồng bộ cả 2 kho."
---

# CONTRACT-02: Feed 1 Pull, Media Bridge & `UPSERT_API` (EvidenceAtlas ↔ RAGFlow)

## 1. Hợp đồng Feed 1 Pull Hiện Hành (Chạy Ổn định GĐ1 — `EVIDENCE-ATLAS` → `RagFlowMaster`)

- **Endpoint nguồn (`#4`):** `GET /api/v1/project/documents` (và `/api/v1/projects/:projectId/documents`), xác thực `X-API-KEY` (scope `guides:read`).
- **Tham số truy vấn chuẩn cho `RestAPIConnector` của RAGFlow (`#1`):**
  - `status=APPROVED&exclude_breaking_drift=true&pagination=cursor&limit=50`
  - **Bất biến `INV-1`:** Phía Atlas vẫn giữ mở `?status=DRAFT|ALL` cho các consumer nội bộ; RAGFlow chủ động lọc `status=APPROVED`.
- **Phân trang & Chống nạp trùng:**
  - Keyset cursor `ORDER BY updated_at ASC, document_id ASC`, trả `next_cursor` (`base64url | null`) và `has_more` (`boolean`).
  - Hỗ trợ `ETag` / `If-None-Match` (`304 Not Modified`).
  - RAGFlow dùng `xxh3.Hash128` trên `content_markdown` để bỏ qua re-embed khi tài liệu không đổi và dùng `OpenPrune` dọn sạch tài liệu đã gỡ khỏi tập `APPROVED`.
- **Media Bridge Tất Định (Ảnh vs Video):**
  - Endpoint công khai ký HMAC tất định theo `(projectId, revisionId, artifactId)`: `GET /api/v1/public-media/projects/:projectId/artifacts/:artifactFile?rev=<rev>&sig=<hmac>` (tự thu hồi `403/404` khi bài `ARCHIVED`/`DRAFT`/soft-deleted).
  - **Ảnh:** Mỗi ảnh tách trên 1 đoạn Markdown riêng (`\n\n![alt](url)\n\n`) để `MarkdownParser` RAGFlow tải vào MinIO (`img_id`) không rớt ảnh thứ 2.
  - **Video (`.mp4`/`.webm`):** Xuất dạng hyperlink `[▶ caption](https://...)` (KHÔNG có dấu `!`) kèm hỗ trợ HTTP `206 Partial Content` Range streaming.

---

## 2. Hợp đồng `UPSERT_API` Mới trên RAGFlow (`#1` xây ở GĐ1 · Vòng 1 `RFX-1` để GĐ2 Atlas cắm vào)

Mục tiêu: Mở sẵn cổng Upsert/Revoke idempotent theo khóa nguồn ngoài (`source_key`) trong `internal/router/custom_routes.go` & `internal/ext/sync/` (chỉ `1` dòng hook vào `router.go` theo `RFX-01`), đảm bảo chế độ `DUAL_PUSH_PULL` GĐ2 đạt **0% trùng lặp chunk**.

### 2.1. Upsert tài liệu theo `source_key`
- **Method & Path:** `PUT /api/v1/datasets/:dataset_id/documents/external/:source_key`
- **Auth:** `Authorization: Bearer <ragflow_api_key>` (kiểm tra quyền ghi dataset + ACL tenant).
- **Request Body (`application/json`):**
```json
{
  "source_key": "doc_or_eks_id",
  "source_namespace": "evidence_atlas_docgen",
  "connector_id": "optional_shared_connector_id_or_null",
  "filename": "safe-slug.md",
  "title": "Tiêu đề tài liệu",
  "content_markdown": "# Nội dung Markdown chuẩn...",
  "content_sha256": "64-hex-sha256",
  "meta_fields": {
    "source_type": "PUBLISHED_GUIDE",
    "source_origin": "EVIDENCE_ATLAS",
    "role_scope": "bql,accountant",
    "locale": "vi-VN",
    "sensitivity_level": "customer",
    "pii_scrubbed": "true",
    "external_url": "https://atlas.demego.vn/...",
    "updated_at": "2026-12-29T10:00:00Z"
  },
  "auto_parse": true
}
```
- **Quy tắc Idempotency & Coexistence (`0%` duplicate):**
  1. Khóa định danh duy nhất trên RAGFlow: `(dataset_id, source_namespace, source_key)` (nếu có `connector_id`, liên kết đồng bộ chung khóa nguồn với `RestAPIConnector` để Pull và Push không tạo 2 document riêng).
  2. Nếu tài liệu đã tồn tại VÀ `content_sha256` + `meta_fields` không đổi → trả `HTTP 200` (`status: "unchanged"`, **0 re-embed / 0 re-parse**).
  3. Nếu tài liệu đã tồn tại VÀ nội dung đổi → cập nhật nguyên tử (thay thế blob + cập nhật `meta_fields` + xóa chunk cũ + trigger parse nếu `auto_parse=true`), trả `HTTP 200` (`status: "updated"`, `document_id`).
  4. Nếu chưa tồn tại → tạo mới + gắn `meta_fields` + trigger parse, trả `HTTP 201` (`status: "created"`, `document_id`).
  5. **Schema DB tuân thủ `RFX-02`:** Bảng ánh xạ `(dataset_id, source_namespace, source_key, connector_id, document_id, content_sha256)` bắt buộc đặt trong `internal/ext/schema/ensure.go` — **TUYỆT ĐỐI KHÔNG** tạo `internal/migration/v000xxx_*.go`.

### 2.2. Revoke / Xóa tài liệu theo `source_key`
- **Method & Path:** `DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key?source_namespace=...&connector_id=...`
- **Hành vi:** Xóa sạch document, chunks, vector index và MinIO objects tương ứng; nếu `source_key` không tồn tại vẫn trả `HTTP 200` (`status: "not_found_idempotent"`) để Outbox Worker phía Atlas xác nhận `CONFIRMED` sạch sẽ.

---

## 3. Ranh giới Chuẩn bị Cho GĐ2 (Trên `#4` EvidenceAtlas)
- Trong GĐ1, `#4 (EVIDENCE-ATLAS)` **KHÔNG** viết code Migration `135_*` hay `DOC ↔ DOC` (thuộc GĐ2), nhưng bắt buộc kiểm tra và ký xác nhận tài liệu tiền thiết kế Migration `135_*` khớp 100% với mục 2 của `CONTRACT-02` (ghi nhận rõ slot `128..134` đã sử dụng).
