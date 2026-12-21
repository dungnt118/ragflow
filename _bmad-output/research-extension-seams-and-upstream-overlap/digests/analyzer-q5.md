# Digest: Analyzer Q5 — Validation, Testing, Local UAT & Docker Wiring (`@ e889e4794`)

## 1. Go Backend Tests (`build.sh --test*`) & GATE-01..09 Suites
- **[load-bearing]** All `build.sh` Go test subcommands dispatch from `build.sh:2506-2647 (main) @ e889e4794`, first running `check_go_deps` (including `check_ort_version_consistency` at `674-694`), then `setup_cgo_env`, then `CGO_ENABLED=1 go test -count=1` with build tags + optional `RAGFLOW_GO_TAGS` (`build.sh:68-79 (top-level) @ e889e4794`):
  - `--test`: `run_go_tests` (`build.sh:2240-2259 @ e889e4794`, tags `cgo,static[,$RAGFLOW_GO_TAGS]`) + `run_native_tests` (`2269-2275`).
  - `--test-integration`: `run_go_tests_tagged integration` (`2341-2358`) + `run_native_integration_tests` (`2298-2336`, includes `-race` + EE hook `run_ee_native_integration_tests`).
  - `--test-e2e`: `run_go_tests_tagged e2e` (`2575-2582`).
  - `--test-manual`: `run_go_tests_tagged manual` (`2583-2590`); `--test-all`: `integration e2e` (`2591-2598`).
- **[load-bearing]** The GATE-01..09 closed-loop E2E tests in `internal/e2e/closedloop/` are gated by `//go:build e2e` (`:16` in all 5 files) and validate a live server over HTTP + MySQL:
  - Shared harness: `internal/e2e/closedloop/wave1_e2e_test.go:53-78 (newE2EEnv) @ e889e4794` (`t.Skip` unless `RAGFLOW_E2E_BASE_URL`, `RAGFLOW_E2E_API_KEY`, `RAGFLOW_E2E_MYSQL_DSN` set), `doJSON` (`80-115`), `wave2_e2e_test.go:147-171 (discoverContainerIPv4)`, `wave3_e2e_test.go:237-253 (startWave3MockServer)`.
  - Suites: `GATE01..04` (`wave1_e2e_test.go:254-486`), `GATE05A..C` (`wave2_e2e_test.go:257-569`), `GATE06..07` (`wave3_e2e_test.go:255-713`), `GATE08` (`wave4_e2e_test.go:29-161`), `GATE09` (`full_platform_e2e_test.go:27-308`, probes `http://ragflow-local-ai-hub:8000/health`).

## 2. Frontend Checks (`web/package.json` & Jest)
- **[load-bearing]** `web/package.json:7-18 (scripts) @ e889e4794`: `test` (`jest --no-cache --coverage`), `lint` (`oxlint src`), `format:check` (`oxfmt --check src`), `type-check` (`tsc --noEmit`), `build` (`vite build --mode production`). (No Vitest — Jest 29 + `jest-esbuild-transformer.cjs`).
- **[load-bearing]** `web/jest.config.ts:3-45 (config) @ e889e4794`: maps `@/ee/(.*)` -> `src/ee-stub/$1` ahead of `@/(.*)` -> `src/$1`, enforces `coverageThreshold.global.lines: 1` (`39-43`).

## 3. Local UAT Tooling (`tools/local-ai-hub`) & Docker Desktop
- **[load-bearing]** `tools/local-ai-hub/main.go:933-970 (main) @ e889e4794`: standalone Go HTTP mock/proxy hub on `:8000` exposing `/health`, `/v1/models`, `/v1/rerank` (with `bge-reranker-fault-inject` 503 fault injection at `254-262`), `/v1/embeddings` (Ollama `bge-m3:latest` with deterministic 1024-dim fallback), `/v1/chat/completions`, `/mcp` (3 tools), `/sitemap.xml`, `/webhook/capture`.
- **[load-bearing]** `tools/local-ai-hub/cmd/seed-local-uat/main.go:1171-1330 (main) @ e889e4794`: seeds & smoke-verifies 9 platform domains against `http://localhost:3060` + `http://localhost:18000/health`.
- **[load-bearing]** Multi-stage `Dockerfile:1-329 @ e889e4794` (`base` -> `web-builder` -> `go-builder` [`./build.sh --cpp` + `./build.sh --go`] -> `production`), plus `docker/docker-compose.yml`, `docker/docker-compose-base.yml`, `docker/docker-compose.local-ai-hub.yml` (`18000:8000`, external `ragflow_net`), and `build_and_deploy.ps1:1-337 @ e889e4794` (local Docker Desktop deploy on `:3060` + optional Portainer Production redeploy).

## 4. Looked For & Not Found
- Vitest in `web/`: not found (uses Jest).
- Tracked `portainer-stack.yaml`, `portainer.env`, `.env` in git tree at `e889e4794`: absent (gitignored local files).
- Tracked compose definition of `ragflow_net`: not in git tree (defined in gitignored `portainer-stack.yaml`).
