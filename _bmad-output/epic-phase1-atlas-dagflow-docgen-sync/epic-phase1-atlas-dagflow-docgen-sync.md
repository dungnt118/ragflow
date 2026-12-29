---
type: epic
title: "Giai đoạn 1 (Tuần 1–2): Khơi thông Luồng 1 — Kéo DocGen Chính Thức (EvidenceAtlas) vào DataSet 1 (DagFlow), Chuẩn hóa Media Ảnh/Video & Pilot Chat BQL"
okrs: []
invariants: [INV-1, INV-2, INV-3, INV-4, INV-5, INV-6]
sources:
  - docs/architecture/EvidenceAtlas-DagFlow-Integration-Roadmap.tldraw
  - internal/syncer/connector/rest_api.go
  - internal/service/document/sync_document.go
  - internal/parser/parser/markdown_parser.go
  - internal/parser/parser/fetch_image.go
  - internal/ingestion/component/image_uploader.go
  - internal/ingestion/component/media_dispatch.go
  - internal/ingestion/knowledge_compile/templates/wiki/sop_qltn.yaml
  - web/src/pages/user-setting/data-source/constant/index.tsx
  - web/src/constants/markdown-rehype-plugins.ts
companions:
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync.md
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/handoff-evidence-atlas/HANDOFF_SPEC_EVIDENCE_ATLAS_PHASE1.md
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/handoff-evidence-atlas/HANDOFF_PROMPT_EVIDENCE_ATLAS_AGENT.md
  - _bmad-output/test-artifacts/test-design/test-design-epic-phase1-atlas-dagflow-docgen-sync.md
after: []
refined: true
risk: high
---

# Giai đoạn 1 (Tuần 1–2): Khơi thông Luồng 1 — Kéo DocGen Chính Thức (EvidenceAtlas) vào DataSet 1 (DagFlow), Chuẩn hóa Media Ảnh/Video & Pilot Chat BQL

## Description

Khơi thông hoàn chỉnh **Luồng 1** trong lộ trình liên thông hệ sinh thái AI 2 nền tảng **EvidenceAtlas (`atlas.demego.vn`) → DagFlow / RAGFlow (`faq.demego.vn`)** theo kiến trúc **DagFlow PULL-FIRST** (dùng `RestAPIConnector` có sẵn Upsert `Hash128`, `RerunWithDelete` và `OpenPrune`), giải quyết triệt để các điểm chặn Production đã kiểm chứng trên mã nguồn thực tế của cả 2 kho mã:

1. **Phía EvidenceAtlas (`e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS` — bàn giao cho Agent phiên riêng qua Handoff Pack):**
   - **Bảo toàn hành vi Draft có chủ đích:** Giữ nguyên cơ chế `?status=DRAFT|ALL` trên `GET /api/v1/project/documents` phục vụ các luồng nghiệp vụ khác; bổ sung phân trang keyset `cursor` (`ORDER BY updated_at ASC, document_id ASC`), trả `next_cursor`, `canonical_digest`, HTTP `ETag`/`304`, tùy chọn `?exclude_breaking_drift=true`, và cập nhật tài liệu hướng dẫn `IntegrationApiDocDrawer.tsx` (chọn `content_format: "markdown"` & `pagination_type: "cursor"`).
   - **Chuẩn hóa Media Bridge tách bạch Ảnh vs Video & Soft-Delete Tombstone:**
     - **Ảnh (`.png`/`.jpg`/`.webp`):** RAGFlow tự tải và lưu vĩnh viễn vào MinIO nội bộ (`img_id = <kb_id>-<chunk_id>`) rồi xóa URL gốc khỏi text chunk, nhưng mỗi đoạn văn chỉ giữ **1 `img_id` đầu tiên** (`markdown_parser.go:744-760`). Do đó Atlas cần cấp **Deterministic Revision-Bound Media URL** (`/api/v1/public-media/projects/:pid/artifacts/:aid.:ext?rev=:rev&sig=:hmac`) không thay đổi khi revision không đổi (tránh làm lệch `contentFingerprint(blob)` gây bão re-embed) và tự tách mỗi ảnh ra 1 đoạn Markdown riêng.
     - **Video (`.mp4`/`.webm`):** RAGFlow **không** parse/lưu trữ video (`media_dispatch.go:52-80`) và sanitizer Frontend chặn `<video>` (`markdown-rehype-plugins.ts:17-41`). Do đó Atlas phải **đổi cú pháp xuất Feed từ `![caption](...mp4)` sang hyperlink `[▶ Xem video hướng dẫn](https://...)`** trỏ tới chính endpoint `/api/v1/public-media/...` có hỗ trợ **HTTP 206 Range streaming** và tự thu hồi (`403/404`) khi tài liệu bị Archive/Delete.
     - **Soft-Delete Tombstone (Migration `116_*`):** Thay xóa cứng `DELETE FROM documents` bằng đánh dấu `deleted_at` (hoặc bảng tombstone) và giữ nguyên loại khỏi kết quả `?status=APPROVED` để `OpenPrune` của DagFlow dọn sạch vector cũ đồng thời giữ audit trail.

