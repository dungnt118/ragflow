---
title: "Hiến pháp Kiến trúc & Báo cáo Hội đồng BMad v2.0: Hệ sinh thái Trợ lý AI, Downstream RAGFlow Bền vững & Lộ trình Dài hạn"
template: "arch-enterprise + tech-evaluation + solution-design + party-mode (BMad Constitutional Charter)"
version: "2.0.0"
status: final
created: "2026-12-29"
updated: "2026-12-29"
review_round: 2
council_members:
  - "Winston (Kiến trúc sư Hệ thống — bmad-agent-architect)"
  - "Mary (Chuyên gia Phân tích Nghiệp vụ — bmad-agent-analyst)"
  - "John (Quản lý Sản phẩm — bmad-agent-pm)"
  - "Sally (Thiết kế Trải nghiệm Người dùng — bmad-agent-ux-designer)"
  - "Murat (Kiến trúc sư Kiểm định & Rủi ro — bmad-tea)"
  - "Amelia (Kỹ sư Thực thi — bmad-agent-dev)"
locked_decisions:
  - "DEC-01: QLTN giai đoạn đầu ưu tiên dữ liệu sống (User-MCP) cho Nhân sự BQL/Tổ chức; Cư dân dùng trước chế độ Hỏi đáp Tri thức & Hướng dẫn."
  - "DEC-02: Xác thực QLTN -> Widget dùng chuẩn OAuth JWT (Phase 4, aud='mcp:user') làm chuẩn Hiến pháp dài hạn (PAT chỉ dùng cho nội bộ Dev/QA)."
  - "DEC-03: Đơn cổng Tri thức (Single Funnel) — 100% tri thức BO-Demego đi qua EvidenceAtlas kiểm chéo xung đột & chuẩn hóa trước khi lên RAGFlow; không mở nhánh BO -> RAGFlow song song."
  - "DEC-04: Kiến trúc Downstream bền vững 3 Vòng (RFX-2) cho RAGFlow + chu kỳ đồng bộ Upstream theo từng giai đoạn 2–3 tháng."
sources:
  - "d:/PROJECTS/RagFlowMaster (HEAD 64cd9f59c, docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md, .agents/skills/ragflow_merge_upstream/SKILL.md)"
  - "e:/HEADLESS_CORE_2025/EVIDENCE-ATLAS (HEAD c9fc8e8, migrations 001..134, external-knowledge-source-service.ts, knowledge-index-service.ts, unified-c3-queue-routes.ts, publication-dispatcher.ts)"
  - "e:/HEADLESS_CORE_2025/DemegoBO (HEAD be0775e, meetings/documents schemas & ragflow-sync endpoints, ai-audio.service.ts)"
  - "E:/HEADLESS_CORE_2025/BACKEND (Headless.UserMcp*, Headless.ISCore, AppTokenIssuer.cs, AccountApiV2Controller.cs, UserMcpAuthMiddleware.cs, UserMcpOptions.cs)"
html_view: "bao-cao-hoi-dong-danh-gia-he-sinh-thai-agent-widget.html"
---

# Hiến pháp Kiến trúc v2.0 & Báo cáo Thẩm định Hội đồng BMad (Vòng 2)

> **Tư cách văn bản:** Tài liệu này được nâng cấp từ Báo cáo Đánh giá Vòng 1 thành **Hiến pháp Kiến trúc Dài hạn (Governing Architecture Constitution)** sau khi đã khóa 3 Quyết định chiến lược của Lãnh đạo và thẩm định kiểm chứng thực tế trên toàn bộ mã nguồn 4 nền tảng (**RAGFlow**, **EvidenceAtlas**, **BO-Demego**, **SAAS QLTN**). Lộ trình triển khai được hoạch định thong thả, vững chắc theo **3 Giai đoạn kế tiếp, mỗi giai đoạn 2–3 tháng (tổng 6–9 tháng)**.

---

## 1. Tám Điều khoản Hiến pháp Bất biến (`CONST-01 .. CONST-08`)

Mọi kế hoạch phát triển, nâng cấp hay tích hợp mới trong 2–3 năm tới trên cả 4 hệ thống **không được vi phạm** 8 điều khoản gốc sau:

