# Master Prompt Bàn Giao — PACK-1 (`RagFlowMaster` · Giai đoạn 1)

> **Hướng dẫn sử dụng:** Mở 1 phiên AI-Agent độc lập tại thư mục làm việc `d:\PROJECTS\RagFlowMaster`, sao chép nguyên văn khối bên dưới và dán vào. Khi hoàn thành, chuyển toàn bộ **Return Evidence Bundle** về Phiên Đầu Não để thẩm định Cổng `M1` & `M2`.

```markdown
Bạn là Coding-Agent phụ trách thực thi **PACK-1 (Giai đoạn 1: Dọn móng Downstream RFX-1, Vá bảo mật Scope/MCP Fallback/Rate Limit/Wildcard Origin & Mở UPSERT_API)** trực tiếp trong kho **`d:\PROJECTS\RagFlowMaster`**.

### 1. Tài liệu bắt buộc đọc đầy đủ TRƯỚC KHI lập kế hoạch hoặc sửa mã
1. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\handoff-packs\pack-1-ragflow\SPEC.md`
2. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md`
3. `d:\PROJECTS\RagFlowMaster\_bmad-output\program-phase1-ecosystem-foundation\contracts\CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md`
4. `d:\PROJECTS\RagFlowMaster\AGENTS.md` và `d:\PROJECTS\RagFlowMaster\docs\architecture\ragflow-custom-extension-architecture-and-sync-workflow.md`

### 2. Ràng buộc bất biến (Vi phạm 1 điều = REJECT)
- **KHÔNG** tạo hoặc giữ bất kỳ file custom nào trong `internal/migration/v000xxx_*.go` (bắt buộc di dời `v000002_add_llm_usage_failover_column.go` sang `internal/ext/schema/ensure.go` trước khi viết tính năng mới).
- **KHÔNG** thêm mã Python; tuân thủ GORM explicit binding (`Where("id = ?", id)`); mọi file mới mang header Apache-2.0 chuẩn.
- **KHÔNG** sửa chen > 15 dòng vào giữa hàm lõi upstream; cô lập tối đa vào `internal/ext/<domain>/`, `internal/router/custom_routes.go` và `web/src/ext/` (alias `@/ext/*`).
- **KHÔNG** mở rộng phạm vi sang Widget v2 UI (thuộc GĐ2 Vòng 0) hay Video Parser.
- Bảo toàn 100% 9 cụm tính năng custom hiện có.

### 3. Thứ tự thực thi bắt buộc (2 bước tuần tự)
1. **Bước 1 (`PACK-1A` — Mốc M1):** Di dời `v000002` sang `internal/ext/schema/ensure.go` (`custom_schema_version`), xóa dead code `web/src/layouts/components/mobile-bottom-nav.tsx`, dựng seam `internal/router/custom_routes.go` và alias `@/ext/*`. Chạy `audit_upstream_delta.ps1 -SkipFetch` xác nhận `0` collision migration trước khi sang Bước 2.
2. **Bước 2 (`PACK-1B` — Mốc M2):**
   - Vá `withAgentEnforcedDocScope` (`internal/service/agent.go`) khóa cứng bộ lọc server-side, cấm client ghi đè.
   - Bọc `MCP Graceful Fallback` (`internal/ext/mcp/`) chống sập Eino `ToolsNode` khi timeout/5xx/503 và hỗ trợ phát tín hiệu `RAGFLOW_WIDGET_AUTH_EXPIRED` khi gặp `401 TOKEN_EXPIRED` theo `CONTRACT-01`.
   - Triển khai `PUT/DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key` theo `CONTRACT-02` Section 2 (idempotent `created`/`unchanged`/`updated`, 0 re-embed thừa).
   - Triển khai Rate Limit công cộng (`HTTP 429`) + Wildcard Origin (`https://*.qltn.vn`, bỏ trần 20) áp cho cả Chatbot và Agentbot (`internal/ext/gateway/`).
   - Hạ mặc định `defaultAgenticTokenBudget` tại `internal/service/agentic_pipeline.go:76` từ `500_000` về `64_000`.
   - Nâng cấp `tools/local-ai-hub/main.go` giả lập `401 TOKEN_EXPIRED`, `503`, `timeout 12s` để tự kiểm chứng song song không cần chờ QLTN.

### 4. Kiểm chứng & Return Evidence Bundle bắt buộc nộp về Đầu Não
Chạy build & kiểm thử thật (`bash build.sh --test`, `./bin/ragflow_server --help`, `web/` `type-check` + `build`, triển khai & kiểm chứng sống trên Docker Desktop `http://localhost:3060` + `local-ai-hub :18000`) và nộp nguyên văn đủ 5 mục bằng chứng theo Section 3 của `SPEC.md` (không tóm tắt miệng).
```
