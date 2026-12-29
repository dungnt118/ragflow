---
type: program
id: program-phase1-ecosystem-foundation
title: "Giai đoạn 1 (Tháng 1–3 · 12 Tuần): Xây Móng Hiến pháp, Chuẩn hóa Downstream RFX-1, Thông mạch OAuth JWT QLTN & Khóa Rò rỉ BO-Demego"
version: "1.0.0"
status: active
created: "2026-12-29"
constitution: "_bmad-output/council-ecosystem-agent-widget-evaluation/council-ecosystem-agent-widget-evaluation.md"
html_constitution: "_bmad-output/council-ecosystem-agent-widget-evaluation/bao-cao-hoi-dong-danh-gia-he-sinh-thai-agent-widget.html"
control_brain_repo: "d:/PROJECTS/RagFlowMaster"
target_repos:
  - id: "PACK-1"
    name: "RagFlowMaster"
    path: "d:/PROJECTS/RagFlowMaster"
    docker_verify: "http://localhost:3060 + http://localhost:18000"
  - id: "PACK-2A"
    name: "SAAS QLTN — Headless.UserMcp"
    path: "E:/HEADLESS_CORE_2025/BACKEND"
    docker_verify: "http://localhost:5050/mcp/v1/user"
  - id: "PACK-2B"
    name: "SAAS QLTN — CoreAPI IdP (2B-1 ADR 07) & Web Portal FRONTEND/cms (2B-2, bỏ FRONTEND/admin)"
    path: "E:/HEADLESS_CORE_2025/BACKEND + E:/HEADLESS_CORE_2025/FRONTEND/cms"
    docker_verify: "QLTN Local IdP :4004 + User-MCP :5050 + FRONTEND/cms"
  - id: "PACK-3"
    name: "DemegoBO"
    path: "e:/HEADLESS_CORE_2025/DemegoBO"
    docker_verify: "http://localhost:3050 + http://localhost:3051"
  - id: "PACK-4"
    name: "EVIDENCE-ATLAS"
    path: "e:/HEADLESS_CORE_2025/EVIDENCE-ATLAS"
    docker_verify: "http://localhost:3071"
contracts:
  - "contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md"
  - "contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md"
  - "contracts/CONTRACT-03-demegobo-hardened-sync-boundary.md"
locked_decisions:
  - "DEC-01: Nhân sự BQL/Tổ chức ưu tiên dùng dữ liệu sống (User-MCP); Cư dân dùng trước Hỏi đáp Tri thức & Hướng dẫn."
  - "DEC-02 (PA 2 LOCKED): OAuth 2.1 Token Exchange (RFC 8693/8707, aud='mcp:user', actor_kind='ai', TTL 15-30m) kế thừa ADR 07 AiDelegationTokenService (3 điểm nhỏ CoreAPI, 0 appsettings edits, 0 đụng FRONTEND/admin); dùng PAT umcp_* làm cầu test song song Tháng 1."
  - "DEC-03: Đơn cổng Tri thức (100% BO-Demego -> EvidenceAtlas -> RAGFlow); dừng đường đồng bộ trực tiếp BO -> RAGFlow."
  - "DEC-04: Kiến trúc Downstream 3 Vòng RFX-2 trên RAGFlow + nhịp đồng bộ Upstream 6 pha cuối GĐ1."
---

# Program Giai đoạn 1 (Tháng 1–3): Xây Móng Hiến pháp & Kiểm soát Thống nhất 4 Dự án

## 1. Kiến trúc Điều phối 5 Trụ cột (Control-Brain Federated Governance)

1. **Một Đầu Não Điều Phối Trung Tâm (`Control Brain` tại phiên `RagFlowMaster`):**
   - Sở hữu toàn bộ Program Tree, 3 Hợp đồng đóng băng (`CONTRACT-01..03`), sổ cái `tickets/tickets.toml` và quyền ký duyệt cổng `M1..M4`.
   - Tuyệt đối **KHÔNG** sửa mã nguồn tràn lan sang các kho khác từ phiên Đầu não.
2. **Năm Gói Bàn Giao Độc Lập (`PACK-1`, `PACK-2A`, `PACK-2B`, `PACK-3`, `PACK-4`) cho 5 phiên AI-Agent song song:**
   - Mỗi phiên AI-Agent chạy đúng trong thư mục kho của mình, tuân thủ 100% kỷ luật nội bộ của kho đó (đặc biệt tách `#2A Headless.UserMcp*` khỏi `#2B Identity/Portal` để giữ bất biến `INV-UMCP-01` **0 dòng sửa CoreAPI**).
   - Mỗi phiên nhận đúng `SPEC.md` + `MASTER_PROMPT.md` + file `CONTRACT-*.md` liên quan và bắt buộc nộp lại **Return Evidence Bundle** theo chuẩn `RETURN_EVIDENCE_AUDIT_CHECKLIST.md` (không chấp nhận báo xong miệng).
