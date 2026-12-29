# Handoff Spec — PACK-1: `RagFlowMaster` (Móng `RFX-1`, Vá Bảo Mật & `UPSERT_API`)

- **Kho đích:** `d:\PROJECTS\RagFlowMaster`
- **Cổng kiểm chứng:** Docker Desktop `http://localhost:3060` + `ragflow-local-ai-hub` `http://localhost:18000`
- **Hợp đồng khóa bắt buộc:**
  - `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md`
  - `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md`
- **Tài liệu chuẩn bắt buộc đọc:** `AGENTS.md`, `docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md`, `.agents/skills/ragflow_merge_upstream/SKILL.md`.

---

## 1. Bất biến Bắt buộc (Hard Invariants)

1. **Go-only Backend + React/TS Frontend:** Không thêm mã Python; giữ nguyên 9 cụm tính năng custom hiện có.
2. **6 Luật `RFX-1` (`CONST-03`):**
   - **CẤM TUYỆT ĐỐI** thêm file vào `internal/migration/v000xxx_*.go`. Mọi schema custom quản lý idempotent trong `internal/ext/schema/ensure.go` (`custom_schema_version`).
   - Toàn bộ logic mới đặt trong `internal/ext/<domain>/` hoặc `*_custom.go` và `web/src/ext/` (alias `@/ext/*`); tệp xương sống upstream (`router.go`, `agent_routes.go`, `chat_pipeline.go`, `agent.go`, `bot.go`, `mcp_client.go`, `routes.tsx`, `api.ts`, `navigation.ts`, `vi.ts`) chỉ được sửa tối đa **1–3 dòng hook** (hoặc decorator `<= 15` dòng).
   - Mọi file mới phải có header bản quyền Apache-2.0 chuẩn.
3. **Vùng Cấm Vượt Biên:** Không viết Video Parser, Browser DOM Automation, hay nâng cấp sâu vào `web/src/components/floating-chat-widget.tsx` (Widget v2 sẽ xây độc lập ở Vòng 0 vào GĐ2).

---

## 2. Phạm vi Thực hiện (2 Tiểu gói: `PACK-1A` ở M1 & `PACK-1B` ở M2)

### Tiểu gói `PACK-1A` (Mốc M1 · Tuần 1–2 — Dọn móng `RFX-1` trước mọi tính năng mới)
1. **Di dời Migration Collision (`RFX-02`):**
   - Gỡ `internal/migration/v000002_add_llm_usage_failover_column.go`.
   - Tạo `internal/ext/schema/ensure.go` chạy idempotent sau `migration.Migrate(...)` trong `internal/dao/database.go` (tự tạo bảng `custom_schema_version` và đảm bảo cột `failover_from_model_id` trên `llm_usage_log`, cùng bảng ánh xạ `external_document_sync_map` cho `UPSERT_API`). Dùng GORM explicit binding `Where("id = ?", id)`.
2. **Xóa Dead Code & Tạo Seam `ext` (`RFX-01`, `RFX-03`):**
   - Xóa `web/src/layouts/components/mobile-bottom-nav.tsx` (0 import sites).
   - Tạo `internal/router/custom_routes.go` gom dần route custom (giữ 1 dòng gọi `r.registerCustomRoutes(...)` tại `internal/router/router.go`).
   - Cấu hình alias `'@/ext': path.resolve(__dirname, './src/ext')` đặt trước `'@'` trong `web/vite.config.ts`, `web/tsconfig.json`, `web/jest.config.ts` (không phá `@/ee`).

### Tiểu gói `PACK-1B` (Mốc M2 · Tuần 3–6 — Khóa An Toàn, MCP Fallback & `UPSERT_API`)
1. **Vá Lỗ Hổng Khóa Phạm Vi Tài Liệu (`withAgentEnforcedDocScope`):**
   - File gốc: `internal/service/agent.go:2245-2290, 2681, 3647-3722`.
   - Sửa tận gốc: `RunAgent` phải nạp `dsl["locked_doc_ids"]` và `dsl["locked_meta_data_filter"]` từ cấu hình Canvas server-side vào `root` **TRƯỚC**, và khi `strict_metadata_scope` bật hoặc có cấu hình server-side thì **CẤM TUYỆT ĐỐI** `userInput` từ trình duyệt/caller ghi đè hoặc nới rộng `locked_doc_ids`/`locked_meta_data_filter`.
