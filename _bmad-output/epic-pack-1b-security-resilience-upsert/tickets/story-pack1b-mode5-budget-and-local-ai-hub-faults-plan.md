---
title: '[PACK-1B · M2] Hạ trần Mode 5 về 64_000 & mở rộng mock lỗi CONTRACT-01 trên local-ai-hub'
type: feature
ticket: '4'
created: '2026-12-30'
status: built
baseline_revision: '245a967cd67114318c65b085abf83def192ce206'
route: full
route_source: pinned
risk: medium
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
  - _bmad-output/program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md
  - internal/service/agentic_pipeline.go
  - internal/common/token_budget.go
  - internal/common/environments.go
  - tools/local-ai-hub/main.go
warnings: []
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-07, REQ-08, OKR-2, OKR-3, INV-2, INV-5

**Problem:** Mode 5 (`internal/service/agentic_pipeline.go`) đang đặt trần mặc định `500_000` token (lệch với `common.DefaultAgenticTokenBudget = 64_000` và comment cũ tại `environments.go`), gây rủi ro vượt chi phí `CONST-07`; đồng thời `tools/local-ai-hub/main.go` chưa giả lập các mã lỗi `CONTRACT-01` (`401`, `403`, `429`, `503`, `timeout 12s`, `isError=true`) khiến việc kiểm thử tự động MCP fallback và reactive refresh bị phụ thuộc vào QLTN.

**Approach:** Đồng bộ `defaultAgenticTokenBudget` về `int(common.DefaultAgenticTokenBudget)` (`64_000`) với override qua `RAGFLOW_AGENTIC_TOKEN_BUDGET` (kể cả `0` để tắt trần), cập nhật tài liệu biến môi trường, và mở rộng `/mcp` + `/mcp/fault/<mode>` trên `tools/local-ai-hub/main.go` kèm bộ đếm `mcp_faults` trên `/health` mà giữ nguyên 100% hành vi mặc định cho `GATE-09`.

## Boundaries & Constraints

**Always:**
- `INV-2` (`rfx1-thin-seam-boundary`): Giữ thay đổi trên các tệp lõi upstream (`internal/service/agentic_pipeline.go`, `internal/common/environments.go`) tối giản (`<= 15` dòng); mọi file Go mới mang header bản quyền Apache-2.0.
- `INV-5` (`preserve-nine-custom-clusters`): Giữ nguyên hành vi `/mcp` mặc định (`initialize`, `notifications/initialized`, `tools/list`, `tools/call` cho 3 tool hiện hữu), `/v1/rerank` fault inject (`bge-reranker-fault-inject`), `GATE-09` và `seed-local-uat`.
- Trả đúng mã lỗi và header chuẩn `CONTRACT-01 v1.1.0` để khớp `internal/mcp/client/auth_policy.go` và `internal/ext/mcp/fallback.go`.
- Xử lý `timeout12s` context-aware bằng `time.NewTimer` + `defer timer.Stop()` + `select` trên `r.Context().Done()` để không rò goroutine/timer khi client cắt ở `10s`.

