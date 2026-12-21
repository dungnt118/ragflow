---
name: ragflow-merge-upstream
description: >-
  Audits upstream InfiniFlow/RAGFlow changes against this customized fork,
  detects upstream-superseded custom patches (upstream-first convergence),
  catches silent database migration collisions and breaking signature shifts,
  measures RFX-1 extension isolation health, and recommends or prepares a clean
  upstream merge or selective cherry-pick branch with full Local Docker Desktop
  verification. Use when the user asks to check upstream RAGFlow updates,
  audit merge conflicts, plan an upgrade, retire duplicated custom fixes, or
  create a new upstream merge branch (`ragflow_merge_upstream`).
---

# RAGFlow Upstream Merge & Extension Governance (`ragflow_merge_upstream`)

This skill operationalizes the long-term workflow for keeping our customized RAGFlow fork continuously upgradeable against `upstream/main` and official release tags without losing custom capabilities or accumulating unmergeable debt.

## Core Principles

1. **Upstream-First Convergence:** Whenever upstream fixes the same bug or ships a broader/cleaner superset of a custom patch, **retire the custom code and adopt upstream**.
2. **Preserve Unique Custom Value via RFX-1 Thin Seams:** Never break unique custom capabilities (FinOps, OSS Model Failover & Rerank Degrade, Dynamic MCP Auth + Strict Widget Origin Guard, Feedback Audit/Trigger, Scan PDF Empty-Page OCR Fallback, Compilation Pause/Resume, `sop_qltn`, T0 Cache, 64K Budget, Live Rollback, AI Agent Generator, WebCrawler, Bulk ZIP, Telegram/Discord UX, `vi.ts`, Local AI Hub `GATE-09`). Isolate them behind thin seams per [RFX-1 Extension Standard](./references/extension-standard-rfx1.md).
3. **Never Mutate Active Branches Blindly:** Always run read-only audit first, present a clear recommendation + branch proposal, and only create/merge on a dedicated integration branch after user confirmation.
4. **Zero Silent Failures:** Always check for silent `internal/migration/v000xxx_*.go` ID collisions, signature/type breaks (`TurnUsage`, `bindToolSession`, `buildSessionPayload`, `withSSESession`, `routes-base.tsx`), and Docker/GORM/engine upgrades before starting a merge.

## Workflow (6 Phases)

### Phase 1 — Sync & Automated Audit (Read-Only)
Run the bundled PowerShell auditor (works on Windows PowerShell 5.1 without touching the working tree):

```powershell
powershell -ExecutionPolicy Bypass -File ".agents/skills/ragflow_merge_upstream/scripts/audit_upstream_delta.ps1" -Fetch
```

Optional flags:
- `-SkipFetch`: audit against already-fetched `upstream/main` (offline/fast mode).
- `-TargetRef <ref>`: audit against a specific upstream release tag (e.g. `v1.2.0`) instead of `upstream/main`.
- `-Json`: emit structured JSON output for programmatic reporting.

Verify the script exits cleanly and capture:
- `merge-base`, `HEAD`, target ref, official latest `v*` release tag, and commit delta.
- **Migration collision status** (any custom `internal/migration/v000*.go` file or overlapping ID).
- **In-memory `git merge-tree` conflict breakdown** (`total`, `add/add`, `modify/delete`, `license/comment-only`, `real logic`).
- **Infra/Dependency alerts** (`go.mod` `gorm` bump, `Dockerfile` `NEED_MIRROR`/`--cpp` shift, `docker/.env` Elasticsearch/Infinity bumps, Python removal).
- **RFX-1 Isolation Health** (count of `Added` vs `Modified` files, invasive ratio, top core spine hotspots).

### Phase 2 — Upstream-First Supersession Triage
Read [Supersession Decision Matrix](./references/supersession-decision-matrix.md) and inspect the actual git diffs (`git show <sha> -- <path>`, never rely on commit titles alone) for every overlapping area detected in Phase 1.

