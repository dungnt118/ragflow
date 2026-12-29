---
runScope: 'epic'
runKey: 'epic-pack-1b-security-resilience-upsert'
workflowStatus: completed
stepsCompleted:
  - 'step-01-load-context'
  - 'step-02-define-thresholds'
  - 'step-03-gather-evidence'
  - 'step-04-evaluate-and-score'
  - 'step-04e-aggregate-nfr'
  - 'step-05-generate-report'
lastStep: 'step-05-generate-report'
lastSaved: '2026-12-30'
workflowType: 'testarch-nfr-assess'
sourceSha: 'e640fd6cfbd085440ffcf4aaaeb7fa8278a06901'
inputDocuments:
  - 'AGENTS.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md'
  - '_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1b-security-resilience-upsert.md'
  - '_bmad-output/test-artifacts/trace/traceability-matrix-epic-pack-1b-security-resilience-upsert.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-agent-enforced-doc-scope-lock-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-external-document-upsert-api-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-gateway-ratelimit-and-wildcard-origin-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-mode5-budget-and-local-ai-hub-faults-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-mcp-graceful-fallback-and-401-sse-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-frontend-auth-bridge-and-wildcard-origin-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-live-docker-m2-and-return-evidence-plan.md'
---

# Kiểm Toán Bằng Chứng NFR (NFR Evidence Audit) — `epic-pack-1b-security-resilience-upsert` (`PACK-1B · Mốc M2`)

**Ngày kiểm toán:** `2026-12-30`
**Phạm vi (`runScope` / `runKey`):** `epic` / `epic-pack-1b-security-resilience-upsert` (`PACK-1B Security, Resilience & UPSERT_API`)
**Commit đóng băng kiểm toán:** `e640fd6cfbd085440ffcf4aaaeb7fa8278a06901` (`feat/connect-to-atlas`)
**Chế độ điều phối:** `sequential` (4 miền NFR tuần tự, không tạo worker phụ)
**Trạng thái tổng thể (Overall Status):** **CONCERNS** ⚠️ *(0 blockers · 0 lỗi trong phạm vi PACK-1B · 1 advisory trung bình từ baseline tiền nhiệm `web/` ngoài phạm vi PACK-1B)*

---

> **Nguyên tắc kiểm toán:** Mọi phán quyết chỉ dựa trên bằng chứng thực thi thực tế đã kiểm chứng trên đĩa và runtime (Go CGO unit/integration/race, SQLite, miniredis, Jest behavioral tests, Docker Desktop `:3060` + `local-ai-hub :18000`, `GATE-01..09`, `Live-1..6`). Đặc tả/hợp đồng chỉ dùng làm `Threshold Source`, không bao giờ tính là bằng chứng triển khai.

## Executive Summary

**Kết quả đánh giá (`declared_nfr_criteria`):** **12 PASS, 1 CONCERNS, 0 FAIL** trên tổng số **13 tiêu chí NFR** thuộc 4 miền:

- **Security:** **PASS** ✅ (`4/4` PASS · Risk: `LOW`)
- **Reliability / Resilience:** **PASS** ✅ (`4/4` PASS · Risk: `LOW`)
- **Performance / Cost:** **PASS** ✅ (`2/2` PASS · Risk: `LOW`)
- **Maintainability:** **CONCERNS** ⚠️ (`2/3` PASS, `1/3` CONCERNS · Risk: `MEDIUM` — chỉ do baseline tiền nhiệm `web/` ngoài phạm vi PACK-1B còn `68` lỗi `tsc`, `23/312` Jest suites FAIL và `498` warnings `oxlint`)

**Blockers:** **0** (`blockers: false`) · **Critical/High Issues:** **0** · **Medium Advisory (ngoài phạm vi PACK-1B):** **1**

**Khuyến nghị tổng thể:** Đạt đầy đủ điều kiện mở cổng Mốc `M2` (`PACK-1B` sẵn sàng ghép 4-Stack Mesh tại Mốc `M3`).

---

## 1. Security Assessment

**Domain Status:** **PASS** ✅ (`4/4` PASS, `0` CONCERNS, `0` FAIL · Risk Level: `LOW`)

