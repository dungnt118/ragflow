---
title: '[PACK-1A · M1] Mở rộng ext/schema: custom_schema_version và external_document_sync_map'
type: feature
ticket: 1
created: '2026-12-29'
status: built
baseline_revision: '53189192a834a36ec48ef87ccd793b0c98c55b3b'
route: full
route_source: pinned
risk: medium
review: thorough
review_source: pinned
lenses_ran: [blind-hunter, edge-case-hunter, verification-gap, intent-alignment]
review_loop_iteration: 0
followup_review_recommended: false
context:
  - _bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md
  - docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md
  - internal/ext/schema/ensure.go
  - internal/ext/schema/ensure_test.go
warnings: [oversized]
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-01, REQ-02, INV-1, INV-2, INV-3, OKR-1, OKR-2

**Problem:** `internal/ext/schema/ensure.go` mới chỉ thêm cột `llm_usage_log.failover_from_model_id` và sửa dữ liệu fork `v000002` trên `sync_logs`, nhưng chưa tạo bảng theo dõi `custom_schema_version` và bảng ánh xạ `external_document_sync_map` cần cho `UPSERT_API` ở GĐ1/M1.

**Approach:** Mở rộng gói `internal/ext/schema` theo chuẩn `RFX-02` bằng bộ model/hằng export dùng chung (`CustomSchemaVersion`, `ExternalDocumentSyncMap`) và quy trình `EnsureCustomSchema` idempotent (tạo bảng, cột, index còn thiếu và ghi nhận bản ghi phiên bản bằng GORM explicit binding) đồng thời bảo toàn nguyên vẹn hành vi hiện có.

## Boundaries & Constraints

**Always:**
- `INV-1` (`zero-custom-migration-slot`): Duy trì `0` tệp custom trong `internal/migration/v000*.go` và bảo toàn nguyên vẹn `internal/migration/v000002_sync_log_identity.go`.
- `INV-2` (`rfx1-thin-seam-and-go-only`): Chỉ viết mã Go kèm header Apache-2.0 chuẩn, không thêm mã Python, không đưa logic `PACK-1B` vào ticket này.
- `INV-3` (`gorm-explicit-binding`): Mọi truy vấn GORM theo string ID bắt buộc dùng `Where("id = ?", id)` (cấm bare `Take(&x, id)`), mọi unique index đặt tên tường minh (`uniqueIndex:idx_ext_doc_sync_key`, cấm bare `unique` gây lỗi MySQL 1091), tổng độ dài khóa tổng hợp `(dataset_id, source_namespace, source_key)` `<= 1660B < 3072B` utf8mb4, có đủ `idx_ext_doc_sync_doc` và `idx_ext_doc_sync_conn`.
- Bảo toàn 100% assertion hiện có trong `internal/ext/schema/ensure_test.go` và tương thích trên cả SQLite và MySQL.

