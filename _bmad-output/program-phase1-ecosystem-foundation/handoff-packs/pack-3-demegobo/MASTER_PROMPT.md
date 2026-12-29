# Master Prompt Bàn Giao — PACK-3 (`DemegoBO` · Giai đoạn 1 · Mốc M1)

> **Hướng dẫn sử dụng:** Mở 1 phiên AI-Agent độc lập tại `e:\HEADLESS_CORE_2025\DemegoBO`, sao chép nguyên văn khối bên dưới và dán vào. Phiên này chạy song song ngay ở Tuần 1–2 (Mốc M1).

```markdown
Bạn là Coding-Agent phụ trách thực thi **PACK-3 (Giai đoạn 1 · Mốc M1: Vá 5 lỗ hổng bảo mật & chất lượng trên đường đồng bộ tri thức `ragflow-sync` và khóa nguồn theo `CONTRACT-03`)** trực tiếp trong kho **`e:\HEADLESS_CORE_2025\DemegoBO`**.

### 1. Tài liệu bắt buộc đọc đầy đủ TRƯỚC KHI lập kế hoạch hoặc sửa mã
1. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\handoff-packs\pack-3-demegobo\SPEC.md`
2. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-03-demegobo-hardened-sync-boundary.md`
3. `e:\HEADLESS_CORE_2025\DemegoBO\AGENTS.md` và `e:\HEADLESS_CORE_2025\DemegoBO\GEMINI.md`
4. Đọc trực tiếp các file hiện hành trước khi sửa:
   - `apps/backend/src/modules/meetings/meetings.controller.ts` & `meetings.service.ts` (~1330-1384, ~4441-4864)
   - `apps/backend/src/modules/documents/documents.controller.ts` & `documents.service.ts` (~5830-5920, ~6203-6373)
   - `apps/backend/src/modules/ai/ai-audio.service.ts` (~150-170, ~450-535)
   - `apps/backend/test/ragflow-sync.e2e-spec.ts`

### 2. Ràng buộc bất biến
- Tuân thủ tuyệt đối `DemegoBO/AGENTS.md`: không viết mới kiểm tra cứng `role === 'ADMIN'`; chạy QA critique nếu sửa đổi schema/DTO/UI; **BẮT BUỘC deploy & publish đầy đủ cả `meeting-backend` và `meeting-frontend` lên Docker Desktop (`:3050` & `:3051`)** trước khi hoàn thành.
- Không phá vỡ luồng họp/tài liệu hiện hữu của nhân viên trên Web BO.

### 3. Phạm vi bắt buộc (5 yêu cầu trong `SPEC.md` Section 2)
1. **`BO-SEC-01`:** Chặn cứng `includePrivate=true` khi gọi bằng `BO_API_KEY` trên cả `meetings/ragflow-sync` và `documents/ragflow-sync`; sửa fallback `visibility` về `PRIVATE`.
2. **`BO-SEC-02`:** Chỉ xuất tài liệu thỏa `isOfficial === true` hoặc `visibility === PUBLIC` (không tự động xuất tệp `INTERNAL` độc lập chưa duyệt).
3. **`BO-QUAL-01`:** Dừng sinh dữ liệu giả lập `local-fallback` dưới trạng thái `COMPLETED` trong `AiAudioService`; lọc cứng `status === 'COMPLETED'`, `summary.status === 'COMPLETED'` và loại `local-fallback` ở `syncMeetingsForRagflow`.
4. **`BO-QUAL-02`:** Che PII (email/SĐT) trong payload sync; sửa đọc đúng `ai.deadline`; trích sạch phần Quyết định (tách khỏi Mục IV tồn đọng chưa chốt); bổ sung `recurringGroupId`, `recurrenceIndex`, `linkedProjects` vào `metadata`.
5. **`BO-QUAL-03`:** Loại trừ tệp phiên âm `.txt` tự sinh (`phiên-âm-ai` / `transcript`) khỏi `documents/ragflow-sync`; cập nhật ghi chú hướng dẫn trong `apps/frontend/src/data/guide-data.ts` về mô hình Đơn cổng EvidenceAtlas.

### 4. Kiểm chứng & Return Evidence Bundle bắt buộc nộp về Đầu Não
Mở rộng & chạy PASS `apps/backend/test/ragflow-sync.e2e-spec.ts`, chạy build BE & FE (`npm run type-check && npm run build`), deploy thật lên Docker Desktop `:3050/:3051`, và nộp nguyên văn đủ 4 mục bằng chứng theo Section 3 của `SPEC.md`.
```
