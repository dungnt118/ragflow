---
id: 4
type: story
title: "[PACK-1B · M2] Hạ trần Mode 5 về 64_000 & mở rộng mock lỗi CONTRACT-01 trên local-ai-hub"
parent: epic-pack-1b-security-resilience-upsert
covers: [REQ-07, REQ-08]
okrs: [OKR-2, OKR-3]
invariants: [INV-2, INV-5]
context:
  - _bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md
  - internal/service/agentic_pipeline.go
  - internal/common/token_budget.go
  - internal/common/environments.go
  - tools/local-ai-hub/main.go
after: []
refined: true
hitl: false
risk: medium
---

# [PACK-1B · M2] Hạ trần Mode 5 về 64_000 & mở rộng mock lỗi CONTRACT-01 trên local-ai-hub

## Description

Thực thi hạng mục 5 của `SPEC.md` (`PACK-1B`):

1. **Siết trần chi phí Mode 5 (`CONST-07`):**
   - Tại `internal/service/agentic_pipeline.go:76`, đổi `const defaultAgenticTokenBudget = 500_000` sang `const defaultAgenticTokenBudget = int(common.DefaultAgenticTokenBudget)` (`64_000`), giữ nguyên cơ chế override qua `RAGFLOW_AGENTIC_TOKEN_BUDGET` (kể cả `0` để tắt trần nếu operator chủ động cấu hình).
   - Đồng bộ comment `"500k"` -> `"64k"` tại `internal/common/environments.go:577-582`.
   - Thêm unit test `internal/service/agentic_budget_test.go`.
2. **Nâng cấp Mock Hub (`tools/local-ai-hub/main.go`):**
   - Giữ nguyên 100% hành vi `/mcp` mặc định cho `GATE-09` và `seed-local-uat`.
   - Hỗ trợ 3 cách kích hoạt fault `CONTRACT-01` (ưu tiên `phase=call` mặc định để `tools/list` khi setup vẫn thành công, hỗ trợ thêm `phase=init|all`):
     - **Trigger A (Bearer token):** `expired-token`/`mock-expired-*` -> `401 TOKEN_EXPIRED` (kèm `WWW-Authenticate`), `revoked-token`/`mock-revoked-*` -> `401 CREDENTIAL_REVOKED`, `forbidden-token`/`mock-forbidden-*` -> `403 INSUFFICIENT_SCOPE`, `rate-limited-token` -> `429 RATE_LIMITED` (`Retry-After: 5`), `unavailable-token` -> `503 AUTH_INFRASTRUCTURE_UNAVAILABLE` (`Retry-After: 5`), `timeout-token` -> ngủ context-aware `12s` rồi `504`.
     - **Trigger B (Query/Route alias):** `/mcp?fault=<mode>&phase=<call|init|all>` và `/mcp/fault/<mode>` (`401_expired`, `401_revoked`, `403_scope`, `429`, `503`, `timeout12s`, `tool_error` trả JSON-RPC `isError: true` kèm chuỗi `Bearer dummy-secret-for-redaction-test`).
     - **Trigger C (Header):** `X-Mock-MCP-Fault`.
   - Bổ sung bộ đếm atomic `mcp_faults` vào payload JSON của `/health` để E2E kiểm chứng tất định.
   - Thêm unit test `tools/local-ai-hub/main_test.go` (pure Go, không cần CGO).

## Requirements

- **REQ-07 (OKR-2) — mode5-token-budget-64k:** WHEN `RAGFLOW_AGENTIC_TOKEN_BUDGET` is unset, `agentic_pipeline.go` shall enforce a default budget of `64_000` tokens while keeping environment overrides intact.
- **REQ-08 (OKR-2) — local-ai-hub-fault-mocks:** `tools/local-ai-hub/main.go` shall simulate `401 TOKEN_EXPIRED`, `401 CREDENTIAL_REVOKED`, `403`, `429`, `503`, `12s` timeout, and `isError=true` faults without breaking `GATE-09`.

## Invariants & Boundaries

- Binding invariants: `INV-2` (`rfx1-thin-seam-boundary`), `INV-5` (`preserve-nine-custom-clusters`).
- Must not change: Không sửa `internal/service/chat.go:338` (Rerank đã live & được kiểm chứng qua `GATE-09`); không phá `/mcp` mặc định và `/v1/rerank` fault inject hiện hữu; không sửa `internal/common/token_budget.go`.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| M5-01 | `RAGFLOW_AGENTIC_TOKEN_BUDGET` unset / `12000` / `0` | Mặc định trả `64_000` (khớp `common.DefaultAgenticTokenBudget`); `12000` -> `12_000`; `0` -> không đặt trần | `internal/service/agentic_budget_test.go` |
| M5-02 | Tiêu thụ token đạt/vượt `64_000` trong `agentic_pipeline` | Ngắt vòng lặp với `common.ErrTokenBudget`, trả kết quả suy luận hiện có (`0` treo, `0` panic) | `internal/service/agentic_budget_test.go` |
| M5-03 | Gọi `/mcp` mặc định và các trigger Bearer/query/route/header (`401_expired`, `401_revoked`, `403_scope`, `429`, `503`, `timeout12s` dùng `delay_ms` ngắn trong unit test, `tool_error`) | Default `/mcp` giữ nguyên tool list/call; từng fault trả đúng HTTP status, JSON `errorCode`, `WWW-Authenticate` / `Retry-After` và tăng `mcp_faults` trên `/health` | `tools/local-ai-hub/main_test.go` |

Verify: `./build.sh --test ./internal/service/...` (Docker BuildKit CGO) và `cd tools/local-ai-hub && go test -v ./...` đều PASS 100%.

## References

- parent — `_bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md`, Requirements REQ-07..08
- contract — `_bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md`, Section 3

## Notes

- Tạo mới: `internal/service/agentic_budget_test.go`, `tools/local-ai-hub/main_test.go`.
- Với test `timeout12s` trên `local-ai-hub`, dùng `select { case <-time.After(delay): case <-r.Context().Done(): return }` để giải phóng goroutine ngay khi client cắt timeout `10s`.