### 1.1 Khóa Phạm Vi Tài Liệu Phía Server (Scope Lock) & Fail-Closed
- **Criterion ID:** `security-server-side-scope-lock-and-fail-closed`
- **Status:** **PASS** ✅
- **Threshold:** `RunAgent` nạp khóa server từ DSL (`versionRow.DSL` khi `release=true`), bỏ qua 100% `userInput` (trực tiếp, sau `NormalizeAgentInput`, biến thể chữ hoa/khoảng trắng/lồng, rỗng/null) khi có server lock, `strict_metadata_scope=true` hoặc `embed_web`; fail-closed `[]string{}` khi strict trả rỗng/`-999`/thiếu KB; `0%` rò chéo tài liệu.
- **Actual:** `SL-01..SL-07` (`agent_scope_test.go`, `agent_scope_lock_test.go`, `pack1b_cross_story_boundary_test.go`) PASS 100%; `Live-1` trên `:3060` xác nhận `Case 1A`: `saw_doc_A=True leaked_doc_B=False`, `Case 1B`: `leaked_any_doc=False`.
- **Evidence:** `internal/ext/scope/agent_scope_test.go`, `internal/service/agent_scope_lock_test.go`, `internal/service/pack1b_cross_story_boundary_test.go`, `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-1`.

### 1.2 Zero Token Leak (`LEAKS=0`), Redaction & Bảo Toàn `floating-chat-widget.tsx`
- **Criterion ID:** `security-zero-token-leak-and-redaction`
- **Status:** **PASS** ✅
- **Threshold:** `0` rò `X-MCP-Authorization` hoặc raw body `401`/`403`/`429`/`5xx` ra `.Error()`, tool-text, SSE payload, logs, DB, T0 cache hay hồ sơ bàn giao (`LEAKS=0`); `0` dòng sửa `web/src/components/floating-chat-widget.tsx`.
- **Actual:** `checkMCPHTTPStatus` đọc tối đa `4096` bytes chỉ trích allowlist `errorCode` (`CONTRACT-01`); `MCP-02`/`MCP-06` & `TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak` PASS; `Live-3` xác nhận `leak_sse=False`, `leak_log=False`; quét `9` secret `portainer.env` trên diff & bundle trả `LEAKS=0`; `git diff --numstat 92efb6251..HEAD -- web/src/components/floating-chat-widget.tsx` = `0` (khóa thêm bởi `pack1b-contract-parity.test.ts:213`).
- **Evidence:** `internal/mcp/client/auth_test.go`, `internal/ext/mcp/fallback_test.go`, `web/src/ext/__tests__/pack1b-contract-parity.test.ts`, `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §2, §4.3 `Live-3`, §6.

### 1.3 Wildcard Single-Label `https://*.qltn.vn` (Cap `500`), Parity 7 Endpoints/CORS & Safe `postMessage`
- **Criterion ID:** `security-wildcard-single-label-and-origin-parity`
- **Status:** **PASS** ✅
- **Threshold:** Chỉ khớp single-label DNS subdomain (`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`), cấm apex/multi-label/IP wildcard/TLD đơn/literal `*`/path/query/CRLF; trần `500` (từ chối `501`); đồng bộ 7 tuyến Chatbot/Agentbot + CORS + FE `origin-matcher.ts` + `embed-dialog`; `postMessage` không bao giờ truyền pattern wildcard.
- **Actual:** `GW-01..GW-04` PASS trên cả Go (`origin_test.go`, `widget_auth_test.go`, `cors_test.go`, `bot_origin_test.go`) lẫn TS (`origin-matcher.test.ts`, `pack1b-contract-parity.test.ts`, `use-dynamic-mcp-auth-bridge.test.ts`, `embed-dialog/__tests__/index.test.tsx`); `Live-5` trên `:3060` xác nhận `toa-nha-25.qltn.vn` `200`/`200` và `evil.com`/`a.b.qltn.vn`/`qltn.vn` `403`/`403` trên Chatbot & Agentbot.
- **Evidence:** `internal/ext/gateway/origin_test.go`, `internal/handler/bot_origin_test.go`, `web/src/ext/__tests__/origin-matcher.test.ts`, `web/src/ext/__tests__/pack1b-contract-parity.test.ts`, `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-5`.

