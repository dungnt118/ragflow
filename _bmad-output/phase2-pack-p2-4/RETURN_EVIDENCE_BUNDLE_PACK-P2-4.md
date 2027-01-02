# Return Evidence Bundle — `PACK-P2-4`: RagFlowMaster Backend `internal/ext/` (T0 Cache FAQ + Vá `A5`, Telemetry & Recovery)

- **Gói triển khai:** `PACK-P2-4` (`CONTRACT-04 v1.0.0` · `RFX-2`)
- **Kho mã nguồn:** `d:\PROJECTS\RagFlowMaster`
- **Nhánh làm việc:** `feat/pack-p2-4-t0-cache-stabilize` (tách từ `patch/upstream-wave-20261231 @ c72f16371`)
- **Commit mã nguồn:**
  - `3a7e06dd6` — `feat(ext): implement PACK-P2-4 agent T0 FAQ cache, A5 anti-loop, provider telemetry, and stale RUNNING recovery`
  - `9f5d77a32` — `fix(ext/t0cache): preserve Message markdown attachments in Agent FAQ T0 cache and strip volatile DSL keys`
- **Phiên bản đang chạy (`:3060` & `https://faq.demego.vn` Stack `#110`):** `v1.1.0-pack-p2-4-9f5d77a32`
- **Image Production đã push & deploy:**
  - `dungnt118/freepbx:ragflow-pack-p2-4-9f5d77a32`
  - `dungnt118/freepbx:ragflow`
  - Digest: `sha256:91de86bc91db853fb0f87eae3ea6f13232bda8e4f1154bacd4dfaa49d8eff9c0`
