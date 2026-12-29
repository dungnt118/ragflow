---
contract_id: CONTRACT-01
title: "Hợp đồng OAuth JWT Phase 4 (PA 2 — RFC 8693/8707 + ADR 07), Refresh Ngầm & MCP Graceful Fallback (SAAS QLTN ↔ RAGFlow)"
version: "1.1.0"
status: FROZEN
frozen_date: "2026-12-29"
locked_option: "PA 2 — Core IdP Token Exchange (aud='mcp:user', actor_kind='ai', TTL 15-30m), 0 appsettings edits CoreAPI, FRONTEND/cms only"
owners:
  - "PACK-1 (RagFlowMaster)"
  - "PACK-2A (QLTN Headless.UserMcp* — 0 dòng sửa CoreAPI)"
  - "PACK-2B-1 (QLTN CoreAPI IdP — 3 điểm nhỏ ADR 07 trong Headless.Application)"
  - "PACK-2B-2 (QLTN Web Portal — CHỈ FRONTEND/cms: apps/cms, qlvh, cdt; KHÔNG đụng FRONTEND/admin)"
change_control: "Mọi thay đổi schema/error-code/claim bắt buộc đi qua Control Brain & ghi RAID trên BO-Demego (D12)."
---

# CONTRACT-01 (v1.1.0 — Chốt PA 2): OAuth JWT Phase 4, Làm Mới Ngầm & Chịu Lỗi Mềm (QLTN ↔ RAGFlow)

> **Quyết định đã khóa (`D12 · PA 2`):** Tuân thủ chuẩn quốc tế **OAuth 2.1 + RFC 8693 (Token Exchange) + RFC 8707 (Resource Indicators) + RFC 9728 (Protected Resource Metadata)** và lệnh cấm *Token Passthrough* của MCP Official Authorization Spec. Giữ nguyên **1 nguồn phát hành token duy nhất (Core IdP)**, mở rộng trực tiếp trên nền **ADR 07 (`AiDelegationTokenService` + `AppTokenIssuer.IssueAiDelegationTokenAsync`)** đã có sẵn trong `E:\HEADLESS_CORE_2025\BACKEND`, **KHÔNG sửa bất kỳ file cấu hình `appsettings` nào của CoreAPI**, và chỉ triển khai Frontend trên **`FRONTEND/cms`** (không đụng `FRONTEND/admin` vì `demego.user` là `root` bị chặn cứng trên User-MCP).

---

## 1. Bất biến Danh tính & 4 Nhóm Tài Khoản (`DEC-01` & `CONST-04`)

| Nhóm tài khoản QLTN | Điều kiện nhận diện trên `FRONTEND/cms` (`#2B-2`) | Cấp OAuth MCP JWT? | Hành vi của `Headless.UserMcp` (`#2A`) | Hành vi của RAGFlow Widget (`#1`) |
|---|---|---|---|---|
| **1. Nhân sự BQL / Tổ chức** | `policy ∈ {staff, admin}`, `isRoot === false`, đã chọn `regcode` dự án/tổ chức (apps `cms`, `qlvh`, `cdt`) | **CÓ** (`aud="mcp:user"`, `actor_kind="ai"`) | Cho phép (ép `admin -> staff` qua `ApplyAiActorClamp`), kiểm `UserMcpTenantConfig.enabled === true` + đủ lớp check sống | Chạy đầy đủ **Kho Tri thức + QLTN User-MCP** |
| **2. Cư dân (`resident`/`customer`)** | `policy === customer` | **KHÔNG** (GĐ1–GĐ2) | Chặn cứng `403 R_AI_2_FORBIDDEN / STAFF_IDENTITY_REQUIRED` | Tự ẩn công cụ MCP, chạy mượt **Hỏi đáp Tri thức & Hướng dẫn** |
| **3. SuperAdmin / Root (`FRONTEND/admin` / `demego.user`)** | `isRoot === true` hoặc `policy ∈ {root, system}` | **KHÔNG** | Chặn cứng `403 ROOT_NOT_ALLOWED_ON_USER_MCP` | Không nhúng User-MCP trên `FRONTEND/admin` (quản trị/dev dùng Atlas Pro Co-Pilot) |
| **4. Phiên chưa chọn dự án** | `policy === global_user` hoặc `regcode` rỗng | **KHÔNG** | Chặn `401 INVALID_OAUTH_CLAIMS` / `403` | Tự ẩn công cụ MCP, chạy Tri thức chung không báo lỗi |

---

## 2. Hợp đồng Endpoint Đổi Token (`#2B-1` CoreAPI IdP — 3 Điểm Sửa Gọn Dựa Trên ADR 07)

