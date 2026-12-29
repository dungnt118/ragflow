---
epic: epic-pack-1b-security-resilience-upsert
date: 2026-12-30
verdict: accepted-with-open-items
criteria: declared
headless: true
---

# Báo Cáo Retrospective — `epic-pack-1b-security-resilience-upsert` (`PACK-1B` · Giai đoạn 1 · Mốc `M2`)

## Epic summary

- **Epic:** [epic-pack-1b-security-resilience-upsert.md](epic-pack-1b-security-resilience-upsert.md) — **PACK-1B (Giai đoạn 1 · Mốc M2): Vá Scope Lock, MCP Graceful Fallback, UPSERT_API, Rate Limit 429, Wildcard `*.qltn.vn` & Trần Mode 5 64K**
- **Nhánh & phạm vi kiểm toán:** `feat/connect-to-atlas`, dải commit đóng băng `92efb62517a9f76cc95c1518efb8850903140433..e640fd6cfbd085440ffcf4aaaeb7fa8278a06901` (kèm đồng bộ 4 artifact TEA Tầng 2 tại `4ff052e2814b77982257b102ad5b665936308d98`)
- **Chế độ thực thi:** `bmad-retrospective -H epic-pack-1b-security-resilience-upsert` (headless; bỏ qua Phase 3 Team Discussion theo đặc tả)
- **Trạng thái hoàn tất ticket (`tickets.py status epic-pack-1b-security-resilience-upsert`):**
  - Tổng số ticket: **`7/7` đã `done`** (`state: done`, `status: done`)
  - `pending_tickets`: **rỗng (`[]`)** — không có ticket chưa hoàn thành
  - Ticket đang dừng ở trạng thái `built` (chưa chốt `done`): **không có (`0`)**

### Bảng tiến độ ticket & dải commit theo kế hoạch (`git_evidence.py`)

Toàn bộ `baseline_revision` của 7 kế hoạch đều là tổ tiên hợp lệ của `e640fd6cf`. Do Wave 1 (`S1`, `S2`, `S3`) chia sẻ baseline `92efb6251` và Wave 2 (`S5`, `S6`) chia sẻ baseline `2f8c1a3f4` trên các worktree cô lập (`autopilot/s1..s7`), dải diff của từng ticket được phục hồi theo quy tắc `Shared baseline` trên first-parent spine kết hợp tổng hợp toàn Epic (`merges_measured = merge_count = 8`, `binary_revisions = 0`, `merge_only_paths = []`):

| Ticket | Story / Handle | Trạng thái | Baseline kế hoạch | Dải phục hồi (`git_evidence.py`) | Commit triển khai / Merge / Mark-done | Tệp & biến động non-merge (`added`/`deleted`) |
| --- | --- | --- | --- | --- | --- | --- |
| `1` (`S1`) | [Vá `withAgentEnforcedDocScope` (`internal/ext/scope` + hook `agent.go`)](tickets/story-pack1b-agent-enforced-doc-scope-lock.md) · [Plan](tickets/story-pack1b-agent-enforced-doc-scope-lock-plan.md) | `done` | `92efb6251` | `45594b8c3..9c8936d31` | `84c7cbcea` / `9c8936d31` / `2f8c1a3f4` | 5 tệp: `+1,849/-76` (`agent_scope.go` `+586`, `agent.go` `+12/-76`, tests `+1,087`, plan `+164`) |
| `2` (`S2`) | [Mở cổng `UPSERT_API` PUT/DELETE idempotent (`internal/ext/sync` & `custom_routes.go`)](tickets/story-pack1b-external-document-upsert-api.md) · [Plan](tickets/story-pack1b-external-document-upsert-api-plan.md) | `done` | `92efb6251` | `92efb6251..45594b8c3` | `25638d0f6` / `45594b8c3` / `2f8c1a3f4` | 10 tệp: `+3,687/-17` (`internal/ext/sync/*` `+2,946`, `external_upsert_custom.go` `+461`, `custom_routes.go` `+4`, tests `+99/-17`, plan `+177`) |
| `3` (`S3`) | [Gateway Backend: Rate Limit `429` & Wildcard `*.qltn.vn`](tickets/story-pack1b-gateway-ratelimit-and-wildcard-origin.md) · [Plan](tickets/story-pack1b-gateway-ratelimit-and-wildcard-origin-plan.md) | `done` | `92efb6251` | `9c8936d31..38efa7b6f` | `7001cbffb`, `f3b47b372` / `38efa7b6f` / `2f8c1a3f4` | 14 tệp: `+2,274/-76` (`internal/ext/gateway/*` `+1,294`, `bot_custom.go` `+106`, spine hooks `<= 14`, plan `+165`) |
| `4` (`S4`) | [Hạ trần Mode 5 về `64_000` & mock lỗi `CONTRACT-01` `local-ai-hub`](tickets/story-pack1b-mode5-budget-and-local-ai-hub-faults.md) · [Plan](tickets/story-pack1b-mode5-budget-and-local-ai-hub-faults-plan.md) | `done` | `245a967cd` | `245a967cd..e3866c873` | `8565ac514` / `e3866c873` / `9940f511f` | 6 tệp: `+1,185/-56` (`agentic_pipeline.go` `+6/-2`, `environments.go` `+2/-5`, `local-ai-hub/main.go` `+260/-49`, tests `+772`, plan `+145`) |
| `5` (`S5`) | [MCP Graceful Fallback, `401` SSE, bypass T0 Cache & cổng local `http://`](tickets/story-pack1b-mcp-graceful-fallback-and-401-sse.md) · [Plan](tickets/story-pack1b-mcp-graceful-fallback-and-401-sse-plan.md) | `done` | `2f8c1a3f4` | `2f8c1a3f4..2a8590687` & `c1e401ec9..c3f3cffe7` | `77313e556` / `2a8590687`, `cbb466551` / `c3f3cffe7` / `245a967cd` | 14 tệp: `+1,904/-58` (`internal/ext/mcp/*` `+626`, `auth_policy.go` `+180/-4`, `mcp_client.go` `+19/-8`, `mcp_call.go` `+6/-4`, `mcp.go` `+3/-20`, `chat_pipeline.go` `+4`, `agent.go` `+2`, tests `+878`, plan `+186`) |
| `6` (`S6`) | [Frontend Auth Bridge reactive, Wildcard Origin `500` & `AI-RETRO-02`](tickets/story-pack1b-frontend-auth-bridge-and-wildcard-origin.md) · [Plan](tickets/story-pack1b-frontend-auth-bridge-and-wildcard-origin-plan.md) | `done` | `2f8c1a3f4` | `2a8590687..c1e401ec9` | `e451ec259` / `c1e401ec9` / `245a967cd` | 14 tệp: `+2,604/-170` (`web/src/ext/{origin-matcher,mcp-auth-bridge}.ts` `+1,278`, `use-dynamic-mcp-auth-bridge.ts` `+216/-96`, spine hooks `<= 14`, tests `+899`, plan `+168`) |
| `7` (`S7`) + TEA Tầng 1 | [Live Gate M2 Docker `:3060`/`:18000`, `GATE-01..09` & Return Evidence Bundle](tickets/story-pack1b-live-docker-m2-and-return-evidence.md) · [Plan](tickets/story-pack1b-live-docker-m2-and-return-evidence-plan.md) | `done` | `9940f511f` | `9940f511f..e640fd6cf` | `4a7f35ffa` / `7ba9166b6` / `b71b0c11b` / `e640fd6cf` (TEA) | 6 tệp: `+2,195/-1` (`RETURN_EVIDENCE_BUNDLE_PACK1B.md` `+1,365`, 3 test hành vi xuyên-story TEA `+603`, automation summary `+77`, plan `+149`) |
| **Toàn Epic** | `1..7` (`92efb6251..e640fd6cf`) | **7/7 `done`** | `92efb6251` | `92efb6251..e640fd6cf` | `22` commits (`merge_count: 8`, `merges_measured: 8`) | **71 tệp**, `+15,709/-460` non-merge (`net +15,249`; diff gộp `15,693/-444`), `binary_revisions: 0`, `0` conflict-resolution churn riêng trong `merge_files` |

### Tóm tắt truy vết (`tickets.py trace epic-pack-1b-security-resilience-upsert`)

- **Trạng thái tổng:** `clean: true`, `refined: true`
- **Requirements (`REQ-01..REQ-14`):** `14/14` được phủ đầy đủ (`uncovered_ids: []`, `dangling_covers: []`, `covers_drift: []`)
- **Invariants (`INV-1..INV-6`):** `6/6` được gán và ràng buộc đúng (`dangling_invariants: []`)
- **OKRs (`OKR-1..OKR-3`):** `3/3` có ánh xạ đầy đủ (`unmapped_okrs: []`):
  - `OKR-1`: `REQ-01`, `REQ-02`, `REQ-05`, `REQ-06`, `REQ-09`, `REQ-10`, `REQ-11`, `REQ-12` (stories `1, 3, 5, 6` + kiểm chứng tổng hợp ở `7`).
  - `OKR-2`: `REQ-03`, `REQ-04`, `REQ-07`, `REQ-08` (stories `2, 4` + kiểm chứng tổng hợp ở `7`).
  - `OKR-3`: `REQ-13`, `REQ-14` (story `7`, đóng góp `RFX-1` từ `1..7`).
