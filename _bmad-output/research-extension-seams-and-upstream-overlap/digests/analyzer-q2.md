# Digest: Analyzer Q2 — Functional Clusters, Additions vs. In-Place Modifications & Hook Anchors (`43ee1ef65..e889e4794`)

**Commit range:** `43ee1ef65` (upstream RAGFlow v1.1.0, merged via `4a2a0f060`) → `e889e4794`. Excluded paths (`_bmad/`, `_bmad-output/`, `.agents/`, `.claude/`) omitted.

## 1. Load-Bearing Summary
- **[load-bearing]** Exact inventory across `43ee1ef65..e889e4794`: **`442` non-excluded files total** — **`106` Added (`A`)**, **`336` Modified (`M`)**, `0` Deleted (`D`), `0` Renamed (`R`).
- **[load-bearing]** Convergence architecture: **`55` of the `336` pre-existing `M` files** carry code injected by `>= 2` distinct functional clusters (plus `2` multi-wave `M` files across Waves 1–3). Core spine hubs:
  - `internal/router/router.go:139-663 (Router.Setup) @ e889e4794` (7 clusters)
  - `internal/router/agent_routes.go:48-96 (RegisterAgentRoutes) @ e889e4794` (4 clusters)
  - `internal/handler/agent.go:232-1859 (AgentHandler) @ e889e4794` (5 clusters)
  - `internal/service/agent.go:1094-3722 (AgentService) @ e889e4794` (5 clusters)
  - `internal/service/chat_pipeline.go:256-5970 (ChatPipelineService.AsyncChat) @ e889e4794` (4 clusters)
  - `internal/handler/bot.go:95-485 (BotHandler) @ e889e4794` (3 clusters)
  - `web/src/utils/api.ts:273-449 (apiEndpoints) @ e889e4794` (5 clusters)
  - `web/src/routes.tsx:61-464 (routeConfigOptions) @ e889e4794` (2 clusters)
  - `web/src/components/floating-chat-widget.tsx:18-422 (FloatingWidgetLauncher) @ e889e4794` (3 clusters)
- **[load-bearing]** Self-contained vs. invasive spread: Only `Local AI Hub` (`6 A / 0 M`) is 100% additive; `Chat Channels` (`0 A / 13 M` exclusive + 4 shared) is 100% in-place modification; all other clusters mix new domain modules (`A`) with in-place wiring (`M`).

## 2. Exact Partition of All 442 Files (`106 A + 336 M`)
| # | Functional Cluster | Added (`A`) | Modified (`M`) | Total |
|---|---|---:|---:|---:|
| 1 | FinOps / Token Usage & Cost Analytics | 7 | 6 | 13 |
| 2 | Dynamic MCP Auth, CORS & Widget Test Harness | 16 | 33 | 49 |
| 3 | Session Feedback Audit, Feedback Trigger & Settings | 9 | 27 | 36 |
| 4 | Chat Channels (Telegram / Discord) & Widget UX | 0 | 13 | 13 |
| 5 | Data Source Connectors & WebCrawler / Sitemap / GitHub | 6 | 35 | 41 |
| 6 | AI Agent Generator, Builtin Pipelines & Templates | 5 | 38 | 43 |
| 7 | File Manager Bulk Operations (Batch ZIP Download) | 1 | 9 | 10 |
| 8a | Wave 1 Hardening (`92b3aa9ba`) | 8 | 20 | 28 |
| 8b | Wave 2 Hardening (`3da584236`, `6ad669e4d`) | 4 | 3 | 7 |
| 8c | Wave 3 Hardening (`316ae3e1f`) | 16 | 6 | 22 |
| 8d | Wave 4 Hardening (`a5f773f63`) | 6 | 12 | 18 |
| 8e | Wave-Internal Multi-Wave `M` (`knowledge_compiler_wiring.go`, `agentic_pipeline.go`) | 0 | 2 | 2 |
| 9 | Local AI Hub & GATE-09 Full-Platform UAT (`546f11a5f`) | 6 | 0 | 6 |
| 10 | Cherry-Picked Upstream PRs (`#23169`, `#21701`, `#23385`, `#23344`, `#23376`, `#23397`) | 9 | 58 | 67 |
| 11 | Build, Docker, Portainer, Ops Scripts & Docs | 10 | 3 | 13 |
| 12 | Mobile Responsive UI & PWA Polish | 2 | 11 | 13 |
| 13 | Tenant Membership Compatibility Fix | 1 | 5 | 6 |
| 14 | Cross-Cutting Multi-Cluster Hubs (`>= 2` non-Wave clusters) | 0 | 55 | 55 |
| | **GRAND TOTAL** | **106** | **336** | **442** |

