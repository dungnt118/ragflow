# Master Prompt Bàn Giao — PACK-2B (`QLTN CoreAPI IdP & FRONTEND/cms` · PA 2 · Giai đoạn 1)

> **Hướng dẫn sử dụng:** Gói này được tách thành **2 Prompt độc lập cho 2 kho Git khác nhau**:
> - **Prompt `PACK-2B-1` (Sóng 1 — Chạy ngay song song với `PACK-1A`, `PACK-2A`, `PACK-3`):** Mở phiên AI-Agent tại `E:\HEADLESS_CORE_2025\BACKEND` (~1–2 ngày, chỉ 3 điểm nhỏ kế thừa ADR 07).
> - **Prompt `PACK-2B-2` (Sóng 2 — Chạy ngay sau khi `PACK-2B-1` xong):** Mở phiên AI-Agent tại `E:\HEADLESS_CORE_2025\FRONTEND\cms` (CHỈ `FRONTEND/cms`, tuyệt đối không đụng `FRONTEND/admin`).

---

### Prompt PACK-2B-1 — Sóng 1 (Mở phiên Agent tại `E:\HEADLESS_CORE_2025\BACKEND`)

```markdown
Bạn là Coding-Agent phụ trách thực thi **PACK-2B-1 (CoreAPI IdP — Mở `POST /api/account/exchange-mcp-token` theo PA 2 / RFC 8693 + RFC 8707 kế thừa ADR 07)** tại kho **`E:\HEADLESS_CORE_2025\BACKEND`**.

### 1. Tài liệu bắt buộc đọc đầy đủ TRƯỚC KHI lập kế hoạch hoặc sửa mã
1. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\handoff-packs\pack-2b-qltn-identity-portal\SPEC.md` (Section 1 & 3)
2. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md` (v1.1.0 — Chốt PA 2)
3. Đọc trực tiếp 4 file hiện hành (nền ADR 07 đã có sẵn — KHÔNG viết lại từ đầu):
   - `api-library/Headless.Application/Services/AI/Assistant/AiDelegationTokenService.cs`
   - `api-library/Headless.Application/Services/Identity/AppTokenIssuer.cs`
   - `api-library/Headless.Application/Middleware/MultiIssuerAccessTokenMiddleware.cs` (đặc biệt dòng 360–440)
   - `api-library/Headless.Application/Controllers/Apis/AccountApiV2Controller.cs` (xem mẫu `exchange-tenant-token` ~1808–1875)

### 2. Ràng buộc bất biến (Vi phạm 1 điều = REJECT)
- **0 DÒNG SỬA trong `api-library/Headless.UserMcp*`** (đang do phiên `PACK-2A` chạy song song).
- **0 DÒNG SỬA cấu hình `appsettings*.json` của CoreAPI** — CoreAPI phải TỪ CHỐI token `aud="mcp:user"`, không cần cấu hình chấp nhận.
- Không sửa flow đăng nhập Web CMS bình thường (`tenant.employee.web` / `org.portal`).
- Từ chối cứng `403` nếu token đầu vào đã có `actor_kind="ai"`, hoặc là `resident`/`customer`, `root`/`system`, `global_user`, hoặc rỗng `regcode`.

### 3. Phạm vi bắt buộc (Đúng 3 điểm sửa khép kín trong `Headless.Application`)
1. **`AppTokenIssuer.cs`:** Bổ sung tham số tùy chọn `audienceOverride` cho `IssueCoreAsync` (dòng 321) và method cấp MCP delegation token mang `aud="mcp:user"`, `actor_kind="ai"`, `actor_client="ragflow-widget"`, `ai_profile="mcp:user"`, `TTL=15–30 phút` (không refresh_token), đủ claims canonical `sub`, `gid`, `auid`, `regcode`, `policy`, `active_role`, `permVer`, `sub_schema`, `sub_id`, `scope` (`mcp:read mcp:draft`), `jti`.
2. **`MultiIssuerAccessTokenMiddleware.cs` (dòng 376–386):** Thêm chốt kiểm tra ngay ĐẦU `AudienceValidator` — nếu token có `aud == "mcp:user"` thì `return false` ngay lập tức (chặn trước Strategy 1 `client_id`) để bảo đảm token MCP tuyệt đối không gọi ngược được vào CoreAPI `/graphql` hay `/api/*`.
3. **`AccountApiV2Controller.cs`:** Mở endpoint `[HttpPost("exchange-mcp-token")]` kế thừa `ICanonicalUserTokenFlowService.PrepareExchangeAsync` + `ValidateTokenPermVersionAsync` (tương tự `AiDelegationTokenService.cs`) trả đúng JSON response của `CONTRACT-01 v1.1.0` Section 2.1; xác nhận luồng logout/đổi quyền có bump `permVer`.

### 4. Kiểm chứng & Return Evidence Bundle bắt buộc nộp về Đầu Não
Nộp nguyên văn: `git diff --numstat` (0 file ngoài `Headless.Application` & test tương ứng, 0 file `Headless.UserMcp*`, 0 `appsettings`), output `dotnet build` + unit/integration test chứng minh cả 4 ca (BQL nhận JWT `aud="mcp:user"` hợp lệ; dùng JWT đó gọi ngược CoreAPI bị chặn `401`; Cư dân/Root/AI token bị chặn `403`; payload giải mã đã che chữ ký khớp 100% `CONTRACT-01 v1.1.0`).
```

---

### Prompt PACK-2B-2 — Sóng 2 (Mở phiên Agent tại `E:\HEADLESS_CORE_2025\FRONTEND\cms` sau khi `2B-1` xong)

```markdown
Bạn là Coding-Agent phụ trách thực thi **PACK-2B-2 (Cầu nối `postMessage` cấp Lazy Exchange & làm mới ngầm OAuth MCP JWT trên `FRONTEND/cms`)** tại kho **`E:\HEADLESS_CORE_2025\FRONTEND\cms`**.

### 1. Tài liệu bắt buộc đọc đầy đủ TRƯỚC KHI lập kế hoạch hoặc sửa mã
1. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\handoff-packs\pack-2b-qltn-identity-portal\SPEC.md` (Section 2 & 3)
2. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md` (v1.1.0 — Section 1, 4 & 5)
3. Khảo sát cấu trúc monorepo `FRONTEND/cms` (`apps/cms`, `qlvh`, `cdt`, `dev-env/env_local.js`, module auth/token hiện hành).

### 2. Ràng buộc bất biến (Vi phạm 1 điều = REJECT)
- **TUYỆT ĐỐI KHÔNG đụng `E:\HEADLESS_CORE_2025\FRONTEND\admin`** (chỉ triển khai trên monorepo `FRONTEND/cms`).
- **Lazy Exchange:** Chỉ gọi `POST /api/account/exchange-mcp-token` khi người dùng mở khung Chat Widget VÀ là Nhân sự BQL/Tổ chức (`policy ∈ {staff, admin}`, `isRoot === false`) đã có `regcode`; **KHÔNG** gọi cho Cư dân, Root, hay phiên chưa chọn dự án.
- Khóa chặt `targetOrigin` khi gọi `postMessage` (cấm `'*'`).
- Cấm tuyệt đối đưa MCP JWT lên URL query string, cấm lưu `refresh_token`/`client_secret` trong iframe, cấm lưu MCP JWT vào `localStorage`/`sessionStorage` (chỉ giữ trong RAM/closure).
- Nếu có hành động xác nhận bản nháp (`POST /api/user-mcp/drafts/{id}/confirm`), phải gọi từ phía Parent CMS bằng **Human Token A**, tuyệt đối không dùng MCP JWT.

### 3. Phạm vi bắt buộc
1. Tích hợp vòng đời `postMessage` đầy đủ 4 sự kiện theo `CONTRACT-01 v1.1.0`:
   - `RAGFLOW_WIDGET_AUTH_READY` → gọi `POST /api/account/exchange-mcp-token` → `RAGFLOW_WIDGET_SET_AUTH` (`Bearer <mcp_jwt>`, `expiresAt`).
   - Proactive Refresh trước `expiresAt - 90_000ms` khi chat đang mở.
   - Reactive Refresh khi nhận `RAGFLOW_WIDGET_AUTH_EXPIRED` (giới hạn 1 retry/turn + backoff).
   - `RAGFLOW_WIDGET_CLEAR_AUTH` ngay khi logout, chuyển `regcode` dự án, hoặc chuyển `activeRole`.
2. Đồng bộ `dev-env/env_local.js` cho chạy tích hợp local `:4004 ↔ :5050 ↔ :3060`.

### 4. Kiểm chứng & Return Evidence Bundle bắt buộc nộp về Đầu Não
Nộp nguyên văn: `git diff --numstat` (0 file trong `FRONTEND/admin`), output `type-check` + `build`, và bằng chứng test trình duyệt cho cả 4 luồng (handshake, proactive refresh, reactive refresh, clear on logout/switch tenant/role, xác nhận 0 MCP JWT trên URL/localStorage).
```