- **Plan links (`plan_coverage`):** `7/7` ticket có kế hoạch đầy đủ (`missing_ids: []`, `missing_context: []`).

### Kiểm kê bằng chứng (Evidence Inventory & Narrowed Scope)

- **Bằng chứng đã đọc đầy đủ:**
  - Tệp Epic [epic-pack-1b-security-resilience-upsert.md](epic-pack-1b-security-resilience-upsert.md), [tickets/tickets.toml](tickets/tickets.toml), đủ 7 tệp Story và 7 tệp Plan `*-plan.md`.
  - Tài liệu đồng hành & hợp đồng: [SPEC.md](../program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md), [CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md](../program-phase1-ecosystem-foundation/contracts/CONTRACT-01-qltn-ragflow-oauth-jwt-mcp.md), [CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md](../program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md), và retrospective tiền nhiệm [epic-pack-1a-rfx1-foundation-retrospective.md](../epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation-retrospective.md).
  - Các ADR hiện hữu: [adr-custom-extension-seam-architecture.md](../../docs/decisions/adr-custom-extension-seam-architecture.md), [adr-custom-schema-migration-isolation.md](../../docs/decisions/adr-custom-schema-migration-isolation.md).
  - Hồ sơ chạy & cổng chất lượng 3 tầng: [RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md) (`1,365` dòng), [automation-summary-epic-pack-1b-security-resilience-upsert.md](../test-artifacts/automate/automation-summary-epic-pack-1b-security-resilience-upsert.md) (`#47`, commit `e640fd6cf`), [traceability-matrix-epic-pack-1b-security-resilience-upsert.md](../test-artifacts/trace/traceability-matrix-epic-pack-1b-security-resilience-upsert.md), [e2e-trace-summary-epic-pack-1b-security-resilience-upsert.json](../test-artifacts/trace/e2e-trace-summary-epic-pack-1b-security-resilience-upsert.json), [gate-decision-epic-pack-1b-security-resilience-upsert.json](../test-artifacts/trace/gate-decision-epic-pack-1b-security-resilience-upsert.json), và [nfr-assessment-epic-pack-1b-security-resilience-upsert.md](../test-artifacts/nfr/nfr-assessment-epic-pack-1b-security-resilience-upsert.md) (`#50`, commit `4ff052e28`).
  - Toàn bộ diff hợp nhất `.bmad-loop/cache/epic-retro-pack1b.diff` (`92efb6251..e640fd6cf`) và mã nguồn trực tiếp của toàn bộ gói mới/tệp xương sống Go & TypeScript.
- **Bằng chứng thiếu / phạm vi thu hẹp (Narrowed Scope — ghi nhận minh bạch):**
  - **Session logs:** Có đầy đủ nhật ký bảng tin swarm và mục `Review Triage Log` / `Auto Run Result` trong cả 7 plan (ghi rõ các lỗi phát hiện tại vòng review độc lập như `f3b47b372`, `cbb466551`, hay hiệu đính bảng tóm tắt S7), nhưng **không có raw LLM transcript** từng phiên worker riêng lẻ; bài học quy trình chỉ dẫn xuất từ bảng tin và các tệp plan.
  - **Subagent delegation (`bmad-review`):** Worker swarm bị cấm gọi `swarm{action:"add"}` và không được cấp `invoke_subagent`. Toàn bộ 3 ống kính mã nguồn (`adversarial`, `edge-case-hunter`, `verification-gap`) đã được nạp nguyên văn từ `.agents/skills/bmad-review/references/lens-*.md` và thực thi tuần tự in-process ở độ sâu `inherit` (`Gemini Neon (High)`) trên toàn bộ diff `.bmad-loop/cache/epic-retro-pack1b.diff`.

---

## Findings

Mọi phát hiện dưới đây đều được đối chiếu trực tiếp trên mã nguồn, commit hoặc log sống tại mốc `e640fd6cf` (và đồng bộ TEA tại `4ff052e28`). **0 phát hiện chặn (`blocking` / P0 / High) tồn tại trong phạm vi `PACK-1B`.**

### 1. Aggregate Views (Phân tích tổng thể toàn Epic)