Classify EVERY custom cluster/patch into exactly one verdict:
- **`DROP_ADOPT_UPSTREAM`:** Upstream fixed the same bug or shipped a strict superset → schedule for **Retirement Commit** before merging.
- **`ALREADY_CHERRY_PICKED`:** Exact PR already applied on our branch → take upstream version + any follow-up fixes; preserve only documented branch-only deltas.
- **`SHRINK_TO_SEAM`:** Upstream solved part of the problem (e.g. offline DB normalization via `v000015–v000017`) → remove overlapping custom code and shrink custom logic to the unique remaining value.
- **`ISOLATE_AS_EXTENSION`:** Unique custom value absent from OSS upstream (note: verify whether upstream's feature is EE-only behind `//go:build !ee` stubs!) → keep 100% and isolate behind RFX-1 seams.

### Phase 3 — Release Stability & Strategy Decision Gate
Evaluate `upstream` stability before recommending an action:
1. **Has upstream cut a stable release tag** (e.g. `v1.2.0`) with low revert/hotfix churn?
   - **YES → Recommend `FULL_MERGE_NEW_BRANCH`:** Create `merge/upstream-<tag>-custom` from current stable branch.
   - **NO (`upstream/main` in high churn / recent reverts / active migration series):**
     - Are there **P0/P1 security, crash, or accuracy fixes** clean to pick without pulling half-baked refactors?
       - **YES → Recommend `SELECTIVE_PATCH_BRANCH`:** Create `patch/upstream-wave-<n>` to cherry-pick P0/P1 fixes + execute P0 RFX-1 cleanup (e.g. decoupling custom migration slot).
       - **NO → Recommend `DEFER_AND_ISOLATE`:** Stay on current baseline and invest in P0/P1 RFX-1 seam extraction so the next official release tag merges cleanly.

Present the structured audit report, supersession table, risk callouts, and recommended branch strategy to the user and **wait for explicit approval** before modifying git branches or code.

### Phase 4 — Pre-Merge Preparation & Retirement Commit (After Approval)
On the newly created integration branch (`git checkout -b <recommended-branch>`):
1. **Retire Superseded Custom Code First:** Make a clean, atomic commit `refactor(upstream-prep): retire upstream-superseded patches and isolate migration slot` removing confirmed `DROP_ADOPT_UPSTREAM` / dead-code items and migrating any custom schema ensure out of `internal/migration/v000xxx_*.go` into `internal/ext/schema/ensure.go`.
2. **Apply RFX-1 Thin-Seam Extraction (if scheduled):** Move multi-cluster route/API/nav/locale injections out of upstream spine files into `internal/router/custom_routes.go` and `web/src/ext/*` per [RFX-1 Extension Standard](./references/extension-standard-rfx1.md).

### Phase 5 — Controlled Integration & Conflict Resolution
- **For Full Merge:** `git merge --no-ff --no-commit <target-ref>`
  1. Resolve pure Apache-2.0 header / comment conflicts by accepting upstream headers and adding Apache-2.0 headers to custom files (`RFX-05`).
  2. Resolve `ALREADY_CHERRY_PICKED` files by taking upstream + re-applying documented branch-only deltas.
  3. Resolve deep spine files (`chat_pipeline.go`, `chat_session.go`, `agent.go`, `mcp_client.go`, `parser.go`, `scheduler.go`, `router.go`, `routes.tsx`/`routes-base.tsx`, `api.ts`, `navigation.ts`) by **preserving upstream's new signatures/types** and adapting custom decorators to them.
  4. For `Dockerfile`: keep upstream build improvements while preserving local BuildKit native-libs cache mount and passing `NEED_MIRROR=0` for non-China builds.
  5. For DB upgrades where our DB already recorded `database_version >= 2`: ensure any skipped upstream migration (such as `v000002_sync_log_identity`) is explicitly executed idempotently before finalizing.
- **For Selective Patch:** `git cherry-pick -x <sha>` in chronological order, verifying each commit compiles cleanly and does not drag in unintended migrations.

### Phase 6 — Mandatory Verification & Delivery Gate
Never declare a merge/patch complete until ALL checks pass:
1. **Go Backend Verification:**
   - Run targeted unit tests (`bash build.sh --test ./internal/...` inside Linux/Docker CGO build environment) covering all touched packages + custom tests (`model_failover`, `t0_cache`, `token_analytics`, `mcp`, `feedback_trigger`, `migration`).
   - Run compiled binary help check (`./bin/ragflow_server --help`) to verify native linking & zero `init()` panics (especially migration registration!).
2. **Frontend Verification (`web/`):**
   - `npm run lint` (`oxlint src`)
   - `npm run type-check` (`tsc --noEmit`)
   - `npm run test` (`jest --no-cache --coverage`)
   - `npm run build` (`vite build --mode production`)
3. **Local Docker Desktop Build, DB Backup & Full-Platform UAT:**
   - **Backup MySQL database** before running `--migrate` or restarting updated containers.
   - Build & deploy locally on Docker Desktop (`http://localhost:3060`) + ensure `ragflow-local-ai-hub` (`http://localhost:18000/health`) is up.
   - Run closed-loop E2E regression gates (`GATE-01..09` under `internal/e2e/closedloop/` with `-tags e2e`) and confirm `0` regressions across all 9 custom clusters.
4. **Update Reference Docs:** Update [Supersession Decision Matrix](./references/supersession-decision-matrix.md) with newly retired items and record the new baseline merge-base commit.

## References & Scripts

- [RFX-1 Thin-Seam Extension Standard](./references/extension-standard-rfx1.md)
- [Upstream-First Supersession Decision Matrix](./references/supersession-decision-matrix.md)
- [Automated Upstream Audit Script](./scripts/audit_upstream_delta.ps1)