### 2.1. Endpoint Đổi Token (Lazy Exchange khi mở Chat Widget)
- **Method & Path:** `POST /api/account/exchange-mcp-token` (trong `AccountApiV2Controller.cs`, cùng chuẩn thiết kế với `POST /api/account/exchange-tenant-token`).
- **Xác thực đầu vào:** `Authorization: Bearer <Human CMS JWT>` (phiên đăng nhập bình thường của `FRONTEND/cms` với `aud = "tenant.employee.web"` / `"org.portal"`).
- **Chặn đầu vào bắt buộc:**
  - Nếu token đầu vào đã có `actor_kind = "ai"` (hoặc không phải Human JWT) → `403 AI_DELEGATION_REFUSED`.
  - Nếu `isRoot == true` hoặc `policy ∈ {root, system, customer, none, global_user}` hoặc thiếu `regcode` → `403`.
  - Chạy lại luồng canonical `ICanonicalUserTokenFlowService.PrepareExchangeAsync(...)` + `ValidateTokenPermVersionAsync(...)` (kế thừa trực tiếp `AiDelegationTokenService.cs` — giữ chính xác `activeRole`, `lang`, `permVer`, `sub_schema`, `sub_id` đang hoạt động của nhân viên).
- **Request Body (`application/json`, các trường tùy chọn):**
```json
{
  "scopes": ["mcp:read", "mcp:draft"],
  "client": "ragflow-widget"
}
```
*(Server chỉ cho phép giao của `scopes` yêu cầu với tập cho phép của tenant/policy; mặc định `["mcp:read", "mcp:draft"]`; `mcp:write_light` chỉ cấp khi tenant bật rõ).*
- **Response (`200 OK`):**
```json
{
  "access_token": "<RS256_JWT_aud_mcp_user>",
  "token_type": "Bearer",
  "expires_in": 1800,
  "expires_at_ms": 1767001800000,
  "audience": "mcp:user",
  "scope": "mcp:read mcp:draft",
  "regcode": "<tenant_regcode>"
}
```

### 2.2. Cấu trúc JWT Payload Bắt Buộc (`#2B-1` phát → `#2A` xác thực)

- **Tuyệt đối không tái dùng JWT đăng nhập Web thông thường** (`aud = "tenant.employee.web"` / `"org.portal"`).
- **TTL mục tiêu:** `900s – 1800s` (15–30 phút, không trả `refresh_token`). `ClockSkew` phía `Headless.UserMcp.Host`: `30s`.
- **Chốt chặn quay ngược về CoreAPI (BẮT BUỘC — vá bẫy `MultiIssuerAccessTokenMiddleware.cs:376-386`):**
  - CoreAPI hiện có Strategy 1 tự `return true` nếu token có claim `client_id` mà bỏ qua check `aud`.
  - Do đó trong `#2B-1`: (1) thêm tham số tùy chọn `string? audienceOverride = null` vào `AppTokenIssuer.IssueCoreAsync:321` (khi phát cho MCP thì `aud = "mcp:user"`), VÀ (2) đặt chốt kiểm tra ngay đầu `AudienceValidator` tại `MultiIssuerAccessTokenMiddleware.cs:376`: **nếu token chứa `aud == "mcp:user"` → `return false` ngay lập tức** (CoreAPI từ chối 100% token MCP, **0 dòng sửa cấu hình `appsettings` CoreAPI**).

```json
{
  "iss": "http://localhost:4004/identity",
  "aud": "mcp:user",
  "sub": "<globalUserId>",
  "gid": "<globalUserId>",
  "auid": "<authorizedUserId>",
  "regcode": "<tenant_regcode>",
  "policy": "staff",
  "active_role": "<current_cms_active_role>",
  "permVer": "<live_authorized_user_permVer>",
  "sub_schema": "Employee",
  "sub_id": "<employee_sub_id>",
  "actor_kind": "ai",
  "actor_client": "ragflow-widget",
  "ai_profile": "mcp:user",
  "scope": "mcp:read mcp:draft",
  "jti": "<unique_token_id>",
  "iat": 1767000000,
  "exp": 1767001800
}
```

