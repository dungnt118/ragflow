---
id: 2
type: story
title: "[PACK-1B · M2] Mở cổng UPSERT_API PUT/DELETE idempotent (internal/ext/sync & custom_routes.go)"
parent: epic-pack-1b-security-resilience-upsert
covers: [REQ-03, REQ-04]
okrs: [OKR-2, OKR-3]
invariants: [INV-1, INV-2, INV-4, INV-5]
context:
  - _bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md
  - internal/ext/schema/models.go
  - internal/service/document/sync_document.go
  - internal/router/custom_routes.go
  - internal/router/custom_routes_test.go
  - internal/router/custom_routes_boundary_test.go
after: []
refined: true
hitl: false
risk: high
---

# [PACK-1B · M2] Mở cổng UPSERT_API PUT/DELETE idempotent (internal/ext/sync & custom_routes.go)

## Description

Triển khai cổng đồng bộ `UPSERT_API` idempotent theo đúng `CONTRACT-02` Section 2 trong gói mới `internal/ext/sync/` (`models.go`, `service.go`, `handler.go`, `*_test.go`), thin adapter `internal/service/document/external_upsert_custom.go` (không sửa file upstream `sync_document.go`), và đăng ký đúng 2 route trên nhóm `datasets` trong `internal/router/custom_routes.go`:

- `PUT /api/v1/datasets/:dataset_id/documents/external/:source_key`
- `DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key?source_namespace=...&connector_id=...`

Quy tắc bắt buộc:
- Tái sử dụng bảng `external_document_sync_map` từ `internal/ext/schema/models.go` (đủ 10/10 cột + `UNIQUE idx_ext_doc_sync_key`), bind GORM tường minh (`Where("id = ?", id)`).
- Kiểm tra quyền dataset qua `permission.NewDatabaseChecker`: `OperationUpdate` cho `PUT`, `OperationDeleteContent` cho `DELETE`.
- **Hội tụ `RestAPIConnector` (`0%` trùng chunk):** Khi `connector_id != ""`, xác minh connector tồn tại và **liên kết với `dataset_id` trong `connector2kb`**; nếu `connector.Source == "rest_api"` thì tính `sourceID = service.Hash128("rest_api:" + sourceKey)` rồi gọi `DocumentIDResolver.Resolve(ctx, datasetID, connector.ID, sourceType, sourceID)` và dùng chung `source_type = "rest_api/" + connector.ID` + `acquireSyncDocumentLock`. Khi không có `connector_id`, dùng `source_type = "external/" + sourceNamespace` và `docID = service.Hash128("external:" + datasetID + ":" + sourceNamespace + ":" + sourceKey)`.
- **Idempotency 5 quy tắc:**
  1. `content_sha256` (server tính SHA-256 `content_markdown`; nếu client gửi và lệch thì trả `400`) + `meta_fields_sha256` (canonical sorted JSON) không đổi và bản ghi `document` còn tồn tại -> **`HTTP 200` (`status: "unchanged"`, `0` MinIO put, `0` re-embed)**.
  2. Chỉ `meta_fields_sha256` đổi -> cập nhật `SetDocumentMetadata` + `external_document_sync_map` -> **`HTTP 200` (`status: "updated"`, `0` re-embed)**.
  3. `content_sha256` đổi -> thay blob + cập nhật `meta_fields` + **luôn xóa chunk cũ (kể cả khi `auto_parse=false`)** + trigger parse nếu `auto_parse=true` -> **`HTTP 200` (`status: "updated"`)**.
  4. Chưa tồn tại (hoặc map row trỏ tới document đã bị xóa tay) -> tạo mới + metadata + trigger parse nếu `auto_parse=true` -> **`HTTP 201` (`status: "created"`)** qua `common.Respond(c, http.StatusCreated, ...)`.
  5. `DELETE` xóa sạch document, chunks, vector index, MinIO blob và sync map row (`HTTP 200`, `status: "deleted"`); không tồn tại vẫn trả **`HTTP 200` (`status: "not_found_idempotent"`)**.
- Cập nhật 2 test phủ định cũ của `PACK-1A` (`TestPack1BUpsertAPINotRegisteredAndUpstreamRoutesPreserved` và `TestCustomRoutesWrongMethodsAndPack1BReturnJSON404`) để xác nhận `PUT`/`DELETE` đã đăng ký với `AuthMiddleware + ToggleDataset`, trong khi `GET`/`POST` trên path đó vẫn trả `404`.

## Requirements

