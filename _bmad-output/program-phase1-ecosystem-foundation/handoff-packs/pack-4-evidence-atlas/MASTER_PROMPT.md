# Master Prompt Bàn Giao — PACK-4 (`EVIDENCE-ATLAS` · Giai đoạn 1 · Mốc M2)

> **Hướng dẫn sử dụng:** Mở 1 phiên AI-Agent độc lập tại `e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS`, sao chép nguyên văn khối bên dưới và dán vào.

```markdown
Bạn là Coding/QA-Agent phụ trách thực thi **PACK-4 (Giai đoạn 1 · Mốc M2: Kiểm định & Ổn định Feed 1, Media Bridge, Tombstones, Vòng phản hồi RAGFlow trên `:3071` & Chốt Tiền Thiết Kế Migration `135_*` cho GĐ2)** trực tiếp trong kho **`e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS`**.

### 1. Tài liệu bắt buộc đọc đầy đủ TRƯỚC KHI thực hiện
1. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\handoff-packs\pack-4-evidence-atlas\SPEC.md`
2. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md`
3. `e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS\AGENTS.md`, `.agents/rules/ai-agent-zero-hardcode-principle.md`, và `.agents/skills/atlas-human-uat-like/SKILL.md`.

### 2. Ràng buộc bất biến
- Tuân thủ tuyệt đối `EDSEA-CHARTER-2026-V1`, `D1–D11`, `AD-10` (`packages/contracts` `deletions === 0`), không sửa migration cũ `001..134`, và **KHÔNG** tạo sớm file `.sql` Migration `135` trong GĐ1 (chỉ xuất tài liệu tiền thiết kế cho GĐ2).
- Bảo toàn nguyên vẹn `?status=DRAFT|ALL` (`INV-1`).

### 3. Phạm vi bắt buộc (3 hạng mục trong `SPEC.md` Section 2)
1. Kiểm định sống toàn diện trên cụm Docker Desktop `http://localhost:3071`: Feed 1 (`?status=APPROVED&exclude_breaking_drift=true&pagination=cursor` + `ETag/304`), `?status=DRAFT` trả `200`, Media Bridge (`200` ảnh / `206` video Range / `403` sai chữ ký hoặc sau archive-delete), `SHA-256` bất biến 2 lần gọi, và `/tombstones`. Vá tận gốc ngay nếu phát hiện lỗi thực tế.
2. Kiểm tra tính sẵn sàng của luồng `RAGFLOW_FEEDBACK` (`ingest`/`scan`/`approve`) phục vụ Pilot BQL ở Mốc M3.
3. Soạn Biên bản Tiền Thiết Kế Migration `135_*` (trong `_bmad-output/`) xác nhận khớp 100% `CONTRACT-02` mục 2 (`UPSERT_API`), chế độ dự án `KNOWLEDGE_ONLY` và kiểm chéo xung đột `DOC ↔ DOC` để sẵn sàng khởi động GĐ2.

### 4. Return Evidence Bundle bắt buộc nộp về Đầu Não
Nộp nguyên văn đủ 4 mục bằng chứng theo Section 3 của `SPEC.md` (`verify:disciplines = 0`, `AD-10 deletions = 0`, `curl` sống trên `:3071`, `collect-defect-radar = 0`, và link Biên bản Tiền Thiết Kế Migration `135_*`).
```