**Never:**
- Không sửa `internal/service/chat.go` (`:338`), `internal/common/token_budget.go`, `web/`, `tickets.toml`, `epic-*.md`, `.agents/skills/bmad*`, `_bmad/config.toml`.
- Không thêm mã Python; không sửa các kịch bản live deploy (thuộc Ticket `7` / S7) hoặc logic MCP client/fallback (đã triển khai tại Ticket `5` / S5).
- Không chạy `tickets.py mark`/`note` hoặc deploy Docker Desktop dùng chung (`:3060`/`:18000`).

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| REQ-07 | Default budget unset | `RAGFLOW_AGENTIC_TOKEN_BUDGET` unset/blank | `resolveAgenticTokenBudget()` trả `64_000` (`int(common.DefaultAgenticTokenBudget)`) | Malformed string fallback an toàn về `64_000` |
| REQ-07 | Explicit override & disable | `RAGFLOW_AGENTIC_TOKEN_BUDGET="12000"` hoặc `"0"` / `"-1"` | `"12000"` -> gắn budget `12_000`; `"0"`/`"-1"` -> không gắn budget (`TokenBudgetLimit == 0`) | Không lỗi; tắt trần có chủ đích |
| REQ-07 | Budget exhaustion in Mode 5 | `agentic_rag.Run` tiêu thụ `>= 64_000` token | Hủy `runCtx` với cause `common.ErrTokenBudget`, ngắt vòng ReAct và trả kết quả tổng hợp từ `SynthModel` (`0` treo, `0` panic) | `runErr == nil`, `errors.Is(context.Cause(runCtx), common.ErrTokenBudget)` |
| REQ-08 | Default `/mcp` & `/v1/rerank` preserved | Request không có fault trigger | `initialize`, `tools/list`, `tools/call` (3 tool) & `/v1/rerank` (`bge-reranker-fault-inject` -> `503`) giữ nguyên 100%; `mcp_faults == 0` | Không hồi quy `GATE-09` |
| REQ-08 | Trigger A/B/C phase filtering | Fault đặt mặc định (`phase=call`), `phase=init`, hoặc `phase=all` qua Bearer token / `?fault=` / `/mcp/fault/<mode>` / `X-Mock-MCP-Fault` | `phase=call`: `initialize`/`tools/list` trả `200`, chỉ `tools/call` nổ lỗi; `phase=init`: nổ ở `initialize`/`notifications/initialized`/`tools/list`; `phase=all`: nổ mọi JSON-RPC method | Unknown explicit fault trả `400` JSON lỗi |
| REQ-08 | CONTRACT-01 HTTP & JSON-RPC faults | `401_expired`, `401_revoked`, `403_scope`, `429`, `503`, `timeout12s`, `tool_error` | Đúng HTTP status (`401`/`403`/`429`/`503`/`504`/`200`), `errorCode`, `WWW-Authenticate`/`Retry-After: 5`, `isError: true` chứa `Bearer dummy-secret-for-redaction-test`, tăng atomic `counters.mcp_faults` trên `/health` | `timeout12s` thoát ngay khi client cancel context; `mcp_faults` vẫn tăng trước khi chờ |

</intent-contract>

## Code Map

- `internal/common/token_budget.go:32` -- Read-only nguồn chân lý `const DefaultAgenticTokenBudget int64 = 64_000`, `ErrTokenBudget`, `WithTokenBudget`, `ChargeTokens`.
- `internal/service/agentic_pipeline.go:74-76,128-131` -- Định nghĩa `defaultAgenticTokenBudget` và nơi đọc `common.EnvAgenticTokenBudget` để gắn `common.WithTokenBudget`.
- `internal/common/environments.go:573-582` -- Khai báo `EnvAgenticTokenBudget` và doc comment đang ghi `"500k"`.
- `internal/service/agentic_budget_test.go` -- File test mới cho `M5-01` và `M5-02`.
- `internal/mcp/client/auth_policy.go:144-235` & `internal/ext/mcp/fallback.go:56-199` -- Read-only tham chiếu chuẩn parse `errorCode`, `WWW-Authenticate`, `Retry-After`, và `isError=true`.
- `tools/local-ai-hub/main.go:23-30,194-211,690-849,950-966` -- `hubCounters`, `handleHealth`, `handleMCP`, đăng ký route mux.
- `tools/local-ai-hub/main_test.go` -- File pure-Go test mới cho `M5-03`.

## Tasks & Acceptance

**Execution:**
- [x] `internal/service/agentic_pipeline.go` -- Đổi `defaultAgenticTokenBudget` thành `int(common.DefaultAgenticTokenBudget)` và tách helper nhỏ `resolveAgenticTokenBudget()` cho dòng 128 -- Khớp `CONST-07` (`64_000`), giữ nguyên override `0` và dễ kiểm thử trực tiếp (`<= 15` dòng diff).
- [x] `internal/common/environments.go` -- Cập nhật comment tại `EnvAgenticTokenBudget` từ `500k` sang `64k` tham chiếu `common.DefaultAgenticTokenBudget` -- Đồng bộ tài liệu cấu hình với mã thực thi.
- [x] `internal/service/agentic_budget_test.go` -- Tạo mới unit test có header Apache-2.0 kiểm chứng `M5-01` (unset/override/0/malformed/negative) và `M5-02` (tiêu thụ `>= 64_000` token trong `agentic_rag.Run` ngắt bằng `common.ErrTokenBudget` và trả lời từ `SynthModel`) -- Bao phủ toàn bộ biên `REQ-07`.
- [x] `tools/local-ai-hub/main.go` -- Thêm `MCPFaults atomic.Int64` vào `hubCounters` & `/health`, tách `func (h *aiHub) handler() http.Handler`, đăng ký `/mcp/fault/`, và bổ sung resolver + responder cho Trigger A/B/C, `phase=call|init|all`, `delay_ms` và đủ 7 chế độ fault `CONTRACT-01` -- Đáp ứng `REQ-08` mà không phá `/mcp` mặc định hay `/v1/rerank`.
- [x] `tools/local-ai-hub/main_test.go` -- Tạo mới pure-Go unit test có header Apache-2.0 kiểm chứng `M5-03`: `/mcp` mặc định, `/v1/rerank` fault inject, cả 3 nhóm trigger (Bearer/query/route/header), đủ 7 chế độ fault, `phase=call|init|all`, client cancel sớm trên `timeout12s`, và bộ đếm `counters.mcp_faults` trên `/health` -- Đảm bảo không hồi quy `GATE-09`.