## 3. Key Cluster Hook Anchors (`@ e889e4794`)
- **FinOps:** `internal/router/router.go:655-663`, `internal/handler/stub.go:105-106`, `internal/dao/database.go:625`, `internal/service/token_analytics.go:235 (init)`, `internal/service/model_factory.go:109-126 (attachUsageTemplate)`, `internal/entity/models/usage_hook.go:29-233`, `internal/service/chat_pipeline.go:348-355`, `internal/service/agent.go:1942-1949`, `web/src/routes.tsx:61,211-218,378-381`, `web/src/layouts/components/app-sidebar/navigation.ts:116`.
- **Dynamic MCP Auth & Widget:** `internal/router/router.go:139,210,639-645`, `internal/router/agent_routes.go:52,63,96`, `internal/server/config.go:203`, `docker/nginx/ragflow.conf:5`, `internal/service/agent.go:1094-1096,1132-1166,1413-1415,1610-1615,2223-2239`, `internal/handler/bot.go:109-111,184-186,331-333`, `internal/agent/component/agent.go:716-843,1469-1472`, `web/src/components/floating-chat-widget.tsx:59,259-263`, `web/src/components/embed-dialog/index.tsx:65-121`.
- **Feedback Audit:** `internal/router/router.go:207,213,321,325-328`, `internal/router/agent_routes.go:75,80`, `internal/handler/agent.go:1812-1859`, `internal/handler/bot.go:95,154,342-463`, `internal/handler/auth.go:125-127`, `web/src/routes.tsx:80,461-464`, `web/src/utils/api.ts:364-369,443-447`.
- **Chat Channels:** `internal/server/api/server.go:126`, `internal/service/agent.go:1541-1545`, `internal/service/user_delete.go:569-571`, `internal/service/chat_channel.go:491-493,627-629,640-777`, `internal/channels/bootstrap.go:304-439`, `web/src/components/floating-chat-widget.tsx:134-197`.
- **Data Sources:** `internal/syncer/connector/builtin.go:34`, `internal/agent/tool/registry.go:45,85,308-328`, `web/src/pages/user-setting/data-source/constant/index.tsx:76,945,2670-2685,2972-2975,3206-3221`.
- **AI Agent Generator:** `internal/router/agent_routes.go:48`, `internal/handler/agent.go:298-329`, `web/src/utils/api.ts:406`, `web/src/pages/agents/index.tsx:34,107,335`.
- **File Bulk Ops:** `internal/router/router.go:447`, `internal/handler/file.go:516-539`, `web/src/utils/api.ts:389`.
- **Wave 1-4 Hardening:** `internal/router/router.go:346-347,358-359,548-550,566-570`, `internal/router/agent_routes.go:71`, `internal/handler/dataset.go:1012,1036`, `internal/ingestion/knowledge_compile/scheduler.go:60-63,646-729`, `internal/agent/tool/registry.go:51-52,103,110`, `internal/ingestion/component/pdf_vision_dispatch.go:3269`, `internal/service/compilation_template_service.go:143,195`, `internal/ingestion/task/knowledge_compiler_wiring.go:807-894,968-971,1048-1062,1135-1138`, `internal/service/dataset/search.go:277,313-329,430-454`, `internal/service/chat_pipeline.go:357,490-496,821-851,1052-1059,1645-2258,5854-5970`, `internal/handler/bot.go:127,218,471-485`, `internal/handler/agent.go:796-854`, `internal/service/agent.go:1639,1807-1875,2240-2241,2368-2428,2681,3647-3722`, `web/src/pages/user-setting/setting-model/layout/system-setting.tsx:33,177`, `web/src/pages/dataset/setting/index.tsx:53,473`, `web/src/pages/agent/version-history/index.tsx:28,93,203,405`.
- **Tenant Compat Fix:** `internal/handler/tenant.go:545-555`, `internal/service/tenant.go:150,271,316`.

## 4. Top 15 Multi-Cluster Pre-Existing (`M`) Files by Diff Volume **[load-bearing]**
1. `internal/service/chat_channel.go` (`+1189/-13`, 1202)
2. `web/src/components/floating-chat-widget.tsx` (`+631/-266`, 897)
3. `internal/channels/telegram.go` (`+579/-38`, 617)
4. `web/src/locales/vi.ts` (`+558/-2`, 560)
5. `internal/service/chat_pipeline.go` (`+339/-88`, 427)
6. `web/src/components/embed-dialog/index.tsx` (`+350/-31`, 381)
7. `internal/syncer/connector/sitemap_test.go` (`+314/-3`, 317)
8. `internal/service/agent.go` (`+299/-0`, 299)
9. `web/src/locales/en.ts` (`+257/-3`, 260)
10. `internal/ingestion/component/chunker/table.go` (`+171/-72`, 243)
11. `internal/handler/bot.go` (`+222/-15`, 237)
12. `internal/service/agent_sessions.go` (`+226/-0`, 226)
13. `internal/syncer/connector/sitemap.go` (`+180/-39`, 219)
14. `web/src/pages/user-setting/data-source/constant/index.test.tsx` (`+219/-0`, 219)
15. `internal/service/bot.go` (`+196/-17`, 213)

## 5. Looked For and Did Not Find
- Custom `web/src/pages/next-chats/chat/sessions.tsx` (`152ca53fa`): absent at `e889e4794` (already superseded by upstream v1.1.0 `chat.batchDeleteSessions` in `sidebar/index.tsx:339`).
- Consumer for `MobileBottomNav` (`web/src/layouts/components/mobile-bottom-nav.tsx:13`): 0 imports found in `web/src/` at `e889e4794` (orphaned custom file).
