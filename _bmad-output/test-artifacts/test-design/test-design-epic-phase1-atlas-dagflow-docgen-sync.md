# Kế Hoạch Kiểm Thử & Quản Trị Rủi Ro (TEA Test Design) — Epic Giai đoạn 1: Liên Thông DocGen EvidenceAtlas → DataSet 1 DagFlow

- **Vai trò biên soạn:** 🧪 Murat — Master Test Architect (`bmad-tea-test-design`)
- **Epic tham chiếu:** [epic-phase1-atlas-dagflow-docgen-sync.md](file:///d:/PROJECTS/RagFlowMaster/_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/epic-phase1-atlas-dagflow-docgen-sync.md)
- **Kiến trúc tham chiếu:** [arch-epic-phase1-atlas-dagflow-docgen-sync.md](file:///d:/PROJECTS/RagFlowMaster/_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/arch-epic-phase1-atlas-dagflow-docgen-sync.md)
- **Môi trường kiểm chứng:** EvidenceAtlas Docker Desktop `:3071` (`atlas-human-uat-like`) ↔ DagFlow Docker Desktop `:3060` + Go Unit/Integration (`bash build.sh --test`).

---

## 1. Ma Trận Đánh Giá Rủi Ro (Risk-Based Test Strategy)

| Risk ID | Rủi ro kỹ thuật / vận hành | Xác suất | Tác động | Mức độ | Biện pháp kiểm thử bắt buộc |
|---|---|---:|---:|---|---|
| **R1-01** | Bít nhầm `?status=DRAFT\|ALL` trên Atlas làm vỡ các hệ tính năng nội bộ khác | Trung bình | Cao | **P0** | Test hồi quy bắt buộc: `GET /api/v1/project/documents?status=DRAFT` và `?status=ALL` vẫn trả `200 OK` đúng tập bản nháp; đồng thời DagFlow truyền `?status=APPROVED` nhận `0` bài Draft. |
| **R1-02** | URL Signed Media thay đổi theo mỗi lần gọi (ví dụ chứa `exp=now+15m`) làm lệch `contentFingerprint(blob)` gây bão re-embed & re-Wiki trên DagFlow | Cao | Cao | **P0** | Test tính bất biến: gọi Feed 1 hai lần cách nhau ≥ 2 giây trên cùng revision → `content_markdown` giống nhau từng byte (`SHA-256` bằng nhau) → `RestAPIConnector` giữ nguyên `Fingerprint`. |
| **R1-03** | Nhiều ảnh nằm chung 1 đoạn văn khiến `findBlockImage` của RAGFlow làm rơi mất ảnh thứ 2 trở đi | Cao | Trung bình | **P0** | Test tài liệu có 3 ảnh liên tiếp → sau rewrite, mỗi ảnh nằm trên 1 đoạn riêng cách bằng `\n\n` → `MarkdownParser` tạo đủ 3 chunk có `img_id` khác rỗng và lưu đủ 3 object vào MinIO. |
| **R1-04** | Cú pháp video `![cap](...mp4)` không được đổi sang `[▶ cap](...mp4)` khiến `MarkdownParser` tải nhầm `.mp4` thành ảnh vỡ & xóa mất link video | Cao | Cao | **P0** | Test tài liệu chứa video `.mp4`/`.webm` → Feed 1 xuất hyperlink `[▶ ...]`, KHÔNG còn `!` đứng trước → `MarkdownParser` giữ nguyên link trong text chunk, không gọi `fetchImage` cho `.mp4`, và `GET` link video hỗ trợ `Range: bytes=0-1023` trả `206 Partial Content`. |
| **R1-05** | Tài liệu bị Archive / hạ về Draft / Soft-Delete nhưng ảnh/video vẫn tải được qua URL cũ hoặc chunk cũ vẫn còn trong DS1 | Trung bình | Cao | **P0** | Test thu hồi 2 đầu: (a) hạ/xóa bài bên Atlas → gọi lại URL `/api/v1/public-media/...` trả `403/404`; (b) chạy `OpenPrune` trên DagFlow → `deleteDocEngineData` xóa sạch chunk, ảnh MinIO & bắn `doc_deleted` Wiki. |
| **R1-06** | `RestAPIConnector` để nhầm `content_format: "text"` (mặc định UI) khiến RAGFlow lưu `.txt` và bỏ qua tải ảnh, hoặc `getFilteredValues()` cắt mất `poll_timestamp_field` khi `show_advanced` tắt | Cao | Cao | **P1** | Kiểm tra cứng trong Runbook `[H1]` (`content_format=markdown`, bật `Advanced settings` → `poll_timestamp_field`) và xác minh trực tiếp kết quả sync thật ở `TC-P1-07`. |
| **R1-07** | Phân trang cursor bị kẹt vòng lặp (`ErrSyncResumeInvalid`) hoặc sót bài khi có bài sửa giữa chừng | Trung bình | Cao | **P1** | Test 125 tài liệu (3 trang `limit=50`) + cập nhật 1 tài liệu giữa chừng: `next_cursor` tiến đơn điệu, không trùng lặp, trả đủ 100% tài liệu, cursor hỏng trả `400 INVALID_CURSOR`. |
| **R1-08** | SSRF Guard của DagFlow (`ssrf.go`) chặn kết nối nội bộ sang Atlas trong môi trường Docker cục bộ / DC CMC | Cao | Trung bình | **P1** | Test chứng minh SSRF chặn IP private khi `ALLOW_ANY_HOST` tắt và thông suốt khi dùng public TLS domain hoặc bật `ALLOW_ANY_HOST=1` có kiểm soát. |
| **R1-09** | Pilot Chat BQL vẫn đốt >15K tokens hoặc timeout 75s do System Prompt cũ / tắt `rerank_id` | Trung bình | Cao | **P0** | Chạy bộ kiểm định S6 v2 / tập mẫu Kho 1 trên `:3060`: kiểm chứng `Avg_Tokens <= 15,000`, `Timeout = 0%`, `PASS >= 85%`. |

---

## 2. Ma Trận Kiểm Thử Hợp Đồng & E2E (Traceability: `P1-REQ-01..06, 08, 10..12`)

> *Ghi chú (2026-12-21 — Hướng 1):* Bỏ test mock trùng lặp `TC-P1-05` (`P1-REQ-07`) và rà soát code trước `P1-REQ-09` do `RagFlowMaster` đã có sẵn 38 unit tests cho `RestAPIConnector` và 34 unit tests cho `MarkdownParser`; dồn kiểm chứng liên thông sang kết nối thật `:3071 ↔ :3060` tại `TC-P1-07`.

| Test ID | Mức ưu tiên | Cover REQ | Tầng kiểm thử | Điều kiện đầu vào & Thao tác | Kết quả quan sát bắt buộc (Pass Criteria) | Người chạy |
|---|---|---|---|---|---|---|
| **TC-P1-01** | **P0** | `P1-REQ-01` | Atlas API + UAT `:3071` | Gọi `GET /api/v1/project/documents` với 3 biến thể: không truyền `status`, `?status=DRAFT`, `?status=ALL`, `?status=APPROVED` | Không truyền & `?status=APPROVED` chỉ trả `APPROVED` (`deleted_at IS NULL`); `?status=DRAFT` và `?status=ALL` vẫn trả đúng bản Draft (không bị 403/bít lỗ) | Agent Atlas (`:3071`) |
| **TC-P1-02** | **P0** | `P1-REQ-02` | Atlas Unit + API | Tạo ≥ 5 tài liệu `APPROVED` (gồm 1 bài `stale_severity = BREAKING_DRIFT`); gọi `?status=APPROVED&exclude_breaking_drift=true&pagination=cursor&limit=2` hết các trang + gửi lại `If-None-Match` | Đi hết 100% bài không drift theo thứ tự `updated_at ASC, document_id ASC`, không trùng/sót, có `canonical_digest`/`revision_number`, `next_cursor=null` ở trang cuối; `If-None-Match` trả `304`; cursor rác trả `400` | Agent Atlas |
| **TC-P1-03** | **P0** | `P1-REQ-04,05` | Atlas API + Security | Lấy URL ảnh & video từ Feed 1 của 1 bài `APPROVED` có 2 ảnh liền nhau + 1 video `.mp4`; gọi ẩn danh (không Cookie/API Key) với: (a) đúng `sig`, (b) sửa 1 ký tự `sig`, (c) `Range: bytes=0-1023` trên video, (d) bài có artifact chưa `REDACTED_VERIFIED` | (a) Ảnh trả `200 image/png`; (b) sai `sig` trả `403`; (c) Video trả `206 Partial Content` + `Accept-Ranges: bytes`; (d) chưa redact trả `403`; Markdown có 2 ảnh tách `\n\n` và video dạng `[▶ ...](https://...)` không có `!`; gọi lại lần 2 ra `content_markdown` giống 100% | Agent Atlas |
| **TC-P1-04** | **P0** | `P1-REQ-06` | Atlas DB + API | Chạy migration `116` 2 lần; gọi `DELETE /api/admin/projects/:pid/documents/:id` cho 1 bài `APPROVED` | Migration idempotent 0 lỗi; bản ghi vẫn còn trong DB với `deleted_at IS NOT NULL`, `lifecycle_status='ARCHIVED'`; biến mất khỏi `?status=APPROVED`; URL `/api/v1/public-media/...` của bài đó lập tức trả `403/404`; xuất hiện trên `/tombstones?since=...` | Agent Atlas |
| **TC-P1-06** | **P1** | `P1-REQ-03,10` | FE UI Check | Kiểm tra `IntegrationApiDocDrawer.tsx` (Atlas `:3071`) & thao tác lưu/Test Connection `REST_API` trên DagFlow `:3060` ở bước `[H1]` | Bảng hướng dẫn Atlas khớp `cursor` + `content_format=markdown`; UI DagFlow lưu đúng `query_params`, `content_format=markdown`, `poll_timestamp_field` và `Test Connection` trả `200` | Agent Atlas + `[👤 HUMAN]` |
| **TC-P1-07** | **P0** | `P1-REQ-10,12` | E2E Live (`:3071` ↔ `:3060`) | `[👤 HUMAN · H1]` cấu hình Connector thật vào DS1 (`embd_id` cố định, `sop_qltn.yaml`), chạy Sync lần 1 → Sync lần 2 → sửa 1 bài → Archive/Delete 1 bài → chạy Prune | Lần 1 kéo đủ 100% bài `APPROVED`, `0` bài Draft, đuôi `.md`; Lần 2 không re-embed bài cũ; sửa bài không nhân đôi chunk (`RerunWithDelete`); Archive/Delete bài bị xóa sạch khỏi DS1 & URL media cũ trả `403/404`; Chat/Widget hiện Carousel ảnh sắc nét từ MinIO RAGFlow và bấm mở được Video Range 206 | `[👤 HUMAN]` + `[🤖 AI-QA]` |
| **TC-P1-08** | **P0** | `P1-REQ-08,12` | Pilot BQL Benchmark | Chạy tập câu hỏi Pilot BQL (S6 v2 / mẫu Kho 1) trên Bot BQL tách riêng | `PASS >= 85%`, `Avg_Tokens <= 15,000`, `Timeout 75s = 0%`, `rerank_id` hoạt động, `0%` dùng chung token/kênh với App Cư dân | `[🤖 AI-QA]` |

---

## 3. Giao Thức Thẩm Định Độc Lập Của Đầu Não (Control Brain Acceptance Checklist)

Trước khi Đầu não chấp nhận hoàn tất bàn giao từ phiên Agent `EVIDENCE-ATLAS` (Stories 1 & 2) và cho phép `[👤 HUMAN]` chạy Story 3 (`H1`), Agent `EVIDENCE-ATLAS` **bắt buộc** nộp đủ 7 bằng chứng dưới đây để Đầu não kiểm tra chéo trực tiếp trên đĩa/API:

1. **Git Diff & Scope Hygiene:** Danh sách file đã sửa/tạo, xác nhận `db/migrations/001..115` `0` thay đổi, chỉ có `116_*` mới; `git diff --numstat -- packages/contracts` có `deletions === 0` (`AD-10`).
2. **Static & Discipline Gates:** Output nguyên văn của `npm run verify:disciplines` (`0` vi phạm `D1–D11`), `npm run typecheck`, `npm run build`.
3. **Unit/Integration Test Output:** Kết quả PASS 100% của bộ test mới cho Feed 1 (`cursor`, `ETag`, `exclude_breaking_drift`, bảo toàn `?status=DRAFT|ALL`), Media Bridge (Ảnh `200`, Video `206`, sai chữ ký `403`, thu hồi sau archive/delete `403/404`, tách `\n\n` đa ảnh, đổi cú pháp video), và Soft-Delete Tombstone.
4. **Live Proof trên `:3071` (`atlas-human-uat-like`):**
   - `curl` thật cho `?status=APPROVED&pagination=cursor&exclude_breaking_drift=true&limit=2` (kèm response trang 1 + trang 2 + `304 Not Modified`).
   - `curl` thật cho `?status=DRAFT` chứng minh **không bị khóa**.
   - `curl -I` ẩn danh (không Cookie, không `X-API-KEY`) tới URL ảnh (trả `200 image/png`) và `curl -r 0-1023 -I` tới URL video (trả `206 Partial Content`).
   - So sánh SHA-256 của `content_markdown` giữa 2 lần gọi liên tiếp chứng minh **bất biến 100%**.
5. **Defect Radar:** Output `collect-defect-radar --since <iso>` trên `:3071` = `0` lỗi hệ thống/regression ngoài phạm vi.
6. **UI Doc Check:** Xác nhận `IntegrationApiDocDrawer.tsx` đã cập nhật đúng hướng dẫn `content_format: markdown` và `pagination_type: cursor`.
7. **Không vi phạm Zero-Hardcode:** Không hardcode `project_id`, `doc_id`, URL domain cứng hay secret cứng trong mã nguồn.
