---
runScope: 'epic'
runKey: 'epic-pack-1a-rfx1-foundation'
workflowStatus: 'completed'
stepsCompleted:
  - 'step-01-load-context'
  - 'step-02-define-thresholds'
  - 'step-03-gather-evidence'
  - 'step-04-evaluate-and-score'
  - 'step-04e-aggregate-nfr'
  - 'step-05-generate-report'
lastStep: 'step-05-generate-report'
lastSaved: '2026-12-29'
workflowType: 'testarch-nfr-assess'
inputDocuments:
  - 'AGENTS.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-ext-schema-version-and-sync-map.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-custom-routes-thin-seam.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-web-ext-alias-and-dead-code-check.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-live-docker-m1-and-return-evidence.md'
  - '_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md'
  - '_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md'
  - 'docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md'
  - '_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md'
  - '_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md'
  - '.agents/skills/bmod-tea/knowledge/adr-quality-readiness-checklist.md'
  - '.agents/skills/bmod-tea/knowledge/nfr-criteria.md'
  - '.agents/skills/bmod-tea/knowledge/ci-burn-in.md'
  - '.agents/skills/bmod-tea/knowledge/test-quality.md'
  - '.agents/skills/bmod-tea/knowledge/error-handling.md'
---

# Kiểm Toán Bằng Chứng NFR (NFR Evidence Audit) — `epic-pack-1a-rfx1-foundation` (`PACK-1A · Mốc M1`)

**Ngày kiểm toán:** `2026-12-29`
**Phạm vi (`runScope` / `runKey`):** `epic` / `epic-pack-1a-rfx1-foundation` (`PACK-1A RFX-1 Foundation & Live Docker M1`)
**Commit đóng băng kiểm toán:** `63ee350768be206d6e2bad2b9142eab7fa483f78` (`feat/connect-to-atlas`)
**Chế độ điều phối:** `sequential` (4 miền NFR tuần tự, không tạo worker phụ)
**Trạng thái tổng thể (Overall Status):** **CONCERNS** ⚠️ *(0 blockers · 0 lỗi trong phạm vi PACK-1A · 1 advisory trung bình từ baseline tiền nhiệm `web/` ngoài phạm vi PACK-1A)*

---

> **Ghi chú phạm vi kiểm toán:** Báo cáo này đánh giá các bằng chứng triển khai & thực thi thực tế đã có cho tiểu gói dọn móng `PACK-1A` (Mốc `M1`, thuần backend/config seam, 0 thay đổi UI trình duyệt nên không chạy Playwright browser trace). Các tài liệu đặc tả/yêu cầu chỉ được dùng làm `Threshold Source` và tuyệt đối không được tính làm bằng chứng triển khai (`Evidence`). Các NFR của `PACK-1B` (Mốc `M2`: `Rate Limit 429`, `Wildcard Origin *.qltn.vn`, `withAgentEnforcedDocScope`, `MCP 401/503/10s fallback`, `UPSERT_API` runtime load SLO) được ghi nhận tách bạch tại mục Recorded-Only / ngoài phạm vi M1.

## Executive Summary

**Kết quả đánh giá (`declared_nfr_criteria`):** **10 PASS, 1 CONCERNS, 0 FAIL** trên tổng số **11 tiêu chí NFR được khai báo** thuộc 4 miền tự động:

- **Security:** **PASS** ✅ (`3/3` PASS · Risk: `LOW`)
- **Performance:** **PASS** ✅ (`2/2` PASS · Risk: `LOW`)
- **Reliability:** **PASS** ✅ (`3/3` PASS · Risk: `LOW`)
- **Maintainability:** **CONCERNS** ⚠️ (`2/3` PASS, `1/3` CONCERNS · Risk: `MEDIUM` — chỉ do baseline tiền nhiệm `web/` ngoài phạm vi PACK-1A có 68 lỗi `tsc` và 23/312 Jest suites FAIL)

**Blockers:** **0** (`blockers: false` — 0 lỗi P0/Security/Reliability/Schema trong phạm vi PACK-1A).

**High Priority Issues:** **0**

**Medium Priority Issues (Advisory ngoài phạm vi PACK-1A):** **1** — Baseline `web/` tiền nhiệm khiến lệnh toàn repo `npm run type-check` (`EXIT=2`, 68 lỗi trên 40 file ngoài phạm vi) và `npm run test` (`EXIT=1`, 23/312 suites FAIL ngoài phạm vi) không xanh toàn phần, dù **100% 7 tệp `PACK-1A` đạt 0 lỗi** (`oxfmt`/`oxlint`/`tsc`), `100%` coverage trên `web/src/ext/index.ts` và `vite build` PASS (`EXIT=0`).

**Khuyến nghị tổng thể:** Đủ điều kiện mở cổng Mốc `M1` (`PACK-1A` → `PACK-1B`) về mặt NFR; ghi nhận khoản nợ baseline `web/` thành hạng mục theo dõi độc lập để tránh che khuất lỗi hồi quy khi bật CI gate toàn repo.

---

## Security Assessment

**Domain Status:** **PASS** ✅ (`3/3` PASS, `0` CONCERNS, `0` FAIL · Risk Level: `LOW`)

### Bảo toàn Middleware Xác Thực, Toggle & CORS trên 25 Tuyến Custom và Chặn Rò `PACK-1B`

