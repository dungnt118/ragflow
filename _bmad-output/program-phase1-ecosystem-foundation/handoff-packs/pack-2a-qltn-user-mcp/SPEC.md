# Handoff Spec — PACK-2A: `SAAS QLTN — Headless.UserMcp` (Vá 7 Chốt OAuth JWT Phase 4 & Parity Đầy Đủ với PAT)

- **Kho đích:** `E:\HEADLESS_CORE_2025\BACKEND` (**PHẠM VI SỬA CÔ LẬP 100% TRONG `api-library/Headless.UserMcp*`**)
- **Cổng kiểm chứng:** `Headless.UserMcp.Host` (`http://localhost:5050/mcp/v1/user`) + `dotnet test` trên `Headless.UserMcp.Tests`
- **Hợp đồng khóa bắt buộc:** `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md` (**v1.1.0 — Chốt PA 2**)
- **Tài liệu bất biến bắt buộc đọc:** `E:\HEADLESS_CORE_2025\BACKEND\api-library\Headless.UserMcp\AGENTS.md` (`INV-UMCP-01 .. INV-UMCP-06`).

---

## 1. Bất biến Cứng Tuyệt Đối (`INV-UMCP-01..06` & `CONST-04`)

1. **`INV-UMCP-01` — 0 DÒNG SỬA COREAPI:** Mọi thay đổi mã nguồn **PHẢI nằm 100% trong** `api-library/Headless.UserMcp/`, `api-library/Headless.UserMcp.Host/`, và `api-library/Headless.UserMcp.Tests/`. **TUYỆT ĐỐI KHÔNG** sửa `Headless.ISCore`, `Headless.Application`, `Headless.SharedServices`, `api/` (luồng phát JWT thuộc gói độc lập `PACK-2B-1`).
2. **Giữ nguyên `RequiredOAuthAudience = "mcp:user"` (PA 2 đã khóa):** Cấm hạ chuẩn audience về `tenant.employee.web` / `org.portal` hay JWT Web thường.
3. **Bảo toàn 100% tương thích ngược nhánh PAT (`umcp_*`):** Không làm hỏng bất kỳ test PAT nào đang PASS (dùng làm cầu test song song trong Tháng 1).
4. **Giữ nguyên `R-AI-2` & Fail-Closed:** Chặn cứng `root`, `system`, `resident`/`customer` và giữ cấm AI gọi `POST /api/user-mcp/drafts/{id}/confirm` và `POST /api/user-mcp/pats`.

---

## 2. Bảy Hạng Mục Bắt Buộc Hoàn Thiện trên Nhánh OAuth JWT (`CONTRACT-01 v1.1.0`)

1. **Vá lỗi Fail-Open `policy` (`UserMcpAuthMiddleware.cs:157-160`):**
   - Hiện tại khi claim `policy` thiếu hoặc không parse được, code đang fallback về `AuthorizationPolicy.staff`.
   - Sửa thành **Fail-Closed về `AuthorizationPolicy.none`** → từ chối ngay `401 INVALID_OAUTH_CLAIMS` / `403 R_AI_2_FORBIDDEN`.
   - Đồng thời xác minh claim `actor_kind == "ai"` (nếu thiếu hoặc không phải `"ai"` → từ chối `403`, tránh chấp nhận nhầm token không có nhãn AI).
2. **Đồng bộ 100% kiểm soát danh tính sống & thu hồi phiên ngang hàng `UserMcpPatAuthenticator.cs` (`UserMcpAuthMiddleware.cs:162-217`):**
   - Bổ sung kiểm tra `IsGlobalKillSwitchEnabledAsync` (`503 MCP_DISABLED_GLOBAL`) và `IsTenantKillSwitchEnabledAsync` (`403 MCP_TENANT_KILLED`) giống `UserMcpPatAuthenticator.cs:145,165`.
   - Bổ sung kiểm tra `IsOAuthGrantRevokedAsync(authId)` (khi `oi_au_id` hoặc `jti` đã bị thu hồi → `401 CREDENTIAL_REVOKED`).
   - Kiểm tra `GlobalUser.accountState` qua `GlobalUserAccountState.IsActiveOrLegacy(...)` (chặn `Merged`/`Unclaimed` như `UserMcpPatAuthenticator.cs:190`).
   - Kiểm tra `AuthorizedUser.metadata["membershipRevoked"]` (như `UserMcpPatAuthenticator.cs:196-201`).
   - **Kiểm tra `permVer`:** so sánh claim `permVer` trong JWT với `live.AuthorizedUser.permVer` (nếu lệch hoặc thiếu → trả `401 CREDENTIAL_REVOKED` để thu hồi tức thì khi user logout/đổi mật khẩu/đổi quyền).
   - **Gắn `ITenantLifecycleGuard` ngay tại cửa auth middleware** (chặn tenant `Terminated` ngay từ `initialize`/`tools/list`, khớp `UserMcpPatAuthenticator.cs:172-181`).
3. **Cưỡng chế `scope` (`mcp:read`, `mcp:write_light`, `mcp:draft`):**
   - Nối `UserMcpAmbientContext.GetTokenScopes` vào `UserMcpExecutionPipeline` và `UserMcpToolRegistry` để cưỡng chế thực sự: thiếu `mcp:read` chặn tool đọc; thiếu `mcp:draft` chặn `mcp.draft.create/cancel`; thiếu `mcp:write_light` chặn `WriteLight` tools (trả `403 INSUFFICIENT_SCOPE`).
