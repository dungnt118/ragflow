# Handoff Spec — PACK-3: `DemegoBO` (Khóa 5 Lỗ Hổng `ragflow-sync` & Dừng Đồng Bộ Trực Tiếp)

- **Kho đích:** `e:\HEADLESS_CORE_2025\DemegoBO`
- **Cổng kiểm chứng:** Docker Desktop `http://localhost:3050/api/v1` (BE) & `http://localhost:3051` (FE)
- **Hợp đồng khóa bắt buộc:** `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-03-demegobo-hardened-sync-boundary.md`
- **Tài liệu nội quy bắt buộc đọc:** `e:\HEADLESS_CORE_2025\DemegoBO\AGENTS.md`, `GEMINI.md`, `.agents/skills/qa-meetinghub-critique/SKILL.md`.

---

## 1. Bất biến Bắt buộc (Hard Invariants)

1. Tuân thủ 100% quy chuẩn `DemegoBO/AGENTS.md`: phân quyền qua `@RequirePermissions()` + `PermissionsGuard` / `AccessService.hasPermission()` (không viết mới kiểm tra cứng `role === 'ADMIN'`).
2. **Bắt buộc deploy & publish đầy đủ lên Docker Desktop (`:3050` & `:3051`)** trước khi nộp Return Evidence Bundle (`docker compose -f devops/docker-compose.yml --env-file devops/.env up -d --build meeting-backend meeting-frontend`).
3. Không phá vỡ các đường dùng nội bộ hợp lệ của `meetings` & `documents`; giữ nguyên đường dẫn API `/api/v1/meetings/ragflow-sync` và `/api/v1/documents/ragflow-sync` nhưng khóa chặt an toàn theo `CONTRACT-03` (sẵn sàng chuyển làm đầu vào duy nhất cho Đơn cổng EvidenceAtlas ở GĐ2).

---

## 2. Năm Hạng Mục Bắt Buộc Thực Thi (Mốc M1 · Tuần 1–2)

1. **`BO-SEC-01` — Chặn tuyệt đối rò rỉ cuộc họp `PRIVATE` qua `BO_API_KEY`:**
   - File gốc: `apps/backend/src/modules/meetings/meetings.controller.ts:151-177`, `meetings.service.ts:4657, 4674, 4761-4773`, `documents.controller.ts:92-119`, `documents.service.ts:6276-6292`.
   - Khi xác thực bằng khóa hệ thống (`currentUser.isSystemApiKey === true`): **cấm cứng** `includePrivate=true` (trả `403 FORBIDDEN` hoặc luôn cưỡng bức loại bỏ 100% cuộc họp `PRIVATE` và tài liệu gắn cuộc họp `PRIVATE`).
   - Sửa fallback `visibility` trong `buildMeetingRagPayload()` từ `MeetingVisibility.PUBLIC` về mặc định an toàn `MeetingVisibility.PRIVATE`.
2. **`BO-SEC-02` — Chặn tự động xuất tài liệu `INTERNAL` chưa duyệt:**
   - File gốc: `apps/backend/src/modules/documents/documents.service.ts:5830-5920, 6203-6373`.
   - Mặc định `documents/ragflow-sync` **chỉ xuất** tài liệu thỏa ít nhất 1 điều kiện rõ ràng: `isOfficial === true` HOẶC `visibility === PUBLIC` (hoặc có cờ opt-in tường minh `ragEligible === true` nếu bổ sung trên schema). Tuyệt đối không quét đại trà tài liệu `INTERNAL` tải lẻ (lương, hợp đồng, chi phí).
3. **`BO-QUAL-01` — Chặn dữ liệu giả lập `local-fallback` & cuộc họp chưa hoàn tất:**
   - File gốc: `apps/backend/src/modules/ai/ai-audio.service.ts:154-166, 456-531`, `meetings.service.ts:4710-4714`.
   - Khi Gemini STT lỗi hoặc thiếu key: **không** lưu transcript/summary bịa sẵn dưới trạng thái `COMPLETED` (chuyển rõ sang `FAILED` + báo lỗi trung thực).
   - Trong `syncMeetingsForRagflow()`: lọc cứng **`status === 'COMPLETED'`** (loại bỏ `SCHEDULED`, `IN_PROGRESS`, `CANCELLED`) và loại bỏ mọi bản ghi mang `aiProvider === 'local-fallback'` hoặc `summary.status !== 'COMPLETED'`.
4. **`BO-QUAL-02` — Che PII & Sửa lỗi rơi Quyết định / Hạn chót + Bổ sung Ngữ cảnh:**
   - File gốc: `apps/backend/src/modules/meetings/meetings.service.ts:1330-1384, 4441-4696`.
   - Chạy bộ che PII (loại bỏ `organizerEmail`, SĐT, Telegram cá nhân) trên cả `ragContentMarkdown` và `metadata`.
   - Sửa lỗi đọc `ai.dueDate` (`:4601`) thành **`ai.deadline`** khớp schema `ActionItem` (`meeting.schema.ts:137`).
   - Thay nhánh đọc `mObj.summary?.keyDecisions` (`:4490`, vốn luôn rỗng) bằng trích xuất sạch Mục III (*Quyết định & thống nhất*) và **cắt bỏ Mục IV** (*Tồn đọng & đề xuất chưa chốt*) khỏi gói xuất RAG.
   - Bổ sung `recurringGroupId`, `recurrenceIndex`, `linkedProjects` vào `metadata` để GĐ2 EvidenceAtlas nhận diện thay thế theo chuỗi họp lặp.
5. **`BO-QUAL-03` — Chống nhân bản bản phiên âm `.txt` & Cập nhật hướng dẫn tích hợp:**
   - Tại `documents/ragflow-sync`, mặc định loại trừ tài liệu mang tag tự sinh `phiên-âm-ai` / `transcript` (`meeting-recording.service.ts:2277-2290`).
   - Cập nhật ghi chú trong `apps/frontend/src/data/guide-data.ts` (vùng hướng dẫn RAGFlow sync) nêu rõ quy chuẩn mới theo Hiến pháp v2.0: không cấu hình kéo thẳng vào bot khách hàng RAGFlow, dữ liệu sẽ đi qua Đơn cổng EvidenceAtlas ở GĐ2.

---

## 3. Kiểm Chứng & Return Evidence Bundle Bắt Buộc

1. `git status --short` & `git diff --numstat`.
2. Output `cd apps/backend && npm run build && npm run test:e2e` (bổ sung test cases trong `apps/backend/test/ragflow-sync.e2e-spec.ts` phủ trọn `BO-SEC-01/02`, `BO-QUAL-01/02/03`) + `cd apps/frontend && npm run type-check && npm run build`.
3. Output deploy Docker Desktop (`docker compose -f devops/docker-compose.yml --env-file devops/.env up -d --build meeting-backend meeting-frontend`, `ps`, `logs --tail 30`, HTTP 200 tại `:3050/api/v1` & `:3051`).
4. Output `curl` thực tế trên `:3050` chứng minh `0%` rò rỉ cuộc họp `PRIVATE` / tài liệu `INTERNAL` chưa duyệt / bản ghi `local-fallback` / `SCHEDULED` / email PII, và payload có đủ `deadline` + `recurringGroupId`.
