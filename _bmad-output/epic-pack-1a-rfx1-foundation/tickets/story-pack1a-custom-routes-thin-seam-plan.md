---
title: '[PACK-1A · M1] Dựng thin-seam internal/router/custom_routes.go (1 dòng hook router.go)'
type: refactor
ticket: '2'
created: '2026-12-29'
status: built
baseline_revision: '53189192a834a36ec48ef87ccd793b0c98c55b3b'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran:
  - quick
review_loop_iteration: 0
followup_review_recommended: false
context:
  - _bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - internal/router/router.go
  - internal/router/agent_routes.go
  - internal/router/router_test.go
  - internal/router/agent_routes_test.go
  - docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md
warnings: []
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-03, REQ-04, INV-2, INV-4, OKR-1

**Problem:** Các tuyến API custom của fork hiện đang rải xen kẽ trực tiếp vào giữa `internal/router/router.go` (21 tuyến thuộc 10 nhóm, đối chiếu `git diff v1.1.0..HEAD`) và `internal/router/agent_routes.go` (4 tuyến), tạo diện tích xung đột merge cao mỗi khi đồng bộ upstream RAGFlow.

**Approach:** Gom toàn bộ 21 tuyến custom của `router.go` và 4 tuyến custom của `agent_routes.go` vào tệp mới `internal/router/custom_routes.go` (header Apache-2.0 chuẩn), chỉ giữ lại đúng 1 dòng hook `r.registerCustomRoutes(apiBetaAuth, v1)` cuối block `v1` tại `internal/router/router.go` và 1 dòng hook `registerCustomAgentRoutes(g, h)` cuối `RegisterAgentRoutes` tại `internal/router/agent_routes.go`, kèm bộ kiểm thử đơn vị tại `internal/router/custom_routes_test.go`.

## Boundaries & Constraints

**Always:**
- `INV-2` (`rfx1-thin-seam-and-go-only`): 0 dòng Python mới; mọi tệp Go mới (`custom_routes.go`, `custom_routes_test.go`) mang header bản quyền Apache-2.0 chuẩn; không chứa logic `PACK-1B`.
- `INV-4` (`preserve-ee-alias-and-nine-clusters`): Bảo toàn nguyên vẹn 100% URL path, HTTP method, handler đích và chuỗi middleware (`BetaAuthMiddleware`, `AuthMiddleware`, `ToggleChat`, `ToggleDataset`, `ToggleFile`, `ToggleModel`, `MCPDynamicAuthMiddleware`, `CORSMiddleware`) cho toàn bộ 25 tuyến custom và các tuyến upstream hiện hữu.
- Bảo toàn 100% assertion hiện có trong `internal/router/router_test.go` và `internal/router/agent_routes_test.go`.

