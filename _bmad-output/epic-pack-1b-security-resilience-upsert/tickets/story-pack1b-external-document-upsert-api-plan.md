---
title: '[PACK-1B · M2] Mở cổng UPSERT_API PUT/DELETE idempotent (internal/ext/sync & custom_routes.go)'
type: feature
ticket: 2
created: '2026-12-30'
status: built
baseline_revision: '92efb62517a9f76cc95c1518efb8850903140433'
route: full
route_source: pinned
risk: high
review: thorough
review_source: pinned
lenses_ran:
  - blind-hunter
  - edge-case-hunter
  - verification-gap
  - intent-alignment
review_loop_iteration: 0
followup_review_recommended: false
context:
  - _bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md
  - internal/ext/schema/models.go
  - internal/service/document/sync_document.go
  - internal/router/custom_routes.go
  - internal/router/custom_routes_test.go
  - internal/router/custom_routes_boundary_test.go
warnings:
  - oversized
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-03, REQ-04, INV-1, INV-2, INV-4, INV-5, OKR-2, OKR-3

**Problem:** RAGFlow hiện chưa có cổng `UPSERT_API` idempotent theo khóa nguồn ngoài (`source_key`) cho luồng đẩy tài liệu từ EvidenceAtlas (`CONTRACT-02` Section 2), và hai route `PUT`/`DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key` vẫn bị chặn chưa đăng ký từ `PACK-1A`.

**Approach:** Cô lập toàn bộ nghiệp vụ đồng bộ ngoài vào gói mới `internal/ext/sync/`, bổ sung thin adapter `internal/service/document/external_upsert_custom.go` tái sử dụng lock/storage/chunk-cleanup/metadata/parse của `DocumentService`, và đăng ký đúng 2 route `PUT`/`DELETE` trong `internal/router/custom_routes.go` hội tụ định danh `DocumentIDResolver` với `RestAPIConnector`.

## Boundaries & Constraints

**Always:**
- `INV-1` (`zero-custom-migration-slot`): Tái sử dụng nguyên trạng bảng `external_document_sync_map` từ `internal/ext/schema/models.go` và `ensure.go`; 0 file trong `internal/migration/v000*.go`.
- `INV-2` (`rfx1-thin-seam-boundary`): Toàn bộ mã mới nằm trong `internal/ext/sync/*`, `internal/service/document/external_upsert_custom.go`, và `internal/router/custom_routes*.go`; mọi file Go mới mang header bản quyền Apache-2.0.
- `INV-4` (`gorm-explicit-binding`): Mọi truy vấn GORM theo chuỗi định danh bắt buộc bind tường minh (`Where("id = ?", id)`, `Where("dataset_id = ? AND source_namespace = ? AND source_key = ?", ...)`); tuyệt đối cấm `Take(&x, id)`.
- `INV-5` (`preserve-nine-custom-clusters`): Giữ nguyên toàn bộ 25 route custom hiện có, route upstream, middleware `AuthMiddleware` + `ToggleDataset`, và 0 mã Python.
- Kiểm quyền dataset qua `permission.NewDatabaseChecker(db)`: `OperationUpdate` cho `PUT`, `OperationDeleteContent` cho `DELETE`.

