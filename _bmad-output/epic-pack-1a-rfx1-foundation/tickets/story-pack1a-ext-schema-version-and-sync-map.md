---
id: 1
type: story
title: "[PACK-1A · M1] Mở rộng ext/schema: custom_schema_version và external_document_sync_map"
parent: epic-pack-1a-rfx1-foundation
covers: [REQ-01, REQ-02]
okrs: [OKR-1, OKR-2]
invariants: [INV-1, INV-2, INV-3]
context:
  - _bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md
  - internal/ext/schema/ensure.go
  - internal/ext/schema/ensure_test.go
after: []
refined: true
hitl: false
risk: medium
---

# [PACK-1A · M1] Mở rộng ext/schema: custom_schema_version và external_document_sync_map

## Description

Hoàn thiện bộ đảm bảo schema `RFX-02` trong `internal/ext/schema/ensure.go` (đã được gọi sau `migration.Migrate` tại `cmd/ragflow_server.go:349`) bằng cách bổ sung bảng theo dõi `custom_schema_version` và bảng ánh xạ `external_document_sync_map` sẵn sàng cho `UPSERT_API`, bảo toàn nguyên vẹn `failover_from_model_id` và logic sửa `v000002` của nhánh fork cũ.

## Requirements

- **REQ-01 (OKR-1) — custom-schema-version-tracking:** WHEN `EnsureCustomSchema` executes from `cmd/ragflow_server.go`, the server shall idempotently create `custom_schema_version` while preserving `failover_from_model_id` and legacy `v000002` repair.
- **REQ-02 (OKR-2) — external-sync-map-table:** WHEN `EnsureCustomSchema` executes on startup, the server shall idempotently create `external_document_sync_map` with named `uniqueIndex:idx_ext_doc_sync_key` and explicit GORM bindings.

## Invariants & Boundaries

- Binding invariants: `INV-1` (`zero-custom-migration-slot`), `INV-2` (`rfx1-thin-seam-and-go-only`), `INV-3` (`gorm-explicit-binding`).
- Must not change: Không xóa hay sửa `internal/migration/v000002_sync_log_identity.go` (file upstream chính thức đang ghi `database_version = 2` trên live DB); không sửa `internal/dao/database.go`; cấm dùng bare `unique` tag (gây lỗi MySQL 1091) và cấm dùng bare `Take(&x, id)`.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| REQ-01 | Gọi `EnsureCustomSchema(ctx, db)` 2 lần liên tiếp trên SQLite mới và trên DB mô phỏng fork `v000002` cũ | Bảng `custom_schema_version` lưu đầy đủ bản ghi idempotent (`Where("id = ?", id)`); cột `llm_usage_log.failover_from_model_id` và 5 cột `sync_logs` tồn tại; lần gọi thứ 2 trả `nil` không lỗi | `internal/ext/schema/ensure_test.go` |
| REQ-02 | Kiểm tra cấu trúc `external_document_sync_map` và SQL bằng `Session(&gorm.Session{DryRun: true})` | Đủ cột `(id, dataset_id, source_namespace, source_key, connector_id, document_id, content_sha256, meta_fields_sha256, create_time, update_time)`, unique index đặt tên `idx_ext_doc_sync_key` trên `(dataset_id, source_namespace, source_key)` (`<= 1660B < 3072B` utf8mb4), index `idx_ext_doc_sync_doc` và `idx_ext_doc_sync_conn`, mọi truy vấn string ID bind tường minh `WHERE id = ?` | `ensure_test.go` + `audit_upstream_delta.ps1 -SkipFetch` |

Verify: `./build.sh --test ./internal/ext/schema/... ./internal/migration/...` (trong Docker BuildKit CGO container) PASS 100% và `audit_upstream_delta.ps1 -SkipFetch` báo `RFX-02 custom slot violations : 0`.

## References

- parent — `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`, section Requirements
- contract — `_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md`, section 2.1 (rule 5)
- architecture — `docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md`, section 2 (RFX-02)

## Notes

- Ghi nhận ground truth: `internal/migration/v000002_add_llm_usage_failover_column.go` đã được gỡ từ commit `12245315d`, và `cmd/ragflow_server.go:349` đã gọi sẵn `extschema.EnsureCustomSchema(ctx, dao.DB)`.
- Export struct/hằng tên bảng (hoặc model dùng chung) gọn sạch trong `internal/ext/schema` để `PACK-1B` (`internal/ext/sync`) tái sử dụng trực tiếp mà không định nghĩa lặp.
