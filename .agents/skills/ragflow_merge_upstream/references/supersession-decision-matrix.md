# Upstream-First Supersession Decision Matrix & Known Hotspots

Last audited: **2026-12-31** (`patch/upstream-wave-20261231` vs `v1.1.0 @ 43ee1ef65` and `upstream/main @ 974852fbe`). Merge-base is still `43ee1ef65`.

## Wave 7 Landed Updates (`patch/upstream-wave-20261231`, 2026-12-31)

- **Retired:** `ChatChannelListResponse` field order, ingestion usage tags in `task_context.go`/`embedder.go`, lockfile metadata, unused safe-area CSS, the `deleteTenantUser` payload key, and our connector name truncation (replaced by `#23829`, `#23839`, `#23836`).
- **Seams:** 66 custom-modified files returned to upstream content through `*_custom.go`, `internal/ext/locale` (vi/en template texts) and `web/src/ext`. Script ratio 75.8% -> 69.8%; custom files only 68.8% -> 58.4%.
- **Picks (28, no migrations):** `#23282`, `#23297`, `#23390`, `#23323`, `#23429` (RUNNING re-check only), `#23505`, `#23592`, `#23550`, `#23415`, `#23416`, `#23713`, `#23925`, `#24153`, `#23547`, `#24011` (prune safety only), `#24308`, `#24355`, `#24004`, `#23591`, `#24136`, `#23840`, `#24454`, `#23141`, `#23830`, `#23553`, `#24457`, `#24435`, `#24538`.
- **Metric:** a pick counts as a modified core file until the merge-base moves, so picks raise the ratio. Compare the custom-only ratio between waves. Under 20% is not reachable on the v1.1.0 base.
- **Never pick a commit that adds `internal/migration/v000NNN_*.go`:** the runner skips every ID at or below the recorded one, and upstream is still renumbering. The model-reference rewrite is now `v000017` alone (`v000015` is a no-op, `v000016` creates write locks); it rewrites agent DSL in place, so a full merge needs a DB restore to roll back.
- **Deferred to the next release tag:** `#24021` + `#24377`, `#23389`, `#23785`, `#23717`, `#20842`, `#24132`, `#23603`, `#23285`.
- **Merge hazards git does not flag:** `POST /datasets/:dataset_id/documents/resync` is registered upstream and in `custom_routes.go` (Gin panics at startup); `agent_sessions.go` merges cleanly but uses removed DAO types; keep the `chat_channel` delete by `agent_id` in `user_delete.go`.

## Wave 6 Landed Updates (`patch/upstream-wave-20261229`, 2026-12-29)

- **Audit Script Hardening:** Fixed Windows PowerShell 5.1 stderr termination in `scripts/audit_upstream_delta.ps1` (`Invoke-Git` scopes `$ErrorActionPreference = "Continue"` around `& git` so `-Fetch` never trips on git progress output).
- **Upstream Wave 6 P0/P1 Cherry-Picks (26 PRs, 0 DB migrations):**
  - **P0 Security / Concurrency / Crash / Leak / DoS (7 PRs):** `#24130` (`CVE-2026-143864` block filesystem access in Canvas Jinja templates), `#22440` (reject API & beta keys of disabled users), `#23807` (`EmbeddingLRU.Get` write-lock data race fix, verified with `-race`), `#23568` (harness `*schema.AgenticMessage` panic), `#24100` (cyclic parent hang in structure navigation), `#24029` (drop per-memory Infinity chunk table + scoped ES delete on memory deletion), `#24190` (cap GitLab & Azure Blob downloads + minimal `ErrDocumentIneligible` sentinel in `syncer/connector/models.go` & `sync_runner.go`).
  - **P1 UTF-8 / Parser / Table / Retrieval / Agent / LLM / NATS (19 PRs):** `#24066` (Unicode/Vietnamese/CJK query terms in `navigate_structure`), `#24064` (UTF-8 safe wiki topic truncation), `#23775` (`utf8.Valid` in `decodeWithCharset`), `#23788` (CSV bare CR), `#24125` (rowspan alignment after ragged table gaps), `#23900` (outer cells in bare row with nested table), `#20329` (`HierarchyTitleChunker` heading path after media), `#22176` (preserve year-like `(2023)` upload suffixes), `#19884` (prioritize complete hyphenated keywords), `#24080` (cross-language BM25 preservation), `#23042` (Deep Research `kbPrompt` token budget), `#23891`, `#23982`, `#23990`, `#22751`, `#24320` (agent canvas state/checkpoint/Jinja fixes), `#22064` (Anthropic large integers), `#22561` (`delta.reasoning` stream fallback), `#22614` (NATS syncer checkpoint bucket reuse).
  - **Deferred to `v1.2.0` (cleanly skipped):** `#23981` (depends on unpicked `docx-vml.ts` refactor), `#23732` (depends on `#23616` `ChunkDoc.Figures` inline-image refactor), plus the 6 major in-flight `v1.2.0` tracks (`#21413` Ontology `v000026`, `#23663`/`#24332` VLM child chunks, `#24090` TokenChunker rewrite, `#24132` Knowledge Compile rewrite `v000022`/`v000025`, `#24150`/`#24361` Memory pipeline `v000019`/`v000020`, `#23600`/`#23808`/`#24301` Chat Turn Queue & UI redesign).

