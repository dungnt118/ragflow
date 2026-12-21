# Digest: Historian Q4 — Overlapping Mechanisms (`43ee1ef65..e889e4794` vs `43ee1ef65..90e964ccd`)

Scope: merge-base `43ee1ef65` (`v1.1.0`), branch HEAD `e889e4794`, upstream HEAD `90e964ccd`.

## (a) Model Failover (Chat / Rerank / Agent / Compiler)
- **Dates:** Ours `316ae3e1f` (2026-12-13) -> `a5f773f63` (2026-12-13); Upstream `b9991fe13` #23358 (2026-12-09) -> `0b5455ff1` #23827 (2026-12-18).
- **[load-bearing] Verdict:** Partially overlapping call sites, **completely distinct runtime mechanisms / edition tiers**. Upstream failover (`#23358`, `#23473`, `#23596`, `#23707`, `#23827`) wraps `dao.InvokeWithGroupFailover` gated strictly on EE `gp-` model groups (no-op stubs in OSS: `internal/dao/model_group_failover_stub.go:33 (MarkGroupMemberInactive) @ 90e964ccd`). Ours (`internal/service/model_failover.go:96 (OSSModelFailoverManager) @ e889e4794`) provides OSS non-group failover, Kvrocks circuit breakers, rerank-to-RRF degrade (`ResolveRerankModelBestEffort`, `ExecuteRetrievalWithFailoverAndRerankDegrade`), and HTTP/UI governance.

## (b1) PDF / OCR Parsing
- **Dates:** Ours `3da584236` (2026-12-13) -> `a5f773f63` (2026-12-13); Upstream `2761fcb37` #23307 (2026-12-08) -> `7725e21e1` #23795 (2026-12-18).
- **[load-bearing] Verdict:** **Completely distinct problems** (shared files `parser.go`, `pdf_vision_dispatch.go`). Ours adds opt-in post-parse empty-scan page recovery (`maybeFallbackEmptyScanPDF`); upstream has 0 equivalent empty-scan fallback and instead adds selectable DeepDoc backends (`#23307`), MinerU/DeepDoc normalization (`#23398`), image OCR model tree (`#23509`), built-in DeepDoc default OCR (`#23577`), table-driven PDF dispatch (`#23582`), and malformed-PDF panic containment (`#23795`).