**Acceptance Criteria:**
- REQ-07 (OKR-2): WHEN `RAGFLOW_AGENTIC_TOKEN_BUDGET` is unset, `internal/service/agentic_pipeline.go` shall enforce a default budget of `64_000` tokens (`int(common.DefaultAgenticTokenBudget)`), honor positive overrides and `0` disable semantics, and cancel an exhausted `agentic_rag.Run` with `common.ErrTokenBudget` without hang or panic.
- REQ-08 (OKR-2): WHEN callers invoke `/mcp` or `/mcp/fault/<mode>` with any Trigger A/B/C fault selector and phase (`call` default, `init`, `all`), `tools/local-ai-hub/main.go` shall return the exact `CONTRACT-01` status/headers/payload (or JSON-RPC `isError: true` containing `Bearer dummy-secret-for-redaction-test`) and increment `counters.mcp_faults` on `/health`, while leaving default `/mcp` and `/v1/rerank` behavior unchanged.
- INV-2 & INV-5 (OKR-3): WHEN verified by Go CGO tests (`./internal/common/... ./internal/service/...`) and pure-Go tests (`tools/local-ai-hub`), all tests shall pass 100%, all new Go files shall carry the Apache-2.0 header, and forbidden files shall remain unmodified.

## Implementation Notes

- Đã đồng bộ `defaultAgenticTokenBudget = int(common.DefaultAgenticTokenBudget)` (`64_000`) và tách helper `resolveAgenticTokenBudget()` trong `internal/service/agentic_pipeline.go` (+6/-2 dòng), giữ nguyên override `RAGFLOW_AGENTIC_TOKEN_BUDGET` (kể cả `0` để tắt trần).
- Đã cập nhật comment `EnvAgenticTokenBudget` từ `500k` sang `64k` tại `internal/common/environments.go` (+2/-5 dòng).
- Đã tạo mới `internal/service/agentic_budget_test.go` (Apache-2.0) kiểm chứng `M5-01` (unset/override/0/negative/malformed), ngưỡng biên `63_999 -> 64_000`, và `M5-02` (`agentic_rag.Run` hủy bằng `common.ErrTokenBudget` và trả câu trả lời tổng hợp từ `SynthModel`).
- Đã mở rộng `tools/local-ai-hub/main.go`: thêm `counters.mcp_faults` trên `/health`, tách `handler()`, đăng ký `/mcp/fault/`, triển khai đủ Trigger A/B/C, lọc `phase=call|init|all`, `delay_ms`, 7 chế độ fault chuẩn `CONTRACT-01` (khớp `internal/mcp/client/auth_policy.go` & `internal/ext/mcp/fallback.go`) và xử lý `timeout12s` context-aware bằng `time.NewTimer` + `defer timer.Stop()`.
- Đã tạo mới `tools/local-ai-hub/main_test.go` (Apache-2.0) kiểm chứng `M5-03` và bảo toàn `GATE-09` (`/mcp` mặc định + `/v1/rerank` fault inject).
- Lưu ý cho Ticket 7 (Live Docker M2): Khi rebuild image `ragflow-local-ai-hub:local`, có thể kiểm chứng trực tiếp `/mcp/fault/<mode>`, `/mcp?fault=<mode>&phase=<call|init|all>`, `X-Mock-MCP-Fault`, các Bearer token `expired-token`/`revoked-token`/`forbidden-token`/`rate-limited-token`/`unavailable-token`/`timeout-token`, và trường `counters.mcp_faults` trên `/health`.

