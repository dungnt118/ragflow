---
contract_id: CONTRACT-03
title: "Hợp đồng Khóa An Toàn & Chuẩn Hóa Đầu Nguồn BO-Demego (Chuẩn bị cho Đơn Cổng Atlas)"
version: "1.0.0"
status: FROZEN
frozen_date: "2026-12-29"
owners:
  - "PACK-3 (DemegoBO)"
  - "PACK-4 (EVIDENCE-ATLAS — Consumer ở GĐ2)"
change_control: "Khóa theo DEC-03 (Đơn cổng Tri thức): BO-Demego không đồng bộ trực tiếp vào RAGFlow khách hàng."
---

# CONTRACT-03: Ranh giới An toàn & Chuẩn hóa Đầu Nguồn `DemegoBO`

## 1. Quy tắc Đóng Đường Tắt (`DEC-03` & `CONST-02`)

- **Ngừng hoàn toàn** việc kết nối trực tiếp `GET /api/v1/meetings/ragflow-sync` và `GET /api/v1/documents/ragflow-sync` vào RAGFlow phục vụ trợ lý khách hàng.
- Giữ ổn định tên route hiện hữu để không phá vỡ E2E cũ, nhưng biến chúng thành **đầu ra sạch chuẩn bị cho Đơn cổng EvidenceAtlas** (sẽ kéo ở GĐ2) sau khi khóa toàn bộ 5 lỗ hổng bảo mật & chất lượng bên dưới trong GĐ1.

## 2. Năm Yêu Cầu Khóa An Toàn Bắt Buộc trên `DemegoBO` (`#3`)

| Mã | Lỗ hổng hiện tại (`file:line`) | Yêu cầu khóa cứng theo `CONTRACT-03` | Tiêu chí kiểm chứng E2E |
|---|---|---|---|
| **BO-SEC-01** | `BO_API_KEY` + `?includePrivate=true` làm lộ 100% cuộc họp `PRIVATE` (`meetings.service.ts:4761-4773`) và metadata tài liệu cuộc họp `PRIVATE` (`documents.service.ts:6276-6292`). | Khi `currentUser.isSystemApiKey === true`: **CẤM TUYỆT ĐỐI** `includePrivate=true` (trả `403 FORBIDDEN` hoặc luôn ép `visibility === PUBLIC` và không trả bất kỳ bản ghi `PRIVATE` nào); sửa fallback `visibility` mặc định về `PRIVATE` (`meetings.service.ts:4657,4674`). | Gọi với `BO_API_KEY` + `?includePrivate=true` trả `0` cuộc họp `PRIVATE` và `0` tài liệu thuộc cuộc họp `PRIVATE`. |
| **BO-SEC-02** | `documents/ragflow-sync` đẩy mặc định toàn bộ tài liệu độc lập `visibility: INTERNAL` (lương, chi phí, hợp đồng) (`documents.service.ts:5830-5920`). | Chỉ cho phép xuất tài liệu khi đồng thời thỏa điều kiện an toàn: mặc định chỉ trả tài liệu **`isOfficial === true`** HOẶC có cờ tường minh `ragEligible === true` (hoặc `visibility === PUBLIC`), **không** tự động quét mọi tài liệu `INTERNAL` chưa duyệt. | Tài liệu `INTERNAL` thông thường (chưa ban hành/chưa gắn cờ duyệt) không bao giờ xuất hiện trong kết quả sync. |
| **BO-QUAL-01** | `AiAudioService` ghi thẳng bản phiên âm & tóm tắt giả lập (`aiProvider: 'local-fallback'`) vào DB khi Gemini lỗi (`ai-audio.service.ts:154-166, 456-531`), và sync không lọc bỏ. | (1) Chặn sinh dữ liệu giả lập `local-fallback` lưu thành nội dung thật (hoặc đánh dấu rõ `status: FAILED` thay vì `COMPLETED`); (2) Tại `syncMeetingsForRagflow`, lọc cứng loại bỏ mọi cuộc họp có `aiProvider === 'local-fallback'` hoặc `status !== 'COMPLETED'` (chặn cả `SCHEDULED` và `IN_PROGRESS`). | Cuộc họp `SCHEDULED`, `IN_PROGRESS`, hoặc mang `local-fallback` có `0%` xuất hiện trong payload sync. |
| **BO-QUAL-02** | `buildMeetingRagPayload()` đọc sai tên field `summary.keyDecisions` (`:4490`) và `ai.dueDate` (`:4601`, schema là `deadline`), đồng thời không che PII email người tổ chức (`:4574,4648`). | (1) Chạy `sanitizeMeetingPiiForExternalViewer` / che email & SĐT trên cả `ragContentMarkdown` và `metadata`; (2) Sửa đọc đúng `ai.deadline` và trích mục Quyết định đã thống nhất (Mục III) tách khỏi Mục IV (tồn đọng chưa chốt); (3) Bổ sung `recurringGroupId`, `recurrenceIndex` và thông tin `linkedProjects` vào `metadata` để GĐ2 Atlas nhận diện chuỗi họp thay thế nhau. | Payload trả đủ `deadline`, không rò email/SĐT cá nhân, tách bạch phần Quyết định khỏi Tồn đọng chưa chốt, có `recurringGroupId`. |
| **BO-QUAL-03** | Nhân bản 2–3 lần cùng 1 cuộc họp (Meeting + file `.txt` phiên âm AI + file `.html/.md` chuyển đổi). | Tại `documents/ragflow-sync`, mặc định loại trừ các tệp đính kèm mang tag `phiên-âm-ai` / `transcript` tự sinh để chống trùng lặp thô; gắn `sourceMeetingId` trên tài liệu chuyển đổi để phục vụ chống trùng khi vào Đơn cổng Atlas ở GĐ2. | 1 cuộc họp có transcript tự động không bị nhân bản thành nhiều item rác trên feed tài liệu. |