### 1.4 Cổng Production HTTPS-Only Cho Dynamic MCP, Dataset ACL & GORM Explicit Binding
- **Criterion ID:** `security-prod-https-gate-acl-and-gorm-binding`
- **Status:** **PASS** ✅
- **Threshold:** `CallTool` chỉ cho phép gửi credential header qua cleartext `http://` khi `AllowPrivateHosts && !RequireHTTPS` (stack production giữ chặn cứng HTTPS-only); `UPSERT_API` kiểm tra `OperationUpdate`/`OperationDeleteContent`, sanitize filename chống path traversal, và 100% truy vấn GORM mới dùng explicit binding (`INV-4`).
- **Actual:** `TestCallTool_MCP08_CleartextHTTPMatrix` PASS 5 tổ hợp; trên stack chuẩn `portainer-stack.yaml`, `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false` không được đặt (HTTPS-only mặc định hoạt động), override tạm của `Live-3` đã hoàn nguyên sạch (`override_removed=True`); `TestHandlerAuthAndDatasetACL`, `TestValidationAndFilenameSanitization`, `TestExplicitGORMParameterBindingAndMySQLOnConflictDryRun` PASS 100%.
- **Evidence:** `internal/mcp/client/auth_test.go:440`, `internal/ext/sync/handler_test.go:254`, `internal/ext/sync/service_test.go:709,1212`, `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-3`, §4.4.

---

## 2. Reliability / Resilience Assessment

**Domain Status:** **PASS** ✅ (`4/4` PASS, `0` CONCERNS, `0` FAIL · Risk Level: `LOW`)

### 2.1 MCP Graceful Fallback (`0` Eino Crash) & Reactive Refresh Tối Đa `1` Replay/Turn
- **Criterion ID:** `reliability-mcp-graceful-fallback-and-reactive-refresh`
- **Status:** **PASS** ✅
- **Threshold:** `0` crash Eino `ToolsNode` khi outbound MCP gặp timeout (`>10s`), `5xx`/`503`, `429`, `403`, JSON-RPC error hoặc `isError=true`; `401 TOKEN_EXPIRED` phát SSE `mcp_auth_expired`, FE chờ tối đa `4000ms` + backoff `200ms` + replay tối đa `1` lần/turn (timeout giữ nguyên KB fallback); `401 CREDENTIAL_REVOKED` phát `mcp_auth_cleared`, xóa RAM ngay với `0` retry; `local-ai-hub` xử lý `timeout12s` context-aware không rò timer.
- **Actual:** `MCP-01..MCP-05` & `TestMCPFaultTimeout12s_ContextAwareCancellation` PASS 100%; `Live-2` trên `:3060` + `:18000` xác nhận `503` trả `[MCP_FALLBACK]` sau `0.06s` (`errors=0`) và `timeout12s` cắt sạch tại `10.04s` (`errors=0`); `Live-3` xác nhận đủ 2 SSE frames `mcp_auth_expired` & `mcp_auth_cleared`.
- **Evidence:** `internal/ext/mcp/fallback_test.go`, `internal/agent/tool/mcp_test.go`, `internal/service/chat_pipeline_t0_auth_test.go`, `tools/local-ai-hub/main_test.go`, `web/src/ext/__tests__/mcp-auth-bridge.test.ts`, `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-2`, `Live-3`.

### 2.2 Public Completion Rate Limit `429` (Kvrocks + Bounded In-Memory Fallback & Anti-XFF)
- **Criterion ID:** `reliability-public-rate-limit-429-and-fallback`
- **Status:** **PASS** ✅
- **Threshold:** Bảo vệ đủ 3 tuyến completion công cộng (`60 RPM`, burst `20`, `HTTP 429` + `Retry-After` >= 1 + `X-RateLimit-*`); dùng Kvrocks `EvalTokenBucketStrict` (`500ms`) và tự động fallback sang bounded in-memory limiter (`max 10_000` buckets) khi Kvrocks down/nil (`0` HTTP `500`, `0` panic); khóa theo `c.ClientIP()` chống giả mạo `X-Forwarded-For`.
- **Actual:** `GW-05..GW-07` (`miniredis` bình thường, `miniredis` đóng kết nối, `kvrocks.Get() == nil`, anti-XFF, eviction & concurrency) PASS 100%; `Live-4` trên `:3060` xác nhận 25 burst requests -> 20 `200` + 5 `429` với `Retry-After='1'`.
- **Evidence:** `internal/ext/gateway/ratelimit_test.go`, `internal/router/cors_test.go:300`, `internal/service/pack1b_cross_story_boundary_test.go:209`, `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-4`.

