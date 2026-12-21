# Digest: Analyzer Q1 — Extension, Conditional-Compilation, Stub, Registry & Aliasing (`@ e889e4794`)

## 1. Build-Tag & Script Wiring (`build.sh`, `build_ee.sh`)
- **[load-bearing]** `build.sh` composes Go build tags from the base `"cgo,static,sonic"` plus `RAGFLOW_GO_TAGS` (`EXTRA_GO_TAGS`), propagating the extra tags into every `go build` and `go test` invocation (`build.sh:68-79 (top-level) @ e889e4794`, `build.sh:1434-1439 (build_go_binaries) @ e889e4794`, `build.sh:2256 (run_go_tests) @ e889e4794`, `build.sh:2274 (run_native_tests) @ e889e4794`, `build.sh:2313,2319,2326 (run_native_integration_tests) @ e889e4794`, `build.sh:2357 (run_go_tests_tagged) @ e889e4794`).
- **[load-bearing]** Enterprise shell extensions use a sourced hook file (`build_ee.sh`) that is a comment-only placeholder in OSS (`build_ee.sh:1-11 (top-level) @ e889e4794`), sourced at startup and invoked through two `declare -F` guards (`build.sh:17 (top-level) @ e889e4794`, `build.sh:2205-2207 (setup_cgo_env) @ e889e4794`, `build.sh:2333-2335 (run_native_integration_tests) @ e889e4794`).
- **[load-bearing]** The `desktop` tag is appended only by `--desktop|-d` (`build_desktop`), producing separate binaries (`bin/ragflow-desktop*`), staging Infinity's embedded engine, and embedding `web/dist` into `internal/webui/dist` via plain `npm run build` with no `RAGFLOW_GO_TAGS` or edition variable forwarded to `web/` (`build.sh:240-241 (top-level) @ e889e4794`, `build.sh:1254-1303 (prepare_web_bundle) @ e889e4794`, `build.sh:1393-1398 (build_go_binaries) @ e889e4794`, `build.sh:1462-1467 (build_desktop) @ e889e4794`, `build.sh:2529-2534 (main) @ e889e4794`).
  - Build dispatch call tree:
    - `build.sh:17 (top-level) @ e889e4794` -> `source build_ee.sh` (optional function definitions only)
    - `build.sh:2525-2528 (main) @ e889e4794` -> `build.sh:1455-1457 (build_go) @ e889e4794` -> `build.sh:1342-1452 (build_go_binaries) @ e889e4794` (`-tags "cgo,static,sonic[,$RAGFLOW_GO_TAGS]"`)
    - `build.sh:2529-2534 (main) @ e889e4794` -> `build.sh:1462-1467 (build_desktop) @ e889e4794` -> `build_go_binaries(..., "$GO_BUILD_TAGS,desktop", ...)` -> `build.sh:1394-1397 (build_go_binaries) @ e889e4794` -> `ensure_infinity_embedded_staged` + `prepare_web_bundle` -> `build_web_bundle` (`npm run build`)

## 2. Go `//go:build` & `stub.go` Architecture
- **[load-bearing]** At `e889e4794`, conditional compilation splits along two orthogonal axes via `git grep`: 62 non-test `.go` files (plus 45 `*_test.go` files) carry `//go:build !ee` (or `cgo && !ee` / `migration_examples && !ee`), 12 non-test `.go` files carry `desktop` / `!desktop` pairs (`internal/engine/backends_default.go:17`, `internal/engine/backends_desktop.go:17`, `internal/server/bootstrap/config_default.go:1`, `internal/server/bootstrap/config_desktop.go:1`, `internal/webui/assets_default.go:1`, `internal/webui/assets_desktop.go:1`), and **0** Go files carry positive `//go:build ee`.
- **Two coexisting EE wiring patterns in `router.go` + `handler/stub.go` (unranked):**
  1. **Compile-time route/middleware hooks** called unconditionally from `Router.Setup`, backed by no-op/`allowAll()` stubs in `internal/router/stub.go` (`//go:build !ee`):
     - `internal/router/router.go:138 (Router.Setup) @ e889e4794` -> `SetupEERouter(engine)`
     - `internal/router/router.go:152 (Router.Setup) @ e889e4794` -> `RegisterEEMonitorRouter(engine, r)`
     - `internal/router/router.go:191 (Router.Setup) @ e889e4794` -> `RegisterEENoAuthRouter(engine, apiNoAuth, r)`
     - `internal/router/router.go:233-234 (Router.Setup) @ e889e4794` -> `RegisterEEProtectedRouter(authorized, r)`, `RegisterEEAuthRouter(authorized, r)`
     - `internal/router/router.go:455 (Router.Setup) @ e889e4794` -> `registerWikiPageVersionRoutesEE(v1)`
     - `internal/router/router.go:304,330,342,431,441,458,469,502,538,560 (Router.Setup) @ e889e4794` -> `ToggleChat`, `ToggleDataset`, `ToggleSearch`, `ToggleFile`, `ToggleMemory`, `ToggleModel` middlewares
  2. **Permanently mounted routes backed by `!ee` stub handler methods** (`internal/handler/stub.go:17 (package handler) @ e889e4794`):
     - 16 enterprise endpoints remain registered in `router.go` (`/users/me/admin`, `/users/me/meta`, `/settings/enable-admin`, `/models/groups*`, `/system/cores|memory|concurrency|quota`) and return `common.CodeNotImplemented` via `eeNotImplemented` (`internal/router/router.go:263-270,552-557,696-702 (Router.Setup) @ e889e4794`, `internal/handler/stub.go:80-103 (eeNotImplemented) @ e889e4794`).
     - Two stats routes delegate to the OSS dashboard handler (`internal/router/router.go:652-653 (Router.Setup) @ e889e4794`, `internal/handler/stub.go:105-106 (StatsHandler.GetModelStats) @ e889e4794`).
     - Additional `!ee` handler hooks provide pass-through filters/quotas (`internal/handler/stub.go:34-60,110-148 (filterSearchResponse) @ e889e4794`) and disabled pipeline-preview hooks (`internal/handler/stub.go:122-130 (AgentHandler.runPipelinePreview) @ e889e4794`).