## Wave 5 Landed Updates (`patch/upstream-wave-20261221`, 2026-12-21)

- **RFX-02 Migration Slot Isolation (`12245315d`):** Retired `internal/migration/v000002_add_llm_usage_failover_column.go` + test into idempotent `internal/ext/schema/ensure.go` (wired right after `migration.Migrate` in `cmd/ragflow_server.go`), including legacy fork `database_version = 2` repair/backfill for `sync_logs`.
- **Dead Code Retired (`12245315d`):** Removed orphaned `web/src/layouts/components/mobile-bottom-nav.tsx`.
- **Upstream Wave 5 P0/P1 Cherry-Picks (24 PRs):** `#23270` (`v000002_sync_log_identity.go`), `#23352` (BIFF8 XLS + retired duplicate spacer-row skip in `table.go`), `#23369` (dataset role write), `#23378` (decision model `user_id`), `#23104` (citation document scope + `EnforcedDocScope` intersection), `#23374`, `#23438`, `#23436`, `#23444` (DeepDoc table extraction/merging), `#23451` (PDF preview re-render loop), `#20008` (tool-round final answer), `#20769` (SSE retry stop), `#21544` & `#21075` (retrieval), `#22061` (Ollama `tool_calls`), `#20522` (Infinity dataset delete cleanup), `#23404` (chained rowspans), `#23512` (dataset aggregate ACL), `#23698` (Nginx host port), `#23684` (MCP service access), `#23708` (ES startup readiness), `#23795` (malformed-PDF panic containment), `#23802` (remote download timeout), `#23854` (storage self-move safety).

## Four-Way Triage Rubric