- **Trạng thái Governance (`NO SELF-SIGN-OFF`):**
  - `0` chỉnh sửa trong `e:\HEADLESS_CORE_2025\AIGateway-Codinator\`.
  - `0` thao tác đóng/cập nhật task trên BO-Demego (chờ Control Brain thẩm định độc lập).

---

## 1. Kiểm Chứng Bất Biến Thép (`RFX-02`, Kiến Trúc Cô Lập, An Ninh Production)

| Bất biến | Tiêu chuẩn | Kết quả đo thực tế | Trạng thái |
|---|---|---|---|
| `RFX-02 = 0` | `0` file custom trong `internal/migration/v000*.go`; `0` trùng ID migration | `RFX-02 custom slot violations : 0`, `database_version = 2`, `custom_schema_version = rfx02_001..003` nguyên vẹn | **PASS** |
| Go-only & Phạm vi | `0` mã Python mới; `0` đụng `web/src/ext/widget-v2/` | `22` file thay đổi, `0` file `.py`, `0` file `web/` | **PASS** |
| Cô lập `internal/ext/` | Logic mới nằm trong `internal/ext/`, thin-seam lõi ≤ 3 dòng/điểm móc | 4 gói mới trong `internal/ext/` (`agentguard`, `telemetry`, `recovery`, `t0cache`) + 3 adapter `*_custom.go`; bảng thin-seam bên dưới | **PASS** |
| An ninh Prod (`M4-4`) | `ALLOW_ANY_HOST=0`, `0` PAT cứng, `0` connector BO (`DEC-03`) | `ALLOW_ANY_HOST=0` trong container `ragflow`; `mcp_server`: `0` literal Bearer (`1a09772a...` dùng `TEMPLATE_PLACEHOLDER`, `ed5dcdc1...` `QLTN-Sandbox-UserMcp` chế độ `dynamic` + `NO_BEARER_IN_HEADERS`); `bo_connectors = 0` | **PASS** |
| Agent Prod `dcfab15b...` | `strict_origin_check=true`, `token_budget=64000`, `dynamic_mcp_auth_enabled=true` | `token_budget: 64000`, `widget_auth_config: {"allowed_parent_origins":["https://*.sandbox.demego.vn"],"dynamic_mcp_auth_enabled":true,"stream_tool_narration":true,"strict_origin_check":true}` | **PASS** |
| Chống ô nhiễm T0 Cache | 0% cache lượt gọi User-MCP; khóa `(canvas_id, kb_ids_hash, kb_revision, normalized_query)` + cô lập `mcp_mode` | Đã chứng minh qua unit test, E2E `RunAgent`, Local `:3060` và Prod live với `X-MCP-Authorization` | **PASS** |

### Bảng Thin-Seam Tại Khung Lõi Upstream (`pre-pack-p2-4-20270102..9f5d77a32`)

| File lõi | Điểm móc | Số dòng logic |
|---|---|---|
| `internal/agent/component/agent.go` | `extagentguard.WrapReActLoop(...)` (1 dòng) + `exttelemetry.BuildChatModelInfo(...)` tại primary & backup model (2 dòng thay thế tại chỗ) | ≤ 1 dòng/điểm |
| `internal/agent/component/llm.go` | `exttelemetry.BuildChatModelInfo(...)` trong `Invoke` & `Stream` (2 dòng thay thế tại chỗ) | 1 dòng/điểm |
| `internal/agent/tool/mcp.go` | `extt0.MarkMCPToolCalled(ctx, m.mcpTool.Name)` tại `InvokableRun` | 1 dòng |
| `internal/ingestion/service/doc_state.go` | `extt0.BumpKBRevision(ctx, r.KbID)` sau `ApplyDocCounts` | 1 dòng |
| `internal/ingestion/service/ingestion_service.go` | `e.recoverStaleRunningTasksBestEffort(e.ctx, true)` lúc khởi động + `errors.Join(err, e.recoverStaleRunningTasks(ctx, false))` trong `reconcileStaleTasks` | 1 dòng/điểm |
| `internal/service/token_analytics.go` | `providerName, modelName = exttelemetry.ResolveProviderAndModel(...)` trong `RecordUsageSync` | 1 dòng |
| `internal/service/agent.go` | `prepareAgentT0Cache(...)` (3 dòng kiểm tra hit) + `storeAgentT0Cache(...)` (1 dòng) | ≤ 3 dòng/điểm |
| `internal/service/t0_cache.go` | Thêm trường `Attachment map[string]interface{}` vào `T0CacheEntry` | 1 trường |

*(Móc nội bộ trong extension: `internal/ext/mcp/signal.go` +1 dòng `extt0.MarkAuthSignal(ctx)`; `internal/ext/sync/service.go` +3 điểm gọi `extt0.BumpKBRevision(ctx, kbID)` khi upsert/update/delete).*

---

## 2. Kết Quả `audit_upstream_delta.ps1 -SkipFetch` & `go test`

### 2.1. `audit_upstream_delta.ps1 -SkipFetch` (trên `9f5d77a32`)

```text
Branch       : feat/pack-p2-4-t0-cache-stabilize @ 9f5d77a32 (2027-01-02)
Target       : upstream/main @ 3ddb91079 (2026-12-31)
Merge-Base   : 43ee1ef65 (2026-12-07) - v1.1.0

--- [1] DB MIGRATION AUDIT (RFX-02) ---
Upstream new migrations : 30
RFX-02 custom slot violations : 0
  [OK] Zero migration ID collisions.