- **Two coexisting EE hook-binding patterns in `internal/service/stub.go` (`//go:build !ee`) (unranked):**
  1. **Direct compile-time symbol substitution**: package-level functions and receiver methods providing community fallbacks, `handled=false` sentinels, `common.TierDefault`, pass-throughs, mode-8 Codex no-ops/error, and `errModelConfigUnavailable` rejections (`internal/service/stub.go:17-465 (package service) @ e889e4794`).
  2. **`init()` function-variable assignment**: `init()` assigns `resolveModelListTenantForAccessUser = resolveCommunityModelListTenantForAccessUser` (`internal/service/stub.go:36-38 (init) @ e889e4794`).
- **API server wiring**: `internal/server/api/server.go` has no dynamic handler/route registry; `Run` calls EE-stubbed mode-8 Codex setup hooks, instantiates all services/handlers explicitly, passes 32 handlers to `router.NewRouter`, and calls `r.Setup(ginEngine)` (`internal/server/api/server.go:62-72,167-198,226 (Run) @ e889e4794`, `internal/router/router.go:27-133 (NewRouter) @ e889e4794`).
- **Migration self-registration**: `internal/migration/runner.go` uses `init()` self-registration via `register(summary, apply)`, extracting the 6-digit integer ID from the caller's source filename (`runtime.Caller(1)` matched against `^v([0-9]{6})_.+\.go$`) into package map `steps` and tracking `appDatabaseVersion` (`internal/migration/runner.go:27-50 (register) @ e889e4794`). `Migrate` sorts `steps` by ID and runs under `withMigrationLock` (`internal/migration/runner.go:71-119 (Migrate) @ e889e4794`).

## 3. Go Pluggable-Component Registration Patterns (4 distinct patterns, unranked)
1. **Static package-level map literal + alias normalization (`internal/agent/tool/registry.go`)**:
   - **[load-bearing]** Unexported `var registry = map[string]Factory{...}` holds 52 built-in tool keys with no `Register` function (`internal/agent/tool/registry.go:35-90 (registry) @ e889e4794`); `canvasToolNames` maps 21 lower-cased Canvas names to canonical keys via `normalizeToolName` (`internal/agent/tool/registry.go:96-118 (canvasToolNames) @ e889e4794`, `internal/agent/tool/registry.go:234-240 (normalizeToolName) @ e889e4794`).
   - `BuildByName` looks up `registry[key]`, falls back to/overrides with `params["component_name"]`, strips DSL metadata keys, and invokes the factory (`internal/agent/tool/registry.go:132-229 (BuildByName) @ e889e4794`).
2. **Explicit imperative `RegisterBuiltIns` + EE build-tag hook (`internal/syncer/connector/builtin.go`)**:
   - **[load-bearing]** `RegisterBuiltIns(registry *Registry)` wires 43 OSS connector sources through `registerBuiltIn`, then calls `registerEnterpriseBuiltIns(registry)` (no-op in `internal/syncer/connector/stub.go:23` under `//go:build !ee`) (`internal/syncer/connector/builtin.go:30-74 (RegisterBuiltIns) @ e889e4794`, `internal/syncer/connector/builtin.go:86-99 (registerBuiltIn) @ e889e4794`).