1. **`CONST-01` — Phân định 4 Vai trò Không Chồng Chéo ("3 Nhà máy · 1 Mặt tiền · 2 Chế độ"):**
   - **BO-Demego:** Chỉ làm xưởng vận hành, trích xuất & duyệt sơ bộ nguyên liệu tri thức.
   - **EvidenceAtlas:** Độc quyền làm **Nhà máy Sản xuất, Kiểm chéo Xung đột & Chuẩn hóa Tri thức** + cung cấp **Pro Co-Pilot** bấm thao tác hộ có chọn lọc trên Web cho Admin/Triển khai.
   - **SAAS QLTN:** Độc quyền giữ **Dữ liệu sống, Phân quyền từng tòa nhà/tổ chức & Cổng Tạo Nháp an toàn**.
   - **RAGFlow:** Độc quyền làm **Cổng Phân phối Trợ lý Đại trà Đa kênh** (Web Widget, Mobile, Telegram, Zalo OA) phục vụ 90–95% lưu lượng.
2. **`CONST-02` — Luật Đơn Cổng Tri Thức (Single-Funnel Knowledge Sovereignty — khóa `DEC-03`):**
   - **100% tri thức** (cả sản phẩm/ngành lẫn nội quy/quyết định từ BO-Demego) bắt buộc chảy qua **1 cửa quản trị duy nhất là EvidenceAtlas** để lọc nhiễu, che PII, kiểm chéo xung đột (`DOC ↔ CODE` và `DOC ↔ DOC`) và chuẩn hóa trước khi sang RAGFlow.
   - Chấm dứt đường đi tắt trực tiếp `BO-Demego → RAGFlow`. Tuyệt đối không đồng bộ biên bản họp thô, bản nháp, cuộc họp riêng tư hay dữ liệu ghi âm giả lập (`local-fallback`).
   - **Bất biến Cách ly Nội bộ vs Khách hàng bên trong 1 Cổng Atlas:** Dùng chung 1 nền tảng EvidenceAtlas nhưng **bắt buộc tách Dự án độc lập** (`proj_qltn_product` vs `proj_thannong_internal`) + gắn nhãn `sensitivity_level` / `audience` cứng trên Feed 2 để 0% nội quy công ty Thần Nông có thể rò sang trợ lý khách hàng.
3. **`CONST-03` — Luật Downstream Bền vững 3 Vòng cho RAGFlow (`RFX-2` — khóa `DEC-04`):**
   - Mọi phát triển mới cho RAGFlow phải ưu tiên theo thứ tự: **Vòng 0 (Tách hẳn ngoài lõi — 0% xung đột Upstream)** → **Vòng 1 (Khớp cắm mỏng `RFX-1` trong `internal/ext/` & `web/src/ext/`, tối đa 1–3 dòng chạm lõi, cấm chiếm `internal/migration/v000xxx_*.go`)** → **Vòng 2 (Lõi Upstream sạch — Hội tụ ưu tiên Upstream, chủ động gỡ bỏ mã custom khi bản gốc hỗ trợ rộng hơn)**.
   - Cấm tuyệt đối đưa Video Parser, Browser DOM Automation hoặc AST Code Analysis vào lõi RAGFlow.
4. **`CONST-04` — Luật Phân Tầng Danh Tính & Quyền Sống (khóa `DEC-01` & `DEC-02`):**
   - **Cổng QLTN User-MCP (`/mcp/v1/user`)** chỉ kích hoạt cho **Nhân sự BQL / Tổ chức (`staff`, hoặc `admin` bị kẹp xuống `staff`, `isRoot=false`)** đã chọn rõ mã dự án (`regcode`) của tenant đã opt-in.
   - **Cấm tuyệt đối** kết nối cổng Admin-MCP (`/mcp`) vào Widget khách hàng; chặn kích hoạt User-MCP với **Cư dân (`resident`)**, **SuperAdmin/Root (`isRoot=true`)** và phiên chưa chọn dự án (`global_user`).
   - Chuẩn xác thực Production dài hạn là **OAuth JWT chuyên biệt (`aud = "mcp:user"`)** có cơ chế làm mới ngầm từ trang chủ QLTN; tuyệt đối không hạ `RequiredOAuthAudience` về JWT đăng nhập Web thông thường (giữ nguyên bất biến `INV-UMCP-01`).
