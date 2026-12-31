# Return Evidence Bundle — M4-RF-UPSTREAM-SYNC (M4-1 · Upstream Sync 6 Pha)

- **Nhánh:** `patch/upstream-wave-20261231`, tách từ `feat/connect-to-atlas @ 697f37d35` (nhánh gốc không bị sửa)
- **Commit mã nguồn cuối:** `f5a48ef61` (35 commit). Đã push lên `origin`, chưa mở PR.
- **Image đang chạy ở :3060:** build local từ `f5a48ef61`, phiên bản `v1.1.0-custom-wave5-101-gf5a48ef61`. Không push DockerHub, không deploy production.
- **Upstream đối chiếu:** `974852fbe` (`upstream/main`, 2026-12-31), merge-base `43ee1ef65` (v1.1.0)
- **Chiến lược đã duyệt:** `SELECTIVE_PATCH_BRANCH` kèm tách mã rủi ro thấp

## 1. Bảng trước/sau từ `audit_upstream_delta.ps1`

| Chỉ số | Trước (`697f37d35`) | Sau (`f5a48ef61`) |
|---|---|---|
| RFX-02 (file custom trong `internal/migration/v000*.go`) | 0 | **0** |
| Trùng ID migration | 0 | **0** |
| Tỷ lệ xâm lấn theo script | 75,8% (554 M / 177 A) | **69,8%** (532 M / 230 A) |
| Tỷ lệ chỉ tính file ta tự sửa | 68,8% (327 M / 148 A) | **58,4%** (261 M / 186 A) |
| PR upstream đã có trên nhánh | 58 | **89** |
| Xung đột nếu merge toàn bộ | 189 | 192 |
| File lõi bị sửa trên 15 dòng | 281 | 283 |

**Mục tiêu dưới 20% chưa đạt.** Có 66 file được trả về nội dung upstream, thấp hơn ước tính 85 ở Pha 3, vì phần Web cần nối lại import trên diện rộng quanh feedback và widget nên được để lại. Hai chỉ số cuối tăng nhẹ vì mỗi bản vá upstream được pick cũng tính là file bị sửa cho tới khi merge-base dịch chuyển. Mốc thực tế tiếp theo là khoảng 43% khi merge tag upstream kế tiếp.

## 2. Mã trùng đã gỡ (6 mục)

1. Đổi thứ tự trường trong `ChatChannelListResponse` (không có tác dụng).
2. Thẻ usage lúc nạp tài liệu trong `task_context.go` và `embedder.go`, vốn bị ghi đè trước khi dùng.
3. Nhiễu metadata trong `web/package-lock.json`.
4. CSS `safe-area` không nơi nào dùng.
5. Đổi tên khóa payload thừa trong `user-service.ts`.
6. Cắt tên tài liệu ở 5 connector, thay bằng bản upstream #23829, #23839, #23836.

Giữ lại theo đề xuất đã duyệt: khóa cũ `userId` khi xóa thành viên.

## 3. Bản vá upstream (28 bản vá + 3 bản thay thế, không kèm migration)

- **P0 bảo mật:** #23591 (không gửi API key đã lưu tới máy chủ lạ), #24435 (`POST /admin/reports` không còn mở công khai).
- **Mất dữ liệu / kẹt trạng thái:** #23282, #23297, #23429, #23505, #24011, #24153, #23592, #23141.
- **Độ chính xác và nội dung tiếng Việt:** #23323, #23547, #24538, #24355, #23550, #23415, #23416, #24308, #24136, #23840, #23830, #24454, #24457.
- **Runtime và Web:** #23713, #23925, #24004, #23390, #23553.

Các bản phải chỉnh tay đều có dòng `[fork adaptation]` trong commit: #23429, #23505, #24011, #23547, #24004, #24435.

## 4. Bản vá M1–M3 cấm làm rơi

Review độc lập đối chiếu từng mục trên mã cuối: tất cả còn nguyên và còn được nối dây (PACK-1A, PACK-1B, `c2ae1ca19`, `697f37d35`). Bộ làm sạch tên công cụ MCP của ta chặt hơn #24374 nên không lấy bản upstream.

## 5. Edge-case `DELETE /documents/external/:source_key` khi task RUNNING

Đo trực tiếp trên :3060 với dataset tạm, cùng một kịch bản:

| Bước | Trước | Sau |
|---|---|---|
| `DELETE` khi RUNNING | 500, dữ liệu nguyên vẹn | **409** + `Retry-After: 10`, dữ liệu nguyên vẹn |
| `PUT` nội dung mới khi RUNNING | 500 | **409**, không ghi gì |
| `PUT` chuyển key khi tài liệu cũ RUNNING | 201, tài liệu cũ **bị bỏ mồ côi** | **409** |
| `DELETE` cuối cùng | "deleted" nhưng **còn 1 tài liệu** tìm kiếm được | deleted, còn **0** |