3. **Hardcoded `switch` factory + interface capability assertions (`internal/channels/bootstrap.go`)**:
   - **[load-bearing]** `Runtime.Reconcile` polls active `chat_channel` DB rows every 10s and calls `startChannel` -> `buildChannel`, which dispatches via a hardcoded `switch wanted.channel` over 8 platform literals with no registry or stub hook (`internal/channels/bootstrap.go:138-220 (Runtime.Reconcile) @ e889e4794`, `internal/channels/bootstrap.go:252-267 (desiredChannels) @ e889e4794`, `internal/channels/bootstrap.go:426-447 (buildChannel) @ e889e4794`).
   - Optional capabilities probed via `ch.(core.StreamingChannel)` and `ch.(core.CallbackCapableChannel)` (`internal/channels/bootstrap.go:342,410 (Runtime.startChannel) @ e889e4794`).
4. **Embedded JSON template discovery + build-tag FS/default hooks + alias map (`internal/ingestion/pipeline/builtin_registry.go`)**:
   - **[load-bearing]** Embeds `template/ingestion_pipeline_*.json` via `//go:embed` (`internal/ingestion/pipeline/builtin_registry.go:39-40 (builtinTemplateFS) @ e889e4794`). `DefaultRegistry()` initializes a `sync.Once` singleton using `NewRegistryFromFS(editionTemplateFS(), "template")` (`internal/ingestion/pipeline/builtin_registry.go:79-96 (DefaultRegistry) @ e889e4794`), strips `ingestion_pipeline_`/`.json`/`_ee` suffix via `builtinRefFromFilename`, calls `applyEditionTemplateDefaults(tpl)`, orders by `builtinParserOrder`, and wires legacy alias `"naive" -> "general"` (`internal/ingestion/pipeline/builtin_registry.go:98-167 (NewRegistryFromFS) @ e889e4794`, `internal/ingestion/pipeline/builtin_registry.go:277-286 (builtinRefFromFilename) @ e889e4794`).

## 4. Frontend Module Alias, Stub & Gating Pattern (`web/`)
- **[load-bearing]** Directory-level `@/ee` aliasing is statically pointed at `src/ee-stub` across Vite, TypeScript, Jest, and Tailwind (ordered before `@` -> `src`), with 126 files in `web/src/ee-stub/`:
  - `web/vite.config.ts:97-105 (defineConfig) @ e889e4794`
  - `web/tsconfig.json:23-27 (compilerOptions) @ e889e4794`
- **Two coexisting frontend EE gating mechanisms (unranked):**
  1. **Aliased `@/ee/*` seam modules**: `web/src/app.tsx` imports `routers` from `@/ee/merge-routes`; `web/src/layouts/components/app-sidebar/navigation.ts` defines static OSS `NavItems`, `IntegrationChildren`, and `PageTabGroups` with no `@/ee` imports (`web/src/layouts/components/app-sidebar/navigation.ts:48-168 (NavItems) @ e889e4794`), while sidebar components import `@/ee/*` hooks/components.
  2. **Boolean flag conditional spread**: `web/src/routes.tsx` imports `IS_ENTERPRISE` (`web/src/routes.tsx:21 (top-level) @ e889e4794`) and conditionally spreads admin routes (`web/src/routes.tsx:500-515 (routeConfigOptions) @ e889e4794`), wrapping all routes via `wrapRoutes` + `createBrowserRouter` (`web/src/routes.tsx:524-543 (wrapRoutes) @ e889e4794`).

## 5. Checks That Reject / Panic / Fail
- `internal/migration/runner.go:36-47 (register) @ e889e4794`: panics on filename mismatch, ID `<= 0`, empty summary, nil apply, or duplicate migration ID.
- `internal/migration/runner.go:61-64 (NeedsMigration) @ e889e4794` & `internal/migration/runner.go:91-93 (migrate) @ e889e4794`: reject DB version newer than compiled `appDatabaseVersion` / `target`.
- `internal/server/api/server.go:50-52,209-211 (Run) @ e889e4794`: reject startup if `!kvrocks.IsEnabled()` or invalid trusted-proxy config.
- `internal/agent/tool/registry.go:120-126,140-143,162-164,176-181 (BuildByName) @ e889e4794`: reject non-empty params on zero-config tools, unknown tool name, nil factory, or invalid search filters.
- `internal/channels/bootstrap.go:444-446 (buildChannel) @ e889e4794`: reject unknown channel name.
- `internal/ingestion/pipeline/builtin_registry.go:124-126,256-262,295-298 (NewRegistryFromFS) @ e889e4794`: reject duplicate `ParserID`, invalid filename, missing `dsl`, or unknown `parserID`.

## 6. Searched & Not Found (`@ e889e4794`)
- `internal/migration/stub.go`: not found.
- Positive `//go:build ee` Go files: 0 matches.
- `web/src/ee/` directory: not found.
- Runtime/env-var switching of `@/ee` alias in `web/vite.config.ts` or forwarding `RAGFLOW_GO_TAGS` to `web`: not found.
- Dynamic `Register(...)` API in `internal/agent/tool/`: not found.
- `stub.go` or dynamic registry in `internal/channels/` or `internal/server/api/`: not found.
