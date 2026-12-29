# Handoff Spec — PACK-4: `EVIDENCE-ATLAS` (Ổn Định Feed 1, Media Bridge & Chốt Tiền Thiết Kế Migration 135)

- **Kho đích:** `e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS`
- **Cổng kiểm chứng:** Docker Desktop `http://localhost:3071` (`atlas-human-uat-like`)
- **Hợp đồng khóa bắt buộc:** `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md`
- **Tài liệu nội quy bắt buộc đọc:** `e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS\AGENTS.md`, `.agents/rules/ai-agent-zero-hardcode-principle.md`, `.agents/skills/atlas-human-uat-like/SKILL.md`.

---

## 1. Bất biến Bắt buộc (Hard Invariants)

1. Tuân thủ tuyệt đối `EDSEA-CHARTER-2026-V1`, `D1–D11`, `AD-10` (`git diff --numstat -- packages/contracts` `deletions === 0`), Zero-Hardcode principle và `atlas-human-uat-like` (`:3071`).
2. **Bảo toàn `INV-1`:** Giữ nguyên hỗ trợ `?status=DRAFT|ALL` trên `GET /api/v1/project/documents` cho các luồng nội bộ; RAGFlow tự lọc `?status=APPROVED`.
3. **Ranh giới Phạm vi GĐ1 vs GĐ2:** Trong GĐ1 **KHÔNG** tạo sớm Migration `135_*` hay sửa schema cho Feed 2 / `KNOWLEDGE_ONLY` / `DOC ↔ DOC` (những hạng mục đó thuộc GĐ2). GĐ1 tập trung: **(a)** xác minh & vá dứt điểm mọi lỗi tồn đọng (nếu có) trên Feed 1 + Media Bridge + Tombstones đang chạy thật trên `:3071`, và **(b)** đối soát & ký bản tiền thiết kế Migration `135_*` khớp 100% `CONTRACT-02`.

---

## 2. Phạm vi Thực hiện (Mốc M2 · Tuần 3–6)

1. **Kiểm định thực nghiệm toàn diện Feed 1 + Media Bridge + Tombstones trên `:3071`:**
   - Xác minh `GET /api/v1/project/documents?status=APPROVED&exclude_breaking_drift=true&pagination=cursor&limit=10` đi hết nhiều trang không lặp/sót, trả đúng `next_cursor`, `has_more`, `canonical_digest`, `revision_number`, `stale_severity`, `ETag` và `If-None-Match` trả `304`.
   - Xác minh `?status=DRAFT` vẫn trả `200` bình thường (`INV-1`).
   - Xác minh `rewriteCanonicalMarkdownForExternalFeed` tách 1 ảnh/đoạn, đổi video sang hyperlink `[▶ ...](https://...)`, và `SHA-256` của `content_markdown` bất biến 100% giữa 2 lần gọi liên tiếp.
   - Xác minh `GET /api/v1/public-media/...` trả `200` ẩn danh cho ảnh, `206 Partial Content` Range cho video, và tự thu hồi `403/404` ngay sau khi bài bị Archive/Soft-Delete + xuất hiện trong `/tombstones`.
   - *Nếu phát hiện bất kỳ lỗi thực tế nào trong các bước trên:* sửa tận gốc theo kỷ luật repo và kiểm chứng lại trên `:3071`.
2. **Kiểm định vòng phản hồi ngược từ RAGFlow (`RAGFLOW_FEEDBACK`):**
   - Xác nhận endpoint tiếp nhận phản hồi kém từ RAGFlow (`POST /feedback/ingest`, `scan`, `approve`) hoạt động sạch, sẵn sàng nhận phản hồi thật từ Pilot BQL ở Mốc M3.
3. **Biên bản Tiền Thiết Kế Migration `135_*` cho Giai đoạn 2 (Chỉ viết tài liệu thiết kế trong `_bmad-output/`, chưa tạo file `.sql`):**
   - Ghi nhận rõ các migration hiện hữu `001..134` (lưu ý `128` đã bị `128_test_scenario_verifications_caller_origin.sql` sử dụng) và chốt thiết kế Migration `135_*` cho GĐ2 bao gồm:
     - Feed 2 + `sensitivity_level` + `audience` + `effective_from/until` + `pii_redaction_enabled` + `deleted_at`/tombstones trên `external_knowledge_sources`.
     - `publication-dispatcher.ts` nối khớp 100% `PUT/DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key` của `CONTRACT-02`.
     - Chế độ dự án `KNOWLEDGE_ONLY` và động cơ kiểm chéo `DOC ↔ DOC` cho Đơn cổng BO-Demego.

---

## 3. Tiêu Chí Kiểm Chứng & Return Evidence Bundle Bắt Buộc

1. `git status --short` & `git diff --numstat` (chứng minh `001..134` không đổi, `packages/contracts` `deletions === 0`).
2. Output `npm run verify:disciplines` (`0` vi phạm), `npm run typecheck`, `npm run build`.
3. Output `curl` sống trên `:3071` cho đủ 4 nhóm kiểm định Feed 1, Draft, Media (`200`/`206`/`403`), SHA-256 bất biến và Tombstones + `collect-defect-radar --since <iso>` (`0` lỗi mới).
4. Đường dẫn file Biên bản Tiền Thiết Kế Migration `135_*` xác nhận khớp 100% `CONTRACT-02`.
