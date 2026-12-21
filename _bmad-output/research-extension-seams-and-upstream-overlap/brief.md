# Codebase Research Brief

- **Full commit:** `e889e4794291424f5c87a5188a18231108302e5e`
- **Short commit:** `e889e4794`
- **Baseline merge-base commit:** `43ee1ef65c11b15f6979c7a487fed7cc47a3da98` (`43ee1ef65`)
- **Comparison commit (remote ref):** `90e964ccd` (`upstream/main`)
- **Budgets:**
  - `codebase_file_budget`: `15` files per question
  - `codebase_history_budget`: `10` commits per history question
- **Validation level:** `normal`
- **Excluded paths (must be excluded from every search and diff):**
  - `_bmad/`
  - `_bmad-output/`
  - `.agents/`
  - `.claude/`

## Questions

1. **[how does X work]** How do the existing extension, conditional-compilation, stub, registry, and module-aliasing mechanisms work in this repository at commit `e889e4794` (specifically Go `//go:build` tags and `stub.go` files, route/tool/connector/channel registries, Vite/TypeScript `@/ee/...` aliases, `build.sh`, and `build_ee.sh`)?
2. **[where does X live]** Across all changes introduced between `43ee1ef65` and `e889e4794`, where does each functional cluster live, which files are self-contained additions, and which files are in-place modifications to pre-existing files?
3. **[what touches X]** Which pre-existing files modified between `43ee1ef65` and `e889e4794` are also modified between `43ee1ef65` and `90e964ccd`, and what exact symbols/hooks are touched on both sides — including database migration registration (`internal/migration/runner.go`), server/router bootstrap, and frontend navigation/API/route files?
4. **[why is X this way]** What is the commit history and technical scope of each overlapping mechanism between `43ee1ef65..e889e4794` and `43ee1ef65..90e964ccd` — specifically: (a) chat/rerank/agent/compiler model failover, (b) PDF/OCR, TableChunker, Dataset Index Rebuild, Sitemap Syncer, and Agent/Dataset ACL fixes, (c) model call `user_id`/usage tracking, and (d) chat pipeline/session handling and MCP client connection handling?
5. **[how does X work]** How are Go backend tests (`build.sh --test*`), frontend checks (`web/package.json`), local UAT tooling (`tools/local-ai-hub`), and Docker Desktop compose setups wired to validate server behavior at commit `e889e4794`?
