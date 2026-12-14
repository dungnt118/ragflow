# Đặc tả Kỹ thuật Nền tảng Hệ kín — RagFlowMaster `v1.1.0-custom`

- **Phạm vi tài liệu:** Đặc tả kiến trúc, khắc phục triệt để lỗi kỹ thuật nền tảng, hoàn thiện công cụ tự phục vụ (Self-Serve Tooling) và cơ sở kiểm thử tự động trong **Hệ kín** trên nhánh `feat/mcp-outbound-dynamic-auth` (baseline commit `258ad7c1b`, tag `v1.1.0-custom`).
- **Tình trạng:** Đã loại bỏ hoàn toàn kế hoạch tổ chức con người, RACI và quy trình biên soạn/chuẩn hóa tài liệu thủ công.

---

## 1. Nguyên lý & Biên giới Hệ kín (Closed-Loop System Boundary)

1. **Giả định nền (Closed-World Assumption):** Toàn bộ tài nguyên tri thức đầu vào đã sẵn có và đầy đủ trong hệ kín (bao gồm corpus đang vận hành hiện tại kết hợp với bộ synthetic golden fixtures đóng băng để kiểm chứng tự động).
2. **Trong phạm vi (In Scope):**
   - Giải quyết triệt để **100% lỗi kỹ thuật nền tảng đã kiểm chứng (`CRIT-01 .. CRIT-11`)** ở tầng Go Backend, Ingestion Pipeline, Agentic RAG, Canvas Runtime, Cache/Security và Frontend UI.
   - Đồng bộ 3 commit chọn lọc từ `upstream/main` (`18907ff8d`, `0e8e5a0e8`, `e79495805`) nhằm nâng cấp chia bảng có giữ header đa cấp và tái lập chỉ mục dataset quy mô lớn.
   - Thiết lập **Cơ sở Kiểm thử Hệ kín (Closed-Loop Verification Harness)** chạy hoàn toàn tự động bằng Go CGO Unit Tests + Docker Desktop `:3060` E2E (`//go:build e2e`) với dữ liệu fixture cô lập, không phụ thuộc nhập liệu thủ công từ con người.
   - Cung cấp **Bộ Công cụ Tự phục vụ (Self-Serve UI/API/CLI)** đầy đủ (khai báo schema metadata động, bulk tagging, trình test filter trực tiếp, pause/resume/rebuild index, chọn Wiki YAML preset, cấu hình failover/budget/cache, rollback phiên bản live, truy vết FinOps & Session Feedback Audit) để đội ngũ người thật sau này tự vận hành và làm giàu tri thức theo cách riêng mà không vướng lỗi nền tảng.
3. **Ngoài phạm vi (Out of Scope):**
   - Phân công nhân sự, ma trận RACI, lịch họp định kỳ, kế hoạch viết/chuẩn hóa tài liệu hoặc quy trình duyệt nội dung bởi con người.
   - Thêm mới mã Python vào codebase hoặc test harness (tuân thủ `AGENTS.md`: Go-only backend + TypeScript/React frontend).

---

## 2. Hiện trạng Hệ kín & Ma trận Lỗi Kỹ thuật Đã Kiểm chứng (`v1.1.0-custom`)

### 2.1. Baseline vận hành hiện tại của hệ kín

- **Knowledge Bases (4 KB):**
  - `DEMEGO-BA-GIT` (`8943e2e00b0e40458228fd770095f025`): `1.293` docs / `21.324` chunks, `embd_id=558c11e53f084170942bef9fcd1eb5ba`, `compile_docs=0`.
  - `CMS-QLTN` (`f15c9d63a555407fa5b8416ba667400d`): `816` docs / `7.477` chunks, `embd_id=558c11e53f084170942bef9fcd1eb5ba`, `compile_docs=1`.
  - `QLTN-NGANH-SOP-GOLDEN` (`e63b2743bb4c4e55b5ca0b08fe30e3d7`): `16` docs / `48` chunks, **legacy `embd_id=gemini-embedding-001@RAG-Gemini@Gemini`**.
  - `BO-DOCUMENT-DEMEGO` (`8d312f170e6746bca59b34524d134358`): `8` docs / `6` chunks, `parser_id=qa`.
