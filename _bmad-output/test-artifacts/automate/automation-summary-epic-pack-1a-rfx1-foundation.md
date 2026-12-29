---
workflowStatus: completed
lastSaved: '2026-12-29'
epic: epic-pack-1a-rfx1-foundation
runScope: 'epic'
runKey: 'epic-pack-1a-rfx1-foundation'
testMode: 'expand'
test_mode: 'expand'
testEntry: 'bmad-tea-automate'
test_operation: 'create'
auto_validate: true
auto_heal_failures: true
max_healing_iterations: 3
use_mcp_healing: true
healing_rounds_used: 2
stepsCompleted:
  - 'step-01-preflight-and-context'
  - 'step-02-identify-targets'
  - 'step-03-generate-tests'
  - 'step-03c-aggregate'
  - 'step-04-validate-and-summarize'
lastStep: 'step-04-validate-and-summarize'
inputDocuments:
  - 'AGENTS.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-ext-schema-version-and-sync-map.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-custom-routes-thin-seam.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-web-ext-alias-and-dead-code-check.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-live-docker-m1-and-return-evidence.md'
  - '.agents/skills/bmod-tea/knowledge/test-levels-framework.md'
  - '.agents/skills/bmod-tea/knowledge/test-priorities-matrix.md'
  - '.agents/skills/bmod-tea/knowledge/data-factories.md'
  - '.agents/skills/bmod-tea/knowledge/selective-testing.md'
  - '.agents/skills/bmod-tea/knowledge/ci-burn-in.md'
  - '.agents/skills/bmod-tea/knowledge/test-quality.md'
  - '.agents/skills/bmod-tea/knowledge/test-healing-patterns.md'
  - '.agents/skills/bmod-tea/knowledge/selector-resilience.md'
  - '.agents/skills/bmod-tea/knowledge/timing-debugging.md'
---

# Báo Cáo Mở Rộng Kiểm Thử Tự Động (`bmad-tea-automate` · Expand) & Xác Nhận Độc Lập Cổng Sống Docker/Runtime — `epic-pack-1a-rfx1-foundation`

- **Phạm vi (`runScope` / `runKey`):** `epic` / `epic-pack-1a-rfx1-foundation` (`PACK-1A` · Mốc `M1`)
- **Chế độ thực thi:** BMad-Integrated · **Create — Expand mode** (yêu cầu tường minh từ điều phối, không mặc định: `test_mode = expand`, `test_mode_defaulted = false`)
- **Ngăn xếp phát hiện (`detected_stack`):** `fullstack` (Go backend `go.mod` + `./build.sh --test` qua Docker BuildKit CGO; React/TypeScript/Vite frontend `web/package.json` + Jest/oxfmt/oxlint)
- **Chế độ điều phối worker (`resolvedMode`):** `sequential` (tuân thủ ràng buộc không tạo subagent/worker phụ)
- **Revision nền kiểm toán (`HEAD` trước commit TEA):** `943d6def4b10465ee454caa93fc7c91d1b3d5d15` (`feat/connect-to-atlas`)
- **Kết luận tổng hợp:** **PASS** — `10/10` bài test hành vi xuyên-story mới PASS `100%` (`7` Go tests + `3` Jest tests); **Story 4 Live Gate & Repo Runtime/Docker Gate** xác nhận độc lập **PASS**; `0` lỗi sản phẩm thật (`defect_radar = 0_blocking`).

---

## 1. Phân Tích Độ Phủ Hiện Có & Kẽ Hở Xuyên-Story (Step 1–2)