**Never:**
- Không sửa `internal/ext/schema/models.go`, `internal/ext/schema/ensure.go`, `internal/migration/v000*.go`, `internal/router/router.go`, `internal/service/document/sync_document.go`, `internal/handler/document.go`, `tickets.toml`, hay `epic-*.md`.
- Không làm mềm các assertion bảo vệ route cũ ngoài việc cập nhật đúng 2 test phủ định `PACK-1A` cho `PUT`/`DELETE .../external/:source_key`.
- Không vượt biên sang công việc của các ticket khác trong cùng epic: Scope Lock (`1`), Gateway Rate Limit / Wildcard (`3`), Mode 5 / Mock Hub (`4`), MCP Fallback (`5`), Frontend Bridge (`6`), hoặc Live Docker `:3060` Deploy & Evidence Bundle (`7`).

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| REQ-03 / UP-01 | Create rồi idempotent unchanged | `PUT` #1 tạo mới; `PUT` #2 giữ `content_markdown` và `meta_fields` đảo thứ tự key JSON | `PUT` #1 trả HTTP `201` (`status: "created"`); `PUT` #2 trả HTTP `200` (`status: "unchanged"`), cùng `document_id`, `0` MinIO put, `0` re-parse | No error expected |
| REQ-03 / UP-02 | Meta-only update & Content update (`auto_parse=false|true`) | `PUT` chỉ đổi `meta_fields`; `PUT` đổi `content_markdown` với `auto_parse=false` và `auto_parse=true` | Meta-only gọi `SetDocumentMetadata` (hoặc xóa khi rỗng), `200 updated`, `0` MinIO put / `0` re-parse; đổi content luôn xóa chunk cũ kể cả `auto_parse=false`, chỉ enqueue parse khi `auto_parse=true` | Nếu task đang `RUNNING` giữ nguyên hash chưa ack và trả lỗi |
| REQ-03 / UP-03 | Concurrent `PUT` race | 10 goroutine gọi `PUT` đồng thời cùng `(dataset_id, source_namespace, source_key)` | Serialize qua `AcquireExternalSyncLock` + `OnConflict` trên `idx_ext_doc_sync_key`: đúng 1 document được tạo, 0 lỗi `500` duplicate-key | Không lỗi duplicate-key |
| REQ-03 / UP-04 | Input validation & path safety | Path `:source_key` lệch body; URL-encoded `source_key`; `source_key > 255` hoặc `source_namespace > 96` hoặc `connector_id > 64`; lệch `content_sha256`; `filename: "../../etc/passwd"` | Từ chối bằng HTTP `400`; `filename` traversal được sanitize về basename `.md` an toàn không chứa `..`/`/`/`\` | HTTP `400` (`CodeBadRequest`), 0 ghi DB/MinIO |
| REQ-03, REQ-04 / UP-05 | AuthN & Dataset ACL | Thiếu/sai token; user tenant khác; user không có quyền update/delete trên dataset `me` | `AuthMiddleware` trả HTTP `401`; `CheckResource` trả HTTP `403`/`404`; 0 dòng DB/MinIO bị thay đổi | HTTP `401`/`403`/`404` |
| REQ-03 / UP-06 | `RestAPIConnector` coexistence | `PUT` có `connector_id` liên kết `connector2kb` (`source == "rest_api"`); và `connector_id` không liên kết hoặc khác tenant | Hợp lệ hội tụ `sourceID = service.Hash128("rest_api:" + sourceKey)`, `source_type = "rest_api/" + connector.ID`, `DocumentIDResolver.Resolve`, `document.content_hash = xxh3(blob)`; không liên kết trả HTTP `400`/`403` | HTTP `400` (unlinked/missing) hoặc `403` (wrong tenant) |
| REQ-03, REQ-04 / UP-07 | Dangling sync map row | Dòng `document` bị xóa tay nhưng còn dòng `external_document_sync_map` | `PUT` tái tạo document (`201 created`, không trả nhầm `unchanged`); `DELETE` dọn map row và trả HTTP `200` (`status: "not_found_idempotent"`) | Không lỗi 500 |
| REQ-04 / UP-08 | Idempotent `DELETE` & route matrix | `DELETE` lần 1 trên khóa tồn tại -> `DELETE` lần 2 -> `DELETE` khóa lạ; `GET`/`POST` trên path `external/:source_key` | Lần 1 HTTP `200` (`deleted`) xóa sạch doc/chunks/vector/metadata/MinIO/sync map; lần 2 & khóa lạ HTTP `200` (`not_found_idempotent`); `GET`/`POST` trả JSON `404` | HTTP `404` cho method sai |

</intent-contract>

## Code Map

- `internal/ext/schema/models.go` (read-only) -- Định nghĩa `ExternalDocumentSyncMap` (10 cột, `idx_ext_doc_sync_key`, `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`).
- `internal/service/sync_document_id_resolver.go` (read-only) -- `service.Hash128`, `service.NewDocumentIDResolver`, `service.NewGormDocumentStore`, `Resolve`.
- `internal/service/sync_task_service.go:110` (read-only) -- `service.SourceType(source, connectorID)` trả `fmt.Sprintf("%s/%s", source, connectorID)`.
- `internal/syncer/connector/rest_api.go:1738,1928` (read-only) -- `RestAPIConnector` sinh `SourceID = restAPIHash128("rest_api:" + rawID)` (xxh3 128-bit) và `Fingerprint = xxh3.Hash128(blob)`.
- `internal/dao/connector.go:205,274` (read-only) -- `ConnectorDAO.GetByID` và `ConnectorDAO.Connector2KBExists`.
- `internal/permission/database_source.go:34,1007` + `internal/permission/response/errors.go:26` (read-only) -- `permission.NewDatabaseChecker(db).CheckResource`, `OperationUpdate`, `OperationDeleteContent`, `permissionresponse.Normalize`.
- `internal/service/document/sync_document.go`, `sync_document_lock.go`, `document_crud.go`, `document_metadata.go`, `document_parse.go`, `document_upload.go` (read-only) -- Các helper cùng gói `package document` mà `external_upsert_custom.go` tái sử dụng trực tiếp: `acquireSyncDocumentLock`, `lockDocumentParse`, `clearDocumentParseResults`, `SetDocumentMetadata`, `DeleteDocumentAllMetadata`, `StartParseDocuments`, `DeleteDocument`, `InsertDocument`, `publishSyncDocument`, `ensureKBFolder`, `addFileFromKB`, `updateSyncDocumentFile`, `newDatasetDocument`, `resolveDocumentParser`, `rollbackAddFileFromKBError`, `cleanupPreviewArtifacts`, `syncDocumentStagedLocation`, `contentHashHex`.
- `internal/service/document/external_upsert_custom.go` (new) -- Thin adapter trên `*DocumentService` phơi bày lock, upsert content (luôn xóa chunk cũ kể cả `auto_parse=false`), meta-only update, và delete cho `internal/ext/sync`.
- `internal/ext/sync/models.go` (new) -- DTO request/response, validation, canonical sorted JSON SHA-256 cho `meta_fields`, SHA-256 cho `content_markdown`, và sanitize filename an toàn `.md`.
- `internal/ext/sync/service.go` (new) -- Nghiệp vụ `Upsert` và `Delete` idempotent, kiểm tra ACL dataset, kiểm tra `connector2kb`, hội tụ `DocumentIDResolver`, quản lý `external_document_sync_map` bằng explicit GORM binding + `OnConflict`.
- `internal/ext/sync/handler.go` (new) -- Gin HTTP handlers `UpsertExternalDocument` và `DeleteExternalDocument` (hỗ trợ lazy default service qua `sync.Once` để `router.Setup()` trong unit test không chạm DB/MQ), trả HTTP status chuẩn (`201`/`200`/`400`/`401`/`403`/`404`/`500`) qua `common.Respond`.
- `internal/ext/sync/service_test.go`, `internal/ext/sync/handler_test.go` (new) -- Bộ unit test bao phủ đầy đủ `UP-01..08`, GORM DryRun explicit binding (`INV-4`), và MySQL/SQLite `OnConflict`.
- `internal/router/custom_routes.go`, `custom_routes_test.go`, `custom_routes_boundary_test.go` (modify) -- Đăng ký `PUT`/`DELETE /:dataset_id/documents/external/:source_key` trong nhóm `datasets` (`AuthMiddleware + ToggleDataset`) và cập nhật 2 test phủ định `PACK-1A` cùng tổng số route custom (`25 -> 27`).

## Tasks & Acceptance

**Execution:**
- [x] `internal/service/document/external_upsert_custom.go` -- Tạo thin adapter trên `*DocumentService` (`AcquireExternalSyncLock`, `UpsertExternalDocumentContent`, `UpdateExternalDocumentMetadataOnly`, `DeleteExternalDocument`, `GetExternalDocument`) tái sử dụng nguyên thủy trong `package document`, luôn gọi `clearDocumentParseResults` khi đổi nội dung với `auto_parse=false` và dọn blob cũ best-effort -- Giữ 0 dòng sửa trên `sync_document.go` (`INV-2`).
- [x] `internal/ext/sync/models.go` -- Định nghĩa DTO `PUT`/`DELETE`, validator độ dài/khớp khóa/SHA-256, `CanonicalMetaFieldsSHA256`, `ComputeContentSHA256`, và `SanitizeExternalFilename` -- Bao phủ chuẩn hóa đầu vào và chống path traversal (`UP-01`, `UP-04`).
- [x] `internal/ext/sync/service.go` -- Triển khai `Service` với `Upsert` và `Delete` đầy đủ 5 quy tắc idempotency, kiểm tra dataset ACL (`OperationUpdate`/`OperationDeleteContent`), xác minh `connector2kb` & hội tụ `DocumentIDResolver` (`RestAPIConnector`), xử lý dangling sync map row và race concurrency với `AcquireExternalSyncLock` + `clause.OnConflict` + explicit GORM binding -- Đáp ứng `REQ-03`, `REQ-04`, `INV-1`, `INV-4`.
- [x] `internal/ext/sync/handler.go` -- Triển khai `Handler` (`NewHandler`, `NewDefaultHandler` dùng `sync.Once`) với `UpsertExternalDocument` và `DeleteExternalDocument`, đọc `:dataset_id`, `:source_key`, query `source_namespace`/`connector_id`, map lỗi sang HTTP `201`/`200`/`400`/`401`/`403`/`404`/`500` qua `common.Respond` -- Cung cấp bề mặt HTTP chuẩn `CONTRACT-02`.
- [x] `internal/router/custom_routes.go` -- Đăng ký `PUT` và `DELETE /:dataset_id/documents/external/:source_key` trên nhóm `datasets` (`ToggleDataset()`) trong `registerCustomRoutes` -- Kích hoạt endpoint với 0 dòng sửa `router.go` (`INV-2`, `INV-5`).
- [x] `internal/router/custom_routes_test.go` & `internal/router/custom_routes_boundary_test.go` -- Cập nhật 2 test phủ định cũ `PACK-1A` để xác nhận `PUT`/`DELETE` đã đăng ký dưới `AuthMiddleware + ToggleDataset` (tổng 27 custom routes, không xung đột với sibling `:document_id`), còn `GET`/`POST` trên path đó vẫn trả JSON `404` -- Khóa ranh giới định tuyến (`UP-08`, `INV-5`).
- [x] `internal/ext/sync/service_test.go` & `internal/ext/sync/handler_test.go` -- Viết unit test đầy đủ cho `UP-01..08`, kiểm chứng SQLite + GORM DryRun explicit binding (`INV-4`) và MySQL dialector `OnConflict` -- Chứng minh toàn bộ tiêu chí kiểm thử trước khi bàn giao (`OKR-2`, `OKR-3`).

**Acceptance Criteria:**
- REQ-03 / OKR-2: WHEN a caller invokes `PUT /api/v1/datasets/:dataset_id/documents/external/:source_key` with valid auth and dataset update permission, the system shall return HTTP `201` (`status: "created"`) for new/recreated documents, HTTP `200` (`status: "unchanged"`) with 0 MinIO puts and 0 re-parse when both `content_sha256` and canonical `meta_fields_sha256` match an existing document, and HTTP `200` (`status: "updated"`) on metadata-only (0 re-parse) or content updates (clearing prior chunks even when `auto_parse=false`).
- REQ-03 / OKR-2: WHEN `PUT` includes a `connector_id` linked to `:dataset_id` via `connector2kb` with `source == "rest_api"`, the system shall resolve `document_id` via `DocumentIDResolver.Resolve` on `service.Hash128("rest_api:" + sourceKey)`, store `source_type = "rest_api/" + connector.ID` and `document.content_hash = xxh3(blob)`, and reject unlinked or foreign-tenant `connector_id` with HTTP `400`/`403`.
- REQ-04 / OKR-2: WHEN a caller invokes `DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key` with dataset delete-content permission, the system shall remove the matched document, chunks, vector index, metadata, MinIO blob, and `external_document_sync_map` row returning HTTP `200` (`status: "deleted"`), and shall clean any dangling sync map row or absent key returning HTTP `200` (`status: "not_found_idempotent"`).
- INV-1, INV-2, INV-4, INV-5 / OKR-3: WHEN `./build.sh --test ./internal/ext/sync/... ./internal/service/document/... ./internal/router/...` and `audit_upstream_delta.ps1 -SkipFetch` run, all Go unit tests shall pass with `RFX-02 custom slot violations : 0`, 0 edits to forbidden core files, and verified explicit GORM parameter binding.

## Implementation Notes

- Đã tạo mới 6 tệp cô lập theo chuẩn `RFX-1` (`INV-2`): `internal/service/document/external_upsert_custom.go`, `internal/ext/sync/models.go`, `internal/ext/sync/service.go`, `internal/ext/sync/handler.go`, `internal/ext/sync/service_test.go`, `internal/ext/sync/handler_test.go`; cập nhật `internal/router/custom_routes.go`, `internal/router/custom_routes_test.go`, `internal/router/custom_routes_boundary_test.go`.
- `ensureMarkdownExtension` chỉ giữ nguyên đuôi `.md`, `.markdown`, `.txt` và nối `.md` cho các đuôi khác (như `win.ini` -> `win.ini.md`, `passwd` -> `passwd.md`) để `content_markdown` luôn được parse đúng định dạng Markdown, tránh định tuyến nhầm sang parser khác.
- Lưu ý môi trường test BuildKit (`ragflow-go-builder:wave6`): base image này cũ hơn `PACK-1A` nên `Dockerfile.test-dev2` cần `COPY conf /ragflow/conf` và `COPY internal/ext /ragflow/internal/ext` để đủ `conf/models` và `internal/ext/schema`.
- Kết quả chạy kiểm thử Go CGO (Docker BuildKit): `ragflow/internal/ext/sync` PASS (`0.443s`), `ragflow/internal/service/document` PASS (`11.465s`), `ragflow/internal/router` PASS (`0.063s`), `ragflow/internal/deepdoc/native` PASS; `audit_upstream_delta.ps1 -SkipFetch` báo `RFX-02 custom slot violations : 0`.
- Matrix Test Audit (UP-01..08): toàn bộ 8 hàng trong I/O & Edge-Case Matrix đều có test đối ứng chạy thực thi và PASS 100% không bị skip (`TestUpsertCreateThenUnchangedWithReorderedMeta`, `TestUpsertMetaOnlyAndContentChangeAutoParseFalseAndTrue`, `TestUpsertConcurrentSameKeySerializesWithoutDuplicateError`, `TestValidationAndFilenameSanitization`, `TestHandlerBadRequestCases`, `TestHandlerAuthAndDatasetACL`, `TestUpsertConnectorCoexistenceAndValidation`, `TestDanglingSyncMapRowRecoveryOnPutAndDelete`, `TestDeleteIdempotentFullCleanup`, `TestHandlerPutAndDeleteHTTPStatuses`, `TestExplicitGORMParameterBindingAndMySQLOnConflictDryRun`, `TestPack1BUpsertAPINotRegisteredAndUpstreamRoutesPreserved`, `TestCustomRoutesWrongMethodsAndPack1BReturnJSON404`).

## Plan Change Log

## Review Triage Log

### 2026-12-30 — Review pass 1 (`blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`)
- verdicts: 16 findings — high 1, medium 3, low 5, false 7, maybe-false 0
- findings:
  - `[high]` `[patch]` `Handler.resolveService` (`internal/ext/sync/handler.go:57-65`) đọc `h.service` ngoài `h.once.Do` gây data race ở các request đầu tiên song song — Đã bỏ fast-path ngoài `h.once.Do`, luôn đi qua `h.once.Do` và thêm `TestHandlerLazyResolveServiceRaceFree` kiểm chứng với `-race`.
  - `[medium]` `[patch]` `Service.Delete` (`internal/ext/sync/service.go:272-298`) có thể giữ lock theo `candidateDocID` cũ nếu `PUT` đồng thời đổi `external_document_sync_map.document_id` trước khi vào lock — Đã bổ sung vòng re-acquire lock khi `targetDocID != lockDocID` sau re-read trong lock.
  - `[medium]` `[patch]` `Service.Upsert` (`internal/ext/sync/service.go:217-240`) đổi `connector_id` trên cùng khóa nguồn để lại document cũ mồ côi gây trùng chunk — Đã bổ sung `cleanupOrphanDocument` sau khi nhả lock mới (tránh deadlock) kiểm tra không còn map row tham chiếu rồi xóa sạch doc cũ, kèm test `6e` trong `TestUpsertConnectorCoexistenceAndValidation`.
  - `[medium]` `[patch]` Thiếu HTTP-level test cho `connector_id` (`400` unlinked, `403` foreign tenant, `DELETE ?connector_id=...`) tại `internal/ext/sync/handler_test.go` — Đã bổ sung `TestHandlerConnectorIDPutAndDelete` kiểm tra đầy đủ bề mặt HTTP.
  - `[low]` `[patch]` `content_sha256` chỉ gồm khoảng trắng (`"   "`) bị bỏ qua thay vì trả `400` (`internal/ext/sync/models.go:173`) — Đã đổi sang kiểm tra `in.Body.ContentSHA256 != ""` trước khi trim và thêm case test.
  - `[low]` `[patch]` `updateExternalDocument` xóa `previousSource.Location` chưa ràng buộc prefix `sync/` (`internal/service/document/external_upsert_custom.go:368`) — Đã thêm điều kiện `strings.HasPrefix(*previousSource.Location, "sync/")`.
  - `[low]` `[patch]` `connector.Source` so sánh phân biệt hoa/thường (`internal/ext/sync/service.go:342`) — Đã đổi sang `strings.EqualFold(strings.TrimSpace(connector.Source), connectorSourceRestAPI)`.
  - `[low]` `[patch]` `DeleteResponse.ConnectorID` trả `nil` khi query không truyền `connector_id` nhưng sync map row bị xóa có `ConnectorID` (`internal/ext/sync/service.go:315`) — Đã giữ lại `existingMap.ConnectorID` trong response khi `norm.connectorID == nil`.
  - `[false]` `[reject]` Thứ tự `applyExternalMetadata` trước `StartParseDocuments` khi `auto_parse=true` — Khớp có chủ ý với `sync_document.go:252-265` để worker bất đồng bộ đọc được metadata mới ngay khi nhận task; nếu parse lỗi thì `content_hash=""` bảo đảm retry tự phục hồi.
  - `[false]` `[reject]` `datasetversion` chỉ gọi trên `insertExternalDocument` — Khớp 100% `sync_document.go:173-180` vs `updateSyncDocument`.
  - `[false]` `[reject]` `WithDB` tách khỏi `dao.DB` ở `DocumentService` — Production không truyền `WithDB` nên dùng chung `dao.GetDB()`; toàn bộ repo dùng chung `dao.DB`.
  - `[false]` `[reject]` `SanitizeExternalFilename` với tên bắt đầu bằng `.` hoặc dài 254 bytes — Đã kiểm chứng `.md` -> `md.md`, `a/b/..` -> fallback an toàn, 254+`.md` cắt đúng 255 bytes bằng `utility.TruncateFilename`.
  - `[false]` `[reject]` `Rule 1` trả `unchanged` khi chỉ đổi `filename` mà `content_sha256` & `meta_fields` không đổi — Đúng 100% `CONTRACT-02` Section 2.1 Quy tắc 2.
  - `[false]` `[reject]` `updateExternalDocument` để `content_hash = ""` khi downstream fail — Thiết kế chống skip nhầm bản ghi lỗi có chủ ý giống `sync_document.go:236-243`.
  - `[false]` `[reject]` HTTP 500 trả `err.Error()` khi task đang `RUNNING` — Khớp convention `internal/handler/document.go` và không mở rộng mã HTTP ngoài `CONTRACT-02`.
  - `[low]` `[reject]` Tên hàm `TestRouterSetupHasNoDuplicateMethodPathRoutesAndRegistersAll25CustomRoutes` còn chứa `25` dù đã nâng lên `27` — Cosmetic; giữ tên hàm cũ tránh phá tham chiếu đối chiếu từ `PACK-1A`.

### 2026-12-30 — Follow-up Review pass 2 (`blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`)
- verdicts: 0 new findings — high 0, medium 0, low 0, false 0, maybe-false 0 (toàn bộ 8 bản vá Pass 1 đã được kiểm tra lại trên diff mới: 0 secondary regression, 0 leak lock trên `Delete` retry loop và `Upsert` `releaseLock`/`cleanupOrphanDocument`, `Handler.resolveService` vượt `go test -race` với 16 goroutines, 100% bề mặt HTTP + Service + Router được phủ test thực thi).

## Auto Run Result

- Status: built
- Summary: Đã triển khai trọn vẹn cổng `UPSERT_API` idempotent (`PUT` / `DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key`) theo `CONTRACT-02` Section 2 trong gói cô lập `internal/ext/sync/`, thin adapter `internal/service/document/external_upsert_custom.go`, và đăng ký đúng 2 route trên nhóm `datasets` (`AuthMiddleware + ToggleDataset`) trong `internal/router/custom_routes.go` với 0 dòng sửa `router.go`, `sync_document.go`, `internal/ext/schema/*`, hay `internal/migration/v000*.go`.
- Files changed:
  - `internal/service/document/external_upsert_custom.go` — Thin adapter trên `*DocumentService` tái sử dụng lock/storage/metadata/parse/delete và luôn xóa chunk cũ khi đổi nội dung kể cả `auto_parse=false`.
  - `internal/ext/sync/models.go` — DTO `PUT`/`DELETE`, validation độ dài & khớp khóa & SHA-256, canonical sorted JSON SHA-256 cho `meta_fields`, và sanitize filename an toàn đuôi `.md`/`.markdown`/`.txt`.
  - `internal/ext/sync/service.go` — Nghiệp vụ `Upsert`/`Delete` idempotent đủ 5 quy tắc, kiểm tra ACL dataset (`OperationUpdate`/`OperationDeleteContent`), xác minh `connector2kb` & hội tụ `DocumentIDResolver` với `RestAPIConnector`, chống TOCTOU lock và dọn orphan document khi đổi `connector_id`, bind GORM tường minh + `clause.OnConflict`.
  - `internal/ext/sync/handler.go` — Gin HTTP handlers `UpsertExternalDocument` và `DeleteExternalDocument` (lazy init `sync.Once` race-free), trả HTTP status chuẩn (`201`/`200`/`400`/`401`/`403`/`404`/`500`) qua `common.Respond`.
  - `internal/ext/sync/service_test.go` — Unit test đầy đủ cho `UP-01..04`, `UP-06..08`, concurrency 10 goroutines, task `RUNNING`, dọn orphan document khi đổi `connector_id`, và GORM DryRun explicit binding + MySQL `ON DUPLICATE KEY UPDATE` (`INV-4`).
  - `internal/ext/sync/handler_test.go` — HTTP-level tests cho `UP-01`, `UP-04`, `UP-05` (401/403/404 & read-only), `UP-06` (`connector_id` 400/403/201/200), `UP-08`, và `TestHandlerLazyResolveServiceRaceFree`.
  - `internal/router/custom_routes.go` — Đăng ký `PUT`/`DELETE /:dataset_id/documents/external/:source_key` trong nhóm `datasets` (`ToggleDataset()`).
  - `internal/router/custom_routes_test.go` — Cập nhật `TestCustomV1RoutesRegisteredWithAuthAndToggleMiddleware` và `TestPack1BUpsertAPINotRegisteredAndUpstreamRoutesPreserved` xác nhận `PUT`/`DELETE` đăng ký với `AuthMiddleware + ToggleDataset`, `GET`/`POST` trả `404`.
  - `internal/router/custom_routes_boundary_test.go` — Cập nhật bảng 27 custom routes, kiểm chứng không xung đột sibling `:document_id/metadata/config` và `:document_id/chunks`, và cập nhật `TestCustomRoutesWrongMethodsAndPack1BReturnJSON404`.
- Review findings breakdown:
  - Pass 1: 16 findings — 8 patched (`1 high`, `3 medium`, `4 low`), 0 deferred, 8 rejected (`7 false`, `1 low` cosmetic).
  - Follow-up Pass 2: 0 new findings (`0 high`, `0 medium`, `0 low`) — hội tụ sạch.
- Follow-up review recommendation: `false` (Pass 1 đã khuyến nghị follow-up do patch `1 high` + `3 medium`; Follow-up Pass 2 đã chạy hoàn tất với `0 high`, `0 medium`, `0 low` patched).
- Verification performed:
  - Docker BuildKit (`ragflow-go-builder:wave6`): `./build.sh --test ./internal/ext/sync/... ./internal/service/document/... ./internal/router/...` -> PASS 100% (`ragflow/internal/ext/sync` `0.528s`, `ragflow/internal/service/document` `11.962s`, `ragflow/internal/router` `0.061s`, `ragflow/internal/deepdoc/native` `0.005s`, `croptest` `0.005s`).
  - Race detector: `./build.sh --test -race ./internal/ext/sync/...` -> PASS 100% (`7.912s`, 0 data races).
  - RFX-02 audit: `audit_upstream_delta.ps1 -SkipFetch` -> `RFX-02 custom slot violations : 0` (`Zero migration ID collisions`).
- Residual risks:
  - Kiểm thử sống E2E trên Docker Desktop `:3060` cùng MySQL thật (`GET_LOCK` phân tán) và MinIO/Infinity thật thuộc phạm vi Story 7 (`LIVE GATE M2`), chưa chạy trong pha Targeted-In-Dev của Story 2.

## Design Notes

- **Hội tụ `content_hash` vs `content_sha256`:** `document.content_hash` lưu `xxh3.Hash128(blob)` (32 hex) để tương thích 100% với `RestAPIConnector.contentFingerprint` (`Skip` ngay khi Pull lặp lại), còn `external_document_sync_map.content_sha256` lưu `sha256(content_markdown)` (64 hex) theo `CONTRACT-02`. Khi `RestAPIConnector` đã tạo `docID` trước khi có dòng `external_document_sync_map`, lần `PUT` đầu kèm `connector_id` phát hiện `existing != nil`: nếu `existing.ContentHash == xxh3(blob)` thì chỉ đồng bộ metadata + ghi sync map row (`200 updated`, `0` re-parse), ngược lại cập nhật blob + xóa chunk cũ + ghi sync map row (`200 updated`).
- **Tách thứ tự lock chống deadlock:** `AcquireExternalSyncLock(ctx, docID)` khóa ngoài cùng bao trọn đọc/ghi `external_document_sync_map` và `document` (dùng key `"sync-document:" + Hash128(docID)` trên SQLite và `GET_LOCK` trên MySQL), độc lập với `lockDocumentParse(docID)` bên trong `StartParseDocuments`/`clearDocumentParseResults`/`deleteDocumentFull`.
- **Lazy default handler trong `custom_routes.go`:** `extsync.NewDefaultHandler()` dùng `sync.Once` khởi tạo `document.NewDocumentService()` tại lần gọi HTTP đầu tiên thay vì trong `Router.Setup()`, giữ `newTestRouterEngine` trong `custom_routes_test.go` không chạm `dao.DB`/`knowledge_compile.InitializePublisher` khi kiểm thử routing thuần.
- **Chuẩn hóa `source_namespace` & `filename`:** `source_namespace` mặc định `"default"` khi bỏ trống (giới hạn `<= 96` bytes, không chứa `/`, `\`, `..`, control chars). `filename` ưu tiên `req.Filename` -> `req.Title` -> `source_key` -> `"document.md"`, thay `\` bằng `/`, cắt `path.Base`, lọc ký tự không an toàn, và gắn đuôi `.md` nếu thiếu hoặc extension không được `utility.FilenameType` hỗ trợ (như `passwd` từ `../../etc/passwd` -> `passwd.md`).

## Verification

**Commands:**
- `docker buildx build --progress=plain --build-arg CACHE_BUST=<ts> -f "D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.test-dev2" "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-2"` -- expected: `./build.sh --test ./internal/ext/sync/... ./internal/service/document/... ./internal/router/...` exit 0, toàn bộ test PASS.
- `powershell -ExecutionPolicy Bypass -File "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-2\.agents\skills\ragflow_merge_upstream\scripts\audit_upstream_delta.ps1" -SkipFetch` -- expected: `RFX-02 custom slot violations : 0`.
- `git diff --name-only` -- expected: chỉ chứa các file được phép trong phạm vi Story 2, 0 file bị cấm.
