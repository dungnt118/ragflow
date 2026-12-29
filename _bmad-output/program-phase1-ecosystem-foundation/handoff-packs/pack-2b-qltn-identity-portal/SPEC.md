# Handoff Spec — PACK-2B: `SAAS QLTN CoreAPI IdP & FRONTEND/cms` (PA 2 — Token Exchange `aud="mcp:user"` & Làm Mới Ngầm)

- **Kho đích (Tách thành 2 gói thực thi nối tiếp gọn nhẹ — 2 kho Git khác nhau):**
  - **Gói `PACK-2B-1` (Sóng 1 — CoreAPI IdP, ~1–2 ngày):** `E:\HEADLESS_CORE_2025\BACKEND` (chỉ sửa **3 điểm nhỏ gọn** trong `api-library/Headless.Application/` kế thừa ADR 07; **0 dòng sửa `Headless.UserMcp*`**, **0 dòng sửa file cấu hình `appsettings*.json` của CoreAPI**).
  - **Gói `PACK-2B-2` (Sóng 2 — Web Portal CMS):** `E:\HEADLESS_CORE_2025\FRONTEND\cms` (**CHỈ monorepo `FRONTEND/cms` cho các app `cms`, `qlvh`, `cdt`** — **TUYỆT ĐỐI KHÔNG đụng `E:\HEADLESS_CORE_2025\FRONTEND\admin`** vì `demego.user` là `root` bị chặn cứng trên User-MCP).
- **Hợp đồng khóa bắt buộc:** `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md` (**v1.1.0 — Chốt PA 2**)

---

## 1. Phạm vi Gói `PACK-2B-1` — CoreAPI IdP (`E:\HEADLESS_CORE_2025\BACKEND`)

> **Nền tảng đã có sẵn trong code (bắt buộc kế thừa, KHÔNG viết lại từ đầu):**
> - `Headless.Application/Services/AI/Assistant/AiDelegationTokenService.cs` (ADR 07 — đã dựng sẵn luồng đổi Human Token → AI Token qua `ICanonicalUserTokenFlowService.PrepareExchangeAsync`, chặn `root`/`system`/`none`, chặn đổi từ AI token).
> - `Headless.Application/Services/Identity/AppTokenIssuer.cs:169-184` (`IssueAiDelegationTokenAsync` + `AuthoritativeClaimTypes` bảo vệ `actor_kind`).
> - `Headless.Application/Controllers/Apis/AccountApiV2Controller.cs:1808-1875` (mẫu chuẩn `POST /api/account/exchange-tenant-token`).

Chỉ thực hiện **đúng 3 điểm sửa khép kín** trong `Headless.Application`:

1. **Điểm 1 — Cho phép override `aud` có kiểm soát trong `AppTokenIssuer.cs`:**
   - Tại `AppTokenIssuer.cs:321` (hiện đang gán cứng `var audience = clientId;`), bổ sung tham số tùy chọn `string? audienceOverride = null` cho `IssueCoreAsync` và overload/method chuyên biệt cho MCP delegation (ví dụ `IssueMcpDelegationTokenAsync` hoặc mở rộng `IssueAiDelegationTokenAsync`).
   - Bảo đảm token phát ra mang đúng:
     - `aud = "mcp:user"` (chính xác từng ký tự).
     - `actor_kind = "ai"`, `actor_client = "ragflow-widget"`, `ai_profile = "mcp:user"`.
     - `TTL = 15–30 phút` (cấu hình được qua option có default `1800s`, **không cấp `refresh_token`**).
     - Đủ claims từ `PrepareExchangeAsync`: `sub`, `gid`, `auid`, `regcode`, `policy` (`staff` — hoặc clamp từ `admin`), `active_role`, `permVer`, `sub_schema`, `sub_id`, `scope` (`mcp:read mcp:draft`, giao với allow-list), `jti`.
2. **Điểm 2 — Chốt chặn quay ngược về CoreAPI tại `MultiIssuerAccessTokenMiddleware.cs:376-386`:**
   - **Bẫy ẩn đã phát hiện trong code thật:** `AudienceValidator` hiện có Strategy 1 thấy claim `client_id` là lập tức `return true` bỏ qua check `aud`.
   - Thêm chốt kiểm tra ngay đầu `AudienceValidator`: **nếu `audiences` chứa `"mcp:user"` → ghi log cảnh báo và `return false` ngay lập tức** (trước khi chạy Strategy 1 `client_id`).
   - Kết quả: CoreAPI từ chối 100% token `aud="mcp:user"` nếu kẻ tấn công dùng gọi GraphQL/API lõi, mà **KHÔNG cần chỉnh sửa bất kỳ file `appsettings*.json` nào của CoreAPI** và không ảnh hưởng flow đăng nhập CMS hiện tại.
3. **Điểm 3 — Mở endpoint `POST /api/account/exchange-mcp-token` trong `AccountApiV2Controller.cs`:**
   - Yêu cầu `[Authorize]` bằng Human CMS JWT hợp lệ; từ chối `403` nếu token đầu vào có `actor_kind == "ai"`, hoặc `isRoot == true`, hoặc `policy ∈ {root, system, customer, none, global_user}`, hoặc rỗng `regcode`.
   - Gọi luồng canonical (`PrepareExchangeAsync` + `ValidateTokenPermVersionAsync`) để phát JWT `aud="mcp:user"` đúng schema `CONTRACT-01 v1.1.0` Section 2.1–2.2.
   - Xác nhận cơ chế logout/đổi quyền/đổi mật khẩu hiện hữu của QLTN đã bump `permVer` (để `PACK-2A` kiểm khớp live `permVer` và từ chối ngay token cũ); nếu thiếu ở luồng logout thì bổ sung bump `permVer` hoặc đánh dấu revoke tương thích.