5. **`CONST-05` — Luật An Toàn Tác Động Dữ Liệu (Human-in-the-Loop Write Boundary):**
   - Trên cổng đại trà (RAGFlow + QLTN User-MCP), AI chỉ được đọc dữ liệu theo đúng quyền người dùng và tạo **Bản nháp (`WriteDraft`)**; chỉ con người đăng nhập phiên thật trên Web Portal mới được bấm xác nhận cuối cùng (AI bị cấm tuyệt đối ở tầng máy chủ).
   - Trên cổng cao cấp (EvidenceAtlas Operator Pro), mọi thao tác thay đổi dữ liệu bắt buộc dừng xin duyệt **L3 ký mật mã HMAC-SHA256** gắn chặt trạng thái màn hình thật.
6. **`CONST-06` — Luật Chịu Lỗi Mềm & Chống Đứt Gãy Trải Nghiệm (Graceful Degradation):**
   - Mọi sự cố ở QLTN MCP (quá giờ, lỗi 5xx, mất kết nối, hết hạn token) tuyệt đối **không được làm sập phiên chat** của RAGFlow — phải tự chuyển sang trả lời mềm bằng Kho Tri thức kèm hướng dẫn rõ ràng hoặc kích hoạt làm mới thẻ ngầm.
   - Mọi giới hạn kỹ thuật không được hiện thông báo ngõ cụt (phải kèm nút bấm điều hướng hoặc thẻ hành động).
7. **`CONST-07` — Luật Kỷ Luật Chi Phí & Phân Tầng Lưu Lượng (FinOps Ceiling):**
   - Bảo vệ tỷ lệ lưu lượng: **Tầng 0 Cache (0đ)** → **Tầng 1 RAG tinh gọn (1 lượt AI)** → **Tầng 2 Agent + QLTN MCP (trần cứng 64K token, mục tiêu ≤ 15K/lượt)** → **Tầng 3 Atlas Pro Co-Pilot (cấp hạn mức ngày cho Admin/Triển khai)**.
   - Mọi cổng công cộng bắt buộc có giới hạn tần suất (Rate Limit) và cấm mở trần 500K token cho người dùng cuối.
8. **`CONST-08` — Luật Cổng Nghiệm Thu & Đồng Bộ Định Kỳ:**
   - Không chuyển giai đoạn khi chưa đạt 100% Cổng Nghiệm thu (Exit Gate) của giai đoạn hiện hành.
   - Cuối mỗi giai đoạn (chu kỳ 2–3 tháng), bắt buộc chạy quy trình 6 pha `ragflow_merge_upstream` (kiểm toán xung đột, dọn mã custom bị bản gốc thay thế, cập nhật các tinh hoa chọn lọc từ Upstream ổn định).

---

## 2. Thẩm định Chuyên sâu Vòng 2 cho 3 Quyết định Đã Chốt

### 2.1. Thẩm định `DEC-02`: Option (a) — Bật OAuth JWT Phase 4 trên QLTN User-MCP
- **Phán quyết Hội đồng Vòng 2:** **ĐỒNG Ý 100% là chuẩn Hiến pháp dài hạn** — đặc biệt phù hợp với nhịp 2–3 tháng/giai đoạn. **Cảnh báo thực chứng cực quan trọng từ mã nguồn `Headless.UserMcp` & `Headless.ISCore`:** hiện **chưa thể chỉ bật cờ `EnableOAuthJwt = true` là chạy ngay**, vì cần hoàn thiện **2 khối việc rõ ràng ở Giai đoạn 1**:
  1. **Khối A — Vá 6 điểm thiếu sót trên Resource Server (`Headless.UserMcp` — hiện 0% test coverage nhánh OAuth):**
     - **Sửa lỗi bảo mật fail-open `policy` (`UserMcpAuthMiddleware.cs:157-160`):** khi claim `policy` thiếu/lỗi đang tự gán thành `staff` → bắt buộc sửa về `none`.
     - **Bổ sung kiểm soát thu hồi phiên (`permVer`, `accountState`, `membershipRevoked`, `TenantLifecycleGuard`):** để nhân sự vừa bị khóa tài khoản, đổi quyền hay đăng xuất không thể tiếp tục dùng JWT cũ tới khi hết hạn; nối `MarkOAuthGrantRevokedAsync` vào luồng đăng xuất.
     - **Cưỡng chế `scope` (`mcp:read`, `mcp:write_light`, `mcp:draft`):** hiện mới đọc vào bộ nhớ, chưa gắn kiểm tra trong pipeline thực thi.
     - **Điền đủ `sub_schema` & `sub_id`** vào phiên OAuth JWT (ngang hàng nhánh PAT để các lệnh tự phục vụ nhân sự hoạt động đúng).
     - **Phân loại rõ mã lỗi `TOKEN_EXPIRED`** qua `JwtBearerEvents.OnAuthenticationFailed` (thay vì gom chung `UNSUPPORTED_TOKEN`) để trang chủ QLTN biết khi nào cần làm mới thẻ ngầm; và bổ sung cấu hình **CORS / Reverse Proxy cùng miền** cho các lời gọi trình duyệt (như bấm xác nhận Bản nháp).
  2. **Khối B — Xây nguồn phát JWT mang `aud = "mcp:user"` & Cơ chế Refresh ngầm:**
     - Toàn bộ JWT Web QLTN hiện tại đều gắn `aud = clientId` (VD `tenant.employee.web`) và bị User-MCP từ chối `403 INVALID_OAUTH_AUDIENCE`.
     - Phía QLTN Identity/Core API xây luồng **Token Exchange / Delegated MCP Token** chính thức cấp JWT ngắn hạn (15–30 phút) mang `aud = "mcp:user"`, `regcode`, `permVer`, `sub_schema`, `sub_id`, và `mcp:*` scopes.
     - **Trang chủ Web QLTN (Parent App)** tự làm mới thẻ trước khi hết hạn (proactive 60–120s) và cấp lại cho Widget qua `postMessage` khóa tên miền (cấm đặt token trên URL, cấm giữ `client_secret`/`refresh_token` trong iframe). Trong lúc xây dựng/kiểm thử nội bộ đầu GĐ1, dùng tạm PAT `umcp_*` làm công cụ QA.