2. **Bọc `MCP Graceful Fallback` & Xử Lý `401 TOKEN_EXPIRED` (`CONTRACT-01`, Vòng 1 `internal/ext/mcp/`):**
   - File giao cắt: `internal/agent/tool/mcp.go:175-195`, `web/src/hooks/use-dynamic-mcp-auth-bridge.ts`.
   - Khi outbound MCP gặp timeout (`10s`), `5xx`, `503 AUTH_INFRASTRUCTURE_UNAVAILABLE`, DNS/connection error, hoặc static `isError=true`: **KHÔNG** trả Go `error` làm crash Eino `ToolsNode`; chuyển thành tool result text có cấu trúc an toàn (đã redact token) hướng dẫn LLM tự xoay sang trả lời bằng Kho tri thức + ghi cảnh báo mềm.
   - Khi gặp `401` kèm mã `TOKEN_EXPIRED`: phát sự kiện/tín hiệu để Widget gửi `RAGFLOW_WIDGET_AUTH_EXPIRED` lên trang chủ QLTN theo `CONTRACT-01` Section 4 (tối đa 1 lần retry/turn).
3. **Mở Cổng `UPSERT_API` Idempotent (`CONTRACT-02` Section 2, Vòng 1 `internal/ext/sync/`):**
   - Mount trong `internal/router/custom_routes.go`:
     - `PUT /api/v1/datasets/:dataset_id/documents/external/:source_key`
     - `DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key`
   - Thực thi đủ 5 quy tắc idempotency trong `CONTRACT-02`: cùng `(dataset_id, source_namespace, source_key)` + cùng `content_sha256` & `meta_fields` trả `200 unchanged` (0 re-embed); đổi nội dung thì cập nhật nguyên tử & re-parse; `DELETE` xóa sạch & trả `200` cả khi không tồn tại.
4. **Rate Limiting Công Cộng & Wildcard Origin `*.qltn.vn` (Vòng 0 `internal/ext/gateway/`):**
   - Gắn middleware Rate Limiting (dùng Kvrocks/Redis hoặc token-bucket có cấu hình env) bảo vệ `/api/v1/agentbots/:id/completions`, `/api/v1/chatbots/:id/completions`, `/api/v1/openai/:id/chat/completions` (trả `HTTP 429` + `Retry-After`).
   - Nâng cấp `internal/entity/widget_auth.go` (hoặc wrapper trong `internal/ext/gateway/`): bỏ trần cứng `20` origins (cho phép tối đa `500` hoặc wildcard subdomain `https://*.qltn.vn`), và áp `enforceWidgetOrigin` đồng bộ cho **cả Chatbot lẫn Agentbot**.
5. **Siết Trần Chi Phí Mode 5 & Bật Rerank (`CONST-07`):**
   - Đồng bộ mặc định `defaultAgenticTokenBudget` tại `internal/service/agentic_pipeline.go:76` từ `500_000` về `64_000` (vẫn cho override qua env `RAGFLOW_AGENTIC_TOKEN_BUDGET`).
   - Mở rộng `tools/local-ai-hub/main.go` giả lập thêm các kịch bản `CONTRACT-01` (`401 TOKEN_EXPIRED`, `503`, `timeout 12s`) để kiểm thử tự động không cần chờ QLTN.

---

## 3. Tiêu Chí Kiểm Chứng & Return Evidence Bundle Bắt Buộc

1. Output `powershell -ExecutionPolicy Bypass -File ".agents/skills/ragflow_merge_upstream/scripts/audit_upstream_delta.ps1" -SkipFetch` (chứng minh `0` file custom trong `internal/migration/v000*.go`).
2. `git status --short` & `git diff --numstat` (chứng minh tuân thủ `RFX-01..05`).
3. Output `bash build.sh --test ./internal/...`, `./bin/ragflow_server --help`, và `cd web && npm run type-check && npm run build`.
4. Output kiểm chứng sống trên Docker Desktop `:3060` + `local-ai-hub :18000`:
   - Test trình duyệt gửi giả `locked_meta_data_filter` bị chặn (`0%` rò chéo).
   - Test MCP timeout `12s` & `HTTP 503` → Agent không crash, trả lời mềm bằng KB.
   - Test `401 TOKEN_EXPIRED` → phát tín hiệu `RAGFLOW_WIDGET_AUTH_EXPIRED`.
   - Test vượt ngưỡng Rate Limit → `HTTP 429`.
   - Test Wildcard Origin `https://toa-nha-25.qltn.vn` PASS, `https://evil.com` → `403`.
   - Test `PUT` 2 lần liên tiếp cùng `source_key` (`201 created` → `200 unchanged`) + `DELETE` idempotent (`200`).
5. Xác nhận `GATE-01..09` không hồi quy trên 9 cụm tính năng custom.