**Never:**
- Không đăng ký trước bất kỳ endpoint `UPSERT_API` (`/datasets/:dataset_id/documents/external/:source_key`) hay logic `PACK-1B` nào.
- Không di chuyển nhóm `/chat-channels` (tuyến upstream `v1.1.0`); không gỡ `handler.MCPDynamicAuthMiddleware()` khỏi các tuyến upstream (`agentbots/:agent_id/completions`, `mcp/servers*`, `agents/:canvas_id/{run,debug}`, `agents/chat/completions`) và không gỡ `CORSMiddleware()`.
- Không chỉnh sửa file ngoài `internal/router/*` và file plan của ticket `2`; không chạm phạm vi S1 (`internal/ext/schema/*`), S3 (`web/*`), S4 (deploy Docker `:3060` & Evidence Bundle).

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| REQ-03 | Đăng ký 2 tuyến custom Beta Auth | `r.Setup(engine)` rồi gửi request không token tới `PUT /api/v1/chatbots/:dialog_id/sessions/:session_id/messages/:msg_id/feedback` và `PUT /api/v1/agentbots/:agent_id/sessions/:session_id/messages/:msg_id/feedback` | Cả 2 tuyến tồn tại trên `engine.Routes()` đúng handler (`ChatbotFeedback`, `AgentbotFeedback`); request không token trả HTTP `200` + `code=102` (`CodeDataError`) từ `BetaAuthMiddleware` | Không trả `404` và không trả `401` |
| REQ-03 | Đăng ký 19 tuyến custom `v1` (JWT Auth + `Toggle*`) | `r.Setup(engine)` rồi kiểm tra `engine.Routes()` và gửi request không token cho `chats/:chat_id/feedback-sessions`, `feedback/sessions`, `datasets/embd-migration/{inspect,apply}`, `datasets/:dataset_id/documents/resync`, `datasets/:dataset_id/compilation/{pause,resume}`, `files/download`, `models/failover*` (3 tuyến), `cache/t0/{stats,flush}` (2 tuyến), `system/token-usage/*` (6 tuyến) | Đủ 19 tuyến đúng method, path, handler và nhóm middleware (`ToggleChat`, `ToggleDataset`, `ToggleFile`, `ToggleModel` giữ nguyên); request không token trả HTTP `401` từ `AuthMiddleware` | Không panic radix-tree conflict giữa static path (`/datasets/embd-migration/inspect`) và param (`/:dataset_id`); không trả `404` |
| REQ-04 | Đăng ký 4 tuyến custom Agent | `RegisterAgentRoutes(g, &handler.AgentHandler{})` hoặc `r.Setup(engine)` | Đủ 4 tuyến: `POST /generate-by-ai`, `POST /:canvas_id/versions/:version_id/rollback-live`, `GET /:canvas_id/feedback-sessions`, `PUT /:canvas_id/sessions/:session_id/messages/:msg_id/feedback` đúng handler; request không token trả HTTP `401` | Không phá `TestAgentRoutesRegistered` (15 tuyến upstream) |
| INV-4 | Nil-safety các hàm seam | Gọi `(*Router)(nil).registerCustomRoutes(nil, nil)`, `(&Router{}).registerCustomRoutes(nil, nil)`, `registerCustomAgentRoutes(nil, nil)`, `registerCustomAgentRoutes(g, nil)` | Trả về an toàn (no-op), không dereference nil | Không panic |
| INV-2 | Chặn rò phạm vi `PACK-1B` và bảo toàn tuyến upstream | `r.Setup(engine)` rồi kiểm tra `PUT/DELETE /api/v1/datasets/d1/documents/external/k1` và các tuyến `chat-channels` | Tuyến `UPSERT_API` trả `404` (chưa đăng ký); tuyến `chat-channels` vẫn tồn tại và trả `401` khi thiếu token | Không lộ endpoint chưa được cấp phép |

</intent-contract>

## Code Map

- `internal/router/router.go` -- Định nghĩa `Router.Setup(engine)` (dòng 136–736): hiện chứa xen kẽ 21 tuyến custom tại `chatBotGroup` (dòng 207), `agentBotGroup` (dòng 213), `chats` (dòng 321), `feedbackGroup` (dòng 325–328), `datasets` (dòng 346–347, 353, 358–359), `files` (dòng 447), `model` (dòng 548–550), `t0Cache` (dòng 566–570), `system/token-usage` (dòng 655–663). Gỡ 21 tuyến này và thêm đúng 1 dòng `r.registerCustomRoutes(apiBetaAuth, v1)` cuối block `v1` (sau `dify` ở dòng 729). Giữ nguyên `CORSMiddleware()`, `chat-channels`, và `MCPDynamicAuthMiddleware()`.
- `internal/router/agent_routes.go` -- Định nghĩa `RegisterAgentRoutes(g, h)` (dòng 36–98): hiện chứa xen kẽ 4 tuyến custom tại dòng 48, 71, 75, 80. Gỡ 4 dòng này và thêm đúng 1 dòng `registerCustomAgentRoutes(g, h)` ở cuối `RegisterAgentRoutes`. Giữ nguyên `MCPDynamicAuthMiddleware()` tại dòng 52, 63, 96.
- `internal/router/custom_routes.go` (tạo mới) -- Tệp thin-seam mang header Apache-2.0, triển khai `func (r *Router) registerCustomRoutes(apiBetaAuth, v1 *gin.RouterGroup)` (21 tuyến custom chia nhóm đúng middleware `ToggleChat`/`ToggleDataset`/`ToggleFile`/`ToggleModel`) và `func registerCustomAgentRoutes(g *gin.RouterGroup, h *handler.AgentHandler)` (4 tuyến custom agent), có nil-guard.
- `internal/router/custom_routes_test.go` (tạo mới) -- Tệp unit test mang header Apache-2.0 kiểm chứng toàn bộ bảng I/O & Edge-Case Matrix (25 tuyến custom, handler suffix, middleware auth 401 vs beta code 102, nil-safety, không có `UPSERT_API`, bảo toàn `chat-channels`).
- `internal/router/stub.go` (chỉ đọc) -- Định nghĩa `ToggleChat()`, `ToggleDataset()`, `ToggleFile()`, `ToggleModel()` dùng lại trực tiếp trong `package router`.
- `internal/router/router_test.go` và `internal/router/agent_routes_test.go` (chỉ đọc / bảo toàn) -- Giữ nguyên toàn bộ test hồi quy hiện có, không làm mềm bất kỳ assertion nào.