--- [5] RFX-1 EXTENSION ISOLATION HEALTH ---
Total custom files : 776 (Added: 242 | Modified Core: 534 | Invasive Ratio: 68.8%)
Core spine files modified > 15 lines : 283
```

*(Tỷ lệ xâm lấn cải thiện từ `69.8%` → `68.8%`; số file lõi sửa > 15 dòng giữ nguyên `283` — không làm tăng thêm dù 1 file).*

### 2.2. Go Unit Tests (`./build.sh --test` qua BuildKit)

Tất cả **10/10 gói** trong `./internal/ext/...` và toàn bộ các gói liên đới **PASS 100% (0 FAIL)**:

- `ragflow/internal/ext/agentguard` — PASS (solo-KB dừng sau 1 lần tìm rỗng, hybrid KB+MCP chặn lặp câu hỏi rỗng & hard-stop bước 2, strip `ToolCalls` cứng đầu trên cả `Generate` và `Stream`, câu từ chối VI/EN).
- `ragflow/internal/ext/telemetry` — PASS (tra UUID `tenant_model.id`, `tenant_model_instance.id`, `(tenant_id, model_name, model_type)`, `tenant_llm`, catalog & prefix map + TTL cache 60s).
- `ragflow/internal/ext/recovery` — PASS (requeue task `RUNNING` treo quá hạn sang `SCHEDULED`, bỏ qua task đang có local claim / broker bận / KV progress tươi, chuyển `FAILED` + `document.progress = -1` khi vượt `MaxRetries`).
- `ragflow/internal/ext/t0cache` — PASS (key `(canvas_id, kb_ids_hash, kb_revision, normalized_query)` + `dsl_hash` lọc khóa động + `mcp_mode` tách `auth`/`no_auth`, 3 lớp chặn lưu khi có MCP / auth signal / non-retrieval tool / 0 chunk, `BumpKBRevision` hủy cache tức thì).
- `ragflow/internal/ext/gateway`, `locale`, `mcp`, `schema`, `scope`, `sync` — PASS 100%.
- Các gói liên đới: `./internal/agent/component`, `./internal/agent/tool`, `./internal/ingestion/service`, `./internal/service` (bao gồm `TestRunAgent_T0CacheFAQHitInvalidationAndMCPBypass` với `output_format: "markdown"`, KB invalidation, 2 User A/B User-MCP 0% rò rỉ và `RecordUsageSync` resolve UUID), `./internal/router`, `./internal/deepdoc/native/...` — PASS 100%.
- Binary sanity check: `/ragflow/bin/ragflow_server --help` — **PASS (exit 0)**.

---

## 3. Bằng Chứng Thực Nghiệm 4 Đầu Việc (Local `:3060` & Production `https://faq.demego.vn`)

### 3.1. Đầu việc 1 — Vá Anti-Loop `A5` (Câu hỏi ngoài KB thoát gọn ≤ 2 bước)

- **Cơ chế (`internal/ext/agentguard/loop_guard.go`):** Bọc `ToolCallingChatModel` + `BaseTool` trong `runEinoReActAgent`: dừng ngay sau 1 lượt retrieval rỗng với Agent thuần KB; hướng dẫn ở lượt 1, short-circuit truy vấn lặp và hard-stop tại lượt 2 với Agent hybrid KB+MCP; áp `ToolChoiceForbidden` + strip `ToolCalls` cứng đầu + fallback câu từ chối lịch sự đúng ngôn ngữ trên cả `Generate` và `Stream`.
- **Thực nghiệm Local `:3060` (Agent `2350a86b453f42a62c01f8ce5124fa8f`):**
  - Câu ngoài KB tổng quát: `0` tool call, thoát gọn lịch sự, `errs=[]`.
  - Câu ngoài KB sát miền tòa nhà (*"quy định đăng ký bãi đáp trực thăng cá nhân trên sân thượng và mức phí đậu trực thăng năm 2030"*): `1` lần gọi `search_my_dateset` (≤ 2 bước), trả lời từ chối lịch sự tiếng Việt, `errs=[]`, không lỗi `exceeds max steps`, `t0_cache_hit=None` (không cache câu từ chối 0 chunk).
- **Thực nghiệm Production `https://faq.demego.vn` (Agent `dcfab15b42b541fa95208b73822acc01`):**
  - Câu hỏi bãi đáp trực thăng trên sân thượng năm 2030: `elapsed_ms=12937ms`, `tools=1` (`['search_my_dateset']` ≤ 2 bước), `errs=[]`, không lỗi `exceeds max steps`, trả lời từ chối lịch sự tiếng Việt rõ ràng.

### 3.2. Đầu việc 2 — Sửa Telemetry `llm_usage_log.provider_name = 'Unknown'`