### 1.1 Đối soát tài liệu & test hiện có
- Không tìm thấy tệp `test-design-epic-pack-1a-rfx1-foundation.md` hay `atdd-checklist-*.md` trong `_bmad-output/test-artifacts/`; ngữ cảnh được nạp trực tiếp từ tệp Epic, 4 tệp Story (`S1..S4`) và `RETURN_EVIDENCE_BUNDLE_PACK1A.md`.
- **S1 (`internal/ext/schema/ensure_test.go`):** Đã phủ tốt tạo bảng/cột/index, idempotency trên SQLite độc lập, sửa `v000002` giả lập, kiểm tra bề rộng utf8mb4 `<= 1660B`, `DryRun` SQLite/MySQL và cancelled context.
  - **Kẽ hở phát hiện:** Chưa có test hành vi tích hợp chạy **chuỗi khởi động thật** của `cmd/ragflow_server.go:337-351` (`migration.NeedsMigration` → `migration.Migrate` thật → `extschema.EnsureCustomSchema` → mô phỏng khởi động lại lần 2); chưa có test bảo toàn cột danh tính `COALESCE` + bản ghi `sync_logs` mồ côi khi sửa `v000002`; chưa kiểm chứng đa `dataset_id` cho cùng `(source_namespace, source_key)` và tính phi-duy-nhất (non-unique) của `idx_ext_doc_sync_doc` & `idx_ext_doc_sync_conn`.
- **S2 (`internal/router/custom_routes_test.go`, `router_test.go`, `agent_routes_test.go`):** Đã phủ 25 tuyến custom, middleware `BetaAuth`/`Auth`/`Toggle*`, nil safety, và negative test `PUT`/`DELETE` `UPSERT_API`.
  - **Kẽ hở phát hiện:** Chưa có kiểm chứng **không trùng lặp `(Method, Path)` trên toàn bộ `engine.Routes()`** sau khi tách seam ra `custom_routes.go` kèm đối chiếu đúng 25 tuyến; chưa có kiểm chứng trực tiếp **tương tác thứ tự static vs param** giữa route custom gắn ở cuối nhóm và route lõi lân cận (`GET /datasets/embd-migration/inspect` vs `GET /datasets/:dataset_id`, `POST /agents/generate-by-ai` vs `GET /agents/:canvas_id`, `GET /models/failover` vs `POST /models/groups`); chưa xác nhận phản hồi JSON `404` chuẩn từ `HandleNoRoute` cho sai HTTP method trên route custom và cả 3 động từ `GET`/`PUT`/`DELETE` của `PACK-1B`; chưa kiểm tra `OPTIONS` CORS preflight trên cả nhóm beta-auth và v1 custom.
- **S3 (`web/src/ext/__tests__/ext-alias.test.ts`):** Đã phủ import `@/ext`, `@/ext/index` và `@/ee/utils/api-private`.
  - **Kẽ hở phát hiện:** Chưa kiểm chứng 3 tầng alias (`@/ee`, `@/ext`, `@`) chạy song song không che khuất nhau (kèm gọi hàm thực thi `@/ee/utils/response-private` & `@/conf.json`); chưa kiểm chứng thứ tự ưu tiên cấu hình thực tế trên 4 toolchain có thể nạp lập trình (`jest.config.ts`, `tsconfig.json`, `tailwind.config.js`, và chạy thực hàm `webpackFinal` của `.storybook/main.ts`); chưa có test xác nhận vắng mặt `mobile-bottom-nav.tsx` (`REQ-06`).

### 1.2 Kế hoạch mở rộng theo tầng & mức ưu tiên