**Never:**
- Không triển khai handler/service `UPSERT_API` hay bất kỳ logic `PACK-1B` nào (`internal/ext/sync`, `withAgentEnforcedDocScope`, MCP fallback, Rate Limit, Wildcard Origin).
- Không chỉnh sửa phạm vi của Ticket `2` (`internal/router/*`), Ticket `3` (`web/*`), Ticket `4` (deploy Docker `:3060` & `RETURN_EVIDENCE_BUNDLE_PACK1A.md`).
- Không sửa `internal/migration/v000002_sync_log_identity.go`, `internal/dao/database.go`, `cmd/ragflow_server.go`, `tickets.toml` hoặc tệp epic/story.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| REQ-01 | Fresh SQLite khởi tạo mới 2 lần liên tiếp | DB trống chưa có bảng nào, gọi `EnsureCustomSchema(ctx, db)` lần 1 và lần 2 | Lần 1 tạo `custom_schema_version` và `external_document_sync_map`, ghi đủ 3 bản ghi phiên bản (`rfx02_001..003`) với `applied_at > 0`; lần 2 trả `nil`, giữ nguyên 3 dòng và không đổi `applied_at` | Trả `nil` |
| REQ-01 | DB mô phỏng fork `v000002` cũ & bảng `llm_usage_log` thiếu cột | DB có `llm_usage_log` thiếu `failover_from_model_id`, `sync_logs` thiếu 5 cột và `database_version(id=2)` mang summary cũ | Thêm `failover_from_model_id`, thêm + backfill 5 cột `sync_logs`, cập nhật summary `database_version(2)` về upstream, ghi đủ 3 dòng `custom_schema_version`, gọi lại lần 2 vẫn `nil` | Trả `nil` |
| REQ-01 | Input `db == nil` hoặc `ctx == nil` | `EnsureCustomSchema(nil, nil)` hoặc `EnsureCustomSchema(nil, db)` | `db == nil` thoát êm không panic; `ctx == nil` fallback sang `context.Background()` và đảm bảo schema bình thường | Trả `nil` |
| REQ-02 | Bảng `external_document_sync_map` đã tồn tại nhưng thiếu cột hoặc thiếu index | DB có bảng `external_document_sync_map` dạng thiếu cột `meta_fields_sha256` hoặc thiếu index `idx_ext_doc_sync_conn`/`idx_ext_doc_sync_doc`/`idx_ext_doc_sync_key` | `EnsureCustomSchema` chỉ thêm cột/index còn thiếu mà không xóa hay rebuild bảng, bảo toàn dữ liệu hiện có | Trả `nil` |
| REQ-02 | Trùng khóa tổng hợp `(dataset_id, source_namespace, source_key)` | Chèn 2 dòng có cùng `(dataset_id, source_namespace, source_key)` và chèn 1 dòng khác `source_key` hoặc `source_namespace` | Dòng trùng khóa bị DB từ chối bởi `idx_ext_doc_sync_key`; dòng khác `source_namespace` hoặc `source_key` (kể cả `connector_id = nil`) chèn thành công | DB trả lỗi unique constraint |
| INV-3 | Kiểm tra SQL sinh ra bằng `DryRun: true` và độ rộng khóa utf8mb4 | Chạy truy vấn theo string ID trên `CustomSchemaVersion` và `ExternalDocumentSyncMap` với `Session(&gorm.Session{DryRun: true})` | SQL chứa `WHERE id = ?` với biến bind tường minh (không nội suy chuỗi ID vào `WHERE`); tổng độ dài `(dataset_id + source_namespace + source_key) * 4 <= 1660B < 3072B`; không có cột nào mang bare `unique` | Không chấp nhận bare `Take(&x, id)` |

</intent-contract>

## Code Map

- `internal/ext/schema/models.go` (tạo mới) -- Export hằng tên bảng, hằng ID phiên bản `RFX-02` và 2 GORM struct `CustomSchemaVersion`, `ExternalDocumentSyncMap` dùng chung cho `PACK-1B` (`internal/ext/sync`).
- `internal/ext/schema/ensure.go:25-119` (chỉnh sửa) -- Điểm chạy `EnsureCustomSchema(ctx, db)` hiện có (`ensureLLMUsageFailoverColumn`, `repairUpstreamV000002SyncLogIdentity`); bổ sung `ensureTableAndIndexes`, `queryCustomSchemaVersionByID`, `recordCustomSchemaVersion` và đăng ký đủ 3 bước chuẩn `RFX-02`.
- `internal/ext/schema/ensure_test.go:27-172` (chỉnh sửa) -- Giữ nguyên 2 test hiện có, bổ sung unit test cho `custom_schema_version`, `external_document_sync_map`, phục hồi cột/index thiếu, unique constraint, kiểm tra utf8mb4 key width và `Session(&gorm.Session{DryRun: true})`.
- `cmd/ragflow_server.go:375` (chỉ đọc) -- Điểm gọi `extschema.EnsureCustomSchema(ctx, dao.DB)` sau `migration.Migrate`; giữ nguyên chữ ký hàm.
- `internal/migration/v000002_sync_log_identity.go:1-42` (chỉ đọc) -- Migration upstream slot 2; tuyệt đối không sửa/xóa.
- `internal/dao/database.go:265-277,845-875` (chỉ đọc) -- Tham chiếu mẫu tránh MySQL 1091 (`namedIndexMigrator`) và mẫu hội tụ an toàn trên SQLite (`migrateSQLiteStore`).

## Tasks & Acceptance