- **Cơ chế (`internal/ext/telemetry/provider_resolver.go`):** Truyền `BuildChatModelInfo(...)` vào `models.NewChatModelWithInfo` và gọi `ResolveProviderAndModel(...)` trong `TokenAnalyticsService.RecordUsageSync` với 5 tầng tra cứu (`tenant_model.id` UUID → `tenant_model_instance.id` → `(tenant_id, model_name, model_type)` → `tenant_llm` → `ProviderManager`/prefix) kèm TTL cache 60s.
- **Thực nghiệm Local `:3060`:** `10/10` dòng `llm_usage_log` mới ghi đúng `Gemini` / `Cohere`, `0` dòng `'Unknown'`.
- **Thực nghiệm Production `https://faq.demego.vn` (Agent `dcfab15b...` cấu hình `llm_id = 9bb8cdc6b819487f862afabf14c412ff`):**
  - **Tổng hậu deploy (30 phút gần nhất):** **`152/152` dòng ghi đúng tên nhà cung cấp, `0` dòng `'Unknown'`!**
  - Mẫu phân rã trên Production:

| `provider_name` | `model_name` | `model_type` | `app_type` | Số dòng (cửa sổ 20 phút) | Tổng tokens |
|---|---|---|---|---:|---:|
| `Gemini` | `gemini-3.8-flash` | `chat` | `agent` | 45 | 339,296 |
| `Gemini` | `gemini-embedding-001` | `embedding` | `agent` | 36 | 9,919 |
| `Cohere` | `rerank-v3.5` | `rerank` | `agent` | 29 | 442,432 |
| `Gemini` | `gemini-3.8-flash` | `chat` | `chat` | 5 | 14,667 |
| `Gemini` | `gemini-embedding-001` | `embedding` | `ingestion` | 5 | 2,757 |
| **`Unknown` / rỗng** | — | — | — | **0** | **0** |

### 3.3. Đầu việc 3 — Recovery Tự Động Task Ingestion Treo `RUNNING`

- **Cơ chế (`internal/ext/recovery/running_recovery.go` + `internal/ingestion/service/running_recovery_custom.go` + `internal/service/ingestion_task_recovery_custom.go`):**
  - Quét tại startup (`StartupGrace = 30s`) và định kỳ trong `reconcileStaleTasks` (`LeaseTimeout = 10m`).
  - Bỏ qua an toàn nếu broker còn message (`!BrokerIdle`), task đang thuộc worker nội bộ (`IsLocallyClaimed`), hoặc KV `ingest:progress:<pipelineLogID>` vừa được cập nhật.
  - Dùng CAS `ClaimStaleStatus` + `UpdateStatusIfCurrent(RUNNING -> SCHEDULED)` để requeue tối đa `MaxRetries = 2`; vượt ngưỡng sẽ chốt `FAILED` và đặt `document.progress = -1` để giải phóng khóa `409 DOCUMENT_BUSY`.
- **Thực nghiệm Local `:3060` (tái hiện sự cố thật end-to-end):**
  1. Bơm task `RUNNING` bị treo 15 phút trên tài liệu đồng bộ ngoài → gọi `PUT /api/v1/ext/sync/upsert` nhận đúng `HTTP 409 DOCUMENT_BUSY` (`Retry-After: 10`).
  2. Khởi động lại container `ragflow-server` → startup recovery phát hiện tức thì và ghi log `"running recovery: requeued stranded RUNNING ingestion task"`, tự xử lý dứt điểm task treo.
  3. Gọi lại `DELETE /api/v1/ext/sync/documents/...` thành công `HTTP 200 deleted` (không còn kẹt `409` vĩnh viễn).
- **Trạng thái Production `https://faq.demego.vn`:** `SELECT COUNT(*) FROM ingestion_task WHERE status='RUNNING'` = **`0`**.

### 3.4. Đầu việc 4 — Agent Canvas FAQ T0 Cache (`0đ`), KB Invalidation & 100% Bypass User-MCP