| ID Kịch bản | Tệp test mới | Tầng kiểm thử | Ưu tiên | Yêu cầu / Bất biến phủ | Trạng thái |
| --- | --- | --- | --- | --- | --- |
| `PACK1A.S1-INT-001` | `internal/ext/schema/startup_boundary_test.go` (`TestStartupMigrationThenEnsureCustomSchemaBoundary`) | Integration (Go + SQLite thật) | **P0** | `REQ-01`, `REQ-02`, `INV-1`, `INV-3` | **PASS** |
| `PACK1A.S1-INT-002` | `internal/ext/schema/startup_boundary_test.go` (`TestEnsureCustomSchemaRepairPreservesCapturedIdentityAndHandlesOrphans`) | Integration (Go + SQLite thật) | **P1** | `REQ-01`, `INV-1`, `INV-3` | **PASS** |
| `PACK1A.S1-INT-003` | `internal/ext/schema/startup_boundary_test.go` (`TestExternalDocumentSyncMapMultiDatasetAndNonUniqueLookupIndexes`) | Integration (Go + SQLite thật) | **P1** | `REQ-02`, `INV-3` | **PASS** |
| `PACK1A.S2-API-001` | `internal/router/custom_routes_boundary_test.go` (`TestRouterSetupHasNoDuplicateMethodPathRoutesAndRegistersAll25CustomRoutes`) | API / Router (Gin thật) | **P0** | `REQ-03`, `REQ-04`, `INV-4` | **PASS** |
| `PACK1A.S2-API-002` | `internal/router/custom_routes_boundary_test.go` (`TestCustomRoutesStaticVsParamSiblingPrecedence`) | API / Router (Gin thật) | **P0** | `REQ-03`, `REQ-04`, `INV-4` | **PASS** |
| `PACK1A.S2-API-003` | `internal/router/custom_routes_boundary_test.go` (`TestCustomRoutesWrongMethodsAndPack1BReturnJSON404`) | API / Negative (Gin thật) | **P1** | `REQ-03`, `INV-2` | **PASS** |
| `PACK1A.S2-API-004` | `internal/router/custom_routes_boundary_test.go` (`TestCustomRoutesCORSAndAuthHeadersStayIntact`) | API / Middleware (Gin thật) | **P1** | `REQ-03`, `INV-4` | **PASS** |
| `PACK1A.S3-UNIT-001` | `web/src/ext/__tests__/ext-seam-boundary.test.ts` (`resolves @/ee, @/ext, and @ aliases side-by-side without shadowing`) | Unit / Module Resolution (Jest) | **P0** | `REQ-05`, `REQ-06`, `INV-4` | **PASS** |
| `PACK1A.S3-UNIT-002` | `web/src/ext/__tests__/ext-seam-boundary.test.ts` (`orders @/ee -> @/ext -> @ across Jest, TypeScript, Tailwind, and Storybook configs`) | Integration / Toolchain Config (Jest) | **P0** | `REQ-05`, `INV-4` | **PASS** |
| `PACK1A.S3-UNIT-003` | `web/src/ext/__tests__/ext-seam-boundary.test.ts` (`confirms retired mobile-bottom-nav.tsx remains absent (REQ-06)`) | Unit / Boundary (Jest) | **P1** | `REQ-06`, `INV-4` | **PASS** |

- **Tổng số test mới:** `10` bài test (`5` P0, `5` P1; `0` P2/P3) trong `3` tệp test mới, giữ nguyên `100%` toàn bộ tệp test cũ và mã nguồn sản phẩm.
- **Playwright Utils deviations:** None (phạm vi `PACK-1A` là backend/config seam thuần không đổi UI trình duyệt; không sinh test Playwright).
- **Pact.js Utils deviations:** N/A (không phát sinh artifact hợp đồng Pact trong phạm vi `PACK-1A`).

---

## 2. Kết Quả Chạy & Tự Chữa Lành (Run-and-Heal Report)

### 2.1 Cấu hình & ngân sách chữa lành
- `test_mode = expand`, `test_operation = create`
- `auto_validate = true`, `auto_heal_failures = true`, `max_healing_iterations = 3`, `use_mcp_healing = true`
- `healing_rounds_used = 2` (nằm trong giới hạn tối đa `3`; công cụ chẩn đoán thực tế sử dụng: runner logs + mã nguồn `internal/router/router.go`, `internal/router/agent_routes.go`).
- Xác nhận toàn bộ tiêu chí nghiệm thu, toán tử assertion kỳ vọng và mã nguồn sản phẩm được giữ nguyên 100% (không thêm `skip`, không nới lỏng matcher, không sửa production code).