Task đang xếp hàng cũng được dừng trước khi ghi. Test nằm ở `internal/ext/sync/document_busy_test.go`.

## 6. Kết quả kiểm tra

| Cổng | Kết quả |
|---|---|
| Go unit (`build.sh --test ./...`) | **170 gói PASS, 0 FAIL**, gồm `ext/mcp`, `ext/gateway`, `entity/models`, `agent/component`, `handler` (`bot_origin_test.go`) |
| Web lint | 0 lỗi, 487 cảnh báo (bằng mốc trước) |
| Web type-check | 0 lỗi |
| Web Jest | 319/319 suite, 2195/2195 test |
| Web build | PASS (trong Docker build) |
| `ragflow_server --help` | PASS |
| GATE-01..09 trước deploy (`697f37d35`) | 11/11 PASS |
| GATE-01..09 sau deploy (`f5a48ef61`) | **11/11 PASS**, `EXIT=0` |
| API template agent và pipeline | MD5 giống hệt trước/sau |
| Model Parity (pilot DSL, 7 canvas, 65 model, 3 dataset, 14 tài liệu) | **Giống hệt** trước/sau |
| Pilot `2350a86b...` | Trả lời đúng, có trích dẫn (2 câu thử, chưa chạy lại đủ 20 câu) |

```text
--- PASS: TestFullPlatform_GATE09_RerankAgentsMCPConnectorsSearchMemory (3.76s)
--- PASS: TestWave1_GATE01_CompilePauseAndResume (3.36s)
--- PASS: TestWave1_GATE02_FinOpsIngestionAttribution (4.15s)
--- PASS: TestWave1_GATE03_MetadataOperatorsAndCaseInsensitiveIn (14.79s)
--- PASS: TestWave1_GATE04_ZeroCrossScopeAndRBACBleed (44.17s)
--- PASS: TestWave2_GATE05A_TableChunkerRowsAndMultiLevelHeaders (1.22s)
--- PASS: TestWave2_GATE05B_DatasetIndexRebuild (8.89s)
--- PASS: TestWave2_GATE05C_ScanPDFOCRFallbackAndWikiPresets (9.25s)
--- PASS: TestWave3_GATE06_ModelFailoverTokenBudgetAndRerankDegrade (4.59s)
--- PASS: TestWave3_GATE07_T0CacheLiveRollbackAndWidgetOrigin (4.03s)
--- PASS: TestWave4_GATE08_CustomFeaturesAndGovernanceParity (0.30s)
PASS
EXIT=0
```

`ragflow-server` không khai báo healthcheck nên Docker chỉ hiện `Up`; endpoint `/api/v1/system/healthz` báo `ok` cho cả 5 phụ thuộc.

## 7. Backup và quay lui

- `backups/ragflow-local-pre-m4-wave7-20261231-145447.sql.gz` (55 bảng, trước mọi thay đổi) và `backups/ragflow-local-pre-deploy-f5a48ef61-20261231-163619.sql.gz`, đều có `.sha256`.
- Image quay lui: `ragflow-rollback:pre-m4-697f37d35`. `database_version` vẫn là 2 và không có bước schema mới, nên quay lui chỉ cần đổi image.

## 8. Sự cố trong lúc thực hiện

Khoảng 14:35 ngày 2026-12-31, một agent phân tích của phiên này chạy build trong container trái chỉ dẫn chỉ đọc. Ổ D: đầy và Docker Desktop dừng, kéo theo mọi container trên máy. Sau khi chủ máy dọn ổ đĩa: 55/55 bảng MySQL OK, ES xanh, GATE 11/11 PASS trên bản cũ. Không phát hiện mất dữ liệu của RAGFlow; dữ liệu của các dự án khác chỉ được kiểm tra ở mức container chạy lại.

## 9. Việc còn mở

1. **CONTRACT-02 chưa có mã 409.** Thiết kế dispatcher của Evidence Atlas coi 4xx (trừ 429) là lỗi vĩnh viễn. Cần thêm 409 là "thử lại được" trước khi Atlas gọi API này. Hiện chưa có mã Atlas nào chạy thật gọi tới.
2. **Task RUNNING mất worker vĩnh viễn** (hiếm) khiến 409 kéo dài tới khi dừng task và khởi động lại server. Lỗi có từ trước.
3. `CompleteSyncTask` có thể che một lượt đồng bộ đã xếp lịch sau khi resume thủ công và khởi động lại. Lỗi có từ trước, upstream sửa ở #23285.
4. `ALLOW_ANY_HOST=1` trong stack khiến bản vá SSRF #24004 chưa có tác dụng.
5. Các bản vá parser chỉ áp dụng cho tài liệu nạp lại sau nâng cấp.
6. `wiki_query` chưa kiểm tra scope lock (có từ trước, do triage báo, chưa tái hiện).