## Tasks & Acceptance

**Execution:**
- [x] `internal/router/custom_routes.go` -- Tạo mới tệp thin-seam (header Apache-2.0) chứa `registerCustomRoutes(apiBetaAuth, v1)` cho toàn bộ 21 tuyến custom từ `router.go` (giữ đúng `ToggleChat`, `ToggleDataset`, `ToggleFile`, `ToggleModel`, `BetaAuthMiddleware`, `AuthMiddleware`) và `registerCustomAgentRoutes(g, h)` cho 4 tuyến custom từ `agent_routes.go`, kèm kiểm tra nil an toàn -- gom 100% tuyến custom về một tệp duy nhất đúng chuẩn `RFX-01`/`RFX-05`.
- [x] `internal/router/router.go` -- Gỡ 21 tuyến custom (và các biến/block chỉ dùng cho chúng: `feedbackGroup`, `t0Cache`, `tokenUsage`) và chèn đúng 1 dòng `r.registerCustomRoutes(apiBetaAuth, v1)` cuối block `v1`; giữ nguyên `CORSMiddleware()`, `chat-channels` và `MCPDynamicAuthMiddleware()` -- giảm ròng xâm lấn tệp lõi upstream theo `REQ-03` và `OKR-1`.
- [x] `internal/router/agent_routes.go` -- Gỡ 4 tuyến custom và chèn đúng 1 dòng `registerCustomAgentRoutes(g, h)` cuối `RegisterAgentRoutes`; giữ nguyên `MCPDynamicAuthMiddleware()` trên 3 tuyến upstream -- giảm ròng xâm lấn tệp lõi theo `REQ-04` và `OKR-1`.
- [x] `internal/router/custom_routes_test.go` -- Tạo mới bộ test đơn vị (header Apache-2.0) bao phủ mọi hàng của I/O & Edge-Case Matrix: kiểm tra `engine.Routes()` (đủ 25 tuyến đúng method/path/handler), HTTP response không token (`200+code 102` cho beta, `401` cho v1 & agent), nil-safety, không đăng ký `UPSERT_API`, và `chat-channels` vẫn hoạt động -- xác minh khách quan `REQ-03`, `REQ-04`, `INV-2`, `INV-4`.

**Acceptance Criteria:**
- REQ-03: WHEN `Router.Setup(engine)` chạy trên một `gin.Engine` mới, hệ thống phải đăng ký đủ 21 tuyến custom của `router.go` thông qua duy nhất 1 lời gọi `r.registerCustomRoutes(apiBetaAuth, v1)` trong `internal/router/router.go`, giữ nguyên method, path, handler và phân nhóm `BetaAuthMiddleware`/`AuthMiddleware`/`Toggle*`.
- REQ-04: WHEN `RegisterAgentRoutes(g, h)` chạy với group và handler hợp lệ, hệ thống phải đăng ký đủ 4 tuyến custom agent thông qua duy nhất 1 lời gọi `registerCustomAgentRoutes(g, h)` trong `internal/router/agent_routes.go` mà không làm hỏng `TestAgentRoutesRegistered` hay `TestAgentRoutes_NilSafety`.
- INV-2: WHEN kiểm tra `git diff` của ticket `2`, repository phải có 0 tệp Python mới, header Apache-2.0 đầy đủ trên `custom_routes.go` và `custom_routes_test.go`, và trả `404` cho endpoint `UPSERT_API` (`/api/v1/datasets/:dataset_id/documents/external/:source_key`).
- OKR-1: WHEN chạy `git diff --numstat -- internal/router/router.go internal/router/agent_routes.go`, cả hai tệp lõi đều giảm ròng số dòng và chỉ tăng đúng 1 dòng hook trên mỗi tệp, đồng thời `./build.sh --test ./internal/router/...` PASS 100%.

## Implementation Notes

