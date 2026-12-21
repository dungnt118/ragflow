# Digest: Analyzer Q3 — Overlapping Paths, Conflict Classification & Shared Hook Collisions (`43ee1ef65` → `e889e4794` vs `90e964ccd`)

## 1. Overlap & `merge-tree` Conflict Breakdown (excluding `_bmad/`, `_bmad-output/`, `.agents/`, `.claude/`)
Merge-base of `e889e4794` and `90e964ccd` is `43ee1ef65c11b15f6979c7a487fed7cc47a3da98` (`43ee1ef65`). `c8cf8b9ac~1` resolves to `bf4253380`.

- **[load-bearing]** Total paths touched: `442` in `43ee1ef65..e889e4794`, `4,710` in `43ee1ef65..90e964ccd`, **`288` overlapping paths**.
- **[load-bearing]** `merge-tree` totals: **`101` conflicts** for `e889e4794` vs `90e964ccd` vs **`82` conflicts** for `e889e4794` vs `bf4253380` (`c8cf8b9ac~1`); **`0`** conflicts present at `bf4253380` disappeared by `90e964ccd`.
- Decomposition of all **288** overlapping paths:
  - **Pre-existing files modified on fork (`279`)**:
    - `183` auto-merge cleanly at `90e964ccd`.
    - `79` conflict at both `bf4253380` and `90e964ccd`: `78` content conflicts (`M`/`M`, note `internal/handler/mcp.go` is comment-only on upstream) + `1` modify/delete (`docs/administrator/upgrade_and_migration/database_change_log.md`).
    - `17` conflict only at `90e964ccd`: `7` pure license-header / comment-cleanup (`web/src/ee-stub/utils/parser-setup-params.ts`, `web/src/interfaces/database/mcp.ts`, `web/src/pages/admin/layouts/navigation-layout.tsx`, `web/src/pages/agents/agent-log-page.tsx`, `web/src/pages/dataset/compilation/llm-wiki-view.tsx`, `web/src/pages/files/util.ts`, `internal/agent/dsl/reset.go`) + `10` real logic conflicts post-`bf4253380` (5 syncer UTF-8 truncation files + 5 ingestion/compilation template files).
  - **Add/Add paths created on both sides (`9`)**:
    - `4` auto-merge cleanly (identical blobs).
    - `3` diverged cherry-pick `add/add` conflicts (`internal/permission/document_scope_coverage_test.go`, `web/src/pages/agent/form/table-chunker-form/index.tsx`, `web/src/pages/agent/form/table-chunker-form/index.test.tsx`).
    - `2` pure license-header `add/add` conflicts (`internal/handler/feature_role.go`, `web/src/ee-stub/components/spreadsheet-extension-fields.tsx`).

## 2. Detailed Hotspot Inspection (15-File Detail Cap Reached)

### A. Database Migration Registration & Silent Collision (`internal/migration/`) **[load-bearing]**
- `internal/migration/runner.go` is unchanged on fork (`43ee1ef65..e889e4794`); fork adds `v000002_add_llm_usage_failover_column.go` and `v000002_test.go`. Upstream modifies `internal/migration/runner.go` (`internal/migration/runner.go:84-86 (NeedsMigration) @ 90e964ccd`, `internal/migration/runner.go:114-118 (migrate) @ 90e964ccd`) and adds `v000002_sync_log_identity.go` through `v000019_backfill_memory_facts_type.go`. `git merge-tree` reports **0 conflicts**, yet naive merge causes:
  - **Init-time panic**: `internal/migration/v000002_add_llm_usage_failover_column.go:9-11 (init) @ e889e4794` and `internal/migration/v000002_sync_log_identity.go:9-11 (init) @ 90e964ccd` both register `id = 2` -> `internal/migration/runner.go:45-47 (register) @ e889e4794` / `62-64 @ 90e964ccd` panics with `duplicate database migration version 000002`.
  - **Silent skip on already-migrated fork DBs**: `internal/migration/runner.go:121-135 (readVersion) @ e889e4794` / `146-160 @ 90e964ccd` reads only the highest single integer `ID`; `internal/migration/runner.go:107-117 (migrate) @ e889e4794` / `132-142 @ 90e964ccd` skips all `step.id <= latest`. Because fork DBs already recorded `ID: 2`, upstream's `v000002_sync_log_identity.go:23-42 (preserveSyncLogIdentity) @ 90e964ccd` is skipped unless run explicitly.