- **Chat Dialogs & Agent Canvases:**
  - 2 Dialog (`BA-QA`, `QLTN-FAQ-NOIBO`): `rerank_id=""`, `top_n=8`, `similarity_threshold=0.2`, `llm_id=11e5f8bf9eff491eb3792926f060ae94` (`deepseek-v4-flash`).
  - 2 Agent Canvases (`QLTN-Bot-Tri-Thuc-Toan-Nganh`, `Agent - MulberryLane-Sandbox`): kiến trúc 3 node (`begin -> Agent -> Message`).
- **Models (`tenant_model.model_type` bitmask):**
  - Bitmask: `Chat=1`, `Embedding=2`, `Speech2Text=4`, `Image2Text=8`, `Rerank=16`, `TTS=32`, `OCR=64`, `Decision=128`, `Scoring=256`.
  - **0 Rerank model (`16`)** được đăng ký; đang có `deepseek-v4-flash/pro`, `gemini-embedding-001` + OpenAI embeddings, `whisper-1`, và >30 model chat/vision (`gemini-3.1-flash-lite`, `gemini-3.5-flash`, `gpt-5-nano`, `claude-haiku-4-5`, `claude-sonnet-4-6`).
- **9 cụm tính năng custom phải bảo toàn tuyệt đối hồi quy:** `Dynamic MCP Auth`, `FinOps Dashboard`, `Chat Channels`, `Session Feedback Audit + Batch Delete`, `AI Agent Generator`, `Data Source Connectors`, `Bulk File Management`, `Docker/Portainer`, và `vi.ts`.

### 2.2. Ma trận Lỗi Kỹ thuật & Khoảng trống Nền tảng (`CRIT-01 .. CRIT-11`)