- **REQ-03 (OKR-2) — external-document-upsert:** WHEN a caller invokes `PUT /api/v1/datasets/:dataset_id/documents/external/:source_key`, the server shall enforce update ACL, map sync keys with `RestAPIConnector` coexistence, and return `201` or `200`.
- **REQ-04 (OKR-2) — external-document-delete:** WHEN a caller invokes `DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key`, the server shall enforce delete ACL, purge matched assets, and return HTTP `200` idempotently.

## Invariants & Boundaries

- Binding invariants: `INV-1` (`zero-custom-migration-slot`), `INV-2` (`rfx1-thin-seam-boundary`), `INV-4` (`gorm-explicit-binding`), `INV-5` (`preserve-nine-custom-clusters`).
- Must not change: Tuyệt đối **0** sửa `internal/ext/schema/models.go`, `internal/ext/schema/ensure.go`, `internal/migration/v000*.go`, `internal/router/router.go`, hoặc `internal/service/document/sync_document.go`; không thay đổi chữ ký `NewRouter(...)` trong `router.go`.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| UP-01 | Gọi `PUT` #1 rồi `PUT` #2 cùng `content_sha256` & `meta_fields` (đảo thứ tự key JSON) | `PUT` #1 trả `201 created`, `PUT` #2 trả `200 unchanged` cùng `document_id`, `0` re-parse / `0` re-embed | `internal/ext/sync/service_test.go`, `handler_test.go` |
| UP-02 | `content_sha256` giữ nguyên + đổi `meta_fields`; trường hợp khác đổi `content_sha256` với `auto_parse=false` và `auto_parse=true` | Đổi meta-only gọi `SetDocumentMetadata` (`200 updated`, `0` re-parse); đổi content luôn xóa chunk cũ (kể cả `auto_parse=false`) | `service_test.go` |
| UP-03 | `10` goroutine gọi `PUT` đồng thời cùng `(dataset_id, source_namespace, source_key)` | `UNIQUE idx_ext_doc_sync_key` + lock chặn trùng lặp; tối đa `1` document được tạo, `0` lỗi `500` duplicate-key | `service_test.go` |
| UP-04 | Path `:source_key` lệch body `source_key`, URL-encoded `source_key`, vượt `255`/`96` ký tự, `filename: "../../etc/passwd"`, lệch `content_sha256` | Trả `400 Bad Request` hoặc sanitize basename an toàn không path traversal | `models_test.go` / `handler_test.go` |
| UP-05 | Thiếu token, sai tenant, user read-only gọi `PUT`/`DELETE` | `401` hoặc `403`/`404`; `0` dòng bị ghi/xóa | `handler_test.go` |
| UP-06 | `PUT` kèm `connector_id` hợp lệ (linked trong `connector2kb`) và `connector_id` không liên kết `dataset_id` | Hợp lệ hội tụ đúng `DocumentIDResolver` (`Hash128("rest_api:" + sourceKey)`) + `source_type`; không liên kết trả `400`/`403` | `service_test.go` |
| UP-07 | Xóa tay dòng `document` để lại dangling row trong `external_document_sync_map` | `PUT` kế tiếp tái tạo doc (`201`/`200`, không trả nhầm `unchanged`); `DELETE` dọn map row & trả `200` | `service_test.go` |
| UP-08 | `DELETE` khóa đang tồn tại -> `DELETE` lần 2 -> `DELETE` khóa lạ; route matrix test | Lần 1 `200 deleted` (xóa sạch doc/chunks/vector/MinIO/map); lần 2 & khóa lạ `200 not_found_idempotent`; `GET`/`POST` trên path trả `404` | `service_test.go`, `custom_routes_boundary_test.go` |

Verify: `./build.sh --test ./internal/ext/sync/... ./internal/service/document/... ./internal/router/...` PASS 100% và `audit_upstream_delta.ps1 -SkipFetch` báo `RFX-02 custom slot violations : 0`.

## References

- parent — `_bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md`, Requirements REQ-03..04
- contract — `_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md`, Section 2

## Notes

- Tạo mới: `internal/ext/sync/models.go`, `internal/ext/sync/service.go`, `internal/ext/sync/handler.go`, `internal/ext/sync/service_test.go`, `internal/ext/sync/handler_test.go`, `internal/service/document/external_upsert_custom.go`.
- `internal/ext/schema/models.go` và `internal/service/document/sync_document.go` nằm trong `context:` để tham chiếu giao diện/kiểu dữ liệu; giữ `0` dòng sửa trên cả 2 file này.