### 2.2 Nhật ký các vòng thực thi & chữa lành

1. **Frontend (`web/src/ext/__tests__/ext-seam-boundary.test.ts`) — PASS ngay lượt đầu:**
   - Lệnh:
     ```powershell
     npx oxfmt --check src/ext
     npx oxlint src/ext
     npx jest src/ext/__tests__/ext-alias.test.ts src/ext/__tests__/ext-seam-boundary.test.ts --verbose
     npx tsc --noEmit # lọc phạm vi src/ext/
     ```
   - Kết quả: `OXFMT_EXIT=0` (`3/3` files), `OXLINT_EXIT=0` (`0 warnings, 0 errors`), `JEST_EXIT=0` (`2/2` suites, `5/5` tests PASS — gồm `3/3` test mới), `TSC_EXT_ERRORS=0`.

2. **Backend Go CGO (Docker BuildKit `ragflow-go-builder:wave6` + `.bmad-loop/cache/Dockerfile.tea-test`):**
   - Lệnh:
     ```powershell
     $env:DOCKER_BUILDKIT='1'
     docker buildx build --progress=plain --build-arg CACHE_BUST=<ts> -f "D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.tea-test" "D:\PROJECTS\RagFlowMaster"
     ```
   - **Lượt đầu (Initial):** FAIL tại cổng `gofmt -l` (`internal/router/custom_routes_boundary_test.go:94-100`).
     - *Phân loại:* `Syntax/import/setup` (dư 1 khoảng trắng căn lề cột kiểu trong struct literal `cases`).
     - *Chữa lành Vòng 1:* Chỉnh căn lề chuẩn `gofmt` tại `internal/router/custom_routes_boundary_test.go:94-100`.
   - **Sau Vòng 1:** `gofmt -l` PASS; `ragflow/internal/ext/schema` PASS (`1.373s`); `ragflow/internal/migration` PASS (`2.891s`); `ragflow/internal/router` FAIL 2 subtest trong `TestCustomRoutesWrongMethodsAndPack1BReturnJSON404` (`GET /api/v1/files/download` và `GET /api/v1/agents/generate-by-ai` trả `401` thay vì `404`).
     - *Phân loại:* `Data` / `Network` (test input chọn nhầm HTTP method `GET` trên đường dẫn bị bắt bởi route tham số lõi hợp lệ `GET /api/v1/files/:id` tại `internal/router/router.go:437` và `GET /api/v1/agents/:canvas_id` tại `internal/router/agent_routes.go:49`; đây không phải lỗi sản phẩm).
     - *Chữa lành Vòng 2:* Đổi input mẫu sai-method tại `internal/router/custom_routes_boundary_test.go:177-186` sang `PUT /api/v1/files/download`, `PATCH /api/v1/agents/generate-by-ai`, `DELETE /api/v1/models/failover` (giữ nguyên hoàn toàn assertion HTTP `404` + JSON `code == 404`).
   - **Kết quả cuối cùng (Final Execution — `passed`):** Exit code `0`, `0` skipped, `0` failed:
     - `gofmt -l`: `0` tệp sai định dạng.
     - `ok ragflow/internal/ext/schema 1.441s`
     - `ok ragflow/internal/migration 3.066s`
     - `ok ragflow/internal/router 0.052s`
     - `ok ragflow/internal/deepdoc/native 0.005s`
     - `ok ragflow/internal/deepdoc/native/croptest 0.005s`

---

## 3. Xác Nhận Độc Lập Story 4 Live Gate & Repo Runtime/Docker Gate

Bản triển khai sống trên Docker Desktop `:3060` (`dungnt118/freepbx:ragflow` = `sha256:84f8dc15d0a3cda717af13f3523afa63285e1a88bb1df2fc9a3aa22c24746bf2`) được kiểm tra trực tiếp không cần rebuild (do không thay đổi mã nguồn sản phẩm):

