---
id: 2
type: story
title: "[PACK-1A · M1] Dựng thin-seam internal/router/custom_routes.go (1 dòng hook router.go)"
parent: epic-pack-1a-rfx1-foundation
covers: [REQ-03, REQ-04]
okrs: [OKR-1]
invariants: [INV-2, INV-4]
context:
  - _bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - internal/router/router.go
  - internal/router/agent_routes.go
  - internal/router/router_test.go
after: []
refined: true
hitl: false
risk: medium
---

# [PACK-1A · M1] Dựng thin-seam internal/router/custom_routes.go (1 dòng hook router.go)

## Description

Tạo tệp mở rộng `internal/router/custom_routes.go` (header Apache-2.0 chuẩn) gom toàn bộ 18 tuyến API custom trong `router.go` và 4 tuyến custom trong `agent_routes.go` về một điểm quản lý duy nhất, giữ đúng **1 dòng hook** `r.registerCustomRoutes(apiBetaAuth, v1)` tại `router.go` và **1 dòng hook** `registerCustomAgentRoutes(g, h)` tại `agent_routes.go`.

## Requirements

- **REQ-03 (OKR-1) — custom-routes-single-hook:** The router shall register custom beta and v1 routes in `internal/router/custom_routes.go` via one `r.registerCustomRoutes(apiBetaAuth, v1)` call in `router.go`.
- **REQ-04 — custom-agent-routes-hook:** The agent router shall register custom agent routes in `internal/router/custom_routes.go` via one `registerCustomAgentRoutes(g, h)` call in `agent_routes.go`.

## Invariants & Boundaries

- Binding invariants: `INV-2` (`rfx1-thin-seam-and-go-only`), `INV-4` (`preserve-ee-alias-and-nine-clusters`).
- Must not change: Không đổi bất kỳ URL path, HTTP method, hay middleware bảo vệ (`BetaAuthMiddleware`, `AuthMiddleware`, `ToggleChat`, `ToggleDataset`, `ToggleFile`, `ToggleModel`, `MCPDynamicAuthMiddleware`, `CORSMiddleware`) của 9 cụm tính năng custom và toàn bộ route upstream; không đăng ký trước endpoint `UPSERT_API` (thuộc `PACK-1B`).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| REQ-03 | Gọi `r.Setup(engine)` và kiểm tra toàn bộ `engine.Routes()` + thử gửi request cho nhóm route custom beta & v1 | Đủ 18 route custom: beta feedback (`chatbots`/`agentbots`), `chats/:chat_id/feedback-sessions`, `feedback/sessions`, `datasets/embd-migration/{inspect,apply}`, `datasets/:dataset_id/documents/resync`, `datasets/:dataset_id/compilation/{pause,resume}`, `files/download`, `models/failover*`, `cache/t0/{stats,flush}`, `system/token-usage/*` đúng method, handler và `Toggle*` middleware; `router.go` chỉ còn đúng 1 dòng gọi `r.registerCustomRoutes(apiBetaAuth, v1)` | `internal/router/custom_routes_test.go` + `internal/router/router_test.go` |
| REQ-04 | Gọi `RegisterAgentRoutes(g, h)` và kiểm tra các route custom agent | Đủ 4 route custom (`POST /generate-by-ai`, `POST /:canvas_id/versions/:version_id/rollback-live`, `GET /:canvas_id/feedback-sessions`, `PUT /:canvas_id/sessions/:session_id/messages/:msg_id/feedback`) và `TestAgentRoutesRegistered` + `TestAgentRoutes_NilSafety` PASS | `internal/router/custom_routes_test.go` + `internal/router/agent_routes_test.go` |

Verify: `./build.sh --test ./internal/router/...` (trong Docker BuildKit CGO container) PASS 100% và `git diff --numstat -- internal/router/router.go internal/router/agent_routes.go` giảm ròng số dòng xâm lấn lõi.

## References

- parent — `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`, section Requirements
- architecture — `docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md`, section 2 (RFX-01, RFX-05)

## Notes

- Tạo mới `internal/router/custom_routes.go` và `internal/router/custom_routes_test.go` (header Apache-2.0 chuẩn).
- Không chuyển `chat-channels` (đây là tuyến upstream `v1.1.0`, không phải custom route); giữ nguyên `MCPDynamicAuthMiddleware()` trên các tuyến lõi upstream (`agentbots/:agent_id/completions`, `mcp/servers*`, `agents/:canvas_id/{run,debug}`, `agents/chat/completions`).