### 2.2. Thẩm định `DEC-03`: Đơn cổng Tri thức (`BO-Demego → EvidenceAtlas → RAGFlow`)
- **Phán quyết Hội đồng Vòng 2:** **ĐỒNG Ý 100% về tầm nhìn gom 1 cửa để trị tận gốc xung đột tri thức & chuẩn hóa đầu ra.** Tuy nhiên, kiểm chứng trực tiếp mã nguồn `EVIDENCE-ATLAS` (HEAD `c9fc8e8`, Migration `134`) phát hiện **4 điều kiện kỹ thuật bắt buộc phải xây trên EvidenceAtlas ở Giai đoạn 1–2** thì mô hình Đơn cổng mới thực sự vận hành được:
  1. **Mở đường xuất Feed 2 + Dual-Sync cho Kho Tri thức Ngoài (`Migration 135_*`, lưu ý slot `128` đã bị dùng):** Hiện tại `external_knowledge_sources` mới chỉ nằm nội bộ trong Atlas cho AskAtlas đọc, **chưa có API kéo Feed 2 hay bộ đẩy `UPSERT_API`** (`0%` đã code trong `EVIDENCE-ATLAS`). Cần triển khai trọn bộ Feed 2 + che PII + `effective_from/until` (đang là cột chết) + soft-delete tombstones + `UPSERT_API` ở **Migration `135_*`**.
  2. **Cô lập tuyệt đối Nội bộ Thần Nông vs Khách hàng SaaS bằng Phân khu Dự án + Nhãn Độ mật:** Vì mọi mảnh `EXTERNAL_SOURCE` trong cùng 1 dự án Atlas đều dùng chung phạm vi toàn dự án (`__project_global__`), Hiến pháp quy định dùng **chung 1 hệ thống quản trị EvidenceAtlas** nhưng tách thành **2 Dự án độc lập** (`proj_qltn_product` → nối RAGFlow Khách hàng; `proj_thannong_internal` → nối RAGFlow Nội bộ Thần Nông) kèm bộ lọc `sensitivity_level` / `audience` cứng trên Feed 2.
  3. **Bổ sung Chế độ Dự án `KNOWLEDGE_ONLY` (Không cần gắn mã nguồn Git):** Hiện tại dự án không gắn Git repo bị kẹt trạng thái `NOT_READY` và bị chặn `409 SOURCE_NOT_READY` ở một số cổng. Thêm cờ `project_mode = KNOWLEDGE_ONLY` giúp dự án Nội quy/Vận hành Thần Nông chạy mượt toàn bộ vòng duyệt, C3, PII và đồng bộ Feed 2 mà không cần tạo repo Git giả.
  4. **Xây Động cơ Phát hiện Xung đột `DOC ↔ DOC` (Quyết định sống còn!):** Hiện tại EvidenceAtlas chỉ tự động soi mâu thuẫn trên `REPO_DOC` và bộ đối chiếu C3 **trả lỗi 400 nếu so sánh hai tài liệu với nhau** (mới hỗ trợ `DOC ↔ CODE`). Để thực hiện đúng mục tiêu *"giải quyết xung đột tri thức"* khi gom BO-Demego vào Atlas, bắt buộc mở rộng bộ kiểm chéo hỗ trợ **cả `DOC ↔ DOC`** (so chính sách/quyết định mới từ BO với các tài liệu hiện hành để tự phát hiện mâu thuẫn và đề xuất thay thế bản cũ) lẫn **`EXTERNAL_SOURCE ↔ CODE`** cho dự án sản phẩm.
  5. **Thu hồi đường đi tắt `BO-Demego → RAGFlow`:** Chuyển đổi đường đồng bộ trên BO-Demego (sau khi vá 5 lỗ hổng bảo mật & `local-fallback` + gắn cổng duyệt Thẻ Tri thức 1 chạm) thành **đầu vào duy nhất cho EvidenceAtlas** — không cấu hình kéo trực tiếp từ BO sang RAGFlow nữa.