| Mã | Mức độ | Vị trí gốc đã kiểm chứng (`file:line`) | Cơ chế lỗi / Khoảng trống kỹ thuật | Định hướng xử lý |
|---|---|---|---|---|
| **CRIT-01** | P0 | `internal/dao/model_group_failover_stub.go:33-41`, `internal/service/stub.go:130-144`, `internal/handler/stub.go:96-103` | `gp-` failover bị khóa bằng `//go:build !ee`; các model lỗi `402`/`429`/`5xx` không tự chuyển dự phòng trong OSS. | Xây dựng **OSS-Native Tenant Fallback Chain** tách biệt hẳn stub `//go:build !ee` (không phá build tag EE). |
| **CRIT-02** | P0 | `internal/ingestion/knowledge_compile/consumer.go:293-310`, `scheduler.go:165,691-733`, `internal/entity/knowledge_compile_doc.go:24-60` | Khi batch compile gặp lỗi vĩnh viễn (`401/402/403`), consumer chỉ `return` không `Ack` nhưng giữ batch trong `inflight`; sau `leaseTTL = 2m`, `reclaimOne` nhặt lại vô hạn. Chưa có state `paused`. | Thêm `DatasetStatePaused = "paused"`, bộ phân loại lỗi terminal (`401/402/403`), pause batch + API/UI `/compilation/pause` & `/compilation/resume`. |
| **CRIT-03** | P0 | `internal/agentic_rag/tool_search_metadata.go:66,105,171,186,263,272-287`, `internal/common/metadata_utils.go:261-273` | (1) Gửi `filters` chưa chuẩn hóa (`>=`, `<=`, `!=`) vào `FilterDocIDsByMetaPushdown` trước khi `normalizeMetadataFilters`/`NormalizeOperator` chạy;<br>(2) Tool schema thiếu toán tử `≥`/`≤`/`>`/`<`;<br>(3) `metadataKnownFields` gọi `GetFlattedMetaByKBs` đọc tới `10.000` docs vào RAM mỗi turn dù `DeclaredMetadataFields` đã có;<br>(4) `"in"` ở `filterSet` (RAM fallback) phân biệt hoa/thường trong khi ES pushdown không phân biệt. | Chuẩn hóa trước khi pushdown; mở rộng schema toán tử; bỏ `GetFlattedMetaByKBs` khi đã có schema khai báo; đồng bộ `"in"` case-insensitive hoặc cờ cấu hình nhất quán. |
| **CRIT-04** | P0 | `internal/agentic_rag/tool_search_metadata.go:180,201` | Prompt công cụ hướng dẫn LLM *"Fall back to search_chunks / grep_chunks for unfiltered search"* khi filter rỗng/không khớp, làm thủng cách ly dữ liệu theo tenant/project/role/status. | Cưỡng bức `LockedMetadataFilters` + `EnforcedDocScope` ở tầng backend Go trên mọi retrieval tool; khóa nhánh fallback unfiltered khi strict scope bật. |
| **CRIT-05** | P1 | `internal/agent/tool/registry.go:37-88` | Agent Canvas đã có `hybrid_search`, `vector_search`, `bm25_search`, `dataset_navigation_by_tree`, `wiki_query`, `retrieval`, nhưng thiếu `search_metadata` và `navigate_structure` (chỉ có bên `agentic_rag`). | Tạo adapter sạch tại `internal/agent/tool/` và đăng ký vào `registry.go` + Canvas UI. |
| **CRIT-06** | P0 | `internal/service/agent.go:1782-1796,1839`, `internal/service/bot.go:254,335`, `internal/common/token_budget.go:53-98` | (1) `ApplyVersion` chỉ ghi bản draft (`apply: true`, `Release: false`), trong khi live Widget đọc `?release=true` → rollback không có tác dụng tức thì trên traffic live;<br>(2) `WithTokenBudget`/`ChargeTokens` đã có cho `agentic_rag`, chưa gắn vào `AgentService.RunAgent`;<br>(3) Chưa có tầng `T0 Kvrocks Scoped Response Cache`. | Thêm `ApplyAndPublishVersion` (atomic draft + release + xóa cache); gắn `WithTokenBudget` mặc định `64K` vào `RunAgent`; triển khai `T0 Kvrocks Cache`. |
| **CRIT-08** | P1 | `internal/ingestion/component/chunker/table.go:44`, `internal/ingestion/component/pdf_vision_dispatch.go:390-420`, `internal/ingestion/task/knowledge_compiler_wiring.go:801-820` | `tableChunkerParam` đang rỗng (1 dòng = 1 chunk, rớt header khi bảng nhiều trang); thiếu API/UI rebuild index sạch khi tìm rộng; trang PDF scan rỗng chưa tự fallback OCR; chưa chọn được custom Wiki YAML preset. | Cherry-pick upstream `18907ff8d` (`#23344`), `0e8e5a0e8` (`#23376`), `e79495805` (`#23397`); bổ sung OCR empty-page fallback & loader chọn Wiki YAML preset. |
| **CRIT-09** | P0 | `internal/ingestion/task/knowledge_compiler_wiring.go:872-970`, `internal/service/token_analytics.go:305-345`, `internal/common/model.go:60-97` | Pipeline ingestion/KnowledgeCompiler không gắn `common.WithModelUsageMeta` vào `ctx`, khiến `token_analytics` gắn nhầm `AppType="chat"` theo fallback `db.Limit(1).First(&t)`. | Bơm `common.WithModelUsageMeta{AppType: "ingestion", ...}` ở toàn bộ entry ingestion & `kcChatInvoker`/`kcEmbedder`. |
| **CRIT-11** | P1 | `internal/entity/widget_auth.go:56-63` | `DefaultWidgetAuthConfig()` mặc định `AllowedParentOrigins: []` (`*` allow-all), tiềm ẩn rủi ro nhúng Widget trái phép trên site ngoài. | Bổ sung cảnh báo & tùy chọn strict origin enforcement khi publish Widget release; kiểm tra CORS/frame origin tại runtime. |
| **Ghi chú Kiến trúc (`laya.ort` & `ModelTypeDecision=128`)** | Info | `internal/agentic_rag/decisionhead/config.go:57-63` | Minimal ONNX Runtime hiện hữu thiếu operator `Shape`/`Range`/`TopK` cho `laya.ort`; `ModelTypeDecision=128` (`#23123`) dùng endpoint chuyên biệt `v1beta/decisions`/`systemone`, không dùng được chat model. | Không phụ thuộc `laya.ort` hoặc `ModelTypeDecision`; định tuyến `T1 Categorize` bằng chat model nhẹ (`gemini-3.1-flash-lite` / `gpt-5-nano`) + Rerank (`16`) + `search_metadata` + `navigate_structure`. |

---

## 3. Thiết kế Kỹ thuật Chi tiết 7 Workstream (`WS1` → `WS7`)

### WS1: Compilation Resilience (`CRIT-02`) & FinOps Telemetry Attribution (`CRIT-09`)

