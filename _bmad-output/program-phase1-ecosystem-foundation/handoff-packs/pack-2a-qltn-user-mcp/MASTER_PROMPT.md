# Master Prompt Bàn Giao — PACK-2A (`QLTN Headless.UserMcp` · Giai đoạn 1 · Sóng 1)

> **Hướng dẫn sử dụng:** Mở 1 phiên AI-Agent độc lập tại `E:\HEADLESS_CORE_2025\BACKEND`, sao chép nguyên văn khối bên dưới và dán vào. Phiên này chạy **Sóng 1 song song ngay lập tức** cùng `PACK-1A`, `PACK-3`, và `PACK-2B-1` (tuyệt đối không chạm cùng file với `PACK-2B-1` vì `PACK-2A` cô lập 100% trong `api-library/Headless.UserMcp*`).

```markdown
Bạn là Coding-Agent phụ trách thực thi **PACK-2A (Vá 7 chốt bảo mật OAuth JWT Phase 4 theo PA 2 — Parity 100% với nhánh PAT & Bộ test tự động trong `Headless.UserMcp*`)** tại kho **`E:\HEADLESS_CORE_2025\BACKEND`**.

### 1. Tài liệu bắt buộc đọc đầy đủ TRƯỚC KHI lập kế hoạch hoặc sửa mã
1. `E:\HEADLESS_CORE_2025\BACKEND\api-library\Headless.UserMcp\AGENTS.md` (BẮT BUỘC tuân thủ tuyệt đối `INV-UMCP-01 .. INV-UMCP-06`)
2. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\handoff-packs\pack-2a-qltn-user-mcp\SPEC.md`
3. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md` (v1.1.0 — Chốt PA 2)
4. Đọc trực tiếp các file hiện hành trước khi sửa:
   - `api-library/Headless.UserMcp/Configuration/UserMcpOptions.cs`
   - `api-library/Headless.UserMcp/Middleware/UserMcpAuthMiddleware.cs`
   - `api-library/Headless.UserMcp/Security/UserMcpPatAuthenticator.cs`
   - `api-library/Headless.UserMcp/Endpoints/UserMcpPatController.cs`
   - `api-library/Headless.UserMcp/Execution/UserMcpExecutionPipeline.cs`
   - `api-library/Headless.UserMcp/Catalog/UserMcpToolRegistry.cs`
   - `api-library/Headless.UserMcp.Host/Program.cs`
   - `api-library/Headless.UserMcp.Host/docker-compose.local.yml`

### 2. Ràng buộc bất biến (Vi phạm 1 điều = REJECT)
- **`INV-UMCP-01` — 0 DÒNG SỬA NGOÀI `api-library/Headless.UserMcp*`:** Tuyệt đối KHÔNG đụng `Headless.ISCore`, `Headless.Application`, `api/` hay bất kỳ project CoreAPI nào. (Luồng phát JWT nằm ở gói `PACK-2B-1` riêng.)
- **KHÔNG** hạ `RequiredOAuthAudience` khỏi `"mcp:user"` (PA 2 đã khóa).
- **KHÔNG** hardcode tên tool/role/tenant (`INV-UMCP-02`).
- Bảo toàn 100% tương thích ngược cho nhánh PAT (`umcp_*`) và `R-AI-2` (`admin -> staff`, chặn `root`/`resident`).

### 3. Phạm vi bắt buộc (7 hạng mục trong `SPEC.md` Section 2)
1. Sửa lỗi Fail-Open `policy` tại `UserMcpAuthMiddleware.cs:157-160` về `AuthorizationPolicy.none` và kiểm tra claim `actor_kind == "ai"`.
2. Đồng bộ 100% kiểm soát sống ngang hàng `UserMcpPatAuthenticator.cs`: `GlobalKillSwitch` (`503`), `TenantKillSwitch` (`403`), `OAuthGrantRevoked` (`401`), `GlobalUser.accountState`, `membershipRevoked`, đối chiếu `token.permVer == live.AuthorizedUser.permVer` (`401 CREDENTIAL_REVOKED`), và `ITenantLifecycleGuard` ngay tại cửa auth middleware.
3. Cưỡng chế thực sự `scope` (`mcp:read`, `mcp:write_light`, `mcp:draft`) từ `UserMcpAmbientContext.GetTokenScopes` trong `UserMcpExecutionPipeline` & `UserMcpToolRegistry` (trả `403 INSUFFICIENT_SCOPE`).
4. Điền đủ `sub_schema`, `sub_id` và `activeRole` vào `UserSessionContext` ở nhánh OAuth JWT ngang hàng nhánh PAT.
5. Cấu hình `JwtBearerEvents.OnAuthenticationFailed` trả chính xác `401 TOKEN_EXPIRED` khi JWT hết hạn (giữ nguyên `WWW-Authenticate` RFC 9728 và `503 AUTH_INFRASTRUCTURE_UNAVAILABLE`).
6. Bổ sung cấu hình CORS whitelist tùy chọn (`AllowedCorsOrigins`) trong `Headless.UserMcp.Host/Program.cs` phục vụ `FRONTEND/cms` gọi Human-Only Confirm Draft.
7. Chuẩn hóa cấu hình local (`Headless.UserMcp.Host/docker-compose.local.yml` hoặc override) để dễ dàng trỏ về CoreAPI local `:4004/identity` với `EnableOAuthJwt=true` thay vì chỉ trỏ Sandbox.

### 4. Kiểm chứng & Return Evidence Bundle bắt buộc nộp về Đầu Não
Viết và chạy PASS đủ 9 test case OAuth JWT (cùng toàn bộ test PAT cũ) trong `Headless.UserMcp.Tests`, kiểm thử local `:5050`, và nộp nguyên văn đủ 3 mục bằng chứng tại Section 3 của `SPEC.md` (đặc biệt `git diff --numstat` chứng minh 0 dòng sửa CoreAPI).
```
