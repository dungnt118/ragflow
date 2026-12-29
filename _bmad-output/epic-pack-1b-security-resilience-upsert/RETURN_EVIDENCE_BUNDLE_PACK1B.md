# Return Evidence Bundle — PACK-1B (Giai đoạn 1 · Mốc M2 · `RagFlowMaster`)

- **Epic / Tiểu gói:** `epic-pack-1b-security-resilience-upsert` (`PACK-1B` · Mốc `M2`)
- **Ticket kiểm chứng sống:** Ticket `7` (`[PACK-1B · LIVE GATE M2]`)
- **Kho mã nguồn:** `D:\PROJECTS\RagFlowMaster` (worktree thực thi `autopilot/s7`)
- **Revision kiểm chứng (`HEAD` mã nguồn S1..S6):** `9940f511f6effb7ce73378439b0e19f183c9d5fb` (dải commit `PACK-1B`: `92efb6251..9940f511f`)
- **Docker Images đã build & deploy:**
  - `dungnt118/freepbx:ragflow` (`sha256:7c4fcc5a18957a5e0a30ac9b0f8723020cc5a6db09088eebeb98a2c4b2d5e04f`, `1,270,525,106` bytes, runtime version `v1.1.0-custom-wave5-53-g9940f511f`)
  - `ragflow-local-ai-hub:local` (`sha256:a612a788b39a6e94a07f65afb90d8ad9a5aaff260eb3639697349b7953fc7615`, cổng `:18000`, có `counters.mcp_faults`)
- **Ngày kiểm chứng:** `2026-12-30` (`Asia/Ho_Chi_Minh`)
- **Tham chiếu thẩm định:** `_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md` (§3) & `_bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md` (§1)

## Tóm Tắt Đối Soát Cổng Nghiệm Thu Mốc M2

| Tiêu chí / Bất biến | Kết quả | Bằng chứng đối chiếu trực tiếp |
| --- | --- | --- |
| `INV-1` · Zero custom migration slot (`RFX-02`) | **PASS** | `audit_upstream_delta.ps1 -SkipFetch` báo `RFX-02 custom slot violations : 0`, `[OK] Zero migration ID collisions.`; `0` dòng sửa `internal/migration/`, `internal/ext/schema/ensure.go`, `internal/ext/schema/models.go` (Mục 1, 2) |
| `INV-2` · Go-only & `RFX-1` thin-seam boundary | **PASS** | Toàn bộ logic mới nằm trong `internal/ext/{scope,sync,gateway,mcp}/`, `*_custom.go`, `custom_routes.go`, `web/src/ext/`; mọi tệp xương sống upstream (`mcp.go`, `agent.go`, `bot.go`, `router.go`, `cors.go`, `chat.go`, `chat_pipeline.go`, `agentic_pipeline.go`, `embed-dialog/index.tsx`, `use-send-*.ts`) chỉ thêm `<= 14` dòng hook; Invasive Ratio giảm từ `78.2%` (`PACK-1A`) xuống `74.9%` (Mục 1, 2) |
| `INV-3` · Zero token leak & `0` sửa `floating-chat-widget.tsx` | **PASS** | `git diff --numstat 92efb6251..HEAD -- web/src/components/floating-chat-widget.tsx` = `0` dòng; Live-3 xác nhận `leak_sse=False`, `leak_log=False`; Secret scan toàn bộ `portainer.env` trên diff & bundle xác nhận `LEAKS=0` (Mục 2, 4.3, 6) |
| `INV-4` · GORM explicit parameter binding | **PASS** | Toàn bộ unit tests `internal/ext/sync` (bao gồm `TestExplicitGORMParameterBindingAndMySQLOnConflictDryRun`) và full Go CGO suite PASS 100% (Mục 3.1) |
| `INV-5` · Bảo toàn `@/ee`, 9 cụm custom & `GATE-01..09` | **PASS** | `ext-seam-boundary.test.ts` (gồm `AI-RETRO-02` kiểm tra thứ tự alias `vite.config.ts`) PASS; bộ E2E `internal/e2e/closedloop/` (`-tags e2e`, `--network ragflow_net`) PASS **11/11** (`GATE-01..09`, `EXIT=0`) (Mục 3.4, 5) |
| `INV-6` · Backup MySQL bắt buộc & 6 kịch bản sống M2 | **PASS** | `.bmad-loop/cache/backup_pre_pack1b.sql` (`992,416` bytes, `-- MySQL dump`..`-- Dump completed`, SHA-256 `1EF65B78...3CD2F`) tạo trước recreate; cả **6/6** kịch bản sống `Live-1..Live-6` trên `:3060` + `:18000` PASS 100%; `CLEANUP_CHECK: kb=0 canvas=0 dialog=0 mcp=0 sync_map=0` (Mục 4) |
| `REQ-13` & `REQ-14` · Full Build/Test & Return Evidence Bundle | **PASS** | Go CGO `./build.sh --test ./internal/...` PASS **161/161** unique packages (`163` dòng `ok`, `0` FAIL); `tools/local-ai-hub` `go test -v ./...` PASS (`0.103s`); `ragflow_server --help` `EXIT=0` (`0` panic); FE diff-scoped `oxfmt`/`oxlint` (`0` errors, `0/0` trên `src/ext/`) / `tsc` (`0` lỗi PACK-1B) + Jest (`6/6` suites, `25/25` tests) + `npm run build` (`EXIT=0`) (Mục 3, 4, 5, 6) |

---

## Mục 1 — Kiểm Toán `RFX-02` & Khoảng Cách Upstream (`SPEC.md §3.1`, `INV-1`)

### 1.1 Output nguyên văn `audit_upstream_delta.ps1 -SkipFetch`

```text
EXIT=0
=================================================================
 RAGFlow Upstream Merge & RFX-1 Extension Audit
=================================================================
Branch       : autopilot/s7 @ 9940f511f (2026-12-30)
Target       : upstream/main @ 225914787 (2026-12-29)
Merge-Base   : 43ee1ef65 (2026-12-07) - Docs: Update version references to v1.1.0 in READMEs and docs (#23308)
Latest Tag   : v1.1.0 (43ee1ef65)
Commit Delta : Upstream +586 | Fork +137 | Upstream Reverts: 4

--- [1] DB MIGRATION AUDIT (RFX-02) ---
Upstream new migrations : 28
RFX-02 custom slot violations : 0
  [OK] Zero migration ID collisions.

--- [2] 3-WAY MERGE-TREE CONFLICT MRI ---
Total Conflicts : 151 (Go: 94 | Web: 55 | Other: 2)
  Content (M/M) : 135 | Add/Add: 15 | Modify/Delete: 1
  Cosmetic/License-header-only est. : 6

--- [3] SUPERSESSION & CHERRY-PICK PRE-SCAN ---
Already cherry-picked PRs matched in target : 56
  #24066 -> Fork: 8b71ddecd fix(agentic-rag): support Chinese query terms in structure navigation (#24066)
  #23568 -> Fork: bae371156 fix(harness): build system message for *schema.AgenticMessage without panic (#23568)
  #23788 -> Fork: 203c5eedf fix(parser): read CSV rows that end in a bare CR (#23788)
  #23900 -> Fork: 8706293b8 fix(parser): keep outer cells in a bare row with a nested table (#23900)
  #23775 -> Fork: 065f17332 fix(parser): validate UTF-8 bytes with utf8.Valid in decodeWithCharset (#23775)
  #22176 -> Fork: 38f1f5841 fix(common): keep year-like (2023) suffixes in names when de-duplicating uploads (#22176)
  #24320 -> Fork: 503c800ef fix(agent): isolate nested writes to shared canvas outputs (#24320)
  #22751 -> Fork: 6dc62cce6 fix(agent): isolate workflowx parallel sub-checkpoints per run (#22751)
  #22440 -> Fork: 6eae15de7 fix(auth): reject API and beta keys of disabled users (#22440)
  #22614 -> Fork: 19a7d6cb2 fix(nats): reuse the syncer checkpoint bucket instead of rewriting it (#22614)
  #24190 -> Fork: 3a0912514 fix(syncer): cap file downloads in the GitLab and Azure Blob connectors (#24190)
  #24125 -> Fork: f7501e9cb fix(parser): keep rowspan continuations aligned after ragged table gaps (#24125)
  #23042 -> Fork: 26fb86169 fix(deep-research): keep kbPrompt chunks within the token budget (#23042)
  #22561 -> Fork: 0eb6ca966 fix(models): fall back to delta.reasoning in default stream reasoning extractor (#22561)
  #24029 -> Fork: 5e6e37aa0 fix(memory): drop per-memory Infinity chunk table on memory deletion (#24029)
  #24064 -> Fork: dacf27fb2 fix(wiki): do not split UTF-8 characters when truncating topic (#24064)
  #24130 -> Fork: 886052ee2 Fix: block file access in canvas templates (CVE-2026-143864) (#24130)
  #24100 -> Fork: 6cf595e49 fix(agentic-rag): prevent structure navigation hangs on cyclic parent links (#24100)
  #23807 -> Fork: 54e64dbda fix(utility): hold the write lock when EmbeddingLRU.Get updates recency (#23807)
  #24080 -> Fork: 33954d7dd fix(agentic-rag): preserve BM25 matches across datasets with different languages (#24080)
  #23990 -> Fork: a09e4331d fix(agent): check array elements when restoring draft conversation variables (#23990)
  #23982 -> Fork: 399367c84 fix(agent): preserve iteration item and index in Jinja templates (#23982)
  #22064 -> Fork: 9a48b1e48 fix(models): preserve large integers in Anthropic tool input round trips (#22064)
  #20329 -> Fork: 767c2a035 fix(chunker): keep the heading path for text after media in HierarchyTitleChunker (#20329)
  #19884 -> Fork: b8bec8dd7 fix(retrieval): prioritize complete hyphenated keywords (#19884)
  #23891 -> Fork: 0574fc800 fix(agent): resolve indexed tool-call output references (#23891)
  #23854 -> Fork: e6ae56c12 fix(storage): keep the object when Move targets itself (#23854)
  #23802 -> Fork: d41c71218 fix: make remote file download timeout configurable (#23802)
  #23795 -> Fork: 21d5c2849 Contain malformed-PDF panics in the ingestion worker (#23795)
  #23708 -> Fork: a53f71281 fix(startup): wait for Elasticsearch readiness (#23708)
  #23684 -> Fork: 9676ff3f3 fix(mcp): restore saved service access (#23684)
  #23698 -> Fork: 4aaa26419 fix(nginx): preserve incoming host port (#23698)
  #23512 -> Fork: 3784609fd fix: filter dataset aggregates by document ACL (#23512)
  #21075 -> Fork: ced34078c fix(retrieval): do not reject the last partial page of the candidate pool (#21075)
  #23404 -> Fork: 7804f5dcc fix(chunker): keep chained rowspans inside one table-split part (#23404)
  #20522 -> Fork: f6965721c fix(dataset): drop Infinity chunk table when a dataset is deleted (#20522)
  #22061 -> Fork: 46445eab0 fix(ollama): send tool_calls arguments as object in request payloads (#22061)
  #21544 -> Fork: d358b6e28 fix(retrieval): aggregate source documents by document ID (#21544)
  #20769 -> Fork: 9123b8985 fix(web): stop retrying failed SSE reads (#20769)
  #20008 -> Fork: 0c932966c fix(llm): force final answers after tool round limits (#20008)
  #23451 -> Fork: 3b4988c71 fix(document-preview): stop PDF preview re-render loop on large documents (#23451)
  #23444 -> Fork: 6d750ac66 fix(deepdoc): keep tables sharing an anchor in input order (#23444)
  #23436 -> Fork: 1d57fada5 fix(deepdoc): preserve two-line reading order in verified table cells (#23436)
  #23438 -> Fork: d3bbc083c fix(deepdoc): continue tables past nested layout regions (#23438)
  #23374 -> Fork: a587b4870 fix(deepdoc): match cross-page tables at page edges (#23374)
  #23104 -> Fork: 411eea7ce fix(agentic): respect document scope when resolving citations (#23104)
  #23378 -> Fork: 261482723 Fix: record user_id when call model (#23378)
  #23369 -> Fork: 52610486e fix: enforce dataset role write on mutations (#23369)
  #23352 -> Fork: a6a46973b fix(parser,chunker): preserve BIFF8 merged cells in XLS and skip merge spacer rows (#23352)
  #23270 -> Fork: 33b5b34a5 fix(sync): preserve task identity in history (#23270)
  #23397 -> Fork: c1fe14dbd feat(datasets): rebuild a dataset index, and stop scoping wide searches by id (#23397)
  #23376 -> Fork: 2c87d80cc feat(ingestion,web): add TableChunker include_header option and preserve multi-level header spans (#23376)
  #23344 -> Fork: 76cfeedf9 feat(chunker): add configurable rows_per_chunk to TableChunker (#23344)
  #23385 -> Fork: 4b62b5fb6 fix: enforce agent access permissions (#23385)
  #21701 -> Fork: 0accd1ea4 fix(syncer): keep same-day edits of sitemap pages with a date-only <lastmod> (#21701)
  #23169 -> Fork: efce12ffa feat(syncer): support gzipped sitemaps and URL exclude filter (#23169)
Exact git patch-id matches : 42

--- [4] INFRASTRUCTURE & BREAKING-SHIFT ALERTS ---
  [WARN] go.mod GORM change: -	gorm.io/gorm v1.25.7 | +	gorm.io/gorm v1.31.2
  [WARN] Dockerfile changed default ARG NEED_MIRROR=1 (override NEED_MIRROR=0 outside China)
  [WARN] Dockerfile removed ./build.sh --cpp (switched to prebuilt Infinity dev packages)
  [WARN] docker/.env Elasticsearch bump: +STACK_VERSION=${STACK_VERSION:-8.19.4}
  [WARN] docker-compose-base.yml Infinity bump: +    image: infiniflow/infinity:v0.7.6-dev4-x86_64-v3
  [WARN] Upstream added 28 DB migrations (internal/migration/v000002_sync_log_identity.go .. internal/migration/v000030_sync_poll_scope.go)

--- [5] RFX-1 EXTENSION ISOLATION HEALTH ---
Total custom files : 650 (Added: 163 | Modified Core: 487 | Invasive Ratio: 74.9%)
Core spine files modified > 15 lines : 271
Top 10 Modified Core Hotspots:
   1202 lines (+1189/-13)  internal/service/chat_channel.go
    897 lines (+631/-266)  web/src/components/floating-chat-widget.tsx
    668 lines (+631/-37)  internal/syncer/connector/github.go
    617 lines (+579/-38)  internal/channels/telegram.go
    560 lines (+558/-2)  web/src/locales/vi.ts
    551 lines (+463/-88)  internal/agent/tool/crawler.go
    444 lines (+377/-67)  internal/syncer/connector/rest_api.go
    433 lines (+344/-89)  internal/service/chat_pipeline.go
    429 lines (+426/-3)  internal/ingestion/component/chunker/table_test.go
    426 lines (+11/-415)  web/src/pages/agents/agent-log-page.tsx

--- [6] STRATEGY RECOMMENDATION ---
Mode             : SELECTIVE_PATCH_BRANCH
Suggested Branch : patch/upstream-wave-20261230
  * Target upstream/main is moving development HEAD (586 commits since 43ee1ef65, 4 reverts, no newer stable release tag than 'v1.1.0').
  * Prefer selective P0/P1 cherry-pick branch + RFX-1 P0 isolation now, and schedule Full Merge when the next official release tag (e.g., v1.2.0) is cut.
=================================================================

internal/migration/v000*.go : v000001_remove_legacy_database_version.go, v000002_sync_log_identity.go
```