1. **Ngắt vòng lặp compile vô hạn khi gặp lỗi terminal (`CRIT-02`):**
   - Trong `internal/entity/knowledge_compile_doc.go`: thêm `DatasetStatePaused = "paused"`, trường `ErrorCode string` / `ConsecutiveFailures int` (hoặc metadata trong bảng hiện có kèm migration explicit nếu cần, tuân thủ GORM `Where("dataset_id = ?", id)`).
   - Trong `internal/ingestion/knowledge_compile/`:
     - Viết bộ phân loại `classifyCompileError(err)`: nhận diện lỗi terminal không tự phục hồi khi retry mù quáng (`401 Unauthorized`, `402 Payment Required / Insufficient Balance`, `403 Forbidden`, `invalid_api_key`, cấu hình model thiếu) vs lỗi transient (`429`, `5xx`, timeout).
     - Khi gặp lỗi terminal ở `consumer.go:293-310`: gọi `scheduler.PauseOnTerminalError(ctx, datasetID, token, errCode, errMsg)` để giải phóng lease (`ClaimOwner=""`, `ClaimToken=""`, `ClaimExpiresAt=nil`), chuyển `State = DatasetStatePaused`, đưa `inflight` về `backlog` mà **không** để `reclaimOne` tự claim lại cho tới khi có lệnh resume hợp lệ hoặc qua thời gian cooldown backoff cấu hình được.
     - Cập nhật `TryClaim` / `reclaimOne` (`scheduler.go:691-733`): bỏ qua mọi row có `state = 'paused'`.
     - Bổ sung API điều khiển trong `internal/router/router.go` & handler datasets: `POST /api/v1/datasets/:dataset_id/compilation/pause` và `POST /api/v1/datasets/:dataset_id/compilation/resume` (đưa về `DatasetStatePending` và phát notify wake-up).
2. **Chuẩn hóa kế toán FinOps cho Ingestion (`CRIT-09`):**
   - Tại `internal/ingestion/task/knowledge_compiler_wiring.go:872` (`kcChatInvoker.Chat`, `kcEmbedder`) và toàn bộ pipeline runner gọi LLM/Embedding trong `internal/ingestion/`: bọc `ctx = appcommon.WithModelUsageMeta(ctx, appcommon.ModelUsageMeta{TenantID: tenantID, AppID: datasetID, AppName: datasetName, AppType: "ingestion"})`.
   - Kiểm tra `internal/service/token_analytics.go:305-345`: bảo đảm `AppType="ingestion"` không rơi vào fallback `AppType="chat"`, cho phép query FinOps tách bạch `chat` / `agent` / `ingestion` / `retrieval`.

### WS2: `search_metadata` Hardening, Backend Scope Enforcement & Agent Tools (`CRIT-03`, `CRIT-04`, `CRIT-05`)

1. **Sửa 4 lỗi lõi của `search_metadata` (`CRIT-03`):**
   - Trong `internal/agentic_rag/tool_search_metadata.go`:
     - Chạy `common.NormalizeOperator` (chuẩn hóa `>=` → `≥`, `<=` → `≤`, `!=` / `<>` → `≠`) trên toàn bộ `filters` **TRƯỚC** dòng `186` trước khi gọi `svc.FilterDocIDsByMetaPushdown`.
     - Cập nhật `metadataSearchToolDescription` & `schemaJSON` (dòng `66`, `105`) để liệt kê đủ `≥ | ≤ | > | < | ≠ | = | contains | not contains | start with | end with | in | not in | empty | not empty`.
     - Tại `metadataKnownFields` (dòng `171`, `272-287`): ưu tiên đọc `svc.DeclaredMetadataFields(ctx, kbIDs)` trước; **không** gọi `svc.GetFlattedMetaByKBs` quét `10.000` docs vào RAM khi đã có field khai báo (hoặc dùng aggregation field keys nhẹ của engine).
   - Trong `internal/common/metadata_utils.go:261-273` (`filterSet`): đồng bộ hành vi `"in"` với ES pushdown (`meta_filter.go:532`) bằng so sánh không phân biệt hoa/thường (`strings.ToLower`), bảo đảm kết quả pushdown và RAM fallback đồng nhất 100%.