### B. Server & Router Bootstrap
1. **`internal/router/router.go`** **[load-bearing]**:
   - `apiBetaAuth` (`/chatbots`, `/agentbots`): fork adds feedback routes & `handler.MCPDynamicAuthMiddleware()` (`internal/router/router.go:204-213 (Router.Setup) @ e889e4794`); upstream replaces both groups with `registerBetaWorkflowRoutes(apiBetaAuth, r)` (`internal/router/router.go:197 (Router.Setup) @ 90e964ccd`).
   - `datasets` compilation routes: fork adds `POST /:dataset_id/compilation/pause` & `/resume` (`357-359 @ e889e4794`); upstream adds `GET /:dataset_id/compilation/presence` (`335-336 @ 90e964ccd`).
   - `allModels`/`agents` boundary: fork inserts `/cache/t0` (`566-574 @ e889e4794`); upstream extracts `agents` into `registerWorkflowRoutes(v1, r)` (`556 @ 90e964ccd`).
   - Additional fork routes in `Router.Setup`: `CORSMiddleware()` (`139`), `/feedback-sessions` & `/feedback` (`321-328`), `/files/download` (`447`), `/models/failover*` (`548-550`), `MCPDynamicAuthMiddleware()` (`639-645`), `/system/token-usage` (`655-663`).
2. **`internal/server/api/server.go`** (auto-merges):
   - Fork adds `service.SetChatChannelAgentService(agentService)` (`internal/server/api/server.go:126 (Run) @ e889e4794`).
   - Upstream adds `//go:build !desktop` (`17`), `chatSessionService.StartTurnControl(ctx)` (`87`), and `net.JoinHostPort` (`237 @ 90e964ccd`).

### C. Chat & Agent Services
3. **`internal/service/chat_pipeline.go`** **[load-bearing]**:
   - `TurnUsage.CachedInputTokens`: `int` (`252-260 @ e889e4794`) vs `*int` (`255-262 @ 90e964ccd`).
   - `AsyncChat` `sendResult` closure: fork attaches `WithModelUsageMeta`/`WithTokenBudget` (`341-357`) and wraps `sendResult` for `DefaultT0Cache()` (`485-496, 821-850, 5864-5968 @ e889e4794`); upstream wraps with `pipelineBlocks(ctx)` / `blocks.identify(&res)` and `WithToolProgress` (`456-491 @ 90e964ccd`).
   - Retrieval failover: fork wraps `failoverType == 0` in `ExecuteRetrievalWithFailoverAndRerankDegrade` (`1048-1060 @ e889e4794`); upstream switches to `nlp.RetrievalFailoverTargets` (`985-1003 @ 90e964ccd`).
   - LLM failover (4 sites in `AsyncChat`/`AsyncChatSolo`): fork branches to `InvokeWithOSSFailover` calling `rebindToolcallSession` (`1645-1687, 1761-1803, 2130-2157, 2229-2258 @ e889e4794`); upstream renames helper to `bindToolSession(model, kwargs) error` (`55-66 @ 90e964ccd`), adds `blocks.retry()`, and emits `chatFailure`.
4. **`internal/service/chat_session.go`**:
   - `UpdateMessageFeedback`: fork adds structured feedback parsing (`621-629`), `feedback_detail` + trigger dispatch (`662-747`), and calls 3-arg `s.buildSessionPayload(session, nil, false)` (`749 @ e889e4794`); upstream rewrites `ChatCompletions` for TurnControl (`1157-1443`) and changes `buildSessionPayload` to 4 args with `ctx` first (`723 @ 90e964ccd`).