## Plan Change Log

## Review Triage Log

### 2026-12-30 — Review pass
- verdicts: 8 findings — high 0, medium 0, low 2, false 6, maybe-false 0
- findings:
  - `[false]` `[reject]` (`blind-hunter`) `tools/local-ai-hub/main.go:880-895`: Báo `invalidFault` trả 400 ngay cả khi `phase=call` trên `tools/list` — Đã kiểm chứng: fail-fast `400 INVALID_MOCK_FAULT` cho mode sai cú pháp giúp phát hiện lỗi gõ sai trong kịch bản test ngay từ handshake, còn mode hợp lệ vẫn tuân thủ `phase=call`.
  - `[low]` `[reject]` (`blind-hunter`) `tools/local-ai-hub/main.go:820`: `resolveBearerFaultMode` dùng `SplitN(..., " ", 2)` không tách ký tự tab giữa `Bearer` và token — Không đáng thêm nhánh vì HTTP Bearer chuẩn RFC 6750 dùng dấu cách đơn và không gặp trong thực tế sử dụng.
  - `[false]` `[reject]` (`blind-hunter`) `tools/local-ai-hub/main.go:885`: `resolveMCPFaultPhase` rơi mặc định về `call` khi `phase` không nhận diện — Hành vi mặc định an toàn (`phase=call`) bảo đảm `initialize`/`tools/list` không bị gãy khi caller bỏ trống tham số.
  - `[false]` `[reject]` (`blind-hunter`) `tools/local-ai-hub/main.go:933`: `DELETE /mcp/fault/*` bỏ qua fault injection và trả `204` — Đúng ý đồ để bước dọn phiên MCP luôn thành công.
  - `[false]` `[reject]` (`blind-hunter`) `tools/local-ai-hub/main.go:955`: `delay_ms <= 0` hoặc malformed quay về `12s` — Đúng ý đồ chống lỗi tắt nhầm độ trễ mô phỏng `12s` trên môi trường live.
  - `[false]` `[reject]` (`blind-hunter`) `internal/service/agentic_budget_test.go:196`: Nhánh `time.After(200ms)` ở turn 2 của `exploreDriver` — Giống mẫu `internal/agentic_rag/finalize_answer_test.go:104`, và ngay cả khi turn 2 kịp trả về thì token vẫn vượt ngưỡng và hủy ở vòng kế tiếp nên không gây flake.
  - `[false]` `[reject]` (`blind-hunter`) `tools/local-ai-hub/main.go:73`: Tag `json:"mcp_faults"` trên `hubCounters` không được marshal trực tiếp — Nhất quán với 6 trường counter hiện hữu trên cùng struct.
  - `[low]` `[patch]` (`verification-gap`) `tools/local-ai-hub/main_test.go:402`: Vòng lặp `routeCases` cho `/mcp/fault/{401_revoked,403_scope,429,tool_error}` mới chỉ assert HTTP status mà chưa assert `errorCode`/`isError` — Đã vá bổ sung assertion `errorCode` và `result.isError` cho từng route alias và chạy lại `go test -v -race ./...` PASS 100%.

## Auto Run Result

- **Status:** built
- **Summary of implemented change:** Đã hạ trần mặc định Mode 5 từ `500_000` xuống `64_000` (`common.DefaultAgenticTokenBudget`) tại `internal/service/agentic_pipeline.go`, đồng bộ tài liệu `internal/common/environments.go`, bổ sung unit test `M5-01`/`M5-02` tại `internal/service/agentic_budget_test.go`, và mở rộng `tools/local-ai-hub/main.go` + `tools/local-ai-hub/main_test.go` với đủ 3 cơ chế kích hoạt fault `CONTRACT-01`, 7 chế độ fault (bao gồm `timeout12s` context-aware và `tool_error` kèm chuỗi redaction), lọc theo `phase=call|init|all`, và bộ đếm `counters.mcp_faults` trên `/health` mà giữ nguyên 100% hành vi `/mcp` và `/v1/rerank` cho `GATE-09`.
- **Files changed:**
  - `internal/service/agentic_pipeline.go` -- Đổi `defaultAgenticTokenBudget` sang `int(common.DefaultAgenticTokenBudget)` (`64_000`) và tách helper `resolveAgenticTokenBudget()`.
  - `internal/common/environments.go` -- Đồng bộ doc comment `EnvAgenticTokenBudget` từ `500k` sang `64k`.
  - `internal/service/agentic_budget_test.go` -- Unit test mới (Apache-2.0) cho `M5-01` (unset/override/0/negative/malformed), biên `64_000`, và `M5-02` (`agentic_rag.Run` hủy bằng `common.ErrTokenBudget` + fallback `SynthModel`).
  - `tools/local-ai-hub/main.go` -- Mở rộng mock fault `CONTRACT-01` (Trigger A/B/C, `phase=call|init|all`, 7 modes, `timeout12s` context-aware, `counters.mcp_faults` trên `/health`, `handler()`).
  - `tools/local-ai-hub/main_test.go` -- Pure-Go unit test mới (Apache-2.0) kiểm chứng `M5-03` và không hồi quy `GATE-09`.
  - `_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-mode5-budget-and-local-ai-hub-faults-plan.md` -- Kế hoạch triển khai, nhật ký review và kết quả chạy tự động.