2. **Khóa phạm vi dữ liệu cưỡng bức ở Backend (`CRIT-04`):**
   - Bổ sung cấu hình `LockedMetadataFilters` (và `StrictMetadataScope bool`) trên cấu hình Chat/Agent retrieval scope, đi theo `ctx` từ `ChatPipelineService` / `AgentService` xuống `agentic_rag` và `internal/agent/tool/`.
   - Ở mọi retrieval tool (`search_chunks`, `search_bm25_chunks`, `search_semantic_chunks`, `grep_chunks`, `list_chunks`, `search_metadata`, `navigate_tree`, `navigate_structure`):
     - Backend tự động giải `EnforcedDocScope` từ `LockedMetadataFilters` và giao (intersect) với `doc_scope` do LLM/caller truyền vào.
     - Nếu `LockedMetadataFilters` không khớp bất kỳ document nào (`len(EnforcedDocScope) == 0`), **trả kết quả rỗng an toàn ngay**, cấm tuyệt đối fallback tìm toàn cục.
     - Khi `StrictMetadataScope == true`, ẩn/loại bỏ câu hướng dẫn *"Fall back to search_chunks / grep_chunks for unfiltered search"* khỏi kết quả trả về của `search_metadata`.
3. **Đưa `search_metadata` & `navigate_structure` lên Agent Canvas (`CRIT-05`):**
   - Trong `internal/agent/tool/`: thêm `search_metadata.go` và `navigate_structure.go` bọc chung logic backend đã hardening (tái sử dụng từ service/agentic_rag, không nhân bản logic filter), nhận `canvasTenantID(ctx)`, `canvasDatasetIDs(ctx, ...)`, `EnforcedDocScope(ctx)` và kiểm tra `CheckCanvasDependencies`.
   - Đăng ký vào `internal/agent/tool/registry.go:37-88` và mở cấu hình trên Agent Canvas node tool selector phía Frontend (`web/`).

### WS3: Upstream Cherry-Picks, Scan OCR Fallback & Custom Wiki Presets (`CRIT-08`)

1. **Cherry-pick 3 commit từ `upstream/main`:**
   - `18907ff8d` (`TableChunker rows_per_chunk`, `#23344`).
   - `0e8e5a0e8` (`TableChunker include_header` + multi-level headers, `#23376`).
   - `e79495805` (`feat(datasets): rebuild a dataset index, and stop scoping wide searches by id`, `#23397`).
   - Kiểm tra xung đột giữ nguyên bản quyền/tương thích Go schema và các route `router.go` của nhánh custom.
2. **PDF Scan Empty-Page Vision/OCR Fallback:**
   - Tại `internal/ingestion/component/pdf_vision_dispatch.go:390-420`: bổ sung tùy chọn `AutoOCROnEmptyScan` (bật theo cấu hình dataset parser): khi DeepDoc trích xuất trang PDF trả về text rỗng/dưới ngưỡng tối thiểu nhưng trang có nội dung ảnh, tự động chuyển trang đó qua selector OCR/Vision (`isMistralOCRModelSelector` / Vision I2T model) thay vì bỏ trống chunk.
3. **Custom Wiki Template Presets:**
   - Tại `internal/ingestion/task/knowledge_compiler_wiring.go:801-820` và `internal/ingestion/knowledge_compile/templates/`: hỗ trợ tải preset từ danh sách template có sẵn (như `wiki.yaml` và thêm preset mẫu `sop_qltn.yaml` cho cấu trúc quy trình/biểu mẫu/câu hỏi thực thi) và truyền từ cấu hình KB mà không hardcode domain.

### WS4: OSS-Native Failover Chain (`CRIT-01`), Rerank Wiring & `embd_id` Migration Tool

1. **OSS-Native Model Failover Chain (`CRIT-01`):**
   - **Ràng buộc kiến trúc:** Giữ nguyên signature stub trong `internal/dao/model_group_failover_stub.go` & `internal/service/stub.go` với build tag `//go:build !ee` để không phá vỡ bản EE.
   - Bổ sung cơ chế cấu hình cấp tenant (`fallback_chain`: danh sách `backup_model_ids` theo `ModelType`) lưu ở cấu hình model/tenant/provider.
   - Xây dựng `internal/service/model_failover.go`:
     - Khi gọi `Chat` hoặc `Embedding` gặp lỗi phân loại failover (`402`, `429`, `500`, `502`, `503`, `504`, transport reset/timeout), đánh dấu cooldown ngắn hạn trong Kvrocks/in-memory circuit breaker cho model lỗi và thử lần lượt model kế tiếp trong `fallback_chain`, kèm gắn cờ `FailoverFromModelID` vào `ModelUsage` (FinOps).
     - Giữ tool binding khi failover (`rebindToolcallSession` tại `internal/service/chat_pipeline.go:58-71`).