- **Criterion ID:** `security-custom-routes-auth-and-middleware-preservation`
- **Status:** **PASS** ✅
- **Threshold:** `100%` 25 tuyến custom (`2` beta-auth + `19` v1 + `4` agent) giữ nguyên `BetaAuthMiddleware`/`AuthMiddleware`, đúng 4 `Toggle*` (`ToggleChat`, `ToggleDataset`, `ToggleFile`, `ToggleModel`) và `CORSMiddleware`; `100%` 8 tuyến lõi `MCPDynamicAuthMiddleware` nguyên vẹn; `0` endpoint `PACK-1B` (`GET`/`PUT`/`DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key`) bị lộ (trả JSON `404`).
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-custom-routes-thin-seam.md`
- **Actual:** Đạt `25/25` tuyến custom đúng handler/middleware, `8/8` tuyến lõi giữ `MCPDynamicAuthMiddleware`, `3/3` động từ `UPSERT_API` trả JSON `404`, và `6/6` smoke route sống trên `:3060` giữ đúng `401` / `200 code=102` + `2/2` probe `UPSERT_API` trả `404`.
- **Evidence:**
  - `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
    - **Supports:** Mục 5.5 xác nhận live trên `http://localhost:3060`: 5 tuyến v1/agent custom trả `401 Unauthorized` (`X-Api-Source: go`), tuyến beta-auth chatbot feedback trả `200` + `code=102`, và `PUT`/`DELETE` `UPSERT_API` trả `404 Not Found`.
  - `_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md`
    - **Supports:** Xác nhận thực thi `ok ragflow/internal/router 0.052s` (`0` failed, `0` skipped) qua Docker BuildKit CGO.
  - `internal/router/custom_routes.go`
    - **Supports:** Khai báo tập trung 21 tuyến `registerCustomRoutes` (2 beta-auth + 19 v1 gắn `ToggleChat`/`ToggleDataset`/`ToggleFile`/`ToggleModel`) và 4 tuyến `registerCustomAgentRoutes`, không đăng ký bất kỳ tuyến `PACK-1B` nào.
  - `internal/router/custom_routes_boundary_test.go`
    - **Supports:** `TestCustomRoutesWrongMethodsAndPack1BReturnJSON404` và `TestCustomRoutesCORSAndAuthHeadersStayIntact` xác nhận JSON `404` cho 6 sai HTTP verb & 3 động từ `UPSERT_API`, cùng `OPTIONS` `204` + header `Access-Control-Allow-Origin` trên cả nhóm v1 và beta-auth.
  - `internal/router/custom_routes_test.go`
    - **Supports:** `TestCustomBetaAuthRoutesRegistered`, `TestCustomV1RoutesRegisteredWithAuthAndToggleMiddleware`, `TestCustomAgentRoutesRegistered`, và `TestPack1BUpsertAPINotRegisteredAndUpstreamRoutesPreserved` xác nhận 25 tuyến custom đúng chuỗi middleware/độ dài `Toggle*`, 8 tuyến lõi giữ `MCPDynamicAuthMiddleware`, và `PUT`/`DELETE` `UPSERT_API` trả `404`.
- **Findings:** Tách thin-seam `custom_routes.go` bảo toàn tuyệt đối ranh giới bảo mật xác thực, phân quyền nhóm chức năng và CORS; không có lộ lọt endpoint `PACK-1B`.

### Ràng Buộc Tham Số GORM Tường Minh (`Where("id = ?", id)`) Chống Lỗi Raw SQL WHERE