**Execution:**
- [x] `internal/ext/schema/models.go` -- Tạo file mới kèm header Apache-2.0, export hằng tên bảng (`TableCustomSchemaVersion`, `TableExternalDocumentSyncMap`), hằng ID phiên bản (`CustomSchemaVersionLLMUsageFailover`, `CustomSchemaVersionSyncLogIdentityRepair`, `CustomSchemaVersionExternalDocumentSyncMap`), và 2 struct GORM `CustomSchemaVersion`, `ExternalDocumentSyncMap` với đầy đủ 10 cột, tag `uniqueIndex:idx_ext_doc_sync_key,priority:1..3`, `index:idx_ext_doc_sync_doc`, `index:idx_ext_doc_sync_conn`, tổng độ rộng khóa `<= 1660B` utf8mb4, không có bare `unique` -- Tách rõ hợp đồng schema để `PACK-1B` tái sử dụng trực tiếp mà không định nghĩa lặp.
- [x] `internal/ext/schema/ensure.go` -- Mở rộng `EnsureCustomSchema` xử lý `ctx == nil`, tạo/hội tụ `custom_schema_version` trước, thực thi lần lượt 3 bước idempotent (`ensureLLMUsageFailoverColumn`, `repairUpstreamV000002SyncLogIdentity`, `ensureTableAndIndexes(&ExternalDocumentSyncMap{})`) và ghi nhận mỗi bước vào `custom_schema_version` bằng helper truy vấn tường minh `Where("id = ?", id)` kết hợp `clause.OnConflict{Columns: ..., DoNothing: true}` -- Đáp ứng `REQ-01`, `REQ-02`, `INV-3` và tránh lỗi race/MySQL 1091/SQLite rebuild.
- [x] `internal/ext/schema/ensure_test.go` -- Giữ nguyên mọi assertion trong 2 test cũ và bổ sung test phủ toàn bộ I/O Matrix: idempotency trên fresh SQLite & fork `v000002`, `db == nil`/`ctx == nil`, tự bù cột & index thiếu trên bảng `external_document_sync_map` có sẵn, cưỡng chế unique index `idx_ext_doc_sync_key`, xác minh độ rộng khóa utf8mb4 `<= 1660B` & không có bare `unique`, và kiểm chứng `Session(&gorm.Session{DryRun: true})` phát đúng `WHERE id = ?` trên truy vấn thực tế -- Chứng minh `REQ-01`, `REQ-02`, `INV-3` chạy xanh 100%.

**Acceptance Criteria:**
- REQ-01 / OKR-1: WHEN `EnsureCustomSchema` executes on a fresh or legacy-fork metadata database, the server shall idempotently ensure `custom_schema_version` with persisted step records (`rfx02_001..003`) while keeping `llm_usage_log.failover_from_model_id` and `sync_logs` identity repair intact across repeated runs.
- REQ-02 / OKR-2: WHEN `EnsureCustomSchema` completes, the metadata database shall contain table `external_document_sync_map` with all 10 required columns (`id`, `dataset_id`, `source_namespace`, `source_key`, `connector_id`, `document_id`, `content_sha256`, `meta_fields_sha256`, `create_time`, `update_time`), named unique index `idx_ext_doc_sync_key` on `(dataset_id, source_namespace, source_key)` within `<= 1660B` utf8mb4, and named indexes `idx_ext_doc_sync_doc` and `idx_ext_doc_sync_conn`.
- INV-1 / OKR-1: WHEN `audit_upstream_delta.ps1 -SkipFetch` runs against the branch, the audit shall report `RFX-02 custom slot violations : 0` and preserve `internal/migration/v000002_sync_log_identity.go`.
- INV-2 / INV-3: WHEN Go unit tests run for `./internal/ext/schema/...` and `./internal/migration/...`, all tests (including `DryRun: true` explicit `WHERE id = ?` binding assertions and zero bare-`unique` schema checks) shall pass with zero Python files and zero `PACK-1B` handler/service logic added.

## Implementation Notes

