---
runScope: 'epic'
runKey: 'epic-pack-1a-rfx1-foundation'
targetType: 'epic'
targetId: 'epic-pack-1a-rfx1-foundation'
targetLabel: 'PACK-1A RFX-1 Foundation & Live Docker M1'
workflowStatus: 'completed'
stepsCompleted:
  - 'step-01-load-context'
  - 'step-02-discover-tests'
  - 'step-03-map-criteria'
  - 'step-04-analyze-gaps'
  - 'step-05-gate-decision'
lastStep: 'step-05-gate-decision'
lastSaved: '2026-12-29'
workflowType: 'testarch-trace'
collectionStatus: 'COLLECTED'
sourceSha: '63ee350768be206d6e2bad2b9142eab7fa483f78'
coverageBasis: 'acceptance_criteria'
oracleConfidence: 'high'
oracleResolutionMode: 'formal_requirements'
oracleSources:
  - '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-ext-schema-version-and-sync-map.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-custom-routes-thin-seam.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-web-ext-alias-and-dead-code-check.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-live-docker-m1-and-return-evidence.md'
externalPointerStatus: 'not_used'
oracleGranularity: 'criteria'
inputDocuments:
  - 'AGENTS.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/tickets.toml'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-ext-schema-version-and-sync-map.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-custom-routes-thin-seam.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-web-ext-alias-and-dead-code-check.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-live-docker-m1-and-return-evidence.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md'
  - '_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md'
  - '_bmad-output/test-artifacts/nfr/nfr-assessment-epic-pack-1a-rfx1-foundation.md'
  - '.agents/skills/bmod-tea/knowledge/test-priorities-matrix.md'
  - '.agents/skills/bmod-tea/knowledge/risk-governance.md'
  - '.agents/skills/bmod-tea/knowledge/probability-impact.md'
  - '.agents/skills/bmod-tea/knowledge/test-quality.md'
  - '.agents/skills/bmod-tea/knowledge/selective-testing.md'