- **Criterion ID:** `security-gorm-explicit-parameter-binding`
- **Status:** **PASS** ✅
- **Threshold:** `100%` truy vấn GORM trên khóa chuỗi (`id`, khóa tổng hợp 3 cột) dùng binding tường minh (`WHERE id = ?`), `0` bare string ID truyền vào tham số thứ 2 của `Take`/`First` (bẫy GORM v1.25.7 gây lỗi MySQL 1054 / chèn SQL thô).
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`
- **Actual:** `100%` truy vấn mới dùng `Where("id = ?", id)` / `Where("dataset_id = ? AND source_namespace = ? AND source_key = ?", ...)`, được chứng minh qua SQL `DryRun` trên cả SQLite và MySQL dialector với UUID chuỗi `"88b17c7a-..."` nằm trong `Statement.Vars`, không xuất hiện thô trong câu SQL.
- **Evidence:**
  - `_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md`
    - **Supports:** Xác nhận thực thi `ok ragflow/internal/ext/schema 1.441s` (`0` failed, `0` skipped) qua Docker BuildKit CGO.
  - `internal/ext/schema/ensure.go`
    - **Supports:** Hàm `queryCustomSchemaVersionByID` sử dụng `db.Where("id = ?", id).Take(dst)` và `repairUpstreamV000002SyncLogIdentity` sử dụng `Where("id = ? AND summary = ?", ...)`, cùng `statement.Quote("user")` chuẩn hóa định danh bảng.
  - `internal/ext/schema/ensure_test.go`
    - **Supports:** `TestExplicitStringIDBindingDryRun` và `TestMySQLDialectorDryRunExplicitBindingAndOnConflict` kiểm chứng SQL sinh ra ở chế độ `DryRun` chứa `WHERE id = ?`, tách UUID chuỗi vào `Statement.Vars`, và sinh `ON DUPLICATE KEY UPDATE` đúng chuẩn MySQL.
- **Findings:** Loại trừ triệt để nguy cơ raw-WHERE injection và lỗi MySQL 1054 trên cả hai engine SQLite và MySQL.

### Vệ Sinh Bí Mật (Secret Hygiene) & Che Giấu Thông Tin `portainer.env`

- **Criterion ID:** `security-secret-hygiene-and-env-redaction`
- **Status:** **PASS** ✅
- **Threshold:** `0` giá trị bí mật từ `portainer.env` (`PASSWORD`/`SECRET`/`TOKEN`/`KEY`) bị lộ trong toàn bộ diff & hồ sơ PACK-1A (`53189192a..63ee35076`); `0` thay đổi ngoài phép đối với `portainer.env` và `portainer-stack.yaml`; mọi lệnh CLI DB trong báo cáo dùng `<REDACTED>`.
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-live-docker-m1-and-return-evidence.md`
- **Actual:** `0` rò rỉ bí mật khi đối chiếu toàn bộ 9 giá trị khóa nhạy cảm (`>= 6` ký tự) từ `portainer.env` trên cả 24 tệp thuộc dải commit `53189192a..63ee35076`; `portainer.env` và `portainer-stack.yaml` nguyên trạng 100%.
- **Evidence:**
  - `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
    - **Supports:** Mục 5.1 & 5.4 che hoàn toàn `MYSQL_PWD="<REDACTED>"`; Mục 2.1 & 2.3 xác nhận `portainer.env` và `portainer-stack.yaml` không bị chỉnh sửa.
  - `_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md`
    - **Supports:** Mục 3 ghi nhận kết quả quét tự động `SECRET_LEAKS=0` trên hồ sơ bàn giao (đã tái xác minh độc lập `SECRETS_CHECKED=9, FILES_SCANNED=24, LEAKS=0` tại commit đóng băng `63ee35076`).
- **Findings:** Tuân thủ tuyệt đối kỷ luật bảo mật secret trong repo và tài liệu bàn giao.

---

## Performance Assessment

**Domain Status:** **PASS** ✅ (`2/2` PASS, `0` CONCERNS, `0` FAIL · Risk Level: `LOW`)

### Bề Rộng Khóa Composite Unique Index MySQL `utf8mb4` (`<= 1660B < 3072B`)

- **Criterion ID:** `performance-innodb-utf8mb4-index-key-width`
- **Status:** **PASS** ✅
- **Threshold:** Tổng độ rộng khóa `idx_ext_doc_sync_key` trên `(dataset_id, source_namespace, source_key)` dưới mã hóa `utf8mb4` (4 bytes/ký tự) phải `<= 1660B` và nhỏ hơn ngưỡng InnoDB `3072B`, không phát sinh lỗi tạo chỉ mục và có đủ 2 secondary lookup index (`idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`) cho truy vấn đảo ngược.
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-ext-schema-version-and-sync-map.md`
- **Actual:** `(64 + 96 + 255) × 4 = 1660 bytes` (`54.0%` giới hạn InnoDB `3072B`); tạo thành công trên live MySQL 8.0.40 `:3066` (`utf8mb4_unicode_ci`) cùng đủ 3 BTREE index.
- **Evidence:**
  - `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
    - **Supports:** Mục 5.4.3 & 5.4.4 (`SHOW CREATE TABLE` & `SHOW INDEX` trên live MySQL `:3066`) xác nhận `UNIQUE KEY idx_ext_doc_sync_key (dataset_id, source_namespace, source_key)` kiểu `varchar(64)/varchar(96)/varchar(255) utf8mb4_unicode_ci`, cùng 2 index BTREE `idx_ext_doc_sync_doc` và `idx_ext_doc_sync_conn`.
  - `internal/ext/schema/ensure_test.go`
    - **Supports:** `TestCustomSchemaMetadataKeyWidthAndNoBareUnique` kiểm chứng toán học `utf8mb4Bytes <= 1660 && < 3072`, và `TestMySQLDialectorDryRunExplicitBindingAndOnConflict` xác nhận `DataTypeOf` khớp `varchar(64)`, `varchar(96)`, `varchar(255)`.
  - `internal/ext/schema/models.go`
    - **Supports:** Định nghĩa struct `ExternalDocumentSyncMap` khóa tường minh `size:64`, `size:96`, `size:255` trên `uniqueIndex:idx_ext_doc_sync_key,priority:1..3` và index `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`.
- **Findings:** Khóa chỉ mục tổng hợp vừa đảm bảo an toàn InnoDB dài hạn (dư `1,412B` biên an toàn), vừa có đủ lookup index tránh full-table scan khi `PACK-1B` tra cứu theo `document_id` hoặc `connector_id`.

### Hiệu Năng Build/Test Go CGO BuildKit, Production Bundle FE & Thời Gian Khởi Động Sống `:3060`

- **Criterion ID:** `performance-buildkit-cgo-test-and-live-startup-responsiveness`
- **Status:** **PASS** ✅
- **Threshold:** BuildKit CGO cache mounts (`ragflow_gomod`, `ragflow_gobuild`, `ragflow_native_libs`) thực thi ổn định toàn bộ `./build.sh --test ./internal/...` và build production Docker image; Frontend `vite build --mode production` thành công; server sống `:3060` khởi động sẵn sàng phục vụ HTTP và các smoke route custom phản hồi nhanh, ổn định.
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`
- **Actual:** Full 157 Go packages CGO unit suite hoàn tất trong `148.0s` (`ext/schema 0.779s`, `router 0.231s`, `migration 4.801s`); image `dungnt118/freepbx:ragflow` (`1.27GB`) build xanh; `vite build` hoàn tất trong `2m 28s` (`13,685` modules); container `ragflow-server` sẵn sàng sau `6s` (`GET /api/v1/system/ping` latency `0.018ms`, 6 smoke custom routes latency `0.02ms–1.09ms`).
- **Evidence:**
  - `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
    - **Supports:** Mục 3.1 ghi nhận toàn bộ 157 Go packages CGO unit test hoàn tất trong `148.0s`; Mục 4.5 ghi nhận `vite build` xong trong `2m 28s`; Mục 5.2–5.3 ghi nhận build image thành công, container ready sau `6s` và độ trễ HTTP smoke từ `0.0000179s` đến `0.0010882s`.
  - `_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md`
    - **Supports:** Mục 2.2 ghi nhận chạy lại gói Go CGO mở rộng qua BuildKit nhanh gọn (`ext/schema 1.441s`, `migration 3.066s`, `router 0.052s`, `deepdoc/native 0.005s`).
- **Findings:** Pipeline BuildKit CGO cache mounts hoạt động hiệu quả, độ trễ khởi động và định tuyến sống dưới `2ms`. Lưu ý cảnh báo chunk `> 1,000 kB` trong `vite build` (`mermaid`, `antv`, `jsoneditor`, `@js-preview`) là cảnh báo tiền nhiệm từ thư viện lõi, không do `web/src/ext/index.ts` (22 dòng).

---

## Reliability Assessment

**Domain Status:** **PASS** ✅ (`3/3` PASS, `0` CONCERNS, `0` FAIL · Risk Level: `LOW`)

### Tính Lũy Đẳng Schema `RFX-02`, Bảo Toàn `v000002` & Chống Lỗi MySQL 1091

- **Criterion ID:** `reliability-idempotent-schema-and-zero-migration-collision`
- **Status:** **PASS** ✅
- **Threshold:** `0` custom file trong `internal/migration/v000*.go` (`RFX-02`); `EnsureCustomSchema` gọi lại nhiều lần sau `migration.Migrate` trả `nil`, không đổi `applied_at` và không làm sai lệch `database_version = [0, 1, 2]`; `0` bare `unique` tag (tránh MySQL 1091); xử lý an toàn `nil` DB/`nil` ctx, truyền lỗi khi context bị hủy, hội tụ bảng thiếu cột mà không mất dữ liệu cũ, và xử lý `sync_logs` mồ côi không lỗi.
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`
- **Actual:** `0` vi phạm `RFX-02`; 14/14 unit & startup-boundary test trong `internal/ext/schema` + 3/3 test trong `internal/migration` PASS; live MySQL `:3066` xác nhận đủ 3 dòng `rfx02_001..003`, 10 cột + 3 index trên `external_document_sync_map`, giữ nguyên `llm_usage_log.failover_from_model_id` và `database_version = 0, 1, 2`.
- **Evidence:**
  - `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
    - **Supports:** Mục 1.1 (`RFX-02 custom slot violations : 0`, `[OK] Zero migration ID collisions.`) và Mục 5.4 xác nhận live MySQL `:3066` có đủ 2 bảng mới, 3 bản ghi `rfx02_001..003`, cột `failover_from_model_id` và `database_version = [0, 1, 2]`.
  - `internal/ext/schema/ensure.go`
    - **Supports:** Bảo vệ `db == nil`, chuẩn hóa `ctx == nil`, cơ chế `HasTable`/`HasColumn`/`HasIndex` + fallback kiểm tra tồn tại khi race create, `clause.OnConflict{DoNothing: true}`, và `COALESCE` bảo toàn cột danh tính `sync_logs` đã có.
  - `internal/ext/schema/ensure_test.go`
    - **Supports:** 11 test cases kiểm chứng idempotent 2–3 vòng, hội tụ từ `partialExternalDocumentSyncMap` không mất dòng cũ, `field.Unique == false` (chống MySQL 1091), `nil` DB/ctx, và truyền lỗi `cancelled context`.
  - `internal/ext/schema/startup_boundary_test.go`
    - **Supports:** `TestStartupMigrationThenEnsureCustomSchemaBoundary` chạy chuỗi khởi động thật `migration.NeedsMigration -> migration.Migrate -> extschema.EnsureCustomSchema -> restart` khẳng định `database_version = [0, 1, 2]` & `applied_at` bất biến; `TestEnsureCustomSchemaRepairPreservesCapturedIdentityAndHandlesOrphans` xác nhận bảo toàn `COALESCE` và xử lý bản ghi mồ côi `NULL` sạch.
- **Findings:** Rủi ro `init()` panic trùng slot `v000002` và rủi ro MySQL 1091 khi khởi động lại đã bị triệt tiêu hoàn toàn bằng cả bằng chứng test tự động lẫn thực chứng live MySQL 8.0.40.

### Sao Lưu MySQL Trước Deploy (`INV-5`) & Sức Khỏe Khởi Động Sống Docker `:3060`

- **Criterion ID:** `reliability-pre-deploy-mysql-backup-and-docker-startup-health`
- **Status:** **PASS** ✅
- **Threshold:** Bản sao lưu `mysqldump` của live DB `rag_flow` tồn tại, không rỗng và có `-- Dump completed` trước thời điểm deploy; `/ragflow/bin/ragflow_server --help` thoát `0` (`0` panic); toàn bộ 6 dịch vụ Docker (`ragflow-server`, `mysql`, `es01`, `kvrocks`, `minio`, `nats`) ở trạng thái `Up`/`healthy`; `GET http://localhost:3060/` trả `200` và `GET /api/v1/system/ping` trả `200 pong`; `0` lỗi startup/migration/panic trong container logs.
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`
- **Actual:** File `.bmad-loop/cache/backup_pre_pack1a.sql` (`989,690` bytes, SHA-256 `3569339D...`, `-- Dump completed on 2026-12-29 23:06:48`) hoàn tất trước deploy (`23:25:37`); `--help` exit `0`; `ragflow-server` đang `running` đúng Image SHA `sha256:84f8dc15d0a3...`, 5 dịch vụ phụ trợ `healthy`; `GET /` `200`, `ping` `200 pong`; `0` lỗi startup/migration/panic (chỉ có log cảnh báo tiền nhiệm của 1 tài khoản `wecom` thiếu `secret` ngoài phạm vi PACK-1A).
- **Evidence:**
  - `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
    - **Supports:** Mục 3.2 (`--help` exit `0`), Mục 5.1 (backup MySQL `989,690` bytes), Mục 5.3 (`docker compose ps`, `docker inspect` khớp Image SHA, `docker logs --tail 60`, `GET /` `200`).
  - `_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md`
    - **Supports:** Mục 3 tái kiểm chứng độc lập tệp backup, trạng thái 6 container, khớp Image SHA, HTTP `:3060` và log sạch lỗi migration/startup (đã đối chiếu lại trực tiếp tại commit đóng băng `63ee35076`: `ragflow-server running`, `ROOT=200`, `PING=200 pong`, `backup_pre_pack1a.sql = 989690 bytes`).
