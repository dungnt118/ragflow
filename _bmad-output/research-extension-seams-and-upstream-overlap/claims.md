---
type: codebase
repository: d:/PROJECTS/RagFlowMaster
commit: e889e4794291424f5c87a5188a18231108302e5e
branch: merge/upstream-1-1-custom
upstream_ref: 90e964ccd
created: 2026-12-21T09:57
---

- (decision) Plan Gate approved by user on 2026-12-21 for 5 codebase research questions on commit e889e4794 vs merge-base 43ee1ef65 and upstream/main 90e964ccd.
- (decision) Target deliverables after recon: (1) Architecture & Supersession report, (2) tldraw office workflow diagram at docs/architecture/ragflow-upstream-sync-governance-workflow.tldraw, (3) workspace skill at .agents/skills/ragflow_merge_upstream/SKILL.md.
- (claim) ref=[1] status=unverified kind=code — build.sh composes Go build tags from cgo,static,sonic plus RAGFLOW_GO_TAGS and propagates them into go build and go test: build.sh:68-79 (EXTRA_GO_TAGS) @ e889e4794, build.sh:1434-1439 (build_go_binaries) @ e889e4794, build.sh:2256 (run_go_tests) @ e889e4794
- (claim) ref=[2] status=unverified kind=code — Vite and TypeScript map @/ee statically to src/ee-stub ahead of @: web/vite.config.ts:97-105 (defineConfig) @ e889e4794, web/tsconfig.json:23-27 (compilerOptions) @ e889e4794
- (claim) ref=[3] status=unverified kind=code — internal/migration/runner.go register() extracts 6-digit ID from filename and panics on duplicate ID, while migrate() skips step.id <= latest: internal/migration/runner.go:27-50 (register) @ e889e4794, internal/migration/runner.go:107-117 (migrate) @ e889e4794
- (claim) ref=[4] status=unverified kind=code — Both fork v000002_add_llm_usage_failover_column.go and upstream v000002_sync_log_identity.go register ID 2: internal/migration/v000002_add_llm_usage_failover_column.go:9-11 (init) @ e889e4794, internal/migration/v000002_sync_log_identity.go:9-11 (init) @ 90e964ccd
- (claim) ref=[5] status=unverified kind=code — 43ee1ef65..e889e4794 touches 442 non-excluded files (106 A, 336 M) with 288 overlapping 43ee1ef65..90e964ccd and 101 merge-tree conflicts (82 pre-license sweep): internal/router/router.go:204-213 (Router.Setup) @ e889e4794
- (claim) ref=[6] status=unverified kind=code — chat_pipeline.go has type conflict TurnUsage.CachedInputTokens (int vs *int) and helper rename rebindToolcallSession -> bindToolSession: internal/service/chat_pipeline.go:252-260 (TurnUsage) @ e889e4794, internal/service/chat_pipeline.go:55-66 (bindToolSession) @ 90e964ccd
- (claim) ref=[7] status=unverified kind=code — chat_session.go buildSessionPayload signature changed from 3 args to 4 args with ctx first: internal/service/chat_session.go:749 (ChatSessionService.UpdateMessageFeedback) @ e889e4794, internal/service/chat_session.go:723 (ChatSessionService.UpdateMessageFeedback) @ 90e964ccd
- (claim) ref=[8] status=unverified kind=code — mcp_client.go replaces requestSSE with generic withSSESession[T any] and cursor-paginated listTools: internal/mcp/client/mcp_client.go:467-471 (requestSSE) @ e889e4794, internal/mcp/client/mcp_client.go:411-496 (withSSESession) @ 90e964ccd
- (claim) ref=[9] status=unverified kind=code — web/src/routes.tsx moves enum Routes into ./routes-base on upstream: web/src/routes.tsx:61 (Routes) @ e889e4794, web/src/routes.tsx:21-23 (top-level) @ 90e964ccd
- (claim) ref=[10] status=unverified kind=history — Upstream failover PRs (#23358, #23473, #23596, #23707, #23827) only execute on EE gp- model groups (no-op stub in OSS), whereas 316ae3e1f adds OSS non-group failover + rerank-to-RRF degrade: internal/dao/model_group_failover_stub.go:33 (MarkGroupMemberInactive) @ 90e964ccd, internal/service/model_failover.go:96 (OSSModelFailoverManager) @ e889e4794
- (claim) ref=[11] status=unverified kind=history — Upstream TableChunker (#23352, #23404) is a strict superset of 3da584236 spacer-row skip, and upstream ACL (#23278, #23369, #23448, #23512) is a strict superset of 4b62b5fb6 (#23385): cf5a7c0ea (#23352), 843355aac (#23404), 1444e7bda (#23512)
- (claim) ref=[12] status=unverified kind=history — Upstream v000015/v000016/v000017 (#23700, #23778, #23801) supersede offline DB normalization of legacy embd_id -> UUID while 316ae3e1f retains unique on-demand HTTP/UI dry-run and vector-dimension probing: 4add616f7 (#23700), c12293c95 (#23778)
- (claim) ref=[13] status=unverified kind=code — web/ uses Jest 29 (not Vitest) with @/ee mapped to src/ee-stub and GATE-01..09 live under internal/e2e/closedloop/ gated by //go:build e2e: web/package.json:7-18 (scripts) @ e889e4794, web/jest.config.ts:3-45 (config) @ e889e4794, internal/e2e/closedloop/full_platform_e2e_test.go:27-308 (TestFullPlatform_GATE09_RerankAgentsMCPConnectorsSearchMemory) @ e889e4794
- (claim by verifier) ref=[1] status=disputed kind=code — Corrected: build.sh propagates RAGFLOW_GO_TAGS (not sonic) to go test; GO_BUILD_TAGS includes sonic for go build.
- (claim by verifier) ref=[2] status=verified kind=code — Confirmed: web/vite.config.ts:97-105 and web/tsconfig.json:23-27 map @/ee to src/ee-stub ahead of @.
- (claim by verifier) ref=[3] status=verified kind=code — Confirmed: internal/migration/runner.go:27-50 panics on duplicate 6-digit ID; migrate 107-117 skips step.id <= latest.
- (claim by verifier) ref=[4] status=verified kind=code — Confirmed: both v000002_add_llm_usage_failover_column.go @ e889e4794 and v000002_sync_log_identity.go @ 90e964ccd register ID 2.
- (claim by verifier) ref=[5] status=verified kind=code — Confirmed: 442 non-excluded files (106 A, 336 M), 288 overlaps, 101 merge-tree conflicts (82 pre-license sweep at c8cf8b9ac~1).
- (claim by verifier) ref=[6] status=verified kind=code — Confirmed: TurnUsage.CachedInputTokens (int vs *int) and rebindToolcallSession -> bindToolSession.
- (claim by verifier) ref=[7] status=disputed kind=code — Corrected: buildSessionPayload signature changed from 4 params (3 required + variadic options) to 5 params (4 required with ctx first + variadic).
- (claim by verifier) ref=[8] status=verified kind=code — Confirmed (re-anchored): requestSSE 433-550 @ e889e4794 replaced by withSSESession[T any] 411-518 and listTools 805-854 @ 90e964ccd.
- (claim by verifier) ref=[9] status=verified kind=code — Confirmed: enum Routes moved from web/src/routes.tsx to web/src/routes-base.tsx:21 @ 90e964ccd.
- (claim by verifier) ref=[10] status=verified kind=history — Confirmed: upstream failover PRs gate on EE gp- groups (MarkGroupMemberInactive no-op in OSS); 316ae3e1f adds OSS failover + rerank-to-RRF degrade.
- (claim by verifier) ref=[11] status=disputed kind=history — Corrected: TableChunker #23352+#23404 is a strict superset of 3da584236; upstream full ACL set {#23278,#23369,#23385,#23448,#23512} is a strict superset because #23385 is already in upstream.
- (claim by verifier) ref=[12] status=disputed kind=history — Corrected: upstream v000015/v000016/v000017 supersede offline DB normalization; 316ae3e1f adds HTTP dry-run/vector probe while a5f773f63 adds UI controls.
- (claim by verifier) ref=[13] status=verified kind=code — Confirmed: web/ uses Jest 29 (no Vitest), @/ee -> src/ee-stub, GATE-01..09 in internal/e2e/closedloop/ with //go:build e2e.
- (event) Deep Recon finalized: 13 load-bearing claims verified (9 verified, 4 disputed & corrected), anchors exit 0, deliverables created: RFX-1 architecture guide, tldraw office diagram (36 nodes, 33 arrows, 0 lints), and .agents/skills/ragflow_merge_upstream skill verified on real repo.