3. **Khóa Hợp Đồng Trước Khi Code (`Contract-First Freeze`):**
   - Mọi thay đổi trên `CONTRACT-01..03` trong suốt GĐ1 bắt buộc đi qua **Change Control** tại Đầu não và ghi vào mục RAID trên Bảng Điều Hành BO-Demego.
4. **Kiểm chứng 2 lớp (`Local Gate` → `4-Stack Integration Mesh`):**
   - Mỗi kho tự vượt Local Gate trên cụm Docker riêng (`:3060`, `:5050`, `:3050/:3051`, `:3071`) trước khi ghép liên kho chạy **6 kịch bản `X-E2E-01..06`**.
5. **Release Train 1 Chiều + Nhịp Đồng Bộ Upstream Cuối GĐ1:**
   - Thứ tự phát hành bắt buộc: **(1) `DemegoBO` → (2) `SAAS QLTN` → (3) `EVIDENCE-ATLAS` → (4) `RagFlowMaster` (sau khi hoàn tất `ragflow_merge_upstream` 6 pha)**.

---

## 2. Lộ trình 12 Tuần & 4 Cổng Kiểm Soát Cứng (`M1 → M4`)

| Mốc | Thời gian | Trọng tâm thực thi | Điều kiện PASS (Go / No-Go Gate) |
|---|---|---|---|
| **M1 (Chặng S0)** | Tuần 1–2 | Đóng băng `CONTRACT-01..03`; lập Bảng Điều Hành BO; `PACK-1` dọn móng `RFX-1` (di dời `v000002`); `PACK-3` vá 5 lỗ hổng BO-Demego & dừng sync thẳng sang RAGFlow. | 3 Hợp đồng đóng băng; `RagFlowMaster` có `0` file custom trong `internal/migration/v000*.go`; `DemegoBO` PASS E2E `0%` rò rỉ trên `:3050/:3051`. |
| **M2 (Chặng S1)** | Tuần 3–6 | Thi công song song độc lập 5 Gói Bàn Giao (`#1`, `#2A`, `#2B`, `#3`, `#4`); RAGFlow test song song bằng `local-ai-hub :18000` + `PAT umcp_*` trong khi QLTN xây OAuth JWT Phase 4. | Cả 5 Gói nộp đủ **Return Evidence Bundle**, Đầu não audit độc lập PASS 100% Local Gate từng kho. |
| **M3 (Chặng S2)** | Tuần 7–9 | Ghép nối thật **4-Stack Mesh** (`:3071` → `:3060` ↔ QLTN OAuth JWT thật, tắt PAT); chạy **6 kịch bản `X-E2E-01..06`**; Pilot thực tế 1–2 BQL thật (BQL: Tri thức + MCP; Cư dân: Tri thức). | PASS `6/6` `X-E2E`; `0%` rò chéo 2 tòa nhà; `0%` sập phiên khi ngắt MCP; Pilot BQL `Avg ≤ 15K tok/lượt`, chất lượng `≥ 85%`. |
| **M4 (Chặng S3)** | Tuần 10–12 | Chạy `ragflow_merge_upstream` 6 pha trên `RagFlowMaster` (gỡ mã trùng Upstream, nhận ACL/PDF/TableChunker mới); chạy **Release Train 4 bước** lên Production; ký Exit Gate mở GĐ2. | `audit_upstream_delta.ps1` xác nhận tỷ lệ xâm lấn giảm mạnh về quỹ đạo `< 20%`; `GATE-01..09` + `X-E2E-01..06` `0` hồi quy; Production 4 hệ thống `Up/Healthy`. |

---

## 3. Bộ 6 Kịch Bản Kiểm Thử Liên Kho Bắt Buộc (`X-E2E-01 .. X-E2E-06`)