---

## Mục 2 — Trạng Thái Git, Lịch Sử Commit, Diff Numstat & Đối Soát Ranh Giới `RFX-1` (`SPEC.md §3.2`, `INV-2`, `INV-3`)

```text
=== git status --short (worktree autopilot/s7) ===
?? _bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-live-docker-m2-and-return-evidence-plan.md

=== git status --short (main repo D:\PROJECTS\RagFlowMaster) ===
<clean - 0 modified/untracked files>

=== git log --oneline 92efb6251..HEAD ===
9940f511f chore(pack-1b): mark ticket 4 done and record note for 7
e3866c873 merge: ticket 4 (autopilot/s4) mode5 budget and local-ai-hub faults
8565ac514 feat(pack1b-s4): lower Mode 5 default token budget to 64k and add CONTRACT-01 MCP fault mocks to local-ai-hub
245a967cd chore(pack-1b): mark tickets 5, 6 done and record note for 7
c3f3cffe7 merge: ticket 5 patch A (autopilot/s5) preserve unavailable keyword in 401 fallback
cbb466551 fix(mcp): include 'unavailable' wording in dynamic 401 fallback text (PACK-1B S5)
c1e401ec9 merge: ticket 6 (autopilot/s6) frontend auth bridge and wildcard origin
e451ec259 feat(pack-1b/s6): reactive frontend MCP auth bridge, wildcard origin matcher (500 cap) and AI-RETRO-02
2a8590687 merge: ticket 5 (autopilot/s5) MCP graceful fallback and 401 SSE
77313e556 feat(mcp): add graceful fallback, 401 SSE signals, T0 cache bypass and local http gate (PACK-1B S5)
2f8c1a3f4 chore(pack-1b): mark tickets 1, 2, 3 done and record notes for 5, 6, 7
38efa7b6f merge: ticket 3 (autopilot/s3) gateway rate limit and wildcard origin
9c8936d31 merge: ticket 1 (autopilot/s1) agent enforced doc scope lock
f3b47b372 fix(gateway): replace widget_auth_config wholesale in PatchChat mergeJSONMap (review round 1)
45594b8c3 merge: ticket 2 (autopilot/s2) external document upsert API
84c7cbcea fix(scope): isolate server-enforced agent doc scope lock in internal/ext/scope (PACK-1B S1)
25638d0f6 feat(pack-1b): add idempotent UPSERT_API PUT/DELETE endpoints in internal/ext/sync
7001cbffb feat(gateway): add public completion rate limit 429 and wildcard origin *.qltn.vn parity (PACK-1B S3)

=== git diff --numstat 92efb6251..HEAD ===
164	0	_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-agent-enforced-doc-scope-lock-plan.md
177	0	_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-external-document-upsert-api-plan.md
168	0	_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-frontend-auth-bridge-and-wildcard-origin-plan.md
1	0	_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-frontend-auth-bridge-and-wildcard-origin.md
165	0	_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-gateway-ratelimit-and-wildcard-origin-plan.md
3	0	_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-live-docker-m2-and-return-evidence.md
186	0	_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-mcp-graceful-fallback-and-401-sse-plan.md
1	0	_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-mcp-graceful-fallback-and-401-sse.md
145	0	_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-mode5-budget-and-local-ai-hub-faults-plan.md
3	20	internal/agent/tool/mcp.go
176	11	internal/agent/tool/mcp_test.go
2	5	internal/common/environments.go
7	57	internal/entity/widget_auth.go
87	0	internal/entity/widget_auth_test.go
350	0	internal/ext/gateway/origin.go
176	0	internal/ext/gateway/origin_test.go
338	0	internal/ext/gateway/ratelimit.go
430	0	internal/ext/gateway/ratelimit_test.go
244	0	internal/ext/mcp/fallback.go
286	0	internal/ext/mcp/fallback_test.go
96	0	internal/ext/mcp/signal.go
586	0	internal/ext/scope/agent_scope.go
587	0	internal/ext/scope/agent_scope_test.go
147	0	internal/ext/sync/handler.go
553	0	internal/ext/sync/handler_test.go
419	0	internal/ext/sync/models.go
569	0	internal/ext/sync/service.go
1258	0	internal/ext/sync/service_test.go
14	3	internal/handler/bot.go
448	0	internal/handler/bot_origin_test.go
180	4	internal/mcp/client/auth_policy.go
272	0	internal/mcp/client/auth_test.go
6	4	internal/mcp/client/mcp_call.go
19	8	internal/mcp/client/mcp_client.go
12	6	internal/router/cors.go
127	0	internal/router/cors_test.go
4	0	internal/router/custom_routes.go
64	13	internal/router/custom_routes_boundary_test.go
35	4	internal/router/custom_routes_test.go
4	3	internal/router/router.go
14	76	internal/service/agent.go
500	0	internal/service/agent_scope_lock_test.go
24	8	internal/service/agent_tool_history_test.go
265	0	internal/service/agentic_budget_test.go
6	2	internal/service/agentic_pipeline.go
106	0	internal/service/bot_custom.go
4	1	internal/service/chat.go
4	0	internal/service/chat_pipeline.go
403	0	internal/service/chat_pipeline_t0_auth_test.go
461	0	internal/service/document/external_upsert_custom.go
260	49	tools/local-ai-hub/main.go
507	0	tools/local-ai-hub/main_test.go
49	1	web/src/components/embed-dialog/__tests__/index.test.tsx
10	64	web/src/components/embed-dialog/index.tsx
39	2	web/src/ext/__tests__/ext-seam-boundary.test.ts
382	0	web/src/ext/__tests__/mcp-auth-bridge.test.ts
228	0	web/src/ext/__tests__/origin-matcher.test.ts
3	0	web/src/ext/index.ts
509	0	web/src/ext/mcp-auth-bridge.ts
769	0	web/src/ext/origin-matcher.ts
201	0	web/src/hooks/__tests__/use-dynamic-mcp-auth-bridge.test.ts
216	96	web/src/hooks/use-dynamic-mcp-auth-bridge.ts
9	0	web/src/hooks/use-send-message.ts
7	1	web/src/pages/agent/chat/use-send-agent-message.ts
14	6	web/src/pages/agent/hooks/use-send-shared-message.ts

=== Forbidden files diff check (92efb6251..HEAD) ===
<0 lines modified>
```

> **Giải trình ranh giới `RFX-1` trên bảng numstat:**
> - **100% tệp xương sống upstream** đều thêm mới `<= 14` dòng hook (`internal/agent/tool/mcp.go` `+3/-20`, `internal/common/environments.go` `+2/-5`, `internal/entity/widget_auth.go` `+7/-57`, `internal/handler/bot.go` `+14/-3`, `internal/mcp/client/mcp_call.go` `+6/-4`, `internal/router/cors.go` `+12/-6`, `internal/router/router.go` `+4/-3`, `internal/service/agent.go` `+14/-76`, `internal/service/agentic_pipeline.go` `+6/-2`, `internal/service/chat.go` `+4/-1`, `internal/service/chat_pipeline.go` `+4/-0`, `web/src/components/embed-dialog/index.tsx` `+10/-64`, `web/src/hooks/use-send-message.ts` `+9/-0`, `web/src/pages/agent/chat/use-send-agent-message.ts` `+7/-1`, `web/src/pages/agent/hooks/use-send-shared-message.ts` `+14/-6`).
> - Các tệp `internal/mcp/client/auth_policy.go` (`+180/-4`), `web/src/hooks/use-dynamic-mcp-auth-bridge.ts` (`+216/-96`) và `tools/local-ai-hub/main.go` (`+260/-49`) là tệp custom nội bộ của fork (không có trên `upstream/main`). `internal/mcp/client/mcp_client.go` (`+19/-8`) chỉ cập nhật giới hạn đọc body lỗi HTTP `4096` bytes theo phê duyệt S5.
> - **0 dòng sửa** trên mọi tệp cấm: `web/src/components/floating-chat-widget.tsx`, `internal/ext/schema/ensure.go`, `internal/ext/schema/models.go`, `internal/migration/v000*.go`, `portainer-stack.yaml`, `portainer.env`, `docker/docker-compose.local-ai-hub.yml`.

---

## Mục 3 — Kiểm Thử Full Go CGO, `local-ai-hub`, `--help` & Frontend (`SPEC.md §3.3`, `OKR-3`)

### 3.1 Full Go CGO Unit Suite (`./build.sh --test ./internal/...` trong `ragflow-go-builder:wave6`)

Tóm tắt kết quả: **`161/161` unique packages PASS (`163` dòng `ok` gồm lượt chạy native CGO, `0` FAIL)**.

