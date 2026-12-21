# Kiến trúc Chuẩn hóa Custom Extension (RFX-1) & Quy trình Đồng bộ Upstream Lâu dài

- **Căn cứ thực chứng (BMad Deep Recon):** [research-extension-seams-and-upstream-overlap.md](file:///d:/PROJECTS/RagFlowMaster/_bmad-output/research-extension-seams-and-upstream-overlap/research-extension-seams-and-upstream-overlap.md) (mốc `e889e4794` đối chiếu `v1.1.0` `43ee1ef65` và `upstream/main` `90e964ccd`, 195 dẫn chứng neo `file:line`, 13 nhận định chịu tải được kiểm chứng độc lập).
- **Sơ đồ giải thuật (`tldraw office`):** [ragflow-upstream-sync-governance-workflow.tldraw](file:///d:/PROJECTS/RagFlowMaster/docs/architecture/ragflow-upstream-sync-governance-workflow.tldraw)
- **Agent Skill vận hành tự động:** [SKILL.md](file:///d:/PROJECTS/RagFlowMaster/.agents/skills/ragflow_merge_upstream/SKILL.md)

---

## 1. Giải đáp Câu hỏi 1: Có cần hệ thống hóa mã Custom theo chuẩn Plugin hay không?

### Kết luận dứt khoát
**CÓ — nhưng KHÔNG dùng runtime dynamic plugin (`plugin.so` / WASM), mà phải hệ thống hóa theo chuẩn `RFX-1` ("Thin-Seam Extension Architecture") mô phỏng trực tiếp chính cơ chế tách bản Enterprise mà RAGFlow đang vận hành.**

### Bằng chứng từ Deep Recon (tại sao hiện tại dễ xung đột)
- Giữa `v1.1.0` (`43ee1ef65`) và `e889e4794`, nhánh custom thay đổi **`442` tệp** (`106` thêm mới `A`, **`336` sửa chen `M` = 76% xâm lấn lõi**).
- Chỉ trong **14 ngày** (`07/12 → 21/12/2026`), `upstream/main` có `+335` commit tạo ra **`288` đường dẫn giao nhau** và **`101` xung đột `git merge-tree`**, tập trung vào **12 tệp xương sống** (`router.go`, `agent_routes.go`, `chat_pipeline.go`, `chat_session.go`, `agent.go`, `bot.go`, `mcp_client.go`, `parser.go`, `scheduler.go`, `routes.tsx`, `api.ts`, `navigation.ts`).
- Nguy hiểm nhất là **5 lỗi biên dịch / runtime ngầm** không thể thấy nếu chỉ nhìn sơ bộ:
  1. **`init()` Panic + Bỏ sót Migration ngầm (`internal/migration/`):** `v000002_add_llm_usage_failover_column.go` (nhánh ta) trùng ID `000002` với `v000002_sync_log_identity.go` (upstream) → `runner.go` gọi `panic("duplicate database migration version 000002")` lúc khởi động; và DB đã chạy lên version `2` sẽ âm thầm bỏ qua `v000002_sync_log_identity` vì `migrate()` chỉ so `step.id <= latest`.
  2. **`chat_pipeline.go`:** Kiểu `TurnUsage.CachedInputTokens` đổi từ `int` sang `*int`; helper `rebindToolcallSession` đổi tên thành `bindToolSession(model, kwargs) error`.
  3. **`chat_session.go`:** `buildSessionPayload` thêm `ctx context.Context` ở tham số đầu (từ 4 → 5 tham số gồm variadic `options`).
  4. **`mcp_client.go`:** `requestSSE` bị thay bằng hàm generic `withSSESession[T any]`.
  5. **`web/src/routes.tsx`:** `enum Routes` bị tách sang `web/src/routes-base.tsx`.

### Vì sao KHÔNG dùng runtime `plugin.so` / WASM?
- RAGFlow biên dịch CGO nặng với static native libs (`office_oxide`, `pdfium`, `pdf_oxide`, `onnxruntime`, C++ tokenizer) trên Linux/Windows; Go `plugin` không hỗ trợ Windows và gãy khi lệch phiên bản dependency (`gorm v1.25.7 → v1.31.2`).
- Trong khi đó, RAGFlow đã chứng minh mô hình **Compile-time Thin-Seam + Extension Directory** chạy bền vững cho Enterprise fork của chính họ (`build.sh` forward `RAGFLOW_GO_TAGS`, `//go:build !ee` + `stub.go`, `web/vite.config.ts` & `tsconfig.json` & `jest.config.ts` alias `@/ee` → `src/ee-stub`).

---

## 2. Bộ 6 Quy tắc Chuẩn `RFX-1` (Thin-Seam Extension Standard)

| Quy tắc | Phạm vi | Chuẩn tắc bắt buộc | Mức giảm xung đột dự kiến |
|---|---|---|---|
| **RFX-01: Go Extension Package & 1-Line Seam** | `internal/` | Toàn bộ logic custom đặt trong `internal/ext/<domain>/` hoặc tệp hậu tố `*_custom.go` riêng biệt. Tệp lõi upstream (`router.go`, `agent_routes.go`, `builtin.go`, `registry.go`) chỉ chứa **tối đa 1–3 dòng hook gọn** (`RegisterCustomRoutes(...)`, `registerCustomTools(...)`, `registerCustomConnectors(...)`). | Giảm xung đột `router.go` / `agent_routes.go` / `registry.go` ~85%. |
| **RFX-02: Cấm chiếm slot `internal/migration/v000xxx_*.go`** | Schema DB | **TUYỆT ĐỐI KHÔNG** tạo file `v000xxx_*.go` trong `internal/migration/`. Mọi bảng/cột custom (ví dụ `llm_usage_log`, `failover_from_model_id`) chạy qua bộ đảm bảo schema idempotent riêng (`internal/ext/schema/ensure.go` với bảng theo dõi `custom_schema_version` hoặc `Migrator().HasColumn()` gọi sau `migration.Migrate` trong `internal/dao/database.go`). | **Triệt tiêu 100%** lỗi `init()` panic & version-skip migration. |
| **RFX-03: Frontend `@/ext/*` Alias & Spread Seam** | `web/src/` | Đăng ký alias `'@/ext': './src/ext'` đặt trước `'@'` trong `vite.config.ts`, `tsconfig.json`, `jest.config.ts`, `tailwind.config.js` (giống hệt `@/ee`). Mọi màn hình, service, route, nav, bản dịch custom đặt trong `web/src/ext/`. Các tệp lõi (`routes-base.tsx`/`routes.tsx`, `api.ts`, `navigation.ts`, `locales/vi.ts`) chỉ giữ **1 dòng spread** (`...extRoutes`, `...extApiEndpoints`, `...extIntegrationChildren`, `...extViLocale`). | Giảm xung đột Frontend từ ~40 tệp xuống còn ~5 điểm chạm nhỏ. |
| **RFX-04: Decorator / Adapter bọc điểm giao cắt sâu** | `chat_pipeline.go`, `chat_session.go`, `mcp_client.go`, `parser.go`, `scheduler.go` | Không chèn khối `> 15` dòng vào giữa hàm dài của upstream. Tách logic thành decorator/wrapper trong tệp `*_custom.go` (ví dụ `wrapChatPipelineT0AndFailover`, `applyMCPCustomSecurity`, `runPostParseScanOCRFallback` chạy **trước** `cachePDFFigures`, `wrapCompilationPauser`) để khi upstream đổi chữ ký hàm lõi chỉ cần sửa 1 adapter duy nhất. | Giảm 70% rủi ro lỗi biên dịch ngầm khi upstream refactor chữ ký. |
| **RFX-05: Tương thích Guardrail Upstream** | Toàn repo | Mọi tệp mới `*_custom.go`, `internal/ext/**`, `web/src/ext/**` bắt buộc có sẵn **header bản quyền Apache-2.0 chuẩn** (tránh đụng độ lefthook `#23817`, `#23846`, `#23850`, `#23851`) và không để comment tham chiếu Python cũ/plan (`#23815`, `#23816`, `#23821`). | Loại bỏ 100% nhiễu conflict dòng 1 và lỗi CI buildguard. |
| **RFX-06: Kiểm tra Biên giới Extension tự động** | CI / Skill | Trước mỗi đợt phát triển mới hoặc merge upstream, chạy `scripts/audit_upstream_delta.ps1` (thuộc skill `ragflow_merge_upstream`) để đo: (a) số tệp lõi có sửa chen `> 15` dòng, (b) phát hiện sớm file lọt vào `internal/migration/v000*.go`, (c) tỷ lệ `A / (A + M)`. Mục tiêu dài hạn: đưa tỷ lệ file xâm lấn lõi từ **76% xuống < 20%**. | Giữ kỷ luật kiến trúc bền vững theo thời gian. |

### Lộ trình tách dần (Incremental Refactor — không làm gián đoạn sản phẩm)
- **Giai đoạn P0 (Bắt buộc trước bất kỳ lần merge nào tiếp theo):**
  1. Di dời `internal/migration/v000002_add_llm_usage_failover_column.go` sang `internal/ext/schema/ensure.go` (chạy idempotent sau `Migrate()`).
  2. Xóa dead code (`web/src/layouts/components/mobile-bottom-nav.tsx`) và đoạn spacer-row trùng lặp trong `table.go` khi cập nhật `#23352`.
- **Giai đoạn P1 (Cắt ~65% xung đột lặp lại):**
  1. Gom toàn bộ route custom từ `router.go` & `agent_routes.go` sang `internal/router/custom_routes.go` (chỉ giữ 2 dòng gọi tại tệp gốc).
  2. Thiết lập alias `@/ext` và gom `TokenUsage`/`ChatLogPage` routes, `apiEndpoints` custom, `navigation.ts` custom và khối dịch custom `vi.ts` sang `web/src/ext/`.
- **Giai đoạn P2 (Cắt xung đột logic sâu trước khi lên `v1.2.0`):**
  - Tách decorator `*_custom.go` cho `chat_pipeline.go`, `mcp_client.go`, `parser.go`, `scheduler.go`, `chat_session.go`, `agent.go`.

---

## 3. Giải đáp Câu hỏi 2: Ma trận Hội tụ Ưu tiên Upstream (Upstream-First Supersession Matrix)

Nguyên tắc tối thượng: **Khi upstream đã vá cùng lỗi hoặc phát triển giải pháp rộng hơn (superset), PHẢI ưu tiên loại bỏ đoạn vá custom và nhận mã nguồn upstream** — vừa cắt nợ kỹ thuật, vừa giảm vĩnh viễn diện tích xung đột cho các phiên bản sau.

| # | Cụm Custom / Bản vá trên nhánh hiện tại | Đối ứng trên `upstream/main` (`90e964ccd`) | Phán quyết | Hành động cụ thể |
|---|---|---|---|---|
| 1 | **Offline `embd_id` → UUID DB Normalization** (`316ae3e1f` `embd_migration.go`) | `#23700` (`v000015`), `#23778` (`v000016`), `#23801` (`v000017`), `#23739`, `#23852` (tự chuẩn hóa trên 5 bảng + 9 cột JSON lúc khởi động) | **`DROP_ADOPT_UPSTREAM` (DB rewrite) + `SHRINK_TO_SEAM` (inspect/probe)** | Khi lên `v1.2.0`, bỏ toàn bộ nhánh tự ghi đè DB legacy để dùng bộ migration chính thức `v000015–v000017` của upstream; chỉ giữ API/UI đọc-only `InspectLegacyEmbdIDs` + `detectIndexedVectorDimension` nếu còn cần kiểm tra an toàn vector dimension. |
| 2 | **TableChunker vertical-merge spacer-row skip** (`3da584236` `table.go:207-234`) | `#23352` (`cf5a7c0ea`, gồm cả BIFF8 XLS merged cells) + `#23404` (`843355aac`, chained rowspans) | **`DROP_ADOPT_UPSTREAM`** | Xóa đoạn vá tự viết ở `table.go` (bounds check dư vì `ResolveRows` đảm bảo `len(rows)==len(Grid)`); nhận trọn bộ upstream `#23352` + `#23404`. |
| 3 | **Chat Session Sidebar Batch Delete** (`152ca53fa` `sessions.tsx`) | Đã có sẵn `batchDeleteSessions` trong `v1.1.0` (`sidebar/index.tsx:339`) | **`DROP_ADOPT_UPSTREAM`** | Không tái tạo file riêng; chỉ giữ props drawer mobile nhẹ. |
| 4 | **Orphaned `MobileBottomNav`** (`web/src/layouts/components/mobile-bottom-nav.tsx`) | 0 consumer trong `web/src/` | **`DROP_DEAD_CODE`** | Xóa khỏi nhánh để sạch diff. |
| 5 | **6 PR đã cherry-pick (`#23169`, `#21701`, `#23385`, `#23344`, `#23376`, `#23397`)** | Đã có nguyên gốc trên upstream + các PR nối tiếp (`#23352`, `#23404`, `#23278`, `#23369`, `#23448`, `#23512`) | **`ALREADY_CHERRY_PICKED` → Lấy bản upstream** | Khi merge chọn bản upstream mới nhất; chỉ giữ lại 3 phần delta thực sự ngoài PR gốc: (a) `EnforcedDocScope` elision guard (`search.go:313-328`), (b) UI `RebuildDatasetIndexCard`, (c) `followPageLinks`/`maxPageDepth` trong `sitemap.go`. |
| 6 | **Lỗ hổng ACL, Decision-model `user_id` & PDF Panic** *(chưa vá ở nhánh ta)* | `#23278`, `#23369`, `#23448`, `#23512` (ACL superset), `#23378`+`#23513` (decision `user_id`), `#23795` (chặn panic PDF hỏng) | **`ADOPT_UPSTREAM_SUPERSET`** | Ưu tiên lấy ngay từ upstream (P0/P1) để đóng các lỗ hổng thực tế. |
| 7 | **Tenant `userId` payload shim** (`tenant.go:545-555`) | Upstream dùng chuẩn `user_id` | **`SHRINK_OR_DROP`** | Rà FE `user-service.ts`; khi 100% gửi `user_id` thì xóa shim tương thích ngược. |
| 8 | **OSS Model Failover & Rerank-to-RRF Degrade** (`316ae3e1f`, `a5f773f63`) | `#23358`, `#23473`, `#23596`, `#23707`, `#23827` (**chỉ chạy EE `gp-`**, stub no-op ở OSS) | **`ISOLATE_AS_EXTENSION`** | **Giữ nguyên 100%** — không bị upstream thay thế; bọc bằng adapter tương thích `bindToolSession` & `RetrievalFailoverTargets`. |
| 9 | **Dynamic Outbound MCP Auth + TLS/SSRF + Strict Widget Origin Guard** | `#23684`, `#23785` (khác hoàn toàn bài toán) | **`ISOLATE_AS_EXTENSION`** | Giữ nguyên; tách `auth_policy`/`auth_context` sạch và bọc transport tương thích `withSSESession[T any]`. |
| 10 | **FinOps Token Cost/Forecasting & Ingestion Attribution** | 0 tương đương OSS | **`ISOLATE_AS_EXTENSION`** | Giữ nguyên; tách schema sang `internal/ext/schema/ensure.go` và UI sang `web/src/ext/finops/`. |
| 11 | **Session Feedback Audit & Auto-Trigger** | `#23600` (Chat Turn Queue — khác bài toán) | **`ISOLATE_AS_EXTENSION`** | Giữ nguyên; cập nhật gọi `buildSessionPayload(ctx, ...)` và tách route/view sang seam `ext`. |
| 12 | **Scan PDF Empty-Page Auto-OCR Fallback, `sop_qltn`, Compile Pause/Resume, T0 Cache, 64K Budget, Live Rollback** | 0 tương đương OSS | **`ISOLATE_AS_EXTENSION`** | Giữ nguyên; đảm bảo thứ tự trong `parser.go`: `maybeFallbackEmptyScanPDF` chạy **trước** `cachePDFFigures` (vì `cachePDFFigures` chỉ chạy khi `len(dispatched.JSON) > 0`). |
| 13 | **AI Agent Generator, WebCrawler, Bulk ZIP, Telegram/Discord UX, `vi.ts`, Local AI Hub `GATE-09`** | 0 tương đương OSS | **`ISOLATE_AS_EXTENSION`** | Giữ nguyên; `Local AI Hub` (`6 A / 0 M`) đã là mẫu chuẩn RFX-1. |

---

## 4. Quy trình Vận hành Lâu dài (6 Pha Khép kín)

```text
[Pha 1: Sync & Telemetry]
  git fetch upstream --no-tags + lọc release tag mới + tách Period delta
        ↓
[Pha 2: Automated Audit & Conflict MRI (scripts/audit_upstream_delta.ps1)]
  1) Kiểm tra đụng độ slot DB migration (v000xxx) & GORM / Docker / Native Deps
  2) Tách 100% nhiễu Apache-2.0 header & comment buildguard khỏi xung đột logic thật
  3) Chấm điểm Extension Isolation Health (tỷ lệ A vs M, danh sách tệp lõi sửa >15 dòng)
        ↓
[Pha 3: Upstream-First Supersession Triage]
  Đánh giá từng cụm custom theo 4 nhãn:
  - DROP_ADOPT_UPSTREAM (upstream đã vá / superset -> ưu tiên gỡ custom!)
  - ALREADY_CHERRY_PICKED (nhận bản upstream + giữ delta tối thiểu)
  - SHRINK_TO_SEAM (thu gọn custom thành adapter mỏng)
  - ISOLATE_AS_EXTENSION (giữ tính năng độc quyền, refactor ra internal/ext & web/src/ext)
        ↓
[Pha 4: Chiến lược Ra Quyết định Nhánh (Decision Gate)]
  - Upstream đã cắt Release Tag ổn định (vd v1.2.0) + độ biến động thấp?
      ──► CÓ: Đề xuất tạo nhánh `merge/upstream-<ver>-custom` (Full Merge + Retirement Commit)
      ──► CHƯA (main đang churn/revert):
            • Có bản vá P0/P1 bảo mật/crash/accuracy sạch? ──► Tạo nhánh `patch/upstream-wave-<n>` (Selective Cherry-pick)
            • Không có P0/P1 khẩn? ──► `DEFER` + ưu tiên xử lý nợ P0/P1 tách Extension Seam
        ↓
[Pha 5: Thực thi Cô lập & Tích hợp Sạch (Trên nhánh mới, KHÔNG đụng main/prod)]
  1) Tạo Retirement Commit gỡ mã custom đã superseded & tách migration slot trước khi merge
  2) Thực hiện merge/cherry-pick + giải quyết xung đột ưu tiên giữ cấu trúc lõi upstream
  3) Bảo vệ chữ ký mới của upstream (TurnUsage, bindToolSession, withSSESession, routes-base)
        ↓
[Pha 6: Kiểm chứng Đóng vòng (Mandatory Verification Gate)]
  1) Go Unit/Package tests (`bash build.sh --test ./...`) + Kiểm tra `migration` & `--help`
  2) Frontend (`npm run lint`, `npm run type-check`, `npm run test`, `npm run build`)
  3) Build & Deploy Local Docker Desktop (`http://localhost:3060`) + Backup DB trước `--migrate`
  4) Chạy `GATE-01..09` (`Local AI Hub :18000` + E2E) & Smoke UAT -> Sẵn sàng phát hành
```