2. **Rerank (`model_type=16`) & Graceful Degradation:**
   - Cho phép gán và kiểm thử model Rerank (`model_type = 16`, qua OpenAI-compatible/TEI/Cohere/Jina rerank endpoint) trong Dialog và Retrieval.
   - Nếu rerank model lỗi hoặc không khả dụng, bắt lỗi có kiểm soát, ghi log cảnh báo và degrade an toàn về hybrid RRF score thay vì làm sập lượt trả lời.
3. **`embd_id` Legacy-to-UUID Inspection & Zero-Reindex Migration Tool:**
   - Cung cấp API/CLI kiểm tra các KB đang dùng `embd_id` dạng chuỗi legacy (`name@instance@provider`, ví dụ `gemini-embedding-001@RAG-Gemini@Gemini`) và ánh xạ sang UUID trong `tenant_model` khi cùng driver/model/dimension mà **không** kích hoạt reindex toàn bộ chunk; có bước dry-run và kiểm chứng vector dimension khớp trước khi cập nhật DB (sử dụng GORM `Where("id = ?", id)`).

### WS5: T0 Kvrocks Scoped Response Cache, Hard `64K` Token Ceiling, Atomic `<5s` Rollback & Widget Guard (`CRIT-06`, `CRIT-11`)

1. **T0 Kvrocks Scoped Response Cache:**
   - Khóa cache chuẩn hóa:
     `ragflow:t0cache:v1:<tenant_id>:<app_type>:<app_id>:<kb_versions_hash>:<scope_hash>:<sha256(normalized_query)>`
     trong đó `<kb_versions_hash>` tính từ `kb.Version` của mọi dataset gắn kèm, `<scope_hash>` tính từ `LockedMetadataFilters` + `role/project scope` + model/temperature config.
   - **Tự động vô hiệu hóa (Auto-Invalidation):** Mọi thay đổi `kb.Version` (thêm/xóa/sửa/compile doc, rebuild index) hoặc publish version mới tự động sinh hash mới → zero stale cache ngay tức thì; có API flush thủ công theo `app_id`/`tenant_id`.
   - **Auto-Bypass (Không cache sai):** Bỏ qua T0 cache khi request là streaming tool-call phụ thuộc dữ liệu sống (có gắn MCP server / SQL / Web / CodeExec tool, hoặc `bypass_cache=true`, hoặc lịch sử hội thoại đa lượt phụ thuộc ngữ cảnh phiên trừ khi chỉ là single-turn FAQ).
2. **Hard `64K` Token Budget Guard (`AgentService.RunAgent` & `ChatPipelineService`):**
   - Tái sử dụng `common.WithTokenBudget` / `common.ChargeTokens` / `common.TokenBudgetUsed` (`internal/common/token_budget.go:53-118`).
   - Gắn `WithTokenBudget` với ngưỡng mặc định `64,000` tokens (cho phép cấu hình theo Canvas/Env `RAGFLOW_AGENTIC_TOKEN_BUDGET`) vào `AgentService.RunAgent` (`internal/service/agent.go:1839`) và bảo đảm mọi driver call đều gọi `ChargeTokens`. Khi chạm ngưỡng `ErrTokenBudget`, dừng loop ngay và trả thông báo có cấu trúc kèm lượng token đã dùng.
3. **Atomic Live Rollback `<5s` (`ApplyAndPublishVersion`):**
   - Trong `internal/service/agent.go` & `internal/handler/agent.go`: giữ nguyên `ApplyVersion` (apply draft) và bổ sung tham số `publish_live: true` (hoặc endpoint `POST /api/v1/agents/:canvas_id/versions/:version_id/rollback-live`) thực hiện trong 1 transaction/trình tự nhất quán: cập nhật draft DSL → tạo/cập nhật release pointer `user_canvas_version` mà `?release=true` (`internal/service/bot.go:254,335`) đọc được → xóa prefix T0 cache của `canvas_id` → traffic Widget/API chuyển version mới trong `<5s`.