```text
EXIT=0
ok  	ragflow/internal/admin	1.475s
ok  	ragflow/internal/agent/audio	0.068s
ok  	ragflow/internal/agent/canvas	2.565s
ok  	ragflow/internal/agent/chat	0.299s
ok  	ragflow/internal/agent/component	5.811s
ok  	ragflow/internal/agent/component/io	0.124s
ok  	ragflow/internal/agent/dsl	0.037s
ok  	ragflow/internal/agent/retrievalbridge	0.122s
ok  	ragflow/internal/agent/runlog	0.035s
ok  	ragflow/internal/agent/runtime	0.178s
ok  	ragflow/internal/agent/sandbox	1.567s
ok  	ragflow/internal/agent/tool	1.708s
ok  	ragflow/internal/agent/workflowx	0.233s
ok  	ragflow/internal/agentic_rag	6.625s
ok  	ragflow/internal/agentic_rag/decisionhead	0.036s
ok  	ragflow/internal/channels	8.041s
ok  	ragflow/internal/cli	0.092s
ok  	ragflow/internal/cli/filesystem	0.013s
ok  	ragflow/internal/cli/filesystem/skill_hub/security	0.008s
ok  	ragflow/internal/cli/filesystem/skill_hub/source	0.006s
ok  	ragflow/internal/cli/utils	0.002s
ok  	ragflow/internal/common	0.234s
ok  	ragflow/internal/compliance	0.007s
ok  	ragflow/internal/dao	4.640s
ok  	ragflow/internal/dao/transaction	0.017s
ok  	ragflow/internal/deepdoc/native	0.014s
ok  	ragflow/internal/deepdoc/native/croptest	0.017s
ok  	ragflow/internal/deepdoc/parser/image	0.028s
ok  	ragflow/internal/deepdoc/parser/office	0.016s
ok  	ragflow/internal/deepdoc/parser/pdf	0.618s
ok  	ragflow/internal/deepdoc/parser/pdf/inference/native_analyzer	0.012s
ok  	ragflow/internal/deepdoc/parser/pdf/layout	1.451s
ok  	ragflow/internal/deepdoc/parser/pdf/pdfium	0.044s
ok  	ragflow/internal/deepdoc/parser/pdf/pdfoxide	0.056s
ok  	ragflow/internal/deepdoc/parser/pdf/safereader	0.041s
ok  	ragflow/internal/deepdoc/parser/pdf/table	0.830s
ok  	ragflow/internal/deepdoc/parser/pdf/tool	0.069s
ok  	ragflow/internal/deepdoc/parser/pdf/type	0.003s
ok  	ragflow/internal/deepdoc/parser/pdf/util	7.074s
ok  	ragflow/internal/deepdoc/parser/type	0.724s
ok  	ragflow/internal/engine	0.036s
ok  	ragflow/internal/engine/elasticsearch	12.200s
ok  	ragflow/internal/engine/infinity	0.218s
ok  	ragflow/internal/engine/internal/esoscommon	0.019s
ok  	ragflow/internal/engine/kvrocks	1.538s
ok  	ragflow/internal/engine/metafilter	0.013s
ok  	ragflow/internal/engine/nats	5.092s
ok  	ragflow/internal/engine/oceanbase	0.037s
ok  	ragflow/internal/engine/opengauss	2.019s
ok  	ragflow/internal/engine/opensearch	12.173s
ok  	ragflow/internal/engine/serenedb	0.148s
ok  	ragflow/internal/engine/types	0.013s
ok  	ragflow/internal/engine/vastbase	0.058s
ok  	ragflow/internal/entity	0.030s
ok  	ragflow/internal/entity/models	35.786s
ok  	ragflow/internal/ext/gateway	1.542s
ok  	ragflow/internal/ext/mcp	0.029s
ok  	ragflow/internal/ext/schema	2.664s
ok  	ragflow/internal/ext/scope	0.009s
ok  	ragflow/internal/ext/sync	0.424s
ok  	ragflow/internal/handler	4.548s
ok  	ragflow/internal/handler/components_testpkg	0.138s
ok  	ragflow/internal/harness	0.062s
ok  	ragflow/internal/harness/core	20.423s
ok  	ragflow/internal/harness/core/evals	0.019s
ok  	ragflow/internal/harness/core/evals/coding	0.013s
ok  	ragflow/internal/harness/core/middlewares/dynamictool/toolsearch	0.006s
ok  	ragflow/internal/harness/core/middlewares/filesystem	0.006s
ok  	ragflow/internal/harness/core/middlewares/patchtoolcalls	0.010s
ok  	ragflow/internal/harness/core/middlewares/plantask	0.007s
ok  	ragflow/internal/harness/core/middlewares/reduction	0.009s
ok  	ragflow/internal/harness/core/middlewares/skill	0.006s
ok  	ragflow/internal/harness/core/middlewares/subagent	0.521s
ok  	ragflow/internal/harness/core/middlewares/summarization	0.009s
ok  	ragflow/internal/harness/core/middlewares/telemetry	0.006s
ok  	ragflow/internal/harness/core/prebuilt/coding	0.009s
ok  	ragflow/internal/harness/core/prebuilt/deep	0.006s
ok  	ragflow/internal/harness/core/prebuilt/planexecute	0.007s
ok  	ragflow/internal/harness/core/prebuilt/supervisor	0.008s
ok  	ragflow/internal/harness/core/profile	0.008s
ok  	ragflow/internal/harness/core/profile/providers	0.014s
ok  	ragflow/internal/harness/events	0.072s
ok  	ragflow/internal/harness/graph/channels	0.008s
ok  	ragflow/internal/harness/graph/checkpoint	0.169s
ok  	ragflow/internal/harness/graph/errors	0.006s
ok  	ragflow/internal/harness/graph/graph	3.787s
ok  	ragflow/internal/harness/graph/interrupt	0.010s
ok  	ragflow/internal/harness/graph/managed	0.011s
ok  	ragflow/internal/harness/graph/pregel	15.786s
ok  	ragflow/internal/harness/graph/runnable	0.006s
ok  	ragflow/internal/harness/graph/store	0.250s
ok  	ragflow/internal/harness/graph/task	0.500s
ok  	ragflow/internal/harness/graph/types	0.122s
ok  	ragflow/internal/harness/metrics	0.003s
ok  	ragflow/internal/harness/prebuilt	0.006s
ok  	ragflow/internal/harness/replay	0.010s
ok  	ragflow/internal/ingestion	0.039s
ok  	ragflow/internal/ingestion/chunkcache	0.015s
ok  	ragflow/internal/ingestion/compilation/extractor	0.007s
ok  	ragflow/internal/ingestion/component	40.878s
ok  	ragflow/internal/ingestion/component/chunker	3.341s
ok  	ragflow/internal/ingestion/component/globals	0.016s
ok  	ragflow/internal/ingestion/component/knowledge_compiler	0.188s
ok  	ragflow/internal/ingestion/component/knowledge_compiler/common	0.111s
ok  	ragflow/internal/ingestion/component/knowledge_compiler/golden	0.040s
ok  	ragflow/internal/ingestion/component/knowledge_compiler/mindmap	0.014s
ok  	ragflow/internal/ingestion/component/knowledge_compiler/structure	0.169s
ok  	ragflow/internal/ingestion/component/knowledge_compiler/tree	7.250s
ok  	ragflow/internal/ingestion/component/knowledge_compiler/wiki	0.188s
ok  	ragflow/internal/ingestion/component/progress	0.072s
ok  	ragflow/internal/ingestion/component/schema	0.104s
ok  	ragflow/internal/ingestion/knowledge_compile	6.437s
ok  	ragflow/internal/ingestion/mediacache	0.081s
ok  	ragflow/internal/ingestion/pipeline	0.626s
ok  	ragflow/internal/ingestion/registry	0.106s
ok  	ragflow/internal/ingestion/service	7.570s
ok  	ragflow/internal/ingestion/task	7.363s
ok  	ragflow/internal/ingestion/task/indexdoc	0.041s
ok  	ragflow/internal/ingestion/task/tool	0.057s
ok  	ragflow/internal/ingestion/wire	0.043s
ok  	ragflow/internal/mcp	0.347s
ok  	ragflow/internal/mcp/client	0.479s
ok  	ragflow/internal/migration	4.413s
ok  	ragflow/internal/observability	0.009s
ok  	ragflow/internal/parser/charset	0.005s
ok  	ragflow/internal/parser/chunk	0.007s
ok  	ragflow/internal/parser/media	0.037s
ok  	ragflow/internal/parser/parser	14.827s
ok  	ragflow/internal/parser/splitter	0.045s
ok  	ragflow/internal/parser/tableutil	0.330s
ok  	ragflow/internal/permission	0.548s
ok  	ragflow/internal/permission/response	0.011s
ok  	ragflow/internal/rag/prompts	0.005s
ok  	ragflow/internal/router	0.183s
ok  	ragflow/internal/server	0.028s
ok  	ragflow/internal/server/api	0.136s
ok  	ragflow/internal/server/bootstrap	0.177s
ok  	ragflow/internal/server/chatter	0.060s
ok  	ragflow/internal/server/config	0.011s
ok  	ragflow/internal/server/deepdoc	0.105s
ok  	ragflow/internal/service	25.715s
ok  	ragflow/internal/service/chunk	2.776s
ok  	ragflow/internal/service/chunkversion	0.030s
ok  	ragflow/internal/service/dataset	9.906s
ok  	ragflow/internal/service/datasetartifact	0.536s
ok  	ragflow/internal/service/datasetversion	0.021s
ok  	ragflow/internal/service/document	14.446s
ok  	ragflow/internal/service/file	1.266s
ok  	ragflow/internal/service/graph	0.125s
ok  	ragflow/internal/service/ingestprogress	0.014s
ok  	ragflow/internal/service/nav	0.008s
ok  	ragflow/internal/service/nlp	0.623s
ok  	ragflow/internal/service/wikisearch	0.065s
ok  	ragflow/internal/service/youcom	0.006s
ok  	ragflow/internal/storage	36.292s
ok  	ragflow/internal/syncer	9.763s
ok  	ragflow/internal/syncer/connector	1.738s
ok  	ragflow/internal/tokenizer	2.414s
ok  	ragflow/internal/utility	0.242s
ok  	ragflow/internal/utility/modelcontext	0.149s
ok  	ragflow/internal/utility/sqllex	0.003s
ok  	ragflow/internal/deepdoc/native	0.005s
ok  	ragflow/internal/deepdoc/native/croptest	0.005s
```

### 3.2 `tools/local-ai-hub` Unit Suite (`go test -v ./...`)

```text
EXIT=0
=== RUN   TestDefaultMCPAndRerankPreservedForGate09
--- PASS: TestDefaultMCPAndRerankPreservedForGate09 (0.00s)
=== RUN   TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault
=== RUN   TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/expired-token
=== RUN   TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/mock-expired-prefix
=== RUN   TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/revoked-token
=== RUN   TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/mock-revoked-prefix
=== RUN   TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/forbidden-token
=== RUN   TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/mock-forbidden-prefix
=== RUN   TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/rate-limited-token
=== RUN   TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/unavailable-token
=== RUN   TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/timeout-token
--- PASS: TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault (0.03s)
    --- PASS: TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/expired-token (0.00s)
    --- PASS: TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/mock-expired-prefix (0.00s)
    --- PASS: TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/revoked-token (0.00s)
    --- PASS: TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/mock-revoked-prefix (0.00s)
    --- PASS: TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/forbidden-token (0.00s)
    --- PASS: TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/mock-forbidden-prefix (0.00s)
    --- PASS: TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/rate-limited-token (0.00s)
    --- PASS: TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/unavailable-token (0.00s)
    --- PASS: TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault/timeout-token (0.03s)
=== RUN   TestMCPFaultTriggerBAndC_QueryRouteHeaderPhasesAndToolError
--- PASS: TestMCPFaultTriggerBAndC_QueryRouteHeaderPhasesAndToolError (0.00s)
=== RUN   TestMCPFaultTimeout12s_ContextAwareCancellation
--- PASS: TestMCPFaultTimeout12s_ContextAwareCancellation (0.06s)
PASS
ok  	local-ai-hub	0.103s
?   	local-ai-hub/cmd/seed-local-uat	[no test files]
```

### 3.3 Production Docker Build (`dungnt118/freepbx:ragflow`, `NEED_MIRROR=0`) & `/ragflow/bin/ragflow_server --help`

#### 3.3.1 Đuôi log build `dungnt118/freepbx:ragflow`
```text
EXIT=0
#36 65.12 dist/chunk/js/jsoneditor-CfvUi6QX.js                                         1,060.07 kB │ gzip: 299.92 kB
#36 65.12 dist/chunk/js/antv-QliAT7T0.js                                               1,123.03 kB │ gzip: 333.29 kB
#36 65.12 dist/chunk/js/mermaid-Bb7JHL1x.js                                            1,514.91 kB │ gzip: 402.15 kB
#36 65.12 dist/chunk/js/@js-preview-CB3fj8_M.js                                        1,689.98 kB │ gzip: 505.54 kB
#36 65.12 
#36 65.12  WARN 
#36 65.12 (!) Some chunks are larger than 1000 kB after minification. Consider:
#36 65.12 - Using dynamic import() to code-split the application
#36 65.12 - Use build.rollupOptions.output.manualChunks to improve chunking: https://rollupjs.org/configuration-options/#output-manualchunks
#36 65.12 - Adjust chunk size limit for this warning via build.chunkSizeWarningLimit.
#36 65.12 
#36 65.89 [vite-plugin-static-copy] Copied 4 items.
#36 65.89 ✓ built in 1m 5s
#36 DONE 67.1s
System.Management.Automation.RemoteException
#49 [web-builder 7/7] RUN --mount=type=bind,source=.git,target=/ragflow/.git     version_info=$(git describe --tags --match=v* --first-parent --always) &&     echo "$version_info" > /ragflow/VERSION
#49 DONE 0.3s
System.Management.Automation.RemoteException
#50 [production 13/14] COPY --from=web-builder /ragflow/web/dist /ragflow/web/dist
#50 DONE 0.4s
System.Management.Automation.RemoteException
#51 [production 14/14] COPY --from=web-builder /ragflow/VERSION /ragflow/VERSION
#51 DONE 0.0s
System.Management.Automation.RemoteException
#52 exporting to image
#52 exporting layers
#52 exporting layers 10.3s done
#52 exporting manifest sha256:a32c2b6313320859e140954f30c1e53e0e0f979e8bb1280727a53a077f6db911 0.0s done
#52 exporting config sha256:284a4cdfe428e2263f72e3c525aa782d12e5638904417459fbc690efce9f7427 0.0s done
#52 exporting attestation manifest sha256:53ba0c2f8d57ea526c0145eed9d813397b3698acdd520faf455e3dd83a124e79 0.0s done
#52 exporting manifest list sha256:7c4fcc5a18957a5e0a30ac9b0f8723020cc5a6db09088eebeb98a2c4b2d5e04f 0.0s done
#52 naming to docker.io/dungnt118/freepbx:ragflow done
#52 unpacking to docker.io/dungnt118/freepbx:ragflow
#52 unpacking to docker.io/dungnt118/freepbx:ragflow 3.5s done
#52 DONE 13.9s
System.Management.Automation.RemoteException
 [33m1 warning found (use docker --debug to expand):
[0m - SecretsUsedInArgOrEnv: Do not use ARG or ENV instructions for sensitive data (ARG "GITEE_TOKEN") (line 24)
System.Management.Automation.RemoteException
View build details: docker-desktop://dashboard/build/desktop-linux/desktop-linux/bjeaq9ktbtl8y9vfogwkehj14
```