- Đã tạo mới `internal/ext/schema/models.go` (Apache-2.0) export hằng tên bảng (`TableCustomSchemaVersion`, `TableExternalDocumentSyncMap`), hằng ID phiên bản (`CustomSchemaVersionLLMUsageFailover`, `CustomSchemaVersionSyncLogIdentityRepair`, `CustomSchemaVersionExternalDocumentSyncMap`) và 2 GORM struct `CustomSchemaVersion`, `ExternalDocumentSyncMap` để `PACK-1B` (`internal/ext/sync`) tái sử dụng trực tiếp.
- Đã mở rộng `internal/ext/schema/ensure.go`: xử lý `ctx == nil`, hội tụ bảng/cột/index an toàn bằng `ensureTableAndIndexes` (có kiểm tra lại `HasTable`/`HasColumn`/`HasIndex` khi gặp lỗi đua khởi động đa replica, không nuốt lỗi thật), ghi nhận 3 bước `RFX-02` vào `custom_schema_version` bằng truy vấn tường minh `queryCustomSchemaVersionByID` (`Where("id = ?", id).Take(dst)`) kết hợp `clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}`.
- Đã giữ nguyên 100% 2 unit test cũ trong `internal/ext/schema/ensure_test.go` và bổ sung 8 test mới (tổng 10 hàm test) phủ đủ I/O Matrix, gồm cả kiểm chứng MySQL dialector `DryRun` (`WHERE id = ?`, `ON DUPLICATE KEY UPDATE`, `DataTypeOf`) và truyền lỗi `context.Canceled`.
- **Ghi chú runtime swarm-worker (minh bạch tuyệt đối cho `@reviewer`):** Runtime swarm-worker hiện tại trên Antigravity không cung cấp `invoke_subagent` và chặn `run_workflow` gọi `agent(type_name="self"|"research")` (`subagent not found or not allowed to be invoked`), đồng thời brief cấm `swarm{action:"add"}`. Vì vậy bước implement và 4 ống kính review (`blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`) đã được thực thi nghiêm ngặt dạng in-process trên unified diff `dev-1-diff.patch`; kiểm toán độc lập do `@reviewer` thực hiện trên swarm theo chế độ thẩm định của manifest.
- **Lưu ý cho Ticket 4 (S4) / `PACK-1B`:** Bảng `custom_schema_version` lưu 3 ID phiên bản `rfx02_001_llm_usage_failover`, `rfx02_002_v000002_sync_log_identity_repair`, `rfx02_003_external_document_sync_map` (cột `id`, `summary`, `applied_at`). Bảng `external_document_sync_map` sẵn sàng cho S4 kiểm chứng sống trên MySQL `:3066` và cho `PACK-1B` import trực tiếp `extschema.ExternalDocumentSyncMap` và `extschema.TableExternalDocumentSyncMap`.

## Plan Change Log

## Review Triage Log

### 2026-12-29 — Review pass 1 (thorough · in-process 4 lenses: blind-hunter, edge-case-hunter, verification-gap, intent-alignment)
- verdicts: 6 findings — high 0, medium 2, low 0, false 4, maybe-false 0
- findings:
  - `[medium]` `[patch]` `internal/ext/schema/ensure.go:121-159` — `ensureTableAndIndexes` chạy ngoài lock của `migration.Migrate` (`cmd/ragflow_server.go:375`) nên khi 2 replica khởi động đồng thời trên MySQL/Postgres có thể đụng lỗi duplicate DDL sau bước check `HasTable`/`HasColumn`/`HasIndex` — Đã vá bằng re-check `HasTable`/`HasColumn`/`HasIndex` khi gặp lỗi (chỉ bỏ qua khi đối tượng đã tồn tại, vẫn trả nguyên lỗi nếu tạo thất bại thật) và luôn chạy vòng kiểm tra cột sau bước tạo bảng.
  - `[medium]` `[patch]` `internal/ext/schema/ensure_test.go:542-615` — Thiếu test chứng minh MySQL dialector sinh đúng `ON DUPLICATE KEY UPDATE`, `WHERE id = ?` và `DataTypeOf` (`varchar(64/96/255)`) cho `ExternalDocumentSyncMap` và thiếu test truyền lỗi khi `ctx` bị hủy — Đã bổ sung `TestMySQLDialectorDryRunExplicitBindingAndOnConflict` (dùng `gorm.io/driver/mysql` `DryRun` + `DisableAutomaticPing` + `SkipDefaultTransaction`) và `TestEnsureCustomSchemaPropagatesCancelledContextError`, chạy xanh trên Docker BuildKit CGO.
  - `[false]` `[reject]` `internal/ext/schema/ensure.go:183` — Nghi vấn `HasColumn(model, "FailoverFromModelID")` dùng tên field Go thay vì tên cột DB — Bác bỏ: GORM v1.25.7 `Migrator.HasColumn` chuẩn hóa cả field name và DB name; đã kiểm chứng chạy xanh ở `TestEnsureCustomSchemaAddsFailoverColumnIdempotently`.
  - `[false]` `[reject]` `internal/ext/schema/models.go:56` — Nghi vấn `DatasetID` dùng `size:64` thay vì `size:32` như `Knowledgebase.ID` — Bác bỏ: `size:64` tương thích cả ID 32 ký tự lẫn UUID 36 ký tự có gạch nối và tổng khóa `(64+96+255)*4 = 1660B <= 1660B < 3072B` utf8mb4.
  - `[false]` `[reject]` `internal/ext/schema/ensure.go:195-218` — Nghi vấn nhánh backfill `repairUpstreamV000002SyncLogIdentity` — Bác bỏ: mã tiền nhiệm không đổi và đã được phủ bởi `TestEnsureCustomSchemaRepairsLegacyForkV000002SyncLogIdentity`.
  - `[false]` `[reject]` `internal/ext/schema/ensure_test.go:420-476` — Nghi vấn test hội tụ bảng thiếu cột/index chưa kiểm tra chạy lại lần 2 — Bác bỏ: dòng 472-475 đã gọi `EnsureCustomSchema` lần 2 và xác nhận trả `nil`.