4. **Widget Origin Enforcement (`CRIT-11`):**
   - Giữ tương thích cho config cũ khi chưa bật strict mode, nhưng tại màn hình cấu hình Widget Embed & API Publish: hiển thị cảnh báo rõ nếu `AllowedParentOrigins` đang để rỗng (`*`), và cho phép bật `strict_origin_check: true` chặn publish release hoặc từ chối frame/origin không nằm trong whitelist ở runtime.

### WS6: Bộ Công cụ Tự phục vụ cho Vận hành & Làm giàu Tri thức (Self-Serve Tooling)

Mọi công cụ dưới đây là tính năng sản phẩm độc lập, không ép buộc quy trình con người:
- **Metadata Schema Builder & Bulk Tagging + Filter Tester:** Định nghĩa schema field (`enum`, `string`, `number`, `date`), gắn/sửa hàng loạt metadata theo danh sách doc/filter, và panel test trực tiếp `search_metadata` (hiển thị chính xác ES pushdown hay fallback & danh sách `doc_id` khớp).
- **Compilation & Index Operations Console:** Theo dõi real-time trạng thái `idle | pending | running | paused | completed`, xem lỗi chi tiết (`401/402/403`), nút `Pause` / `Resume`, và nút `Rebuild Dataset Index` (từ `#23397`) có khóa an toàn xác nhận.
- **Wiki & Chunker Configuration Presets:** Chọn preset template YAML (`wiki.yaml`, `sop_qltn.yaml`, custom YAML), cấu hình `TableChunker` (`rows_per_chunk`, `include_header`), và bật/tắt `AutoOCROnEmptyScan`.
- **Runtime Governance Panel:** Giao diện quản trị trực quan cho Fallback Chain (`Chat`/`Embedding`/`Rerank`), `LockedMetadataFilters`, Token Budget ceiling, T0 Cache TTL / Flush, Widget `AllowedParentOrigins`, và nút **Rollback Live (`<5s`)** ngay trên lịch sử version Agent.
- **Observability & Audit Export:** FinOps lọc theo `AppType` (`chat` / `agent` / `ingestion` / `retrieval`), thống kê tỷ lệ Cache Hit & Failover, và Session Feedback Audit hỗ trợ lọc câu trả lời bị đánh giá kém + export JSON/CSV.

---

## 4. WS7 — Đặc tả Cơ sở Kiểm thử Hệ kín (Closed-Loop Verification Harness)

### 4.1. Kiến trúc 2 tầng kiểm thử hoàn toàn tự động (Zero Human Authoring Dependency)

1. **Tầng 1 — Go CGO Unit Tests (`bash build.sh --test ./...`):**
   - Dùng in-memory SQLite, `miniredis`, `FakeScheduler`, `httptest.NewServer` (tuân thủ `AGENTS.md`).
   - Phủ 100% logic của WS1..WS5 (compiler pause on `402`, `WithModelUsageMeta` tag, `search_metadata` normalization & RAM `"in"` case-insensitivity & no-10k-scan, `LockedMetadataFilters` zero-bleed, `TableChunker` multi-level header, OSS failover state machine, T0 cache key hash + invalidation, `WithTokenBudget` 64K cancel, `ApplyAndPublishVersion`, Widget origin check).
2. **Tầng 2 — Closed-Loop E2E Harness trên Docker Desktop `:3060` (`//go:build e2e`, `bash build.sh --test-e2e`):**
   - Sử dụng gói fixture tổng hợp đóng băng (prefix `clt_*`, tự tạo khi bắt đầu test và tự dọn/reset sạch theo test run ID, tuyệt đối không ghi đè dữ liệu mẫu hiện có):
     - **FX-01 (`clt_kb_legal_versioning`):** 2 tài liệu giả lập giống 95% về nội dung nhưng khác metadata `status=active` vs `status=superseded` và `effective_date` (`>= 2025-01-01`).
     - **FX-02 (`clt_kb_project_scope`):** Dữ liệu 2 dự án `DU_AN_A` vs `DU_AN_B` có mức phí hoàn toàn khác nhau để test cách ly phạm vi (`project_code`).
     - **FX-03 (`clt_kb_rbac_internal`):** Tài liệu `audience=internal_dev` vs `audience=resident_public` để test khóa `LockedMetadataFilters` và cấm fallback unfiltered.
     - **FX-04 (`clt_doc_multipage_table`):** Bảng HTML/PDF/DOCX nhiều dòng chia nhiều chunk (`rows_per_chunk=5`, `include_header=true`) để kiểm chứng 100% chunk sau đều giữ header cột gốc.
     - **FX-05 (`clt_doc_scan_pdf`):** Tài liệu PDF ảnh scan không chứa text layer để test fallback Vision/OCR.
     - **FX-06 (`clt_mock_provider_402`):** HTTP mock server giả lập provider trả `HTTP 402` / `HTTP 429` và fallback model trả `HTTP 200`, phục vụ test `CRIT-01` & `CRIT-02` không tốn chi phí API thật.