- **Findings:** Kỷ luật an toàn triển khai (`backup → test → build → --help → deploy → live verify`) được tuân thủ 100%, không có dấu hiệu crash/restart loop.

### An Toàn Con Trỏ `nil` & Chống Xung Đột Định Tuyến Gin khi Tách Seam

- **Criterion ID:** `reliability-router-nil-safety-and-zero-route-collision`
- **Status:** **PASS** ✅
- **Threshold:** `registerCustomRoutes` và `registerCustomAgentRoutes` không panic khi nhận receiver/group/handler `nil`; `0` cặp `(Method, Path)` bị đăng ký trùng trên `engine.Routes()`; không xảy ra xung đột che khuất giữa static custom routes và parameterized core routes.
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-custom-routes-thin-seam.md`
- **Actual:** `0` panic trên toàn bộ tổ hợp `nil`, `0` cặp `(Method, Path)` trùng lặp, `6/6` cặp static vs parameterized sibling phân giải đúng pattern và handler mong đợi.
- **Evidence:**
  - `internal/router/agent_routes_test.go`
    - **Supports:** `TestAgentRoutes_NilSafety` và `TestAgentRoutesRegistered` xác nhận an toàn `nil` và 15 tuyến agent lõi không bị hồi quy khi gọi hook `registerCustomAgentRoutes`.
  - `internal/router/custom_routes.go`
    - **Supports:** Guard đầy đủ `if r == nil`, `if apiBetaAuth != nil`, `if v1 == nil`, `if g == nil || h == nil`.
  - `internal/router/custom_routes_boundary_test.go`
    - **Supports:** `TestRouterSetupHasNoDuplicateMethodPathRoutesAndRegistersAll25CustomRoutes` và `TestCustomRoutesStaticVsParamSiblingPrecedence` chứng minh 0 trùng lặp định tuyến và 6 cặp static/param không che khuất nhau.
  - `internal/router/custom_routes_test.go`
    - **Supports:** `TestCustomRoutesNilSafety` kiểm chứng tất cả tổ hợp `nil` cho `registerCustomRoutes` và `registerCustomAgentRoutes` không gây panic.
- **Findings:** Mức độ an toàn runtime của lớp router seam đạt chuẩn cao, không tạo rủi ro panic lúc khởi tạo hay định tuyến nhầm.

---

## Maintainability Assessment

**Domain Status:** **CONCERNS** ⚠️ (`2/3` PASS, `1/3` CONCERNS, `0` FAIL · Risk Level: `MEDIUM` · Non-Blocking cho M1)

### Kỷ Luật Kiến Trúc `RFX-1` Thin-Seam, Go-Only, Apache-2.0 & Dọn Dead-Code

- **Criterion ID:** `maintainability-rfx1-thin-seam-and-upstream-delta`
- **Status:** **PASS** ✅
- **Threshold:** Đúng 1 dòng hook tại `internal/router/router.go` và 1 dòng tại `internal/router/agent_routes.go` kèm giảm ròng dòng chen lõi; `0` tệp `.py` mới; `100%` tệp nguồn/test mới có header Apache-2.0; `5/5` config Frontend đặt `@/ext` sau `@/ee` và trước `@`; `0` reference trong `web/src/` sản phẩm tới `mobile-bottom-nav.tsx`; `audit_upstream_delta.ps1 -SkipFetch` báo `0` vi phạm `RFX-02`.
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`
- **Actual:** `router.go` giảm ròng `-33` dòng (`+2/-35`, 1 dòng hook tại line 697); `agent_routes.go` giảm ròng `-2` dòng (`+2/-4`, 1 dòng hook tại line 95); `0` file `.py`; `10/10` file Go/TS mới mang đủ header Apache-2.0; `5/5` config FE giữ thứ tự `@/ee` → `@/ext` → `@`; `0` reference sản phẩm tới `mobile-bottom-nav.tsx`; `RFX-02 custom slot violations : 0`.
- **Evidence:**
  - `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
    - **Supports:** Mục 1.1 (`RFX-02 custom slot violations : 0`) và Mục 2.3–2.5 (`git diff --numstat`, diff hook `router.go`/`agent_routes.go`, `0` file `.py`, `0` logic `PACK-1B`).
  - `internal/router/agent_routes.go`
    - **Supports:** Chỉ còn đúng 1 dòng hook `registerCustomAgentRoutes(g, h)` tại dòng 95.
  - `internal/router/router.go`
    - **Supports:** Chỉ còn đúng 1 dòng hook `r.registerCustomRoutes(apiBetaAuth, v1)` tại dòng 697.
  - `web/.storybook/main.ts`
    - **Supports:** Hàm `webpackFinal` khai báo alias đúng thứ tự `@/ee` → `@/ext` → `@`.
  - `web/jest.config.ts`
    - **Supports:** `moduleNameMapper` đặt `^@/ee/(.*)$` → `^@/ext$` → `^@/ext/(.*)$` → `^@/(.*)$`.
  - `web/src/ext/__tests__/ext-seam-boundary.test.ts`
    - **Supports:** Kiểm chứng thực thi lập trình thứ tự ưu tiên trên 4 toolchain (Jest, TypeScript, Tailwind, Storybook `webpackFinal`) và xác nhận `mobile-bottom-nav.tsx` không tồn tại.
  - `web/src/ext/index.ts`
    - **Supports:** Entry point tối giản 22 dòng có header Apache-2.0 chuẩn, không trộn logic `PACK-1B`.
  - `web/tailwind.config.js`
    - **Supports:** Bổ sung `./src/ext/**/*.{ts,tsx}` ngay sau `./src/ee-stub/**/*.{ts,tsx}`.
  - `web/tsconfig.json`
    - **Supports:** `compilerOptions.paths` đặt `@/ee/*` → `@/ext` → `@/ext/*` → `@/*`.
  - `web/vite.config.ts`
    - **Supports:** `resolve.alias` đặt `@/ee` → `@/ext` → `@`.
- **Findings:** Kiến trúc `RFX-1` trong phạm vi PACK-1A đạt mức mẫu mực, trực tiếp cắt giảm xâm lấn lõi trên 2 tệp xương sống. *(Ghi chú bối cảnh repo: tỷ lệ xâm lấn tổng thể toàn nhánh fork từ các wave trước hiện là `78.2%` = `484/619` file theo `audit_upstream_delta.ps1`, thuộc lộ trình tái cấu trúc dài hạn `RFX-06`.)*

### Độ Phủ Kiểm Thử, Format & Lint trong Phạm Vi `PACK-1A`

- **Criterion ID:** `maintainability-scoped-test-coverage-and-code-quality`
- **Status:** **PASS** ✅
- **Threshold:** `100%` Go unit suite (`./build.sh --test ./internal/...`) PASS và `gofmt -l` `0` lỗi; `100%` tệp `PACK-1A` trong `web/` đạt `0` lỗi `oxfmt`, `oxlint`, `tsc --noEmit`, `100%` coverage trên `web/src/ext/index.ts`, toàn bộ test mới + cũ PASS (`0` skipped, `0` flaky), và `vite build` PASS.
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`
- **Actual:** `157/157` unique Go packages PASS (`0` FAIL), `gofmt -l` `0` file sai định dạng; `7/7` tệp `web/` thuộc PACK-1A PASS `oxfmt`, `oxlint src/ext` (`0` warnings, `0` errors), `0` lỗi `tsc`, `5/5` Jest tests trong `src/ext/__tests__/` PASS (`100%` Stmts/Branch/Funcs/Lines trên `src/ext/index.ts`), `vite build` exit `0`, và `10/10` bài test mở rộng Tầng 1 PASS `100%` (`0` skipped).
- **Evidence:**
  - `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
    - **Supports:** Mục 3.1 (`157/157` unique Go packages `ok`, `0` FAIL), Mục 4.1 (`oxfmt` `7/7` PASS), Mục 4.2 (`oxlint src/ext` `0 warnings, 0 errors`), Mục 4.4.1 (`ext-alias.test.ts` `2/2` PASS, `100%` Stmts/Branch/Funcs/Lines), Mục 4.5 (`vite build` exit `0`).
  - `_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md`
    - **Supports:** Mục 2.2 xác nhận `gofmt -l` sạch, `oxfmt`/`oxlint` PASS, `TSC_EXT_ERRORS=0`, `5/5` Jest tests PASS trong `src/ext/__tests__/`, và `10/10` test hành vi xuyên-story mới PASS `100%`.
  - `web/src/ext/__tests__/ext-alias.test.ts`
    - **Supports:** Kiểm chứng thực thi barrel/subpath import `@/ext` và `@/ee/utils/api-private` không hồi quy.
- **Findings:** Mọi tệp do `PACK-1A` tạo ra hoặc chỉnh sửa đều đạt chuẩn chất lượng cao nhất (`100%` pass, `0` lint/type/format error, `0` test bỏ qua).

### Độ Xanh Toàn Repo của Cổng CI Frontend (`web/` Pre-existing Baseline Debt)

- **Criterion ID:** `maintainability-web-ci-baseline-green-gate`
- **Status:** **CONCERNS** ⚠️ *(Pre-existing Baseline Debt ngoài phạm vi PACK-1A · Non-Blocking)*
- **Threshold:** Lệnh kiểm tra toàn repo Frontend `npm run type-check` (`tsc --noEmit`) và `npm run test` (full Jest suite) thoát `0` để làm cổng hồi quy tự động sạch cho CI/CD.
- **Threshold Source:** `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`
- **Actual:** Trong khi `0/68` lỗi `tsc` và `0/23` Jest suites thất bại thuộc `PACK-1A`, toàn bộ dự án `web/` vẫn tồn tại sẵn **68 lỗi `tsc --noEmit` tiền nhiệm** trên 40 file ngoài phạm vi (`src/components/dynamic-form.tsx`, `src/pages/next-search/*`, `src/pages/skills/types.ts`, `src/pages/user-setting/*`, `src/pages/agent/*`, `src/pages/dataflow-result/*`, v.v.) khiến `npm run type-check` thoát `EXIT=2`, và **23/312 Jest suites tiền nhiệm FAIL** (`50/2,106` tests thất bại) khiến `npm run test` thoát `EXIT=1`, kèm `498` cảnh báo `oxlint` tiền nhiệm.
- **Evidence:**
  - `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
    - **Supports:** Mục 4.2 (`498` warnings tiền nhiệm trên 1,900 files, `0` errors), Mục 4.3 (nguyên văn 68 lỗi `tsc --noEmit` tiền nhiệm, `EXIT=2`, `0` lỗi thuộc `PACK-1A`), Mục 4.4.2 (nguyên văn 23/312 Jest suites thất bại tiền nhiệm, `EXIT=1`), Mục 6 (bảng tách bạch phạm vi PACK-1A vs baseline tiền nhiệm).
  - `_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md`
    - **Supports:** Mục 4 xác nhận 68 lỗi `tsc` và 23/312 Jest suites là khoản nợ tiền nhiệm ngoài phạm vi PACK-1A, `0` lỗi chặn (`0_blocking`) do PACK-1A gây ra.
- **Findings:** Không phải lỗi hồi quy của `PACK-1A` và không chặn Mốc `M1`, nhưng việc lệnh `npm run type-check` và `npm run test` toàn repo đang đỏ sẵn tạo rủi ro che khuất lỗi mới ở các gói sau (`PACK-1B`) nếu đội ngũ không áp dụng baseline ratchet hoặc mở một ticket riêng dọn nợ Frontend.
- **Recommendation:** Mở 1 ticket dọn nợ kỹ thuật độc lập cho `web/` (xử lý 68 lỗi `tsc` & 23 Jest suites tiền nhiệm) hoặc cấu hình CI ratchet so sánh lỗi mới phát sinh theo diff trước khi khóa cổng `M2`.

---

## Recorded-Only NFR Criteria

Các tiêu chí NFR sau được ghi nhận từ tài liệu đặc tả/kiến trúc chung nhưng nằm ngoài 4 miền kiểm toán tự động của Step 4 hoặc thuộc phạm vi `PACK-1B` (Mốc `M2`); các mục này được bảo lưu nguyên trạng mà không chạy đánh giá tự động và không ảnh hưởng tới trạng thái các miền trên.

| ID | Category | Label | Declared Threshold | Threshold Source | Assessment Mode |
| --- | --- | --- | --- | --- | --- |
| `dr-mysql-restore-drill-and-rto-rpo` | Disaster Recovery | Diễn tập phục hồi `backup_pre_pack1a.sql` & định nghĩa RTO/RPO | `UNKNOWN` (chỉ yêu cầu chụp backup `INV-5` ở M1, chưa khai báo RTO/RPO hoặc diễn tập restore) | `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md` | `RECORDED ONLY` |
| `qos-pack1b-rate-limit-and-wildcard-origin` | QoS & QoE / Security (PACK-1B M2) | Rate Limiting `429` + Wildcard Origin `*.qltn.vn` + `64_000` Token Budget | Thuộc `PACK-1B` Mốc `M2` (`429` + `Retry-After`, tối đa `500` origins / wildcard, budget `64_000`) | `_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md` | `RECORDED ONLY` |
| `resilience-pack1b-mcp-fallback-and-upsert-slo` | Scalability / Reliability (PACK-1B M2) | MCP Graceful Fallback (`10s` timeout / `503` / `401 TOKEN_EXPIRED`) & `UPSERT_API` live idempotency | Thuộc `PACK-1B` Mốc `M2` (`0%` crash Eino, `201 created` → `200 unchanged`, `DELETE 200`) | `_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md` | `RECORDED ONLY` |
| `monitorability-live-wecom-preexisting-error-noise` | Monitorability | Cảnh báo log tiền nhiệm `wecom` account `338289ecc69a4ea7b52e92cfd5ac2058` thiếu `secret` trên DB live | Ngoài phạm vi PACK-1A (dữ liệu cấu hình sẵn trong DB live) | `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` | `RECORDED ONLY` |

---

## Quick Wins

2 cải tiến nhanh (không chặn M1) có thể áp dụng ngay trước/trong `PACK-1B`:

1. **Thêm bước kiểm tra `vite.config.ts` alias precedence vào `ext-seam-boundary.test.ts`** (Maintainability) - LOW - ~15 phút
   - Hiện `ext-seam-boundary.test.ts` đã xác minh lập trình 4/5 toolchain (`jest`, `tsconfig`, `tailwind`, `storybook`), còn `vite.config.ts` xác minh qua `vite build`; bổ sung 1 kiểm tra nhỏ cho `vite.config.ts` giúp khóa đủ 5/5 config ngay trong Jest.
2. **Dọn hoặc vô hiệu hóa tài khoản `wecom` `338289ecc69a4ea7b52e92cfd5ac2058` thiếu `secret` trên DB local** (Monitorability) - LOW - ~5 phút
   - Giúp `docker logs ragflow-server` hoàn toàn sạch `0` dòng `error`, tránh nhiễu khi giám sát log sống ở `PACK-1B`.

---

## Recommended Actions

### Immediate (Before Release M1) - CRITICAL/HIGH Priority

- **Không có (0 blockers / 0 HIGH issues).** Toàn bộ yêu cầu Security, Performance, Reliability và Maintainability trong phạm vi `PACK-1A` đã đạt **PASS**.

### Short-term (Before M2 / PACK-1B) - MEDIUM Priority

1. **Lập ticket dọn nợ baseline `web/` (68 lỗi `tsc` + 23 Jest suites tiền nhiệm) hoặc áp dụng diff-based CI ratchet** - MEDIUM - 1–2 ngày - Frontend Owner
   - Phân loại nhóm 68 lỗi `tsc` tiền nhiệm và 23 Jest suites hỏng sẵn (ví dụ `preprocessLaTeX`, `i18next` mock, type mismatch `Pluggable[]`), chốt cơ chế không cho tăng số lỗi ở mọi PR `PACK-1B`.
2. **Kiểm chứng tải & SLO cho `UPSERT_API` và public completions trong `PACK-1B`** - MEDIUM - 1 ngày - QA / Backend Owner
   - Khi triển khai `PACK-1B`, chạy kiểm thử hiệu năng (k6/load) cùng 5 kịch bản lỗi sống trên `local-ai-hub :18000` (timeout `12s`, `503`, `401 TOKEN_EXPIRED`, `429 Rate Limit`, `PUT`/`DELETE` idempotency).

### Long-term (Backlog) - LOW Priority

1. **Tiếp tục hạ tỷ lệ xâm lấn lõi toàn nhánh fork theo lộ trình `RFX-06` (`78.2%` → `< 20%`)** - LOW - Đa đợt - Architecture / Core Team
   - Duy trì chạy `audit_upstream_delta.ps1 -SkipFetch` trước mỗi đợt phát triển và trước merge upstream `v1.2.0`.

---

## Monitoring Hooks

3 điểm giám sát khuyến nghị khi chuyển tiếp sang `PACK-1B`:

- [ ] **Startup Schema Integrity Log Check** — Theo dõi log khởi động `ragflow-server` sau mỗi lần recreate container đảm bảo `0` lỗi từ `extschema.EnsureCustomSchema` và `database_version` không lệch slot upstream. (**Owner:** Backend Ops · **Deadline:** Mốc M2)
- [ ] **Upstream Delta & `RFX-02` Gate trong CI** — Tích hợp `audit_upstream_delta.ps1 -SkipFetch` làm check tự động phát hiện ngay nếu có tệp lọt vào `internal/migration/v000*.go`. (**Owner:** DevOps · **Deadline:** Mốc M2)
- [ ] **Frontend Type/Test Ratchet Gate** — Gắn bước đếm số lỗi `tsc`/Jest trên các tệp thay đổi (`git diff`) để chặn lỗi mới trong khi xử lý dần 68 lỗi tiền nhiệm. (**Owner:** Frontend Lead · **Deadline:** Mốc M2)

---

## Fail-Fast Mechanisms

2 cơ chế fail-fast đã hoạt động tốt và 1 cơ chế khuyến nghị bổ sung:

- [x] **GORM DryRun & Key-Width Unit Guard (`internal/ext/schema/ensure_test.go`)** — Chặn sớm bare `unique` tag (MySQL 1091), bare string ID (MySQL 1054) và vượt khóa `utf8mb4` `> 1660B` ngay tại bước test đơn vị.
- [x] **Gin Route Uniqueness & `PACK-1B` Leak Guard (`internal/router/custom_routes_boundary_test.go`)** — Fail-fast ngay nếu có trùng lặp `(Method, Path)` hoặc rò endpoint `PACK-1B`.
- [ ] **Diff-scoped `tsc` & `oxlint` Pre-merge Check cho `web/src/ext/**`** — Fail-fast trên mọi PR chạm `web/src/ext/**` mà không bị ảnh hưởng bởi 68 lỗi tiền nhiệm ngoài phạm vi. (**Owner:** Frontend Lead · **Effort:** 1 giờ)

---

## Evidence Gaps

**0 evidence gaps đối với bằng chứng triển khai trong phạm vi `PACK-1A`.**

1 advisory duy nhất đã được phân loại đầy đủ với bằng chứng thực thi thực tế:

- **maintainability-web-ci-baseline-green-gate:** Độ xanh toàn repo của cổng CI Frontend (`web/`): `0` lỗi từ `PACK-1A`, nhưng baseline tiền nhiệm ngoài phạm vi còn 68 lỗi `tsc --noEmit` (`EXIT=2`) và 23/312 Jest suites FAIL (`EXIT=1`) — không chặn Mốc M1, cần tách backlog dọn nợ `web/`.

---

## Findings Summary

**Tóm tắt theo 4 miền NFR tự động (`declared_nfr_criteria`):**

| Miền NFR (`audited_domains`) | Tổng tiêu chí | PASS | CONCERNS | FAIL | Risk Level | Domain Status |
| --- | ---: | ---: | ---: | ---: | --- | --- |
| Security | 3 | 3 | 0 | 0 | LOW | **PASS** ✅ |
| Performance | 2 | 2 | 0 | 0 | LOW | **PASS** ✅ |
| Reliability | 3 | 3 | 0 | 0 | LOW | **PASS** ✅ |
| Maintainability | 3 | 2 | 1 | 0 | MEDIUM | **CONCERNS** ⚠️ |
| **Tổng cộng** | **11** | **10** | **1** | **0** | **MEDIUM** | **CONCERNS** ⚠️ |

**Đối chiếu khung ADR Quality Readiness Checklist (8 nhóm, chỉ mang tính phân loại khung tham chiếu):**

| Nhóm ADR-8 | Trạng thái trong phạm vi M1 | Ghi chú đối chiếu |
| --- | --- | --- |
| 1. Testability & Automation | **PASS** ✅ | 157/157 Go packages CGO + 10/10 test mở rộng TEA + 5/5 Jest tests `src/ext/__tests__/` |
| 2. Test Data Strategy | **PASS** ✅ | SQLite temp DB cô lập từng test (`t.TempDir()`), `t.Cleanup` đóng pool, 0 dùng dữ liệu prod trong unit test |
| 3. Scalability & Availability | **PASS** ✅ | 6/6 container sống `Up`/`healthy`, độ trễ smoke `< 2ms`, key width `1660B < 3072B` |
| 4. Disaster Recovery | **RECORDED ONLY** | Đã chụp backup `backup_pre_pack1a.sql` (`989,690B`) trước deploy (`INV-5`); RTO/RPO & restore drill chưa khai báo ở M1 |
| 5. Security | **PASS** ✅ | 25/25 custom routes giữ auth/Toggle/CORS, 0 rò PACK-1B, GORM explicit binding, 0 secret leak |
| 6. Monitorability, Debuggability & Manageability | **PASS** ✅ | Log cấu trúc JSON (`zap`) đầy đủ trên `ragflow-server`; ghi nhận 1 nhiễu `wecom` tiền nhiệm ngoài phạm vi |
| 7. QoS & QoE | **RECORDED ONLY** | Rate limit `429` & Wildcard Origin thuộc `PACK-1B` Mốc M2 |
| 8. Deployability | **PASS** ✅ | Schema tách khỏi `v000xxx`, idempotent, `--help` exit `0`, deploy Docker `:3060` không chạm `portainer-stack.yaml`/`portainer.env` |

---

## Gate YAML Snippet

```yaml
nfr_assessment:
  date: '2026-12-29'
  story_id: 'epic-pack-1a-rfx1-foundation'
  feature_name: 'PACK-1A RFX-1 Foundation & Live Docker M1'
  commit_sha: '63ee350768be206d6e2bad2b9142eab7fa483f78'
  categories:
    testability_automation: 'PASS'
    test_data_strategy: 'PASS'
    scalability_availability: 'PASS'
    disaster_recovery: 'RECORDED_ONLY'
    security: 'PASS'
    monitorability: 'PASS'
    qos_qoe: 'RECORDED_ONLY'
    deployability: 'PASS'
  audited_domains:
    security: 'PASS'
    performance: 'PASS'
    reliability: 'PASS'
    maintainability: 'CONCERNS'
  overall_status: 'CONCERNS'
  overall_risk: 'MEDIUM'
  critical_issues: 0
  high_priority_issues: 0
  medium_priority_issues: 1
  concerns: 1
  blockers: false
  quick_wins: 2
  evidence_gaps: 0
  recommendations:
    - 'Mở ticket dọn nợ baseline web/ riêng (68 lỗi tsc và 23/312 Jest suites tiền nhiệm ngoài phạm vi PACK-1A) hoặc bật CI diff-ratchet trước Mốc M2.'
    - 'Bổ sung kiểm tra vite.config.ts alias precedence vào web/src/ext/__tests__/ext-seam-boundary.test.ts để khóa đủ 5/5 toolchain trong Jest.'
    - 'Tiếp tục thực thi kiểm thử tải & kịch bản lỗi sống (429, 503, 401 TOKEN_EXPIRED, UPSERT_API) khi triển khai PACK-1B Mốc M2.'
```

---

## Related Artifacts

- **Epic Spec:** `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`
- **Handoff Spec:** `_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md`
- **Contract:** `_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md`
- **Architecture:** `docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md`
- **Return Evidence Bundle (S4):** `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`
- **Automation Summary (Tầng 1 TEA):** `_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md`
- **Traceability Matrix & Gate (Tầng 2 TEA):** `_bmad-output/test-artifacts/trace/traceability-matrix-epic-pack-1a-rfx1-foundation.md`

---

## Sign-Off

- **Overall NFR Status:** **CONCERNS** ⚠️ *(Non-blocking advisory ngoài phạm vi PACK-1A; 3/4 miền PASS, 1/4 miền Maintainability CONCERNS chỉ do baseline tiền nhiệm `web/`)*
- **Critical Issues:** `0`
- **High Priority Issues:** `0`
- **Concerns:** `1` (`maintainability-web-ci-baseline-green-gate` — pre-existing debt ngoài phạm vi PACK-1A)
- **Blockers:** `false` (`0` lỗi chặn Mốc M1)
- **Next Action:** Chuyển kết quả NFR vào Phase 2 của `bmad-tea-trace` (`gate-decision-epic-pack-1a-rfx1-foundation.json`) và đồng bộ sang `retro-auditor-pack1a` để khép Epic `PACK-1A`.

**Generated:** `2026-12-29`
**Workflow:** `bmad-tea-nfr` (Create mode, non-interactive)