4. **Điền đầy đủ `sub_schema`, `sub_id` & `activeRole` (`UserMcpAuthMiddleware.cs:219-234`):**
   - Nạp `sub_schema`, `sub_id`, và `activeRole` từ JWT claims (ưu tiên đối chiếu/bổ sung từ `live.AuthorizedUser` giống `UserMcpPatAuthenticator.cs:216-227`) vào `UserSessionContext` để các plugin tự-phục-vụ hoạt động đầy đủ đúng vai trò đang bật trên CMS.
5. **Phân biệt rõ mã lỗi `401 TOKEN_EXPIRED` (`Headless.UserMcp.Host/Program.cs:166-210` & `UserMcpAuthMiddleware.cs:252-261`):**
   - Cấu hình `JwtBearerEvents.OnAuthenticationFailed` nhận diện `SecurityTokenExpiredException` và gắn cờ vào `HttpContext.Items` để `UserMcpAuthMiddleware` trả chính xác `{"status":"error","errorCode":"TOKEN_EXPIRED",...}` (thay vì gom chung vào `UNSUPPORTED_TOKEN`), giữ nguyên header `WWW-Authenticate` RFC 9728.
   - Đảm bảo `503 AUTH_INFRASTRUCTURE_UNAVAILABLE` giữ nguyên `Retry-After: 5`.
6. **Cấu hình CORS có kiểm soát (`Headless.UserMcp.Host/Program.cs` & `UserMcpOptions.cs`):**
   - Bổ sung tùy chọn `AllowedCorsOrigins` (mặc định rỗng) hỗ trợ whitelist origin tường minh + allow headers `Authorization`, `x-tenant-code`, `Idempotency-Key`, `X-Mcp-Turn-Id`, `X-Mcp-Attempt-Id` + expose `WWW-Authenticate` phục vụ thao tác Human-Only Confirm Draft từ `FRONTEND/cms`.
7. **Đồng bộ cấu hình Local Docker (`Headless.UserMcp.Host/docker-compose.local.yml`):**
   - Hiện file này đang trỏ `JwtAuthority`/`JwtMetadataAddress` lên **Sandbox** và chưa bật `EnableOAuthJwt`. Bổ sung cấu hình local sạch (hoặc profile override không phá môi trường mặc định) cho phép trỏ về CoreAPI local `http://host.docker.internal:4004/identity` (với `JwtBackchannelRewriteFrom/To` nếu cần), `EnableOAuthJwt=true`, `JwtRequireHttpsMetadata=false` (chỉ Development) để test ghép nối trực tiếp với `PACK-2B-1` trên máy local.

---

## 3. Bộ Kiểm Thử Tự Động & Return Evidence Bundle Bắt Buộc

1. Viết đầy đủ unit + integration tests trong `Headless.UserMcp.Tests` với `EnableOAuthJwt = true` phủ đủ **9 kịch bản**:
   - (1) Valid OAuth JWT (`aud="mcp:user"`, `actor_kind="ai"`, `staff`/`admin` clamped, khớp `regcode`/`permVer`) → `200` + có đủ `sub_schema`/`sub_id`/`activeRole`.
   - (2) JWT mang `aud="tenant.employee.web"` / `"org.portal"` → `403 INVALID_OAUTH_AUDIENCE`.
   - (3) Missing/invalid `policy` claim → **Fail-Closed** (KHÔNG rơi về `staff`).
   - (4) Expired JWT → `401 TOKEN_EXPIRED` + header `WWW-Authenticate`.
   - (5) Lệch `permVer` / `membershipRevoked` / `accountState` không hợp lệ / `OAuthGrantRevoked` → `401 CREDENTIAL_REVOKED` / `ACCOUNT_DISABLED`.
   - (6) `GlobalKillSwitch` (`503`), `TenantKillSwitch` (`403`) và Tenant `Terminated` (`TenantLifecycleGuard`) bị chặn ngay tại `initialize` & `tools/list`.
   - (7) Scope enforcement: JWT chỉ có `mcp:read` gọi `mcp.draft.create` → bị chặn `403 INSUFFICIENT_SCOPE`.
   - (8) `resident` / `root` → `403`, và OAuth JWT mang `actor_kind="ai"` gọi `POST /api/user-mcp/drafts/{id}/confirm` hay `POST /api/user-mcp/pats` → bị chặn `403`.
   - (9) Toàn bộ test nhánh PAT (`umcp_*`) hiện hữu vẫn PASS `100%`.
2. **Return Evidence Bundle nộp về Đầu Não:**
   - `git status --short` & `git diff --numstat` (chứng minh **0 file thay đổi ngoài `api-library/Headless.UserMcp*`**).
   - Toàn bộ output `dotnet test` trên `Headless.UserMcp.Tests`.
   - Output `curl` thực tế trên local Host `:5050` kiểm chứng `/.well-known/oauth-protected-resource/mcp/v1/user`, `TOKEN_EXPIRED`, `INVALID_OAUTH_AUDIENCE`, và PAT tương thích ngược.
