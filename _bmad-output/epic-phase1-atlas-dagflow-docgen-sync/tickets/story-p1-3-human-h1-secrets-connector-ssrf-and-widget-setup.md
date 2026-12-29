---
id: 3
type: story
title: "[HUMAN · H1] Runbook Cấp API Key, Cấu Hình RestAPIConnector (?status=APPROVED), Chọn embd_id, Áp P0 DataSet 1 & Tạo Bot Pilot BQL"
parent: epic-phase1-atlas-dagflow-docgen-sync
covers: [P1-REQ-08, P1-REQ-10]
okrs: []
invariants: [INV-1, INV-4, INV-6]
context:
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/epic-phase1-atlas-dagflow-docgen-sync.md
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync.md
  - internal/ingestion/knowledge_compile/templates/wiki/sop_qltn.yaml
  - web/src/pages/user-setting/data-source/constant/index.tsx
after: [1, 2]
blocks: [4]
refined: true
hitl: true
risk: medium
plan_checkpoint: false
---

# [HUMAN · H1] Runbook Cấp API Key, Cấu Hình RestAPIConnector (?status=APPROVED), Chọn embd_id, Áp P0 DataSet 1 & Tạo Bot Pilot BQL

## Description

Danh mục thao tác **100% của Người dùng (`[👤 HUMAN]`, `hitl: true`)** để nối thật EvidenceAtlas sang DagFlow DataSet 1 và mở Pilot BQL sau khi Phiên Đầu não thẩm định **PASS** Return Evidence Bundle của Stories 1 & 2 (`G1-GATE-01`). Không giao AI tự tạo/lưu bí mật Production hay tự duyệt xuất bản C3.

- **Chủ sở hữu duy nhất:** `[👤 HUMAN]` *(Đầu não hỗ trợ soát tham số & kiểm chứng ngay sau mỗi bước)*.
- **Handoff:** After `[1, 2]` *(chỉ chạy sau khi Đầu não thẩm định PASS bàn giao EvidenceAtlas)* | Blocks `[4]`.

## Requirements (Runbook Từng Bước Cho Người Dùng)

- **P1-REQ-10a — Cấp khóa API trên EvidenceAtlas (`atlas.demego.vn` / `:3071`):**
  1. Vào **Quản trị tích hợp → API Keys** của đúng dự án mục tiêu (`1 API Key = 1 Project`).
  2. Tạo mới 1 API Key với scope tối thiểu **`guides:read`** (trạng thái `ACTIVE`), lưu an toàn chuỗi `da_live_...`.
  3. Kiểm tra env `ATLAS_MEDIA_SIGNING_SECRET` trên cụm EvidenceAtlas (đặt cố định trong `.env`/Portainer để khóa chữ ký ảnh/video ổn định qua các lần restart).
  4. Xác nhận đã có tối thiểu 10 tài liệu DocGen ở trạng thái `APPROVED` (đã qua **Cổng duyệt C3 `[👤 HUMAN]`**), trong đó có ít nhất 1 bài nhiều ảnh và 1 bài có Video để kiểm chứng E2E.

- **P1-REQ-08 & P1-REQ-10b — Tạo DataSet 1, Khóa `embd_id` & Bật Preset P0 trên DagFlow (`faq.demego.vn` / `:3060`):**
  1. Tạo **DataSet 1** (ví dụ: `KHO1_DOCGEN_CHINH_THUC`).
  2. Chọn **Embedding Model (`embd_id`)** chuẩn duy nhất và ghi lại tên/ID model đó *(bắt buộc dùng chung `embd_id` này khi tạo DataSet 2 ở GĐ2 để truy vấn gộp trong 1 Chat/Retrieval)*.
  3. Bật **Incremental Wiki Compiler** với preset **`sop_qltn.yaml`** (áp dụng chiến lược 15/85 cho Kho Lõi).