- **Cơ chế (`internal/ext/t0cache/agent_cache.go` + `internal/service/agent_t0_cache_custom.go`):**
  - Khóa cache: `tenant_id`, `canvas_id`, `release_version_id`, `kb_ids_hash`, `kb_revision` (kết hợp epoch Kvrocks `ragflow:t0cache:kb_rev:v1:<kbID>` + trạng thái DB `version/doc_num/chunk_num/update_time`), `normalized_query`, `dsl_hash` (đã loại các khóa động theo phiên `history/memory/path/messages/retrieval/globals[sys.*]`), `mcp_mode` (`none` / `no_auth` / `auth`), `enforced_doc_scope`, và `private_user` (khi KB có `permission="me"`).
  - Bảo toàn `outputs.attachment` (hỗ trợ nút `Message` với `output_format: "markdown"` trên Agent Production `dcfab15b...`).
  - **Cổng chặn ghi 3 lớp (`ShouldStore`):** Cấm tuyệt đối ghi cache nếu: (1) `ExecutionTrace` có `MarkMCPToolCalled`, `MarkAuthSignal`, hoặc `MarkLiveToolCalled`; (2) `state.Snapshot()` ghi nhận bất kỳ tool nào khác KB retrieval (`search_my_dateset` / `retrieval`); (3) không có chunk KB trong `reference` hoặc câu trả lời rỗng/lỗi.
  - **KB Invalidation tức thì:** `BumpKBRevision` móc vào `internal/ext/sync/service.go` (upsert, update metadata, delete) và `internal/ingestion/service/doc_state.go` (hoàn tất nạp chunk).

#### A. Thực nghiệm Local `:3060` (Cache HIT + KB Invalidation + MCP Bypass)

| Kịch bản | Độ trễ | `t0_cache_hit` | `usage.total_tokens` | Chunks | Dòng chat mới `llm_usage_log` |
|---|---:|:---:|---:|---:|---:|
| FAQ Turn 1 (MISS) | `11,290 ms` | `None` | `2,603` | 3 | +N |
| FAQ Turn 2 (chuẩn hóa chữ hoa/khoảng trắng — **HIT**) | **`35 ms`** | **`True`** | **`0`** | 3 | **`+0`** |
| Atlas `UPSERT_API` probe (`HTTP 201`) → FAQ Turn 3 (Invalidated — **MISS**) | `11,872 ms` | `None` | `2,658` | 3 | +N |
| Cleanup probe (`HTTP 200 deleted`) | — | — | — | — | — |
| `UAT_Agent_SmartCity_MCP_Tools` (`d6689010...`) Turn 1 & Turn 2 giống hệt | Live | **`None` / `None`** | Live | — | **100% Bypass** |

#### B. Thực nghiệm Live trên Production `https://faq.demego.vn` (Agent `dcfab15b42b541fa95208b73822acc01`)

| Kịch bản trên `https://faq.demego.vn` | Độ trễ | `t0_cache_hit` | `usage.total_tokens` | Tools / Signals | Dòng chat mới `llm_usage_log` |
|---|---:|:---:|---:|---|---:|
| FAQ CSKH (lặp lại trong TTL 300s — **HIT**) | **`195 ms`** | **`True`** | **`0`** | `tools=[]`, `ref_chunks=15`, `attachment=markdown` | **`+0`** |
| FAQ AN-01 Vé tháng xe — Turn 1 (MISS) | `40,289 ms` | `None` | `58,482` | `['search_my_dateset' x3]`, `ref_chunks=13`, `attachment=markdown` | `5` |
| FAQ AN-01 Vé tháng xe — Turn 2 (biến thể chữ thường/khoảng trắng — **HIT**) | **`282 ms`** (-99.3%) | **`True`** | **`0`** (-100% / tiết kiệm `58,482` tokens) | `tools=[]`, `ref_chunks=13`, `Answer identical: True` | **`+0`** (`chat_rows` giữ nguyên `5`) |
| **Cách ly `X-MCP-Authorization` Turn 1 (User A)** trên đúng câu hỏi đã cache ở `no_auth` | `29,193 ms` | **`None`** | Live | `['mcp_guide_overview_15', 'search_my_dateset']`, signal `mcp_auth_expired (TOKEN_EXPIRED)` | Live (**0% đọc nhầm cache `no_auth`**) |
| **Bypass User-MCP Turn 2 (User B)** với cùng câu hỏi + `X-MCP-Authorization` | `43,061 ms` | **`None`** | Live | `['mcp_guide_overview_15', 'search_my_dateset' x3]`, signal `mcp_auth_expired (TOKEN_EXPIRED)` | Live (**100% không cache lượt gọi User-MCP**) |