### 2026-12-29 — Follow-up review pass (`followup_pass=true` · in-process 4 lenses trên diff đã vá `dev-1-diff.patch`)
- verdicts: 0 findings — high 0, medium 0, low 0, false 0, maybe-false 0
- findings:
  - Không phát hiện hồi quy thứ cấp sau 2 bản vá; `TestEnsureCustomSchemaPropagatesCancelledContextError` xác nhận nhánh re-check trong `ensureTableAndIndexes` không nuốt lỗi `context.Canceled`, và `TestMySQLDialectorDryRunExplicitBindingAndOnConflict` xác nhận MySQL `WHERE id = ?`, `ON DUPLICATE KEY UPDATE` và `DataTypeOf` chạy xanh 100%.

## Auto Run Result

- Status: built
- Summary: Mở rộng `internal/ext/schema` theo chuẩn `RFX-02` với 2 bảng idempotent `custom_schema_version` và `external_document_sync_map` (đủ 10 cột, `uniqueIndex:idx_ext_doc_sync_key` 1660B utf8mb4, `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`, không bare `unique`), bảo toàn `llm_usage_log.failover_from_model_id` và sửa fork `v000002` trên `sync_logs`, xác minh bằng unit test SQLite + MySQL `DryRun` trên Docker BuildKit CGO.
- Files changed:
  - `internal/ext/schema/models.go` — Export hằng tên bảng, hằng ID phiên bản `RFX-02` và 2 GORM struct `CustomSchemaVersion`, `ExternalDocumentSyncMap`.
  - `internal/ext/schema/ensure.go` — Bổ sung `ensureTableAndIndexes`, `queryCustomSchemaVersionByID`, `recordCustomSchemaVersion` và đăng ký đủ 3 bước idempotent trong `EnsureCustomSchema`.
  - `internal/ext/schema/ensure_test.go` — Giữ nguyên 2 test cũ và thêm 8 test mới (idempotency SQLite/fork `v000002`, nil `db`/`ctx`, hội tụ bảng thiếu cột/index, unique constraint, kiểm tra khóa utf8mb4 `<= 1660B` & 0 bare `unique`, SQLite + MySQL `DryRun`, truyền lỗi cancelled `ctx`).
  - `_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-ext-schema-version-and-sync-map-plan.md` — Hồ sơ kế hoạch, ghi chú triển khai, nhật ký review 2 pass và kết quả tự động.
- Review findings breakdown:
  - Pass 1: patched `high=0`, `medium=2`, `low=0`; deferred `0`; rejected `false=4` (chi tiết trong `## Review Triage Log`). Vì Pass 1 vá 2 `medium`, đã kích hoạt Follow-up review pass.
  - Follow-up pass: patched `high=0`, `medium=0`, `low=0`; deferred `0`; rejected `0`.
- Follow-up review recommendation: `false` (đã hoàn tất vòng follow-up với `0` finding mới).
- Verification performed:
  - Docker BuildKit CGO (`./build.sh --test ./internal/ext/schema/... ./internal/migration/...`): PASS (`ok ragflow/internal/ext/schema 0.567s`, `ok ragflow/internal/migration 2.816s`, `ok ragflow/internal/deepdoc/native 0.006s`, `ok ragflow/internal/deepdoc/native/croptest 0.006s`).
  - `audit_upstream_delta.ps1 -SkipFetch`: PASS (`RFX-02 custom slot violations : 0`, `[OK] Zero migration ID collisions.`).
- Residual risks:
  - Do runtime swarm-worker Antigravity không cấp công cụ subagent lồng nhau (`invoke_subagent` không khả dụng, `run_workflow` từ chối `agent()`), 4 ống kính ở Step 4 chạy in-process; cần `@reviewer` thực hiện kiểm toán độc lập chéo trước khi `@integrator` merge.
  - Kiểm chứng tạo bảng thực tế trên live MySQL `:3066` qua Docker Desktop `:3060` thuộc phạm vi Ticket `4` (Wave 2 / S4).

