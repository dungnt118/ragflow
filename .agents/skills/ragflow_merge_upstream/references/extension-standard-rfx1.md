# RFX-1: Thin-Seam Extension Standard for RAGFlow Custom Fork

Derived from BMad Deep Recon (`e889e4794` vs `v1.1.0` `43ee1ef65` and `upstream/main` `90e964ccd`).

## Why Thin-Seam (Not Runtime `plugin.so` / WASM)

RAGFlow compiles with CGO static native libraries (`office_oxide`, `pdfium`, `pdf_oxide`, `onnxruntime`, C++ tokenizer) across Linux/Windows. Go runtime `plugin` fails on Windows and breaks on every dependency bump (`gorm v1.25.7 -> v1.31.2`). Instead, RAGFlow's own Enterprise edition proves that **compile-time thin seams + dedicated extension directories** (`//go:build` + `stub.go` + `build.sh` `RAGFLOW_GO_TAGS` + Vite/TS/Jest `@/ee` alias) scale cleanly across upstream releases.

## Six Mandatory Rules (`RFX-01` .. `RFX-06`)

### RFX-01 — Go Extension Namespace & 1-Line Spine Hooks
- Place all custom Go business logic in `internal/ext/<feature>/` or dedicated sibling files suffixed `*_custom.go` (never append hundreds of lines into upstream files).
- Upstream spine files may carry at most **1–3 lines of hook wiring**:
  - `internal/router/router.go` → call `RegisterCustomRoutes(engine, apiBetaAuth, v1, r)` defined in `internal/router/custom_routes.go`.
  - `internal/router/agent_routes.go` → call `RegisterCustomAgentRoutes(agents, r)`.
  - `internal/agent/tool/registry.go` → call `registerCustomTools(registry)` in `init()` from `internal/agent/tool/registry_custom.go`.
  - `internal/syncer/connector/builtin.go` → call `registerCustomConnectors(registry)` from `internal/syncer/connector/builtin_custom.go`.
  - `internal/channels/bootstrap.go` → delegate custom channel/callback hooks to `internal/channels/bootstrap_custom.go`.

### RFX-02 — Strict Ban on Occupying `internal/migration/v000xxx_*.go`
- `internal/migration/runner.go` derives integer IDs from filename `^v([0-9]{6})_.+\.go$`, **panics at `init()`** on duplicate IDs, and skips all `step.id <= latest` based on a single integer in `database_version`.
- **NEVER** create a custom file in `internal/migration/v000*.go`.
- Put all custom tables/columns/backfills inside an idempotent custom bootstrap (`internal/ext/schema/ensure.go`, using `Migrator().HasTable`/`HasColumn` and an independent `custom_schema_version` table) invoked right after `migration.Migrate()` during startup.

### RFX-03 — Frontend `@/ext/*` Alias & Spread Seams
Mirror RAGFlow's own `@/ee` pattern in `web/vite.config.ts`, `web/tsconfig.json`, `web/jest.config.ts`, and `web/tailwind.config.js`:
- Map `'@/ext'` → `'./src/ext'` **before** `'@'` → `'./src'`.
- Keep all custom pages, dialogs, hooks, services, routes, API keys, navigation entries, and Vietnamese locale additions under `web/src/ext/`.
- Upstream frontend hubs (`web/src/routes-base.tsx` / `routes.tsx`, `web/src/utils/api.ts`, `web/src/layouts/components/app-sidebar/navigation.ts`, `web/src/locales/{vi,en,zh}.ts`) keep only **1-line spread merges** (`...extRoutes`, `...extApiEndpoints`, `...extIntegrationChildren`, `...extViLocale`).

### RFX-04 — Decorator / Adapter Isolation for Deep Execution Seams
For high-churn upstream execution files (`chat_pipeline.go`, `chat_session.go`, `agent.go`, `bot.go`, `mcp_client.go`, `parser.go`, `scheduler.go`):
- Never splice blocks `> 15` lines directly inside upstream functions.
- Encapsulate custom behavior in a `*_custom.go` adapter function and invoke it at a single stable boundary:
  - `parser.go`: call `maybeFallbackEmptyScanPDF(...)` **before** upstream's `cachePDFFigures` (since `cachePDFFigures` gates on `len(dispatched.JSON) > 0`).
  - `chat_pipeline.go`: wrap retrieval and LLM calls through `chat_pipeline_custom.go` adapters isolated from upstream helper renames (`bindToolSession`, `RetrievalFailoverTargets`, `TurnUsage.CachedInputTokens *int`).
  - `mcp_client.go`: keep `auth_context.go` & `auth_policy.go` independent and apply transport/origin guards via a small hook inside `withSSESession[T any]` / `streamableSend`.
  - `chat_session.go`: keep feedback parsing & trigger dispatch in `feedback_audit.go`/`feedback_trigger.go`, adapting only to upstream's `buildSessionPayload(ctx, ...)` signature.

### RFX-05 — Upstream CI Guardrail Parity
- Include the canonical **Apache-2.0 license header** at line 1 of every new Go (`*_custom.go`, `internal/ext/**/*.go`) and TypeScript (`web/src/ext/**/*.{ts,tsx}`) file to comply with upstream lefthook checks (`#23817`, `#23846`, `#23850`, `#23851`).
- Do not include stale Python-era or internal plan references in Go comments to satisfy upstream's AST buildguard (`#23815`, `#23816`, `#23821`).

### RFX-06 — Quantitative Extension Health Targets
Measured automatically by `scripts/audit_upstream_delta.ps1`:
- **Custom Migration Slot Violations:** Must be **`0`**.
- **Spine Files Modified `> 15` Lines:** Track and progressively reduce each cycle.
- **Invasive File Ratio `M / (A + M)`:** Target trending from baseline `76%` (`336/442`) down toward `< 25%` as P0/P1/P2 extractions complete.