- Tạo mới [custom_routes.go](../../../internal/router/custom_routes.go) (header Apache-2.0 chuẩn) gom trọn 21 tuyến custom từ `router.go` (qua `r.registerCustomRoutes(apiBetaAuth, v1)`) và 4 tuyến custom từ `agent_routes.go` (qua `registerCustomAgentRoutes(g, h)`), bổ sung nil-guard an toàn.
- Đối chiếu `git diff v1.1.0..HEAD -- internal/router/router.go internal/router/agent_routes.go` xác nhận tổng thực tế là 21 tuyến custom ở `router.go` (khớp 100% 10 nhóm wildcard trong bảng Verification của story, kể cả `models/failover*` = 3 tuyến và `system/token-usage/*` = 6 tuyến) + 4 tuyến ở `agent_routes.go` = 25 tuyến.
- Giữ nguyên tuyệt đối `CORSMiddleware()`, 6 tuyến upstream `/chat-channels*`, 8 tuyến upstream dùng `handler.MCPDynamicAuthMiddleware()`, và 100% assertion trong `router_test.go` & `agent_routes_test.go` (không sửa hai tệp test cũ).
- Môi trường swarm worker không hỗ trợ `invoke_subagent` và `run_workflow` chặn `"self"`; thực hiện tự kiểm duyệt độc lập theo chuẩn ống kính `quick` trên `dev-2-diff.patch` trước khi bàn giao sang `@reviewer` độc lập trên swarm board.

## Plan Change Log

## Review Triage Log

### 2026-12-29 — Review pass
- verdicts: 1 findings — high 0, medium 1, low 0, false 0, maybe-false 0
- findings:
  - `[medium]` `[patch]` `internal/router/custom_routes_test.go:206` kiểm tra middleware `Toggle*` bằng chuỗi cứng `"allowAll"` vốn chỉ tồn tại trong `stub.go` (`//go:build !ee`), dễ gãy khi chạy suite với `-tags ee` ở kho Enterprise — Đã vá bằng helper `handlerFuncName(tc.wantToggle())` (`runtime.FuncForPC`) kết hợp so sánh độ dài chuỗi middleware với tuyến chuẩn `GET /api/v1/recent-apps` (`baseChainLen` vs `baseChainLen+1`) và chạy lại `./build.sh --test ./internal/router/...` PASS 100% (`0.152s`).

## Design Notes

- **Đối soát số lượng tuyến custom (`21 + 4 = 25`):** Bản mô tả ngắn của story ghi "18 tuyến", tuy nhiên chính bảng Verification trong story liệt kê đủ 10 nhóm bằng wildcard (`models/failover*` = 3 tuyến, `system/token-usage/*` = 6 tuyến) khớp 100% với `git diff v1.1.0..HEAD -- internal/router/router.go` là **21 tuyến** (`router.go`) + **4 tuyến** (`agent_routes.go`). Triển khai di chuyển đầy đủ cả 21 + 4 tuyến để bảo toàn 100% hành vi (`INV-4`).
- **Tái sử dụng `Toggle*` bằng sub-group độc lập:** Trong Gin, `v1.Group("/datasets", ToggleDataset())` tạo một `RouterGroup` cục bộ thừa hưởng `v1.Handlers` + `ToggleDataset()` và gắn trực tiếp vào radix-tree của engine. Đăng ký lại các sub-group `chats`, `datasets`, `files`, `models` trong `registerCustomRoutes` bảo toàn chính xác chuỗi middleware (kể cả khi build với `-tags ee`) mà không phải truyền thêm 4 tham số vào chữ ký hook `r.registerCustomRoutes(apiBetaAuth, v1)`.
- **Không xung đột radix-tree:** Các đường dẫn tĩnh như `GET /datasets/embd-migration/inspect` và `POST /agents/generate-by-ai` đồng tồn tại an toàn với tham số `/:dataset_id` và `/:canvas_id` trong httprouter của Gin bất kể thứ tự đăng ký (tương tự các tuyến upstream đã đăng ký phía sau).

## Verification