#### 3.3.2 Output nguyên văn `docker run --rm --entrypoint /ragflow/bin/ragflow_server dungnt118/freepbx:ragflow --help`
```text
EXIT=0
Usage: /ragflow/bin/ragflow_server [OPTIONS]
System.Management.Automation.RemoteException
RAGFlow Server - runs admin, API, ingestor, syncer and chatter in one process by default.
Default startup runs database migrations and initializes the superuser automatically.
Default ports: admin 9381, API 9380.
System.Management.Automation.RemoteException
Select at most one mode:
  --admin            	Run only the admin server and initialize the superuser
  --api              	Run only the API server
  --ingestor         	Run only the ingestion worker
  --syncer           	Run only the file syncer
  --chatter          	Run only the chat-channel service
  --migrate          	Run database migrations and exit
Run --migrate before starting individual services.
System.Management.Automation.RemoteException
  -f, --config string	Path to configuration file
  --data-dir string  	Data directory for in-process backends (desktop build only)
  --ui               	Serve the bundled web UI on a loopback port (desktop build only)
  --ui-ready-file string	Publish the UI URL to this file for the window shell
  -v, --version      	Print version information and exit
  --log-level string 	Log level: debug, info, warn, error (default: warn)
  --port int         	HTTP port: API by default, admin with --admin (1-65535)
  --profile          	Enable pprof server
  -h, --help         	Show this help message and exit
```

### 3.4 Frontend Verification (`web/` — diff-scoped `oxfmt`, `oxlint`, `tsc`, targeted Jest & full `npm run build`)

#### 3.4.1 `npx oxfmt --check` (13 tệp `PACK-1B`)
```text
EXIT=0
Checking formatting...

All matched files use the correct format.
Finished in 4ms on 13 files using 24 threads.
```