#### 1.1 Architecture Delta (Biến động kiến trúc & đồ thị phụ thuộc)
- **Đánh giá chung — Sạch (`0` chu trình phụ thuộc, `0` vi phạm phân tầng `RFX-1`):**
  - 4 gói Go mới dưới `internal/ext/` tuân thủ chặt cấu trúc DAG một chiều:
    - [internal/ext/gateway/origin.go](../../internal/ext/gateway/origin.go) (`350` dòng) là leaf thuần stdlib (`0` internal import); [ratelimit.go](../../internal/ext/gateway/ratelimit.go) (`338` dòng) chỉ import `internal/common` và `internal/engine/kvrocks`; được gọi xuống từ `internal/entity` và `internal/router`.
    - [internal/ext/scope/agent_scope.go](../../internal/ext/scope/agent_scope.go) (`586` dòng) chỉ import `internal/common`, được gọi từ `internal/service/agent.go`.
    - [internal/ext/mcp/signal.go](../../internal/ext/mcp/signal.go) (`96` dòng) & [fallback.go](../../internal/ext/mcp/fallback.go) (`244` dòng) chỉ import `internal/common` và `internal/mcp/client`, được gọi từ `internal/agent/tool/mcp.go` và `internal/service/agent.go`.
    - [internal/ext/sync/](../../internal/ext/sync/service.go) (`models.go` `419`L, `service.go` `569`L, `handler.go` `147`L) và [external_upsert_custom.go](../../internal/service/document/external_upsert_custom.go) (`461`L) chỉ được nối duy nhất từ [internal/router/custom_routes.go](../../internal/router/custom_routes.go#L57-L64) (`+4/-0`), không tạo phụ thuộc ngược từ `internal/service` hay `internal/entity`.
  - Frontend: [web/src/ext/origin-matcher.ts](../../web/src/ext/origin-matcher.ts) (`769` dòng, `0` import) và [web/src/ext/mcp-auth-bridge.ts](../../web/src/ext/mcp-auth-bridge.ts) (`509` dòng, chỉ import `react`) được re-export qua [web/src/ext/index.ts](../../web/src/ext/index.ts) và tiêu thụ từ `use-dynamic-mcp-auth-bridge.ts`, `use-send-shared-message.ts`, `embed-dialog/index.tsx` — `0` import ngược vào lõi.
  - Toàn bộ 15 tệp xương sống upstream đều thêm `<= 14` dòng hook (`<= 15`), nhiều tệp giảm ròng kích thước (`agent.go` `+14/-76`, `embed-dialog/index.tsx` `+10/-64`, `widget_auth.go` `+7/-57`, `mcp.go` `+3/-20`). `Invasive Ratio` toàn fork tiếp tục giảm **`78.2% → 74.9%`** ([RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L121)), `RFX-02 = 0`, và `0` dòng sửa `floating-chat-widget.tsx`.

#### 1.2 God-Class / Size Growth
- **Đánh giá chung — Sạch (`0` god-class mới hay phình to trên mã lõi):**
  - Đo thực tế từ `git_evidence.py` (`71` tệp, `+15,709/-460` non-merge, `merges_measured = 8/8`, `binary_revisions = 0`, `merge_only_paths = []`):
    - Các tệp xương sống lớn của upstream không phình to: `internal/service/chat_pipeline.go` (`5,970 → 5,974`, `+4`), `internal/service/chat.go` (`1,554 → 1,557`, `+3`), `internal/service/agent.go` (`-62` ròng), `web/src/components/embed-dialog/index.tsx` (`953 → 899`, `-54` ròng).
    - Các tệp sản phẩm mới có dung lượng lớn nhất (`origin-matcher.ts` `769`L, `agent_scope.go` `586`L, `sync/service.go` `569`L, `mcp-auth-bridge.ts` `509`L, `external_upsert_custom.go` `461`L) đều là module cô lập đơn nhiệm.
    - Riêng [tools/local-ai-hub/main.go](../../tools/local-ai-hub/main.go) tăng từ `971 → 1,182` dòng (`+211` ròng) để gánh toàn bộ mock fault `CONTRACT-01` cùng các endpoint giả lập khác. **Disposition:** `accept as-is` cho M2 (`defer` tách `mcp_faults.go` nếu M3 mở rộng thêm mock OAuth/JWKS).

#### 1.3 Duplication Map
- **`AGG-01` — Song song hóa parser/validator wildcard origin giữa Go và TypeScript**
  - **Nguồn:** [internal/ext/gateway/origin.go](../../internal/ext/gateway/origin.go#L39-L350) (`7001cbffb`) và [web/src/ext/origin-matcher.ts](../../web/src/ext/origin-matcher.ts#L45-L537) (`e451ec259`).
  - **Chi tiết:** Logic kiểm tra DNS label, IPv4/IPv6, port, wildcard single-label được hiện thực độc lập ở 2 ngôn ngữ (tất yếu cho kiến trúc Go BE + React FE) và đã được khóa chéo bởi `origin_test.go`, `origin-matcher.test.ts` và `pack1b-contract-parity.test.ts`.
  - **Disposition (instance):** `accept as-is`.
  - **Upstream prevention:** Nếu quy tắc origin thay đổi ở M3+, cập nhật đồng thời bảng test vector ở cả hai phía (hoặc xuất JSON vector dùng chung).

- **`AGG-02` — Lặp vòng lặp trích `exactTargets` giữa `resolveSafeReadyTargets` và `resolveSafeParentOrigin`**
  - **Nguồn:** [web/src/ext/origin-matcher.ts](../../web/src/ext/origin-matcher.ts#L665-L689) và [L738-L762](../../web/src/ext/origin-matcher.ts#L738-L762) (`e451ec259`).
  - **Chi tiết:** Hai hàm lặp gần như nguyên văn 25 dòng trích xuất `exactTargets` và cờ `hasWildcardPattern` từ `allowedOrigins`.
  - **Disposition (instance):** `accept as-is` (`defer` rút gọn helper nội bộ `collectExactTargets` khi chạm `origin-matcher.ts`).
  - **Upstream prevention:** Không cần thay đổi quy trình.

- **`AGG-03` — Lặp helper `hasControlChars` / `containsControlChar` giữa `ext/gateway` và `ext/sync`**
  - **Nguồn:** [internal/ext/gateway/origin.go](../../internal/ext/gateway/origin.go#L304-L311) và [internal/ext/sync/models.go](../../internal/ext/sync/models.go#L390-L397).
  - **Disposition (instance):** `accept as-is` (giữ `internal/ext/gateway` thuần leaf stdlib không phụ thuộc chéo).
  - **Upstream prevention:** Không cần thay đổi.

#### 1.4 Pattern Divergence
- **`AGG-04` — Khác biệt nhẹ định dạng trường `retry_after` rỗng giữa nhánh HTTP `429` và `5xx` trong `HandleCallError`**
  - **Nguồn:** [internal/ext/mcp/fallback.go](../../internal/ext/mcp/fallback.go#L117-L126) so với [L127-L142](../../internal/ext/mcp/fallback.go#L127-L142) (`77313e556`).
  - **Chi tiết:** Khi upstream trả `429` không kèm header `Retry-After`, thông điệp luôn in `retry_after=""`, trong khi nhánh `>= 500` bỏ qua trường `retry_after` nếu rỗng.
  - **Disposition (instance):** `accept as-is` (chỉ ảnh hưởng thẩm mỹ chuỗi log/tool-text, không ảnh hưởng parser hay hợp đồng).
  - **Upstream prevention:** Không cần thay đổi.

- **`AGG-05` — Khác biệt xử lý fallback draft khi `release=true` thiếu bản publish giữa `AgentbotCompletion` và `BotWidgetAuthConfig`**
  - **Nguồn:** [internal/handler/bot.go](../../internal/handler/bot.go#L218-L228) so với [internal/service/bot_custom.go](../../internal/service/bot_custom.go#L51-L71) (`7001cbffb`).
  - **Chi tiết:** `BotWidgetAuthConfig` (dùng cho `GetAgentbotLogs`, `AgentbotFeedback`) fallback về draft canvas khi bản `release=true` không tồn tại để chống bypass origin check; còn `AgentbotCompletion` gọi thẳng `AgentbotInputsForRelease(ctx, agentID, rel)` và bỏ qua kiểm tra origin khi `errors.Is(perr, permission.ErrResourceNotFound)`. Hiện tại hoàn toàn an toàn vì `BotService.AgentbotCompletion` ([internal/service/bot.go](../../internal/service/bot.go#L335-L344)) gọi `runReleasedAgent` vốn từ chối khi thiếu release.
  - **Disposition (instance):** `accept as-is` (lưu ý nếu sau này `runReleasedAgent` thêm fallback draft thì bắt buộc chuyển `AgentbotCompletion` sang `BotWidgetAuthConfig`).
  - **Upstream prevention:** Khi tách helper kiểm tra cấu hình widget dùng chung (`bot_custom.go`), đồng nhất dần điểm gọi cũ trong cùng handler nếu không vượt ngân sách dòng spine.

- **`AGG-06` — Lệch nhẹ chấp nhận dấu `/` cuối cho dữ liệu allowlist legacy giữa FE/CORS và Go `MatchOriginList`**
  - **Nguồn:** [web/src/ext/origin-matcher.ts](../../web/src/ext/origin-matcher.ts#L562-L564) và [internal/router/cors.go](../../internal/router/cors.go#L57) so với [internal/ext/gateway/origin.go](../../internal/ext/gateway/origin.go#L204-L208).
  - **Chi tiết:** FE `isAllowedParentOrigin` và Go `resolveCORSPolicy` cùng lược dấu `/` cuối trên entry exact không chứa `*` (giữ tương thích ngược với cấu hình DB cũ như `https://erp.local/`), trong khi `matchPatternAgainstParts` của `internal/ext/gateway/origin.go` gọi thẳng `NormalizeOriginPattern` (từ chối mọi path kể cả `/`). Mọi cấu hình mới lưu qua `ValidateWidgetAuthConfig` đều không còn dấu `/`, chỉ ảnh hưởng bản ghi DB tạo trước `PACK-1B` nếu tồn tại.
  - **Disposition (instance):** `defer` (theo dõi hoặc chuẩn hóa đồng nhất khi có yêu cầu tương thích bản ghi DB cũ).
  - **Upstream prevention:** Khóa rõ trong đặc tả liệu quy tắc backward-compat với bản ghi legacy có áp dụng đồng đều cho BE `MatchOriginList` và FE `isAllowedParentOrigin` hay không.

#### 1.5 Spec-to-Implementation Reconciliation
- **`AGG-07` — Thuật ngữ đường dẫn OpenAI completion giữa tài liệu (`chats_openai`) và route thực tế trên mã nguồn (`/api/v1/openai/:chat_id/chat/completions`)**
  - **Nguồn:** [internal/router/router.go](../../internal/router/router.go#L206), [L210](../../internal/router/router.go#L210), [L330](../../internal/router/router.go#L330) (`7001cbffb`) đối chiếu `git grep -n completions internal/router/`.
  - **Chi tiết:** Toàn bộ 3 tuyến completion công cộng thực tế trong `router.go` (`POST /api/v1/chatbots/:dialog_id/completions`, `POST /api/v1/agentbots/:agent_id/completions`, `POST /api/v1/openai/:chat_id/chat/completions`) đều đã gắn `PublicCompletionRateLimitMiddleware`; không có route `/chats_openai/` riêng trên Go router.
  - **Disposition (instance):** `accept as-is`.
  - **Upstream prevention:** Khi dẫn chiếu route trong tài liệu M3, đối chiếu trực tiếp `internal/router/router.go`.

- **`AGG-08` — Khoản nợ baseline tiền nhiệm của `web/` và log lỗi `wecom` cục bộ ngoài phạm vi `PACK-1B`**
  - **Nguồn:** [epic-pack-1b-security-resilience-upsert.md](epic-pack-1b-security-resilience-upsert.md#L99), [RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L1230-L1231), [L1353-L1362](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L1353-L1362), [nfr-assessment-epic-pack-1b-security-resilience-upsert.md](../test-artifacts/nfr/nfr-assessment-epic-pack-1b-security-resilience-upsert.md#L164-L171).
  - **Chi tiết:** Toàn bộ `13` tệp `web/` thuộc `PACK-1B` + `1` tệp TEA Tầng 1 đạt `0` lỗi `oxfmt`/`oxlint`/`tsc` và `npm run build` `EXIT=0`, nhưng repo tiền nhiệm vẫn giữ nguyên `68` lỗi `tsc --noEmit`, `23/312` Jest suites FAIL và `498` cảnh báo `oxlint` (khiến NFR Maintainability tiếp tục ở mức `CONCERNS`), đồng thời tài khoản `wecom` tiền nhiệm `338289ecc69a4ea7b52e92cfd5ac2058` thiếu `secret` trên DB local vẫn phát log `error` định kỳ.
  - **Disposition (instance):** `defer` (Open Item ngoài phạm vi `PACK-1B`, tiếp tục theo dõi trước Mốc `M3`).
  - **Upstream prevention:** Đã được ngăn ngừa tốt ở bước lập kế hoạch `PACK-1B` bằng việc khai báo rõ cổng diff-scoped + Non-goal ngay trong `epic.md:99`.

- **`AGG-09` — Chênh lệch số lượng tệp hiển thị giữa `RETURN_EVIDENCE_BUNDLE_PACK1B.md` (tại S7 `9940f511f`) và HEAD đóng băng sau TEA Tầng 1 (`e640fd6cf`)**
  - **Nguồn:** [RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L6), [L176-L241](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L176-L241) vs `git diff --name-status 9940f511f..e640fd6cf`.
  - **Chi tiết:** Bảng numstat trong Evidence Bundle ghi nhận `65` tệp của `S1..S6` tại `9940f511f`; `6` tệp tăng thêm tới `e640fd6cf` chỉ gồm `2` tệp S7 (bundle + plan) và `4` tệp TEA Tầng 1 (`3` test hành vi + `automation-summary`), **`0` tệp mã sản phẩm thay đổi** sau khi build & deploy Docker.
  - **Disposition (instance):** `accept as-is`.
  - **Upstream prevention:** Không cần thay đổi.

---

### 2. Diff-Scope `bmad-review` (3 Ống Kính Mã Nguồn trên `.bmad-loop/cache/epic-retro-pack1b.diff`, độ sâu `inherit`, in-process)

*(Ghi chú thu hẹp phạm vi: do worker bị cấm gọi `swarm{action:"add"}` và không có `invoke_subagent`, cả 3 ống kính `verification-gap`, `edge-case-hunter`, và `adversarial` đã được thực thi tuần tự in-process ở độ sâu `inherit` trên toàn bộ diff `92efb6251..e640fd6cf`, ưu tiên soi ranh giới liên ticket S1↔S5, S3↔S6, S5↔S6, S2↔custom_routes.)*

#### 2.1 Verification-Gap Lens (`references/lens-verification-gap.md`)

- **`VG-01` (`regression-gap`) — Chưa có Jest integration test mount trực tiếp `useSendNextSharedMessage` (`use-send-shared-message.ts`) nối từ `useSendMessageBySSE` qua `useSendAgentMessage` tới `useSharedTurnAuthReplay`**
  - **Location:** [web/src/pages/agent/hooks/use-send-shared-message.ts](../../web/src/pages/agent/hooks/use-send-shared-message.ts#L137-L174) và [web/src/pages/agent/chat/use-send-agent-message.ts](../../web/src/pages/agent/chat/use-send-agent-message.ts#L281-L287), [L654](../../web/src/pages/agent/chat/use-send-agent-message.ts#L654) (`e451ec259`).
  - **Consumer:** Share page ([web/src/pages/agent/share/index.tsx](../../web/src/pages/agent/share/index.tsx#L76)) và Floating Chat Widget ([web/src/components/floating-chat-widget.tsx](../../web/src/components/floating-chat-widget.tsx#L443)).
  - **Evidence:** `git grep -n 'useSendNextSharedMessage|onSseEvent' -- web/` xác nhận `0` tệp test gọi `useSendNextSharedMessage` hoặc truyền `onSseEvent` vào `useSendAgentMessage`. Các tệp test hiện có (`mcp-auth-bridge.test.ts`, `use-dynamic-mcp-auth-bridge.test.ts`, `pack1b-contract-parity.test.ts`) kiểm chứng từng thành phần rời rạc (`useSendMessageBySSE`, `createSharedTurnAuthController`, `useDynamicMcpAuthBridge`, `useSharedTurnAuthReplay`) chứ chưa kiểm chứng dây nối `turn.bindRuntime({ enabled: dynamicAuthEnabled, ...auth, ...ret })` và `onPressEnter`/`ok` -> `turn.beginTurn`.
  - **Guard snippet:** Bổ sung `renderHook(() => useSendNextSharedMessage(...))` trong một tệp test mới dưới `web/src/ext/__tests__/` (mock `fetch` SSE phát `mcp_auth_expired` rồi `SET_AUTH`, khẳng định `fetch` lần 2 mang header `X-MCP-Authorization` mới và chỉ replay đúng 1 lần).
  - **Potential consequence:** Nếu refactor trên `useSendAgentMessage` đổi tên hoặc bỏ trả `clearAnswerListImmediately` / bỏ chuyển tiếp `onSseEvent`, hoặc `useSendNextSharedMessage` đánh rơi `turn.beginTurn`, toàn bộ bộ Jest hiện tại vẫn xanh nhưng reactive replay trên widget/share page bị ngắt im lặng.
  - **Disposition (instance):** `defer` (bổ sung đầu M3 khi nối thật với `FRONTEND/cms`; không chặn M2 vì từng mắt xích đã được kiểm chứng đầy đủ và kiểm toán tay xác nhận đúng kiểu TS).
  - **Upstream prevention:** Với chuỗi nối `>= 3` React hooks qua prop-spread (`...auth, ...ret`), cần tối thiểu 1 test mount hook ngoài cùng kiểm chứng toàn dây nối.

- **`VG-02` (`regression-gap`) — `sendFormMessage` trên `useSendNextSharedMessage` không gọi `turn.beginTurn` và chưa có test cho `mcp_auth_expired` trong lượt gửi form `UserInputs`**
  - **Location:** [web/src/pages/agent/hooks/use-send-shared-message.ts](../../web/src/pages/agent/hooks/use-send-shared-message.ts#L151-L174), [L219](../../web/src/pages/agent/hooks/use-send-shared-message.ts#L219) (`e451ec259`).
  - **Consumer:** Luồng nhập form tương tác giữa phiên (`WaitingForUser` / `UserInputs`) trên Agent Share / Widget gọi `sendFormMessage` (được trả ra nguyên trạng qua `...ret` tại dòng `219`).
  - **Evidence:** `use-send-shared-message.ts` chỉ gọi `turn.beginTurn(...)` trong `ok()` (dòng `155`) và `onPressEnter()` (dòng `172`); không bọc `sendFormMessage` và `git grep sendFormMessage web/src/ext/` trả `0` kết quả.
  - **Guard snippet:** Bọc hoặc ghi nhận rõ giới hạn phạm vi: nếu `sendFormMessage` cần hỗ trợ reactive replay khi MCP token hết hạn trong bước form, gọi `turn.beginTurn` / `turn.resetTurn` để không replay nhầm `activePayload` của câu hỏi trước đó.
  - **Potential consequence:** Nếu lượt `sendFormMessage` gặp `mcp_auth_expired` ngay sau một lượt `onPressEnter` trước đó, `activePayload` còn lưu câu hỏi cũ có thể bị replay sai thay vì payload form (hoặc bỏ qua nếu là lượt đầu tiên).
  - **Disposition (instance):** `defer` (ưu tiên thấp; đa số kịch bản QLTN M2–M3 dùng chat/task mode, xử lý gọn khi đụng `use-send-shared-message.ts` ở M3).
  - **Upstream prevention:** Khi gắn turn-lifecycle controller lên hook gửi tin, liệt kê đủ mọi hàm gửi (`sendMessage`, `handlePressEnter`, `sendFormMessage`) trả ra từ hook con.

- **`VG-03` (`regression-gap`) — Chưa có unit test cho `DELETE .../external/:source_key?connector_id=<unlinked_or_deleted>` khi dòng `external_document_sync_map` vẫn tồn tại**
  - **Location:** [internal/ext/sync/service.go](../../internal/ext/sync/service.go#L302-L315) (`25638d0f6`).
  - **Consumer:** Evidence Atlas / caller gọi `DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key?connector_id=...` sau khi connector đã bị gỡ khỏi dataset hoặc xóa.
  - **Evidence:** `internal/ext/sync/service_test.go` và `handler_test.go` chỉ kiểm `DELETE` với `connector_id` đang liên kết hợp lệ hoặc `connector_id` rỗng, chưa kiểm nhánh `connector_id` đã bị gỡ khi sync map row còn tồn tại.
  - **Guard snippet:** Thêm test trường hợp `DELETE` kèm `connector_id` đã unlink trên một bản ghi có sẵn trong `external_document_sync_map` (sau khi thống nhất xem nên ưu tiên `peekMap` hay vẫn fail `400`).
  - **Potential consequence:** Caller truyền lại `connector_id` cũ để thu hồi tài liệu sau khi xóa connector sẽ nhận `400` thay vì xóa sạch theo sync map hiện có (xem thêm `EC-01`).
  - **Disposition (instance):** `defer` (caller có thể gọi `DELETE` bỏ `?connector_id=` và `peekMap` tự tìm `existingMap.DocumentID`).
  - **Upstream prevention:** Rà soát riêng hành vi lifecycle "sau khi xóa/unlink phụ thuộc" cho các endpoint `DELETE` idempotent.

#### 2.2 Edge-Case Hunter Lens (`references/lens-edge-case-hunter.md` — Path Tracing + Deletion Check + Claims Check)

- **`EC-01` (`edge-case`) — `Service.Delete` kiểm tra `resolveIdentity` (yêu cầu `connector_id` tồn tại & đang link) trước khi tra `peekMap`**
  - **Location:** [internal/ext/sync/service.go](../../internal/ext/sync/service.go#L302-L315) (`25638d0f6`)
  - **Trigger condition:** Caller gọi `DELETE .../external/:source_key?connector_id=C1` sau khi connector `C1` đã bị xóa hoặc unlink khỏi dataset, dù hàng trong `external_document_sync_map` vẫn đang trỏ đúng `document_id`.
  - **Guard snippet:** Tra `peekMap` trước; nếu `existingMap != nil && existingMap.DocumentID != ""` (và `connector_id` nếu truyền vào khớp `existingMap.ConnectorID`) thì cho phép khóa & xóa trực tiếp `existingMap.DocumentID` mà không lỗi khi connector cũ đã bị gỡ.
  - **Potential consequence:** Tài liệu cũ không xóa được bằng URL kèm `?connector_id=C1` cho tới khi caller bỏ query param.
  - **Disposition:** `defer` (khép cùng `VG-03` ở đợt bảo trì `PACK-1B`/M3).

- **`EC-02` (`edge-case`) — `UpsertExternalDocument` chưa đặt giới hạn dung lượng thân JSON (`http.MaxBytesReader` / `MaxContentMarkdownBytes`)**
  - **Location:** [internal/ext/sync/handler.go](../../internal/ext/sync/handler.go#L73-L77) và [internal/ext/sync/models.go](../../internal/ext/sync/models.go#L167-L170) (`25638d0f6`)
  - **Trigger condition:** Client có token hợp lệ gửi `PUT` với `content_markdown` hàng chục/trăm MB vượt ngưỡng thực tế của tài liệu Markdown.
  - **Guard snippet:** Bọc `c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxExternalUpsertBodyBytes)` (ví dụ 16–32 MiB) và trả HTTP `413` hoặc `400` khi vượt ngưỡng.
  - **Potential consequence:** Tiêu thụ RAM đột biến khi giải mã JSON + tính đồng thời SHA-256 & XXH3 nếu nginx proxy đặt `client_max_body_size` lớn.
  - **Disposition:** `defer` (không chặn M2 vì endpoint yêu cầu `AuthMiddleware` + quyền `OperationUpdate` trên dataset và chạy sau nginx).

- **`EC-03` (`edge-case`) — `ClassifyAuth401Event` ánh xạ mọi `errorCode` lạ trên HTTP `401` về `mcp_auth_expired` (`TOKEN_EXPIRED`)**
  - **Location:** [internal/ext/mcp/signal.go](../../internal/ext/mcp/signal.go#L86-L96) (`77313e556`)
  - **Trigger condition:** Upstream MCP gửi nhầm một mã lỗi vĩnh viễn thuộc nhóm 403 (`USER_MCP_TENANT_DISABLED`, `ROOT_NOT_ALLOWED_ON_USER_MCP`) kèm HTTP status `401`.
  - **Guard snippet:** Bổ sung danh sách mã non-retryable hoặc kiểm tra nếu `code` thuộc nhóm cấu hình/tenant bị chặn thì không kích hoạt refresh.
  - **Potential consequence:** Widget kích hoạt 1 vòng refresh không cần thiết (bị giới hạn tối đa 1 lần/turn nên không lặp vô hạn).
  - **Disposition:** `accept as-is` (`CONTRACT-01` §3 quy định rõ các mã đó trả HTTP `403`, không phải `401`).

- **`EC-04` (`edge-case`) — `collectRuntimeSecretCandidates` bỏ qua chuỗi bí mật ngắn dưới 8 ký tự**
  - **Location:** [internal/mcp/client/auth_policy.go](../../internal/mcp/client/auth_policy.go#L636-L645) (`77313e556`)
  - **Trigger condition:** Runtime `X-MCP-Authorization` dùng token passthrough không có tiền tố `Bearer`/`Basic` và dài `< 8` ký tự, sau đó upstream phản xạ nguyên văn chuỗi đó trong `isError=true`.
  - **Guard snippet:** Giữ nguyên tối thiểu `>= 8` để tránh thay thế nhầm từ phổ thông trong văn bản trả lời (JWT và PAT `umcp_*` đều dài hàng chục tới hàng trăm ký tự).
  - **Potential consequence:** Chỉ xảy ra với token thử nghiệm cực ngắn không chuẩn.
  - **Disposition:** `accept as-is`.

- **`EC-05` (`edge-case`) — `handleSseAuthCleared` không gọi `onClearAuth` (`hardResetForLogout`) khác với nhánh Parent `CLEAR_AUTH`**
  - **Location:** [web/src/hooks/use-dynamic-mcp-auth-bridge.ts](../../web/src/hooks/use-dynamic-mcp-auth-bridge.ts#L179-L187) so với [L386-L405](../../web/src/hooks/use-dynamic-mcp-auth-bridge.ts#L386-L405) (`e451ec259`)
  - **Trigger condition:** Backend phát `mcp_auth_cleared` (`CREDENTIAL_REVOKED`) giữa phiên chat nhưng ứng dụng cha (`FRONTEND/cms`) không phản hồi bằng `RAGFLOW_WIDGET_CLEAR_AUTH`.
  - **Guard snippet:** Hành vi có chủ ý theo `REQ-11`/`MCP-03` để không xóa trắng câu trả lời KB fallback đang hiển thị; phía `FRONTEND/cms` khi nhận `RAGFLOW_WIDGET_AUTH_CLEARED` sẽ kiểm tra phiên đăng nhập và chủ động gửi `CLEAR_AUTH` nếu logout.
  - **Potential consequence:** Lịch sử chat trên màn hình vẫn hiển thị cho tới khi trang chủ xử lý logout (RAM token đã bị xóa ngay lập tức nên không còn quyền gọi MCP).
  - **Disposition:** `accept as-is`.

- **`EC-06` (`edge-case`) — Lệch tương thích trailing slash `/` trên allowlist legacy giữa Go `MatchOriginList` và FE `isAllowedParentOrigin`**
  - Đã ghi nhận đầy đủ tại `AGG-06` (`disposition: defer`).

- **Deletion check (Step 3):** Đã kiểm tra trọn bộ `460` dòng bị xóa non-merge trong `92efb6251..e640fd6cf` (`agent.go -76`, `use-dynamic-mcp-auth-bridge.ts -96`, `embed-dialog/index.tsx -64`, `widget_auth.go -57`, `tools/local-ai-hub/main.go -49`, `mcp.go -20`, và các test cũ). Toàn bộ hành vi hữu ích đã được chuyển sạch sang `internal/ext/{scope,gateway,mcp}` và `web/src/ext/{origin-matcher,mcp-auth-bridge}` — **`0` deletion regression, `0` orphaned reference.**
- **Claims check (Step 4):** Đã đối chiếu độc lập toàn bộ tuyên bố định lượng trong 7 tệp plan và `RETURN_EVIDENCE_BUNDLE_PACK1B.md` với `git diff --numstat`, mã nguồn và log: `15/15` tệp xương sống `<= 14` dòng thêm mới, `0` dòng sửa các tệp cấm (`floating-chat-widget.tsx`, `ensure.go`, `models.go`, `internal/migration/v000*.go`), `RFX-02 = 0`, `161/161` Go packages PASS, `LEAKS=0`. Không phát hiện claim nào bị phủ định.

#### 2.3 Adversarial Lens (`references/lens-adversarial.md` — kiểm toán toàn diện 10 điểm cải tiến có dẫn chứng)

1. **[web/src/pages/agent/hooks/use-send-shared-message.ts:137-174](../../web/src/pages/agent/hooks/use-send-shared-message.ts#L137-L174):** Thiếu Jest integration test mount trực tiếp `useSendNextSharedMessage` để khóa toàn bộ dây nối SSE `onEvent` -> `useSharedTurnAuthReplay` -> `replayTurn` *(overlap `VG-01`, disposition: `defer`)*.
2. **[web/src/pages/agent/hooks/use-send-shared-message.ts:151-174,219](../../web/src/pages/agent/hooks/use-send-shared-message.ts#L151-L174):** `sendFormMessage` chưa gọi `turn.beginTurn`/`resetTurn`, có nguy cơ replay nhầm `activePayload` cũ nếu `mcp_auth_expired` xảy ra trong lượt gửi form giữa phiên *(overlap `VG-02`, disposition: `defer`)*.
3. **[internal/ext/sync/service.go:302-315](../../internal/ext/sync/service.go#L302-L315):** `Service.Delete` gọi `resolveIdentity` trước `peekMap`, khiến yêu cầu `DELETE ?connector_id=<cũ>` thất bại `400` nếu connector đã bị gỡ trước đó *(overlap `EC-01`/`VG-03`, disposition: `defer`)*.
4. **[internal/ext/sync/handler.go:73-77](../../internal/ext/sync/handler.go#L73-L77):** Thiếu `http.MaxBytesReader` hoặc giới hạn kích thước `content_markdown` ở tầng handler `UPSERT_API` *(overlap `EC-02`, disposition: `defer`)*.
5. **[internal/ext/gateway/origin.go:204-208](../../internal/ext/gateway/origin.go#L204-L208) vs [web/src/ext/origin-matcher.ts:562-564](../../web/src/ext/origin-matcher.ts#L562-L564):** Chênh lệch nhỏ về tương thích trailing slash `/` cho bản ghi `allowed_parent_origins` legacy *(overlap `AGG-06`/`EC-06`, disposition: `defer`)*.
6. **[internal/ext/gateway/ratelimit.go:122](../../internal/ext/gateway/ratelimit.go#L122) & [internal/router/cors.go:80](../../internal/router/cors.go#L80):** Gọi `os.LookupEnv` + parse cấu hình trên mỗi HTTP request (đánh đổi lấy khả năng đổi env linh hoạt trong test); cân nhắc snapshot cache nhẹ nếu tải QPS công cộng tăng cao *(disposition: `accept as-is`)*.
7. **[internal/ext/mcp/fallback.go:123](../../internal/ext/mcp/fallback.go#L123) vs [L134-L136](../../internal/ext/mcp/fallback.go#L134-L136):** Định dạng `retry_after=""` chưa đồng nhất giữa nhánh `429` và `5xx` khi header `Retry-After` rỗng *(overlap `AGG-04`, disposition: `accept as-is`)*.
8. **[web/src/ext/origin-matcher.ts:665-689](../../web/src/ext/origin-matcher.ts#L665-L689) & [L738-L762](../../web/src/ext/origin-matcher.ts#L738-L762):** Lặp 25 dòng trích xuất `exactTargets` giữa hai hàm trong cùng tệp *(overlap `AGG-02`, disposition: `accept as-is`)*.
9. **[tools/local-ai-hub/main.go:1-1182](../../tools/local-ai-hub/main.go):** Tệp mock hub đã lên `1,182` dòng sau khi bổ sung fault-injection `CONTRACT-01`; nên tách `mcp_faults.go` nếu tiếp tục mở rộng trong M3 *(disposition: `defer`)*.
10. **[RETURN_EVIDENCE_BUNDLE_PACK1B.md:1230-1231,1353-1362](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L1353-L1362):** Khoản nợ tiền nhiệm kéo dài từ `PACK-1A` (`68` lỗi `tsc --noEmit` & `23/312` Jest suites FAIL trên `web/`; tài khoản `wecom` cục bộ `338289ecc69a4ea7b52e92cfd5ac2058` thiếu `secret` tiếp tục ghi `error` vào `docker logs ragflow-server`) chưa được dọn sạch trước M3 *(overlap `AGG-08`, disposition: `defer` — tracked external debt)*.

---

## Behavior verification

Hệ thống đã được kiểm chứng thực thi thực chất ở **4 lớp độc lập** trên cả tự động lẫn cụm Docker Desktop sống `:3060` + `ragflow-local-ai-hub :18000`:

1. **Full Go CGO, `local-ai-hub`, `--help` & Frontend (Story 7 `#43` + TEA Tầng 1 `#47`):**
   - Full Go CGO unit suite (`./build.sh --test ./internal/...` trên `ragflow-go-builder:wave6`): **PASS `161/161` unique packages** (`163` dòng `ok`, `0` FAIL) ([RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L256-L425)).
   - `tools/local-ai-hub` `go test -v ./...`: **PASS** (`0.103s`, bảo toàn `GATE-09`) ([RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L427-L450)).
   - Production binary `/ragflow/bin/ragflow_server --help`: **PASS** (`EXIT=0`, `0` panic).
   - TEA Tầng 1 (`e640fd6cf`, 3 tệp test hành vi xuyên-story mới): **PASS 100%** (`internal/service`, `internal/router`, `internal/ext/{gateway,mcp,schema,scope,sync}`, `5/5` Jest suites / `23/23` tests trong `web/src/ext/__tests__/`, `0` skipped) ([automation-summary-epic-pack-1b-security-resilience-upsert.md](../test-artifacts/automate/automation-summary-epic-pack-1b-security-resilience-upsert.md#L41-L62)).
   - Frontend: `oxfmt --check` (`13/13` PASS), `oxlint` (`src/ext/` `0/0`; `13` tệp `0` errors), `tsc --noEmit` (`0` lỗi trên `13` tệp `PACK-1B`), Jest mục tiêu (`6/6` suites · `25/25` tests PASS ở S7), `npm run build` (`vite build`, `EXIT=0`) ([RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L983-L1048)).
2. **Backup MySQL, Live Probes `Live-1..Live-6` & Hồi quy E2E `GATE-01..09` (Story 7 `#43`):**
   - Backup MySQL `.bmad-loop/cache/backup_pre_pack1b.sql` (`992,416` bytes, SHA-256 `1EF65B78...3CD2F`, `-- Dump completed on 2026-12-30 04:46:39` trước deploy `04:55:20`) ([RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L1054-L1070)).
   - Đủ **6/6** kịch bản sống trên `:3060` + `:18000` PASS: `Live-1` (Scope Lock `saw_doc_A=True leaked_doc_B=False` & strict `leaked_any_doc=False`), `Live-2` (MCP `503` `0.06s` & `timeout12s` `10.04s`, `0` crash), `Live-3` (`401 TOKEN_EXPIRED` -> `mcp_auth_expired`, `401 CREDENTIAL_REVOKED` -> `mcp_auth_cleared`, `leak_sse=False`, `leak_log=False`, đã hoàn nguyên override tạm về HTTPS-only mặc định), `Live-4` (25 burst -> 20 `200` + 5 `429` `Retry-After=1`), `Live-5` (`toa-nha-25.qltn.vn` `200`/`200`, `evil.com`/`a.b.qltn.vn`/`qltn.vn` `403`/`403` trên Chatbot & Agentbot + CORS expose `Retry-After`), `Live-6` (`PUT 201 created` -> `200 unchanged embed_delta=0` -> `200 updated` -> `DELETE 200 deleted` -> `200 not_found_idempotent`). `CLEANUP_CHECK: kb=0 canvas=0 dialog=0 mcp=0 sync_map=0` ([RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L1241-L1296)).
   - Hồi quy E2E đóng kín `internal/e2e/closedloop/` (`-tags e2e`, `--network ragflow_net`): **`GATE-01..09` PASS 11/11 (`EXIT=0`)** ([RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L1320-L1349)).
   - Quét secret trên diff & bundle đối chiếu `portainer.env`: **`LEAKS=0`**.
3. **Quan sát trực tiếp của `retro-auditor-pack1b` trên cụm sống `:3060` + `:18000` (`2026-12-30`, read-only):**
   - `docker inspect ragflow-server` → `/ragflow-server | Image=sha256:7c4fcc5a18957a5e0a30ac9b0f8723020cc5a6db09088eebeb98a2c4b2d5e04f | State=running` (khớp 100% image S7).
   - `docker inspect ragflow-local-ai-hub` → `/ragflow-local-ai-hub | Image=sha256:a612a788b39a6e94a07f65afb90d8ad9a5aaff260eb3639697349b7953fc7615 | State=running` (khớp 100% image S7).
   - `GET http://localhost:3060/` → **`HTTP 200`**; `GET http://localhost:3060/api/v1/system/ping` → **`HTTP 200`** (`pong`); `GET http://localhost:18000/health` → **`HTTP 200`** (có `counters.mcp_faults: 47`).
   - `PUT` & `DELETE http://localhost:3060/api/v1/datasets/retro-ds/documents/external/retro-key` (không kèm token) → đều trả **`HTTP 401`** (`{"code":401,"message":"Missing Authorization header"}`), khẳng định cổng `UPSERT_API` đã mở chính thức thay vì `404` như ở M1 và đứng sau `AuthMiddleware`.
   - `OPTIONS http://localhost:3060/api/v1/chats_openai/retro/chat/completions` (`Origin: https://toa-nha-25.qltn.vn`) → **`HTTP 204`** kèm `Access-Control-Allow-Headers: Authorization, Content-Type, X-MCP-Authorization` và `Access-Control-Expose-Headers: X-RAGFlow-Error-Scope, Retry-After`.

---

## Previous-retro follow-through

Đối soát toàn bộ 6 hạng mục hành động `AI-RETRO-01..06` từ retrospective tiền nhiệm [epic-pack-1a-rfx1-foundation-retrospective.md](../epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation-retrospective.md#L254-L261):

- **`AI-RETRO-01`** (*Frontend Lead* — Mở ticket dọn nợ kỹ thuật độc lập cho `web/` (`68` lỗi `tsc --noEmit` & `23/312` Jest suites tiền nhiệm) hoặc thiết lập CI diff-ratchet trước `M2`): **Đạt một phần (Diff-ratchet áp dụng trong phạm vi `PACK-1B`; `no evidence found` cho ticket dọn sạch toàn repo)** — `epic.md:99,116` và `RETURN_EVIDENCE_BUNDLE_PACK1B.md:1355-1361` áp dụng chặt cổng diff-scoped (`0` lỗi mới trên `13` tệp chạm + `npm run build` PASS), nhưng `68` lỗi `tsc` và `23/312` Jest suites tiền nhiệm vẫn còn nguyên trên toàn repo `web/`.
- **`AI-RETRO-02`** (*Frontend Dev* — Bổ sung kiểm chứng thứ tự alias `@/ee → @/ext → @` của `web/vite.config.ts` vào `web/src/ext/__tests__/ext-seam-boundary.test.ts`): **ĐÃ ĐÓNG (Landed)** — Commit `e451ec259` (Story 6, merge `c1e401ec9`), [web/src/ext/__tests__/ext-seam-boundary.test.ts](../../web/src/ext/__tests__/ext-seam-boundary.test.ts#L43) & [L107-L120](../../web/src/ext/__tests__/ext-seam-boundary.test.ts#L107-L120) kiểm chứng đủ 5/5 toolchain gồm `web/vite.config.ts`, PASS 100% ở S6, S7 và TEA Tầng 1 (`#47`).
- **`AI-RETRO-03`** (*Backend Dev* — Đồng nhất lớp bảo vệ `!m.HasColumn(...)` cho 2 hàm tiền nhiệm trong `internal/ext/schema/ensure.go` + concurrent goroutine test): **Chưa thực hiện (Cố ý tách ngoài phạm vi `PACK-1B`)** — `git log 63ee35076..e640fd6cf -- internal/ext/schema/ensure.go` rỗng do [epic-pack-1b-security-resilience-upsert.md](epic-pack-1b-security-resilience-upsert.md#L97) khóa Non-goal không sửa `ensure.go` ở M2; chuyển tiếp sang danh sách theo dõi cho giai đoạn sau khi triển khai đa replica.
- **`AI-RETRO-04`** (*`bmad-agent-po` Sofia* — Hiệu đính mô tả `18 → 21` tuyến & tham chiếu dòng `cmd/ragflow_server.go:349 → :375` trong tài liệu PACK-1A): **Không có bằng chứng thực hiện (`no evidence found`)** — `git log 63ee35076..e640fd6cf -- _bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-custom-routes-thin-seam.md` rỗng (tệp lịch sử M1 giữ nguyên).
- **`AI-RETRO-05`** (*Local Docker Ops / Dev* — Vô hiệu hóa hoặc bổ sung `secret` cho tài khoản `wecom` tiền nhiệm `338289ecc69a4ea7b52e92cfd5ac2058` trên DB local `:3066`): **Chưa thực hiện** — Quan sát trực tiếp `docker logs --tail 120 ragflow-server` ngày `2026-12-30` vẫn ghi nhận 12 dòng lỗi định kỳ của tài khoản `wecom` này (khớp [RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L1230-L1231)).
- **`AI-RETRO-06`** (*Swarm Coordinator / DevOps* — Chuẩn hóa `Dockerfile.test` BuildKit CGO & duy trì `@reviewer` độc lập trên swarm board): **ĐÃ ĐÓNG (Landed)** — Áp dụng xuyên suốt `S1..S7` và TEA Tầng 1 (`#47`): BuildKit `ragflow-go-builder:wave6` chạy xanh `161/161` packages ngay lượt đầu ở S7; quy trình `@reviewer` độc lập trên swarm board đã bắt và vá thực chất các lỗi biên trước merge (`f3b47b372` vá `mergeJSONMap` ở S3, `cbb466551` vá từ khóa `unavailable` ở S5, chỉnh khớp bảng tóm tắt `oxlint`/Jest ở S7).

---

## Action items

*(Toàn bộ mục dưới đây được **đề xuất**, không tự động sửa mã nguồn hay ticket theo quy tắc Phase 4.)*

| ID | Phân loại | Nội dung hành động cụ thể | Nguồn chứng cứ | Chủ sở hữu đề xuất | Mốc xử lý |
| --- | --- | --- | --- | --- | --- |
| `AI-RETRO-1B-01` | Open Item ngoài phạm vi `PACK-1B` (Carried Debt · Proposed Remediation) | Lập ticket dọn sạch nợ baseline `web/` tiền nhiệm (`68` lỗi `tsc --noEmit` & `23/312` Jest suites FAIL) hoặc cấu hình CI diff-ratchet chính thức trong pipeline để khóa 0 lỗi mới trước Mốc `M3`. | `AGG-08`, [RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L1353-L1361), [nfr-assessment](../test-artifacts/nfr/nfr-assessment-epic-pack-1b-security-resilience-upsert.md#L164-L171), carried từ `AI-RETRO-01` | Frontend Lead | Trước Mốc `M3` |
| `AI-RETRO-1B-02` | Proposed Remediation (Non-blocking · Verification Gap) | Bổ sung 1 Jest integration test mount trực tiếp `useSendNextSharedMessage` kiểm chứng toàn dây nối SSE `mcp_auth_expired` -> `useSharedTurnAuthReplay` -> `replayTurn` (và rà soát việc bọc/reset `sendFormMessage` nếu cần reactive replay trên lượt form `UserInputs`). | `VG-01`, `VG-02`, [use-send-shared-message.ts](../../web/src/pages/agent/hooks/use-send-shared-message.ts#L137-L174) | Frontend Dev (`M3`) | Đầu Mốc `M3` |
| `AI-RETRO-1B-03` | Proposed Remediation (Non-blocking · Edge Case & Hardening) | Cải thiện 2 biên cho `UPSERT_API`: (a) trong `Service.Delete`, tra `peekMap` trước `resolveIdentity` để vẫn thu hồi được bản ghi đã map khi connector cũ bị gỡ; (b) đặt `http.MaxBytesReader` (ví dụ 16–32 MiB) trong `Handler.UpsertExternalDocument` chống payload quá khổ, kèm unit test tương ứng. | `EC-01`, `EC-02`, `VG-03`, [internal/ext/sync/service.go](../../internal/ext/sync/service.go#L302-L315), [handler.go](../../internal/ext/sync/handler.go#L73-L77) | Backend Dev (`M3`) | Trong Mốc `M3` |
| `AI-RETRO-1B-04` | Proposed Remediation (Low · Carried & Parity Hygiene) | Khi chạm tới tầng gateway/schema ở giai đoạn sau: (a) thống nhất xử lý trailing slash `/` trên bản ghi `allowed_parent_origins` legacy giữa Go `MatchOriginList` và FE `isAllowedParentOrigin`; (b) hoàn tất `AI-RETRO-03` (`!m.HasColumn` + concurrent test trong `internal/ext/schema/ensure.go`) trước khi scale đa replica. | `AGG-06`, `EC-06`, [origin.go](../../internal/ext/gateway/origin.go#L204-L208), [origin-matcher.ts](../../web/src/ext/origin-matcher.ts#L562-L564), carried từ `AI-RETRO-03` | Backend Dev | Trước Production Multi-Replica |
| `AI-RETRO-1B-05` | Ops Hygiene (Carried · ngoài phạm vi `PACK-1B`) | Vô hiệu hóa hoặc điền `secret` cho tài khoản `wecom` tiền nhiệm `338289ecc69a4ea7b52e92cfd5ac2058` trên DB local `:3066` để log `ragflow-server` sạch `0` dòng `error` khi chạy 4-Stack Mesh Mốc `M3`. | Adversarial #10, [RETURN_EVIDENCE_BUNDLE_PACK1B.md](RETURN_EVIDENCE_BUNDLE_PACK1B.md#L1230-L1231), carried từ `AI-RETRO-05` | Local Docker Ops / Dev | Trước Mốc `M3` |
| `AI-RETRO-1B-06` | Process Lesson | Duy trì bộ 3 kỷ luật đã chứng minh hiệu quả cao trong `PACK-1B`: (1) chạy kiểm tra `git diff --numstat` bắt buộc theo ngưỡng `<= 15` dòng spine hook trên từng story trước merge; (2) tách sớm tệp mock `tools/local-ai-hub/main.go` (hiện `1,182` dòng) thành nhiều tệp theo domain khi mở rộng M3; (3) với mọi chuỗi ghép `>= 3` React hooks qua prop-spread, yêu cầu 1 test mount hook ngoài cùng. | `VG-01`, Adversarial #9, [story-3-plan.md](tickets/story-pack1b-gateway-ratelimit-and-wildcard-origin-plan.md#L127-L130), [story-7-plan.md](tickets/story-pack1b-live-docker-m2-and-return-evidence-plan.md#L118-L123) | Swarm Coordinator / Tech Lead | Áp dụng cho Mốc `M3` |

---

## Decision records

Đã rà soát toàn bộ quyết định trong `<intent-contract>`, `Design Notes`, và `Implementation Notes` của 7 tệp kế hoạch đối chiếu với 2 ADR đã có trong `docs/decisions/` (`adr-custom-extension-seam-architecture.md`, `adr-custom-schema-migration-isolation.md`):

- **Quyết định đạt tiêu chí ADR — ĐỀ XUẤT (chế độ headless chỉ đề xuất, không ghi tệp vào `docs/decisions/`):**

1. **`docs/decisions/adr-mcp-dynamic-auth-cleartext-local-gate-and-sse-contract.md`** — *Trạng thái: Proposed (chưa duyệt / chưa ghi file)*
   - **Nguồn:** [epic-pack-1b-security-resilience-upsert.md](epic-pack-1b-security-resilience-upsert.md#L113), [L117](epic-pack-1b-security-resilience-upsert.md#L117), [story-pack1b-mcp-graceful-fallback-and-401-sse-plan.md](tickets/story-pack1b-mcp-graceful-fallback-and-401-sse-plan.md#L143-L154), commits `77313e556` & `cbb466551`; ràng buộc `REQ-09`, `REQ-10`, `REQ-11`, `INV-3`.
   - **Bản nháp nội dung đề xuất (ASD-STE100):**
     > Outbound dynamic MCP calls send credential headers over cleartext `http://` only when `AllowPrivateHosts` is true and `RequireHTTPS` is false (`story-pack1b-mcp-graceful-fallback-and-401-sse-plan.md`, commits `77313e556` and `cbb466551`; `REQ-09`, `REQ-10`, `INV-3`). Dynamic HTTP 401 rejections emit typed SSE frames `mcp_auth_expired` or `mcp_auth_cleared` carrying only allowlisted `CONTRACT-01` `error_code` and `tool` names while bypassing T0 cache. Production stacks keep strict HTTPS enforcement by default, and local Docker tests exercise real 401 reactive refresh without leaking tokens or raw upstream error bodies.

2. **`docs/decisions/adr-upsert-api-dual-hash-and-rest-api-connector-coexistence.md`** — *Trạng thái: Proposed (chưa duyệt / chưa ghi file)*
   - **Nguồn:** [story-pack1b-external-document-upsert-api-plan.md](tickets/story-pack1b-external-document-upsert-api-plan.md#L165-L171) (`Design Notes`), commit `25638d0f6`; ràng buộc `REQ-03`, `REQ-04`, `INV-1`, `INV-4`.
   - **Bản nháp nội dung đề xuất (ASD-STE100):**
     > `UPSERT_API` stores `xxh3` content fingerprints on `document.content_hash` and `sha256` content plus canonical metadata digests on `external_document_sync_map` while resolving shared `connector_id` identities through `RestAPIConnector` and `DocumentIDResolver` (`story-pack1b-external-document-upsert-api-plan.md`, commit `25638d0f6`; `REQ-03`, `REQ-04`, `INV-1`, `INV-4`). Outermost locking via `AcquireExternalSyncLock` serializes external writes and connector pulls independently from `lockDocumentParse`, and content updates always purge stale chunks even when `auto_parse=false`. This dual-hash design preserves pull-sync skip parity, prevents duplicate chunks across Feed 1 and Feed 2, and avoids deadlocks.

3. **`docs/decisions/adr-public-gateway-single-label-wildcard-and-kvrocks-fallback-ratelimit.md`** — *Trạng thái: Proposed (chưa duyệt / chưa ghi file)*
   - **Nguồn:** [story-pack1b-gateway-ratelimit-and-wildcard-origin-plan.md](tickets/story-pack1b-gateway-ratelimit-and-wildcard-origin-plan.md#L132-L138), [story-pack1b-frontend-auth-bridge-and-wildcard-origin-plan.md](tickets/story-pack1b-frontend-auth-bridge-and-wildcard-origin-plan.md#L126-L133), commits `7001cbffb`, `f3b47b372`, `e451ec259`; ràng buộc `REQ-05`, `REQ-06`, `REQ-12`, `INV-2`, `INV-3`.
   - **Bản nháp nội dung đề xuất (ASD-STE100):**
     > Public widget origins enforce single-label DNS wildcards (`https://*.qltn.vn`) up to 500 entries using custom string parsers in both Go (`internal/ext/gateway/origin.go`) and TypeScript (`web/src/ext/origin-matcher.ts`), while public completion routes enforce per-`(scope, resource_id, ClientIP)` token-bucket limits via Kvrocks `EvalTokenBucketStrict` with a bounded 10,000-entry in-memory fallback (`story-pack1b-gateway-ratelimit-and-wildcard-origin-plan.md`, `story-pack1b-frontend-auth-bridge-and-wildcard-origin-plan.md`, commits `7001cbffb`, `f3b47b372`, `e451ec259`; `REQ-05`, `REQ-06`, `REQ-12`, `INV-2`, `INV-3`). Avoiding browser `new URL()` quirks guarantees 1:1 backend-frontend validation and prevents wildcard patterns from entering `postMessage` targets, while the bounded in-memory fallback keeps HTTP 429 protection active if Kvrocks becomes unreachable.

---

## Acceptance verdict

- **Verdict:** **`accepted-with-open-items`**
- **Criteria basis:** **`declared`** (đánh giá trực tiếp theo `Requirements REQ-01..REQ-14`, `Invariants INV-1..INV-6`, `OKRs OKR-1..OKR-3`, và `Done when` trong [epic-pack-1b-security-resilience-upsert.md](epic-pack-1b-security-resilience-upsert.md))
- **Cơ sở bằng chứng tổng hợp 3 tầng Epic Quality Gate:**
  1. **Độ hoàn tất giao hàng:** `tickets.py status epic-pack-1b-security-resilience-upsert` xác nhận **`7/7` ticket `done`**, `pending_tickets = []`; `tickets.py trace` báo **`clean: true`**, `14/14` `REQ`, `6/6` `INV`, `3/3` `OKR`, `7/7` kế hoạch được phủ đầy đủ.
  2. **Tầng 1 TEA Automate (`#47`, commit `e640fd6cf`):** Bổ sung `3` tệp kiểm thử hành vi xuyên-story (`S1+S3+S4+S5`, `S2+custom_routes`, `S3/S5↔S6+INV-3`) PASS 100% (`0` skipped, `0` dòng sửa mã sản phẩm), xác nhận liveness Docker `:3060` + `:18000` (`HTTP 200`) và `RFX-02 = 0`.
  3. **Tầng 2 TEA Trace & NFR (`#50`, commit `4ff052e28`):**
     - [gate-decision-epic-pack-1b-security-resilience-upsert.json](../test-artifacts/trace/gate-decision-epic-pack-1b-security-resilience-upsert.json): **`gate_status: "PASS"`**, P0 `16/16 (100%)`, P1 `4/4 (100%)`, Overall `20/20 (100%)`, `130` test cases trên `27` tệp (`0` skipped), `critical_open: 0`, `rejected_evidence: []`, `0` yêu cầu hành vi bị chấm chỉ từ kiểm thử tĩnh.
     - [nfr-assessment-epic-pack-1b-security-resilience-upsert.md](../test-artifacts/nfr/nfr-assessment-epic-pack-1b-security-resilience-upsert.md): **`12/13` PASS**, `1/13` `CONCERNS`, `0` FAIL, **`blockers: false`** (`Security: PASS`, `Reliability/Resilience: PASS`, `Performance/Cost: PASS`, `Maintainability: CONCERNS` chỉ do khoản nợ baseline `web/` tiền nhiệm ngoài phạm vi `PACK-1B`).
  4. **Tầng 3 Retrospective Audit (`retro-auditor-pack1b`):** `0` lỗi chặn (P0/High/blocking) trong phạm vi `PACK-1B`, `0` deletion regression, `0` vi phạm bất biến `INV-1..6`, đóng thành công `AI-RETRO-02` và `AI-RETRO-06` từ M1, và kiểm chứng đọc trực tiếp trên Docker `:3060` + `:18000` khẳng định cụm đang chạy đúng image S7 (`sha256:7c4fcc5a...`, `sha256:a612a788...`), cổng `UPSERT_API` phản hồi `401` (đã mount sau `AuthMiddleware`), và CORS phơi bày `Retry-After` + `X-MCP-Authorization`.
  5. **Lý do chọn `accepted-with-open-items` thay vì `accepted`:** Mọi tiêu chí trong phạm vi `PACK-1B` đều đạt 100% và đủ điều kiện mở cổng Mốc `M2` sang ghép 4-Stack Mesh tại Mốc `M3`, nhưng vẫn còn khoản nợ baseline `web/` tiền nhiệm ngoài phạm vi (khiến NFR Maintainability ở mức `CONCERNS`) cùng các hạng mục cải tiến không chặn đã định danh rõ (`AI-RETRO-1B-01..06`, gồm `VG-01`, `EC-01`, `EC-02`, và tài khoản `wecom` cục bộ) cần theo dõi minh bạch.

---

## Open questions

1. **Dọn nợ baseline `web/` trước Mốc `M3` (`AI-RETRO-1B-01`):** Con người muốn ưu tiên tách một ticket riêng dọn sạch `68` lỗi `tsc --noEmit` & `23/312` Jest suites tiền nhiệm trước khi đóng Giai đoạn 1, hay tiếp tục duy trì cổng CI diff-ratchet cho tới đợt full merge upstream `v1.2.0`?
2. **Phê duyệt 3 đề xuất ADR (`Decision records`):** Con người có phê duyệt ghi chính thức 3 tệp ADR (`adr-mcp-dynamic-auth-cleartext-local-gate-and-sse-contract.md`, `adr-upsert-api-dual-hash-and-rest-api-connector-coexistence.md`, `adr-public-gateway-single-label-wildcard-and-kvrocks-fallback-ratelimit.md`) vào `docs/decisions/` hay giữ nguyên trong hồ sơ kế hoạch?
3. **Chính sách `DELETE ?connector_id=<unlinked>` (`EC-01` / `AI-RETRO-1B-03`):** Khi Evidence Atlas hoặc caller gọi `DELETE .../external/:source_key?connector_id=<id>` sau khi connector đã bị gỡ khỏi dataset, con người muốn server ưu tiên xóa theo `external_document_sync_map` hiện có (miễn `connector_id` khớp cột đã lưu) hay giữ nguyên trả `400` yêu cầu caller bỏ query param?

---

## Assumptions

*(Ghi nhận đầy đủ theo quy chuẩn chạy `-H` / headless không có tương tác con người:)*

1. **Chọn Epic đầu vào:** Phân giải trực tiếp `-H epic-pack-1b-security-resilience-upsert` sang thư mục `_bmad-output/epic-pack-1b-security-resilience-upsert/` qua `tickets.py status epic-pack-1b-security-resilience-upsert`.
2. **Trạng thái hoàn tất ticket:** `pending_tickets` rỗng (`7/7` ticket `done`), nên quy tắc cưỡng chế `rejected` cho epic dang dở không kích hoạt.
3. **Bỏ qua Phase 3 Team Discussion:** Thực thi đúng chế độ headless (`never open the team discussion`).
4. **Phán quyết máy (`accepted-with-open-items`):** Được quyết định thuần túy từ bằng chứng thực thi và kết quả 3 tầng Epic Quality Gate (`TEA Automate PASS` + `TEA Trace PASS 20/20` + `TEA NFR 12/13 PASS / 0 blockers / 1 pre-existing web/ CONCERNS` + kiểm toán diff/runtime của `retro-auditor-pack1b`), chưa có bước override từ con người.
5. **Đề xuất hạng mục hành động & ADR:** Toàn bộ 6 action items (`AI-RETRO-1B-01..06`) và 3 ADR đề xuất chỉ dừng ở trạng thái **đề xuất**, không tự sửa mã nguồn, không ghi tệp ADR vào `docs/decisions/`, không sửa epic/story/plan và không gọi `tickets.py mark`.
6. **Phân tách phạm vi nợ tiền nhiệm:** Ghi nhận minh bạch `68` lỗi `tsc`, `23/312` Jest suites tiền nhiệm trên `web/` và tài khoản `wecom` cục bộ thiếu `secret` là khoản nợ ngoài phạm vi `PACK-1B` (thống nhất với `epic.md:99`, `S7`, `tea-expander-pack1b` và `tea-gate-pack1b`).