### 2.3. Đồng Bộ Đủ Lớp Giáp Bảo Vệ Sống Phía `#2A` (`Headless.UserMcp` — Parity 100% với Nhánh PAT)
Trong `UserMcpAuthMiddleware.cs` (nhánh `EnableOAuthJwt = true`), bắt buộc thực thi đủ 7 chốt tương đương `UserMcpPatAuthenticator.cs`:
1. **Fail-Closed `policy`:** Thiếu hoặc không parse được `policy` → rơi về `AuthorizationPolicy.none` (TUYỆT ĐỐI KHÔNG fallback `staff` như bug dòng 157–160 cũ).
2. **Kiểm `aud == "mcp:user"` VÀ `actor_kind == "ai"`:** Từ chối `403 INVALID_OAUTH_AUDIENCE` nếu sai `aud`; từ chối `403` nếu không phải AI delegated token hợp lệ.
3. **Kill-Switch & Lifecycle:** Kiểm `IsGlobalKillSwitchEnabledAsync` (`503`), `IsTenantKillSwitchEnabledAsync` (`403`), `UserMcpTenantConfig.enabled` (`403`), và **`TenantLifecycleGuard`** ngay tại cửa auth middleware (chặn tenant `Terminated` ngay từ `initialize`/`tools/list`).
4. **Live Identity & Revocation:** Kiểm `GlobalUser` (`!isRoot`, `isActive`, `lockedAt == null`, `GlobalUserAccountState.IsActiveOrLegacy`), `AuthorizedUser` (`isActive`, `!membershipRevoked`), **`token.permVer == live.AuthorizedUser.permVer`**, và `IsOAuthGrantRevokedAsync(oi_au_id / jti)` → lệch/bị thu hồi trả `401 CREDENTIAL_REVOKED`.
5. **Cưỡng chế `scope`:** Nối `UserMcpAmbientContext.GetTokenScopes` vào `UserMcpExecutionPipeline` & `UserMcpToolRegistry` (`mcp:read`, `mcp:write_light`, `mcp:draft`; thiếu quyền trả `403 INSUFFICIENT_SCOPE`).
6. **Nạp đủ ngữ cảnh phiên:** Điền `sub_schema`, `sub_id`, `activeRole` (từ JWT claim đã được `PrepareExchangeAsync` xác thực, fallback `live.AuthorizedUser`) vào `UserSessionContext` và áp `ApplyAiActorClamp()`.
7. **Phân loại chính xác `401 TOKEN_EXPIRED`:** Bắt `JwtBearerEvents.OnAuthenticationFailed` với `SecurityTokenExpiredException` để trả đúng `{"status":"error","errorCode":"TOKEN_EXPIRED",...}` + giữ nguyên header `WWW-Authenticate` RFC 9728; giữ `503 AUTH_INFRASTRUCTURE_UNAVAILABLE` + `Retry-After: 5`.

---

## 3. Bảng Mã Lỗi Chuẩn Hóa & Hành Vi Xử Lý Bắt Buộc

| HTTP Status | `errorCode` từ `#2A` (`Headless.UserMcp`) | Hành vi bắt buộc của `#1` (RAGFlow Backend/Widget) | Hành vi bắt buộc của `#2B-2` (`FRONTEND/cms`) |
|---|---|---|---|
| `401` | `TOKEN_EXPIRED` | Không làm sập phiên; báo `RAGFLOW_WIDGET_AUTH_EXPIRED` lên trang chủ hoặc thử lại tối đa 1 lần sau khi nhận token mới | Tự gọi `POST /api/account/exchange-mcp-token` lấy JWT mới, đẩy xuống iframe qua `RAGFLOW_WIDGET_SET_AUTH` |
| `401` | `CREDENTIAL_REVOKED`, `ACCOUNT_DISABLED`, `IDENTITY_NOT_FOUND`, `INVALID_OAUTH_CLAIMS` | Xóa token khỏi RAM, gửi `RAGFLOW_WIDGET_AUTH_CLEARED`, fallback về Tri thức thuần | Kiểm tra trạng thái phiên đăng nhập của user |
| `403` | `INVALID_OAUTH_AUDIENCE`, `TENANT_MISMATCH`, `USER_MCP_TENANT_DISABLED`, `ROOT_NOT_ALLOWED_ON_USER_MCP`, `R_AI_2_FORBIDDEN`, `INSUFFICIENT_SCOPE` | Trả tool-text có cấu trúc (không crash Eino `ToolsNode`), chuyển sang trả lời bằng Kho tri thức | Ghi log giám sát (không lặp retry vô hạn) |
| `429` | Rate limit (`60 req/min` / `8 concurrent`) | Trả thông báo mềm yêu cầu thử lại sau ít giây | — |
| `503` / `504` / Timeout `>10s` / Lỗi kết nối | `AUTH_INFRASTRUCTURE_UNAVAILABLE`, `MCP_DISABLED_GLOBAL` hoặc transport error | **KHÔNG coi là 401/logout**; kích hoạt **`MCP Graceful Fallback`** chuyển lỗi thành tool-text có cấu trúc để LLM tự xoay sang trả lời bằng Kho Tri thức | — |

---

## 4. Giao thức `postMessage`, Làm Mới Ngầm & Duyệt Nháp Human-Only (`#2B-2` `FRONTEND/cms` ↔ `#1` RAGFlow Widget)

