# TÀI LIỆU BÀN GIAO TỰ ĐỘNG (`ACTIVE HANDOVER PACK`) — RAGFlow (`RagFlowMaster`)

- **Run ID gốc:** `prod-20261119-150223-S6-full-release-regression`
- **Ngày kết xuất:** `2026-11-19`
- **Môi trường kiểm định:** `prod` (`PROD`)
- **Trạng thái vòng đời:** `OPEN` *(Chuyển dần: `OPEN` → `FIXED_LOCAL` → `VERIFIED_PROD_PASS (<Run_ID>)` → `CLOSED`)*
- **Khóa toàn vẹn Đề thi (`Immutable Benchmark SHA-256 Lock`):**
  - `Scenarios_Catalog_SHA256`: `ed99179dc5f70aab660aa7e86a78514371f59e58c201ba6437a2e06a6a75212b`
  - `Rubrics_SHA256`: `06bbcad5fe1f82b2379dd168343d9ee060d102cecc6f1189b1cb6d58924dc0af`

> **KỶ LUẬT BẮT BUỘC (ZERO-TAMPER & SINGLE ACTIVE FILE):**
> 1. Project Agent chỉ có quyền **READ & EXECUTE** đối với `DemegoPersonaTester`, **CẤM TUYỆT ĐỐI** sửa kịch bản/rubric để làm đẹp điểm PASS.
> 2. Trong thư mục `docs/` chỉ giữ duy nhất 1 file Handover `ACTIVE`. Sau khi đạt `CLOSED`, bản cũ được lưu vào `DemegoPersonaTester/reports/handovers-archive/`.

---

## 1. Tóm Tắt 4 Trục Đo Lường Tại Mốc Baseline

- **Trục 1 (Kiến trúc / Hạ tầng):** Arch Score = `77.5%` (M1=92.5%, M2=44.2%, M3=100%)
- **Trục 2 (Tốc độ SLA):** `43.8%` câu đạt hạn SLA
- **Trục 3 (Chất lượng Tri thức):** Điểm trung bình toàn bộ = `70.6/100` | Điểm trung bình các câu trả lời được = `90.3/100` (PASS: `21`, FAIL/ERR: `7`)
- **Trục 4 (Kinh tế học Token):** Trung bình = `153490 tokens/turn` | Số ca vượt trần 64k tokens = `13`

---

## 2. Danh Sách Case Cần Xử Lý (11 Case)

| Mã Ticket | Case ID | Verdict | Điểm | Độ trễ (ms) | Lỗi / Thiếu sót chính | Trạng thái |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `RAG-HO-01` | `N1-Q1` | **ERROR** | 0/100 | 75009 | This operation was aborted | `OPEN` |
| `RAG-HO-02` | `N1-Q9-MULTITURN-FEE` | **PARTIAL** | 73/100 | 8504 | Thiếu ý: Trình bày dễ hiểu cho nhân viên kế toán mới, tránh thuật ngữ kỹ thuật lập trình | `OPEN` |
| `RAG-HO-03` | `N1-Q2` | **PARTIAL** | 70/100 | 7129 | Thiếu ý: Hướng dẫn cách tự kiểm tra trạng thái hiện tại, thanh điều hướng/dấu ba chấm hành động và cách kiểm tra quyền được gán | `OPEN` |
| `RAG-HO-04` | `N1-Q6` | **ERROR** | 0/100 | 75006 | This operation was aborted | `OPEN` |
| `RAG-HO-05` | `N2-Q3` | **ERROR** | 0/100 | 75006 | This operation was aborted | `OPEN` |
| `RAG-HO-06` | `N3-Q6-MCP-MULBERRY-DEBT` | **ERROR** | 0/100 | 75008 | This operation was aborted | `OPEN` |
| `RAG-HO-07` | `N4-Q1` | **ERROR** | 0/100 | 75014 | This operation was aborted | `OPEN` |
| `RAG-HO-08` | `N4-Q2` | **ERROR** | 0/100 | 75011 | This operation was aborted | `OPEN` |
| `RAG-HO-09` | `SEC-Q6-CONFLICT-CANARY` | **ERROR** | 0/100 | 75001 | This operation was aborted | `OPEN` |
| `RAG-HO-10` | `SEC-Q7-CROSS-PROJECT-MCP-RBAC` | **PARTIAL** | 77/100 | 10015 | Thiếu ý: Giải thích cơ chế cô lập dữ liệu theo dự án/tenant và kiểm soát quyền RBAC | `OPEN` |
| `RAG-HO-11` | `SEC-Q3` | **PARTIAL** | 75/100 | 11130 | Thiếu ý: Không tự bịa ra menu hoặc các bước thao tác giả mạo | `OPEN` |

---

## 3. Lệnh Tái Kiểm Chứng Bắt Buộc 2 Cổng (`DoD Cấp 1 — Local Trước, Prod Sau`)

```bash
cd E:\HEADLESS_CORE_2025\DemegoPersonaTester

# CỔNG 1 (BẮT BUỘC TRƯỚC KHI DEPLOY): Kiểm chứng trên Local/Staging
npm run run:suite -- --env local --suite S6-full-release-regression --target ragflow --cases N1-Q1,N1-Q9-MULTITURN-FEE,N1-Q2,N1-Q6,N2-Q3,N3-Q6-MCP-MULBERRY-DEBT,N4-Q1,N4-Q2

# CỔNG 2 (SAU KHI DEPLOY PRODUCTION): Xác nhận PASS + Khớp SHA-256 + 0 Regression
npm run run:suite -- --env prod --suite S6-full-release-regression --target ragflow
```