### 2.3. Thẩm định `DEC-04`: Kiến trúc Downstream RAGFlow Bền vững (`RFX-2` — 3 Vòng Cách Ly)
- **Thực trạng đo lường:** Nhánh tùy biến hiện tại đã chạm **442 tệp** (`336` tệp sửa chen vào lõi = **76% xâm lấn**), tạo ra **101 điểm xung đột** chỉ sau 2 tuần upstream phát triển và gây lỗi nghiêm trọng **trùng mã Migration `v000002`** (làm treo ứng dụng ngay lúc khởi động nếu gộp thẳng).
- **Kiến trúc 3 Vòng Bền vững cho toàn bộ tính năng cũ và mới:**
  - **Vòng 0 — Tách Hẳn Ngoài Lõi (0% Xung đột Upstream):**
    - **Floating Widget v2 Thương mại + Cầu nối Mobile SDK:** Tách khỏi `floating-chat-widget.tsx` (file đã sửa `+631/-266` dòng) thành gói giao diện độc lập (`web/src/ext/widget-v2/` hoặc package riêng `@demego/agent-widget-shell`) chỉ gọi Public SSE API chuẩn của RAGFlow → toàn bộ Mermaid, Carousel zoom ảnh, Thẻ Video, Thẻ Xác nhận Bản nháp QLTN, Ngữ cảnh trang (`Host Page Context`) phát triển tự do 100% không bao giờ xung đột khi nâng cấp RAGFlow!
    - **Lớp Cổng Biên (Edge/Gateway Guard):** Đặt Rate Limit công cộng, Wildcard Origin (`*.qltn.vn`) và kiểm chứng `Customer Signed JWT` ở lớp Reverse Proxy / `internal/ext/gateway/` độc lập.
  - **Vòng 1 — Khớp Cắm Mỏng Chuẩn `RFX-1` (`internal/ext/` & `web/src/ext/`):**
    - Tối đa 1–3 dòng hook ở file xương sống (`router.go`, `agent_routes.go`, `registry.go`, `routes-base.tsx`, `api.ts`, `navigation.ts`, `vi.ts`).
    - **Cấm tuyệt đối `internal/migration/v000xxx_*.go`** — di dời ngay `v000002` sang `internal/ext/schema/ensure.go` dùng bảng `custom_schema_version`.
    - Đặt `UPSERT_API`, `MCP Graceful Fallback`, `T0 Cache Agent Decorator`, `PII Scrubber`, `Zalo OA`, `FinOps`, `OSS Failover` vào các gói `internal/ext/<domain>/` với decorator `<= 15` dòng chạm lõi + đủ header Apache-2.0.
    - Mục tiêu đo tự động bằng `audit_upstream_delta.ps1`: hạ tỷ lệ xâm lấn tệp lõi từ **76% xuống < 20%**.
  - **Vòng 2 — Hội tụ Ưu tiên Upstream (Chu kỳ 2–3 tháng/lần):**
    - Cuối mỗi giai đoạn, chạy `ragflow_merge_upstream` theo bản phát hành ổn định (Release Tag) hoặc cherry-pick chọn lọc bản vá bảo mật/chính xác; **chủ động xóa bỏ mã custom đã bị upstream thay thế** (`v000015–17`, TableChunker `#23352/#23404`, ACL superset `#23278..#23512`, xóa dead code `MobileBottomNav`).