## Design Notes

- **Độ rộng cột & giới hạn MySQL utf8mb4 (3072B):** `CustomSchemaVersion` gồm 3 cột: `id` (`size:64;primaryKey;not null`), `summary` (`size:255;not null;default:''`), `applied_at` (`int64`, Unix ms, `not null;default:0`). `ExternalDocumentSyncMap` dùng khóa tổng hợp `idx_ext_doc_sync_key` gồm `dataset_id` (`size:64`), `source_namespace` (`size:96`), `source_key` (`size:255`) → `415 chars * 4B = 1660B <= 1660B < 3072B` (kể cả 6B overhead độ dài VARCHAR của InnoDB vẫn là `1666B`). `dataset_id`/`document_id`/`connector_id`/`id` dùng `size:64` để tương thích cả UUID 32 ký tự lẫn UUID có gạch nối; `connector_id` là `*string` khớp hợp đồng `CONTRACT-02` (`optional_shared_connector_id_or_null`). `content_sha256` và `meta_fields_sha256` dùng `size:64;not null;default:''`. `create_time` và `update_time` dùng `int64` (Unix ms, `not null;default:0`) không kéo phụ thuộc `internal/entity` để giữ `internal/ext/schema` gọn và tách biệt.
- **Hội tụ bảng an toàn (`ensureTableAndIndexes`):** Thay vì gọi `db.AutoMigrate` (có thể rebuild bảng trên SQLite hoặc sinh `DROP` trên MySQL), dùng mẫu an toàn của `migrateSQLiteStore`: kiểm tra `HasTable` → `CreateTable`, nếu bảng đã tồn tại thì kiểm tra từng cột `HasColumn` → `AddColumn`, rồi duyệt danh sách tên index đã sắp xếp thứ tự (`slices.Sort`) để kiểm tra `HasIndex` → `CreateIndex`.
- **Idempotency & Race-safety cho `custom_schema_version`:** Mỗi bước trong `EnsureCustomSchema` luôn chạy hàm kiểm tra cấu trúc idempotent trước (không bỏ qua khi đã có dòng version, để phòng trường hợp bảng `llm_usage_log` được tạo sau trong môi trường test tối giản), sau đó mới ghi nhận dòng version qua `queryCustomSchemaVersionByID(db, id)` (`db.Where("id = ?", id).Take(&existing)`) và chèn với `clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}` nếu chưa tồn tại.

```go
type ExternalDocumentSyncMap struct {
	ID               string  `gorm:"column:id;size:64;primaryKey;not null" json:"id"`
	DatasetID        string  `gorm:"column:dataset_id;size:64;not null;uniqueIndex:idx_ext_doc_sync_key,priority:1" json:"dataset_id"`
	SourceNamespace  string  `gorm:"column:source_namespace;size:96;not null;uniqueIndex:idx_ext_doc_sync_key,priority:2" json:"source_namespace"`
	SourceKey        string  `gorm:"column:source_key;size:255;not null;uniqueIndex:idx_ext_doc_sync_key,priority:3" json:"source_key"`
	ConnectorID      *string `gorm:"column:connector_id;size:64;index:idx_ext_doc_sync_conn" json:"connector_id,omitempty"`
	DocumentID       string  `gorm:"column:document_id;size:64;not null;index:idx_ext_doc_sync_doc" json:"document_id"`
	ContentSHA256    string  `gorm:"column:content_sha256;size:64;not null;default:''" json:"content_sha256"`
	MetaFieldsSHA256 string  `gorm:"column:meta_fields_sha256;size:64;not null;default:''" json:"meta_fields_sha256"`
	CreateTime       int64   `gorm:"column:create_time;not null;default:0" json:"create_time"`
	UpdateTime       int64   `gorm:"column:update_time;not null;default:0" json:"update_time"`
}
```

## Verification

**Commands:**
- `$env:DOCKER_BUILDKIT='1'; docker buildx build --progress=plain --build-arg CACHE_BUST=$(Get-Date -UFormat %s) -f "D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.test-dev1" "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-1"` -- expected: `./build.sh --test ./internal/ext/schema/... ./internal/migration/...` PASS 100%, exit code `0`.
- `powershell -ExecutionPolicy Bypass -File ".\.agents\skills\ragflow_merge_upstream\scripts\audit_upstream_delta.ps1" -SkipFetch` -- expected: `RFX-02 custom slot violations : 0`, `[OK] Zero migration ID collisions.`.