#### 3.4.2 `npx oxlint` (13 tệp `PACK-1B`)
```text
EXIT=0

  ! react(preserve-manual-memoization): Existing memoization could not be preserved
     ,-[src/pages/agent/hooks/use-send-shared-message.ts:166:5]
 160 |       } else {
 161 |         setParams(params);
     :         ^^^^|^^^^
     :             `-- This dependency is inferred here
 162 |       }
 163 | 
 164 |       hideParameterDialog();
 165 |     },
 166 |     [hideParameterDialog, isTaskMode, ret, turn],
     :     ^^^^^^^^^^^^^^^^^^^^^^|^^^^^^^^^^^^^^^^^^^^^
     :                           `-- This dependency list does not match the dependencies inferred from the callback
 167 |   );
     `----
  help: React Compiler has skipped optimizing this component because the existing manual memoization could not be preserved. The inferred dependencies did not match the manually specified dependencies, which could cause the value to change more or less frequently than expected. The inferred dependency was `setParams`, but the source dependencies were [hideParameterDialog, isTaskMode, ret,
        turn]. Inferred different dependency than source
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/preserve-manual-memoization

  ! react(refs): Cannot access refs during render
     ,-[src/pages/agent/hooks/use-send-shared-message.ts:109:17]
 108 |   const onClearAuthRef = useRef(onClearAuth);
 109 |   onClearAuthRef.current = onClearAuth;
     :   ^^^^^^^|^^^^^^^^^^|^^^
     :          |          `-- Cannot update ref value during render
     :          `-- This value is a ref
 110 |   const handleBridgeClear = useCallback(() => {
     `----
  help: React refs are values that are not needed for rendering. Refs should only be accessed outside of render, such as in event handlers or effects. Accessing a ref value (the `current` property) during render can cause your component not to update as expected
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/refs

  ! react(refs): Cannot access refs during render
     ,-[src/pages/agent/hooks/use-send-shared-message.ts:148:15]
 147 | 
 148 |   hardResetRef.current = hardResetForLogout;
     :   ^^^^^^|^^^^^^^^^|^^^
     :         |         `-- Cannot update ref value during render
     :         `-- This value is a ref
 149 |   turn.bindRuntime({ enabled: dynamicAuthEnabled, ...auth, ...ret });
     `----
  help: React refs are values that are not needed for rendering. Refs should only be accessed outside of render, such as in event handlers or effects. Accessing a ref value (the `current` property) during render can cause your component not to update as expected
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/refs

  ! react(set-state-in-effect): Calling setState synchronously within an effect can trigger cascading renders
     ,-[src/pages/agent/hooks/use-send-shared-message.ts:193:7]
 175 | 
 176 |   useEffect(() => {
     :   ^^^^|^^^^
     :       `-- This is the containing effect
 177 |     if (
 178 |       !configLoaded ||
 179 |       !isTaskMode ||
 180 |       !isEmpty(inputsData?.inputs) ||
 181 |       sendedTaskMessage.current
 182 |     ) {
 183 |       return;
 184 |     }
 185 | 
 186 |     const isInIframe =
 187 |       typeof window !== 'undefined' &&
 188 |       Boolean(window.parent) &&
 189 |       window.parent !== window;
 190 | 
 191 |     if (!isInIframe || !dynamicAuthEnabled || hasAuth) {
 192 |       sendedTaskMessage.current = true;
 193 |       ok([]);
     :       ^|
     :        `-- Avoid calling setState() directly within an effect
 194 |       return;
     `----
  help: Effects should synchronize React with external systems. Calling setState synchronously inside an effect starts another render and is usually unnecessary. Derive the value during render, initialize state directly, or update it from the event that caused the change. Use an effect only when synchronizing with an external system.
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/set-state-in-effect

  ! react(refs): Cannot access refs during render
    ,-[src/hooks/use-dynamic-mcp-auth-bridge.ts:88:13]
 87 | 
 88 |   enabledRef.current = enabled;
    :   ^^^^^|^^^^^^^^|^^^
    :        |        `-- Cannot update ref value during render
    :        `-- This value is a ref
 89 |   configLoadedRef.current = configLoaded;
    `----
  help: React refs are values that are not needed for rendering. Refs should only be accessed outside of render, such as in event handlers or effects. Accessing a ref value (the `current` property) during render can cause your component not to update as expected
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/refs

  ! react(refs): Cannot access refs during render
    ,-[src/hooks/use-dynamic-mcp-auth-bridge.ts:89:18]
 88 |   enabledRef.current = enabled;
 89 |   configLoadedRef.current = configLoaded;
    :   ^^^^^^^|^^^^^^^^^^^|^^^
    :          |           `-- Cannot update ref value during render
    :          `-- This value is a ref
 90 |   allowedOriginsRef.current = allowedParentOrigins;
    `----
  help: React refs are values that are not needed for rendering. Refs should only be accessed outside of render, such as in event handlers or effects. Accessing a ref value (the `current` property) during render can cause your component not to update as expected
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/refs

  ! react(refs): Cannot access refs during render
    ,-[src/hooks/use-dynamic-mcp-auth-bridge.ts:90:20]
 89 |   configLoadedRef.current = configLoaded;
 90 |   allowedOriginsRef.current = allowedParentOrigins;
    :   ^^^^^^^^|^^^^^^^^^^^^|^^^
    :           |            `-- Cannot update ref value during render
    :           `-- This value is a ref
 91 |   onClearAuthRef.current = onClearAuth;
    `----
  help: React refs are values that are not needed for rendering. Refs should only be accessed outside of render, such as in event handlers or effects. Accessing a ref value (the `current` property) during render can cause your component not to update as expected
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/refs

  ! react(refs): Cannot access refs during render
    ,-[src/hooks/use-dynamic-mcp-auth-bridge.ts:91:17]
 90 |   allowedOriginsRef.current = allowedParentOrigins;
 91 |   onClearAuthRef.current = onClearAuth;
    :   ^^^^^^^|^^^^^^^^^^|^^^
    :          |          `-- Cannot update ref value during render
    :          `-- This value is a ref
 92 | 
    `----
  help: React refs are values that are not needed for rendering. Refs should only be accessed outside of render, such as in event handlers or effects. Accessing a ref value (the `current` property) during render can cause your component not to update as expected
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/refs

  ! react(set-state-in-effect): Calling setState synchronously within an effect can trigger cascading renders
     ,-[src/hooks/use-dynamic-mcp-auth-bridge.ts:268:7]
 260 |   // Replay buffered frame and announce READY once configLoaded flips true and bridge is enabled.
 261 |   useEffect(() => {
     :   ^^^^|^^^^
     :       `-- This is the containing effect
 262 |     if (!configLoaded) {
 263 |       return;
 264 |     }
 265 |     if (!enabled) {
 266 |       pendingFrameRef.current = null;
 267 |       coordinatorRef.current.clearToken();
 268 |       setHasAuth(false);
     :       ^^^^^|^^^^
     :            `-- Avoid calling setState() directly within an effect
 269 |       return;
     `----
  help: Effects should synchronize React with external systems. Calling setState synchronously inside an effect starts another render and is usually unnecessary. Derive the value during render, initialize state directly, or update it from the event that caused the change. Use an effect only when synchronizing with an external system.
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/set-state-in-effect

  ! react(set-state-in-effect): Calling setState synchronously within an effect can trigger cascading renders
     ,-[src/pages/agent/chat/use-send-agent-message.ts:174:7]
 168 | 
 169 |   useEffect(() => {
     :   ^^^^|^^^^
     :       `-- This is the containing effect
 170 |     const messageEndEvent = answerList.find(
 171 |       (x) => x.event === MessageEventType.MessageEnd,
 172 |     );
 173 |     if (messageEndEvent) {
 174 |       setMessageEndEventList((list) => {
     :       ^^^^^^^^^^^|^^^^^^^^^^
     :                  `-- Avoid calling setState() directly within an effect
 175 |         const nextList = [...list];
     `----
  help: Effects should synchronize React with external systems. Calling setState synchronously inside an effect starts another render and is usually unnecessary. Derive the value during render, initialize state directly, or update it from the event that caused the change. Use an effect only when synchronizing with an external system.
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/set-state-in-effect

  ! react(set-state-in-effect): Calling setState synchronously within an effect can trigger cascading renders
     ,-[src/pages/agent/chat/use-send-agent-message.ts:640:7]
 637 | 
 638 |   useEffect(() => {
     :   ^^^^|^^^^
     :       `-- This is the containing effect
 639 |     if (firstAnswer?.session_id) {
 640 |       setSessionId(firstAnswer.session_id);
     :       ^^^^^^|^^^^^
     :             `-- Avoid calling setState() directly within an effect
 641 |     }
     `----
  help: Effects should synchronize React with external systems. Calling setState synchronously inside an effect starts another render and is usually unnecessary. Derive the value during render, initialize state directly, or update it from the event that caused the change. Use an effect only when synchronizing with an external system.
  note: React Compiler skipped optimizing this component or hook. Additional guidance: https://react.dev/reference/eslint-plugin-react-hooks/lints/set-state-in-effect

  ! eslint(no-console): Unexpected console statement.
     ,-[src/pages/agent/chat/use-send-agent-message.ts:420:9]
 419 |       } catch (error) {
 420 |         console.log('🚀 ~ useSendAgentMessage ~ error:', error);
     :         ^^^^^^^^^^^
 421 |       }
     `----
  help: Supported methods are: warn, error.

  ! eslint(no-console): Unexpected console statement.
     ,-[src/hooks/use-send-message.ts:239:15]
 238 |             if (done) {
 239 |               console.log('agent chat sse reader done');
     :               ^^^^^^^^^^^
 240 |               break;
     `----
  help: Supported methods are: warn, error.

  ! eslint(no-console): Unexpected console statement.
     ,-[src/hooks/use-send-message.ts:259:17]
 258 |               if (payload === '[DONE]') {
 259 |                 console.log('agent chat sse done sentinel');
     :                 ^^^^^^^^^^^
 260 |                 break;
     `----
  help: Supported methods are: warn, error.

  ! eslint(no-console): Unexpected console statement.
     ,-[src/hooks/use-send-message.ts:263:15]
 262 |               const val = normalizeAgentEvent(JSON.parse(payload));
 263 |               console.log('agent chat sse event', val);
     :               ^^^^^^^^^^^
 264 |               if (
     `----
  help: Supported methods are: warn, error.

  ! eslint(no-console): Unexpected console statement.
     ,-[src/hooks/use-send-message.ts:289:13]
 288 |           if (e instanceof DOMException && e.name === 'AbortError') {
 289 |             console.log('Request was aborted by user or logic.');
     :             ^^^^^^^^^^^
 290 |           } else {
     `----
  help: Supported methods are: warn, error.

Found 16 warnings and 0 errors.
Finished in 27ms on 13 files with 104 rules using 24 threads.
```

#### 3.4.3 `npx tsc --noEmit` (đối soát `0` lỗi trên 13 tệp `PACK-1B`, tách bạch `68` lỗi baseline tiền nhiệm)
```text
RAW_EXIT=2
TOTAL_BASELINE_TS_ERRORS=68
PACK1B_FILE_TS_ERRORS=0
```

#### 3.4.4 Targeted Jest Suites (`src/ext/__tests__/`, `use-dynamic-mcp-auth-bridge.test.ts`, `embed-dialog/__tests__/index.test.tsx` — gồm `AI-RETRO-02`)
```text
EXIT=0
PASS src/ext/__tests__/ext-alias.test.ts
  RFX-03 @/ext alias resolution
    √ resolves barrel and subpath imports through @/ext (8 ms)
    √ preserves @/ee resolution to src/ee-stub (1 ms)
PASS src/ext/__tests__/origin-matcher.test.ts
  origin-matcher (1:1 parity with internal/ext/gateway/origin.go)
    √ [GW-02] normalizes valid exact and single-label wildcard patterns (11 ms)
    √ [GW-02] rejects invalid wildcards, IPs, paths, queries, userinfo, and control chars (3 ms)
    √ [GW-02] enforces MaxAllowedParentOrigins = 500, rejects 501, and forbids mixing * (5 ms)
    √ [GW-03] matches single-label subdomains case-insensitively and rejects negative matrix (3 ms)
    √ [GW-03] never emits wildcard patterns in safe postMessage targets (1 ms)
PASS src/hooks/__tests__/use-dynamic-mcp-auth-bridge.test.ts
  use-dynamic-mcp-auth-bridge helpers
    √ allows all origins when allowlist is empty per DEC-03 (9 ms)
    √ validates dynamic auth header bounds and rejects control chars (1 ms)
    √ exposes exact postMessage v1 contract constants (1 ms)
    √ buffers onload SET_AUTH, emits protocolVersion: 1, ignores self-window standalone messages, and wipes on CLEAR_AUTH (17 ms)
    √ [GW-03 & MCP-03 & MCP-05] pins wildcard subdomain origin, never passes wildcard pattern to postMessage, tracks expiresAt, and handles reactive refresh & SSE clear (5 ms)
  console.log
    agent chat sse event { error_code: 'TOKEN_EXPIRED', tool: 'qltn_debt' }

      at Object.send (src/hooks/use-send-message.ts:263:23)

  console.log
    agent chat sse event { error_code: 'CREDENTIAL_REVOKED', tool: 'qltn_debt' }

      at Object.send (src/hooks/use-send-message.ts:263:23)

  console.log
    agent chat sse event {
      event: 'message',
      message_id: 'm-1',
      session_id: 's-1',
      data: { content: 'KB fallback answer' }
    }

      at Object.send (src/hooks/use-send-message.ts:263:23)

  console.log
    agent chat sse done sentinel

      at Object.send (src/hooks/use-send-message.ts:259:25)

PASS src/ext/__tests__/mcp-auth-bridge.test.ts
  mcp-auth-bridge reactive refresh & SSE control plane
    √ exposes CONTRACT-01 message constants and parses SSE auth frames safely (10 ms)
    √ [MCP-05 (a) & (b)] waits up to 4s, aborts old stream, replays once after 200ms backoff, and blocks 2nd replay in same turn (3 ms)
    √ [MCP-05 (c)] keeps KB fallback untouched without aborting or replaying when refresh times out (> 4s) (1 ms)
    √ [MCP-03] wipes RAM token immediately on mcp_auth_cleared with zero retries and cancels in-flight wait (1 ms)
    √ drops trailing aborted assistant bubble without deleting user prompts or prologue (1 ms)
    √ keeps useSharedTurnAuthReplay return object referentially stable across re-renders (11 ms)
    √ [MCP-03 & MCP-05] forwards SSE event: mcp_auth_expired/mcp_auth_cleared from useSendMessageBySSE without polluting answerList (48 ms)
PASS src/ext/__tests__/ext-seam-boundary.test.ts
  RFX-03 @/ext cross-toolchain seam boundary
    √ [P0] resolves @/ee, @/ext, and @ aliases side-by-side without shadowing (8 ms)
    √ [P0] orders @/ee -> @/ext -> @ across Jest, TypeScript, Tailwind, Storybook, and Vite configs (AI-RETRO-02) (55 ms)
    √ [P1] confirms retired mobile-bottom-nav.tsx remains absent (REQ-06)
  console.warn
    Warning: Missing `Description` or `aria-describedby={undefined}` for {DialogContent}.

      32 |
      33 | const renderAgentEmbedDialog = (props: Record<string, unknown> = {}) =>
    > 34 |   render(
         |   ^
      35 |     <TooltipProvider>
      36 |       <EmbedDialog
      37 |         visible

      at node_modules/@radix-ui/react-dialog/src/Dialog.tsx:540:36
      at commitHookEffectListMount (node_modules/react-dom/cjs/react-dom.development.js:23189:26)
      at commitPassiveMountOnFiber (node_modules/react-dom/cjs/react-dom.development.js:24970:11)
      at commitPassiveMountEffects_complete (node_modules/react-dom/cjs/react-dom.development.js:24930:9)
      at commitPassiveMountEffects_begin (node_modules/react-dom/cjs/react-dom.development.js:24917:7)
      at commitPassiveMountEffects (node_modules/react-dom/cjs/react-dom.development.js:24905:3)
      at flushPassiveEffectsImpl (node_modules/react-dom/cjs/react-dom.development.js:27078:3)
      at flushPassiveEffects (node_modules/react-dom/cjs/react-dom.development.js:27023:14)
      at commitRootImpl (node_modules/react-dom/cjs/react-dom.development.js:26974:5)
      at commitRoot (node_modules/react-dom/cjs/react-dom.development.js:26721:5)
      at performSyncWorkOnRoot (node_modules/react-dom/cjs/react-dom.development.js:26156:3)
      at flushSyncCallbacks (node_modules/react-dom/cjs/react-dom.development.js:12042:22)
      at commitRootImpl (node_modules/react-dom/cjs/react-dom.development.js:26998:3)
      at commitRoot (node_modules/react-dom/cjs/react-dom.development.js:26721:5)
      at finishConcurrentRender (node_modules/react-dom/cjs/react-dom.development.js:26020:9)
      at performConcurrentWorkOnRoot (node_modules/react-dom/cjs/react-dom.development.js:25848:7)
      at flushActQueue (node_modules/react/cjs/react.development.js:2667:24)
      at act (node_modules/react/cjs/react.development.js:2582:11)
      at node_modules/@testing-library/react/dist/act-compat.js:47:25
      at renderRoot (node_modules/@testing-library/react/dist/pure.js:180:26)
      at render (node_modules/@testing-library/react/dist/pure.js:271:10)
      at render (src/components/embed-dialog/__tests__/index.test.tsx:34:3)
      at Object.renderAgentEmbedDialog (src/components/embed-dialog/__tests__/index.test.tsx:60:5)

  console.warn
    Warning: Missing `Description` or `aria-describedby={undefined}` for {DialogContent}.

      32 |
      33 | const renderAgentEmbedDialog = (props: Record<string, unknown> = {}) =>
    > 34 |   render(
         |   ^
      35 |     <TooltipProvider>
      36 |       <EmbedDialog
      37 |         visible

      at node_modules/@radix-ui/react-dialog/src/Dialog.tsx:540:36
      at commitHookEffectListMount (node_modules/react-dom/cjs/react-dom.development.js:23189:26)
      at commitPassiveMountOnFiber (node_modules/react-dom/cjs/react-dom.development.js:24970:11)
      at commitPassiveMountEffects_complete (node_modules/react-dom/cjs/react-dom.development.js:24930:9)
      at commitPassiveMountEffects_begin (node_modules/react-dom/cjs/react-dom.development.js:24917:7)
      at commitPassiveMountEffects (node_modules/react-dom/cjs/react-dom.development.js:24905:3)
      at flushPassiveEffectsImpl (node_modules/react-dom/cjs/react-dom.development.js:27078:3)
      at flushPassiveEffects (node_modules/react-dom/cjs/react-dom.development.js:27023:14)
      at commitRootImpl (node_modules/react-dom/cjs/react-dom.development.js:26974:5)
      at commitRoot (node_modules/react-dom/cjs/react-dom.development.js:26721:5)
      at performSyncWorkOnRoot (node_modules/react-dom/cjs/react-dom.development.js:26156:3)
      at flushSyncCallbacks (node_modules/react-dom/cjs/react-dom.development.js:12042:22)
      at commitRootImpl (node_modules/react-dom/cjs/react-dom.development.js:26998:3)
      at commitRoot (node_modules/react-dom/cjs/react-dom.development.js:26721:5)
      at finishConcurrentRender (node_modules/react-dom/cjs/react-dom.development.js:26020:9)
      at performConcurrentWorkOnRoot (node_modules/react-dom/cjs/react-dom.development.js:25848:7)
      at flushActQueue (node_modules/react/cjs/react.development.js:2667:24)
      at act (node_modules/react/cjs/react.development.js:2582:11)
      at node_modules/@testing-library/react/dist/act-compat.js:47:25
      at renderRoot (node_modules/@testing-library/react/dist/pure.js:180:26)
      at render (node_modules/@testing-library/react/dist/pure.js:271:10)
      at render (src/components/embed-dialog/__tests__/index.test.tsx:34:3)
      at Object.renderAgentEmbedDialog (src/components/embed-dialog/__tests__/index.test.tsx:83:5)

  console.warn
    Warning: Missing `Description` or `aria-describedby={undefined}` for {DialogContent}.

      32 |
      33 | const renderAgentEmbedDialog = (props: Record<string, unknown> = {}) =>
    > 34 |   render(
         |   ^
      35 |     <TooltipProvider>
      36 |       <EmbedDialog
      37 |         visible

      at node_modules/@radix-ui/react-dialog/src/Dialog.tsx:540:36
      at commitHookEffectListMount (node_modules/react-dom/cjs/react-dom.development.js:23189:26)
      at commitPassiveMountOnFiber (node_modules/react-dom/cjs/react-dom.development.js:24970:11)
      at commitPassiveMountEffects_complete (node_modules/react-dom/cjs/react-dom.development.js:24930:9)
      at commitPassiveMountEffects_begin (node_modules/react-dom/cjs/react-dom.development.js:24917:7)
      at commitPassiveMountEffects (node_modules/react-dom/cjs/react-dom.development.js:24905:3)
      at flushPassiveEffectsImpl (node_modules/react-dom/cjs/react-dom.development.js:27078:3)
      at flushPassiveEffects (node_modules/react-dom/cjs/react-dom.development.js:27023:14)
      at commitRootImpl (node_modules/react-dom/cjs/react-dom.development.js:26974:5)
      at commitRoot (node_modules/react-dom/cjs/react-dom.development.js:26721:5)
      at performSyncWorkOnRoot (node_modules/react-dom/cjs/react-dom.development.js:26156:3)
      at flushSyncCallbacks (node_modules/react-dom/cjs/react-dom.development.js:12042:22)
      at commitRootImpl (node_modules/react-dom/cjs/react-dom.development.js:26998:3)
      at commitRoot (node_modules/react-dom/cjs/react-dom.development.js:26721:5)
      at finishConcurrentRender (node_modules/react-dom/cjs/react-dom.development.js:26020:9)
      at performConcurrentWorkOnRoot (node_modules/react-dom/cjs/react-dom.development.js:25848:7)
      at flushActQueue (node_modules/react/cjs/react.development.js:2667:24)
      at act (node_modules/react/cjs/react.development.js:2582:11)
      at node_modules/@testing-library/react/dist/act-compat.js:47:25
      at renderRoot (node_modules/@testing-library/react/dist/pure.js:180:26)
      at render (node_modules/@testing-library/react/dist/pure.js:271:10)
      at render (src/components/embed-dialog/__tests__/index.test.tsx:34:3)
      at Object.renderAgentEmbedDialog (src/components/embed-dialog/__tests__/index.test.tsx:104:5)

  console.warn
    Warning: Missing `Description` or `aria-describedby={undefined}` for {DialogContent}.

      32 |
      33 | const renderAgentEmbedDialog = (props: Record<string, unknown> = {}) =>
    > 34 |   render(
         |   ^
      35 |     <TooltipProvider>
      36 |       <EmbedDialog
      37 |         visible

      at node_modules/@radix-ui/react-dialog/src/Dialog.tsx:540:36
      at commitHookEffectListMount (node_modules/react-dom/cjs/react-dom.development.js:23189:26)
      at commitPassiveMountOnFiber (node_modules/react-dom/cjs/react-dom.development.js:24970:11)
      at commitPassiveMountEffects_complete (node_modules/react-dom/cjs/react-dom.development.js:24930:9)
      at commitPassiveMountEffects_begin (node_modules/react-dom/cjs/react-dom.development.js:24917:7)
      at commitPassiveMountEffects (node_modules/react-dom/cjs/react-dom.development.js:24905:3)
      at flushPassiveEffectsImpl (node_modules/react-dom/cjs/react-dom.development.js:27078:3)
      at flushPassiveEffects (node_modules/react-dom/cjs/react-dom.development.js:27023:14)
      at commitRootImpl (node_modules/react-dom/cjs/react-dom.development.js:26974:5)
      at commitRoot (node_modules/react-dom/cjs/react-dom.development.js:26721:5)
      at performSyncWorkOnRoot (node_modules/react-dom/cjs/react-dom.development.js:26156:3)
      at flushSyncCallbacks (node_modules/react-dom/cjs/react-dom.development.js:12042:22)
      at commitRootImpl (node_modules/react-dom/cjs/react-dom.development.js:26998:3)
      at commitRoot (node_modules/react-dom/cjs/react-dom.development.js:26721:5)
      at finishConcurrentRender (node_modules/react-dom/cjs/react-dom.development.js:26020:9)
      at performConcurrentWorkOnRoot (node_modules/react-dom/cjs/react-dom.development.js:25848:7)
      at flushActQueue (node_modules/react/cjs/react.development.js:2667:24)
      at act (node_modules/react/cjs/react.development.js:2582:11)
      at node_modules/@testing-library/react/dist/act-compat.js:47:25
      at renderRoot (node_modules/@testing-library/react/dist/pure.js:180:26)
      at render (node_modules/@testing-library/react/dist/pure.js:271:10)
      at render (src/components/embed-dialog/__tests__/index.test.tsx:34:3)
      at Object.renderAgentEmbedDialog (src/components/embed-dialog/__tests__/index.test.tsx:119:5)

PASS src/components/embed-dialog/__tests__/index.test.tsx
  EmbedDialog widget settings persistence
    √ saves the full dialog state including the Embed Setup fields (299 ms)
    √ restores the saved theme when reopened (96 ms)
    √ [GW-02] accepts 500 origins including https://*.qltn.vn and rejects 501 or invalid wildcards (266 ms)
Test Suites: 6 passed, 6 total
Tests:       25 passed, 25 total
Snapshots:   0 total
Time:        4.717 s
Ran all test suites matching /src\\ext\\__tests__\\|src\\hooks\\__tests__\\use-dynamic-mcp-auth-bridge.test.ts|src\\components\\embed-dialog\\__tests__\\index.test.tsx/i.
```

#### 3.4.5 Production Build (`npm run build` trong `web/`)
```text
EXIT=0

> build
> vite build --mode production

vite v7.3.7 building client environment for production...
transforming...
System.Management.Automation.RemoteException
 WARN 
System.Management.Automation.RemoteException
System.Management.Automation.RemoteException
 WARN  warn - As of Tailwind CSS v3.3, the @tailwindcss/line-clamp plugin is now included by default.
System.Management.Automation.RemoteException
System.Management.Automation.RemoteException
 WARN  warn - Remove it from the plugins array in your configuration to eliminate this warning.
... (truncated middle asset list; full log in .bmad-loop/cache/s7_fe_build.txt) ...
dist/chunk/js/index-DJJzdKqX.js                                                205.69 kB │ gzip:  38.07 kB
dist/chunk/js/locale-tr-w21bfxrz.js                                            207.23 kB │ gzip:  64.71 kB
dist/chunk/js/zrender-CT8WMwWL.js                                              211.53 kB │ gzip:  70.83 kB
dist/chunk/js/@radix-ui-Dsfcx9G3.js                                            211.69 kB │ gzip:  51.77 kB
dist/chunk/js/locale-en--1uGuwlK.js                                            216.38 kB │ gzip:  69.39 kB
dist/chunk/js/locale-ko-C0D2AeyO.js                                            221.30 kB │ gzip:  68.06 kB
dist/chunk/js/recharts-CHZcN9KA.js                                             231.46 kB │ gzip:  52.49 kB
dist/chunk/js/locale-ja-Bj5rwJ-a.js                                            232.07 kB │ gzip:  66.99 kB
dist/chunk/js/utils-DepEBoKS.js                                                245.91 kB │ gzip:  85.27 kB
dist/chunk/js/katex-Bi5V8rN8.js                                                262.70 kB │ gzip:  76.90 kB
dist/chunk/js/index-BbFgyzmN.js                                                276.59 kB │ gzip:  52.69 kB
dist/chunk/js/svg-icon-nMTwNX1Q.js                                             387.27 kB │ gzip:  96.64 kB
dist/chunk/js/xlsx-DgL3v4p1.js                                                 412.43 kB │ gzip: 137.17 kB
dist/chunk/js/cytoscape-DD3jL4KH.js                                            429.37 kB │ gzip: 134.37 kB
dist/chunk/js/pdfjs-dist-DULuroD6.js                                           462.61 kB │ gzip: 128.71 kB
dist/chunk/js/refractor-XdQJkMqf.js                                            599.43 kB │ gzip: 217.71 kB
dist/chunk/js/@extend-ai-BT55gkJB.js                                           612.41 kB │ gzip: 165.12 kB
dist/chunk/js/rehype-prism-plus-BS3wvawy.js                                    619.94 kB │ gzip: 221.95 kB
dist/chunk/js/@mermaid-js-CKQqV_8J.js                                          676.45 kB │ gzip: 148.52 kB
dist/chunk/js/index-T7MFHs9d.js                                                752.70 kB │ gzip: 121.35 kB
dist/chunk/js/echarts-BIsv_8Yd.js                                              813.79 kB │ gzip: 262.42 kB
dist/chunk/js/highlight.js-C_8E0oZX.js                                         881.10 kB │ gzip: 284.23 kB
dist/chunk/js/jsoneditor-DNTIRWHv.js                                         1,052.62 kB │ gzip: 288.84 kB
dist/chunk/js/antv-zxhpM1CG.js                                               1,105.03 kB │ gzip: 318.92 kB
dist/chunk/js/mermaid-BXBIkpQk.js                                            1,498.04 kB │ gzip: 376.16 kB
dist/chunk/js/@js-preview-gOmkOkUi.js                                        1,665.19 kB │ gzip: 479.31 kB
System.Management.Automation.RemoteException
 WARN  
(!) Some chunks are larger than 1000 kB after minification. Consider:
- Using dynamic import() to code-split the application
- Use build.rollupOptions.output.manualChunks to improve chunking: https://rollupjs.org/configuration-options/#output-manualchunks
- Adjust chunk size limit for this warning via build.chunkSizeWarningLimit.
System.Management.Automation.RemoteException
[vite-plugin-static-copy] Copied 4 items.
✓ built in 1m 38s
```

---

## Mục 4 — Sao Lưu Live MySQL, Deploy Docker `:3060` + `:18000` & 6 Kịch Bản Sống `Live-1..Live-6` (`SPEC.md §3.4`, `REQ-13`, `INV-6`)

### 4.1 Sao lưu Live MySQL `rag_flow` trước khi recreate (`INV-6`)

```text
EXIT=0
File: .bmad-loop/cache/backup_pre_pack1b.sql
SizeBytes: 992416
StderrBytes: 0
SHA256: 1EF65B7861F45067F0DC727FD7C1C63749709AE418B3BD6EC9D0AC1D5623CD2F
Head:
-- MySQL dump 10.13  Distrib 8.0.40, for Linux (x86_64)
--
-- Host: localhost    Database: rag_flow
Tail:
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-12-30  4:46:39
```

### 4.2 Rebuild & Deploy `ragflow-local-ai-hub:local` (`:18000`) & `dungnt118/freepbx:ragflow` (`:3060`)

#### 4.2.1 `docker compose -f docker/docker-compose.local-ai-hub.yml up -d --build`
```text
EXIT=0
 Image ragflow-local-ai-hub:local Building 
#1 [internal] load local bake definitions
#1 reading from stdin 578B done
#1 DONE 0.0s

#2 [internal] load build definition from Dockerfile
#2 transferring dockerfile: 427B 0.0s done
#2 DONE 0.1s

#3 [internal] load metadata for docker.io/library/ragflow-go-test:local
#3 DONE 0.1s

#4 [internal] load .dockerignore
#4 transferring context: 2B done
#4 DONE 0.1s

#5 [internal] load build context
#5 DONE 0.0s

#6 [builder 1/5] FROM docker.io/library/ragflow-go-test:local@sha256:fe88671b0a9b4edddd93146cdf3deb6fe2849948d2141bbcef3e923c817bef24
#6 resolve docker.io/library/ragflow-go-test:local@sha256:fe88671b0a9b4edddd93146cdf3deb6fe2849948d2141bbcef3e923c817bef24 0.0s done
#6 DONE 0.1s

#5 [internal] load build context
#5 transferring context: 34.47kB done
#5 DONE 0.1s

#7 [builder 2/5] WORKDIR /src
#7 CACHED

#8 [builder 3/5] COPY go.mod .
#8 CACHED

#9 [builder 4/5] COPY main.go .
#9 DONE 1.4s

#10 [builder 5/5] RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /local-ai-hub .
#10 DONE 21.9s

#11 [stage-1 1/1] COPY --from=builder /local-ai-hub /local-ai-hub
#11 DONE 0.1s

#12 exporting to image
#12 exporting layers
#12 exporting layers 0.5s done
#12 exporting manifest sha256:d5dc9fb386bcfca176349f2f3b36ef84b5ee385dde26eb0e6929c19b07603ac8 0.0s done
#12 exporting config sha256:8b7232e251ae55c652a97b3337cf735b855d6de6fc3e5afaf47961569f6bdbd0 0.0s done
#12 exporting attestation manifest sha256:2bf064e2e64f31d4becd64de67a5b5aba2e25048f33bff479478b6bdc8cfad95 0.1s done
#12 exporting manifest list sha256:a612a788b39a6e94a07f65afb90d8ad9a5aaff260eb3639697349b7953fc7615 0.0s done
#12 naming to docker.io/library/ragflow-local-ai-hub:local done
#12 unpacking to docker.io/library/ragflow-local-ai-hub:local 0.1s done
#12 DONE 0.8s

#13 resolving provenance for metadata file
#13 DONE 0.0s
 Image ragflow-local-ai-hub:local Built 
 Container ragflow-local-ai-hub Recreate 
 Container ragflow-local-ai-hub Recreated 
 Container ragflow-local-ai-hub Starting 
 Container ragflow-local-ai-hub Started
```

#### 4.2.2 `docker compose -f portainer-stack.yaml --env-file portainer.env up -d --force-recreate ragflow`
```text
EXIT=0
time="2026-12-30T04:55:20+07:00" level=warning msg="D:\\PROJECTS\\RagFlowMaster\\portainer-stack.yaml: the attribute `version` is obsolete, it will be ignored, please remove it to avoid potential confusion"
 Container ragflow-minio Running 
 Container ragflow-kvrocks Running 
 Container ragflow-nats Running 
 Container ragflow-mysql Running 
 Container ragflow-es01 Running 
 Container ragflow-server Recreate 
 Container ragflow-server Recreated 
 Container ragflow-minio Waiting 
 Container ragflow-kvrocks Waiting 
 Container ragflow-mysql Waiting 
 Container ragflow-es01 Waiting 
 Container ragflow-nats Waiting 
 Container ragflow-minio Healthy 
 Container ragflow-mysql Healthy 
 Container ragflow-kvrocks Healthy 
 Container ragflow-es01 Healthy 
 Container ragflow-nats Healthy 
 Container ragflow-server Starting 
 Container ragflow-server Started
```

#### 4.2.3 Trạng thái container, Image SHA, HTTP `200` & `docker logs --tail 80 ragflow-server`
```text
READY=True ELAPSED=2s
WEB_STATUS=200 WEB_LEN=4290
PING_STATUS=200 PING_BODY=pong
HUB_HEALTH={"counters":{"chat":0,"embed":0,"mcp":0,"mcp_faults":0,"rerank":0,"sitemap":0,"webhook":0},"ollama_model":"bge-m3:latest","ollama_ready":false,"ollama_url":"http://host.docker.internal:11434","service":"ragflow-local-ai-hub","status":"ok"}


=== DOCKER COMPOSE PS ===
time="2026-12-30T04:55:31+07:00" level=warning msg="D:\\PROJECTS\\RagFlowMaster\\portainer-stack.yaml: the attribute `version` is obsolete, it will be ignored, please remove it to avoid potential confusion"
NAME              IMAGE                                     COMMAND                  SERVICE   CREATED          STATUS                 PORTS
ragflow-es01      elasticsearch:8.11.3                      "/bin/tini -- /usr/l…"   es01      8 days ago       Up 9 hours (healthy)   0.0.0.0:3067->9200/tcp, [::]:3067->9200/tcp
ragflow-kvrocks   apache/kvrocks:2.16.0                     "/bin/sh -c 'mkdir -…"   kvrocks   8 days ago       Up 9 hours (healthy)   0.0.0.0:3068->6379/tcp, [::]:3068->6379/tcp
ragflow-minio     pgsty/silo:RELEASE.2026-08-06T00-00-00Z   "/usr/bin/docker-ent…"   minio     8 days ago       Up 9 hours (healthy)   0.0.0.0:3064->9000/tcp, [::]:3064->9000/tcp, 0.0.0.0:3065->9001/tcp, [::]:3065->9001/tcp
ragflow-mysql     mysql:8.0.40                              "docker-entrypoint.s…"   mysql     8 days ago       Up 9 hours (healthy)   0.0.0.0:3066->3306/tcp, [::]:3066->3306/tcp
ragflow-nats      nats:2.14.2                               "/nats-server -js -s…"   nats      8 days ago       Up 9 hours (healthy)   0.0.0.0:3069->4222/tcp, [::]:3069->4222/tcp, 0.0.0.0:3070->8222/tcp, [::]:3070->8222/tcp
ragflow-server    dungnt118/freepbx:ragflow                 "./entrypoint.sh"        ragflow   11 seconds ago   Up 2 seconds           0.0.0.0:3060->80/tcp, [::]:3060->80/tcp, 0.0.0.0:3063->443/tcp, [::]:3063->443/tcp, 0.0.0.0:3061->9380/tcp, [::]:3061->9380/tcp, 0.0.0.0:3062->9381/tcp, [::]:3062->9381/tcp

=== INSPECT SERVER & IMAGE ===
/ragflow-server | Image=sha256:7c4fcc5a18957a5e0a30ac9b0f8723020cc5a6db09088eebeb98a2c4b2d5e04f | Config.Image=dungnt118/freepbx:ragflow | Status=running | StartedAt=2026-12-29T21:55:28.821187244Z
sha256:7c4fcc5a18957a5e0a30ac9b0f8723020cc5a6db09088eebeb98a2c4b2d5e04f | RepoTags=[dungnt118/freepbx:ragflow] | Created=2026-12-29T21:54:41.360819051Z | Size=1270525106

=== DOCKER LOGS --TAIL 80 ragflow-server ===
Start RAGFlow , version: v1.1.0-custom-wave5-53-g9940f511f
Starting nginx...
2026-12-30 04:55:29.295+07:00	info	ragflow_standalone	Starting RAGFlow	{"pid": 1, "server": "ragflow_standalone"}
2026-12-30 04:55:29.462+07:00	info	ragflow_standalone	Doc engine initialized	{"pid": 1, "type": "elasticsearch"}
2026-12-30 04:55:29.465+07:00	info	ragflow_standalone	Kvrocks client initialized	{"pid": 1, "host": "kvrocks", "port": 6379, "db": 1}
2026-12-30 04:55:29.465+07:00	info	ragflow_standalone	Storage initialized: minio	{"pid": 1}
2026-12-30 04:55:29.467+07:00	info	ragflow_standalone	NATS stream RAGFLOW_TASKS ready at nats://nats:4222	{"pid": 1}
2026-12-30 04:55:29.467+07:00	info	ragflow_standalone	Server variables initialized successfully	{"pid": 1}
2026-12-30 04:55:29.468+07:00	info	ragflow_standalone	in-process DeepDoc backend registered (production backend)	{"pid": 1, "model_dir": "/ragflow/internal/rag/res/deepdoc"}
2026-12-30 04:55:29.468+07:00	info	ragflow_standalone	DeepDoc inference limits registered	{"pid": 1, "max_concurrent_inference": 1, "local_concurrent_inference": 1, "cpu_cores_per_inference": 1, "total_cpu_cores_budget": 1, "gomaxprocs": 8}
2026-12-30 04:55:29.468+07:00	info	ragflow_standalone	adaptive resource budget disabled	{"pid": 1, "resource": "cpu-memory", "env": "RAGFLOW_DEEPDOC_RESOURCE_BUDGET"}
2026-12-30 04:55:29.468+07:00	info	ragflow_standalone	in-process DeepDoc page worker pool registered	{"pid": 1, "page_concurrency": 2}
2026-12-30 04:55:29.468+07:00	info	ragflow_standalone	Initializing analyzer pool	{"pid": 1, "dict_path": "/usr/share/infinity/resource", "min_size": 16, "max_size": 128, "idle_timeout": 300, "acquire_timeout": 10}
2026-12-30 04:55:29.604+07:00	info	ragflow_standalone	Analyzer pool initialized successfully	{"pid": 1, "pre_warmed": 16, "current_size": 16}
2026-12-30 04:55:29.830+07:00	info	ragflow_standalone	agent: retrieval service adapter installed	{"pid": 1}
2026-12-30 04:55:29.830+07:00	info	ragflow_standalone	agent: smart-reasoning corpus services installed (grep + bm25)	{"pid": 1}
2026-12-30 04:55:29.830+07:00	info	ragflow_standalone	agent: smart-reasoning compiled-knowledge graph service installed	{"pid": 1}
2026-12-30 04:55:29.830+07:00	info	ragflow_standalone	agent: runtime retrieval service wired	{"pid": 1}
2026-12-30 04:55:29.830+07:00	info	ragflow_standalone	agent: canvas metadata and structure navigation tools wired	{"pid": 1}
2026-12-30 04:55:29.830+07:00	info	ragflow_standalone	agent: redis-backed run infra installed (24h TTL on checkpoint store + run tracker; eino default serializer)	{"pid": 1}
2026-12-30 04:55:29.830+07:00	info	ragflow_standalone	agent: TTS model-call dispatch installed (audio.Synthesize → ModelCallService.AudioSpeech)	{"pid": 1}
2026-12-30 04:55:29.836+07:00	info	ragflow_standalone	Init default super user successfully	{"pid": 1}
2026-12-30 04:55:29.839+07:00	info	ragflow_standalone	RAGFlow admin version: v1.1.0-custom-wave5-53-g9940f511f	{"pid": 1}
2026-12-30 04:55:29.839+07:00	info	ragflow_standalone	Starting RAGFlow admin HTTP server on port: 9381	{"pid": 1}
2026-12-30 04:55:29.839+07:00	info	ragflow_standalone	Task started	{"pid": 1, "name": "Admin validator"}
2026-12-30 04:55:29.843+07:00	info	ragflow_standalone	
        ____   ___    ______ ______ __
       / __ \ /   |  / ____// ____// /____  _      __
      / /_/ // /| | / / __ / /_   / // __ \| | /| / /
     / _, _// ___ |/ /_/ // __/  / // /_/ /| |/ |/ /
    /_/ |_|/_/  |_|\____//_/    /_/ \____/ |__/|__/
	{"pid": 1}
2026-12-30 04:55:29.844+07:00	info	ragflow_standalone	RAGFlow Go Version: v1.1.0-custom-wave5-53-g9940f511f	{"pid": 1}
2026-12-30 04:55:29.844+07:00	info	ragflow_standalone	Server starting on port: 9380	{"pid": 1}
2026-12-30 04:55:30.267+07:00	info	ragflow_standalone	embedding tokenizer counters	{"pid": 1, "available": ["cl100k_base", "xlmr-spm", "bert-wordpiece", "qwen-bpe", "llama-bpe"]}
2026-12-30 04:55:30.267+07:00	info	ragflow_standalone	Ingestor 223b829ed84f41459dea3e6b28a9d98e initialized	{"pid": 1}
2026-12-30 04:55:30.330+07:00	info	ragflow_standalone	Worker pool started with 1 workers	{"pid": 1}
2026-12-30 04:55:30.330+07:00	info	ragflow_standalone	Worker 0 started	{"pid": 1}
2026-12-30 04:55:30.330+07:00	info	ragflow_standalone	Starting RAGFlow ingestor HTTP server on 0.0.0.0:9383	{"pid": 1}
2026-12-30 04:55:30.330+07:00	info	ragflow_standalone	RAGFlow ingestion service version: v1.1.0-custom-wave5-53-g9940f511f	{"pid": 1}
2026-12-30 04:55:30.330+07:00	info	ragflow_standalone	Starting RAGFlow syncer HTTP server on 0.0.0.0:9384	{"pid": 1}
2026-12-30 04:55:30.330+07:00	info	ragflow_standalone	RAGFlow file syncer service version: v1.1.0-custom-wave5-53-g9940f511f	{"pid": 1}
2026-12-30 04:55:30.332+07:00	info	ragflow_standalone	Chat-channel service started	{"pid": 1}
2026-12-30 04:55:30.333+07:00	error	ragflow_standalone	failed to start chat channel, wecom account "338289ecc69a4ea7b52e92cfd5ac2058" missing required field: secret	{"pid": 1, "account_id": "338289ecc69a4ea7b52e92cfd5ac2058", "channel": "wecom"}
2026-12-30 04:55:30.333+07:00	error	ragflow_standalone	chat channel reconcile failed, failed to start chat channel 338289ecc69a4ea7b52e92cfd5ac2058: wecom account "338289ecc69a4ea7b52e92cfd5ac2058" missing required field: secret	{"pid": 1}
```
*(Ghi chú minh bạch: `0` lỗi migration, `0` lỗi startup, `0` panic; toàn bộ các subsystem `elasticsearch`, `kvrocks`, `minio`, `nats`, `deepdoc`, `analyzer pool`, `admin :9381`, `api :9380`, `ingestor :9383`, `syncer :9384`, `chat-channel` khởi động sạch. 2 dòng `error` duy nhất thuộc tài khoản `wecom` tiền nhiệm `338289ecc69a4ea7b52e92cfd5ac2058` thiếu `secret` có sẵn trong DB live, hoàn toàn ngoài phạm vi `PACK-1B`.)*

### 4.3 Kết quả thực thi nguyên văn đủ 6 Kịch Bản Sống `Live-1..Live-6` (`:3060` + `:18000`)

> **Ghi chú minh bạch về cấu hình HTTPS cho `Live-3` (`http://ragflow-local-ai-hub:8000/mcp`):**
> - Trên stack chuẩn `portainer-stack.yaml` + `portainer.env` (không chỉnh sửa), container `ragflow-server` có `ALLOW_ANY_HOST=1` và **không** đặt `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false` (giữ mặc định production yêu cầu HTTPS cho Dynamic MCP Auth).
> - Chỉ riêng trong phạm vi chạy probe `Live-3` đối với `http://ragflow-local-ai-hub:8000/mcp`, script kiểm chứng dùng tệp compose override tạm `.bmad-loop/cache/compose.live3-http.override.yml` truyền `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false`, và trong khối `finally` đã lập tức xóa tệp override tạm + recreate lại `ragflow-server` về đúng cấu hình chuẩn 100% của `portainer-stack.yaml` (`override_removed=True`).

```text
EXIT=0
Live Probes Init: tenant=b6adc81e0f8d4ba3ba747210b4953842 embed_model=69159b22cd0e4c9f9e25b0d32471ddaa chat_model=d452ff0c73fe4321b215e17407dd5678

=== [Live-1] Server-Side Scope Lock vs Forged Client locked_meta_data_filter / locked_doc_ids ===
  Case 1A (Server lock building=A vs forged building=B/docB): HTTP 200 errors=0 saw_doc_A=True leaked_doc_B=False
  Case 1A answer snippet: Dựa trên dữ liệu truy xuất từ hệ thống nội bộ:
{"formalized_content":"[ID:1b5521900e3ab928] # Noi quy Toa nha A\nPACK1B_ALLOWED_CODE_7711 Phi gui xe may toa nha A la 120000 VND/thang.\n","chunks":[{"id":"1b5521900e3ab928","content":"# Noi quy Toa nha A\nPACK1B_ALLOWED_CODE_7711 Phi gui xe may toa nha A la 120000 VND/th
  Case 1B (Strict fail-closed 0-match vs forged docA+docB): HTTP 200 errors=0 leaked_any_doc=False
RESULT [Live-1]: PASS

=== [Live-2] MCP Graceful Fallback (HTTP 503 & timeout12s) + S4 local-ai-hub Fault Probes ===
  S4 Hub direct probes: /mcp/fault/503->503, ?fault=429->429 (Retry-After=5), X-Mock-MCP-Fault:tool_error->200 (isError=True), expired-token->401, revoked-token->401
  Case 2A (MCP HTTP 503): HTTP 200 elapsed=0.06s errors=0 answer_len=484
  Case 2A answer snippet: Dựa trên dữ liệu truy xuất từ hệ thống nội bộ:
[MCP_FALLBACK] tool="lookup_apartment_fee" status=503 code="AUTH_INFRASTRUCTURE_UNAVAILABLE" retry_after="5" category="upstream_unavailable": MCP service is temporarily unavailable. Continue answering using the Knowledge Base and not
  Case 2B (MCP timeout12s): HTTP 200 elapsed=10.04s errors=0 answer_len=389 hub_mcp_faults=38->45
  Case 2B answer snippet: Dựa trên dữ liệu truy xuất từ hệ thống nội bộ:
[MCP_FALLBACK] tool="lookup_apartment_fee" category="timeout": MCP tool could not be reached in time or encountered a transport/configuration error. Continue answering using the Knowledge Base.

Tóm tắt phản hồi cho yêu cầu "Tra cuu 
RESULT [Live-2]: PASS

=== [Live-3] Dynamic MCP Auth 401 TOKEN_EXPIRED -> SSE mcp_auth_expired (0 token leak) ===
  Standard stack env check: ALLOW_ANY_HOST=1 (True), RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false (False -> production HTTPS-only default active)
  Case 3A (401 TOKEN_EXPIRED): HTTP 200 errors=0 auth_events=[('mcp_auth_expired', {'created_at': 1798581898, 'data': {'error_code': 'TOKEN_EXPIRED', 'tool': 'lookup_apartment_fee'}, 'event': 'mcp_auth_expired', 'message_id': '3b0bd3a9e068479da158afc7bfc32a88', 'session_id': '07d58d7c5d6f410ba590f65080ea849a', 'task_id': '07d58d7c5d6f410ba590f65080ea849a'})] leak_sse=False leak_log=False
  Case 3B (401 CREDENTIAL_REVOKED): HTTP 200 errors=0 auth_events=[('mcp_auth_cleared', {'created_at': 1798581898, 'data': {'error_code': 'CREDENTIAL_REVOKED', 'tool': 'lookup_apartment_fee'}, 'event': 'mcp_auth_cleared', 'message_id': '6a12db07482e4e9b990bf341929d4dc5', 'session_id': '6dae9ec7f425468cbe5afbfcf5ed7d28', 'task_id': '6dae9ec7f425468cbe5afbfcf5ed7d28'})] leak_sse=False leak_log=False
RESULT [Live-3]: PASS
  Restored standard ragflow-server: compose_rc=0 ready=True override_removed=True

=== [Live-4] Public Completion Rate Limit (HTTP 429 + Retry-After) ===
  25 burst requests -> non_429=20, http_429=5, statuses=[200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 429, 429, 429, 429, 429]
  First 429 Retry-After='1' body={"code":107,"message":"Too many requests. Please retry later."}
RESULT [Live-4]: PASS

=== [Live-5] Wildcard Origin https://*.qltn.vn (Chatbot + Agentbot + CORS) ===
  Origin=https://toa-nha-25.qltn.vn     (PASS single-label subdomain) -> Chatbot HTTP 200, Agentbot HTTP 200
  Origin=https://evil.com               (BLOCK untrusted origin) -> Chatbot HTTP 403, Agentbot HTTP 403
  Origin=https://a.b.qltn.vn            (BLOCK multi-label subdomain) -> Chatbot HTTP 403, Agentbot HTTP 403
  Origin=https://qltn.vn                (BLOCK apex domain) -> Chatbot HTTP 403, Agentbot HTTP 403
  CORS Preflight (default stack): HTTP 204 ACAO='*' Allow-Headers='Authorization, Content-Type, X-MCP-Authorization' Expose-Headers='X-RAGFlow-Error-Scope, Retry-After'
RESULT [Live-5]: PASS

=== [Live-6] UPSERT_API Idempotent (PUT 201 -> 200 unchanged -> 200 updated -> DELETE 200 -> 200 not_found_idempotent) ===
Step 1 PUT create: HTTP 201 status=created doc_id=ca69008950f420fbb0d734a65e64aaf2 sha256=17c576e13e5c5fcf... hub_embed=143 mysql_row=1	ca69008950f420fbb0d734a65e64aaf2	17c576e13e5c5fcf6cb8b3c91b9858f02a0e3ddaf2d978ff165a9c9cc09cbb9a
Step 2 PUT unchanged (reordered meta_fields): HTTP 200 status=unchanged doc_id=ca69008950f420fbb0d734a65e64aaf2 embed_delta=0
Step 3 PUT updated: HTTP 200 status=updated doc_id=ca69008950f420fbb0d734a65e64aaf2 new_sha256=99cf6e2a2b85419f... mysql_rows=1
Step 4 DELETE first: HTTP 200 status=deleted mysql_rows=0
Step 5 DELETE idempotent: HTTP 200 status=not_found_idempotent
RESULT [Live-6]: PASS

ALL 6 LIVE PROBES (Live-1 .. Live-6): PASS 100%

=== CLEANUP TEMPORARY pack1b_smoke_ RESOURCES ===
CLEANUP_CHECK: kb=0 canvas=0 dialog=0 mcp=0 sync_map=0
```

### 4.4 Xác nhận trạng thái hậu-kiểm-chứng trên Docker Desktop (sau khi hoàn nguyên `Live-3` và dọn sạch dữ liệu tạm)

```text
GET http://localhost:3060/ => 200 (4290 bytes)
GET http://localhost:3060/api/v1/system/ping => 200 body=pong
GET http://localhost:18000/health => 200 body={"counters":{"chat":112,"embed":145,"mcp":174,"mcp_faults":47,"rerank":4,"sitemap":2,"webhook":0},"ollama_model":"bge-m3:latest","ollama_ready":false,"ollama_url":"http://host.docker.internal:11434","service":"ragflow-local-ai-hub","status":"ok"}

ragflow-server env (filtered):
ALLOW_ANY_HOST=1

time="2026-12-30T05:06:14+07:00" level=warning msg="D:\\PROJECTS\\RagFlowMaster\\portainer-stack.yaml: the attribute `version` is obsolete, it will be ignored, please remove it to avoid potential confusion"
NAME              IMAGE                                     COMMAND                  SERVICE   CREATED              STATUS                 PORTS
ragflow-es01      elasticsearch:8.11.3                      "/bin/tini -- /usr/l…"   es01      8 days ago           Up 9 hours (healthy)   0.0.0.0:3067->9200/tcp, [::]:3067->9200/tcp
ragflow-kvrocks   apache/kvrocks:2.16.0                     "/bin/sh -c 'mkdir -…"   kvrocks   8 days ago           Up 9 hours (healthy)   0.0.0.0:3068->6379/tcp, [::]:3068->6379/tcp
ragflow-minio     pgsty/silo:RELEASE.2026-08-06T00-00-00Z   "/usr/bin/docker-ent…"   minio     8 days ago           Up 9 hours (healthy)   0.0.0.0:3064->9000/tcp, [::]:3064->9000/tcp, 0.0.0.0:3065->9001/tcp, [::]:3065->9001/tcp
ragflow-mysql     mysql:8.0.40                              "docker-entrypoint.s…"   mysql     8 days ago           Up 9 hours (healthy)   0.0.0.0:3066->3306/tcp, [::]:3066->3306/tcp
ragflow-nats      nats:2.14.2                               "/nats-server -js -s…"   nats      8 days ago           Up 9 hours (healthy)   0.0.0.0:3069->4222/tcp, [::]:3069->4222/tcp, 0.0.0.0:3070->8222/tcp, [::]:3070->8222/tcp
ragflow-server    dungnt118/freepbx:ragflow                 "./entrypoint.sh"        ragflow   About a minute ago   Up About a minute      0.0.0.0:3060->80/tcp, [::]:3060->80/tcp, 0.0.0.0:3063->443/tcp, [::]:3063->443/tcp, 0.0.0.0:3061->9380/tcp, [::]:3061->9380/tcp, 0.0.0.0:3062->9381/tcp, [::]:3062->9381/tcp
```

---

## Mục 5 — Kiểm Chứng Hồi Quy Toàn Cục `GATE-01..09` (`SPEC.md §3.5`, `INV-5`)

Chạy bộ E2E đóng kín `internal/e2e/closedloop/` (`-tags e2e`) qua `ragflow-e2e-runner:wave6` trong mạng `--network ragflow_net` trỏ thẳng `RAGFLOW_E2E_BASE_URL=http://ragflow-server` (nginx `:80` / `:3060`) + MySQL live + `ragflow-local-ai-hub :8000`:

```text
EXIT=0
=== RUN   TestFullPlatform_GATE09_RerankAgentsMCPConnectorsSearchMemory
--- PASS: TestFullPlatform_GATE09_RerankAgentsMCPConnectorsSearchMemory (1.40s)
=== RUN   TestWave1_GATE01_CompilePauseAndResume
--- PASS: TestWave1_GATE01_CompilePauseAndResume (3.09s)
=== RUN   TestWave1_GATE02_FinOpsIngestionAttribution
--- PASS: TestWave1_GATE02_FinOpsIngestionAttribution (2.64s)
=== RUN   TestWave1_GATE03_MetadataOperatorsAndCaseInsensitiveIn
--- PASS: TestWave1_GATE03_MetadataOperatorsAndCaseInsensitiveIn (5.18s)
=== RUN   TestWave1_GATE04_ZeroCrossScopeAndRBACBleed
--- PASS: TestWave1_GATE04_ZeroCrossScopeAndRBACBleed (7.08s)
=== RUN   TestWave2_GATE05A_TableChunkerRowsAndMultiLevelHeaders
--- PASS: TestWave2_GATE05A_TableChunkerRowsAndMultiLevelHeaders (1.17s)
=== RUN   TestWave2_GATE05B_DatasetIndexRebuild
--- PASS: TestWave2_GATE05B_DatasetIndexRebuild (8.96s)
=== RUN   TestWave2_GATE05C_ScanPDFOCRFallbackAndWikiPresets
--- PASS: TestWave2_GATE05C_ScanPDFOCRFallbackAndWikiPresets (8.19s)
=== RUN   TestWave3_GATE06_ModelFailoverTokenBudgetAndRerankDegrade
--- PASS: TestWave3_GATE06_ModelFailoverTokenBudgetAndRerankDegrade (2.96s)
=== RUN   TestWave3_GATE07_T0CacheLiveRollbackAndWidgetOrigin
--- PASS: TestWave3_GATE07_T0CacheLiveRollbackAndWidgetOrigin (3.77s)
=== RUN   TestWave4_GATE08_CustomFeaturesAndGovernanceParity
--- PASS: TestWave4_GATE08_CustomFeaturesAndGovernanceParity (0.16s)
PASS
```

---

## Mục 6 — Khai Báo Minh Bạch Baseline `web/` Tiền Nhiệm & Quét Secret `LEAKS=0` (`INV-3`, `REQ-14`)

| Hạng mục kiểm tra | Phạm vi `PACK-1B` (13 tệp trong `web/`) | Baseline tiền nhiệm ngoài phạm vi `PACK-1B` | Kết luận |
| --- | --- | --- | --- |
| `oxfmt --check` | `13/13` tệp đạt chuẩn (`0` lỗi) | Không áp dụng | **PASS** |
| `oxlint` | `src/ext/` (`7` tệp): **`0` errors, `0` warnings**; toàn bộ `13` tệp chạm: **`0` errors, `16` warnings** (warning tiền nhiệm trong hook upstream `use-send-message.ts` / `use-send-shared-message.ts`) | `498` warnings tiền nhiệm toàn repo | **PASS** |
| `tsc --noEmit` | **`0` lỗi** trên toàn bộ 13 tệp `PACK-1B` | **`68` lỗi** tiền nhiệm ngoài phạm vi (bằng nguyên trạng baseline `PACK-1A`) | **PASS phạm vi PACK-1B** |
| Jest mục tiêu | **`6/6` test suites · `25/25` tests PASS** (`ext-alias`, `ext-seam-boundary` gồm `AI-RETRO-02`, `mcp-auth-bridge`, `origin-matcher`, `use-dynamic-mcp-auth-bridge`, `embed-dialog`) | `23/312` suites lỗi tiền nhiệm ngoài phạm vi | **PASS phạm vi PACK-1B** |
| `vite build` (`npm run build`) | Bundle production thành công (`EXIT=0`) | Cảnh báo chunk `> 1000 kB` & `line-clamp` tiền nhiệm | **PASS** |
| Secret Scan (`portainer.env`) | Quét toàn bộ khóa bí mật trên `git diff 92efb6251..HEAD` & `RETURN_EVIDENCE_BUNDLE_PACK1B.md` | Mật khẩu DB & API token đã che `<REDACTED>` | **`LEAKS=0` (PASS)** |

- **Khẳng định an toàn dữ liệu & phạm vi:** Toàn bộ tệp tạm (`backup_pre_pack1b.sql`, `Dockerfile.test-s7-full`, `run_live_probes_pack1b.py`, log thu thập `s7_*.txt`) nằm hoàn toàn trong `.bmad-loop/cache/` (bị loại trừ ngoài Git). `$MAIN_ROOT` giữ `git status --porcelain` trống 100%; `portainer-stack.yaml`, `portainer.env` và `docker/docker-compose.local-ai-hub.yml` không bị sửa đổi.
- **Sẵn sàng Cổng Mốc `M2`:** Toàn bộ 5 mục bằng chứng bắt buộc theo `SPEC.md §3` và 6 kịch bản sống `Live-1..6` + hồi quy `GATE-01..09` đã hoàn tất 100% nguyên văn, sẵn sàng cho `@reviewer` kiểm duyệt và Phiên Đầu Não đối soát Mốc `M2`.