oracleLedger:
  - { id: 'REQ-01', requirement: 'custom-schema-version-tracking: WHEN EnsureCustomSchema executes from cmd/ragflow_server.go, the server shall idempotently create custom_schema_version while preserving failover_from_model_id and legacy v000002 repair.', priority: 'P0', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:45' }
  - { id: 'REQ-02', requirement: 'external-sync-map-table: WHEN EnsureCustomSchema executes on startup, the server shall idempotently create external_document_sync_map with named uniqueIndex:idx_ext_doc_sync_key and explicit GORM bindings.', priority: 'P0', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:46' }
  - { id: 'REQ-03', requirement: 'custom-routes-single-hook: The router shall register custom beta and v1 routes in internal/router/custom_routes.go via one r.registerCustomRoutes(apiBetaAuth, v1) call in router.go.', priority: 'P0', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:47' }
  - { id: 'REQ-04', requirement: 'custom-agent-routes-hook: The agent router shall register custom agent routes in internal/router/custom_routes.go via one registerCustomAgentRoutes(g, h) call in agent_routes.go.', priority: 'P1', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:48' }
  - { id: 'REQ-05', requirement: 'web-ext-alias-precedence: The Vite, TypeScript, Jest, Tailwind, and Storybook configs shall resolve @/ext before @ while keeping @/ee resolution intact.', priority: 'P1', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:49' }
  - { id: 'REQ-06', requirement: 'web-ext-entry-and-dead-code-check: The frontend shall provide web/src/ext/index.ts with alias tests and confirm zero references to deleted mobile-bottom-nav.tsx.', priority: 'P1', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:50' }
  - { id: 'REQ-07', requirement: 'docker-3060-live-schema-deploy: WHEN PACK-1A builds and deploys to Docker :3060 after MySQL backup, live MySQL :3066 shall contain both new custom tables.', priority: 'P0', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:51' }
  - { id: 'REQ-08', requirement: 'pack1a-return-evidence-bundle: WHEN PACK-1A verification completes, the run shall emit RETURN_EVIDENCE_BUNDLE_PACK1A.md containing verbatim all four mandatory evidence sections plus Docker proof.', priority: 'P1', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:52' }
  - { id: 'INV-1', requirement: 'zero-custom-migration-slot: The repository shall contain zero custom files in internal/migration/v000*.go and preserve upstream v000002_sync_log_identity.go.', priority: 'P0', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:37' }
  - { id: 'INV-2', requirement: 'rfx1-thin-seam-and-go-only: PACK-1A changes shall add zero Python code, carry Apache-2.0 headers, and exclude all PACK-1B feature logic.', priority: 'P0', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:38' }
  - { id: 'INV-3', requirement: 'gorm-explicit-binding: New GORM queries on string IDs shall bind parameters with Where("id = ?", id) and named uniqueIndex: tags.', priority: 'P0', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:39' }
  - { id: 'INV-4', requirement: 'preserve-ee-alias-and-nine-clusters: PACK-1A changes shall preserve @/ee alias resolution and all nine existing custom clusters without regression.', priority: 'P0', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:40' }
  - { id: 'INV-5', requirement: 'mandatory-backup-and-docker-m1: Before deploying PACK-1A to Docker :3060, the run shall back up live MySQL rag_flow and verify startup health.', priority: 'P0', source: '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md:41' }
---

# Ma Trận Truy Vết Yêu Cầu & Quyết Định Cổng Chất Lượng — `PACK-1A RFX-1 Foundation & Live Docker M1`

- **Mục tiêu (`Target`):** `epic-pack-1a-rfx1-foundation` — `PACK-1A RFX-1 Foundation & Live Docker M1`
- **Ngày đánh giá:** `2026-12-29` (`2026-12-29T16:48:19.543Z`)
- **Commit đóng băng (`source_sha`):** `63ee350768be206d6e2bad2b9142eab7fa483f78` (`feat/connect-to-atlas`)
- **Người đánh giá:** `tea-gate-pack1a` (Master Test Architect · Tầng 2 Epic Quality Gate)
- **Coverage Oracle:** `acceptance_criteria` (`formal_requirements`, `oracleGranularity: criteria` — Standalone Epic dùng mã `REQ-01..08` & `INV-1..5`, không phải v7 `R<n>` spine)
- **Độ tin cậy Oracle (`Oracle Confidence`):** `high`
- **Nguồn Oracle:** `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md` và 4 tệp Story `S1..S4`
- **Ghi chú bất biến sản phẩm sau build S4:** `git diff --name-status ab454e5ba..63ee35076` xác nhận `0` tệp mã nguồn sản phẩm thay đổi kể từ lúc build image sống `dungnt118/freepbx:ragflow` (`sha256:84f8dc15d0a3...`) ở S4; các commit sau chỉ thêm `RETURN_EVIDENCE_BUNDLE_PACK1A.md`, kế hoạch S4, 3 tệp test mở rộng Tầng 1 và `automation-summary-epic-pack-1a-rfx1-foundation.md`.

---

> Quy trình `bmad-tea-trace` không sửa mã nguồn và không tạo thêm test. Mọi phân loại `FULL` đều tuân thủ **Khóa Trung Thực Hành Vi**: không yêu cầu hành vi nào được chấm `FULL` chỉ dựa trên kiểm tra regex/tĩnh.

## PHASE 1: REQUIREMENTS TRACEABILITY

### Coverage Summary

| Priority | Total Criteria | FULL Coverage | Coverage % | Threshold (`gate_policy`) | Status |
| --- | ---: | ---: | ---: | --- | --- |
| P0 | 9 | 9 | 100% | `100%` (`skill defaults`) | ✅ PASS |
| P1 | 4 | 4 | 100% | Target `90%` / Min `80%` (`skill defaults`) | ✅ PASS |
| P2 | 0 | 0 | N/A | — | N/A |
| P3 | 0 | 0 | N/A | — | N/A |
| **Total** | **13** | **13** | **100%** | Min `80%` (`skill defaults`) | ✅ **PASS** |

*Ghi chú ưu tiên (`priorityBasis: inferred`): Tệp Epic không ghi tường minh nhãn `P0/P1` trên từng dòng `REQ`/`INV`, nên mức ưu tiên được suy diễn theo `test-priorities-matrix.md` dựa trên rủi ro dữ liệu/migration/bảo mật/backup (`P0`: `REQ-01`, `REQ-02`, `REQ-03`, `REQ-07`, `INV-1..5`; `P1`: `REQ-04`, `REQ-05`, `REQ-06`, `REQ-08`).*

---

### Khóa Trung Thực Hành Vi: Tách Bạch Kiểm Thử Thực Thi Hành Vi vs Kiểm Tra Tĩnh

| Tiêu chí | Loại yêu cầu | Kiểm thử Thực thi Hành vi Thật (Runtime / CGO / Gin / Jest / Live Docker & MySQL) | Kiểm tra Tĩnh / Cấu hình / Grep Bổ trợ | Kết luận trung thực |
| --- | --- | --- | --- | --- |
| `REQ-01` | Hành vi DB/Startup | Go CGO SQLite thật (`EnsureCustomSchema` 2–3 vòng, real `migration.Migrate` → `EnsureCustomSchema` → restart, `COALESCE` + orphan repair, cancelled ctx) + live MySQL `:3066` | `cmd/ragflow_server.go:349` call site | **FULL** (hành vi thật) |
| `REQ-02` | Hành vi DB/Schema | Go CGO SQLite thật (10 cột, 3 index, vi phạm unique `idx_ext_doc_sync_key`, đa `dataset_id`, non-unique lookup, hội tụ bảng thiếu cột) + SQLite/MySQL `DryRun` SQL + live MySQL `:3066` | Kiểm toán struct tags (`size`, `uniqueIndex`) | **FULL** (hành vi thật) |
| `REQ-03` | Hành vi Router/Auth | Gin `httptest` thật cho `21/21` tuyến beta/v1 (`401`/`200 code=102`, `Toggle*` chain len, `0` duplicate, static vs param, CORS `OPTIONS`, JSON `404`) + live HTTP `:3060` smoke | `git diff --numstat` (`+2/-35`, 1 dòng hook `internal/router/router.go:697`) | **FULL** (hành vi thật) |
| `REQ-04` | Hành vi Router/Agent | Gin `httptest` thật cho `4/4` tuyến custom agent + `15/15` tuyến agent lõi + static vs param + `nil` safety + live `POST /api/v1/agents/generate-by-ai` `:3060` (`401`) | `git diff --numstat` (`+2/-4`, 1 dòng hook `internal/router/agent_routes.go:95`) | **FULL** (hành vi thật) |
| `REQ-05` | Hành vi Toolchain/Alias | Jest runtime import song song `@/ee`, `@/ext`, `@` + gọi thực `handleEnterpriseResponseError` + chạy thực `storybookConfig.webpackFinal()` + chạy thực `vite build` (`13,685` modules, exit `0`) | Kiểm tra thứ tự khóa trong `jest.config.ts`, `tsconfig.json`, `tailwind.config.js`, `vite.config.ts` | **FULL** (hành vi thật + build thật) |
| `REQ-06` | Hành vi Module + Dọn code | Jest chạy thực `ext-alias.test.ts` (`100%` coverage `src/ext/index.ts`) & `ext-seam-boundary.test.ts` (`fs.existsSync` = `false`) | `git grep` xác nhận `0` reference trong mã sản phẩm `web/src/` | **FULL** (hành vi thật + grep bổ trợ) |
| `REQ-07` | Hành vi Deploy & DB sống | Thực thi sống `mysqldump` (`989,690B`), `docker build`, `--help` exit `0`, `docker compose up`, `GET :3060/` `200`, `ping` `200 pong`, live MySQL `:3066` `SHOW CREATE TABLE`/`SHOW INDEX` + automated `startup_boundary_test.go` | `docker inspect` khớp Image SHA `84f8dc15d0a3...` | **FULL** (hành vi sống + tự động) |
| `REQ-08` | Hồ sơ bàn giao (Audit) | Kiểm toán trực tiếp đủ 4 mục nguyên văn + mục 5 sống + mục 6 baseline trên 1,291 dòng `RETURN_EVIDENCE_BUNDLE_PACK1A.md` + quét tự động 9 secret (`LEAKS=0`) | Kiểm tra cấu trúc mục & trích dẫn lệnh | **FULL** (kiểm toán hồ sơ đầy đủ) |
| `INV-1` | Bất biến Migration | Thực thi thật `migration.Migrate` + `EnsureCustomSchema` (không panic `init()` duplicate slot `v000002`, giữ `database_version = [0,1,2]`) + live MySQL `:3066` | `audit_upstream_delta.ps1 -SkipFetch` (`RFX-02 violations: 0`) | **FULL** (hành vi thật + audit tĩnh) |
| `INV-2` | Bất biến Phạm vi/Seam | Gin `httptest` + live HTTP `:3060` xác nhận `GET`/`PUT`/`DELETE` `UPSERT_API` trả `404` (`0` rò PACK-1B) | `0` tệp `.py`, `10/10` file mới có Apache-2.0, `1` dòng hook/file lõi | **FULL** (hành vi thật + audit tĩnh) |
| `INV-3` | Bất biến GORM/Index | SQLite & MySQL `DryRun` chứng minh `WHERE id = ?` (không leak UUID thô) + `field.Unique == false` + `idx_ext_doc_sync_key` unique rejection thực tế trên SQLite & live MySQL | Đối soát struct tags `models.go` & `ensure.go` | **FULL** (hành vi thật) |
| `INV-4` | Bất biến Không Hồi Quy | `157/157` Go packages PASS, `25/25` custom routes + `11` core `router_test.go` + `8` tuyến `MCPDynamicAuthMiddleware` + `6` tuyến `chat-channels` + Jest `@/ee` + `vite build` PASS + `6/6` smoke `:3060` | Xác nhận `0` file `PACK-1A` bị lỗi `oxfmt`/`oxlint`/`tsc` | **FULL** (hành vi thật) |
| `INV-5` | Bất biến Backup & Health | Thực thi thật `mysqldump` trước deploy (`23:06:48` < `23:25:37`), `--help` exit `0`, 6 container `Up`/`healthy`, `GET /` `200`, `ping` `200 pong`, `startup_boundary_test.go` PASS | Kiểm tra kích thước & `-- Dump completed` trên `.bmad-loop/cache/backup_pre_pack1a.sql` | **FULL** (hành vi sống + tự động) |

---

### Detailed Mapping

#### REQ-01 (P0): custom-schema-version-tracking: WHEN EnsureCustomSchema executes from cmd/ragflow_server.go, the server shall idempotently create custom_schema_version while preserving failover_from_model_id and legacy v000002 repair.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (S1 · Data integrity & migration safety; gọi tại `cmd/ragflow_server.go:349`)
- **Tests:**
  - `T-S1-U01` - `internal/ext/schema/ensure_test.go:95` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:108`, `internal/ext/schema/ensure_test.go:113`
    - **Given:** Bảng `llm_usage_log` thiếu cột `failover_from_model_id`.
    - **When:** Gọi `EnsureCustomSchema(ctx, db)` 2 lần liên tiếp.
    - **Then:** Cột `failover_from_model_id` được bổ sung và lần chạy thứ 2 trả `nil`.
  - `T-S1-U02` - `internal/ext/schema/ensure_test.go:118` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:160`, `internal/ext/schema/ensure_test.go:175`, `internal/ext/schema/ensure_test.go:183`
    - **Given:** DB mô phỏng fork cũ có `database_version` dòng 2 mang summary `Add failover_from_model_id column to llm_usage_log` và `sync_logs` thiếu 5 cột danh tính.
    - **When:** Chạy `EnsureCustomSchema` 2 lần.
    - **Then:** Đủ 5 cột danh tính được tạo và backfill chuẩn, `database_version[2].Summary` sửa thành `"Preserve sync task identity in logs"`, lần 2 idempotent.
  - `T-S1-U03` - `internal/ext/schema/ensure_test.go:191` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:199`, `internal/ext/schema/ensure_test.go:217`, `internal/ext/schema/ensure_test.go:248`, `internal/ext/schema/ensure_test.go:262`
    - **Given:** SQLite trống mới hoàn toàn.
    - **When:** Gọi `EnsureCustomSchema` 2 lần rồi thêm `llm_usage_log` muộn và gọi lần 3.
    - **Then:** Bảng `custom_schema_version` giữ nguyên 3 dòng `rfx02_001..003` bất biến qua lần 2, và kiểm tra cấu trúc vẫn tự sửa cột `failover_from_model_id` ở lần 3.
  - `T-S1-U04` - `internal/ext/schema/ensure_test.go:267` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:317`, `internal/ext/schema/ensure_test.go:330`
    - **Given:** DB fork cũ thiếu đồng thời `failover_from_model_id` và 5 cột `sync_logs`.
    - **When:** Chạy `EnsureCustomSchema` 2 lần.
    - **Then:** Cả `failover_from_model_id`, 5 cột `sync_logs`, `database_version` và 3 marker trong `custom_schema_version` đều hội tụ.
  - `T-S1-U05` - `internal/ext/schema/ensure_test.go:340` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:341`, `internal/ext/schema/ensure_test.go:349`
    - **Given:** Tham số `db == nil` hoặc `ctx == nil`.
    - **When:** Gọi `EnsureCustomSchema`.
    - **Then:** Trả `nil` an toàn không panic, vẫn tạo đủ 2 bảng khi `ctx == nil` và `db != nil`.
  - `T-S1-U11` - `internal/ext/schema/ensure_test.go:720` (`unit`) — assertion tại `internal/ext/schema/ensure_test.go:725`
    - **Given:** Context đã bị hủy (`cancel()`).
    - **When:** Gọi `EnsureCustomSchema(ctx, db)`.
    - **Then:** Trả về lỗi thay vì nuốt lỗi im lặng.
  - `PACK1A.S1-INT-001` - `internal/ext/schema/startup_boundary_test.go:54` (`unit` / in-process SQLite integration) — assertions tại `internal/ext/schema/startup_boundary_test.go:75`, `internal/ext/schema/startup_boundary_test.go:88`, `internal/ext/schema/startup_boundary_test.go:104`, `internal/ext/schema/startup_boundary_test.go:149`
    - **Given:** DB mới chạy đúng chuỗi khởi động của `cmd/ragflow_server.go:337-351`.
    - **When:** Chạy `migration.NeedsMigration` → `migration.Migrate` → `extschema.EnsureCustomSchema` → mô phỏng restart lần 2.
    - **Then:** `database_version` giữ nguyên `[0, 1, 2]`, `NeedsMigration` báo `false`, 3 dòng `custom_schema_version` giữ nguyên `applied_at`, và `llm_usage_log.failover_from_model_id` tồn tại.
  - `PACK1A.S1-INT-002` - `internal/ext/schema/startup_boundary_test.go:160` (`unit` / in-process SQLite integration) — assertions tại `internal/ext/schema/startup_boundary_test.go:254`, `internal/ext/schema/startup_boundary_test.go:271`, `internal/ext/schema/startup_boundary_test.go:281`
    - **Given:** `sync_logs` có dòng đã chụp `connector_name` và dòng mồ côi trỏ tới connector/kb đã xóa.
    - **When:** Chạy `EnsureCustomSchema`.
    - **Then:** Bảo toàn `connector_name` cũ qua `COALESCE`, dòng mồ côi giữ `NULL` sạch không lỗi, `database_version[2]` giữ nguyên summary upstream.
- **Live supporting evidence:** `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` §5.4.1, §5.4.2, §5.4.5, §5.4.6 xác nhận trực tiếp trên MySQL 8.0.40 `:3066`.
- **Recommendation:** None.

#### REQ-02 (P0): external-sync-map-table: WHEN EnsureCustomSchema executes on startup, the server shall idempotently create external_document_sync_map with named uniqueIndex:idx_ext_doc_sync_key and explicit GORM bindings.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (S1 · Schema foundation & uniqueness constraint cho CONTRACT-02 `UPSERT_API`)
- **Tests:**
  - `T-S1-U03` - `internal/ext/schema/ensure_test.go:191` (`unit`) — assertion tại `internal/ext/schema/ensure_test.go:202`
    - **Given:** SQLite trống.
    - **When:** Gọi `EnsureCustomSchema`.
    - **Then:** Bảng `external_document_sync_map` được tạo thành công.
  - `T-S1-U06` - `internal/ext/schema/ensure_test.go:354` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:376`, `internal/ext/schema/ensure_test.go:387`, `internal/ext/schema/ensure_test.go:429`, `internal/ext/schema/ensure_test.go:467`
    - **Given:** Bảng `external_document_sync_map` vừa khởi tạo.
    - **When:** Chèn bản ghi gốc, truy vấn bằng `Where("id = ?", ...)`, thử chèn trùng `(dataset_id, source_namespace, source_key)`, rồi chèn khác `source_key`/`source_namespace`.
    - **Then:** Đủ 10 cột + 3 index (`idx_ext_doc_sync_key`, `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`), bản ghi trùng khóa bị từ chối, bản ghi khác khóa hoặc `connector_id = nil` thành công.
  - `T-S1-U07` - `internal/ext/schema/ensure_test.go:472` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:504`, `internal/ext/schema/ensure_test.go:509`, `internal/ext/schema/ensure_test.go:518`
    - **Given:** Bảng `external_document_sync_map` cũ thiếu 3 cột và 3 index nhưng đã có dữ liệu.
    - **When:** Chạy `EnsureCustomSchema` 2 lần.
    - **Then:** Bổ sung đủ cột & index còn thiếu, bảo toàn toàn vẹn bản ghi cũ, idempotent ở lần 2.
  - `T-S1-U08` - `internal/ext/schema/ensure_test.go:527` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:536`, `internal/ext/schema/ensure_test.go:554`, `internal/ext/schema/ensure_test.go:577`
    - **Given:** Schema metadata GORM của `CustomSchemaVersion` và `ExternalDocumentSyncMap`.
    - **When:** Phân tích fields và indexes.
    - **Then:** `0` bare `unique` tag, `idx_ext_doc_sync_key` là `UNIQUE` trên đúng thứ tự `(dataset_id, source_namespace, source_key)`, bề rộng utf8mb4 `= 1660B <= 1660B < 3072B`.
  - `T-S1-U09` - `internal/ext/schema/ensure_test.go:592` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:604`, `internal/ext/schema/ensure_test.go:621`, `internal/ext/schema/ensure_test.go:640`
    - **Given:** GORM `DryRun` SQLite session và chuỗi UUID `"88b17c7a-rfx02-explicit-id"`.
    - **When:** Chạy truy vấn `custom_schema_version`, `external_document_sync_map` theo `id` và khóa tổng hợp 3 cột.
    - **Then:** SQL sinh `WHERE id = ?` và `WHERE dataset_id = ? AND source_namespace = ? AND source_key = ?`, chuỗi UUID chỉ nằm trong `Vars`.
  - `T-S1-U10` - `internal/ext/schema/ensure_test.go:652` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:672`, `internal/ext/schema/ensure_test.go:691`, `internal/ext/schema/ensure_test.go:714`
    - **Given:** GORM `DryRun` MySQL dialector.
    - **When:** Kiểm tra `queryCustomSchemaVersionByID`, `OnConflict`, và `DataTypeOf`.
    - **Then:** Sinh `WHERE id = ?`, `ON DUPLICATE KEY UPDATE`, và kiểu MySQL khớp `varchar(64)/varchar(96)/varchar(255)`.
  - `PACK1A.S1-INT-001` - `internal/ext/schema/startup_boundary_test.go:54` (`unit` / in-process SQLite integration) — assertions tại `internal/ext/schema/startup_boundary_test.go:116`, `internal/ext/schema/startup_boundary_test.go:121`
    - **Given:** Khởi động thực tế sau `migration.Migrate`.
    - **When:** Chạy `EnsureCustomSchema`.
    - **Then:** Đủ 10 cột & 3 index trên `external_document_sync_map`.
  - `PACK1A.S1-INT-003` - `internal/ext/schema/startup_boundary_test.go:288` (`unit` / in-process SQLite integration) — assertions tại `internal/ext/schema/startup_boundary_test.go:336`, `internal/ext/schema/startup_boundary_test.go:349`, `internal/ext/schema/startup_boundary_test.go:359`
    - **Given:** Hai dòng có cùng `(source_namespace, source_key, connector_id, document_id)` nhưng khác `dataset_id`.
    - **When:** Chèn và đếm theo `document_id`, `connector_id`.
    - **Then:** Cả 2 dòng hợp lệ (khóa unique cô lập theo `dataset_id`) và 2 lookup index non-unique trả count = `2`.
- **Live supporting evidence:** `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` §5.4.3 & §5.4.4 xác nhận `SHOW CREATE TABLE` & `SHOW INDEX` trên live MySQL `:3066`.
- **Recommendation:** None.

#### REQ-03 (P0): custom-routes-single-hook: The router shall register custom beta and v1 routes in internal/router/custom_routes.go via one r.registerCustomRoutes(apiBetaAuth, v1) call in router.go.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (S2 · Security auth/Toggle middleware boundary trên 21 tuyến beta/v1)
- **Tests:**
  - `T-S2-A01` - `internal/router/custom_routes_test.go:72` (`api`) — assertions tại `internal/router/custom_routes_test.go:100`, `internal/router/custom_routes_test.go:121`, `internal/router/custom_routes_test.go:130`, `internal/router/custom_routes_test.go:133`
    - **Given:** Gin engine đã chạy `r.Setup(engine)` (gọi hook `r.registerCustomRoutes`).
    - **When:** Gửi `PUT` tới 2 tuyến beta feedback (`chatbots` & `agentbots`).
    - **Then:** Khớp handler `ChatbotFeedback`/`AgentbotFeedback`, trả HTTP `200` + `code=102`, giữ đủ `BetaAuthMiddleware` & `CORSMiddleware`.
  - `T-S2-A02` - `internal/router/custom_routes_test.go:146` (`api`) — assertions tại `internal/router/custom_routes_test.go:196`, `internal/router/custom_routes_test.go:205`, `internal/router/custom_routes_test.go:216`, `internal/router/custom_routes_test.go:220`
    - **Given:** Gin engine đã chạy `r.Setup(engine)`.
    - **When:** Gửi HTTP request tới toàn bộ 19 tuyến v1 custom trong `custom_routes.go`.
    - **Then:** 19/19 trả `401 Unauthorized` từ `AuthMiddleware`, khớp chính xác pattern/handler và số lượng `Toggle*` middleware (`baseChainLen+1` hoặc `baseChainLen`).
  - `T-S2-U01` - `internal/router/custom_routes_test.go:281` (`unit`) — assertion tại `internal/router/custom_routes_test.go:286`
    - **Given:** Receiver hoặc router group là `nil`.
    - **When:** Gọi `registerCustomRoutes`.
    - **Then:** Không panic.
  - `T-S2-A04` - `internal/router/custom_routes_test.go:297` (`api`) — assertion tại `internal/router/custom_routes_test.go:305`
    - **Given:** Gin engine sau `r.Setup(engine)`.
    - **When:** Probe `PUT`/`DELETE` `UPSERT_API` và các tuyến upstream lân cận.
    - **Then:** `UPSERT_API` trả `404`, tuyến lõi upstream nguyên vẹn.
  - `PACK1A.S2-API-001` - `internal/router/custom_routes_boundary_test.go:34` (`api`) — assertions tại `internal/router/custom_routes_boundary_test.go:41`, `internal/router/custom_routes_boundary_test.go:83`
    - **Given:** Toàn bộ `engine.Routes()` sau `r.Setup`.
    - **When:** Quét trùng lặp `(Method, Path)` và đối chiếu danh sách 25 tuyến custom.
    - **Then:** `0` cặp trùng lặp và đủ `25/25` tuyến custom.
  - `PACK1A.S2-API-002` - `internal/router/custom_routes_boundary_test.go:91` (`api`) — assertions tại `internal/router/custom_routes_boundary_test.go:159`, `internal/router/custom_routes_boundary_test.go:162`, `internal/router/custom_routes_boundary_test.go:165`
    - **Given:** Tuyến custom gắn cuối nhóm `v1`.
    - **When:** Gọi song song static custom (`/datasets/embd-migration/inspect`, `/models/failover`) và sibling lõi (`/datasets/:dataset_id`, `/models/groups`).
    - **Then:** Không tuyến nào che khuất nhau.
  - `PACK1A.S2-API-003` - `internal/router/custom_routes_boundary_test.go:174` (`api`) — assertions tại `internal/router/custom_routes_boundary_test.go:200`, `internal/router/custom_routes_boundary_test.go:210`
    - **Given:** Sai HTTP method trên các tuyến custom và 3 động từ `PACK-1B`.
    - **When:** Gửi request qua `engine.ServeHTTP`.
    - **Then:** Trả JSON `404` chuẩn từ `HandleNoRoute`.
  - `PACK1A.S2-API-004` - `internal/router/custom_routes_boundary_test.go:219` (`api`) — assertions tại `internal/router/custom_routes_boundary_test.go:255`, `internal/router/custom_routes_boundary_test.go:258`
    - **Given:** Request `OPTIONS` kèm `Origin: http://localhost:3060` tới cả custom v1 và beta-auth.
    - **When:** Thực thi qua `engine.ServeHTTP`.
    - **Then:** Trả `204 No Content` kèm header `Access-Control-Allow-Origin`.
  - `T-RTR-A01` - `internal/router/router_test.go:26` (`api`) — assertion tại `internal/router/router_test.go:33` (`GET /api/v1/recent-apps` vẫn trả `401` qua `r.Setup`).
  - `T-RTR-A07` - `internal/router/router_test.go:235` (`api`) — assertion tại `internal/router/router_test.go:257` (`GET /api/v1/chatbots/:dialog_id/info` giữ đúng `BetaAuthMiddleware` cùng nhóm với `ChatbotFeedback`).
- **Structural & live evidence:** `internal/router/router.go:697` giữ đúng 1 dòng hook (`+2/-35`); `RETURN_EVIDENCE_BUNDLE_PACK1A.md` §5.5 xác nhận 5 tuyến live trên `:3060`.
- **Recommendation:** None.

#### REQ-04 (P1): custom-agent-routes-hook: The agent router shall register custom agent routes in internal/router/custom_routes.go via one registerCustomAgentRoutes(g, h) call in agent_routes.go.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (S2 · Core agent router seam với 4 tuyến custom)
- **Tests:**
  - `T-S2-A03` - `internal/router/custom_routes_test.go:231` (`api`) — assertions tại `internal/router/custom_routes_test.go:252`, `internal/router/custom_routes_test.go:263`, `internal/router/custom_routes_test.go:272`
    - **Given:** Gin engine đã chạy `r.Setup(engine)` → `RegisterAgentRoutes` → hook `registerCustomAgentRoutes`.
    - **When:** Gửi HTTP request tới đủ 4 tuyến custom agent (`generate-by-ai`, `rollback-live`, `feedback-sessions`, `messages/:msg_id/feedback`).
    - **Then:** 4/4 khớp pattern/handler và trả `401` từ `AuthMiddleware`.
  - `T-S2-U01` - `internal/router/custom_routes_test.go:281` (`unit`) — assertions tại `internal/router/custom_routes_test.go:292` (nil group / nil handler safety cho `registerCustomAgentRoutes`).
  - `PACK1A.S2-API-001` - `internal/router/custom_routes_boundary_test.go:34` (`api`) — assertion tại `internal/router/custom_routes_boundary_test.go:83` (4 tuyến agent có mặt trong 25 tuyến custom, `0` duplicate).
  - `PACK1A.S2-API-002` - `internal/router/custom_routes_boundary_test.go:91` (`api`) — assertions tại `internal/router/custom_routes_boundary_test.go:159`, `internal/router/custom_routes_boundary_test.go:162` (`POST /api/v1/agents/generate-by-ai` không che khuất `GET /api/v1/agents/:canvas_id`).
  - `T-AGT-A01` - `internal/router/agent_routes_test.go:40` (`api`) — assertions tại `internal/router/agent_routes_test.go:73`, `internal/router/agent_routes_test.go:85` (15 tuyến agent lõi nguyên vẹn khi `RegisterAgentRoutes` gọi hook).
  - `T-AGT-U01` - `internal/router/agent_routes_test.go:110` (`unit`) — kiểm chứng `RegisterAgentRoutes(nil, nil)` không panic.
  - `T-AGT-A02` - `internal/router/agent_routes_test.go:134` (`api`) — assertions tại `internal/router/agent_routes_test.go:165`, `internal/router/agent_routes_test.go:179` (tuyến upload/download/preview agent không hồi quy).
- **Structural & live evidence:** `internal/router/agent_routes.go:95` giữ đúng 1 dòng hook (`+2/-4`); `RETURN_EVIDENCE_BUNDLE_PACK1A.md` §5.5 xác nhận live `POST /api/v1/agents/generate-by-ai` trả `401`.
- **Recommendation:** None.

#### REQ-05 (P1): web-ext-alias-precedence: The Vite, TypeScript, Jest, Tailwind, and Storybook configs shall resolve @/ext before @ while keeping @/ee resolution intact.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (S3 · Cross-toolchain alias resolution cho Frontend RFX-03)
- **Tests:**
  - `T-S3-U01` - `web/src/ext/__tests__/ext-alias.test.ts:22` (`unit`) — assertions tại `web/src/ext/__tests__/ext-alias.test.ts:23`, `web/src/ext/__tests__/ext-alias.test.ts:24`
    - **Given:** Import `@/ext` và `@/ext/index` trong Jest.
    - **When:** Thực thi test module resolution.
    - **Then:** Trả về `'rfx-1-ext'` và cùng tham chiếu module.
  - `T-S3-U02` - `web/src/ext/__tests__/ext-alias.test.ts:27` (`unit`) — assertion tại `web/src/ext/__tests__/ext-alias.test.ts:28`
    - **Given:** Import `@/ee/utils/api-private`.
    - **When:** Chạy song song cùng `@/ext`.
    - **Then:** Vẫn trỏ đúng `src/ee-stub/utils/api-private` (`{}`).
  - `PACK1A.S3-UNIT-001` - `web/src/ext/__tests__/ext-seam-boundary.test.ts:30` (`unit`) — assertions tại `web/src/ext/__tests__/ext-seam-boundary.test.ts:31`, `web/src/ext/__tests__/ext-seam-boundary.test.ts:33`, `web/src/ext/__tests__/ext-seam-boundary.test.ts:34`
    - **Given:** Import đồng thời 3 tầng alias `@/ee`, `@/ext`, `@`.
    - **When:** Gọi hàm thực thi `handleEnterpriseResponseError({ code: 500 })` và đọc `ExtNamespace`, `conf.appName`.
    - **Then:** Cả 3 tầng phân giải song song không che khuất nhau.
  - `PACK1A.S3-UNIT-002` - `web/src/ext/__tests__/ext-seam-boundary.test.ts:37` (`unit`) — assertions tại `web/src/ext/__tests__/ext-seam-boundary.test.ts:48`, `web/src/ext/__tests__/ext-seam-boundary.test.ts:71`, `web/src/ext/__tests__/ext-seam-boundary.test.ts:83`, `web/src/ext/__tests__/ext-seam-boundary.test.ts:95`
    - **Given:** Cấu hình thực của Jest, TypeScript, Tailwind và hàm `webpackFinal` của Storybook.
    - **When:** Kiểm tra thứ tự khóa và chạy thực `storybookConfig.webpackFinal(...)`.
    - **Then:** Thứ tự `@/ee` → `@/ext` → `@` chuẩn trên cả 4 toolchain, Tailwind quét cả `ee-stub` và `ext`.
- **Vite runtime build evidence:** `web/vite.config.ts:102-104` đặt `@/ee` → `@/ext` → `@`, đã thực thi thật qua `npm run build` (`vite build --mode production`, `13,685` modules, `EXIT=0` trong `RETURN_EVIDENCE_BUNDLE_PACK1A.md` §4.5).
- **Recommendation:** Optional low-priority enhancement: bổ sung 1 assertion đọc/đối chiếu `web/vite.config.ts` vào `ext-seam-boundary.test.ts` để cả 5 toolchain đều nằm trong 1 suite Jest duy nhất.

#### REQ-06 (P1): web-ext-entry-and-dead-code-check: The frontend shall provide web/src/ext/index.ts with alias tests and confirm zero references to deleted mobile-bottom-nav.tsx.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (S3 · Entry seam RFX-03 & dead-code retirement)
- **Tests:**
  - `T-S3-U01` - `web/src/ext/__tests__/ext-alias.test.ts:22` (`unit`) — assertions tại `web/src/ext/__tests__/ext-alias.test.ts:23`, `web/src/ext/__tests__/ext-alias.test.ts:24` (`100%` Stmts/Branch/Funcs/Lines coverage trên `web/src/ext/index.ts`).
  - `PACK1A.S3-UNIT-001` - `web/src/ext/__tests__/ext-seam-boundary.test.ts:30` (`unit`) — assertion tại `web/src/ext/__tests__/ext-seam-boundary.test.ts:31`.
  - `PACK1A.S3-UNIT-003` - `web/src/ext/__tests__/ext-seam-boundary.test.ts:102` (`unit`) — assertion tại `web/src/ext/__tests__/ext-seam-boundary.test.ts:107` (`fs.existsSync('src/layouts/components/mobile-bottom-nav.tsx') === false`).
- **Supporting audit evidence:** `git grep -n "mobile-bottom-nav\|MobileBottomNav" -- web/` tại commit `63ee35076` xác nhận `0` reference trong mã nguồn sản phẩm `web/src/` (chỉ xuất hiện trong chính file test kiểm chứng vắng mặt `ext-seam-boundary.test.ts:102,105`).
- **Recommendation:** None.

#### REQ-07 (P0): docker-3060-live-schema-deploy: WHEN PACK-1A builds and deploys to Docker :3060 after MySQL backup, live MySQL :3066 shall contain both new custom tables.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (S4 `risk: high` · Live Docker `:3060` + MySQL `:3066` M1 deployment gate)
- **Tests (Automated re-runnable core startup & MySQL dialect proof):**
  - `PACK1A.S1-INT-001` - `internal/ext/schema/startup_boundary_test.go:54` (`unit` / in-process SQLite integration) — assertions tại `internal/ext/schema/startup_boundary_test.go:104`, `internal/ext/schema/startup_boundary_test.go:116`, `internal/ext/schema/startup_boundary_test.go:121` (chứng minh chuỗi khởi động thật `Migrate -> EnsureCustomSchema` tạo đủ 2 bảng mới).
  - `T-S1-U10` - `internal/ext/schema/ensure_test.go:652` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:691`, `internal/ext/schema/ensure_test.go:714` (xác minh SQL & kiểu dữ liệu trên MySQL dialector).
- **Live Operational Execution Proof (Docker `:3060` & MySQL `:3066`):**
  - `RETURN_EVIDENCE_BUNDLE_PACK1A.md` §3.1 (`157/157` unique Go CGO packages PASS trong Docker BuildKit), §3.2 (`/ragflow/bin/ragflow_server --help` exit `0`), §5.1 (backup `.bmad-loop/cache/backup_pre_pack1a.sql` `989,690` bytes lúc `23:06:48`), §5.2–5.3 (image `84f8dc15d0a3...`, 6 container `Up`/`healthy`, `GET /` `200`, `ping` `200 pong`), §5.4 (`custom_schema_version` 3 dòng `rfx02_001..003`, `external_document_sync_map` 10 cột + `UNIQUE KEY idx_ext_doc_sync_key` + `idx_ext_doc_sync_doc` + `idx_ext_doc_sync_conn`, `database_version = [0, 1, 2]`).
  - Xác nhận độc lập lại ở Tầng 1 (`automation-summary-epic-pack-1a-rfx1-foundation.md` §3) và Tầng 2 (`ragflow-server` `running` đúng Image SHA, `ROOT=200`, `PING=200 pong`).
- **Recommendation:** None.

#### REQ-08 (P1): pack1a-return-evidence-bundle: WHEN PACK-1A verification completes, the run shall emit RETURN_EVIDENCE_BUNDLE_PACK1A.md containing verbatim all four mandatory evidence sections plus Docker proof.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (S4 · Bàn giao chứng cứ Zero-Trust cho Control Brain theo `SPEC.md §3` & `RETURN_EVIDENCE_AUDIT_CHECKLIST.md §1`)
- **Verification Evidence (Artifact & Automated Secret Audit — không tạo file test giả):**
  - Kiểm toán nội dung nguyên văn tệp `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` (1,291 dòng):
    - **Mục 1:** Nguyên văn `audit_upstream_delta.ps1 -SkipFetch` (`RFX-02 custom slot violations : 0`) + kiểm tra `v000*.go` và `mobile-bottom-nav.tsx`.
    - **Mục 2:** Nguyên văn `git status --short`, `git log --oneline`, `git diff --numstat`, diff 1 dòng hook trên `router.go` & `agent_routes.go`.
    - **Mục 3:** Nguyên văn 300 dòng `./build.sh --test ./internal/...` (`157/157` unique packages `ok`) & `/ragflow/bin/ragflow_server --help` (exit `0`).
    - **Mục 4:** Nguyên văn `oxfmt --check`, `oxlint`, `npm run type-check` (minh bạch 68 lỗi tiền nhiệm), `ext-alias.test.ts` (`100%` coverage) + `npm run test` (minh bạch 23/312 suites tiền nhiệm), `npm run build` (`EXIT=0`).
    - **Mục 5 & Mục 6:** Bằng chứng sống backup MySQL, build/deploy Docker `:3060`, live MySQL `:3066`, 8 probe HTTP smoke custom/PACK-1B, và bảng minh bạch baseline `web/`.
  - Quét tự động bảo mật Tầng 1 (`automation-summary-epic-pack-1a-rfx1-foundation.md` §3) & tái kiểm chứng Tầng 2 trên commit `63ee35076`: `SECRETS_CHECKED=9, FILES_SCANNED=24, LEAKS=0`.
- **Recommendation:** None *(ghi nhận minh bạch: hồ sơ S4 chụp tại revision `ab454e5ba`, và `git diff --name-status ab454e5ba..63ee35076` chứng minh 0 thay đổi mã nguồn sản phẩm sau mốc đó)*.

#### INV-1 (P0): zero-custom-migration-slot: The repository shall contain zero custom files in internal/migration/v000*.go and preserve upstream v000002_sync_log_identity.go.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (Hard Invariant `RFX-02` chống `init()` panic & version-skip migration)
- **Tests:**
  - `T-MIG-U01` - `internal/migration/runner_test.go:31` (`unit`) — assertions tại `internal/migration/runner_test.go:40`, `internal/migration/runner_test.go:43` (`migration.Migrate` thực thi không panic `duplicate database migration version`, hội tụ sạch baseline).
  - `PACK1A.S1-INT-001` - `internal/ext/schema/startup_boundary_test.go:54` (`unit` / in-process SQLite integration) — assertions tại `internal/ext/schema/startup_boundary_test.go:75`, `internal/ext/schema/startup_boundary_test.go:81` (xác nhận `database_version = [0, 1, 2]` và `Summary == "Preserve sync task identity in logs"`).
  - `T-S1-U02` - `internal/ext/schema/ensure_test.go:118` (`unit`) — assertion tại `internal/ext/schema/ensure_test.go:183` (sửa legacy fork v000002 về đúng summary upstream).
  - `T-S1-U04` - `internal/ext/schema/ensure_test.go:267` (`unit`) — assertion tại `internal/ext/schema/ensure_test.go:323`.
  - `PACK1A.S1-INT-002` - `internal/ext/schema/startup_boundary_test.go:160` (`unit`) — assertion tại `internal/ext/schema/startup_boundary_test.go:281`.
- **Static & live supporting evidence:** `internal/migration/v000*.go` chỉ chứa 2 tệp upstream (`v000001_remove_legacy_database_version.go`, `v000002_sync_log_identity.go`); `audit_upstream_delta.ps1 -SkipFetch` báo `RFX-02 custom slot violations : 0`; live MySQL `:3066` giữ nguyên `database_version = 0, 1, 2`.
- **Recommendation:** None.

#### INV-2 (P0): rfx1-thin-seam-and-go-only: PACK-1A changes shall add zero Python code, carry Apache-2.0 headers, and exclude all PACK-1B feature logic.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (Hard Invariant kiến trúc Go-only & ranh giới phạm vi PACK-1A vs PACK-1B)
- **Tests:**
  - `T-S2-A04` - `internal/router/custom_routes_test.go:297` (`api`) — assertion tại `internal/router/custom_routes_test.go:305` (`PUT`/`DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key` trả `404`).
  - `PACK1A.S2-API-003` - `internal/router/custom_routes_boundary_test.go:174` (`api`) — assertions tại `internal/router/custom_routes_boundary_test.go:200`, `internal/router/custom_routes_boundary_test.go:210` (`GET`/`PUT`/`DELETE` `UPSERT_API` trả JSON `404`).
- **Live & static supporting evidence:** Live HTTP `:3060` (`RETURN_EVIDENCE_BUNDLE_PACK1A.md` §5.5) trả `404` cho `PUT`/`DELETE` `UPSERT_API`; `0` tệp `.py` trong `git diff --name-only 53189192a..63ee35076`; `10/10` tệp Go/TS mới mang đủ header Apache-2.0; `0` tệp logic `PACK-1B`.
- **Recommendation:** None.

#### INV-3 (P0): gorm-explicit-binding: New GORM queries on string IDs shall bind parameters with Where("id = ?", id) and named uniqueIndex: tags.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (Hard Invariant chống bẫy GORM v1.25.7 MySQL 1054 & bare unique MySQL 1091)
- **Tests:**
  - `T-S1-U06` - `internal/ext/schema/ensure_test.go:354` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:387`, `internal/ext/schema/ensure_test.go:409`, `internal/ext/schema/ensure_test.go:429`.
  - `T-S1-U08` - `internal/ext/schema/ensure_test.go:527` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:536`, `internal/ext/schema/ensure_test.go:554`.
  - `T-S1-U09` - `internal/ext/schema/ensure_test.go:592` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:604`, `internal/ext/schema/ensure_test.go:621`, `internal/ext/schema/ensure_test.go:640`.
  - `T-S1-U10` - `internal/ext/schema/ensure_test.go:652` (`unit`) — assertions tại `internal/ext/schema/ensure_test.go:672`, `internal/ext/schema/ensure_test.go:691`.
  - `PACK1A.S1-INT-001` - `internal/ext/schema/startup_boundary_test.go:54` (`unit`) — assertion tại `internal/ext/schema/startup_boundary_test.go:100`.
  - `PACK1A.S1-INT-002` - `internal/ext/schema/startup_boundary_test.go:160` (`unit`) — assertion tại `internal/ext/schema/startup_boundary_test.go:251`.
  - `PACK1A.S1-INT-003` - `internal/ext/schema/startup_boundary_test.go:288` (`unit`) — assertion tại `internal/ext/schema/startup_boundary_test.go:332`.
- **Recommendation:** None.

#### INV-4 (P0): preserve-ee-alias-and-nine-clusters: PACK-1A changes shall preserve @/ee alias resolution and all nine existing custom clusters without regression.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (Hard Invariant bảo toàn không hồi quy 9 cụm tính năng custom & `@/ee` overlay)
- **Tests:**
  - `T-S2-A01` - `internal/router/custom_routes_test.go:72` (`api`) — assertion tại `internal/router/custom_routes_test.go:121`.
  - `T-S2-A02` - `internal/router/custom_routes_test.go:146` (`api`) — assertion tại `internal/router/custom_routes_test.go:205`.
  - `T-S2-A03` - `internal/router/custom_routes_test.go:231` (`api`) — assertion tại `internal/router/custom_routes_test.go:263`.
  - `T-S2-A04` - `internal/router/custom_routes_test.go:297` (`api`) — assertions tại `internal/router/custom_routes_test.go:324`, `internal/router/custom_routes_test.go:349` (giữ nguyên 6 tuyến `chat-channels` & 8 tuyến `MCPDynamicAuthMiddleware`).
  - `PACK1A.S2-API-001` - `internal/router/custom_routes_boundary_test.go:34` (`api`) — assertion tại `internal/router/custom_routes_boundary_test.go:83`.
  - `PACK1A.S2-API-002` - `internal/router/custom_routes_boundary_test.go:91` (`api`) — assertion tại `internal/router/custom_routes_boundary_test.go:162`.
  - `PACK1A.S2-API-004` - `internal/router/custom_routes_boundary_test.go:219` (`api`) — assertion tại `internal/router/custom_routes_boundary_test.go:258`.
  - `T-RTR-A01..A11` - `internal/router/router_test.go:26`, `internal/router/router_test.go:38`, `internal/router/router_test.go:71`, `internal/router/router_test.go:169`, `internal/router/router_test.go:191`, `internal/router/router_test.go:207`, `internal/router/router_test.go:235`, `internal/router/router_test.go:263`, `internal/router/router_test.go:302`, `internal/router/router_test.go:330`, `internal/router/router_test.go:349` (`api`) — bảo toàn 11 luồng định tuyến lõi & auth/beta-auth sau khi rút 21 tuyến custom ra `custom_routes.go`.
  - `T-AGT-A01` - `internal/router/agent_routes_test.go:40` (`api`) và `T-AGT-A02` - `internal/router/agent_routes_test.go:134` (`api`) — bảo toàn 15 tuyến agent lõi & upload/download/preview.
  - `T-S3-U02` - `web/src/ext/__tests__/ext-alias.test.ts:27` (`unit`) — assertion tại `web/src/ext/__tests__/ext-alias.test.ts:28`.
  - `PACK1A.S3-UNIT-001` - `web/src/ext/__tests__/ext-seam-boundary.test.ts:30` (`unit`) — assertion tại `web/src/ext/__tests__/ext-seam-boundary.test.ts:33`.
  - `PACK1A.S3-UNIT-002` - `web/src/ext/__tests__/ext-seam-boundary.test.ts:37` (`unit`) — assertion tại `web/src/ext/__tests__/ext-seam-boundary.test.ts:52`.
  - `PACK1A.S3-UNIT-003` - `web/src/ext/__tests__/ext-seam-boundary.test.ts:102` (`unit`) — assertion tại `web/src/ext/__tests__/ext-seam-boundary.test.ts:107`.
- **Full regression & live supporting evidence:** `157/157` unique Go packages PASS (`0` FAIL), `vite build` PASS (`EXIT=0`), `6/6` smoke route custom sống trên `:3060` trả non-404 từ Go (`RETURN_EVIDENCE_BUNDLE_PACK1A.md` §3.1, §4.5, §5.5).
- **Recommendation:** None.

#### INV-5 (P0): mandatory-backup-and-docker-m1: Before deploying PACK-1A to Docker :3060, the run shall back up live MySQL rag_flow and verify startup health.

- **Coverage:** FULL ✅
- **Priority basis:** inferred (Hard Invariant an toàn dữ liệu sống trước deploy)
- **Tests (Automated startup health contract):**
  - `PACK1A.S1-INT-001` - `internal/ext/schema/startup_boundary_test.go:54` (`unit` / in-process SQLite integration) — assertions tại `internal/ext/schema/startup_boundary_test.go:65`, `internal/ext/schema/startup_boundary_test.go:132` (chứng minh startup & restart health không lỗi).
- **Live Operational Execution Proof:**
  - `.bmad-loop/cache/backup_pre_pack1a.sql` tồn tại, `989,690` bytes, SHA-256 `3569339D...`, `-- Dump completed on 2026-12-29 23:06:48` (hoàn tất trước `docker compose up` lúc `23:25:37`).
  - `/ragflow/bin/ragflow_server --help` exit `0` (`0` panic); `ragflow-server` `running` đúng Image SHA `84f8dc15d0a3...`; 5 dịch vụ phụ trợ `healthy`; `GET http://localhost:3060/` `200`, `GET /api/v1/system/ping` `200 pong`; `0` lỗi startup/migration/panic (`RETURN_EVIDENCE_BUNDLE_PACK1A.md` §3.2, §5.1–5.3; xác minh lại tại Tầng 1 & Tầng 2).
- **Recommendation:** None.

---

### Đối Chiếu OKR-1, OKR-2 và 4 Điều Khoản `Done when`

#### 1. Đối chiếu OKRs (`epic-pack-1a-rfx1-foundation.md:29-33`)

| OKR | Measure | Mức đạt thực tế | Bằng chứng đối chiếu |
| --- | --- | --- | --- |
| **OKR-1** | RFX-1 migration safety & extension seam isolation | **Excellent** ✅ | `0` custom file `v000*.go` (`audit_upstream_delta.ps1` = `0`); `router.go` (`+2/-35`, 1 dòng hook) & `agent_routes.go` (`+2/-4`, 1 dòng hook) giảm ròng xâm lấn; đủ 5 config FE gồm `tailwind.config.js` & `.storybook/main.ts`; `157/157` Go packages + `10/10` TEA tests + `5/5` Jest `src/ext` + `oxfmt`/`oxlint` PASS `100%`. |
| **OKR-2** | Live Docker `:3060` & MySQL `:3066` M1 verification | **Excellent** ✅ | Backup MySQL `989,690B` trước deploy; Docker `:3060` `Up`/`200` + `--help` exit `0`; live MySQL `:3066` có đủ `custom_schema_version` (`rfx02_001..003`), `external_document_sync_map` (`idx_ext_doc_sync_key`), giữ `database_version = 2`; nộp nguyên văn `RETURN_EVIDENCE_BUNDLE_PACK1A.md` đủ 4 mục + mục 5 sống. |

#### 2. Đối chiếu 4 Điều khoản `Done when` (`epic-pack-1a-rfx1-foundation.md:62-67`)

| # | Điều khoản `Done when` | Trạng thái | Đối soát bằng chứng & minh bạch phạm vi |
| --- | --- | --- | --- |
| 1 | `audit_upstream_delta.ps1 -SkipFetch` báo `0` vi phạm `RFX-02`, đúng 1 dòng hook `router.go`, 0 logic `PACK-1B` | ✅ **MET** | `RFX-02 custom slot violations : 0`; `internal/router/router.go:697` & `internal/router/agent_routes.go:95`; `0` tệp `.py`; `0` tệp `PACK-1B`; `UPSERT_API` trả `404` cả unit lẫn live `:3060`. |
| 2 | Full Go unit suite (`./build.sh --test ./internal/...`), `--help` exit `0`, và Frontend (`oxfmt`, `lint`, `type-check`, `test`, `build`) PASS 100% | ✅ **MET (phạm vi PACK-1A)** · ⚠️ *ghi nhận minh bạch baseline tiền nhiệm `web/`* | Go CGO `157/157` unique packages PASS, `--help` exit `0`; FE `7/7` tệp PACK-1A PASS `100%` (`0` lỗi `oxfmt`/`oxlint`/`tsc`, `5/5` Jest tests PASS, `100%` coverage `src/ext/index.ts`, `vite build` exit `0`). Minh bạch ghi nhận baseline tiền nhiệm ngoài phạm vi PACK-1A của `web/`: `68` lỗi `tsc --noEmit` trên 40 file và `23/312` Jest suites FAIL (`RETURN_EVIDENCE_BUNDLE_PACK1A.md` §4.3, §4.4.2, §6). |
| 3 | Backup live MySQL `rag_flow`, rebuild & deploy `:3060`, `GET /` `200`, live MySQL `:3066` có đủ 2 bảng mới + `failover_from_model_id` + `database_version = 2` | ✅ **MET** | `.bmad-loop/cache/backup_pre_pack1a.sql` (`989,690B`); `ragflow-server` `running` đúng SHA `84f8dc15d0a3...`; `GET /` `200`; MySQL `:3066` xác nhận đủ 2 bảng, 3 index, `failover_from_model_id`, `database_version = 0,1,2`. |
| 4 | `RETURN_EVIDENCE_BUNDLE_PACK1A.md` nộp đủ nguyên văn 4 mục + bằng chứng sống `:3060` / `:3066` | ✅ **MET** | 1,291 dòng nguyên văn đủ Mục 1..6, `SECRET_LEAKS=0`. |

---

### Gap Analysis

- **Critical Gaps (P0):** `0` gaps found (`9/9` P0 criteria đạt `FULL`).
- **High Priority Gaps (P1):** `0` gaps found (`4/4` P1 criteria đạt `FULL`).
- **Medium Priority Gaps (P2):** `0` gaps found.
- **Low Priority Gaps (P3):** `0` gaps found.
- **Considered and Rejected Evidence:** `0` (`rejected_evidence = []`). Mọi test được ánh xạ đều chứa explicit assertions trực tiếp chứng minh hành vi; 3 test upstream không gọi `r.Setup`/`RegisterAgentRoutes` (`internal/router/router_test.go:99`, `internal/router/agent_routes_test.go:92`, `internal/router/agent_routes_test.go:117`) được chủ động loại khỏi tập ánh xạ PACK-1A để tránh làm phồng số liệu.

---

### Coverage Heuristics Findings

- **Endpoint Coverage Gaps:** `0` — Cả `25/25` tuyến custom trong `internal/router/custom_routes.go` đều có API test gọi trực tiếp `engine.ServeHTTP` + assert status/handler/middleware, kèm 3 negative probes `PACK-1B`.
- **Auth/Authz Negative-Path Coverage:** `present` — Đầy đủ kiểm thử từ chối không token (`401` cho 19 tuyến v1 + 4 tuyến agent, `200 code=102` cho 2 tuyến beta-auth, bảo toàn `AuthMiddleware`/`BetaAuthMiddleware`/`MCPDynamicAuthMiddleware`).
- **Error-Path Coverage:** `present` — Đầy đủ kiểm thử nhánh lỗi (cancelled context, duplicate composite unique key, wrong HTTP verbs → JSON `404`, `nil` DB/ctx/router/handler safety, `sync_logs` mồ côi).
- **UI Journey Coverage:** `not_applicable` (formal requirements oracle; 0 thay đổi UI trong PACK-1A).
- **UI State Coverage:** `not_applicable` (formal requirements oracle; 0 thay đổi UI trong PACK-1A).

---

### Quality Assessment

- **BLOCKER Issues:** `0`
- **WARNING Issues:** `0`
- **INFO Issues:** `1` — `web/src/ext/__tests__/ext-seam-boundary.test.ts` đã xác minh lập trình `4/5` toolchain (`jest`, `tsconfig`, `tailwind`, `storybook`), còn `vite.config.ts` xác minh qua `vite build`; có thể thêm 1 assertion đọc `vite.config.ts` để khóa `5/5` trong cùng suite Jest.
- **Tests Passing Quality Gates:** **43/43 unique mapped tests (100%)** đáp ứng tiêu chuẩn `test-quality.md` (explicit assertions, deterministic, `0` hard waits, `0` skipped/fixme/only, tự dọn dẹp qua `t.TempDir()`/`t.Cleanup`, tất cả tệp `< 1,000` dòng và thời gian chạy `< 5s`/package).

---

### Duplicate Coverage Analysis

- **Acceptable Overlap (Defense in Depth):**
  - `REQ-01` & `REQ-02`: Unit SQLite tests (`ensure_test.go`) kết hợp cross-package startup integration (`startup_boundary_test.go`) và live MySQL `:3066` verification ✅
  - `REQ-03` & `REQ-04`: Gin router API tests (`custom_routes_test.go`, `custom_routes_boundary_test.go`, `router_test.go`, `agent_routes_test.go`) kết hợp live HTTP `:3060` smoke ✅
- **Unacceptable Duplication:** `None`.

---

### Coverage by Test Level

| Test Level | Unique Tests | Criteria Covered (Unique) | Notes |
| --- | ---: | ---: | --- |
| E2E | 0 | 0 | Không có thay đổi UI/E2E browser trong PACK-1A |
| API | 21 | 4 | Gin `httptest` (`custom_routes_test.go`, `custom_routes_boundary_test.go`, `router_test.go`, `agent_routes_test.go`) |
| Component | 0 | 0 | Không có UI component mới trong PACK-1A |
| Unit | 22 | 11 | Go SQLite/DryRun/migration/nil-safety (`ensure_test.go`, `startup_boundary_test.go`, `runner_test.go`, `custom_routes_test.go`, `agent_routes_test.go`) + Jest (`ext-alias.test.ts`, `ext-seam-boundary.test.ts`) |
| Live (`live-verification-results.json`) | 0 | 0 | Không dùng file manifest live riêng; bằng chứng chạy sống Docker `:3060` & MySQL `:3066` được trích dẫn kèm kiểm thử tự động |
| Other | 0 | 0 | — |
| **Total** | **43** *(trên 9 tệp)* | **13/13 criteria FULL** *(gồm `REQ-08` kiểm toán hồ sơ)* | `0` skipped, `0` fixme, `0` pending |

---

### Traceability Recommendations

#### Immediate Actions (Before PR Merge)
- Không có hành động chặn (`0` critical/high gaps).

#### Short-term Actions (Before M2 / PACK-1B)
1. **Xử lý nợ baseline `web/` tiền nhiệm** — Mở ticket riêng dọn 68 lỗi `tsc --noEmit` và 23/312 Jest suites tiền nhiệm ngoài phạm vi PACK-1A (hoặc áp dụng CI diff-ratchet) để cổng CI toàn repo `web/` xanh 100%.
2. **Bổ sung test `vite.config.ts` trong `ext-seam-boundary.test.ts`** — Khóa lập trình đủ 5/5 toolchain config ngay trong Jest.

#### Long-term Actions (Backlog)
1. **Duy trì chuẩn `bmad-tea-trace` & `bmad-tea-nfr` cho `PACK-1B`** — Khi triển khai các tính năng nghiệp vụ ở M2 (`UPSERT_API`, `MCP Fallback`, `429 Rate Limit`, `Wildcard Origin`, `withAgentEnforcedDocScope`), bổ sung đầy đủ API/Integration/Load tests tương ứng.

---

## PHASE 2: QUALITY GATE DECISION

**Gate Type:** `epic`
**Decision Mode:** `deterministic`

### Evidence Summary

#### Test Execution Results
- **Mapped Unique Automated Tests (PACK-1A):** `43/43` PASSED (`100%`), `0` failed, `0` skipped.
- **Full Go Backend Unit Suite (`./build.sh --test ./internal/...`):** `157/157` unique packages `ok` (`148.0s`), `0` failed, plus Tầng 1 re-run (`ext/schema`, `migration`, `router`, `deepdoc/native`) `100%` PASS.
- **Frontend PACK-1A Scope:** `7/7` `oxfmt` PASS, `oxlint src/ext` `0` warnings/`0` errors, `0` lỗi `tsc` trong phạm vi, `5/5` Jest tests trong `src/ext/__tests__/` PASS (`100%` coverage `src/ext/index.ts`), `vite build` PASS (`EXIT=0`).
- **Pre-existing Baseline Transparency (ngoài phạm vi PACK-1A):** Toàn repo `web/` còn `68` lỗi `tsc --noEmit` tiền nhiệm trên 40 file và `23/312` Jest suites tiền nhiệm FAIL.
- **Test Results Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` & `_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md`

#### Coverage Summary (from Phase 1)
- **P0 Criteria:** `9/9` FULL (`100%`) ✅
- **P1 Criteria:** `4/4` FULL (`100%`) ✅
- **P2/P3 Criteria:** `0/0` (`N/A`)
- **Overall Coverage:** `13/13` FULL (`100%`) ✅

#### Non-Functional Requirements (NFRs)
- **Security:** **PASS** ✅ (`3/3` PASS · `0` security issues)
- **Performance:** **PASS** ✅ (`2/2` PASS · key width `1660B < 3072B`, BuildKit CGO & startup `< 6s`, smoke latency `< 2ms`)
- **Reliability:** **PASS** ✅ (`3/3` PASS · idempotent schema, `0` RFX-02 violations, backup MySQL `989,690B`, Docker `:3060` healthy)
- **Maintainability:** **CONCERNS** ⚠️ (`2/3` PASS, `1/3` CONCERNS — 100% phạm vi PACK-1A PASS; duy nhất 1 advisory non-blocking ngoài phạm vi về baseline `web/` tiền nhiệm; `0` blockers)
- **NFR Source:** `_bmad-output/test-artifacts/nfr/nfr-assessment-epic-pack-1a-rfx1-foundation.md`

#### Flakiness Validation
- **Flaky Tests Detected:** `0` ✅ (`100%` ổn định qua các lượt chạy S1..S4, Tầng 1 TEA và kiểm chứng sống; không có burn-in loop 10 vòng chính thức ở M1 do không phát sinh UI E2E).

---

### Decision Criteria Evaluation

#### P0 Criteria (Must ALL Pass)

| Criterion | Threshold | Actual | Status |
| --- | --- | --- | --- |
| P0 Coverage | `100%` | `100%` (`9/9`) | ✅ PASS |
| P0 Test Pass Rate | `100%` | `100%` | ✅ PASS |
| Security Issues | `0` | `0` | ✅ PASS |
| Critical NFR Failures | `0` | `0` | ✅ PASS |
| Flaky Tests | `0` | `0` | ✅ PASS |

**P0 Evaluation:** ✅ ALL PASS

#### P1 Criteria (Required for PASS)

| Criterion | Threshold | Actual | Status |
| --- | --- | --- | --- |
| P1 Coverage | `>= 90%` (min `80%`) | `100%` (`4/4`) | ✅ PASS |
| P1 Test Pass Rate | `>= 95%` | `100%` | ✅ PASS |
| Overall Test Pass Rate (PACK-1A scope) | `>= 95%` | `100%` | ✅ PASS |
| Overall Coverage | `>= 80%` | `100%` (`13/13`) | ✅ PASS |

**P1 Evaluation:** ✅ ALL PASS

---

### GATE DECISION: PASS ✅

### Rationale

Toàn bộ ngưỡng cổng tất định (`gate_policy`: `p0_required=100%`, `p1_target=90%`, `p1_minimum=80%`, `overall_minimum=80%`) đều đạt **100%** trên `13/13` tiêu chí chính thức (`9/9` P0 và `4/4` P1 đạt `FULL` với bằng chứng thực thi hành vi thật, `0` critical/high gaps, `0` rejected evidence, `0` skipped tests). Toàn bộ 3 miền NFR cốt lõi (`Security`, `Performance`, `Reliability`) đạt **PASS**, `0` blockers, `0` lỗ hổng bảo mật hay rò rỉ bí mật, và bản triển khai sống Docker Desktop `:3060` + live MySQL `:3066` xác nhận đầy đủ 2 bảng mới + `database_version = 2` + `RFX-02 violations = 0`. Miền `Maintainability` ghi nhận 1 advisory `CONCERNS` không chặn liên quan đến nợ baseline tiền nhiệm của `web/` (68 lỗi `tsc` và 23/312 Jest suites ngoài phạm vi PACK-1A) đã được tách bạch minh bạch làm hạng mục theo dõi hậu M1.

---

### Gate Recommendations (PASS ✅)

1. **Chuyển tiếp sang `retro-auditor-pack1a` (Tầng 3 Retrospective)** để đóng gói và xác nhận mở cổng Mốc `M1` sang `PACK-1B`.
2. **Duy trì giám sát log `ragflow-server`** và mở ticket riêng dọn nợ baseline `web/` trước khi khóa CI gate toàn repo ở Mốc `M2`.

---

## Integrated YAML Snippet (CI/CD)

```yaml
traceability_and_gate:
  traceability:
    epic_id: "epic-pack-1a-rfx1-foundation"
    commit_sha: "63ee350768be206d6e2bad2b9142eab7fa483f78"
    date: "2026-12-29"
    coverage:
      overall: 100%
      p0: 100%
      p1: 100%
      p2: N/A
      p3: N/A
    gaps:
      critical: 0
      high: 0
      medium: 0
      low: 0
    quality:
      passing_tests: 43
      total_tests: 43
      blocker_issues: 0
      warning_issues: 0
    recommendations:
      - "Mở ticket dọn nợ baseline web/ tiền nhiệm (68 lỗi tsc, 23/312 Jest suites ngoài phạm vi PACK-1A) hoặc bật CI diff-ratchet."
      - "Bổ sung kiểm tra vite.config.ts alias precedence vào web/src/ext/__tests__/ext-seam-boundary.test.ts."
  gate_decision:
    decision: "PASS"
    gate_type: "epic"
    decision_mode: "deterministic"
    criteria:
      p0_coverage: 100%
      p0_pass_rate: 100%
      p1_coverage: 100%
      p1_pass_rate: 100%
      overall_pass_rate: 100%
      overall_coverage: 100%
      security_issues: 0
      critical_nfrs_fail: 0
      flaky_tests: 0
    thresholds:
      min_p0_coverage: 100
      min_p0_pass_rate: 100
      min_p1_coverage: 90
      min_p1_minimum: 80
      min_overall_coverage: 80
    evidence:
      test_results: "_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md"
      live_bundle: "_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md"
      traceability: "_bmad-output/test-artifacts/trace/traceability-matrix-epic-pack-1a-rfx1-foundation.md"
      nfr_assessment: "_bmad-output/test-artifacts/nfr/nfr-assessment-epic-pack-1a-rfx1-foundation.md"
      e2e_summary_json: "_bmad-output/test-artifacts/trace/e2e-trace-summary-epic-pack-1a-rfx1-foundation.json"
      gate_decision_json: "_bmad-output/test-artifacts/trace/gate-decision-epic-pack-1a-rfx1-foundation.json"
```

---

## Related Artifacts

- **Epic File:** `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`
- **Return Evidence Bundle:** `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
- **Automation Summary (Tầng 1):** `_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md`
- **NFR Evidence Audit:** `_bmad-output/test-artifacts/nfr/nfr-assessment-epic-pack-1a-rfx1-foundation.md`
- **Machine-Readable Summary:** `_bmad-output/test-artifacts/trace/e2e-trace-summary-epic-pack-1a-rfx1-foundation.json`
- **Gate Decision JSON:** `_bmad-output/test-artifacts/trace/gate-decision-epic-pack-1a-rfx1-foundation.json`

---

## Sign-Off

```text
🚨 GATE DECISION: PASS

📊 Coverage Analysis:
- P0 Coverage: 100% (Required: 100%) → MET
- P1 Coverage: 100% (PASS target: 90%, minimum: 80%) → MET
- Overall Coverage: 100% (Minimum: 80%) → MET

✅ Decision Rationale:
P0 coverage is 100% (9/9), P1 coverage is 100% (4/4, target: 90%), and overall coverage is 100% (13/13, minimum: 80%). All 43 unique mapped automated tests and 157/157 Go CGO packages pass, live Docker :3060 and MySQL :3066 M1 gates are verified, and NFR audit reports 0 blockers (Security/Performance/Reliability PASS; Maintainability CONCERNS solely due to pre-existing web/ baseline debt outside PACK-1A scope).

⚠️ Critical Gaps: 0 (P0 criteria below FULL coverage)

📝 Recommended Actions:
1. Chuyển sang Tầng 3 Retrospective (retro-auditor-pack1a) để khép Epic PACK-1A và mở cổng M1.
2. Lập ticket dọn nợ baseline web/ tiền nhiệm (68 lỗi tsc, 23/312 Jest suites ngoài phạm vi PACK-1A).
3. Bổ sung kiểm tra vite.config.ts alias precedence vào web/src/ext/__tests__/ext-seam-boundary.test.ts.

📂 Full Report: _bmad-output/test-artifacts/trace/traceability-matrix-epic-pack-1a-rfx1-foundation.md

✅ GATE: PASS - Release approved for Milestone M1, coverage meets standards
```

**Generated:** `2026-12-29`
**Workflow:** `bmad-tea-trace` (Create mode, non-interactive)