## (b2) TableChunker
- **Dates:** Ours `76cfeedf9` (#23344, 2026-12-08), `2c87d80cc` (#23376, 2026-12-09), `3da584236` (2026-12-13); Upstream `18907ff8d` #23344, `cf5a7c0ea` #23352, `0e8e5a0e8` #23376, `843355aac` #23404 (2026-12-14).
- **[load-bearing] Verdict:** **Upstream is a strict superset.** `#23344` & `#23376` are direct cherry-picks; our `3da584236` spacer-row skip in `table.go:207-234` independently duplicates upstream `#23352` (`cf5a7c0ea`, which also adds BIFF8 XLS merged cells), and upstream `#23404` (`843355aac`) adds chained-rowspan split protection missing from our branch.

## (b3) Dataset Index Rebuild
- **Dates:** Ours `c1fe14dbd` (#23397, 2026-12-13) -> `a5f773f63` (2026-12-13); Upstream `e79495805` #23397 (2026-12-10).
- **[load-bearing] Verdict:** **Exact cherry-pick backend + 2 branch-only additions:** enforced doc-scope elision guard in `internal/service/dataset/search.go:313-328 (DatasetService.SearchDatasets) @ e889e4794` and self-serve UI card `web/src/pages/dataset/setting/components/rebuild-dataset-index-card.tsx:19 (RebuildDatasetIndexCard) @ e889e4794`.

## (b4) Sitemap Syncer
- **Dates:** Ours `a87263b44` (2026-10-27), `efce12ffa` (#23169, 2026-12-11), `0accd1ea4` (#21701, 2026-12-11); Upstream `a0e6911ab` #23169, `a4e386dfc` #21701.
- **[load-bearing] Verdict:** **Exact cherry-picks (`#23169`, `#21701`)** layered on top of branch-only recursive `followPageLinks`/`maxPageDepth` crawling (`a87263b44`).

## (b5) Agent / Dataset ACL
- **Dates:** Ours `4b62b5fb6` (#23385, 2026-12-09); Upstream `1340b8f42` #23278, `e727df65e` #23369, `a07edc47b` #23385, `30aea7cbc` #23448, `1444e7bda` #23512 (2026-12-15).
- **[load-bearing] Verdict:** Byte-for-byte identical cherry-pick on `#23385` (`patch-id 14edd00438ddacb09a29a24899702539fd2932ed`); **upstream covers a strict superset** with 4 additional ACL PRs absent from our branch (`#23278`, `#23369`, `#23448`, `#23512`).

## (c) Model Call `user_id` / Usage Tracking
- **Dates:** Ours `191307912` (2026-10-25) -> `92b3aa9ba` (2026-12-13) -> `a5f773f63`; Upstream `996d8b734` #23378 (2026-12-09) -> `dbffe6ecb` #23513 (2026-12-14).
- **[load-bearing] Verdict:** **Complementary / non-overlapping code paths.** Upstream fixes `nil` `*common.ModelUsage` at two decision-model sites (`decision_judge.go`, `categorize_decision.go`) that ours did not touch; upstream has 0 OSS SQL FinOps persistence or dashboard.

## (d1) Chat Pipeline & Session Handling
- **Dates:** Ours `ed6521075` (2026-10-25) -> `5405fcb0c` (2026-11-17) -> `316ae3e1f` (2026-12-13); Upstream `d10fbff97` #23600 (2026-12-14) -> `9f68f4f8b` #23761 (2026-12-17).
- **[load-bearing] Verdict:** **Completely distinct problems** (Feedback Audit + T0 Cache + 64K Budget + OSS Failover vs Distributed Follow-up Turn Queue + Mode-8 Fallback Metadata) sharing hot files `chat_session.go`, `chat_pipeline.go`, `conversation_history.go`.

## (d2) MCP Client & Handler
- **Dates:** Ours `18459d441` (2026-11-26) -> `258ad7c1b` (2026-12-13); Upstream `b9a3f9800` #23684 (2026-12-16) -> `fb5975b63` #23785 (2026-12-18).
- **[load-bearing] Verdict:** **Completely distinct problems** (Per-request Dynamic Outbound Auth + TLS/SSRF policy vs Saved MCP Cross-Tenant Listing Fix + Built-in `ragflow_retrieval` MCP Tool Optimization).

## (d3) Remaining Custom Features Sweep
- **[load-bearing] Legacy `embd_id` Migration (`316ae3e1f` / `a5f773f63` vs `#23700` `v000015`, `#23778` `v000016`, `#23801` `v000017`, `#23739`, `#23852`):** **Partially overlapping — upstream covers a superset for offline DB normalization** across `knowledgebase.embd_id`, `tenant`, `user_tenant`, `dialog`, `memory`, and 9 JSON columns at startup; ours adds only on-demand HTTP/UI dry-run inspection and live vector-dimension probing.
- **[load-bearing] Migration sequence collision:** `316ae3e1f` registered `v000002_add_llm_usage_failover_column.go`; upstream registered `v000002_sync_log_identity.go` (`ee17ff079` #23270) through `v000019_backfill_memory_facts_type.go`.
- **Completely distinct (branch-only, 0 OSS upstream equivalent):** `vi.ts` custom translations, user-facing Compilation Pause/Resume, Widget Origin Guard (`strict_origin_check`), `sop_qltn` Wiki Preset, T0 Response Cache, Agent Live-Release Rollback (upstream `#23418`/`#23469` are EE Dataset versioning), FinOps Dashboard, Telegram/Discord typing & extended channel UX (upstream `#21001` WeCom & `#23690` upgrade conversation repair are distinct), AI Agent Generator, WebCrawler connector & GitHub/REST API extensions (except cherry-picked Sitemap PRs), File Batch ZIP Download.