---

## 3. Lộ trình Dài hạn 3 Giai đoạn (Mỗi giai đoạn 2–3 tháng · Tổng 6–9 tháng)

### Giai đoạn 1 (Tháng 1–3): Xây Móng Hiến pháp, Khóa An toàn & Thông mạch BQL (OAuth JWT + RFX-1)
- **Mục tiêu:** Giải quyết dứt điểm nền móng Downstream `RFX-1`, vá toàn bộ lỗ hổng bảo mật trên 3 hệ thống, hoàn thiện **OAuth JWT Phase 4 (`DEC-02`)** trên QLTN và đưa Pilot Nhân sự BQL + Cư dân hỏi đáp tri thức vào chạy thực tế an toàn.
- **RAGFlow (Vòng 0 & Vòng 1):**
  - Thực hiện `RFX-1` P0–P1: di dời `v000002` sang `internal/ext/schema/ensure.go`, tách route/UI custom sang `internal/router/custom_routes.go` & `web/src/ext/` (kéo tỷ lệ xâm lấn giảm mạnh).
  - Vá lỗi khóa bộ lọc `withAgentEnforcedDocScope`; bọc `MCP Graceful Fallback` tại `internal/ext/mcp/`; bổ sung `UPSERT_API` qua route custom; bật Rate Limit công cộng + Wildcard Origin (`*.qltn.vn`) ở lớp Gateway; hạ trần Mode 5 về `64K` & kích hoạt Rerank.
- **SAAS QLTN (`DEC-01` & `DEC-02`):**
  - Vá 6 chốt bảo mật nhánh OAuth JWT trên `Headless.UserMcp` (lỗi fail-open `policy`, `permVer`, `scope`, `sub_schema/sub_id`, `TOKEN_EXPIRED`, CORS/BFF) + viết bộ test tự động cho `EnableOAuthJwt=true`.
  - Xây luồng Token Exchange / Delegated JWT trên Identity/Core API phát `aud="mcp:user"` (TTL 15–30p) + cơ chế refresh ngầm trên Web Portal QLTN.
- **BO-Demego (Khóa rò rỉ khẩn cấp):**
  - Chặn `includePrivate` với khóa hệ thống, loại trừ bản ghi âm lỗi `local-fallback` và cuộc họp chưa kết thúc, sửa lỗi rơi trường quyết định/deadline; gắn cờ ngừng đồng bộ trực tiếp sang RAGFlow.
- **Nhịp Đồng bộ Upstream cuối GĐ1:** Chạy `ragflow_merge_upstream` 6 pha — nhận bản vá bảo mật ACL/PDF/TableChunker ổn định & gỡ mã custom đã trùng với Upstream.
- **Exit Gate GĐ1:** 0% xung đột migration `v000xxx`; OAuth JWT `aud="mcp:user"` chạy thật End-to-End không cần tạo PAT tay + tự làm mới mượt qua 2 chu kỳ TTL; 0% rò chéo 2 tòa nhà; ngắt QLTN MCP không sập chat; Pilot BQL đạt chi phí ≤ 15K token/lượt.

### Giai đoạn 2 (Tháng 4–6): Đơn Cổng Tri Thức (`BO → Atlas → RAGFlow`) & Widget v2 Ngoài Vỏ (`Vòng 0`)
- **Mục tiêu:** Hiện thực hóa hoàn chỉnh **Luật Đơn Cổng (`DEC-03`)** có kiểm soát xung đột `DOC ↔ DOC` & tách dự án Nội bộ/Sản phẩm, đồng thời nâng cấp trải nghiệm người dùng lên chuẩn thương mại bằng **Widget v2 tách hoàn toàn ngoài lõi RAGFlow (`Vòng 0`)**.
- **EvidenceAtlas (Hoàn thiện Đơn cổng Tri thức):**
  - Triển khai **Migration `135_*`**: Feed 2 cho `external_knowledge_sources`, `sensitivity_level`, `audience`, `effective_from/until`, che PII tự động, soft-delete tombstones, và bộ đẩy `UPSERT_API` / `DUAL_PUSH_PULL`.
  - Mở chế độ dự án **`KNOWLEDGE_ONLY`** (không cần gắn Git repo) và thiết lập 2 dự án tách biệt: `proj_qltn_product` và `proj_thannong_internal`.
  - Xây **Động cơ Kiểm chéo Xung đột `DOC ↔ DOC`** (và `EXTERNAL_SOURCE ↔ CODE`) trong Truth Pyramid & C3 để thực sự giải quyết mâu thuẫn giữa các chính sách/quyết định BO.