### 2.3 `UPSERT_API` Idempotency, Concurrency Lock & `RestAPIConnector` Coexistence
- **Criterion ID:** `reliability-idempotent-upsert-concurrency-and-coexistence`
- **Status:** **PASS** ✅
- **Threshold:** `PUT` idempotent (`201 created` -> `200 unchanged` -> `200 updated`), `DELETE` idempotent (`200 deleted` -> `200 not_found_idempotent`); 10 goroutine song song `0` lỗi duplicate-key, `0` data race (`-race`); phục hồi dangling sync map row; xóa orphan doc khi đổi `connector_id`; hội tụ định danh `DocumentIDResolver` với `RestAPIConnector` (`0%` trùng chunk).
- **Actual:** `UP-01..UP-08` PASS 100%, `./build.sh --test -race ./internal/ext/sync/...` PASS (`0` data races); `Live-6` trên `:3060` + MySQL/MinIO/ES thật PASS trọn 5 bước (`201` -> `200 unchanged` `embed_delta=0` -> `200 updated` -> `200 deleted` -> `200 not_found_idempotent`).
- **Evidence:** `internal/ext/sync/service_test.go`, `internal/ext/sync/handler_test.go`, `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-6`.

### 2.4 Sao Lưu MySQL Trước Deploy (`INV-6`), Sức Khỏe Runtime & Hồi Quy `GATE-01..09`
- **Criterion ID:** `reliability-backup-runtime-health-and-gate-regression`
- **Status:** **PASS** ✅
- **Threshold:** Sao lưu `.bmad-loop/cache/backup_pre_pack1b.sql` hợp lệ trước khi recreate; `/ragflow/bin/ragflow_server --help` `EXIT=0` (`0` panic); toàn bộ cụm Docker `Up`/`healthy`; `GATE-01..09` PASS 100%; dọn sạch tài nguyên tạm `pack1b_smoke_`.
- **Actual:** `backup_pre_pack1b.sql` (`992,416` bytes, SHA-256 `1EF65B78...3CD2F`, `-- Dump completed on 2026-12-30 04:46:39` < deploy `04:55:20`); `--help` `EXIT=0`; 7 container (`ragflow-server`, `local-ai-hub`, `mysql`, `es01`, `kvrocks`, `nats`, `minio`) đều `Up`/`healthy`; `GATE-01..09` **11/11 PASS (`EXIT=0`)**; `CLEANUP_CHECK: kb=0 canvas=0 dialog=0 mcp=0 sync_map=0`.
- **Evidence:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §3.3, §4.1–4.4, §5; `automation-summary-epic-pack-1b-security-resilience-upsert.md` §4.

---

## 3. Performance / Cost Assessment

**Domain Status:** **PASS** ✅ (`2/2` PASS, `0` CONCERNS, `0` FAIL · Risk Level: `LOW`)

### 3.1 Trần Chi Phí Mode 5 `64_000` Token, Bypass T0 Cache & `0` Re-Embed Khi Unchanged/Meta-Only
- **Criterion ID:** `performance-cost-mode5-64k-t0-bypass-and-zero-reembed`
- **Status:** **PASS** ✅
- **Threshold:** `defaultAgenticTokenBudget == 64_000` (`common.DefaultAgenticTokenBudget`) khi `RAGFLOW_AGENTIC_TOKEN_BUDGET` unset, ngắt vòng ReAct bằng `ErrTokenBudget` khi vượt ngưỡng; `t0Eligible` trả `false` khi `HasRuntimeAuth(ctx)` (`0` cache hit/write cho phiên có token cá nhân); `UPSERT_API` trả `unchanged` hoặc meta-only phải đạt `0` MinIO put & `0` re-embed.
- **Actual:** `M5-01`/`M5-02` & `TestPack1B_S4_*` xác nhận mặc định `64_000`, override hoạt động, `agentic_rag.Run` dừng đúng ngưỡng và tổng hợp câu trả lời sạch; `TestT0Eligible_MCP07_BypassWhenRuntimeAuthPresent` & `TestPack1B_S1_S5_*` xác nhận `t0Eligible == false` khi có `WithRuntimeAuth`; `Live-6` Step 2 xác nhận `embed_delta=0` khi đảo thứ tự key `meta_fields`, và `UP-02` xác nhận meta-only `0` MinIO put / `0` re-parse.
- **Evidence:** `internal/service/agentic_budget_test.go`, `internal/service/chat_pipeline_t0_auth_test.go`, `internal/ext/sync/service_test.go:370,456`, `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-6`.