- **Phạm vi Frontend:** Chỉ triển khai trên monorepo **`E:\HEADLESS_CORE_2025\FRONTEND\cms`** (các app nhân sự `cms`, `qlvh`, `cdt`). **KHÔNG** đụng `FRONTEND/admin`.
- **Origin Pinning bắt buộc:** Tuyệt đối không dùng targetOrigin `'*'` khi gửi token; cấu hình `allowed_parent_origins` hỗ trợ wildcard `https://*.qltn.vn` và exact local/staging origins + `strict_origin_check = true`.
- **Cấm tuyệt đối:** Không đưa JWT lên URL query string; không lưu `refresh_token`/`client_secret` trong iframe; không lưu MCP JWT vào `localStorage`; không ghi `X-MCP-Authorization` vào DB/log/T0 Cache.
- **Chuỗi thông điệp chuẩn:**
  1. Iframe → Parent: `{ type: "RAGFLOW_WIDGET_AUTH_READY" }`
  2. Parent (Lazy Exchange — chỉ khi user mở Chat & thỏa Nhóm 1) → gọi `POST /api/account/exchange-mcp-token` bằng Human Token A → gửi vào Iframe: `{ type: "RAGFLOW_WIDGET_SET_AUTH", authorization: "Bearer <mcp_jwt>", expiresAt: <unix_ms> }`
  3. Iframe → Parent: `{ type: "RAGFLOW_WIDGET_AUTH_ACK" }`
  4. **Proactive Refresh (Parent):** Trước `expiresAt - 90_000ms`, nếu phiên chat còn mở, Parent tự gọi `exchange-mcp-token` và đẩy lại `RAGFLOW_WIDGET_SET_AUTH`.
  5. **Reactive Refresh (Iframe → Parent):** Khi backend RAGFlow báo `TOKEN_EXPIRED`, Iframe gửi `{ type: "RAGFLOW_WIDGET_AUTH_EXPIRED" }`; Parent cấp lại token mới qua `RAGFLOW_WIDGET_SET_AUTH` (chặn vòng lặp tối đa 1 retry/turn + backoff).
  6. **Logout / Đổi dự án (`regcode`) / Đổi `activeRole`:** Parent lập tức gửi `{ type: "RAGFLOW_WIDGET_CLEAR_AUTH" }` → Iframe xóa RAM token và reset ngữ cảnh phiên.
  7. **Human-Only Draft Confirm:** Khi người dùng xác nhận bản nháp từ MCP trên UI CMS, chính **`FRONTEND/cms` (Parent)** gọi `POST /api/user-mcp/drafts/{draftId}/confirm` bằng **Human Token A** (KHÔNG gọi từ RAGFlow bằng MCP JWT vì `IsAiActorRequest()` chặn cứng `403`).

---

## 5. Ma Trận Đồng Bộ Cổng & Biến Môi Trường Local (Chống Trỏ Nhầm Sandbox!)

| Dịch vụ | Địa chỉ Local chuẩn | Lưu ý cấu hình bắt buộc khi test tích hợp local |
|---|---|---|
| **QLTN CoreAPI + IdentityServer (`BACKEND/api`)** | `http://localhost:4004` (`PublicBaseUrl: http://localhost:4004/identity`, `EnableIdentityServer: true`) | *Cảnh báo:* `BACKEND/docker-compose.local.yml` chạy `:4050` đang để `EnableIdentityServer: "false"` — khi test OAuth JWT local phải chạy hồ sơ có `EnableIdentityServer: true` (`:4004` hoặc bật cờ tương ứng). |
| **QLTN `Headless.UserMcp.Host`** | `http://localhost:5050` (`/mcp/v1/user`) | *Cảnh báo:* `Headless.UserMcp.Host/docker-compose.local.yml` hiện đang trỏ `JwtAuthority`/`JwtMetadataAddress` lên **Sandbox** và chưa bật `EnableOAuthJwt`! Phải bổ sung override/env local trỏ về `http://host.docker.internal:4004/identity` (hoặc `http://localhost:4004/identity`), đặt `UserMcp__EnableOAuthJwt=true`, `UserMcp__JwtRequireHttpsMetadata=false` (chỉ cho Development), `UserMcp__JwtValidateAudience=false` (middleware tự check `RequiredOAuthAudience="mcp:user"`). |
| **QLTN `FRONTEND/cms`** | `http://localhost:3000` (hoặc port dev của app `cms`/`qlvh`/`cdt`) | Cấu hình `dev-env/env_local.js` trỏ API về `:4004`, User-MCP về `:5050`, RAGFlow Widget về `:3060`. |
| **RAGFlow (`RagFlowMaster`)** | `http://localhost:3060` + `local-ai-hub :18000` | Trong Tuần 3–6 test song song bằng `local-ai-hub :18000` + `PAT umcp_*`; từ Mốc M3 chuyển 100% sang OAuth JWT thật từ `:4004` → `:5050`. |
| **DemegoBO / EvidenceAtlas** | `DemegoBO :3050/:3051` · `EvidenceAtlas :3071` | Độc lập, kết nối qua `CONTRACT-02` & `CONTRACT-03`. |