2. **Phía DagFlow / RAGFlow (`d:\PROJECTS\RagFlowMaster` — tái sử dụng 100% năng lực có sẵn, KHÔNG viết lại connector/Track B):**
   - `RestAPIConnector` (`internal/syncer/connector/rest_api.go`, đã có 38 unit tests) và `MarkdownParser` (đã có 34 unit tests) **đã sẵn sàng** — không mở phiên Coding-Agent riêng hay viết lại tính năng trùng lặp.
   - Thực hiện trực tiếp **Runbook `[👤 HUMAN]` (`H1` — Story 3)** gồm tạo API Key, chọn `embd_id` chuẩn hóa cho cả DS1 & DS2, cấu hình `RestAPIConnector` (`?status=APPROVED`, `content_format=markdown`, `Advanced settings` → `poll_timestamp_field`), bật `sop_qltn.yaml` + `rerank_id` + System Prompt chuẩn (≤ 15K tokens) và tách Bot Pilot BQL riêng biệt khỏi Cư dân.
   - Nghiệm thu End-to-End thật `:3071 ↔ :3060` (Story 4) theo **3 cổng Stage Gate GĐ1** — nếu quá trình cấu hình thật lộ ra bug UI (ví dụ `getFilteredValues()` cắt `poll_timestamp_field` khi `show_advanced` tắt hoặc lỗi `query_params`), mới sửa đúng lỗi đó tại thời điểm phát sinh.

## Governance & Orchestration Model (Đầu Não Kiểm Soát)