### 3.2 Hiệu Năng Build/Test CGO BuildKit, FE Production Build & Độ Trễ Phản Hồi Sống
- **Criterion ID:** `performance-buildkit-cgo-fe-build-and-live-latency`
- **Status:** **PASS** ✅
- **Threshold:** Full Go CGO suite (`./build.sh --test ./internal/...`), `tools/local-ai-hub` `go test`, Docker build và Frontend `npm run build` hoàn tất sạch (`EXIT=0`); server khởi động nhanh và fallback MCP không treo quá ngưỡng `10s`.
- **Actual:** `161/161` unique Go CGO packages PASS (`ext/scope 0.009s`, `ext/mcp 0.029s`, `ext/sync 0.424s`, `ext/gateway 1.542s`); `local-ai-hub` `go test` `0.103s`; `vite build` thành công (`1m 38s`, `EXIT=0`); `ragflow-server` sẵn sàng sau `2s`; `Live-2A` MCP `503` fallback hoàn tất trong `0.06s`, `Live-2B` `timeout12s` cắt chuẩn tại `10.04s`; bộ E2E `GATE-01..09` (`11` test) chạy trong `44.4s`.
- **Evidence:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §3.1–3.4, §4.2.3, §4.3 `Live-2`, §5.

---

## 4. Maintainability Assessment

**Domain Status:** **CONCERNS** ⚠️ (`2/3` PASS, `1/3` CONCERNS, `0` FAIL · Risk Level: `MEDIUM` · Non-Blocking cho M2)

### 4.1 Tuân Thủ `RFX-1`, `RFX-02 = 0`, Spine Hooks `<= 15` Dòng & Đóng `AI-RETRO-02`
- **Criterion ID:** `maintainability-rfx1-thin-seam-rfx02-and-ai-retro-02`
- **Status:** **PASS** ✅
- **Threshold:** `RFX-02 custom slot violations : 0`; `0` tệp custom trong `internal/migration/v000*.go`; mọi tệp xương sống upstream sửa `<= 15` dòng thêm mới; `0` mã Python mới; `100%` tệp mới mang header Apache-2.0; `AI-RETRO-02` khóa thứ tự alias `'@/ee' < '@/ext' < '@'` trên đủ 5/5 toolchain (gồm `web/vite.config.ts`).
- **Actual:** `audit_upstream_delta.ps1 -SkipFetch` báo `RFX-02 custom slot violations : 0` và giảm Invasive Ratio từ `78.2%` (`PACK-1A`) xuống `74.9%`; 100% tệp xương sống upstream chỉ thêm `<= 14` dòng (`agent.go` `+14/-76`, `bot.go` `+14/-3`, `use-send-shared-message.ts` `+14/-6`, `cors.go` `+12/-6`, `embed-dialog/index.tsx` `+10/-64`, `use-send-message.ts` `+9/-0`, `widget_auth.go` `+7/-57`, `use-send-agent-message.ts` `+7/-1`, `agentic_pipeline.go` `+6/-2`, `mcp_call.go` `+6/-4`, `router.go` `+4/-3`, `chat.go` `+4/-1`, `chat_pipeline.go` `+4/-0`, `mcp.go` `+3/-20`, `environments.go` `+2/-5`); `ext-seam-boundary.test.ts:43` PASS đủ 5/5 toolchain (`AI-RETRO-02`).
- **Evidence:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §1.1, §2, §3.4.4; `web/src/ext/__tests__/ext-seam-boundary.test.ts:43`.

### 4.2 Chất Lượng Kiểm Thử, Format & Lint Trong Phạm Vi `PACK-1B`
- **Criterion ID:** `maintainability-scoped-test-and-lint-quality`
- **Status:** **PASS** ✅
- **Threshold:** `100%` Go CGO unit suite + `tools/local-ai-hub` + mở rộng Tầng 1 (`#47`) PASS (`0` skipped, `0` flaky); `100%` tệp `PACK-1B` trong `web/` đạt `0` lỗi `oxfmt`, `0` lỗi `oxlint` (`0/0` trên `src/ext/`), `0` lỗi `tsc --noEmit`, Jest mục tiêu PASS 100% và `npm run build` `EXIT=0`.
- **Actual:** `161/161` Go packages PASS + `3` tệp test hành vi xuyên-story Tầng 1 PASS (`0` skipped); `13/13` tệp `web/` `PACK-1B` PASS `oxfmt`, `oxlint` (`src/ext/` `0` errors / `0` warnings; 13 tệp `0` errors / `16` warnings tiền nhiệm trên hook upstream), `0` lỗi `tsc`, Jest `6/6` suites (`25/25` tests) ở S7 + `5/5` suites (`23/23` tests gồm `pack1b-contract-parity.test.ts`) ở Tầng 1, `npm run build` `EXIT=0`.
- **Evidence:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §3.1, §3.2, §3.4, §6; `automation-summary-epic-pack-1b-security-resilience-upsert.md` §2–3.