| Mã | Tên kịch bản | Luồng kiểm chứng thật xuyên hệ thống | Tiêu chí PASS cứng |
|---|---|---|---|
| **X-E2E-01** | Vòng đời OAuth JWT & Refresh ngầm | Nhân sự BQL đăng nhập Web QLTN → mở Widget RAGFlow → hỏi dữ liệu sống → vượt qua 2 chu kỳ hết hạn JWT (refresh ngầm) → đăng xuất / đổi quyền trên QLTN → gửi lại JWT cũ. | `0` lần ngắt phiên hay báo lỗi khi refresh; JWT cũ sau logout/đổi quyền bị chặn `401` ngay lập tức (`permVer` check). |
| **X-E2E-02** | Zero Tenant/Role Bleed & 4 Nhóm Danh tính | Mở 2 phiên BQL của 2 tòa nhà khác nhau + cố tình gửi giả mạo `inputs.locked_meta_data_filter` từ trình duyệt; thử thêm tài khoản Cư dân, SuperAdmin/Root và phiên chưa chọn dự án. | `0%` rò chéo dữ liệu KB và QLTN; Cư dân/Root/chưa chọn dự án bị chặn khỏi User-MCP nhưng Cư dân vẫn hỏi đáp tri thức mượt. |
| **X-E2E-03** | Chịu lỗi mềm (`MCP Graceful Fallback`) | Tắt giả lập cổng QLTN User-MCP hoặc chèn độ trễ `> 10s` / `HTTP 503` khi nhân sự đang chat trên Widget RAGFlow. | `0%` sập lượt chạy Agent; RAGFlow tự trả lời bằng Kho tri thức + thông báo thân thiện, không lộ token/stacktrace. |
| **X-E2E-04** | Kỷ luật Chi phí & Chống Spam | Gửi chùm request công cộng vượt ngưỡng; chạy bộ câu hỏi Pilot BQL và ép 1 truy vấn suy luận Mode 5 chạy dài. | Rate Limit trả `429` đúng ngưỡng; Pilot BQL đạt `Avg ≤ 15.000` token/lượt; Mode 5 ngắt đúng trần `64.000` token; `0%` timeout 75s. |
| **X-E2E-05** | Đồng bộ Feed 1 + Media + `UPSERT_API` | Cập nhật nội dung + gỡ lưu trữ 1 bài có nhiều ảnh & video trên EvidenceAtlas → chạy đồng bộ sang RAGFlow; test `PUT/DELETE .../documents/external/:source_key`. | `0%` Draft lọt; `0%` nhân đôi chunk; `100%` ảnh hiển thị từ MinIO RAGFlow; video mở Range `206` và trả `403/404` sau khi gỡ bài; `UPSERT_API` idempotent 2 lần chạy. |
| **X-E2E-06** | Cô lập Đầu nguồn BO-Demego | Quét API sync của `DemegoBO` với `BO_API_KEY` + `?includePrivate=true` + dữ liệu cuộc họp `PRIVATE`, `SCHEDULED`, `local-fallback` và file `INTERNAL` chưa duyệt. | `0%` bản ghi nhạy cảm/nháp/giả lập lọt ra; trường `decisions` & `deadline` xuất đúng; đường sync thẳng sang RAGFlow khách hàng đã tắt. |

---

## 4. Liên Kết Bảng Điều Hành Trung Tâm trên BO-Demego (`bo_ip_*`)

- **Dự án Nội bộ:** `AI — Đề án AI nội bộ — Bot Tri thức` (`projectId: 6b0cdd98c1651636f6db7793`)
- **7 Công việc Kiểm soát Chuỗi Phụ thuộc (gán cho PM Kỹ thuật Nguyễn Tuấn Dũng):**
  - `AI-105` (`6b339ae23c0e9740eae80a36`): `[TECH · M1 · PACK-1A]` RagFlowMaster — Dọn móng RFX-1 & Di dời `v000002`
  - `AI-106` (`6b339ae23c0e9740eae80a9b`): `[TECH · M1 · PACK-3]` DemegoBO — Vá 5 lỗ hổng `ragflow-sync` & Dừng sync thẳng
  - `AI-107` (`6b339ae23c0e9740eae80b01`): `[TECH · M2 · PACK-1B]` RagFlowMaster — Scope, MCP Fallback, `UPSERT_API`, Rate Limit & `*.qltn.vn`
  - `AI-108` (`6b339ae23c0e9740eae80b68`): `[TECH · M2 · PACK-2A]` QLTN `Headless.UserMcp` — 7 chốt OAuth JWT PA 2 & Parity đầy đủ với PAT (0 dòng CoreAPI)
  - `AI-109` (`6b339ae23c0e9740eae80bce`): `[TECH · M2 · PACK-2B]` QLTN CoreAPI IdP (2B-1 ADR 07, 0 appsettings) & `FRONTEND/cms` (2B-2, bỏ `admin`) — `exchange-mcp-token` & Refresh ngầm
  - `AI-110` (`6b339ae23c0e9740eae80c32`): `[TECH · M2 · PACK-4]` EvidenceAtlas — Feed 1/Media (`:3071`) & Tiền thiết kế Migration `135`
  - `AI-111` (`6b339af33c0e9740eae80c97`): `[TECH · M3–M4 · GATE]` Ghép 4-Stack Mesh (`X-E2E-01..06`), Upstream Sync 6 pha & Release Train *(phụ thuộc `AI-105..AI-110`)*
- **RAID Hiến pháp đã khóa trên BO-Demego:**
  - Quyết định `OK`: `D12` & `D15` (`DEC-01/02 · Chốt PA 2`), `D13` (`DEC-03`), `D14` (`DEC-04`).
  - Trung tâm Điều phối HTML (kèm Prompt Studio Copy 1-Click & Theo dõi tiến độ): `control-center-phase1.html`.
  - Rủi ro `MONITORING`: `R14` (Lệch hợp đồng 5 phiên Agent song song, điểm `12`), `R15` (Trùng `v000002` + lỗi fail-open `policy` OAuth + rò rỉ BO, điểm `20`).

