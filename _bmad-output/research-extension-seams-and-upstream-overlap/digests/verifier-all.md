# Digest: Verifier — Independent Verification of 13 Load-Bearing Claims (`@ e889e4794` vs `90e964ccd`)

Summary: **9 `verified`** (`[2]`, `[3]`, `[4]`, `[5]`, `[6]`, `[8]`, `[9]`, `[10]`, `[13]`), **4 `disputed`** (`[1]`, `[7]`, `[11]`, `[12]`), **0 `overturned`**, **0 `unverified`**.

- `ref=[1]` **disputed**: `build.sh:68-70` composes `GO_BUILD_TAGS="cgo,static,sonic"` + `RAGFLOW_GO_TAGS` for `go build` (`1434-1439`, `1456`, `1464`), whereas `run_go_tests` (`2256`, `2274`, `2313`, `2357`) passes `cgo,static` + `RAGFLOW_GO_TAGS` (propagates `RAGFLOW_GO_TAGS`, not `sonic`).
- `ref=[2]` **verified**: `web/vite.config.ts:97-105` & `web/tsconfig.json:23-27`.
- `ref=[3]` **verified**: `internal/migration/runner.go:27-50` & `107-117`.
- `ref=[4]` **verified**: `v000002_add_llm_usage_failover_column.go:9-11 @ e889e4794` & `v000002_sync_log_identity.go:9-11 @ 90e964ccd`.
- `ref=[5]` **verified**: `442` files (`106 A`, `336 M`), `288` overlaps, `101` merge-tree conflicts (`82` at `c8cf8b9ac~1`).
- `ref=[6]` **verified**: `TurnUsage.CachedInputTokens` (`int` vs `*int`) & `rebindToolcallSession` -> `bindToolSession`.
- `ref=[7]` **disputed**: `UpdateMessageFeedback` call sites changed 3 -> 4 args (`ctx` first), while `buildSessionPayload` signature (`1044 @ e889e4794` vs `1018 @ 90e964ccd`) also has trailing variadic `options ...dao.ConversationHistoryOptions` (4 params -> 5 params).
- `ref=[8]` **verified** (re-anchored `requestSSE` `433-550 @ e889e4794`, `withSSESession` `411-518 @ 90e964ccd`, `listTools` `805-854 @ 90e964ccd`).
- `ref=[9]` **verified**: `web/src/routes.tsx:23-95 @ e889e4794` -> `web/src/routes-base.tsx:21 @ 90e964ccd`.
- `ref=[10]` **verified**: `#23358`, `#23473`, `#23596`, `#23707`, `#23827` gate on EE `gp-` groups (`MarkGroupMemberInactive` stub returns `false, nil`); `316ae3e1f` adds OSS failover + rerank-to-RRF degrade.
- `ref=[11]` **disputed**: TableChunker `#23352` + `#23404` is a strict superset of `3da584236` spacer-row skip; for ACL, `4b62b5fb6` is an identical cherry-pick of `a07edc47b` (`#23385`), so upstream's full ACL set `{#23278, #23369, #23385, #23448, #23512}` is a strict superset only because `#23385` itself is already in upstream alongside the 4 additional PRs.
- `ref=[12]` **disputed**: `v000015`/`v000016`/`v000017` (`#23700`, `#23778`, `#23801`) supersede offline DB normalization; `316ae3e1f` adds HTTP dry-run/apply and vector-dimension probing, while the UI dry-run/apply controls (`RuntimeGovernanceSection`) were added in `a5f773f63` (not `316ae3e1f`).
- `ref=[13]` **verified**: Jest 29 in `web/` (no Vitest), `@/ee` -> `src/ee-stub`, `GATE-01..09` under `internal/e2e/closedloop/` gated by `//go:build e2e`.