### 4.2. 8 Cổng Nghiệm thu Cứng (Closed-Loop Release Gates)

| Gate | Tên cổng kiểm chứng | Điều kiện PASS bắt buộc trong Hệ kín |
|---|---|---|
| **GATE-01** | Compile Resilience (`CRIT-02`) | Bơm batch lỗi `HTTP 402` qua `clt_mock_provider_402`: state chuyển `paused` sau 1 vòng xử lý, số lần `reclaimOne` lặp = `0` trong 5 phút tiếp theo; gọi `/compilation/resume` khi mock đổi sang `200` → batch chuyển `completed`. |
| **GATE-02** | FinOps Attribution (`CRIT-09`) | Chạy ingestion + compile trên fixture `clt_*`: `100%` dòng phát sinh trong `llm_usage_log` của quá trình này có `app_type = 'ingestion'` và đúng `app_id = dataset_id`, **0%** rò sang `chat`. |
| **GATE-03** | Metadata Filter Parity & Scale (`CRIT-03`) | Truy vấn `FX-01` với toán tử `>=`, `<=`, `!=`, `in` (khác hoa/thường): kết quả ES pushdown và RAM fallback khớp 100%; `search_metadata` không gọi `GetFlattedMetaByKBs` khi KB đã có `DeclaredMetadataFields`. |
| **GATE-04** | Zero Scope/RBAC Bleed (`CRIT-04`, `CRIT-05`) | Truy vấn `FX-02` với `LockedMetadataFilters: project_code="DU_AN_A"` và `FX-03` với `audience="resident_public"` qua cả Dialog và Agent Canvas: `0%` chunk thuộc `DU_AN_B` hoặc `internal_dev` xuất hiện ở câu trả lời; bộ lọc khớp rỗng trả đáp án rỗng an toàn, không leak toàn KB. |
| **GATE-05** | Multi-Page Table & Rebuild (`CRIT-08`) | Chunking `FX-04` với `rows_per_chunk` + `include_header`: mọi chunk tạo ra đều chứa header bảng; gọi Dataset Index Rebuild tái lập index sạch không mất vector/metadata; `FX-05` scan PDF kích hoạt OCR fallback khi trang rỗng. |
| **GATE-06** | Model Failover & Budget (`CRIT-01`, `CRIT-06`) | Primary model trả `402`/`429` → failover sang backup model thành công trong 1 turn (`0` lỗi tới user); ép loop Agent vượt ngưỡng token cấu hình → `ErrTokenBudget` ngắt đúng trần token. |
| **GATE-07** | T0 Cache, Live Rollback & Origin (`CRIT-06`, `CRIT-11`) | Lượt 1 miss, lượt 2 hit T0 cache Kvrocks (`< 300ms`); cập nhật `kb.Version` hoặc xóa doc → lượt 3 miss ngay (không stale); kích hoạt `rollback-live` → `?release=true` phục vụ version cũ trong `< 5s`; Widget chặn request từ origin ngoài whitelist khi bật strict mode. |
| **GATE-08** | Custom Features & Full Build Parity | `bash build.sh --go`, `bash build.sh --test`, `go vet`, Frontend `npm run type-check && npm run build`, và kiểm thử smoke HTTP/UI cho toàn bộ 9 tính năng custom (`Dynamic MCP`, `FinOps`, `Chat Channels`, `Session Feedback`, `Agent Generator`, `Data Sources`, `Bulk Files`, `Docker`, `vi.ts`) đều PASS trên Docker Desktop `:3060`. |