**Commands:**
- `$env:DOCKER_BUILDKIT='1'; docker buildx build --progress=plain --build-arg CACHE_BUST=$(Get-Date -UFormat %s) -f "D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.test-dev2" "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-2"` -- expected: `./build.sh --test ./internal/router/...` PASS 100% (bao gồm `custom_routes_test.go`, `router_test.go`, `agent_routes_test.go`, `cors_test.go`, `datasets_search_route_test.go`, `request_body_limit_test.go`).
- `git diff --numstat -- internal/router/router.go internal/router/agent_routes.go` -- expected: số dòng xóa lớn hơn số dòng thêm trên cả 2 tệp (giảm ròng xâm lấn lõi), mỗi tệp chỉ có đúng 1 dòng hook mới.
**Manual checks (if no CLI):**
- Xác nhận trực tiếp `git diff` chỉ có đúng 1 dòng hook `r.registerCustomRoutes(apiBetaAuth, v1)` tại `internal/router/router.go` và 1 dòng `registerCustomAgentRoutes(g, h)` tại `internal/router/agent_routes.go`, có header Apache-2.0 trên 2 tệp mới, 0 tệp Python mới, và không chứa endpoint `UPSERT_API`.

## Auto Run Result

Status: built

- **Summary of implemented change:** Đã dựng lớp thin-seam RFX-1 tại `internal/router/custom_routes.go` gom trọn 21 tuyến API custom từ `router.go` và 4 tuyến custom từ `agent_routes.go` về một điểm duy nhất, chỉ để lại đúng 1 dòng hook trên mỗi tệp lõi (`+2/-35` ở `router.go` và `+2/-4` ở `agent_routes.go`), giữ nguyên toàn bộ middleware bảo vệ (`BetaAuthMiddleware`, `AuthMiddleware`, `Toggle*`, `MCPDynamicAuthMiddleware`, `CORSMiddleware`) và bổ sung đầy đủ unit test ở `internal/router/custom_routes_test.go`.
- **Files changed:**
  - `internal/router/custom_routes.go` — Tạo mới thin-seam (header Apache-2.0) chứa `registerCustomRoutes(apiBetaAuth, v1)` (21 tuyến) và `registerCustomAgentRoutes(g, h)` (4 tuyến) kèm nil-guard.
  - `internal/router/router.go` — Gỡ 21 tuyến custom xen lõi (`-35` dòng) và thêm đúng 1 dòng hook `r.registerCustomRoutes(apiBetaAuth, v1)` cuối block `v1` (`+2` dòng gồm 1 dòng trống phân tách).
  - `internal/router/agent_routes.go` — Gỡ 4 tuyến custom xen lõi (`-4` dòng) và thêm đúng 1 dòng hook `registerCustomAgentRoutes(g, h)` cuối `RegisterAgentRoutes` (`+2` dòng gồm 1 dòng trống phân tách).
  - `internal/router/custom_routes_test.go` — Tạo mới unit test (header Apache-2.0) phủ 100% I/O & Edge-Case Matrix (25 tuyến, handler suffix, auth/beta/toggle middleware tương thích cả `!ee`/`ee`, nil-safety, chặn `UPSERT_API`, bảo toàn `chat-channels` & `MCPDynamicAuthMiddleware`).
- **Review findings breakdown:**
  - Patched (1 medium): Loại bỏ hardcode `"allowAll"` trong `custom_routes_test.go` sang đối chiếu động `runtime.FuncForPC(reflect.ValueOf(tc.wantToggle()).Pointer()).Name()` + độ dài chuỗi middleware baseline.
  - Deferred: 0.
  - Rejected: 0.
- **Follow-up review recommendation:** `false` (patched counts by verdict: `high=0`, `medium=1`, `low=0`; dưới ngưỡng khuyến nghị follow-up; `@reviewer` sẽ tiếp tục review độc lập trên swarm board).
- **Verification performed:**
  - Docker BuildKit CGO (`Dockerfile.test-dev2`, `./build.sh --test ./internal/router/...`): PASS (`ok ragflow/internal/router 0.152s`, `ok ragflow/internal/deepdoc/native 0.028s`, `ok ragflow/internal/deepdoc/native/croptest 0.019s`).
  - `git diff --numstat -- internal/router/router.go internal/router/agent_routes.go`: `2 35 internal/router/router.go` và `2 4 internal/router/agent_routes.go` (giảm ròng 35 dòng xâm lấn lõi).
  - `router_test.go` & `agent_routes_test.go`: nguyên vẹn 100%, không làm mềm assertion nào.
- **Residual risks:** Không có rủi ro chặn ở Lớp 1; kiểm chứng build full binary (`--help`) và live deploy Docker Desktop `:3060` sẽ chạy tiếp ở Wave 2 (`S4`).