---

## 2. Phạm vi Gói `PACK-2B-2` — Web Portal CMS (`E:\HEADLESS_CORE_2025\FRONTEND\cms`)

> **Phạm vi tuyệt đối:** Chỉ thao tác trên monorepo `E:\HEADLESS_CORE_2025\FRONTEND\cms` (các app nhân sự `apps/cms`, `qlvh`, `cdt` đang dùng `tenant.employee.web` / `org.portal`). **TUYỆT ĐỐI KHÔNG** sửa `E:\HEADLESS_CORE_2025\FRONTEND\admin`.

1. **Lazy Token Exchange & Cầu nối `postMessage` an toàn với RAGFlow Widget (`CONTRACT-01 v1.1.0` Section 4):**
   - **Chỉ kích hoạt** gọi `POST /api/account/exchange-mcp-token` khi người dùng mở khung Chat Widget VÀ phiên hiện tại thỏa Nhóm 1: `policy ∈ {staff, admin}`, `isRoot === false`, đã chọn rõ dự án (`regcode`).
   - Với **Cư dân**, **Root**, hoặc **phiên chưa chọn dự án**: KHÔNG gọi `exchange-mcp-token`; Widget vẫn mở được ở chế độ Tri thức thuần nếu cấu hình cho phép.
   - Bắt tay `postMessage` **khóa chặt `targetOrigin`** (origin cấu hình của RAGFlow Widget, cấm `'*'`):
     - Lắng nghe `RAGFLOW_WIDGET_AUTH_READY` → gọi `POST /api/account/exchange-mcp-token` (dùng Human Token A của phiên CMS) → gửi `{ type: "RAGFLOW_WIDGET_SET_AUTH", authorization: "Bearer <mcp_jwt>", expiresAt }`.
     - **Proactive Refresh:** Đặt hẹn giờ tự đổi JWT mới trước `expiresAt - 90_000ms` khi khung chat còn mở và đẩy lại `RAGFLOW_WIDGET_SET_AUTH`.
     - **Reactive Refresh:** Khi nhận `RAGFLOW_WIDGET_AUTH_EXPIRED` từ iframe → gọi đổi JWT mới và gửi lại (giới hạn tối đa 1 retry/turn + backoff chống vòng lặp).
     - **Logout / Đổi dự án (`regcode`) / Đổi `activeRole`:** Gửi ngay `RAGFLOW_WIDGET_CLEAR_AUTH` vào iframe để xóa sạch RAM token và làm mới ngữ cảnh.
   - **Cấm tuyệt đối:** Không đưa JWT lên URL query string của iframe; không truyền `refresh_token`/`client_secret` vào iframe; không lưu MCP JWT vào `localStorage`/`sessionStorage` (chỉ giữ trong closure/RAM).
2. **Hỗ trợ Human-Only Confirm Draft trên UI CMS (nếu luồng chat trả thẻ bản nháp):**
   - Đảm bảo nút xác nhận bản nháp từ phía CMS gọi `POST /api/user-mcp/drafts/{draftId}/confirm` bằng **Human Token A của CMS** (KHÔNG dùng MCP JWT).
3. **Đồng bộ `dev-env/env_local.js`:**
   - Thêm cấu hình local rõ ràng cho URL RAGFlow Widget (`http://localhost:3060`) và User-MCP (`http://localhost:5050`) đi cùng CoreAPI local (`http://localhost:4004`).

---

## 3. Tiêu Chí Kiểm Chứng & Return Evidence Bundle Bắt Buộc

1. **Chứng cứ Gói `PACK-2B-1` (nộp về Đầu Não trước khi chuyển sang `2B-2`):**
   - `git diff --numstat` (chứng minh **0 dòng sửa `api-library/Headless.UserMcp*`** và **0 dòng sửa `appsettings*.json` CoreAPI**).
   - Output `dotnet build` & unit/integration tests chứng minh:
     - (a) Nhân sự BQL nhận JWT hợp lệ đúng `aud="mcp:user"`, `actor_kind="ai"`, `TTL 15–30p`, đủ `regcode`/`active_role`/`permVer`/`sub_schema`/`sub_id`/`scope`.
     - (b) Dùng chính JWT `aud="mcp:user"` đó gọi ngược vào CoreAPI (`/api/account/...` hoặc `/graphql`) → bị `MultiIssuerAccessTokenMiddleware` **từ chối `401`**!
     - (c) Cư dân / Root / AI token / phiên chưa chọn `regcode` gọi `POST /api/account/exchange-mcp-token` → bị chặn `403`.
     - (d) Payload JWT giải mã (đã che chữ ký) đối khớp 100% `CONTRACT-01 v1.1.0`; test ghép thử với `Headless.UserMcp :5050` (sau khi `2A` xong) trả `200`.
2. **Chứng cứ Gói `PACK-2B-2` (nộp về Đầu Não):**
   - `git diff --numstat` trong `FRONTEND/cms` (xác nhận `0` file đụng `FRONTEND/admin`).
   - Output `type-check` & `build` của `FRONTEND/cms`.
   - Bằng chứng chạy trình duyệt thực tế: bắt tay `READY → exchange-mcp-token → SET_AUTH → ACK`, proactive refresh trước `exp - 90s`, reactive refresh khi nhận `AUTH_EXPIRED`, gửi `CLEAR_AUTH` khi logout/đổi dự án/đổi role, và xác nhận `0` MCP JWT rò lên URL hay `localStorage`.
