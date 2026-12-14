# Kế hoạch Thực thi Kỹ thuật Hệ kín — RagFlowMaster (`v1.1.0-custom` → `v1.2.0-custom`)

- **Cơ sở tham chiếu:** [closed-loop-platform-hardening-spec-v1.1.0.md](file:///d:/PROJECTS/RagFlowMaster/_bmad-output/closed-loop-platform-hardening-spec-v1.1.0.md)
- **Nguyên tắc thực thi:** Triển khai thuần kỹ thuật theo **4 Wave (PR-ready)**, kiểm chứng tự động bằng Go CGO Unit Tests + Closed-Loop E2E Harness trên Docker Desktop (`:3060`) ở từng Wave. Tuyệt đối **không** chứa quy trình nhân sự/RACI hay sửa đổi ngoài phạm vi `RagFlowMaster`.

---

## 1. Kiến trúc Phân chia 4 Wave Thực thi

```mermaid
flowchart LR
  W1["Wave 1: WS1 + WS2 + Harness Base<br/>CRIT-02,09,03,04,05 | GATE-01..04"] --> W2["Wave 2: WS3 Upstream & Parsing<br/>CRIT-08 | GATE-05"]
  W2 --> W3["Wave 3: WS4 + WS5 Runtime & Cache<br/>CRIT-01,06,11 | GATE-06..07"]
  W3 --> W4["Wave 4: WS6 Self-Serve UI + Full Regression<br/>GATE-01..08 + 9 Custom Features"]
```

---

## 2. Chi tiết Từng Wave (Files, Symbols, Unit & Closed-Loop Gates)

### Wave 1 — Sửa Lỗi Lõi Ingestion, Metadata Scope & Agent Tooling (`WS1` + `WS2` + Khung `WS7`)

1. **Mục tiêu kỹ thuật:** Giải quyết triệt để vòng lặp `402` vô hạn (`CRIT-02`), sai lệch kế toán FinOps (`CRIT-09`), 4 lỗi `search_metadata` (`CRIT-03`), lỗ hổng rò rỉ scope/RBAC (`CRIT-04`), thiếu `search_metadata`/`navigate_structure` trên Agent Canvas (`CRIT-05`), đồng thời dựng khung dữ liệu giả lập `clt_*` & mock server `402`.
2. **Các file/package dự kiến chạm:**
   - **WS1 (`CRIT-02`, `CRIT-09`):**
     - `internal/entity/knowledge_compile_doc.go`: thêm `DatasetStatePaused = "paused"`, trường trạng thái pause/error code; kiểm tra GORM migration/schema compatibility.
     - `internal/ingestion/knowledge_compile/scheduler.go`: thêm `PauseOnTerminalError` & `ResumeDataset`; sửa `TryClaim` / `reclaimOne` bỏ qua `paused`.
     - `internal/ingestion/knowledge_compile/consumer.go`: phân loại lỗi terminal (`401/402/403`) gọi `PauseOnTerminalError` thay vì bỏ mặc cho `reclaimOne`.
     - `internal/handler/` & `internal/router/router.go`: đăng ký `POST /api/v1/datasets/:dataset_id/compilation/pause` và `/resume`.
     - `internal/ingestion/task/knowledge_compiler_wiring.go` + các caller trong `internal/ingestion/`: gắn `common.WithModelUsageMeta` với `AppType: "ingestion"`.
     - `internal/service/token_analytics.go`: bảo đảm truy vấn tách đúng `app_type = 'ingestion'`.
   - **WS2 (`CRIT-03`, `CRIT-04`, `CRIT-05`):**
     - `internal/agentic_rag/tool_search_metadata.go`: chạy `NormalizeOperator` trước `FilterDocIDsByMetaPushdown`; bổ sung `≥`/`≤`/`>`/`<` vào tool schema & description; ưu tiên `DeclaredMetadataFields` (tránh gọi `GetFlattedMetaByKBs` đọc 10k docs mỗi turn); tắt thông báo fallback unfiltered khi bật strict scope.
     - `internal/common/metadata_utils.go`: sửa `filterSet` toán tử `"in"` dùng `strings.ToLower` khớp với ES pushdown.
     - `internal/agentic_rag/tool_search_chunks.go`, `tool_grep_chunks.go`, `tool_list_chunks.go`, `tool_search_bm25_chunks.go`, `tool_search_semantic_chunks.go`, `tool_navigate_tree.go`, `tool_navigate_structure.go` + `internal/service/chat_pipeline.go` + `internal/service/agent.go`: truyền và cưỡng bức `LockedMetadataFilters` / `EnforcedDocScope` ở tầng backend.
     - `internal/agent/tool/`: thêm `search_metadata.go`, `navigate_structure.go` và đăng ký vào `internal/agent/tool/registry.go`.
   - **Khung Harness (`WS7`):**
     - Package test tích hợp Go `//go:build e2e` (ví dụ `internal/e2e/closedloop/`): seeder cho `FX-01..FX-03`, `FX-06` (`httptest` mock `402 -> 200`), auto-cleanup prefix `clt_*`.
3. **Lệnh kiểm chứng Wave 1:**
   - `bash build.sh --test ./internal/common/... ./internal/ingestion/... ./internal/agentic_rag/... ./internal/agent/tool/... ./internal/service/...`
   - `bash build.sh --go` + khởi động/rebuild container Docker Desktop `:3060` + chạy `GATE-01 .. GATE-04`.

---

### Wave 2 — Đồng bộ Upstream `TableChunker` / `Dataset Rebuild`, OCR Fallback & Wiki Presets (`WS3`)

1. **Mục tiêu kỹ thuật:** Đưa tính năng chunk bảng giữ tiêu đề đa cấp và rebuild index quy mô lớn từ `upstream/main` về ổn định trên nhánh custom, kèm OCR fallback cho scan PDF và loader chọn Wiki YAML preset.
2. **Các bước & file dự kiến chạm:**
   - **Cherry-pick chọn lọc từ `upstream/main`:**
     - `git cherry-pick 18907ff8d` (`TableChunker rows_per_chunk`, `#23344`)
     - `git cherry-pick 0e8e5a0e8` (`TableChunker include_header` + multi-level headers, `#23376`)
     - `git cherry-pick e79495805` (`Rebuild dataset index + stop scoping wide searches by id`, `#23397`)
     - Giải quyết merge conflict cục bộ (nếu có) với `router.go` và các custom component mà không bỏ sót bất kỳ route custom nào.
   - **PDF Scan Fallback & Wiki Presets:**
     - `internal/ingestion/component/pdf_vision_dispatch.go`: bổ sung flag `AutoOCROnEmptyScan` tự route trang PDF scan rỗng sang OCR/Vision pipeline.
     - `internal/ingestion/task/knowledge_compiler_wiring.go` & `internal/ingestion/knowledge_compile/templates/`: thêm `sop_qltn.yaml` và hỗ trợ chọn template từ metadata/config KB.
   - **Frontend (`web/`):** đồng bộ UI props cho `TableChunker` (`rows_per_chunk`, `include_header`) và nút `Rebuild Index` từ 3 commit upstream (nếu UI diff của upstream chưa tự khép kín với custom theme/i18n `vi.ts`).
3. **Lệnh kiểm chứng Wave 2:**
   - `bash build.sh --test ./internal/ingestion/... ./internal/parser/... ./internal/service/... ./internal/handler/...`
   - `cd web; npm run type-check; npm run build`
   - Deploy Docker Desktop `:3060` + chạy `FX-04`, `FX-05` & `GATE-05`.

---

### Wave 3 — OSS Failover Chain, Rerank, `embd_id` Migration, T0 Cache, `64K` Budget, `<5s` Live Rollback & Widget Guard (`WS4` + `WS5`)

1. **Mục tiêu kỹ thuật:** Loại bỏ điểm chết khi model lỗi (`CRIT-01`), cắt bùng nổ chi phí & độ trễ ở runtime (`CRIT-06`), bảo đảm rollback tức thì cho live Widget, khóa an toàn origin (`CRIT-11`), và cung cấp tool migrate `embd_id` legacy.
2. **Các file/package dự kiến chạm:**
   - **WS4 (`CRIT-01`, Rerank, `embd_id`):**
     - `internal/service/model_failover.go`: circuit breaker Kvrocks/in-mem theo tenant + fallback chain cho `Chat`/`Embedding`, giữ nguyên các file `stub.go` / `model_group_failover_stub.go` với `//go:build !ee`.
     - `internal/service/model_factory.go` & `internal/service/chat_pipeline.go` & `internal/ingestion/task/knowledge_compiler_wiring.go`: tích hợp fallback chain và `rebindToolcallSession`.
     - Rerank (`model_type=16`) service wiring + fallback an toàn về hybrid RRF score khi rerank timeout/lỗi.
     - Công cụ CLI/API kiểm tra & chuẩn hóa `embd_id` legacy (`name@instance@provider`) → UUID `tenant_model` không reindex (dùng GORM `Where("id = ?", id)`).
   - **WS5 (`CRIT-06`, `CRIT-11`):**
     - `internal/service/t0_cache.go` (dùng `internal/engine/kvrocks`): khóa cache scoped theo `<tenant>:<app_type>:<app_id>:<kb_versions_hash>:<scope_hash>:<sha256(query)>`, bypass cho phiên có live MCP/external tools, auto-invalidate theo `kb.Version`, API flush cache.
     - `internal/service/agent.go` (`RunAgent`): gắn `common.WithTokenBudget` mặc định `64,000` tokens (đọc từ canvas config hoặc `RAGFLOW_AGENTIC_TOKEN_BUDGET`).
     - `internal/service/agent.go` & `internal/handler/agent.go`: thêm endpoint `POST /api/v1/agents/:canvas_id/versions/:version_id/rollback-live` (cập nhật draft + trỏ `?release=true` + flush T0 cache).
     - `internal/entity/widget_auth.go` & `internal/handler/`: hỗ trợ cờ `strict_origin_check` & cảnh báo khi `AllowedParentOrigins` rỗng trên release publish.
3. **Lệnh kiểm chứng Wave 3:**
   - `bash build.sh --test ./...`
   - `go vet ./cmd ./internal/server/bootstrap` và `go vet -tags desktop ./cmd ./internal/server/bootstrap` (nếu đụng shared bootstrap/entity)
   - Deploy Docker Desktop `:3060` + chạy `GATE-06` & `GATE-07`.

---

### Wave 4 — Self-Serve UI Tooling, Full Closed-Loop Regression & Chuẩn bị Release (`WS6` + Toàn bộ `GATE-01..08`)

1. **Mục tiêu kỹ thuật:** Hoàn thiện giao diện tự phục vụ trên `web/` (bằng tiếng Anh & bổ sung đủ key vào `vi.ts`), chạy toàn bộ ma trận `GATE-01 .. GATE-08` và hồi quy 9 tính năng custom trên Docker Desktop `:3060`.
2. **Các nhóm giao diện trên `web/`:**
   - Dataset Metadata Schema Builder, Bulk Metadata Tagging & **Interactive `search_metadata` Filter Tester**.
   - Dataset Compilation Status Panel (`idle/pending/running/paused/completed`, chi tiết error, nút `Pause` / `Resume`) + nút `Rebuild Dataset Index`.
   - Dataset Chunker & Wiki Preset Controls (`rows_per_chunk`, `include_header`, `AutoOCROnEmptyScan`, Wiki YAML selector).
   - Runtime Governance UI: cấu hình Model Fallback Chain & `embd_id` Check, `LockedMetadataFilters`, Agent `TokenBudget`, T0 Cache TTL/Flush, Widget `AllowedParentOrigins` strict toggle, nút **Rollback Live (`<5s`)** trong Agent version history.
   - FinOps lọc theo `AppType` (`ingestion` tách biệt `chat`/`agent`), thống kê T0 Cache Hit & Model Failover, và Session Feedback Audit export.
3. **Lệnh kiểm chứng Wave 4 (Bắt buộc trước mọi bước deploy Production):**
   - Backend Go Unit + CGO full suite: `bash build.sh --test`
   - Binary startup check: build xong chạy `--help` kiểm tra khởi động thực tế (theo `AGENTS.md`).
   - Frontend: `cd web; npm run lint; npm run type-check; npm run build; npm run test`
   - Docker Desktop `:3060`: `docker compose ... up -d --build` + chạy toàn bộ `bash build.sh --test-e2e` đạt **8/8 Gate (`GATE-01 .. GATE-08`)** + kiểm chứng trình duyệt 9 tính năng custom.
   - Chỉ khi người dùng nghiệm thu xong toàn bộ trên Docker Desktop `:3060` mới thực hiện bump version tag (`v1.2.0-custom`) và rollout lên Portainer Production (khi có lệnh riêng).

---

## 3. Danh sách Kiểm tra Kỷ luật Mã nguồn (`AGENTS.md` Checklist)

- [ ] **Go-only Backend & Harness:** Không tạo thêm file `.py` nào vào mã nguồn hay bộ test.
- [ ] **OSS / EE Boundary:** Mọi file `*_stub.go` / `stub.go` mang `//go:build !ee` giữ nguyên hành vi OSS an toàn; không tự sửa hợp đồng EE.
- [ ] **GORM UUID Safety:** Tuyệt đối dùng `Where("id = ?", id)` hoặc `Take(&x, "id = ?", id)`, không bao giờ truyền UUID trần làm tham số thứ 2 của `Take`/`First`.
- [ ] **Desktop Tag Parity:** Chạy `go vet ./cmd ./internal/server/bootstrap` với cả default và `-tags desktop` nếu có chạm config/bootstrap.
- [ ] **Zero Production Mutation Before Docker Desktop Pass:** Không đụng tới Production DB/Stack cho đến khi toàn bộ `GATE-01 .. GATE-08` PASS xanh trên Docker Desktop `:3060`.