### 4.3 Tách Bạch Baseline Tiền Nhiệm `web/` (Pre-existing Debt Ngoài Phạm Vi `PACK-1B`)
- **Criterion ID:** `maintainability-web-preexisting-baseline-debt`
- **Status:** **CONCERNS** ⚠️ *(Pre-existing Baseline Debt ngoài phạm vi PACK-1B · Non-Blocking)*
- **Threshold:** Lệnh toàn repo `npm run type-check` và `npm run test` trên `web/` xanh toàn phần để không cần bộ lọc diff-scoped.
- **Actual:** `PACK-1B` đóng góp **`0` lỗi mới**, tuy nhiên baseline tiền nhiệm ngoài phạm vi trên `web/` vẫn còn nguyên trạng từ `PACK-1A`: `68` lỗi `tsc --noEmit`, `23/312` Jest suites FAIL và `498` cảnh báo `oxlint` toàn repo (cùng `2` dòng log lỗi tài khoản `wecom` tiền nhiệm `338289ecc69a4ea7b52e92cfd5ac2058` thiếu `secret` trên DB local).
- **Evidence:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.2.3, §6.
- **Recommendation:** Giữ nguyên phạm vi tách bạch không chặn Mốc `M2`; tiếp tục theo dõi ticket dọn nợ baseline `web/` riêng biệt trước khi bật CI toàn repo ở Mốc `M3`.

---

## Findings Summary & Gate YAML Snippet

| Miền NFR (`audited_domains`) | Tổng tiêu chí | PASS | CONCERNS | FAIL | Risk Level | Domain Status |
| --- | ---: | ---: | ---: | ---: | --- | --- |
| Security | 4 | 4 | 0 | 0 | LOW | **PASS** ✅ |
| Reliability / Resilience | 4 | 4 | 0 | 0 | LOW | **PASS** ✅ |
| Performance / Cost | 2 | 2 | 0 | 0 | LOW | **PASS** ✅ |
| Maintainability | 3 | 2 | 1 | 0 | MEDIUM | **CONCERNS** ⚠️ |
| **Tổng cộng** | **13** | **12** | **1** | **0** | **MEDIUM** | **CONCERNS** ⚠️ |

```yaml
nfr_assessment:
  date: '2026-12-30'
  story_id: 'epic-pack-1b-security-resilience-upsert'
  feature_name: 'PACK-1B Security, Resilience & UPSERT_API'
  commit_sha: 'e640fd6cfbd085440ffcf4aaaeb7fa8278a06901'
  audited_domains:
    security: 'PASS'
    reliability: 'PASS'
    performance: 'PASS'
    maintainability: 'CONCERNS'
  overall_status: 'CONCERNS'
  overall_risk: 'MEDIUM'
  critical_issues: 0
  high_priority_issues: 0
  medium_priority_issues: 1
  concerns: 1
  blockers: false
  evidence_gaps: 0
  recommendations:
    - 'Tiếp tục theo dõi ticket dọn nợ baseline web/ tiền nhiệm ngoài phạm vi PACK-1B (68 lỗi tsc, 23/312 Jest suites FAIL) trước Mốc M3.'
    - 'Dọn hoặc vô hiệu hóa tài khoản wecom 338289ecc69a4ea7b52e92cfd5ac2058 thiếu secret trên DB local để log startup đạt 0 error.'
```

---

## Sign-Off

- **Overall NFR Status:** **CONCERNS** ⚠️ *(0 blockers · 3/4 miền PASS · Maintainability CONCERNS chỉ do baseline tiền nhiệm `web/` ngoài phạm vi `PACK-1B`)*
- **Next Action:** Đồng bộ kết quả Trace/NFR PASS sang `@retro-auditor-pack1b` và `@coordinator` để khép cổng Mốc `M2` cho `epic-pack-1b-security-resilience-upsert`.