- **Phiên hiện tại (`Control Brain`):** Đóng vai trò **Đầu não Kiến trúc, Phân rã BMad Method, Điều phối & Thẩm định độc lập**. Không tự ý sửa mã nguồn trực tiếp vào kho `EVIDENCE-ATLAS` hay mở Track B trùng lặp trên `RagFlowMaster`.
- **Phiên Agent độc lập duy nhất tại `EVIDENCE-ATLAS` (Stories 1 & 2):** Nhận trọn gói [HANDOFF_SPEC_EVIDENCE_ATLAS_PHASE1.md](file:///d:/PROJECTS/RagFlowMaster/_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/handoff-evidence-atlas/HANDOFF_SPEC_EVIDENCE_ATLAS_PHASE1.md) và [HANDOFF_PROMPT_EVIDENCE_ATLAS_AGENT.md](file:///d:/PROJECTS/RagFlowMaster/_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/handoff-evidence-atlas/HANDOFF_PROMPT_EVIDENCE_ATLAS_AGENT.md), thi công theo kỷ luật `EDSEA-CHARTER-2026-V1` + `:3071` (`atlas-human-uat-like`), rồi nộp **Return Evidence Bundle** về phiên Đầu não thẩm định.
- **Tách bạch 100% vai trò thực thi (0 nhãn `Hybrid`):**
  - `[🤖 AI-CODING]` (Stories 1, 2): Lập trình, migration `116`, unit/integration tests bên `EVIDENCE-ATLAS`.
  - `[👤 HUMAN]` (`hitl: true`, Story 3 — `H1` + Cổng C3): Cấp bí mật API Key/OAuth, cấu hình Connector UI & SSRF/TLS, chọn `embd_id`, áp P0 `sop_qltn.yaml`/`rerank_id`/Prompt, nhúng iframe Widget & bấm duyệt C3.
  - `[🤖 AI-QA]` (Story 4): Thẩm định độc lập Handback EvidenceAtlas (`G1-GATE-01`), kiểm thử E2E liên kho thật (`G1-GATE-02`) & Pilot BQL Benchmark (`G1-GATE-03`).

## Outcome

Khi hoàn tất 4 Story của Giai đoạn 1:
1. DagFlow `RestAPIConnector` kéo tự động, không bỏ sót và không nhân đôi chunk 100% tài liệu DocGen `?status=APPROVED` từ EvidenceAtlas vào **DataSet 1** (trong khi API `?status=DRAFT|ALL` của Atlas vẫn hoạt động nguyên vẹn cho các tính năng khác).
2. **100% ảnh Zero-Residue** được RAGFlow tự tải và lưu vào MinIO nội bộ (`img_id`), hiển thị sắc nét trên Carousel & Popover của Web Chat/Widget; **100% Video** hiển thị dạng hyperlink `[▶ Xem video](https://...)` mở phát mượt qua HTTP 206 Range từ Origin Link và tự thu hồi khi tài liệu gỡ xuất bản.
3. Khi bài bên Atlas chuyển `ARCHIVED`/`DRAFT` hoặc bị xóa (`deleted_at`), `OpenPrune` của DagFlow tự xóa sạch chunk/MinIO/Wiki tương ứng mà không để lại dữ liệu mồ côi.
4. Pilot Chat BQL (tách riêng với Cư dân) chạy trên DataSet 1 đạt **Avg ≤ 15K tokens/lượt, 0% Timeout 75s, S6 v2 PASS ≥ 85%**.

## Requirements

### Nhóm A — EvidenceAtlas Feed 1 Contract Upgrade (Story 1 · Hand off → `EVIDENCE-ATLAS`)
- **P1-REQ-01 (Bảo toàn Draft & Tương thích ngược):** `GET /api/v1/project/documents` (và `/api/v1/projects/:projectId/documents`) **PHẢI giữ nguyên** mặc định `status=APPROVED` và **giữ nguyên** hỗ trợ `?status=DRAFT`, `?status=ALL`, `?status=APPROVED,ARCHIVED` cũng như `?page=&limit=` cho các consumer hiện hữu. Không được chặn hoặc từ chối truy vấn Draft của các hệ tính năng khác.
- **P1-REQ-02 (Keyset Cursor, Digest, ETag & Drift Filter):** Nâng cấp `handlePublicListDocuments` (`apps/server/src/index.ts:13375-13566`) hỗ trợ đồng thời:
  - Khi có `?cursor=<token>` hoặc `?pagination=cursor`: sắp xếp ổn định `ORDER BY d.updated_at ASC, d.document_id ASC` với keyset `(d.updated_at, d.document_id) > ($cursorTs, $cursorId)`, trả `next_cursor: string | null` và `has_more: boolean` khớp 100% với `RestAPIConnector` (`next_cursor_path: "$.next_cursor"`, `has_next_page_field: "has_more"`).
  - Bổ sung tham số tùy chọn `?exclude_breaking_drift=true` (mặc định `false` để tương thích ngược; khi `true` lọc `UPPER(COALESCE(d.stale_severity, 'FRESH')) <> 'BREAKING_DRIFT'`).
  - Mỗi phần tử trong `items[]` trả bổ sung `canonical_digest` (từ `document_revisions.canonical_digest`), `revision_number`, `stale_severity`, và header HTTP `ETag` mạnh/yếu cho trang hiện tại (hỗ trợ `If-None-Match` → `304 Not Modified`).
- **P1-REQ-03 (Đồng bộ Tài liệu Cấu hình UI):** Cập nhật `apps/admin/src/components/IntegrationApiDocDrawer.tsx:105-198` phản ánh đúng cấu hình chuẩn cho DagFlow: `query_params: status=APPROVED&exclude_breaking_drift=true&limit=50`, `content_format: "markdown"`, `content_fields: "content_markdown"`, `title_field: "title"`, `pagination_type: "cursor"`, `cursor_param: "cursor"`, `next_cursor_path: "$.next_cursor"`.

### Nhóm B — EvidenceAtlas Deterministic Media Bridge (Ảnh vs Video) & Soft-Delete Tombstone (Story 2 · Hand off → `EVIDENCE-ATLAS`)
- **P1-REQ-04 (Deterministic Revision-Bound Media Endpoint + HTTP 206 Range):** Xây mới endpoint `GET /api/v1/public-media/projects/:projectId/artifacts/:artifactFile` (nhận query `?rev=<revisionId>&sig=<hmacSha256>`) KHÔNG yêu cầu Admin Session:
  - Xác thực chữ ký `sig = HMAC-SHA256(MEDIA_SIGNING_SECRET, "${projectId}:${revisionId}:${artifactId}")` bằng `crypto.timingSafeEqual`.
  - Xác thực DB 3 lớp: (1) `browser_artifacts` tồn tại đúng `project_id` + `redaction_status = 'REDACTED_VERIFIED'`; (2) `document_revisions` tồn tại đúng `(project_id, revision_id)`; (3) `documents` gắn `current_revision_id = revision_id` đang có `lifecycle_status = 'APPROVED'` và `deleted_at IS NULL` (nếu đã Archive/Draft/Delete → trả `403/404` tự thu hồi tức thì!).
  - Hỗ trợ đầy đủ HTTP `Range` (`206 Partial Content` + `Accept-Ranges: bytes`) cho video `.mp4`/`.webm` (tái sử dụng logic từ `apps/server/src/index.ts:8575-8611`).
  - Đồng thời sửa lỗi đường dẫn thiếu route `/api/admin/projects/:pid/artifacts/:aid` tại `apps/server/src/artifact-store-service.ts:1334` chuẩn hóa về cùng quy ước.
- **P1-REQ-05 (Rewrite Markdown chuẩn RAGFlow cho Ảnh & Video):** Trong `handlePublicListDocuments` (và helper `rewriteCanonicalMarkdownForExternalFeed`):
  - **Đối với Ảnh (`.png`/`.jpg`/`.jpeg`/`.webp`/`.gif` hoặc không đuôi):** Rewrite mọi `/api/admin/projects/:pid/(playground/browser-artifacts|artifacts)/:aid` thành URL tuyệt đối tất định `${publicOrigin}/api/v1/public-media/projects/:pid/artifacts/:aid.png?rev=:rev&sig=:sig`. Đảm bảo **mỗi cú pháp ảnh `![alt](url)` nằm trên một đoạn (paragraph) riêng biệt có dòng trống trước/sau** để `findBlockImage` của RAGFlow không bỏ sót ảnh thứ 2.
  - **Đối với Video (`.mp4`/`.webm`):** Rewrite mọi cú pháp ảnh video `![caption](/api/admin/.../:aid.(mp4|webm))` thành **hyperlink Markdown `[▶ ${caption}](${publicOrigin}/api/v1/public-media/projects/:pid/artifacts/:aid.mp4?rev=:rev&sig=:sig)`** (tuyệt đối KHÔNG giữ dấu `!` trước `[` để `MarkdownParser` không tải nhầm video làm `img_id`).
  - URL sinh ra phải **bất biến 100% theo `(projectId, revisionId, artifactId)`** để `contentFingerprint(blob)` của `RestAPIConnector` không đổi khi tài liệu không sửa.
- **P1-REQ-06 (Migration `116` Soft-Delete Tombstone & Sync Index):** Tạo migration append-only `db/migrations/116_document_soft_delete_and_feed_sync_indexes.sql` (không sửa `001..115`):
  - Bổ sung `deleted_at TIMESTAMPTZ NULL`, `deleted_by VARCHAR(128) NULL` trên bảng `documents` và index `idx_documents_feed_sync ON documents(project_id, lifecycle_status, updated_at ASC, document_id ASC) WHERE deleted_at IS NULL`.
  - Cập nhật `DELETE /api/admin/projects/:pid/documents/:id` (`apps/server/src/index.ts:11368-11400`) thực hiện soft-delete (`SET deleted_at = NOW(), lifecycle_status = 'ARCHIVED', updated_at = NOW()`) thay vì xóa cứng `DELETE FROM documents`; mọi truy vấn đọc mặc định thêm `d.deleted_at IS NULL` để tài liệu bị xóa tự biến mất khỏi `?status=APPROVED` cho `OpenPrune` dọn sạch vector trên DagFlow, đồng thời cung cấp `GET /api/v1/project/documents/tombstones?since=<ISO>` (tùy chọn cho audit/webhook sau này).

### Nhóm C — Cấu Hình P0 DataSet 1, Tác Vụ `[👤 HUMAN]` (`H1`) & Cổng Nghiệm Thu GĐ1 (Stories 3 & 4)
- **P1-REQ-08 (Cấu hình P0 Prompt, `rerank_id` & Wiki Preset `sop_qltn.yaml` cho DataSet 1):** Áp dụng trực tiếp khi thiết lập DataSet 1 & Bot Pilot BQL trên Docker Desktop cục bộ (`http://localhost:3060`) ở bước `[H1]`: bật `rerank_id`, sử dụng preset Wiki chọn lọc `sop_qltn.yaml`, cấu hình System Prompt chuẩn (gỡ lệnh ép `search_knowledge_articles` & `schema-list` tĩnh, giữ trần token ≤ 15K/lượt & Hard Cap 64K/run).
- **P1-REQ-10 (`[👤 HUMAN · H1]` Runbook Cấu hình & Tách Bot Pilot BQL):** Người dùng thực thi đầy đủ danh sách tác vụ HITL tường minh: (1) tạo API Key `guides:read` 1-1 dự án trên Atlas; (2) tạo DataSet 1 trên DagFlow và chốt 1 `embd_id` chuẩn duy nhất (ghi nhận để dùng chung cho DataSet 2 ở GĐ2); (3) điền cấu hình `RestAPIConnector` (`?status=APPROVED`, `content_format=markdown`, `pagination_type=cursor`, bật `Advanced settings` → `poll_timestamp_field`, `prune_freq`) — theo dõi thực tế xem `Test Connection` / Edit có làm rơi `poll_timestamp_field` hoặc lỗi `query_params` không; (4) mở kết nối TLS công khai hoặc bật `ALLOW_ANY_HOST=1` nếu nội bộ DC CMC; (5) tạo Bot Pilot BQL tách biệt hoàn toàn với Cư dân + Telegram Bot Token / mã nhúng iframe Widget.
- **P1-REQ-11 (Control Brain Independent Audit đối với Bàn giao EvidenceAtlas):** Phiên Đầu não thực hiện thẩm định chéo độc lập **Return Evidence Bundle** từ Agent EvidenceAtlas ngay sau khi Story 2 hoàn tất, **trước khi** mở Story 3 (`H1`): đối chiếu code diff, migration `116`, `verify:disciplines = 0`, `AD-10 deletions = 0`, HTTP `200/206/304/403` thật trên `:3071` và `collect-defect-radar = 0`.
- **P1-REQ-12 (Nghiệm thu E2E 3 Stage Gates GĐ1):** Chạy kiểm chứng liên thông thật giữa EvidenceAtlas và DagFlow (`:3071` ↔ `:3060` → Staging) xác nhận: (1) 100% bài `APPROVED` lên DS1 & 0% `DRAFT` bị kéo vào DS1 dù API Atlas vẫn mở Draft; (2) 0% re-embed thừa khi resync bài không đổi; (3) 100% ảnh hiện Carousel từ MinIO RAGFlow & 100% Video mở phát Range 206; (4) Archive/Delete 1 bài thử nghiệm → `OpenPrune` xóa sạch chunk & link media trả 403/404; (5) Chạy S6 v2 đạt PASS ≥ 85%, Avg ≤ 15K tokens/lượt, 0% Timeout 75s. *(Nếu kiểm thử thật phát hiện bug UI/runtime cụ thể trên DagFlow thì mới mở hotfix đúng lỗi đó.)*

## Invariants

- **INV-1 — preserve-atlas-draft-api:** Tuyệt đối **không** chặn hay xóa bỏ tham số `?status=DRAFT|ALL` trên EvidenceAtlas; việc chỉ lấy tài liệu chính thức được thực thi bằng tham số chuẩn `?status=APPROVED` ở phía DagFlow `RestAPIConnector`.
- **INV-2 — pull-first-deterministic-sync:** Đồng bộ đi 100% theo hướng DagFlow PULL (`RestAPIConnector`); mọi URL media sinh trong `content_markdown` phải bất biến theo `(projectId, revisionId, artifactId)` để không làm nhiễu `contentFingerprint(blob)`.
- **INV-3 — media-image-vs-video-separation:** Ảnh được RAGFlow copy lưu vào MinIO riêng (`img_id`, bắt buộc 1 ảnh/đoạn); Video dùng Origin Link bền vững dạng hyperlink `[▶ ...](https://...)` (cấm giữ cú pháp `![...](...mp4)` và cấm kỳ vọng RAGFlow parse video).
- **INV-4 — explicit-owner-no-hybrid:** Mọi ticket và hạng mục chỉ định tường minh duy nhất 1 vai trò (`[🤖 AI-CODING]`, `[🤖 AI-OPS]`, `[🤖 AI-QA]`, hoặc `[👤 HUMAN]`); tuyệt đối không dùng nhãn `Hybrid` mơ hồ.
- **INV-5 — repo-disciplines-and-append-only:** Phía `RagFlowMaster` giữ thuần Go + bảo toàn 9 cụm tính năng custom + kiểm chứng trên Docker Desktop `:3060`; phía `EVIDENCE-ATLAS` tuân thủ `EDSEA-CHARTER-2026-V1`, `D1–D11`, `AD-10` (`deletions === 0`), migration append-only `116_*` (không sửa `001..115`) và kiểm chứng trên `:3071`.
- **INV-6 — pilot-bql-isolation:** Trong GĐ1 (chưa có Customer Signed JWT ở GĐ3), Bot Pilot BQL phải tách biệt hoàn toàn với bất kỳ kênh/widget Cư dân nào để bảo đảm `0%` rò chéo quyền.

## Boundaries & Explicit Non-Goals (GĐ1)

- **NGOÀI PHẠM VI GĐ1 (đã phân bổ sang GĐ2–GĐ4):**
  - Không làm Luồng 2 (`external_knowledge_sources` Pull Feed 2, PII Scrubber, DataSet 2) → GĐ2.
  - Không làm Customer Signed JWT, Fair-Use Rate Limit, PII Scrubber trước LLM/Langfuse, Hard Cap Budget → GĐ3.
  - Không làm Go Adapter Zalo OA, Live Human Handoff, T0 Cache nối Canvas Agent, FinOps Provider fix, Scope `REJECT_OOS` → GĐ4.
  - Không triển khai Push Outbox JSON từ Atlas sang RAGFlow; không triển khai Video Parser trong Go RAGFlow hay Layer 4 Auto-Video/TTS.

## Done when

Toàn bộ 4 Story ở trạng thái `done` và vượt đủ **3 Cổng Nghiệm Thu GĐ1 (`G1-GATE-01` .. `G1-GATE-03`)**:
1. **`G1-GATE-01` (EvidenceAtlas Handback Verified):** Return Evidence Bundle từ Agent `EVIDENCE-ATLAS` được Control Brain thẩm định PASS: migration `116` idempotent, `verify:disciplines = 0`, `typecheck/build` sạch, `:3071` `collect-defect-radar = 0`, API `?status=DRAFT` vẫn chạy nguyên vẹn, `?status=APPROVED&pagination=cursor` + `ETag` + `public-media` (200 ảnh / 206 video / 403 khi archive) PASS 100%.
2. **`G1-GATE-02` (End-to-End Pull + Media + Prune Verified):** Cấu hình `[H1]` (Story 3) thành công trên `:3060` (giữ nguyên 9 cụm tính năng custom), kéo thật ≥ 10 tài liệu DocGen `APPROVED` (có ít nhất 1 bài nhiều ảnh và 1 bài có Video) vào DataSet 1 (`embd_id` cố định): `0%` Draft lọt vào DS1, `0%` re-embed thừa khi resync, `100%` ảnh hiển thị trên Carousel từ MinIO RAGFlow, `100%` Video bấm mở phát mượt qua HTTP 206, cập nhật sửa bài không nhân đôi chunk, Archive/Delete 1 bài thử nghiệm → `OpenPrune` dọn sạch chunk & media tự thu hồi `403/404`.
3. **`G1-GATE-03` (Pilot BQL Quality & Cost Gate):** Chạy bộ kiểm định Pilot BQL (S6 v2 / tập mẫu Kho 1) đạt **PASS ≥ 85%**, **Avg ≤ 15.000 tokens/lượt**, **0% Timeout 75s**, **0% rò chéo BQL/Cư dân**.

## Notes

- **Decision (2026-12-21):** Bảo toàn tham số `?status=DRAFT|ALL` trên EvidenceAtlas theo chỉ đạo của Chủ sở hữu sản phẩm; DagFlow lọc chính thức bằng `?status=APPROVED`.
- **Decision (2026-12-21):** Dùng Deterministic Revision-Bound Media Token (`?rev=<revisionId>&sig=<hmac>`) thay cho random-expiry presigned URL để giữ `contentFingerprint(blob)` bất biến trên `RestAPIConnector` và đảm bảo Origin Link Video sống bền vững theo vòng đời bản `APPROVED`.
- **Decision (2026-12-21):** Áp dụng mô hình Đầu não Kiểm soát tại phiên `RagFlowMaster`; toàn bộ thay đổi mã nguồn `EVIDENCE-ATLAS` được bàn giao qua Handoff Pack (`HANDOFF_SPEC` + `HANDOFF_PROMPT`) cho một phiên Agent duy nhất chạy tại kho `EVIDENCE-ATLAS`.
- **Decision (2026-12-21 — Rút gọn Hướng 1):** Gỡ bỏ Track B (`P1-REQ-07`, `P1-REQ-09`, `handoff-ragflow/`, `story-p1-3` cũ) vì `RagFlowMaster` đã có sẵn `RestAPIConnector` (38 unit tests) và `MarkdownParser` (34 unit tests). Không mở phiên Coding-Agent trùng lặp; dồn kiểm chứng `RestAPIConnector`, UI `show_advanced`/`query_params`, và P0 config (`P1-REQ-08`) sang kết nối thật `:3071 ↔ :3060` ở Stories 3 & 4 — chỉ sửa code DagFlow nếu kiểm thử thật lộ bug.