| Verdict | Criteria | Action |
|---|---|---|
| **`DROP_ADOPT_UPSTREAM`** | Upstream fixed the exact same bug or shipped a broader/cleaner superset | Delete custom patch in a pre-merge Retirement Commit; adopt upstream cleanly. |
| **`ALREADY_CHERRY_PICKED`** | Exact upstream PR was cherry-picked earlier (matched by PR `#` or `git patch-id`) | Accept upstream's latest version (including follow-up fixes); retain only explicitly documented branch-only deltas. |
| **`SHRINK_TO_SEAM`** | Upstream covers part of the scope (e.g. offline DB rewrite), leaving a smaller unique custom surface | Delete overlapped custom code; keep only the unique delta behind an RFX-1 seam. |
| **`ISOLATE_AS_EXTENSION`** | Unique custom capability absent in OSS upstream (verify upstream isn't EE-only behind `!ee` stubs!) | Keep 100%; isolate behind RFX-1 `internal/ext/` & `web/src/ext/` thin seams. |

## Baseline Cluster Audit (`e889e4794` vs `90e964ccd`)

| Custom Feature / Patch | Upstream Counterpart | Verdict | Notes & Required Delta |
|---|---|---|---|
| Offline `embd_id -> UUID` DB rewrite (`embd_migration.go`) | `#23700` (`v000015`), `#23778` (`v000016`), `#23801` (`v000017`), `#23739`, `#23852` | `DROP_ADOPT_UPSTREAM` (DB rewrite) + `SHRINK_TO_SEAM` (inspect/probe) | Upstream auto-normalizes 5 tables + 9 JSON columns at startup. Retire custom DB rewrite on `v1.2.0+`; keep only read-only `InspectLegacyEmbdIDs` + `detectIndexedVectorDimension` if needed. |
| TableChunker vertical-merge spacer-row skip (`table.go`) | `#23352` (`cf5a7c0ea`) + `#23404` (`843355aac`) | `DROP_ADOPT_UPSTREAM` | Upstream `#23352` has the identical skip + BIFF8 XLS merged cells; `#23404` adds chained-rowspan split protection. |
| Chat Session Sidebar Batch Delete (`sessions.tsx`) | `v1.1.0` `sidebar/index.tsx:339` | `DROP_ADOPT_UPSTREAM` | Already superseded; keep only mobile drawer props. |
| `web/src/layouts/components/mobile-bottom-nav.tsx` | Unused (0 imports) | `DROP_ADOPT_UPSTREAM` (dead code) | Delete orphaned file. |
| Cherry-picked PRs: `#23169`, `#21701`, `#23385`, `#23344`, `#23376`, `#23397` | Native upstream commits + follow-ups (`#23352`, `#23404`, `#23278`, `#23369`, `#23448`, `#23512`) | `ALREADY_CHERRY_PICKED` | Take upstream latest; preserve only: (1) `EnforcedDocScope` guard in `dataset/search.go`, (2) `RebuildDatasetIndexCard` UI, (3) `followPageLinks`/`maxPageDepth` in `sitemap.go`. |
| ACL gaps, Decision-model `user_id`, Corrupt-PDF Panic | `#23278`, `#23369`, `#23448`, `#23512`, `#23378`, `#23513`, `#23795` | `DROP_ADOPT_UPSTREAM` (Adopt Superset) | Upstream fixes real gaps absent from our branch; prioritize adoption. |
| Tenant `userId` compat key (`tenant.go`) | Upstream uses `user_id` | `SHRINK_TO_SEAM` / Drop | Drop once FE confirms 100% `user_id`. |
| **OSS Model Failover & Rerank-to-RRF Degrade** | `#23358`, `#23473`, `#23596`, `#23707`, `#23827` (**EE-only `gp-` groups**, stubbed no-op in OSS!) | `ISOLATE_AS_EXTENSION` | **CRITICAL:** Do NOT retire! Upstream failover does nothing in OSS (`MarkGroupMemberInactive` returns `false, nil`). Adapt to `bindToolSession` & `RetrievalFailoverTargets`. |
| **Dynamic Outbound MCP Auth + TLS/SSRF + Strict Widget Origin Guard** | `#23684`, `#23785` (distinct problems) | `ISOLATE_AS_EXTENSION` | Adapt SSE security guard to generic `withSSESession[T any]`. |
| **FinOps Token Cost/Forecasting & Ingestion Attribution** | None in OSS | `ISOLATE_AS_EXTENSION` | Move `failover_from_model_id` out of `v000002` into `internal/ext/schema/ensure.go`. |
| **Session Feedback Audit & Auto-Trigger** | `#23600` Chat Turn Queue (distinct) | `ISOLATE_AS_EXTENSION` | Adapt `UpdateMessageFeedback` to 5-param `buildSessionPayload(ctx, ...)`. |
| **Scan PDF Empty-Page OCR Fallback, `sop_qltn`, Compile Pause/Resume, T0 Cache, 64K Budget, Live Rollback** | None in OSS (`rebuildPause` is transient; `#23418` is EE Dataset versioning) | `ISOLATE_AS_EXTENSION` | In `parser.go`, keep `maybeFallbackEmptyScanPDF` **before** upstream's `cachePDFFigures`. |
| **AI Agent Generator, WebCrawler, File Bulk ZIP, Telegram/Discord UX, `vi.ts`, Local AI Hub `GATE-09`** | None in OSS | `ISOLATE_AS_EXTENSION` | Local AI Hub (`6 A / 0 M`) is the reference additive template. |

## Known Breaking Signature & Infra Watchlist (Check Every Sync)

1. **`internal/migration/`:** Verify 0 custom `v000xxx_*.go` files. If an existing DB already recorded `database_version = 2` from our legacy `v000002_add_llm_usage_failover_column.go`, run upstream `preserveSyncLogIdentity` explicitly on upgrade!
2. **`internal/service/chat_pipeline.go`:** Watch `TurnUsage.CachedInputTokens` (`int` vs `*int`), `bindToolSession(model, kwargs) error`, `pipelineBlocks(ctx)`, and `nlp.RetrievalFailoverTargets`.
3. **`internal/service/chat_session.go`:** Watch `buildSessionPayload(ctx, ...)` and `ChatCompletions` split into `chat_turn.go`/`chat_control.go`.
4. **`internal/mcp/client/mcp_client.go`:** Watch generic `withSSESession[T any]` and cursor-paginated `listTools`.
5. **`web/src/routes.tsx` & `routes-base.tsx`:** Watch `enum Routes` extracted into `routes-base.tsx`.
6. **Infra / Build / Deps:**
   - `go.mod`: watch `gorm.io/gorm` jumps (`v1.25.7 -> v1.31.2`) and `infinity-go-sdk`.
   - `Dockerfile`: watch `ARG NEED_MIRROR=1` default (override `NEED_MIRROR=0` for Vietnam/global builds) and removal of `./build.sh --cpp` in favor of prebuilt Infinity dev packages.
   - `docker/.env` & `docker/docker-compose-base.yml`: watch Elasticsearch (`8.11.3 -> 8.19.4`) and Infinity (`v0.7.5 -> v0.7.6-dev4`) bumps.
   - `AGENTS.md` & `api/`/`rag/`/`deepdoc/`: track upstream Python removal milestones.