- **BO-Demego (Cổng Chuyển thể 1 Chạm):**
  - Bổ sung luồng trích xuất Quyết định đã chốt sau họp thành Thẻ Tri thức chuẩn + duyệt 1 chạm → đẩy/kéo duy nhất sang EvidenceAtlas (xóa bỏ đường tắt BO → RAGFlow).
- **RAGFlow — Gói Widget v2 Độc lập (`Vòng 0` — 0% xung đột Upstream):**
  - Xây vỏ Widget v2 tách biệt `floating-chat-widget.tsx`: hiển thị sơ đồ **Mermaid**, băng chuyền phóng to ảnh, **Thẻ xem trước Video** (từ Atlas), **Thẻ Xác nhận Bản nháp QLTN 1 chạm**, nút đính kèm ảnh/Dừng/Làm mới, và nhận **Ngữ cảnh Trang đang mở (`Host Page Context`)**.
  - Kích hoạt **Customer Signed JWT** (1 Widget phục vụ hàng trăm tên miền khách hàng với đúng bộ tài liệu) và nối **T0 Cache (0đ)** cho nhánh FAQ của Agent Canvas.
- **SAAS QLTN (Báo cáo chuyên sâu):**
  - Mở chọn lọc các API/Plugin báo cáo tổng hợp (`report_*` / `dashboard_*`) trên User-MCP.
- **Nhịp Đồng bộ Upstream cuối GĐ2:** Đồng bộ Release Tag kế tiếp của RAGFlow (mục tiêu tỷ lệ xâm lấn tệp lõi `< 20%`, thời gian merge < 1 ngày).
- **Exit Gate GĐ2:** 100% tri thức BO đi qua 1 cửa Atlas, tự phát hiện mâu thuẫn giữa 2 quy định trái ngược; 0% nội quy Thần Nông lọt sang kho Khách hàng; Widget v2 chạy mượt trên 25+ tên miền & màn hình 390px; tổng chi phí token FAQ giảm ≥ 40% nhờ T0 Cache.

### Giai đoạn 3 (Tháng 7–9): Cầu nối Mobile, Cổng Dữ liệu Cư dân, Zalo OA & Atlas Pro Co-Pilot
- **Mục tiêu:** Phủ kín trải nghiệm trên App Mobile, mở rộng kênh Cư dân Việt Nam và thương mại hóa tính năng Trợ lý Bấm hộ Cao cấp.
- **Cầu nối Mobile & Web SDK (`Vòng 0`):** Đóng gói thư viện nhẹ cho Flutter / React Native / Web SPA (xử lý sẵn bắt tay OAuth, ngữ cảnh màn hình, và nhảy thẳng về màn hình gốc trong App khi bấm nút hành động).
- **SAAS QLTN (Mở rộng cho Cư dân):** Thiết kế lớp bề mặt API/scope an toàn riêng cho vai trò **Cư dân** (xem hóa đơn căn hộ, lịch sử thanh toán, gửi phản ánh), tách biệt tuyệt đối khỏi cổng Nhân sự BQL.
- **RAGFlow (`Vòng 1` — `internal/ext/`):** Phát triển kênh **Zalo OA** (`internal/ext/channels/zalo_custom.go`) và lớp che PII tự động trước khi câu hỏi gửi ra nhà cung cấp AI ngoài (`internal/ext/privacy/`).
- **EvidenceAtlas (Pro Co-Pilot):** Đóng gói **Operator Assistant Widget** thành gói chuyên sâu cho Đội triển khai / SuperAdmin trên Web (áp trần chi phí ngày, tự ẩn nút Widget RAGFlow khi kích hoạt).
- **Nhịp Đồng bộ Upstream cuối GĐ3:** Chạy đợt kiểm toán & đồng bộ Upstream định kỳ lần 3, hoàn tất vòng đời trưởng thành hệ sinh thái.
- **Exit Gate GĐ3:** App Mobile mở đúng màn hình đích từ chat; Zalo OA vận hành ổn định; Cư dân chỉ thấy đúng dữ liệu căn hộ của mình (0% rò chéo); Atlas Pro Co-Pilot kiểm soát đúng ngân sách ngày.