| Hạng mục kiểm chứng sống | Kết quả | Bằng chứng đo thực tế |
| --- | --- | --- |
| Backup MySQL trước deploy (`INV-5`) | **PASS** | `.bmad-loop/cache/backup_pre_pack1a.sql` tồn tại, kích thước `989,690` bytes, chứa `-- Dump completed` |
| Trạng thái Docker & khớp Image SHA | **PASS** | `ragflow-server` trạng thái `Up` (`running`), chạy đúng `sha256:84f8dc15d0a3cda717af13f3523afa63285e1a88bb1df2fc9a3aa22c24746bf2` (`dungnt118/freepbx:ragflow`), 5 dịch vụ phụ trợ (`mysql`, `es01`, `kvrocks`, `minio`, `nats`) đều `healthy` |
| `docker logs --tail 40 ragflow-server` | **PASS** | `0` lỗi migration/startup/panic; chỉ có log tiền nhiệm từ tài khoản `wecom` `338289ecc69a4ea7b52e92cfd5ac2058` thiếu trường `secret` ngoài phạm vi `PACK-1A` |
| HTTP `:3060` Health & Custom Route Smoke | **PASS** | `GET /` → `200` (`4,290B`); `GET /api/v1/system/ping` → `200 pong` (`X-Api-Source: go`); 6/6 route custom (`token-usage/dashboard`, `models/failover`, `cache/t0/stats`, `feedback/sessions`, `agents/generate-by-ai` → `401`; `PUT /chatbots/.../feedback` → `200 code=102`) trả non-404 từ Go; `PUT`/`DELETE` `UPSERT_API` (`/api/v1/datasets/smoke-ds/documents/external/smoke-key`) trả đúng `404` (`INV-2`) |
| Live MySQL `:3066` Schema (`MYSQL_PWD=<REDACTED>`) | **PASS** | `custom_schema_version` đủ 3 dòng `rfx02_001..003`; `external_document_sync_map` đủ 10 cột + 3 index (`idx_ext_doc_sync_key` `Non_unique=0` trên 3 cột, `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`); `llm_usage_log.failover_from_model_id` (`varchar(64) NO`) còn nguyên; `database_version` giữ đủ `0, 1, 2 ("Preserve sync task identity in logs")` |
| `audit_upstream_delta.ps1 -SkipFetch` (`INV-1`) | **PASS** | `EXIT=0`, `RFX-02 custom slot violations : 0`, `[OK] Zero migration ID collisions.` trên `feat/connect-to-atlas @ 943d6def4` |
| Audit `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (`REQ-08`) | **PASS** | Đủ cả 4 mục kiểm chứng nguyên văn + Mục 5 bằng chứng sống Docker/MySQL + Mục 6 minh bạch baseline `web/`; quét tự động đối chiếu toàn bộ khóa `PASSWORD/SECRET/TOKEN/KEY` từ `portainer.env` cho kết quả `SECRET_LEAKS=0` |

---

## 4. Rủi Ro / Giả Định & Bước Tiếp Theo Khuyến Nghị

- **Giả định & phạm vi:** `PACK-1A` là gói dọn móng backend/config seam thuần (`0` thay đổi giao diện người dùng), nên không yêu cầu kiểm thử giao diện trình duyệt hay chụp ảnh màn hình UI.
- **Defect Radar:** `0` lỗi chặn (`0_blocking`). Toàn bộ cảnh báo tiền nhiệm ngoài phạm vi (`wecom` secret trong DB live, 68 lỗi `tsc` và 23/312 Jest suites tiền nhiệm ở `web/`) đã được tách bạch minh bạch và không phát sinh hồi quy từ `PACK-1A`.
- **Khuyến nghị tiếp theo:** Chuyển sang `@integrator` để chốt trạng thái ticket `4` và thực thi bước đóng gói/tổng kết `bmad-retrospective -H` cho `epic-pack-1a-rfx1-foundation`, mở cổng Mốc `M1` sang `PACK-1B`.