5. **`internal/service/agent.go`**:
   - `CreateAgent`, `UpdateAgent`, `PublishAgent` collide where fork adds `validateDSLWidgetAuthConfig` / `WidgetOriginWarning` / `DefaultT0Cache().FlushApp` (`1094-1096, 1413-1416, 1610-1616, 1639 @ e889e4794`) vs upstream's `validateCanvasParameters` / `ValidateCanvasOptions` (`1169-1174, 1452-1457, 1639-1641 @ 90e964ccd`).
   - `buildRunFunc` and EOF collide on `withAgentEnforcedDocScope`/`IsNonRuntimeSysKey` (`2681, 2704-2706, 3647-3723 @ e889e4794`) vs `openAICompatMessagesFromContext`/`validateCanvasParameters` (`2562-2578, 3544-3549 @ 90e964ccd`).

### D. MCP Client & Handler
6. **`internal/mcp/client/mcp_client.go`** **[load-bearing]**:
   - Fork adds `AuthPolicy`/`RequireHTTPS`/`AllowedHosts` (`73-90`), `ValidateDynamicServerURL` (`103-107`), `applyMCPClientSecurityGuards` (`120`), `ResolveOutboundHeaders` (`122`), `checkMCPHTTPStatus` (`871-888`), and `sameOrigin` guard in `requestSSE` (`467-471 @ e889e4794`).
   - Upstream replaces `fetchToolsSSE`+`requestSSE` with generic `withSSESession[T any]` (`123-126, 411-496 @ 90e964ccd`) and cursor-paginated `listTools` (`801-860 @ 90e964ccd`).
7. **`internal/handler/mcp.go`**:
   - Fork adds `X-RAGFlow-Error-Scope: mcp_upstream` and auth error mappings (`81, 166, 192-235 @ e889e4794`); upstream makes 0 logic changes (comment-only edits at `189, 218, 284, 301 @ 90e964ccd`).

### E. Ingestion Pipeline & Knowledge Compilation
8. **`internal/ingestion/component/parser.go`**:
   - `ParserComponent.Check`: fork validates `auto_ocr_on_empty_scan`/`auto_ocr_model_id`/`auto_ocr_min_chars` (`276-291 @ e889e4794`); upstream adds image `paddleocr` check (`326-328 @ 90e964ccd`).
   - `ParserComponent.Invoke`: right before `headerEnhanceOn`, fork inserts `maybeFallbackEmptyScanPDF` (`562-568 @ e889e4794`), while upstream inserts `cachePDFFigures` gated on `len(dispatched.JSON) > 0` (`588-592 @ 90e964ccd`).
9. **`internal/ingestion/knowledge_compile/scheduler.go`**:
   - Fork inserts `DatasetStatePaused` + `Pauser` interface (`53-62 @ e889e4794`) and pause/resume methods (`646-750, 1101-1153 @ e889e4794`); upstream edits `// BacklogEntry` comment (`57-58`) and `CancelInflight` (`567-587 @ 90e964ccd`).

### F. Frontend Shared Hubs
10. **`web/src/routes.tsx`** **[load-bearing]**:
    - Fork adds `Routes.TokenUsage`, `Routes.ChatLogPage` (`61, 80`) and 3 route entries (`212-218, 379-380, 462-463 @ e889e4794`); upstream moves `enum Routes` and `buildRouter` into `./routes-base` (`21-23, 403 @ 90e964ccd`).
11. **`web/src/utils/api.ts`**:
    - Adjacency conflicts at `compilationStatus` (fork adds 9 Wave 1-4 keys `273-284 @ e889e4794`; upstream adds `compilationPresence` `274-275 @ 90e964ccd`) and `thumbup`/`completionUrl` (fork adds 3 feedback keys `364-369`; upstream adds `chatTurns` `356-357`).
12. **`web/src/layouts/components/app-sidebar/navigation.ts`**:
    - Conflicts in imports (`5` vs `18-33`) and `IntegrationChildren` (fork adds `token-usage` `108-123 @ e889e4794`; upstream wraps `data-source`/`chat-channel` in `IS_DESKTOP_BUILD` `132-155 @ 90e964ccd`).

## 3. Left Uninspected (15-File Cap Reached)
- `web/src/pages/next-chats/chat/index.tsx` (`+73/-14` fork vs `+30/-10` upstream) and `web/src/pages/user-setting/mcp/index.tsx` (`+9/-6` fork vs `+77/-73` upstream), plus 88 other conflicting files and 182 cleanly auto-merged overlaps.