- Endpoint thống kê `GET https://faq.demego.vn/api/v1/cache/t0/stats`:
  ```json
  {"code":0,"message":"success","data":{"enabled":true,"ttl_seconds":300,"hits":4,"misses":18,"hit_rate":0.18181818181818182}}
  ```

---

## 4. Production Smoke Test, Backup SHA-256 & Quy Trình Rollback (`https://faq.demego.vn`)

### 4.1. Smoke Live `https://faq.demego.vn` (Stack `#110`, Endpoint `#3`)

- `GET https://faq.demego.vn/api/v1/system/healthz`: **`HTTP 200`** (cả 5 thành phần `mysql`, `kvrocks`, `elasticsearch`, `minio`, `nats` đều `ok`).
- `/ragflow/VERSION`: **`v1.1.0-pack-p2-4-9f5d77a32`**, ENV `ALLOW_ANY_HOST=0`.
- `strict_origin_check` trên `/api/v1/agentbots/dcfab15b42b541fa95208b73822acc01/inputs`:
  - `Origin: https://evil.example.com` → **`HTTP 403`** (bị chặn đúng chính sách).
  - `Origin: https://mulberrylane.sandbox.demego.vn` → **`HTTP 200`** (được phép).
- An toàn dữ liệu & bảng schema: `database_version = 2`, `custom_schema_version = rfx02_001..003`, `RUNNING` ingestion tasks = `0`, `bo_connectors = 0`, `0` PAT cứng trong `mcp_server`.

### 4.2. Backup & Rollback Artifacts

| Hạng mục | Đường dẫn / Tag | Kích thước / Giá trị | SHA-256 |
|---|---|---|---|
| Backup MySQL Production (`faq.demego.vn`) | `backups/ragflow-prod-pre-pack-p2-4-20270102-145504.sql.gz` | `14,523,977` bytes (61 bảng, đã kiểm gzip + `Dump completed`) | `9602320883f9aa48ee9963c03cda6b748cd0f7c8b8316a3b3469c18fa63b4771` |
| Backup Stack `#110` YAML | `backups/portainer-stack-110-pre-pack-p2-4-20270102-145504.yaml` | `12,239` bytes | — |
| Backup MySQL Local (`:3060`) | `backups/ragflow-local-pre-pack-p2-4-20270102-144811.sql.gz` | `18,233,058` bytes | `6e08a8da9bb9a17848af029179f2a03a819514d7a6e3aa9b6cc6aa345b17d579` |
| Git Rollback Tag | `pre-pack-p2-4-20270102` | `c72f16371` | — |
| Prod Host Rollback Docker Tag (Endpoint `#3`) | `dungnt118/freepbx:ragflow-rollback-pre-pack-p2-4-20270102` | `ImageID=sha256:5e071c3a17f9...` | — |
| Local Rollback Docker Tag | `ragflow-rollback:pre-pack-p2-4-20270102` | `f5a48ef61` | — |

**Quy trình Rollback tức thì (0 thay đổi schema DB):**
1. Đổi image service `ragflow` trong Portainer Stack `#110` về `dungnt118/freepbx:ragflow-rollback-pre-pack-p2-4-20270102` (đã tag sẵn trên host Endpoint `#3`, không cần pull lại) và redeploy stack.
2. Không cần rollback MySQL vì `PACK-P2-4` có `0` thay đổi schema (`RFX-02 = 0`); bản dump `.sql.gz` ở trên vẫn sẵn sàng nếu cần khôi phục dữ liệu.