- **Review findings breakdown:** Tổng 8 phát hiện từ 4 ống kính (`blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`): 1 patch `low` (bổ sung assert `errorCode`/`isError` cho route alias trong `tools/local-ai-hub/main_test.go`), 0 deferred, 7 rejected (6 `false` đã bác bỏ có chứng cứ, 1 `low` không đáng tăng độ phức tạp).
- **Follow-up review recommendation:** `false` (patched counts by verdict: `high: 0, medium: 0, low: 1`).
- **Verification performed:**
  - Docker BuildKit CGO (`Dockerfile.test-dev4`): `gofmt -l` sạch + `./build.sh --test ./internal/common/... ./internal/service/...` PASS 100% (mọi gói `internal/common`, `internal/service/...`, `deepdoc/native` đều `ok`, exit 0).
  - Pure Go race test `tools/local-ai-hub`: `gofmt -l` sạch + `go test -v -race ./...` PASS 100% (4/4 test suites + 9/9 subtests Trigger A, exit 0).
- **Residual risks:** Không có rủi ro mở trong phạm vi Lớp 1; bước rebuild container `ragflow-local-ai-hub:local` và probe sống `:3060`/`:18000` thuộc Ticket `7` (Wave 3 Live Gate M2).

## Design Notes

- **Thứ tự ưu tiên Trigger trên `local-ai-hub`:** (1) Route `/mcp/fault/<mode>` -> (2) Query `?fault=<mode>` -> (3) Header `X-Mock-MCP-Fault` -> (4) `Authorization: Bearer <token>` (`expired-token`/`mock-expired-*`, `revoked-token`/`mock-revoked-*`, `forbidden-token`/`mock-forbidden-*`, `rate-limited-token`, `unavailable-token`, `timeout-token`). Token thông thường không khớp danh sách trên sẽ không kích hoạt fault.
- **Lọc theo `phase`:** Mặc định `call` (chỉ áp cho `tools/call` để handshake `initialize` + `tools/list` luôn xanh); `init` áp cho `initialize`, `notifications/initialized`, `tools/list`; `all` áp cho mọi JSON-RPC POST method.
- **Context-aware `timeout12s`:** Ghi nhận `h.counters.MCPFaults.Add(1)` trước khi ngủ `delay` (mặc định `h.timeoutFaultDelay = 12 * time.Second`, cho phép override bằng `?delay_ms=<1..60000>` cho test), dùng `timer := time.NewTimer(delay); defer timer.Stop()` cùng `select { case <-timer.C: ... case <-r.Context().Done(): return }`.

## Verification

**Commands:**
- Docker BuildKit CGO test (`D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.test-dev4`): `./build.sh --test ./internal/common/... ./internal/service/...` -- expected: exit 0, `TestAgenticBudget*` và toàn bộ test trong `internal/common`, `internal/service` PASS 100%.
- Pure Go test `tools/local-ai-hub`: `docker run --rm -v "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-4\tools\local-ai-hub:/src" -w /src ragflow-go-builder:wave6 go test -v ./...` -- expected: exit 0, mọi test `M5-03` PASS 100%.
- Kiểm tra format & phạm vi diff: `gofmt -l` trống trên mọi file Go chạm, `git diff --stat` chỉ gồm 5 file mã/test thuộc Story 4 + file plan.