- **P1-REQ-10c — Cấu hình `RestAPIConnector` & Mạng/SSRF trên DagFlow:**
  1. Nếu DagFlow gọi `atlas.demego.vn` qua HTTPS công khai: không cần nới SSRF. Nếu kết nối qua IP nội bộ DC CMC / Docker host cục bộ (`http://host.docker.internal:3071`): bật env `ALLOW_ANY_HOST=1` có kiểm soát cho môi trường test/nội bộ và khởi động lại container.
  2. Vào **Data Source → Add Data Source → `REST API`**, nhập chính xác từng trường theo `arch-epic-phase1-atlas-dagflow-docgen-sync.md` (Mục 5.1):
     - `url`: `https://atlas.demego.vn/api/v1/project/documents` (hoặc URL `:3071` khi test cục bộ)
     - `method`: `GET`
     - `query_params`: nhập mỗi dòng 1 cặp `key=value`: `status=APPROVED`, `exclude_breaking_drift=true`, `pagination=cursor`, `limit=50`
     - `auth_type`: `x-api-key` *(UI tự ẩn ô `header_name` và Go backend tự gửi header `X-API-KEY`)* · `api_key`: `<da_live_...>`
     - `items_path`: `items` · `id_field`: `document_id` · `title_field`: `title` · `content_fields`: `content_markdown`
     - **`content_format`: `markdown`** *(KIỂM TRA KỸ — KHÔNG để mặc định `text`!)*
     - `metadata_fields`: `logical_slug,doc_type,locale,role_scope,revision_id,revision_number,canonical_digest,stale_severity,web_url`
     - `pagination_type`: `cursor` · `cursor_param`: `cursor` · `next_cursor_path`: `$.next_cursor` *(ô `has_next_page_field` không hiện trên UI và là tùy chọn — `RestAPIConnector` tự dừng chuẩn khi `$.next_cursor` là `null`)*
     - Bật công tắc **Advanced settings** (`config.show_advanced`) → điền `poll_timestamp_field`: `updated_at`
  3. Bấm **Test Connection** xác nhận xanh *(nếu gặp lỗi mất `poll_timestamp_field` hoặc serialize `query_params` khi bấm Test Connection/Edit, báo ngay Đầu não vá đúng bug đó)*, gắn Connector vào **DataSet 1**, bật **`Sync Deleted Files` (`OpenPrune`)**, đặt lịch `refresh_freq = 15 phút`, `prune_freq = 60 phút`, rồi chạy đồng bộ lần đầu.

- **P1-REQ-08 & P1-REQ-10d — Tạo Bot Pilot BQL tách biệt hoàn toàn với Cư dân (`INV-6`):**
  1. Tạo 1 Chat Assistant (`Dialog`) hoặc Agent Canvas **dành riêng cho BQL** gắn `DataSet 1`, bật **`rerank_id`**, giữ nguyên Hard Cap 64K tokens/run.
  2. Nạp System Prompt P0 (tiếng Việt): trả lời bám sát DataSet 1, dẫn nguồn chính xác, giữ nguyên hyperlink video `[▶ ...](https://...)` và cấm bịa URL media, từ chối khi không có tài liệu; **không** đưa lệnh ép gọi tool tĩnh `search_knowledge_articles` hay `schema-list`.
  3. Tạo Telegram Bot Token (nếu test kênh Telegram) và/hoặc lấy mã nhúng iframe Floating Widget (`/chats/widget`) gắn `AllowedParentOrigins` cho CMS/App BQL — tuyệt đối **không** chia sẻ BetaToken này sang App Cư dân.

## Invariants & Boundaries

- Binding invariants: `INV-1`, `INV-4`, `INV-6`.
- Must not change: Không tắt `strict_origin_check` trên môi trường Production; không gắn chung DataSet chứa tài liệu nội bộ BQL vào Bot Cư dân.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| H1-CHK-01 | Bấm `Test Connection` (`ValidateLive`) trên DagFlow UI | Trả về thành công (HTTP `200`, 0 lỗi auth/SSRF) | Thao tác trực tiếp trên UI |
| H1-CHK-02 | Chạy Sync lần đầu vào DataSet 1 | Danh sách file có đuôi `.md`, số lượng khớp số bài `APPROVED` bên Atlas (`0` bài Draft), trạng thái parse `DONE` | Xem màn hình Files của DataSet 1 |
| H1-CHK-03 | Kiểm tra cấu hình Bot Pilot BQL & DataSet 1 | `rerank_id` đã bật, preset `sop_qltn.yaml` bật, Prompt P0 không ép tool tĩnh, tách riêng BetaToken/kênh khỏi Cư dân, ghi nhận cố định `embd_id` | Checklist bàn giao cho Story 4 |

## References

- epic — `_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/epic-phase1-atlas-dagflow-docgen-sync.md` (`P1-REQ-08`, `P1-REQ-10`)
- arch — `_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync.md` (Mục 5)
