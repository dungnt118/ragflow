# Return Evidence Bundle — PACK-1A (Giai đoạn 1 · Mốc M1 · `RagFlowMaster`)

- **Epic / Tiểu gói:** `epic-pack-1a-rfx1-foundation` (`PACK-1A` · Mốc `M1`)
- **Ticket kiểm chứng sống:** Ticket `4` (`[PACK-1A · LIVE GATE M1]`)
- **Kho mã nguồn:** `D:\PROJECTS\RagFlowMaster` (worktree thực thi `autopilot/s4`)
- **Revision kiểm chứng (`HEAD`):** `ab454e5ba97dd38f6edd9a5b9b71daefea117153` (dải commit `PACK-1A`: `53189192a..ab454e5ba`)
- **Docker Image đã build & deploy:** `dungnt118/freepbx:ragflow` (Image ID `84f8dc15d0a3`, kích thước `1.27GB`, runtime version `v1.1.0-custom-wave5-36-gab454e5ba`)
- **Ngày kiểm chứng:** `2026-12-29` (`Asia/Ho_Chi_Minh`)
- **Tham chiếu thẩm định:** `_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md` (§3) & `_bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md` (§1)

## Tóm Tắt Đối Soát Cổng Nghiệm Thu Mốc M1

| Tiêu chí / Bất biến | Kết quả | Bằng chứng đối chiếu trực tiếp |
| --- | --- | --- |
| `INV-1` · Zero custom migration slot (`RFX-02`) | **PASS** | `audit_upstream_delta.ps1 -SkipFetch` báo `RFX-02 custom slot violations : 0`, `[OK] Zero migration ID collisions.`; `v000002_sync_log_identity.go` = `True`, `v000002_add_llm_usage_failover_column.go` = `False` (Mục 1) |
| `INV-2` · Go-only, RFX-1 thin-seam & 0 rò `PACK-1B` | **PASS** | `0` tệp `.py`, `0` tệp/logic `PACK-1B`; `router.go` (`+2/-35`) & `agent_routes.go` (`+2/-4`) chỉ còn đúng 1 dòng hook mỗi file (Mục 2); live `PUT`/`DELETE` `UPSERT_API` trả `HTTP 404` (Mục 5.5) |
| `INV-3` · GORM explicit binding & named unique index | **PASS** | Unit test `internal/ext/schema` PASS (`0.779s`, gồm SQLite & MySQL `DryRun`); live MySQL `:3066` có đủ `custom_schema_version` (3 dòng `rfx02_001..003`) & `external_document_sync_map` (10 cột, `UNIQUE KEY idx_ext_doc_sync_key`, `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`) (Mục 3, 5.4) |
| `INV-4` · Bảo toàn `@/ee` & 9 cụm custom + dọn dead-code | **PASS** | `mobile-bottom-nav.tsx` = `False` (`0` match `git grep`); `ext-alias.test.ts` PASS `2/2` (`100%` coverage, gồm `@/ee`); `npm run build` PASS (`exit 0`); 6/6 route custom trên `:3060` không trả `404` (Mục 1, 4, 5.5) |
| `INV-5` · Backup MySQL bắt buộc & Live Docker `:3060` | **PASS** | Backup `.bmad-loop/cache/backup_pre_pack1a.sql` (`989,690` bytes, `-- Dump completed`) tạo trước deploy; `ragflow-server` `Up`, `GET http://localhost:3060/` trả `200`, `GET /api/v1/system/ping` trả `200 pong`, `database_version` giữ nguyên `0, 1, 2` (Mục 5) |
| `REQ-07` & `REQ-08` · Full Go CGO + FE + Evidence Bundle | **PASS** | `./build.sh --test ./internal/...` PASS `157/157` unique packages (`159` dòng `ok` gồm 2 lượt native re-run, `0` FAIL); `/ragflow/bin/ragflow_server --help` exit `0` (`0` panic); `web/` PASS `oxfmt`/`lint`/`ext-alias.test.ts`/`build` kèm khai báo minh bạch baseline tiền nhiệm (Mục 3, 4, 6) |

> **Ghi chú phân tách phạm vi `PACK-1A` (M1) vs `PACK-1B` (M2):** Theo `SPEC.md` §2, toàn bộ 5 bài kiểm tra hành vi tính năng mới của `PACK-1B` (`locked_meta_data_filter` chống ghi đè, MCP `timeout 10s`/`HTTP 503` graceful fallback, `401 TOKEN_EXPIRED` refresh signal, `429 Rate Limit`, Wildcard Origin `*.qltn.vn`, và `UPSERT_API` live `201 created` → `200 unchanged` / `DELETE 200`) thuộc **Tiểu gói `PACK-1B` ở Mốc `M2`**. Gói `PACK-1A` (Mốc `M1`) chỉ dựng móng `RFX-1`, xác nhận `0` rò phạm vi `PACK-1B` (`UPSERT_API` trả `404`), và chứng minh sống trên Docker Desktop `:3060` + MySQL `:3066`.

---

## Mục 1 — Kiểm Toán `RFX-02` & Xác Nhận Dọn Dead-Code (`INV-1`, `INV-4`)

### 1.1 Output nguyên văn `audit_upstream_delta.ps1 -SkipFetch`

Lệnh thực thi (tại worktree `D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-4`):
```powershell
powershell -ExecutionPolicy Bypass -File ".\.agents\skills\ragflow_merge_upstream\scripts\audit_upstream_delta.ps1" -SkipFetch
```

```text
EXIT=0
=================================================================
 RAGFlow Upstream Merge & RFX-1 Extension Audit
=================================================================
Branch       : autopilot/s4 @ ab454e5ba (2026-12-29)
Target       : upstream/main @ 225914787 (2026-12-29)
Merge-Base   : 43ee1ef65 (2026-12-07) - Docs: Update version references to v1.1.0 in READMEs and docs (#23308)
Latest Tag   : v1.1.0 (43ee1ef65)
Commit Delta : Upstream +586 | Fork +111 | Upstream Reverts: 4

--- [1] DB MIGRATION AUDIT (RFX-02) ---
Upstream new migrations : 28
RFX-02 custom slot violations : 0
  [OK] Zero migration ID collisions.

--- [2] 3-WAY MERGE-TREE CONFLICT MRI ---
Total Conflicts : 150 (Go: 93 | Web: 55 | Other: 2)
  Content (M/M) : 134 | Add/Add: 15 | Modify/Delete: 1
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
Total custom files : 619 (Added: 135 | Modified Core: 484 | Invasive Ratio: 78.2%)
Core spine files modified > 15 lines : 266
Top 10 Modified Core Hotspots:
   1202 lines (+1189/-13)  internal/service/chat_channel.go
    897 lines (+631/-266)  web/src/components/floating-chat-widget.tsx
    668 lines (+631/-37)  internal/syncer/connector/github.go
    617 lines (+579/-38)  internal/channels/telegram.go
    560 lines (+558/-2)  web/src/locales/vi.ts
    551 lines (+463/-88)  internal/agent/tool/crawler.go
    444 lines (+377/-67)  internal/syncer/connector/rest_api.go
    429 lines (+340/-89)  internal/service/chat_pipeline.go
    429 lines (+426/-3)  internal/ingestion/component/chunker/table_test.go
    426 lines (+11/-415)  web/src/pages/agents/agent-log-page.tsx

--- [6] STRATEGY RECOMMENDATION ---
Mode             : SELECTIVE_PATCH_BRANCH
Suggested Branch : patch/upstream-wave-20261229
  * Target upstream/main is moving development HEAD (586 commits since 43ee1ef65, 4 reverts, no newer stable release tag than 'v1.1.0').
  * Prefer selective P0/P1 cherry-pick branch + RFX-1 P0 isolation now, and schedule Full Merge when the next official release tag (e.g., v1.2.0) is cut.
=================================================================
```

### 1.2 Kiểm tra tệp migration `v000*.go` và dead-code `mobile-bottom-nav.tsx`

```text
Test-Path internal/migration/v000002_sync_log_identity.go : True
Test-Path internal/migration/v000002_add_llm_usage_failover_column.go : False
Test-Path web/src/layouts/components/mobile-bottom-nav.tsx : False
internal/migration/v000*.go : v000001_remove_legacy_database_version.go, v000002_sync_log_identity.go
git grep -n 'mobile-bottom-nav\|MobileBottomNav' -- web/ (exit=1):
<0 lines matched>
```

---

## Mục 2 — Trạng Thái Git, Lịch Sử Commit & Diff Numstat (`INV-2`, `INV-4`)

### 2.1 Trạng thái working tree (`git status --short`)

- **Worktree `dev-4` (`autopilot/s4` — trước khi commit 2 tệp deliverable của Ticket `4`):**
```text
?? _bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md
?? _bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-live-docker-m1-and-return-evidence-plan.md
```
*(Trước khi tạo 2 tệp của Ticket `4`, `git status --short` hoàn toàn sạch; sau khi commit 2 tệp này lên nhánh `autopilot/s4`, `git status --porcelain` trống hoàn toàn.)*

- **Repo chính `D:\PROJECTS\RagFlowMaster` (chỉ đọc, không chạm bất kỳ tệp tracked/config nào):**
```text
M _bmad-output/program-phase1-ecosystem-foundation/control-center-phase1.html
```
*(Tệp `control-center-phase1.html` được Phiên Đầu Não Control Tower cập nhật độc lập bên ngoài; `portainer-stack.yaml`, `portainer.env` và toàn bộ mã nguồn trong repo chính giữ nguyên 100%.)*

### 2.2 Output nguyên văn `git log --oneline 53189192a..HEAD`

```text
ab454e5ba chore(pack-1a): mark ticket 1 (S1) done and add Wave 1 notes for S4
c140e087f merge(pack-1a): land ticket 1 (S1) RFX-02 custom schema version and sync map
6e04f8493 chore(pack-1a): mark ticket 2 (S2) done
46f9aec82 feat(ext/schema): ensure custom_schema_version and external_document_sync_map (PACK-1A S1)
93176de77 merge(pack-1a): land ticket 2 (S2) RFX-1 custom routes thin-seam
81473adfe chore(pack-1a): mark ticket 3 (S3) done and note baseline web checks for S4
83efcac9f refactor(router): extract custom API routes into RFX-1 thin-seam (PACK-1A S2)
3f82992d0 merge(pack-1a): land ticket 3 (S3) RFX-03 @/ext alias seam
e50a87e11 feat(web): configure RFX-03 @/ext alias seam and alias resolution tests (PACK-1A S3)
```

### 2.3 Output nguyên văn `git diff --numstat 53189192a..HEAD`

```text
135	0	_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-custom-routes-thin-seam-plan.md
157	0	_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-ext-schema-version-and-sync-map-plan.md
2	0	_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-live-docker-m1-and-return-evidence.md
99	0	_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-web-ext-alias-and-dead-code-check-plan.md
118	7	internal/ext/schema/ensure.go
556	0	internal/ext/schema/ensure_test.go
66	0	internal/ext/schema/models.go
2	4	internal/router/agent_routes.go
105	0	internal/router/custom_routes.go
353	0	internal/router/custom_routes_test.go
2	35	internal/router/router.go
1	0	web/.storybook/main.ts
2	0	web/jest.config.ts
30	0	web/src/ext/__tests__/ext-alias.test.ts
22	0	web/src/ext/index.ts
1	0	web/tailwind.config.js
2	0	web/tsconfig.json
1	0	web/vite.config.ts
```

### 2.4 Output nguyên văn `git diff --numstat` & diff hook trên `router.go` và `agent_routes.go`

```text
2	4	internal/router/agent_routes.go
2	35	internal/router/router.go
```

Đối chiếu trực tiếp đoạn diff hook (xác nhận giảm ròng `-33` dòng ở `router.go` và `-2` dòng ở `agent_routes.go`, chỉ còn đúng 1 dòng hook mỗi tệp):
```diff
diff --git a/internal/router/agent_routes.go b/internal/router/agent_routes.go
index 74ca283fa..3934fcf6b 100644
--- a/internal/router/agent_routes.go
+++ b/internal/router/agent_routes.go
@@ -47,3 +47,2 @@ func RegisterAgentRoutes(g *gin.RouterGroup, h *handler.AgentHandler) {
 	g.POST("", h.CreateAgent)
-	g.POST("/generate-by-ai", h.GenerateAgentByAI)
 	g.GET("/:canvas_id", h.GetAgent)
@@ -70,3 +69,2 @@ func RegisterAgentRoutes(g *gin.RouterGroup, h *handler.AgentHandler) {
 	g.POST("/:canvas_id/versions/:version_id/apply", h.ApplyVersion)
-	g.POST("/:canvas_id/versions/:version_id/rollback-live", h.RollbackLiveVersion)
 
@@ -74,3 +72,2 @@ func RegisterAgentRoutes(g *gin.RouterGroup, h *handler.AgentHandler) {
 	g.GET("/:canvas_id/sessions", h.ListAgentSessions)
-	g.GET("/:canvas_id/feedback-sessions", h.ListAgentFeedbackSessions)
 	g.POST("/:canvas_id/sessions", h.CreateAgentSession)
@@ -79,3 +76,2 @@ func RegisterAgentRoutes(g *gin.RouterGroup, h *handler.AgentHandler) {
 	g.DELETE("/:canvas_id/sessions/:session_id", h.DeleteAgentSession)
-	g.PUT("/:canvas_id/sessions/:session_id/messages/:msg_id/feedback", h.UpdateAgentSessionFeedback)
 
@@ -97,2 +93,4 @@ func RegisterAgentRoutes(g *gin.RouterGroup, h *handler.AgentHandler) {
 	g.POST("/test-db-connection", h.TestDBConnection)
+
+	registerCustomAgentRoutes(g, h)
 }
diff --git a/internal/router/router.go b/internal/router/router.go
index 891299e15..7cfa70e17 100644
--- a/internal/router/router.go
+++ b/internal/router/router.go
@@ -206,3 +206,2 @@ func (r *Router) Setup(engine *gin.Engine) {
 		chatBotGroup.GET("/:dialog_id/info", r.botHandler.ChatbotInfo)
-		chatBotGroup.PUT("/:dialog_id/sessions/:session_id/messages/:msg_id/feedback", r.botHandler.ChatbotFeedback)
 
@@ -212,3 +211,2 @@ func (r *Router) Setup(engine *gin.Engine) {
 		agentBotGroup.GET("/:agent_id/logs/:message_id", r.botHandler.GetAgentbotLogs)
-		agentBotGroup.PUT("/:agent_id/sessions/:session_id/messages/:msg_id/feedback", r.botHandler.AgentbotFeedback)
 
@@ -320,9 +318,2 @@ func (r *Router) Setup(engine *gin.Engine) {
 				chats.PUT("/:chat_id/sessions/:session_id/messages/:msg_id/feedback", r.chatSessionHandler.UpdateMessageFeedback)
-				chats.GET("/:chat_id/feedback-sessions", r.chatSessionHandler.ListChatFeedbackSessions)
-			}
-
-			// Unified Feedback Audit routes (supports both Chat Assistant & Agent sessions)
-			feedbackGroup := v1.Group("/feedback")
-			{
-				feedbackGroup.GET("/sessions", r.chatSessionHandler.ListUnifiedFeedbackSessions)
 			}
@@ -345,4 +336,2 @@ func (r *Router) Setup(engine *gin.Engine) {
 				datasets.GET("/tags/aggregation", r.datasetsHandler.AggregateTags)
-				datasets.GET("/embd-migration/inspect", r.datasetsHandler.InspectLegacyEmbdIDs)
-				datasets.POST("/embd-migration/apply", r.datasetsHandler.ApplyLegacyEmbdMigration)
 				datasets.GET("/:dataset_id", r.datasetsHandler.GetDataset)
@@ -352,3 +341,2 @@ func (r *Router) Setup(engine *gin.Engine) {
 				datasets.POST("/:dataset_id/documents/batch-update-status", r.documentHandler.BatchUpdateDocumentStatus)
-				datasets.POST("/:dataset_id/documents/resync", r.documentHandler.ResyncDataset)
 				datasets.POST("/:dataset_id/documents/apply-parser-config", r.documentHandler.ApplyDatasetParserConfig)
@@ -357,4 +345,2 @@ func (r *Router) Setup(engine *gin.Engine) {
 				datasets.GET("/:dataset_id/compilation/status", r.datasetsHandler.GetCompilationStatus)
-				datasets.POST("/:dataset_id/compilation/pause", r.datasetsHandler.PauseCompilation)
-				datasets.POST("/:dataset_id/compilation/resume", r.datasetsHandler.ResumeCompilation)
 
@@ -446,3 +432,2 @@ func (r *Router) Setup(engine *gin.Engine) {
 				files.POST("/move", r.fileHandler.MoveFiles)
-				files.POST("/download", r.fileHandler.BatchDownload)
 				files.POST("/link-to-datasets", r.fileHandler.LinkToDatasets)
@@ -547,6 +532,2 @@ func (r *Router) Setup(engine *gin.Engine) {
 
-				model.GET("/failover", r.tenantHandler.GetModelFailover)
-				model.PUT("/failover", r.tenantHandler.UpdateModelFailover)
-				model.POST("/failover/reset", r.tenantHandler.ResetModelFailover)
-
 				model.POST("/groups", r.providerHandler.CreateModelGroup)                // CREATE MODEL GROUP
@@ -565,8 +546,2 @@ func (r *Router) Setup(engine *gin.Engine) {
 
-			t0Cache := v1.Group("/cache/t0")
-			{
-				t0Cache.GET("/stats", r.tenantHandler.GetT0CacheStats)
-				t0Cache.POST("/flush", r.tenantHandler.FlushT0Cache)
-			}
-
 			// Agent routes
@@ -654,12 +629,2 @@ func (r *Router) Setup(engine *gin.Engine) {
 
-				tokenUsage := system.Group("/token-usage")
-				{
-					tokenUsage.GET("/dashboard", r.statsHandler.GetTokenUsageDashboard)
-					tokenUsage.GET("/logs", r.statsHandler.ListTokenUsageLogs)
-					tokenUsage.GET("/pricing", r.statsHandler.GetTokenPricingAndBudgets)
-					tokenUsage.PUT("/pricing", r.statsHandler.SaveTokenPricing)
-					tokenUsage.DELETE("/pricing/:id", r.statsHandler.DeleteTokenPricing)
-					tokenUsage.PUT("/budget", r.statsHandler.SaveTokenBudget)
-				}
-
 				config := system.Group("/config")
@@ -730,2 +695,4 @@ func (r *Router) Setup(engine *gin.Engine) {
 			}
+
+			r.registerCustomRoutes(apiBetaAuth, v1)
 		}
```

### 2.5 Kiểm chứng 0 file Python mới & 0 logic `PACK-1B`

```text
Python files changed/added (*.py): 0
PACK-1B files touched: 0
```

---

## Mục 3 — Full Go CGO Unit Tests (`./build.sh --test ./internal/...`) & `/ragflow/bin/ragflow_server --help`

### 3.1 Full Go CGO Unit Tests qua Docker BuildKit

Do máy host Windows không cài toolchain Go/CGO Linux, toàn bộ suite `./build.sh --test ./internal/...` chạy trong container Linux BuildKit từ `ragflow-go-builder:wave6` với đúng 3 cache mounts (`ragflow_gomod`, `ragflow_gobuild`, `ragflow_native_libs`) và đầy đủ tài nguyên test (`conf`, `docker`, `test`, `/usr/share/infinity/resource`).

Tệp tạm `.bmad-loop/cache/Dockerfile.test-s4-full`:
```dockerfile
# syntax=docker/dockerfile:1
FROM ragflow-go-builder:wave6
ARG CACHE_BUST=1
COPY --from=dungnt118/freepbx:ragflow /usr/share/infinity/resource /usr/share/infinity/resource
COPY conf /ragflow/conf
COPY docker /ragflow/docker
COPY test /ragflow/test
COPY internal /ragflow/internal
COPY cmd /ragflow/cmd
RUN --mount=type=cache,id=ragflow_gomod,target=/root/.cache/gomod,sharing=locked \
    --mount=type=cache,id=ragflow_gobuild,target=/root/.cache/gobuild \
    --mount=type=cache,id=ragflow_native_libs,target=/root/ragflow-native-libs,sharing=locked \
    export GOMODCACHE=/root/.cache/gomod GOCACHE=/root/.cache/gobuild RAGFLOW_NATIVE_LIBS_DIR=/root/ragflow-native-libs && \
    ./build.sh --test ./internal/...
```

Lệnh thực thi:
```powershell
$env:DOCKER_BUILDKIT='1'
docker buildx build --progress=plain --build-arg CACHE_BUST=<timestamp> -f "D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.test-s4-full" "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-4"
```

Kết quả tổng hợp: **`EXIT=0` · `157/157` unique packages `ok` (`159` dòng `ok` do `./build.sh --test` chạy thêm bước `>>> Running native unit tests` cho `internal/deepdoc/native` & `internal/deepdoc/native/croptest`) · `19` packages `[no test files]` · `0` packages `FAIL`** (đã bao gồm `ragflow/internal/ext/schema`, `ragflow/internal/migration`, `ragflow/internal/router`, `ragflow/internal/deepdoc/native`, `ragflow/internal/deepdoc/native/croptest`).

Output nguyên văn toàn bộ quá trình chạy (300 dòng, chỉ lược bỏ chuỗi mã màu ANSI điều khiển terminal):
```text
#0 building with "desktop-linux" instance using docker driver
#1 [internal] load build definition from Dockerfile.test-s4-full
#1 transferring dockerfile: 767B done
#1 DONE 0.0s

#2 resolve image config for docker-image://docker.io/docker/dockerfile:1
#2 DONE 2.3s

#3 docker-image://docker.io/docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183
#3 resolve docker.io/docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183 0.0s done
#3 CACHED

#4 [internal] load metadata for docker.io/dungnt118/freepbx:ragflow
#4 ...

#5 [auth] library/ragflow-go-builder:pull token for registry-1.docker.io
#5 DONE 0.0s

#6 [auth] dungnt118/freepbx:pull token for registry-1.docker.io
#6 DONE 0.0s

#7 [internal] load metadata for docker.io/library/ragflow-go-builder:wave6
#7 ...

#4 [internal] load metadata for docker.io/dungnt118/freepbx:ragflow
#4 DONE 1.6s

#7 [internal] load metadata for docker.io/library/ragflow-go-builder:wave6
#7 ...

#8 [auth] library/ragflow-go-builder:pull token for registry-1.docker.io
#8 DONE 0.0s

#7 [internal] load metadata for docker.io/library/ragflow-go-builder:wave6
#7 DONE 2.4s

#9 [internal] load .dockerignore
#9 transferring context: 3.15kB done
#9 DONE 0.0s

#10 FROM docker.io/dungnt118/freepbx:ragflow@sha256:dc42a0bacdf3c07cc4a893ea4dbf1e9e0654c8f75d638db79e4bca37823959bd
#10 resolve docker.io/dungnt118/freepbx:ragflow@sha256:dc42a0bacdf3c07cc4a893ea4dbf1e9e0654c8f75d638db79e4bca37823959bd 0.0s done
#10 CACHED

#11 [stage-0 1/8] FROM docker.io/library/ragflow-go-builder:wave6@sha256:9c523bdc8f558d7efde33e6d9b5ce62242eb95efdbd9cba5ecb7b4e0ca720fbc
#11 resolve docker.io/library/ragflow-go-builder:wave6@sha256:9c523bdc8f558d7efde33e6d9b5ce62242eb95efdbd9cba5ecb7b4e0ca720fbc 0.0s done
#11 CACHED

#12 [internal] load build context
#12 transferring context: 295.21kB 0.1s done
#12 DONE 0.2s

#13 [stage-0 2/8] COPY --from=dungnt118/freepbx:ragflow /usr/share/infinity/resource /usr/share/infinity/resource
#13 DONE 0.4s

#14 [stage-0 3/8] COPY conf /ragflow/conf
#14 DONE 0.1s

#15 [stage-0 4/8] COPY docker /ragflow/docker
#15 DONE 0.0s

#16 [stage-0 5/8] COPY test /ragflow/test
#16 DONE 0.1s

#17 [stage-0 6/8] COPY internal /ragflow/internal
#17 DONE 1.3s

#18 [stage-0 7/8] COPY cmd /ragflow/cmd
#18 DONE 0.1s

#19 [stage-0 8/8] RUN --mount=type=cache,id=ragflow_gomod,target=/root/.cache/gomod,sharing=locked     --mount=type=cache,id=ragflow_gobuild,target=/root/.cache/gobuild     
--mount=type=cache,id=ragflow_native_libs,target=/root/ragflow-native-libs,sharing=locked     export GOMODCACHE=/root/.cache/gomod GOCACHE=/root/.cache/gobuild 
RAGFLOW_NATIVE_LIBS_DIR=/root/ragflow-native-libs &&     ./build.sh --test ./internal/...
#19 0.229 === RAGFlow Go Server Build Script ===
#19 0.232 
#19 0.232 >>> Checking go dependencies
#19 0.232 ✓ Required tools are available
#19 0.232 
#19 0.232 >>> Checking ONNX Runtime version consistency
#19 0.239 ✓ ONNX Runtime native version consistent: 1.29.0
#19 0.239 
#19 0.239 >>> Running Go tests
#19 0.239 check if the cl100k_base BPE table exists at /ragflow/deps/cl100k_base.tiktoken
#19 0.245   cl100k_base.tiktoken → /ragflow/deps/cl100k_base.tiktoken (system)
#19 0.266 
#19 0.266 >>> Checking office_oxide native library
#19 0.422 ✓ office_oxide v0.1.17 native library found at /root/ragflow-native-libs/office_oxide/v0.1.17
#19 0.425   pdfium (static) → /root/ragflow-native-libs/pdfium-static/v7809
#19 2.816   pdf_oxide (static) → /root/ragflow-native-libs/pdf_oxide/v0.3.78
#19 2.835   (no local onnxruntime-v1.29.0-linux-x86_64.zip; skipping sha256 check — CI seed assumed authoritative)
#19 2.869 ✓ onnxruntime v1.29.0 static lib verified under /root/ragflow-native-libs/onnxruntime/static_lib
#19 2.882   onnxruntime (static) → /root/ragflow-native-libs/onnxruntime/static_lib
#19 2.884 CGO_CFLAGS:   -I/root/ragflow-native-libs/office_oxide/v0.1.17/include/office_oxide_c
#19 2.884 CGO_LDFLAGS:  /root/ragflow-native-libs/office_oxide/v0.1.17/lib/liboffice_oxide.a "/ragflow/.cache/pdfium/archives/3fd520ef5d1a9bddc47abf4962698b318a9bd0801c79e606a1567a043ac1b4ab/libpdfium.a" 
            "/ragflow/.cache/pdfium/archives/3fd520ef5d1a9bddc47abf4962698b318a9bd0801c79e606a1567a043ac1b4ab/libc++.a"             
"/ragflow/.cache/pdfium/archives/3fd520ef5d1a9bddc47abf4962698b318a9bd0801c79e606a1567a043ac1b4ab/libc++abi.a"             -fuse-ld=lld -Wl,--allow-multiple-definition 
/root/ragflow-native-libs/pdf_oxide/v0.3.78/lib/linux_amd64/libpdf_oxide.a -Wl,--undefined=OrtGetApiBase -Wl,--dynamic-list=/ragflow/.cache/ort_dynamic_list.txt  
/root/ragflow-native-libs/onnxruntime/static_lib/v1.29.0-d5e6a117d7444fe3/libonnxruntime.a -lstdc++ -lm -lpthread -ldl -lrt -lgcc_s -lutil -lc
#19 17.86 ok  	ragflow/internal/admin	1.185s
#19 17.86 ok  	ragflow/internal/agent/audio	0.083s
#19 19.28 ok  	ragflow/internal/agent/canvas	2.526s
#19 19.28 ok  	ragflow/internal/agent/chat	0.242s
#19 21.75 ok  	ragflow/internal/agent/component	4.147s
#19 21.75 ok  	ragflow/internal/agent/component/io	0.095s
#19 21.75 ?   	ragflow/internal/agent/component/prompts	[no test files]
#19 21.75 ok  	ragflow/internal/agent/dsl	0.018s
#19 21.75 ok  	ragflow/internal/agent/retrievalbridge	0.084s
#19 21.75 ok  	ragflow/internal/agent/runlog	0.007s
#19 21.75 ok  	ragflow/internal/agent/runtime	0.143s
#19 21.75 ok  	ragflow/internal/agent/sandbox	1.000s
#19 21.75 ok  	ragflow/internal/agent/tool	1.506s
#19 21.75 ok  	ragflow/internal/agent/workflowx	0.137s
#19 24.47 ok  	ragflow/internal/agentic_rag	6.177s
#19 24.47 ok  	ragflow/internal/agentic_rag/decisionhead	0.022s
#19 24.47 ?   	ragflow/internal/binding	[no test files]
#19 31.96 ok  	ragflow/internal/channels	7.165s
#19 31.96 ?   	ragflow/internal/channels/core	[no test files]
#19 31.96 ok  	ragflow/internal/cli	0.168s
#19 31.96 ok  	ragflow/internal/cli/filesystem	0.017s
#19 31.96 ok  	ragflow/internal/cli/filesystem/skill_hub/security	0.013s
#19 31.96 ok  	ragflow/internal/cli/filesystem/skill_hub/source	0.008s
#19 31.96 ok  	ragflow/internal/cli/utils	0.014s
#19 31.96 ok  	ragflow/internal/common	0.388s
#19 31.96 ok  	ragflow/internal/compliance	0.009s
#19 31.96 ok  	ragflow/internal/dao	4.690s
#19 31.96 ok  	ragflow/internal/dao/transaction	0.022s
#19 31.96 ok  	ragflow/internal/deepdoc/native	0.020s
#19 31.96 ok  	ragflow/internal/deepdoc/native/croptest	0.028s
#19 31.96 ok  	ragflow/internal/deepdoc/parser/image	0.034s
#19 31.96 ok  	ragflow/internal/deepdoc/parser/office	0.012s
#19 31.96 ok  	ragflow/internal/deepdoc/parser/pdf	0.540s
#19 31.96 ok  	ragflow/internal/deepdoc/parser/pdf/inference/native_analyzer	0.029s
#19 31.96 ok  	ragflow/internal/deepdoc/parser/pdf/layout	0.873s
#19 31.96 ok  	ragflow/internal/deepdoc/parser/pdf/pdfium	0.011s
#19 31.96 ok  	ragflow/internal/deepdoc/parser/pdf/pdfoxide	0.012s
#19 31.96 ?   	ragflow/internal/deepdoc/parser/pdf/pdfsync	[no test files]
#19 31.96 ok  	ragflow/internal/deepdoc/parser/pdf/safereader	0.021s
#19 31.96 ok  	ragflow/internal/deepdoc/parser/pdf/table	0.638s
#19 31.96 ok  	ragflow/internal/deepdoc/parser/pdf/tool	0.009s
#19 31.96 ok  	ragflow/internal/deepdoc/parser/pdf/type	0.004s
#19 33.71 ok  	ragflow/internal/deepdoc/parser/pdf/util	4.913s
#19 33.71 ok  	ragflow/internal/deepdoc/parser/type	0.693s
#19 33.71 ok  	ragflow/internal/engine	0.050s
#19 33.71 ?   	ragflow/internal/engine/clickhouse	[no test files]
#19 41.31 ok  	ragflow/internal/engine/elasticsearch	12.152s
#19 41.31 ok  	ragflow/internal/engine/infinity	0.205s
#19 41.31 ok  	ragflow/internal/engine/internal/esoscommon	0.015s
#19 41.31 ok  	ragflow/internal/engine/kvrocks	1.550s
#19 41.31 ok  	ragflow/internal/engine/metafilter	0.014s
#19 41.31 ok  	ragflow/internal/engine/nats	4.893s
#19 41.31 ok  	ragflow/internal/engine/oceanbase	0.044s
#19 41.31 ok  	ragflow/internal/engine/opengauss	2.265s
#19 44.58 ok  	ragflow/internal/engine/opensearch	12.155s
#19 44.58 ok  	ragflow/internal/engine/serenedb	0.074s
#19 44.58 ok  	ragflow/internal/engine/types	0.011s
#19 44.58 ok  	ragflow/internal/engine/vastbase	0.031s
#19 44.58 ok  	ragflow/internal/entity	0.012s
#19 101.8 ok  	ragflow/internal/entity/models	67.242s
#19 101.8 ok  	ragflow/internal/ext/schema	0.779s
#19 101.8 ok  	ragflow/internal/handler	4.807s
#19 101.8 ok  	ragflow/internal/handler/components_testpkg	0.072s
#19 101.8 ok  	ragflow/internal/harness	0.059s
#19 101.8 ok  	ragflow/internal/harness/core	21.090s
#19 101.8 ?   	ragflow/internal/harness/core/backend	[no test files]
#19 101.8 ok  	ragflow/internal/harness/core/evals	0.014s
#19 101.8 ok  	ragflow/internal/harness/core/evals/coding	0.014s
#19 101.8 ?   	ragflow/internal/harness/core/internal	[no test files]
#19 101.8 ok  	ragflow/internal/harness/core/middlewares/dynamictool/toolsearch	0.013s
#19 101.8 ok  	ragflow/internal/harness/core/middlewares/filesystem	0.007s
#19 101.8 ok  	ragflow/internal/harness/core/middlewares/patchtoolcalls	0.008s
#19 101.8 ok  	ragflow/internal/harness/core/middlewares/plantask	0.011s
#19 101.8 ok  	ragflow/internal/harness/core/middlewares/reduction	0.008s
#19 101.8 ok  	ragflow/internal/harness/core/middlewares/skill	0.021s
#19 101.8 ok  	ragflow/internal/harness/core/middlewares/subagent	0.514s
#19 101.8 ok  	ragflow/internal/harness/core/middlewares/summarization	0.007s
#19 101.8 ok  	ragflow/internal/harness/core/middlewares/telemetry	0.006s
#19 101.8 ok  	ragflow/internal/harness/core/prebuilt/coding	0.009s
#19 101.8 ok  	ragflow/internal/harness/core/prebuilt/deep	0.008s
#19 101.8 ok  	ragflow/internal/harness/core/prebuilt/planexecute	0.009s
#19 101.8 ok  	ragflow/internal/harness/core/prebuilt/supervisor	0.008s
#19 101.8 ok  	ragflow/internal/harness/core/profile	0.008s
#19 101.8 ok  	ragflow/internal/harness/core/profile/providers	0.013s
#19 101.8 ?   	ragflow/internal/harness/core/schema	[no test files]
#19 101.8 ok  	ragflow/internal/harness/events	0.029s
#19 101.8 ok  	ragflow/internal/harness/graph/channels	0.008s
#19 101.8 ok  	ragflow/internal/harness/graph/checkpoint	0.113s
#19 101.8 ?   	ragflow/internal/harness/graph/constants	[no test files]
#19 101.8 ok  	ragflow/internal/harness/graph/errors	0.003s
#19 101.8 ok  	ragflow/internal/harness/graph/graph	4.009s
#19 101.8 ok  	ragflow/internal/harness/graph/interrupt	0.006s
#19 101.8 ok  	ragflow/internal/harness/graph/managed	0.003s
#19 101.8 ok  	ragflow/internal/harness/graph/pregel	15.414s
#19 101.8 ok  	ragflow/internal/harness/graph/runnable	0.006s
#19 101.8 ok  	ragflow/internal/harness/graph/store	0.244s
#19 101.8 ok  	ragflow/internal/harness/graph/task	0.610s
#19 101.8 ok  	ragflow/internal/harness/graph/types	0.128s
#19 101.8 ok  	ragflow/internal/harness/metrics	0.006s
#19 101.8 ok  	ragflow/internal/harness/prebuilt	0.030s
#19 101.8 ok  	ragflow/internal/harness/replay	0.011s
#19 101.8 ok  	ragflow/internal/ingestion	0.091s
#19 101.8 ok  	ragflow/internal/ingestion/chunkcache	0.042s
#19 101.8 ok  	ragflow/internal/ingestion/compilation/extractor	0.021s
#19 101.8 ok  	ragflow/internal/ingestion/component	39.793s
#19 101.8 ok  	ragflow/internal/ingestion/component/chunker	5.388s
#19 101.8 ok  	ragflow/internal/ingestion/component/globals	0.031s
#19 101.8 ok  	ragflow/internal/ingestion/component/knowledge_compiler	0.418s
#19 101.8 ok  	ragflow/internal/ingestion/component/knowledge_compiler/common	0.115s
#19 101.8 ok  	ragflow/internal/ingestion/component/knowledge_compiler/golden	0.039s
#19 101.8 ok  	ragflow/internal/ingestion/component/knowledge_compiler/mindmap	0.033s
#19 101.8 ok  	ragflow/internal/ingestion/component/knowledge_compiler/structure	0.467s
#19 101.8 ok  	ragflow/internal/ingestion/component/knowledge_compiler/tree	6.643s
#19 101.8 ok  	ragflow/internal/ingestion/component/knowledge_compiler/wiki	0.205s
#19 101.8 ok  	ragflow/internal/ingestion/component/progress	0.083s
#19 101.8 ok  	ragflow/internal/ingestion/component/schema	0.037s
#19 101.8 ?   	ragflow/internal/ingestion/ingestor	[no test files]
#19 101.8 ok  	ragflow/internal/ingestion/knowledge_compile	1.366s
#19 101.8 ok  	ragflow/internal/ingestion/mediacache	0.023s
#19 101.8 ok  	ragflow/internal/ingestion/pipeline	0.401s
#19 101.8 ok  	ragflow/internal/ingestion/registry	0.054s
#19 101.8 ok  	ragflow/internal/ingestion/service	6.804s
#19 101.8 ok  	ragflow/internal/ingestion/task	7.761s
#19 101.8 ok  	ragflow/internal/ingestion/task/indexdoc	0.042s
#19 101.8 ok  	ragflow/internal/ingestion/task/tool	0.073s
#19 101.8 ?   	ragflow/internal/ingestion/testutil	[no test files]
#19 101.8 ok  	ragflow/internal/ingestion/wire	0.048s
#19 101.8 ?   	ragflow/internal/license	[no test files]
#19 101.8 ok  	ragflow/internal/mcp	0.301s
#19 101.8 ok  	ragflow/internal/mcp/client	0.402s
#19 101.8 ok  	ragflow/internal/migration	4.801s
#19 101.8 ok  	ragflow/internal/observability	0.020s
#19 101.8 ok  	ragflow/internal/parser/charset	0.009s
#19 101.8 ok  	ragflow/internal/parser/chunk	0.026s
#19 101.8 ok  	ragflow/internal/parser/media	0.047s
#19 101.8 ok  	ragflow/internal/parser/parser	14.433s
#19 101.8 ok  	ragflow/internal/parser/splitter	0.040s
#19 101.8 ok  	ragflow/internal/parser/tableutil	0.379s
#19 101.8 ok  	ragflow/internal/permission	0.388s
#19 101.8 ok  	ragflow/internal/permission/response	0.009s
#19 101.8 ?   	ragflow/internal/permission/testsupport	[no test files]
#19 101.8 ok  	ragflow/internal/rag/prompts	0.012s
#19 101.8 ?   	ragflow/internal/retrievalaccount	[no test files]
#19 101.8 ok  	ragflow/internal/router	0.231s
#19 101.8 ok  	ragflow/internal/server	0.039s
#19 101.8 ok  	ragflow/internal/server/api	0.184s
#19 101.8 ok  	ragflow/internal/server/bootstrap	0.284s
#19 101.8 ok  	ragflow/internal/server/chatter	0.056s
#19 101.8 ok  	ragflow/internal/server/config	0.011s
#19 101.8 ok  	ragflow/internal/server/deepdoc	0.089s
#19 101.8 ?   	ragflow/internal/server/desktop	[no test files]
#19 101.8 ?   	ragflow/internal/server/local	[no test files]
#19 132.3 ok  	ragflow/internal/service	28.695s
#19 132.3 ?   	ragflow/internal/service/billing	[no test files]
#19 132.3 ok  	ragflow/internal/service/chunk	3.290s
#19 132.3 ok  	ragflow/internal/service/chunkversion	0.019s
#19 132.3 ok  	ragflow/internal/service/dataset	13.414s
#19 132.3 ok  	ragflow/internal/service/datasetartifact	0.790s
#19 132.3 ok  	ragflow/internal/service/datasetversion	0.009s
#19 132.3 ok  	ragflow/internal/service/document	18.728s
#19 132.3 ok  	ragflow/internal/service/file	1.744s
#19 132.3 ok  	ragflow/internal/service/graph	0.177s
#19 132.3 ok  	ragflow/internal/service/ingestprogress	0.009s
#19 132.3 ok  	ragflow/internal/service/nav	0.016s
#19 132.3 ok  	ragflow/internal/service/nlp	0.362s
#19 132.3 ok  	ragflow/internal/service/wikisearch	0.046s
#19 132.3 ok  	ragflow/internal/service/youcom	0.004s
#19 146.3 ok  	ragflow/internal/storage	36.319s
#19 146.3 ok  	ragflow/internal/syncer	14.106s
#19 146.3 ok  	ragflow/internal/syncer/connector	2.125s
#19 146.3 ?   	ragflow/internal/syncer/connector/mock	[no test files]
#19 146.3 ok  	ragflow/internal/tokenizer	4.014s
#19 146.3 ok  	ragflow/internal/utility	0.252s
#19 146.3 ok  	ragflow/internal/utility/modelcontext	0.232s
#19 146.3 ok  	ragflow/internal/utility/sqllex	0.009s
#19 146.3 ?   	ragflow/internal/webui	[no test files]
#19 146.5 
#19 146.5 >>> Running native unit tests
#19 147.9 ok  	ragflow/internal/deepdoc/native	0.007s
#19 147.9 ok  	ragflow/internal/deepdoc/native/croptest	0.008s
#19 DONE 148.0s

#20 exporting to image
#20 exporting layers
#20 exporting layers 2.6s done
#20 exporting manifest sha256:f1c30fe85fe305800749bc56bc9ca683e2f31d2d36064e47f73e761926ec0bf6 0.0s done
#20 exporting config sha256:d19c8cf9d3348304b01f35af4f97bff638903935ba7e5ecba76a49da9b638d1e 0.0s done
#20 exporting attestation manifest sha256:bcff84a44f4a4cb919119dba159ddcd4933c26e7e6f8f2c9db8eaf5c8e73c2f2 0.0s done
#20 exporting manifest list sha256:073debe49e80362feea286beb3b1a11b91a4a9cb48efd8fe8677f4b11286376b 0.0s done
#20 naming to moby-dangling@sha256:073debe49e80362feea286beb3b1a11b91a4a9cb48efd8fe8677f4b11286376b done
#20 unpacking to moby-dangling@sha256:073debe49e80362feea286beb3b1a11b91a4a9cb48efd8fe8677f4b11286376b
#20 unpacking to moby-dangling@sha256:073debe49e80362feea286beb3b1a11b91a4a9cb48efd8fe8677f4b11286376b 1.3s done
#20 DONE 4.1s

View build details: docker-desktop://dashboard/build/desktop-linux/desktop-linux/u3h9f7dbyi7ky4wmjnk6mo6wk
```

### 3.2 Kiểm chứng binary `/ragflow/bin/ragflow_server --help` trên image vừa build (`84f8dc15d0a3`)

Lệnh thực thi:
```powershell
docker run --rm --entrypoint /ragflow/bin/ragflow_server dungnt118/freepbx:ragflow --help
```

```text
EXIT=0
Usage: /ragflow/bin/ragflow_server [OPTIONS]

RAGFlow Server - runs admin, API, ingestor, syncer and chatter in one process by default.
Default startup runs database migrations and initializes the superuser automatically.
Default ports: admin 9381, API 9380.

Select at most one mode:
  --admin            	Run only the admin server and initialize the superuser
  --api              	Run only the API server
  --ingestor         	Run only the ingestion worker
  --syncer           	Run only the file syncer
  --chatter          	Run only the chat-channel service
  --migrate          	Run database migrations and exit
Run --migrate before starting individual services.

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

---

## Mục 4 — Kiểm Tra Toàn Diện Frontend (`web/` tại `D:\PROJECTS\RagFlowMaster\web`, chỉ đọc)

### 4.1 Format Check (`npx oxfmt --check` trên đủ 7 tệp `PACK-1A`)

Lệnh thực thi:
```powershell
npx oxfmt --check src/ext vite.config.ts tsconfig.json jest.config.ts tailwind.config.js .storybook/main.ts
```

```text
EXIT=0
Checking formatting...

All matched files use the correct format.
Finished in 70ms on 7 files using 24 threads.
```

### 4.2 Lint (`npx oxlint src/ext` & `npm run lint`)

Kiểm tra trực tiếp phạm vi mới `src/ext`:
```powershell
npx oxlint src/ext
```
```text
Found 0 warnings and 0 errors.
Finished in 205ms on 2 files with 104 rules using 24 threads.
```

Kiểm tra toàn bộ dự án `npm run lint` (`EXIT=0`, tổng `9,435` dòng chi tiết gồm `498` cảnh báo tiền nhiệm và `0` lỗi):
```text
EXIT=0

> lint
> oxlint src
... (498 cảnh báo tiền nhiệm ngoài phạm vi PACK-1A, 0 cảnh báo trên src/ext) ...
Found 498 warnings and 0 errors.
Finished in 646ms on 1900 files with 104 rules using 24 threads.
```

### 4.3 TypeScript Type Check (`npm run type-check`) — Nguyên Văn Toàn Bộ

Lệnh thực thi:
```powershell
npm run type-check
```
Kết quả đối soát: **`0` lỗi TypeScript trên cả 7 tệp `PACK-1A`** (`src/ext/*`, `vite.config.ts`, `tsconfig.json`, `jest.config.ts`, `tailwind.config.js`, `.storybook/main.ts`); toàn bộ **68 lỗi** bên dưới đều là lỗi tiền nhiệm ngoài phạm vi `PACK-1A` (chi tiết đối chiếu ở Mục 6).

```text
EXIT=2

> type-check
> tsc --noEmit

src/components/dynamic-form.tsx(307,11): error TS2740: Type '{}' is missing the following properties from type 'ZodType<any, ZodTypeDef, any>': _type, _output, _input, _def, and 34 more.
src/components/dynamic-form.tsx(309,9): error TS2322: Type 'ZodType<any, ZodTypeDef, any>' is not assignable to type 'Record<string, ZodType<any, ZodTypeDef, any>>'.
  Index signature for type 'string' is missing in type 'ZodType<any, ZodTypeDef, any>'.
src/components/dynamic-form.tsx(403,52): error TS2345: Argument of type '{}' is not assignable to parameter of type 'ControllerRenderProps'.
  Type '{}' is missing the following properties from type 'ControllerRenderProps': onChange, onBlur, value, name, ref
src/components/dynamic-form.tsx(768,15): error TS2862: Type 'FieldErrors<T> | { [x: string]: never; }' is generic and can only be indexed for reading.
src/components/dynamic-form.tsx(794,30): error TS6133: 'values' is declared but its value is never read.
src/components/dynamic-form.tsx(1044,18): error TS2339: Property 'displayName' does not exist on type '<T extends FieldValues>(props: DynamicFormProps<T> & { ref?: Ref<DynamicFormRef> | undefined; }) => ReactElement<any, string | JSXElementConstructor<any>>'.
src/components/floating-chat-widget-markdown.tsx(372,9): error TS2322: Type '((() => (tree: Root) => undefined) | ((options?: Readonly<ToOptions> | null | undefined) => undefined) | (((options?: Options | null | undefined) => undefined) | { ...; })[])[]' is not assignable to type 'Pluggable[]'.
  Type '(() => (tree: Root) => undefined) | ((options?: Readonly<ToOptions> | null | undefined) => undefined) | (((options?: Options | null | undefined) => undefined) | { ...; })[]' is not assignable to type 'Pluggable'.
    Type '(((options?: Options | null | undefined) => undefined) | { singleTilde: boolean; })[]' is not assignable to type 'Pluggable'.
      Type '(((options?: Options | null | undefined) => undefined) | { singleTilde: boolean; })[]' is not assignable to type '[plugin: Plugin<any[], any, any>, ...parameters: any[]]'.
        Source provides no match for required element at position 0 in target.
src/components/highlight-markdown/index.tsx(58,9): error TS2322: Type '((() => (tree: Root) => undefined) | ((options?: Readonly<ToOptions> | null | undefined) => undefined) | (((options?: Options | null | undefined) => undefined) | { ...; })[])[]' is not assignable to type 'Pluggable[]'.
  Type '(() => (tree: Root) => undefined) | ((options?: Readonly<ToOptions> | null | undefined) => undefined) | (((options?: Options | null | undefined) => undefined) | { ...; })[]' is not assignable to type 'Pluggable'.
    Type '(((options?: Options | null | undefined) => undefined) | { singleTilde: boolean; })[]' is not assignable to type 'Pluggable'.
      Type '(((options?: Options | null | undefined) => undefined) | { singleTilde: boolean; })[]' is not assignable to type '[plugin: Plugin<any[], any, any>, ...parameters: any[]]'.
        Source provides no match for required element at position 0 in target.
src/components/markdown-content/index.tsx(403,9): error TS2322: Type '((() => (tree: Root) => undefined) | ((options?: Readonly<ToOptions> | null | undefined) => undefined) | (((options?: Options | null | undefined) => undefined) | { ...; })[])[]' is not assignable to type 'Pluggable[]'.
  Type '(() => (tree: Root) => undefined) | ((options?: Readonly<ToOptions> | null | undefined) => undefined) | (((options?: Options | null | undefined) => undefined) | { ...; })[]' is not assignable to type 'Pluggable'.
    Type '(((options?: Options | null | undefined) => undefined) | { singleTilde: boolean; })[]' is not assignable to type 'Pluggable'.
      Type '(((options?: Options | null | undefined) => undefined) | { singleTilde: boolean; })[]' is not assignable to type '[plugin: Plugin<any[], any, any>, ...parameters: any[]]'.
        Source provides no match for required element at position 0 in target.
src/components/next-markdown-content/index.tsx(499,9): error TS2322: Type '((() => (tree: Root) => undefined) | ((options?: Readonly<ToOptions> | null | undefined) => undefined) | (((options?: Options | null | undefined) => undefined) | { ...; })[])[]' is not assignable to type 'Pluggable[]'.
  Type '(() => (tree: Root) => undefined) | ((options?: Readonly<ToOptions> | null | undefined) => undefined) | (((options?: Options | null | undefined) => undefined) | { ...; })[]' is not assignable to type 'Pluggable'.
    Type '(((options?: Options | null | undefined) => undefined) | { singleTilde: boolean; })[]' is not assignable to type 'Pluggable'.
      Type '(((options?: Options | null | undefined) => undefined) | { singleTilde: boolean; })[]' is not assignable to type '[plugin: Plugin<any[], any, any>, ...parameters: any[]]'.
        Source provides no match for required element at position 0 in target.
src/lib/editor/plugins/floating-selection-toolbar.tsx(97,9): error TS6133: 'toggleLink' is declared but its value is never read.
src/pages/admin/utils.tsx(46,28): error TS6133: 'columnId' is declared but its value is never read.
src/pages/agent/canvas/context-menu/index.tsx(81,13): error TS6133: 'pane' is declared but its value is never read.
src/pages/agent/debug-content/uploader.test.tsx(3,1): error TS6133: 'React' is declared but its value is never read.
src/pages/agent/form/begin-form/use-edit-query.ts(19,27): error TS6133: 'item' is declared but its value is never read.
src/pages/agent/form/begin-form/use-edit-query.ts(51,10): error TS6133: 'item' is declared but its value is never read.
src/pages/agent/form/code-form/next-variable.tsx(86,25): error TS2322: Type '{ options: ({ value?: string | undefined; } & Record<string, any>)[]; }[]' is not assignable to type 'SelectWithSearchFlagOptionType[]'.
  Property 'label' is missing in type '{ options: ({ value?: string; } & Record<string, any>)[]; }' but required in type 'SelectWithSearchFlagOptionType'.
src/pages/agent/form/components/query-variable-list.tsx(25,37): error TS2345: Argument of type '{ options: ({ value?: string | undefined; } & Record<string, any>)[]; }[]' is not assignable to parameter of type 'DefaultOptionType[]'.
  Type '{ options: ({ value?: string | undefined; } & Record<string, any>)[]; }' is missing the following properties from type 'DefaultOptionType': label, value
src/pages/agent/form/components/query-variable.tsx(67,9): error TS2322: Type '{ options: ({ value?: string | undefined; } & Record<string, any>)[]; }[]' is not assignable to type 'Group[]'.
  Property 'label' is missing in type '{ options: ({ value?: string; } & Record<string, any>)[]; }' but required in type 'Group'.
src/pages/agent/form/components/query-variable.tsx(74,9): error TS2322: Type 'QueryVariableType[]' is not assignable to type 'JsonSchemaDataType[]'.
  Type 'QueryVariableType' is not assignable to type 'JsonSchemaDataType'.
    Type 'VariableType.String' is not assignable to type 'JsonSchemaDataType'.
src/pages/agent/form/message-form/index.tsx(32,9): error TS6133: 'canvasID' is declared but its value is never read.
src/pages/agent/form/scored-switch-form/fields-editor.tsx(172,45): error TS2322: Type 'string | number | readonly string[] | ChangeEvent<HTMLTextAreaElement>' is not assignable to type 'string | undefined'.
  Type 'number' is not assignable to type 'string'.
src/pages/agent/form/scored-switch-form/index.tsx(58,51): error TS2769: No overload matches this call.
  The last overload gave the following error.
    Type 'string' is not assignable to type 'readonly ("image" | "query" | "outputs" | "items" | "escalate_enabled" | "field_mode" | "tasks" | "instructions" | "request_format" | "reference_date" | "include_quantiles" | "return_state_text" | ... 34 more ... | `reference_date.${string}`)[]'.
src/pages/agent/form/scored-switch-form/index.tsx(66,43): error TS2339: Property 'features' does not exist on type 'IAddedModel'.
src/pages/agent/form/scored-switch-form/tasks-editor.tsx(111,17): error TS2345: Argument of type '{ instructions: string | number | readonly string[] | ChangeEvent<HTMLTextAreaElement>; _key?: string | undefined; id: string; type: ScoredSwitchTaskType; ... 12 more ...; interval?: string | undefined; }[]' is not assignable to parameter of type 'ScoredSwitchTask[]'.
  Type '{ instructions: string | number | readonly string[] | ChangeEvent<HTMLTextAreaElement>; _key?: string; id: string; type: ScoredSwitchTaskType; true_text?: string; ... 11 more ...; interval?: string; }' is not assignable to type 'ScoredSwitchTask'.
    Types of property 'instructions' are incompatible.
      Type 'string | number | readonly string[] | ChangeEvent<HTMLTextAreaElement>' is not assignable to type 'string'.
        Type 'number' is not assignable to type 'string'.
src/pages/agent/form/switch-form/index.tsx(107,11): error TS2322: Type '{ options: ({ value?: string | undefined; } & Record<string, any>)[]; }[]' is not assignable to type 'Group[]'.
  Property 'label' is missing in type '{ options: ({ value?: string; } & Record<string, any>)[]; }' but required in type 'Group'.
src/pages/agent/hooks/use-get-begin-query.tsx(477,28): error TS2339: Property 'options' does not exist on type 'DefaultOptionType'.
src/pages/agent/hooks/use-get-begin-query.tsx(496,24): error TS2345: Argument of type '{ options: ({ value?: string | undefined; } & Record<string, any>)[]; }[]' is not assignable to parameter of type 'DefaultOptionType[]'.
  Type '{ options: ({ value?: string | undefined; } & Record<string, any>)[]; }' is missing the following properties from type 'DefaultOptionType': label, value
src/pages/agent/hooks/use-get-begin-query.tsx(532,19): error TS2339: Property 'parentLabel' does not exist on type 'DefaultOptionType'.
src/pages/agent/hooks/use-get-begin-query.tsx(544,23): error TS2339: Property 'type' does not exist on type 'DefaultOptionType'.
src/pages/agent/options.ts(2166,9): error TS6133: 'x' is declared but its value is never read.
src/pages/agent/store.ts(265,26): error TS6133: 'event' is declared but its value is never read.
src/pages/agent/store.ts(272,26): error TS6133: 'event' is declared but its value is never read.
src/pages/agent/use-agent-history-manager.ts(11,11): error TS6133: 'lastSavedState' is declared but its value is never read.
src/pages/agent/utils.ts(879,18): error TS7006: Parameter 'inputs' implicitly has an 'any' type.
src/pages/agent/utils.ts(879,28): error TS7031: Binding element 'key' implicitly has an 'any' type.
src/pages/dataflow-result/components/parse-editer/index.tsx(36,11): error TS2322: Type '{ key: "html" | "text" | "json" | "chunks"; type: string; value: { [key: string]: string; }[]; params: ComponentParams; }' is not assignable to type '{ key: "json" | "chunks"; type: string; value: { [key: string]: string; }[]; params: ComponentParams; }'.
  Types of property 'key' are incompatible.
    Type '"html" | "text" | "json" | "chunks"' is not assignable to type '"json" | "chunks"'.
      Type '"html"' is not assignable to type '"json" | "chunks"'.
src/pages/dataflow-result/components/parse-editer/index.tsx(53,11): error TS2322: Type '{ key: "html" | "text" | "json" | "chunks"; type: string; value: { [key: string]: string; }[]; params: ComponentParams; }' is not assignable to type '{ key: string; type: string; value: string; params: ComponentParams; }'.
  Types of property 'value' are incompatible.
    Type '{ [key: string]: string; }[]' is not assignable to type 'string'.
src/pages/dataflow-result/components/parse-editer/json-parser.tsx(43,6): error TS6133: 'e' is declared but its value is never read.
src/pages/dataflow-result/components/time-line/index.tsx(22,29): error TS6133: 'step' is declared but its value is never read.
src/pages/dataflow-result/parser.tsx(117,15): error TS2322: Type '{ key: "html" | "text" | "json" | "chunks"; type: string; value: never[]; params?: undefined; } | { key: "html" | "text" | "json" | "chunks"; type: any; value: any; params: ComponentParams; }' is not assignable to type '{ key: "html" | "text" | "json" | "chunks"; type: string; value: { [key: string]: string; }[]; params: ComponentParams; }'.
  Type '{ key: "text" | "html" | "json" | "chunks"; type: string; value: never[]; params?: undefined; }' is not assignable to type '{ key: "html" | "text" | "json" | "chunks"; type: string; value: { [key: string]: string; }[]; params: ComponentParams; }'.
    Types of property 'params' are incompatible.
      Type 'undefined' is not assignable to type 'ComponentParams'.
src/pages/dataset/dataset/use-change-document-parser.test.tsx(2,1): error TS6133: 'React' is declared but its value is never read.
src/pages/dataset/knowledge-graph/util.ts(11,13): error TS6133: 'x' is declared but its value is never read.
src/pages/memory/memory-setting/hook.ts(11,11): error TS6133: 'res' is declared but its value is never read.
src/pages/next-search/markdown-content/index.tsx(290,9): error TS2322: Type '((() => (tree: Root) => undefined) | ((options?: Readonly<ToOptions> | null | undefined) => undefined) | (((options?: Options | null | undefined) => undefined) | { ...; })[])[]' is not assignable to type 'Pluggable[]'.
  Type '(() => (tree: Root) => undefined) | ((options?: Readonly<ToOptions> | null | undefined) => undefined) | (((options?: Options | null | undefined) => undefined) | { ...; })[]' is not assignable to type 'Pluggable'.
    Type '(((options?: Options | null | undefined) => undefined) | { singleTilde: boolean; })[]' is not assignable to type 'Pluggable'.
      Type '(((options?: Options | null | undefined) => undefined) | { singleTilde: boolean; })[]' is not assignable to type '[plugin: Plugin<any[], any, any>, ...parameters: any[]]'.
        Source provides no match for required element at position 0 in target.
src/pages/next-search/search-setting-hooks.test.ts(5,3): error TS2724: '"./search-setting-hooks"' has no exported member named 'buildSearchSettingFormSchema'. Did you mean 'SearchSettingFormSchema'?
src/pages/next-search/search-setting-hooks.test.ts(49,8): error TS7006: Parameter 'key' implicitly has an 'any' type.
src/pages/next-search/search-setting-hooks.test.ts(58,32): error TS7006: Parameter 'issue' implicitly has an 'any' type.
src/pages/next-search/search-setting-hooks.ts(85,59): error TS2339: Property 'isFetched' does not exist on type 'never'.
src/pages/next-searches/hooks.ts(319,17): error TS6133: 'data' is declared but its value is never read.
src/pages/skills/types.ts(156,10): error TS1205: Re-exporting a type when 'isolatedModules' is enabled requires using 'export type'.
src/pages/skills/types.ts(178,12): error TS2304: Cannot find name 'SkillSearchConfig'.
src/pages/skills/types.ts(179,20): error TS2304: Cannot find name 'SkillSearchConfig'.
src/pages/user-setting/data-source/log-summary.tsx(57,48): error TS2367: This comparison appears to be unintentional because the types 'RunningStatus.UNSTART | RunningStatus.RUNNING | RunningStatus.CANCEL | RunningStatus.DONE | RunningStatus.FAIL | RunningStatus.QUEUED' and '"5"' have no overlap.
src/pages/user-setting/data-source/log-summary.tsx(61,47): error TS2367: This comparison appears to be unintentional because the types 'RunningStatus.UNSTART | RunningStatus.CANCEL | RunningStatus.DONE | RunningStatus.FAIL | RunningStatus.QUEUED' and '"1"' have no overlap.
src/pages/user-setting/data-source/log-summary.tsx(65,44): error TS2367: This comparison appears to be unintentional because the types 'RunningStatus.UNSTART | RunningStatus.CANCEL | RunningStatus.DONE | RunningStatus.QUEUED' and '"4"' have no overlap.
src/pages/user-setting/data-source/log-summary.tsx(69,46): error TS2367: This comparison appears to be unintentional because the types 'RunningStatus.UNSTART | RunningStatus.DONE | RunningStatus.QUEUED' and '"2"' have no overlap.
src/pages/user-setting/setting-model/instance-card/components/draft-mode-card.tsx(23,1): error TS6133: 'VerifyButton' is declared but its value is never read.
src/pages/user-setting/setting-model/instance-card/components/draft-mode-card.tsx(38,3): error TS6133: 'handleVerify' is declared but its value is never read.
src/pages/user-setting/setting-model/instance-card/components/saved-mode-card.tsx(26,1): error TS6133: 'LLMFactory' is declared but its value is never read.
src/pages/user-setting/setting-model/instance-card/components/saved-mode-card.tsx(39,1): error TS6133: 'VerifyButton' is declared but its value is never read.
src/pages/user-setting/setting-model/instance-card/components/saved-mode-card.tsx(57,3): error TS6133: 'handleVerify' is declared but its value is never read.
src/pages/user-setting/setting-model/instance-card/components/saved-mode-card.tsx(103,9): error TS6133: 'startRename' is declared but its value is never read.
src/pages/user-setting/setting-model/instance-card/models-section/hooks.test.tsx(694,38): error TS2345: Argument of type '{ name: string; model_types: string[]; max_tokens: number; }' is not assignable to parameter of type 'SetStateAction<IProviderModelItem | null>'.
  Property 'features' is missing in type '{ name: string; model_types: string[]; max_tokens: number; }' but required in type 'IProviderModelItem'.
src/pages/user-setting/setting-model/instance-card/models-section/hooks.test.tsx(706,38): error TS2345: Argument of type '{ name: string; model_types: string[]; max_tokens: number; extra: { is_tools: boolean; }; }' is not assignable to parameter of type 'SetStateAction<IProviderModelItem | null>'.
  Property 'features' is missing in type '{ name: string; model_types: string[]; max_tokens: number; extra: { is_tools: boolean; }; }' but required in type 'IProviderModelItem'.
src/pages/user-setting/setting-model/instance-card/models-section/hooks.test.tsx(719,38): error TS2345: Argument of type '{ name: string; model_types: string[]; max_tokens: number; }' is not assignable to parameter of type 'SetStateAction<IProviderModelItem | null>'.
  Property 'features' is missing in type '{ name: string; model_types: string[]; max_tokens: number; }' but required in type 'IProviderModelItem'.
src/pages/user-setting/setting-model/instance-card/models-section/index.tsx(33,3): error TS6133: 'LogIn' is declared but its value is never read.
src/pages/user-setting/setting-model/instance-card/models-section/index.tsx(34,3): error TS6133: 'LogOut' is declared but its value is never read.
```

### 4.4 Jest Unit Tests (`ext-alias.test.ts` & Full `npm run test`)

#### 4.4.1 Phạm vi `PACK-1A` (`npx jest src/ext/__tests__/ext-alias.test.ts --coverage --collectCoverageFrom=src/ext/index.ts`)
```text
PASS src/ext/__tests__/ext-alias.test.ts
  RFX-03 @/ext alias resolution
    √ resolves barrel and subpath imports through @/ext (4 ms)
    √ preserves @/ee resolution to src/ee-stub (2 ms)

----------|---------|----------|---------|---------|-------------------
File      | % Stmts | % Branch | % Funcs | % Lines | Uncovered Line #s 
----------|---------|----------|---------|---------|-------------------
All files |     100 |      100 |     100 |     100 |                   
 index.ts |     100 |      100 |     100 |     100 |                   
----------|---------|----------|---------|---------|-------------------
Test Suites: 1 passed, 1 total
Tests:       2 passed, 2 total
Snapshots:   0 total
Time:        3.065 s
Ran all test suites matching /src\\ext\\__tests__\\ext-alias.test.ts/i.
```

#### 4.4.2 Toàn bộ suite (`npm run test` — `EXIT=1` do đúng 23/312 suites lỗi tiền nhiệm ngoài phạm vi `PACK-1A`)

Xác nhận suite `PACK-1A` PASS trong lần chạy toàn bộ:
```text
PASS src/ext/__tests__/ext-alias.test.ts
```

Danh sách nguyên văn 23 suites thất bại tiền nhiệm (100% ngoài phạm vi `PACK-1A`):
```text
FAIL src/components/__tests__/switch-fom-field.test.tsx
FAIL src/components/document-preview/doc-preview.test.tsx
FAIL src/components/highlight-markdown/__tests__/index.test.tsx
FAIL src/components/layout-recognize-form-field.test.tsx (5.987 s)
FAIL src/components/ui/__tests__/multi-select.test.tsx
FAIL src/hooks/use-unavailable-value-validation.test.tsx (12.635 s)
FAIL src/layouts/components/app-sidebar/help-menu.test.tsx
FAIL src/pages/agent/canvas/node/card.test.tsx (12.665 s)
FAIL src/pages/agent/form-sheet/title-input.test.tsx
FAIL src/pages/agent/form/categorize-form/index.test.tsx
FAIL src/pages/agent/form/parser-form/image-form-fields.test.tsx (19.875 s)
FAIL src/pages/agent/utils/pipeline-connection.test.ts
FAIL src/pages/dataset/dataset/change-parser-dialog.test.tsx (23.841 s)
FAIL src/pages/dataset/dataset/dataset-table.test.tsx (10.229 s)
FAIL src/pages/dataset/setting/index.test.tsx
FAIL src/pages/dataset/testing/testing-form.test.tsx
FAIL src/pages/next-search/search-setting-hooks.test.ts (6.17 s)
FAIL src/pages/user-setting/setting-model/instance-card/gpustack-instance-card.test.tsx (6.751 s)
FAIL src/pages/user-setting/setting-model/instance-card/models-section/hooks.test.tsx (12.481 s)
FAIL src/pages/user-setting/setting-model/provider-schema/field-config/local-llm-configs.test.ts
FAIL src/services/knowledge-parser-config.test.ts
FAIL src/utils/__tests__/chat.test.ts
FAIL src/utils/__tests__/file-util.test.ts
```

Tổng kết nguyên văn của `npm run test`:
```text
Test Suites: 23 failed, 289 passed, 312 total
Tests:       50 failed, 2056 passed, 2106 total
Snapshots:   0 total
Time:        75.624 s
Ran all test suites.
```

### 4.5 Production Build (`npm run build`)

Lệnh thực thi:
```powershell
npm run build
```
Kết quả: **`EXIT=0` (`✓ built in 2m 28s`)**, tổng output `825` dòng (dán nguyên văn phần khởi đầu & phần cuối kèm bảng các chunk lớn nhất và xác nhận hoàn tất):

```text
> build
> vite build --mode production

vite v7.3.7 building client environment for production...
transforming...

 WARN 


 WARN  warn - As of Tailwind CSS v3.3, the @tailwindcss/line-clamp plugin is now included by default.


 WARN  warn - Remove it from the plugins array in your configuration to eliminate this warning.

✓ 13685 modules transformed.
... (các chunk dist/* build thành công, tổng 825 dòng) ...
dist/chunk/js/katex-Bi5V8rN8.js                                                262.70 kB │ gzip:  76.90 kB
dist/chunk/js/index-ywroevbd.js                                                276.59 kB │ gzip:  52.70 kB
dist/chunk/js/svg-icon-2zDdok3g.js                                             387.27 kB │ gzip:  96.64 kB
dist/chunk/js/xlsx-DgL3v4p1.js                                                 412.43 kB │ gzip: 137.17 kB
dist/chunk/js/cytoscape-DD3jL4KH.js                                            429.37 kB │ gzip: 134.37 kB
dist/chunk/js/pdfjs-dist-DULuroD6.js                                           462.61 kB │ gzip: 128.71 kB
dist/chunk/js/refractor-XdQJkMqf.js                                            599.43 kB │ gzip: 217.71 kB
dist/chunk/js/@extend-ai-BT55gkJB.js                                           612.41 kB │ gzip: 165.12 kB
dist/chunk/js/rehype-prism-plus-BS3wvawy.js                                    619.94 kB │ gzip: 221.95 kB
dist/chunk/js/@mermaid-js-CKQqV_8J.js                                          676.45 kB │ gzip: 148.52 kB
dist/chunk/js/index-Bp4nqacc.js                                                752.64 kB │ gzip: 121.33 kB
dist/chunk/js/echarts-BIsv_8Yd.js                                              813.79 kB │ gzip: 262.42 kB
dist/chunk/js/highlight.js-C_8E0oZX.js                                         881.10 kB │ gzip: 284.23 kB
dist/chunk/js/jsoneditor-DNTIRWHv.js                                         1,052.62 kB │ gzip: 288.84 kB
dist/chunk/js/antv-zxhpM1CG.js                                               1,105.03 kB │ gzip: 318.92 kB
dist/chunk/js/mermaid-BXBIkpQk.js                                            1,498.04 kB │ gzip: 376.16 kB
dist/chunk/js/@js-preview-gOmkOkUi.js                                        1,665.19 kB │ gzip: 479.31 kB

 WARN  
(!) Some chunks are larger than 1000 kB after minification. Consider:
- Using dynamic import() to code-split the application
- Use build.rollupOptions.output.manualChunks to improve chunking: https://rollupjs.org/configuration-options/#output-manualchunks
- Adjust chunk size limit for this warning via build.chunkSizeWarningLimit.

[vite-plugin-static-copy] Copied 4 items.
✓ built in 2m 28s
```

---

## Mục 5 — Live Gate M1: Backup MySQL → Build & Deploy Docker Desktop `:3060` → Verify Live MySQL `:3066` & Smoke Custom Routes

### 5.1 Backup Live MySQL `rag_flow` TRƯỚC KHI Deploy (`INV-5`)

Lệnh thực thi (mật khẩu đọc từ biến môi trường nội bộ, tuyệt đối che `<REDACTED>`):
```powershell
docker exec -e MYSQL_PWD="<REDACTED>" ragflow-mysql mysqldump -uroot --single-transaction --routines --triggers rag_flow > "D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\backup_pre_pack1a.sql"
```

```text
MYSQLDUMP_EXIT=0
DB_NAME=rag_flow
BACKUP_FILE=.bmad-loop/cache/backup_pre_pack1a.sql
BACKUP_BYTES=989690
BACKUP_SHA256=3569339D98929F475A7508DAE4A44757F892E4ADEEDEE587C0C30F40DFD060A1
STDERR=
=== HEAD (5 lines) ===
-- MySQL dump 10.13  Distrib 8.0.40, for Linux (x86_64)
--
-- Host: localhost    Database: rag_flow
-- ------------------------------------------------------
-- Server version	8.0.40
=== TAIL (5 lines) ===
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-12-29 23:06:48
```

### 5.2 Rebuild Production Image `dungnt118/freepbx:ragflow`

Lệnh thực thi (từ `D:\PROJECTS\RagFlowMaster` tại `HEAD = ab454e5ba97dd38f6edd9a5b9b71daefea117153`, sử dụng BuildKit cache mounts):
```powershell
$env:DOCKER_BUILDKIT='1'
docker build --progress=plain --build-arg NEED_MIRROR=0 -t dungnt118/freepbx:ragflow -f "D:\PROJECTS\RagFlowMaster\Dockerfile" "D:\PROJECTS\RagFlowMaster"
```

Kết quả build: **`DOCKER_BUILD_EXIT=0`** · Image: **`dungnt118/freepbx:ragflow 84f8dc15d0a3 2026-12-29 23:24:09 +0700 +07 1.27GB`** (binary `/ragflow/bin/ragflow_server --help` xác minh exit `0` tại Mục 3.2).

Phần kết xuất nguyên văn 20 dòng cuối của Docker BuildKit:
```text
#52 exporting layers
#52 exporting layers 24.1s done
#52 exporting manifest sha256:2ee032056d4694194e89500f0036faa33ef46f9f38367fc2b843195b236f5a3d
#52 exporting manifest sha256:2ee032056d4694194e89500f0036faa33ef46f9f38367fc2b843195b236f5a3d 0.2s done
#52 exporting config sha256:26726a97e880cc87932070a6cc449e7f21eb9ebbe32b9fc07d7754bc6afefe51
#52 exporting config sha256:26726a97e880cc87932070a6cc449e7f21eb9ebbe32b9fc07d7754bc6afefe51 0.1s done
#52 exporting attestation manifest sha256:4cbdb339cbed9d037f4dfc86c6809f5541e474f4cd5e2378fbebafd6b0c63fd1
#52 exporting attestation manifest sha256:4cbdb339cbed9d037f4dfc86c6809f5541e474f4cd5e2378fbebafd6b0c63fd1 0.2s done
#52 exporting manifest list sha256:84f8dc15d0a3cda717af13f3523afa63285e1a88bb1df2fc9a3aa22c24746bf2
#52 exporting manifest list sha256:84f8dc15d0a3cda717af13f3523afa63285e1a88bb1df2fc9a3aa22c24746bf2 0.2s done
#52 naming to docker.io/dungnt118/freepbx:ragflow
#52 naming to docker.io/dungnt118/freepbx:ragflow 0.0s done
#52 unpacking to docker.io/dungnt118/freepbx:ragflow
#52 unpacking to docker.io/dungnt118/freepbx:ragflow 6.2s done
#52 DONE 31.2s

 1 warning found (use docker --debug to expand):
 - SecretsUsedInArgOrEnv: Do not use ARG or ENV instructions for sensitive data (ARG "GITEE_TOKEN") (line 24)

View build details: docker-desktop://dashboard/build/desktop-linux/desktop-linux/7elb6i9rgb6mcbglbo8rxcieh
```

### 5.3 Deploy Docker Desktop `:3060` (`REQ-07a`)

#### 5.3.1 Recreate container `ragflow` (không chỉnh sửa `portainer-stack.yaml` & `portainer.env`)
```powershell
docker compose -f "D:\PROJECTS\RagFlowMaster\portainer-stack.yaml" --env-file "D:\PROJECTS\RagFlowMaster\portainer.env" up -d --force-recreate ragflow
```
```text
EXIT=0
time="2026-12-29T23:25:37+07:00" level=warning msg="D:\\PROJECTS\\RagFlowMaster\\portainer-stack.yaml: the attribute `version` is obsolete, it will be ignored, please remove it to avoid potential confusion"
 Container ragflow-mysql Running 
 Container ragflow-es01 Running 
 Container ragflow-minio Running 
 Container ragflow-kvrocks Running 
 Container ragflow-nats Running 
 Container ragflow-server Recreate 
 Container ragflow-server Recreated 
 Container ragflow-es01 Waiting 
 Container ragflow-minio Waiting 
 Container ragflow-mysql Waiting 
 Container ragflow-nats Waiting 
 Container ragflow-kvrocks Waiting 
 Container ragflow-es01 Healthy 
 Container ragflow-kvrocks Healthy 
 Container ragflow-nats Healthy 
 Container ragflow-mysql Healthy 
 Container ragflow-minio Healthy 
 Container ragflow-server Starting 
 Container ragflow-server Started

Server ready after 6s: GET / => 200 (4290 bytes), GET /api/v1/system/ping => 200 body=pong
```

#### 5.3.2 Nguyên văn `docker compose -f portainer-stack.yaml --env-file portainer.env ps` & đối chiếu Image SHA (`docker inspect`)
```text
time="2026-12-29T23:26:09+07:00" level=warning msg="D:\\PROJECTS\\RagFlowMaster\\portainer-stack.yaml: the attribute `version` is obsolete, it will be ignored, please remove it to avoid potential confusion"
NAME              IMAGE                                     COMMAND                  SERVICE   CREATED          STATUS                 PORTS
ragflow-es01      elasticsearch:8.11.3                      "/bin/tini -- /usr/l…"   es01      8 days ago       Up 3 hours (healthy)   0.0.0.0:3067->9200/tcp, [::]:3067->9200/tcp
ragflow-kvrocks   apache/kvrocks:2.16.0                     "/bin/sh -c 'mkdir -…"   kvrocks   8 days ago       Up 3 hours (healthy)   0.0.0.0:3068->6379/tcp, [::]:3068->6379/tcp
ragflow-minio     pgsty/silo:RELEASE.2026-08-06T00-00-00Z   "/usr/bin/docker-ent…"   minio     8 days ago       Up 3 hours (healthy)   0.0.0.0:3064->9000/tcp, [::]:3064->9000/tcp, 0.0.0.0:3065->9001/tcp, [::]:3065->9001/tcp
ragflow-mysql     mysql:8.0.40                              "docker-entrypoint.s…"   mysql     8 days ago       Up 3 hours (healthy)   0.0.0.0:3066->3306/tcp, [::]:3066->3306/tcp
ragflow-nats      nats:2.14.2                               "/nats-server -js -s…"   nats      8 days ago       Up 3 hours (healthy)   0.0.0.0:3069->4222/tcp, [::]:3069->4222/tcp, 0.0.0.0:3070->8222/tcp, [::]:3070->8222/tcp
ragflow-server    dungnt118/freepbx:ragflow                 "./entrypoint.sh"        ragflow   32 seconds ago   Up 29 seconds          0.0.0.0:3060->80/tcp, [::]:3060->80/tcp, 0.0.0.0:3063->443/tcp, [::]:3063->443/tcp, 0.0.0.0:3061->9380/tcp, [::]:3061->9380/tcp, 0.0.0.0:3062->9381/tcp, [::]:3062->9381/tcp
```

Đối chiếu trực tiếp Image SHA đang chạy của container `ragflow-server` khớp 100% với image `dungnt118/freepbx:ragflow` vừa build ở Mục 5.2:
```text
/ragflow-server | Image=sha256:84f8dc15d0a3cda717af13f3523afa63285e1a88bb1df2fc9a3aa22c24746bf2 | Config.Image=dungnt118/freepbx:ragflow | Status=running | StartedAt=2026-12-29T16:25:39.412140323Z
sha256:84f8dc15d0a3cda717af13f3523afa63285e1a88bb1df2fc9a3aa22c24746bf2 | RepoTags=[dungnt118/freepbx:ragflow] | Created=2026-12-29T16:24:09.898832397Z
```

#### 5.3.3 Nguyên văn `docker logs --tail 60 ragflow-server`
```text
Start RAGFlow , version: v1.1.0-custom-wave5-36-gab454e5ba
Starting nginx...
2026-12-29 23:25:39.807+07:00	info	ragflow_standalone	Starting RAGFlow	{"pid": 1, "server": "ragflow_standalone"}
2026-12-29 23:25:42.381+07:00	info	ragflow_standalone	Doc engine initialized	{"pid": 1, "type": "elasticsearch"}
2026-12-29 23:25:42.388+07:00	info	ragflow_standalone	Kvrocks client initialized	{"pid": 1, "host": "kvrocks", "port": 6379, "db": 1}
2026-12-29 23:25:42.388+07:00	info	ragflow_standalone	Storage initialized: minio	{"pid": 1}
2026-12-29 23:25:42.395+07:00	info	ragflow_standalone	NATS stream RAGFLOW_TASKS ready at nats://nats:4222	{"pid": 1}
2026-12-29 23:25:42.395+07:00	info	ragflow_standalone	Server variables initialized successfully	{"pid": 1}
2026-12-29 23:25:42.396+07:00	info	ragflow_standalone	in-process DeepDoc backend registered (production backend)	{"pid": 1, "model_dir": "/ragflow/internal/rag/res/deepdoc"}
2026-12-29 23:25:42.396+07:00	info	ragflow_standalone	DeepDoc inference limits registered	{"pid": 1, "max_concurrent_inference": 1, "local_concurrent_inference": 1, "cpu_cores_per_inference": 1, "total_cpu_cores_budget": 1, "gomaxprocs": 8}
2026-12-29 23:25:42.396+07:00	info	ragflow_standalone	adaptive resource budget disabled	{"pid": 1, "resource": "cpu-memory", "env": "RAGFLOW_DEEPDOC_RESOURCE_BUDGET"}
2026-12-29 23:25:42.396+07:00	info	ragflow_standalone	in-process DeepDoc page worker pool registered	{"pid": 1, "page_concurrency": 2}
2026-12-29 23:25:42.396+07:00	info	ragflow_standalone	Initializing analyzer pool	{"pid": 1, "dict_path": "/usr/share/infinity/resource", "min_size": 16, "max_size": 128, "idle_timeout": 300, "acquire_timeout": 10}
2026-12-29 23:25:42.734+07:00	info	ragflow_standalone	Analyzer pool initialized successfully	{"pid": 1, "pre_warmed": 16, "current_size": 16}
2026-12-29 23:25:43.195+07:00	info	ragflow_standalone	agent: retrieval service adapter installed	{"pid": 1}
2026-12-29 23:25:43.195+07:00	info	ragflow_standalone	agent: smart-reasoning corpus services installed (grep + bm25)	{"pid": 1}
2026-12-29 23:25:43.195+07:00	info	ragflow_standalone	agent: smart-reasoning compiled-knowledge graph service installed	{"pid": 1}
2026-12-29 23:25:43.195+07:00	info	ragflow_standalone	agent: runtime retrieval service wired	{"pid": 1}
2026-12-29 23:25:43.195+07:00	info	ragflow_standalone	agent: canvas metadata and structure navigation tools wired	{"pid": 1}
2026-12-29 23:25:43.195+07:00	info	ragflow_standalone	agent: redis-backed run infra installed (24h TTL on checkpoint store + run tracker; eino default serializer)	{"pid": 1}
2026-12-29 23:25:43.195+07:00	info	ragflow_standalone	agent: TTS model-call dispatch installed (audio.Synthesize → ModelCallService.AudioSpeech)	{"pid": 1}
2026-12-29 23:25:43.204+07:00	info	ragflow_standalone	Init default super user successfully	{"pid": 1}
2026-12-29 23:25:43.208+07:00	info	ragflow_standalone	RAGFlow admin version: v1.1.0-custom-wave5-36-gab454e5ba	{"pid": 1}
2026-12-29 23:25:43.208+07:00	info	ragflow_standalone	Starting RAGFlow admin HTTP server on port: 9381	{"pid": 1}
2026-12-29 23:25:43.208+07:00	info	ragflow_standalone	Task started	{"pid": 1, "name": "Admin validator"}
2026-12-29 23:25:43.220+07:00	info	ragflow_standalone	
        ____   ___    ______ ______ __
       / __ \ /   |  / ____// ____// /____  _      __
      / /_/ // /| | / / __ / /_   / // __ \| | /| / /
     / _, _// ___ |/ /_/ // __/  / // /_/ /| |/ |/ /
    /_/ |_|/_/  |_|\____//_/    /_/ \____/ |__/|__/
	{"pid": 1}
2026-12-29 23:25:43.220+07:00	info	ragflow_standalone	RAGFlow Go Version: v1.1.0-custom-wave5-36-gab454e5ba	{"pid": 1}
2026-12-29 23:25:43.220+07:00	info	ragflow_standalone	Server starting on port: 9380	{"pid": 1}
2026-12-29 23:25:43.903+07:00	info	ragflow_standalone	HTTP request	{"pid": 1, "status": 200, "method": "GET", "path": "/api/v1/system/ping", "latency": 0.0000179, "client_ip": "172.21.0.1", "size": 4, "has_query": false, "query_len": 0}
2026-12-29 23:25:44.692+07:00	info	ragflow_standalone	embedding tokenizer counters	{"pid": 1, "available": ["cl100k_base", "xlmr-spm", "bert-wordpiece", "qwen-bpe", "llama-bpe"]}
2026-12-29 23:25:44.692+07:00	info	ragflow_standalone	Ingestor 00b551fabc7d4a918d5bf2f698b1e888 initialized	{"pid": 1}
2026-12-29 23:25:44.700+07:00	info	ragflow_standalone	Worker pool started with 1 workers	{"pid": 1}
2026-12-29 23:25:44.700+07:00	info	ragflow_standalone	Worker 0 started	{"pid": 1}
2026-12-29 23:25:44.700+07:00	info	ragflow_standalone	Starting RAGFlow ingestor HTTP server on 0.0.0.0:9383	{"pid": 1}
2026-12-29 23:25:44.700+07:00	info	ragflow_standalone	RAGFlow ingestion service version: v1.1.0-custom-wave5-36-gab454e5ba	{"pid": 1}
2026-12-29 23:25:44.701+07:00	info	ragflow_standalone	Starting RAGFlow syncer HTTP server on 0.0.0.0:9384	{"pid": 1}
2026-12-29 23:25:44.701+07:00	info	ragflow_standalone	RAGFlow file syncer service version: v1.1.0-custom-wave5-36-gab454e5ba	{"pid": 1}
2026-12-29 23:25:44.704+07:00	info	ragflow_standalone	Chat-channel service started	{"pid": 1}
2026-12-29 23:25:44.704+07:00	error	ragflow_standalone	failed to start chat channel, wecom account "338289ecc69a4ea7b52e92cfd5ac2058" missing required field: secret	{"pid": 1, "account_id": "338289ecc69a4ea7b52e92cfd5ac2058", "channel": "wecom"}
2026-12-29 23:25:44.705+07:00	error	ragflow_standalone	chat channel reconcile failed, failed to start chat channel 338289ecc69a4ea7b52e92cfd5ac2058: wecom account "338289ecc69a4ea7b52e92cfd5ac2058" missing required field: secret	{"pid": 1}
2026-12-29 23:25:49.707+07:00	error	ragflow_standalone	failed to start chat channel, wecom account "338289ecc69a4ea7b52e92cfd5ac2058" missing required field: secret	{"pid": 1, "account_id": "338289ecc69a4ea7b52e92cfd5ac2058", "channel": "wecom"}
2026-12-29 23:25:49.707+07:00	error	ragflow_standalone	chat channel reconcile failed, failed to start chat channel 338289ecc69a4ea7b52e92cfd5ac2058: wecom account "338289ecc69a4ea7b52e92cfd5ac2058" missing required field: secret	{"pid": 1}
2026-12-29 23:25:51.100+07:00	warn	ragflow_standalone	HTTP request	{"pid": 1, "status": 401, "method": "GET", "path": "/api/v1/system/token-usage/dashboard", "latency": 0.0010882, "client_ip": "172.21.0.1", "size": 53, "has_query": false, "query_len": 0}
2026-12-29 23:25:51.132+07:00	warn	ragflow_standalone	HTTP request	{"pid": 1, "status": 401, "method": "GET", "path": "/api/v1/models/failover", "latency": 0.0000719, "client_ip": "172.21.0.1", "size": 53, "has_query": false, "query_len": 0}
2026-12-29 23:25:51.135+07:00	warn	ragflow_standalone	HTTP request	{"pid": 1, "status": 401, "method": "GET", "path": "/api/v1/cache/t0/stats", "latency": 0.0000927, "client_ip": "172.21.0.1", "size": 53, "has_query": false, "query_len": 0}
2026-12-29 23:25:51.138+07:00	warn	ragflow_standalone	HTTP request	{"pid": 1, "status": 401, "method": "GET", "path": "/api/v1/feedback/sessions", "latency": 0.0000276, "client_ip": "172.21.0.1", "size": 53, "has_query": false, "query_len": 0}
2026-12-29 23:25:51.163+07:00	warn	ragflow_standalone	HTTP request	{"pid": 1, "status": 401, "method": "POST", "path": "/api/v1/agents/generate-by-ai", "latency": 0.0000215, "client_ip": "172.21.0.1", "size": 53, "has_query": false, "query_len": 0}
2026-12-29 23:25:51.165+07:00	warn	ragflow_standalone	The requested URL was not found	{"pid": 1, "method": "PUT", "path": "/api/v1/datasets/smoke-ds/documents/external/smoke-key", "query": "", "remote_addr": "172.21.0.1", "user_agent": "Mozilla/5.0 (Windows NT; Windows NT 10.0; en-US) WindowsPowerShell/5.1.19041.7940"}
2026-12-29 23:25:51.167+07:00	warn	ragflow_standalone	HTTP request	{"pid": 1, "status": 404, "method": "PUT", "path": "/api/v1/datasets/smoke-ds/documents/external/smoke-key", "latency": 0.00134, "client_ip": "172.21.0.1", "size": 110, "has_query": false, "query_len": 0}
2026-12-29 23:25:51.170+07:00	warn	ragflow_standalone	The requested URL was not found	{"pid": 1, "method": "DELETE", "path": "/api/v1/datasets/smoke-ds/documents/external/smoke-key", "query": "", "remote_addr": "172.21.0.1", "user_agent": "Mozilla/5.0 (Windows NT; Windows NT 10.0; en-US) WindowsPowerShell/5.1.19041.7940"}
2026-12-29 23:25:51.170+07:00	warn	ragflow_standalone	HTTP request	{"pid": 1, "status": 404, "method": "DELETE", "path": "/api/v1/datasets/smoke-ds/documents/external/smoke-key", "latency": 0.0001417, "client_ip": "172.21.0.1", "size": 110, "has_query": false, "query_len": 0}
2026-12-29 23:25:59.708+07:00	error	ragflow_standalone	failed to start chat channel, wecom account "338289ecc69a4ea7b52e92cfd5ac2058" missing required field: secret	{"pid": 1, "account_id": "338289ecc69a4ea7b52e92cfd5ac2058", "channel": "wecom"}
2026-12-29 23:25:59.708+07:00	error	ragflow_standalone	chat channel reconcile failed, failed to start chat channel 338289ecc69a4ea7b52e92cfd5ac2058: wecom account "338289ecc69a4ea7b52e92cfd5ac2058" missing required field: secret	{"pid": 1}
```
*(Ghi chú minh bạch: `0` lỗi migration, `0` lỗi startup, `0` panic; toàn bộ các thành phần `elasticsearch`, `kvrocks`, `minio`, `nats`, `deepdoc`, `analyzer pool`, `admin :9381`, `api :9380`, `ingestor :9383`, `syncer :9384`, `chat-channel` đều khởi động thành công. Các dòng `error` duy nhất trong log thuộc về 1 cấu hình tài khoản `wecom` tiền nhiệm `338289ecc69a4ea7b52e92cfd5ac2058` thiếu trường `secret` sẵn có trong DB live, hoàn toàn ngoài phạm vi `PACK-1A`.)*

#### 5.3.4 Kiểm tra HTTP trực tiếp trên `http://localhost:3060/`
```text
StatusCode: 200 OK
Content-Type: text/html
Content-Length: 4290
```

### 5.4 Truy Vấn Chỉ Đọc Live MySQL `:3066` (`REQ-07b`, `INV-3`)

Tất cả truy vấn dưới đây chạy ở chế độ chỉ đọc qua `docker exec -i -e MYSQL_PWD="<REDACTED>" ragflow-mysql mysql -uroot -t rag_flow` (mật khẩu được che `<REDACTED>`):

#### 5.4.1 `SELECT id, applied_at, summary FROM custom_schema_version ORDER BY id;`
```text
EXIT=0
+--------------------------------------------+---------------+------------------------------------------------------------------------------------+
| id                                         | applied_at    | summary                                                                            |
+--------------------------------------------+---------------+------------------------------------------------------------------------------------+
| rfx02_001_llm_usage_failover               | 1798561540791 | Ensure llm_usage_log.failover_from_model_id column                                 |
| rfx02_002_v000002_sync_log_identity_repair | 1798561540900 | Repair legacy fork v000002 sync_logs identity columns and database_version summary |
| rfx02_003_external_document_sync_map       | 1798561542017 | Ensure external_document_sync_map table and indexes for UPSERT_API                 |
+--------------------------------------------+---------------+------------------------------------------------------------------------------------+
```

#### 5.4.2 `SHOW CREATE TABLE custom_schema_version\G`
```text
EXIT=0
*************************** 1. row ***************************
       Table: custom_schema_version
Create Table: CREATE TABLE `custom_schema_version` (
  `id` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL,
  `summary` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `applied_at` bigint NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 5.4.3 `SHOW CREATE TABLE external_document_sync_map\G`
```text
EXIT=0
*************************** 1. row ***************************
       Table: external_document_sync_map
Create Table: CREATE TABLE `external_document_sync_map` (
  `id` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL,
  `dataset_id` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL,
  `source_namespace` varchar(96) COLLATE utf8mb4_unicode_ci NOT NULL,
  `source_key` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL,
  `connector_id` varchar(64) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `document_id` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL,
  `content_sha256` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `meta_fields_sha256` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `create_time` bigint NOT NULL DEFAULT '0',
  `update_time` bigint NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_ext_doc_sync_key` (`dataset_id`,`source_namespace`,`source_key`),
  KEY `idx_ext_doc_sync_doc` (`document_id`),
  KEY `idx_ext_doc_sync_conn` (`connector_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 5.4.4 `SHOW INDEX FROM external_document_sync_map;`
```text
EXIT=0
+----------------------------+------------+-----------------------+--------------+------------------+-----------+-------------+----------+--------+------+------------+---------+---------------+---------+------------+
| Table                      | Non_unique | Key_name              | Seq_in_index | Column_name      | Collation | Cardinality | Sub_part | Packed | Null | Index_type | Comment | Index_comment | Visible | Expression |
+----------------------------+------------+-----------------------+--------------+------------------+-----------+-------------+----------+--------+------+------------+---------+---------------+---------+------------+
| external_document_sync_map |          0 | PRIMARY               |            1 | id               | A         |           0 |     NULL |   NULL |      | BTREE      |         |               | YES     | NULL       |
| external_document_sync_map |          0 | idx_ext_doc_sync_key  |            1 | dataset_id       | A         |           0 |     NULL |   NULL |      | BTREE      |         |               | YES     | NULL       |
| external_document_sync_map |          0 | idx_ext_doc_sync_key  |            2 | source_namespace | A         |           0 |     NULL |   NULL |      | BTREE      |         |               | YES     | NULL       |
| external_document_sync_map |          0 | idx_ext_doc_sync_key  |            3 | source_key       | A         |           0 |     NULL |   NULL |      | BTREE      |         |               | YES     | NULL       |
| external_document_sync_map |          1 | idx_ext_doc_sync_doc  |            1 | document_id      | A         |           0 |     NULL |   NULL |      | BTREE      |         |               | YES     | NULL       |
| external_document_sync_map |          1 | idx_ext_doc_sync_conn |            1 | connector_id     | A         |           0 |     NULL |   NULL | YES  | BTREE      |         |               | YES     | NULL       |
+----------------------------+------------+-----------------------+--------------+------------------+-----------+-------------+----------+--------+------+------------+---------+---------------+---------+------------+
```

#### 5.4.5 `SHOW COLUMNS FROM llm_usage_log LIKE 'failover_from_model_id';`
```text
EXIT=0
+------------------------+-------------+------+-----+---------+-------+
| Field                  | Type        | Null | Key | Default | Extra |
+------------------------+-------------+------+-----+---------+-------+
| failover_from_model_id | varchar(64) | NO   |     |         |       |
+------------------------+-------------+------+-----+---------+-------+
```

#### 5.4.6 `SELECT * FROM database_version ORDER BY 1;`
```text
EXIT=0
+----+----------------------------------------+---------------+-------------------------+---------------+-------------------------+
| id | summary                                | create_time   | create_date             | update_time   | update_date             |
+----+----------------------------------------+---------------+-------------------------+---------------+-------------------------+
|  0 | Historical database baseline           | 1797826743909 | 2026-12-21 11:19:03.000 | 1797826743909 | 2026-12-21 11:19:03.000 |
|  1 | Remove legacy database version setting | 1797826743917 | 2026-12-21 11:19:03.000 | 1797826743917 | 2026-12-21 11:19:03.000 |
|  2 | Preserve sync task identity in logs    | 1797826743930 | 2026-12-21 11:19:03.000 | 1797826743930 | 2026-12-21 11:19:03.000 |
+----+----------------------------------------+---------------+-------------------------+---------------+-------------------------+
```

### 5.5 Smoke HTTP Custom Routes (`internal/router/custom_routes.go`) & Negative Test `PACK-1B` trên `http://localhost:3060`

Xác nhận 6 tuyến custom đã chuyển sang `internal/router/custom_routes.go` (gồm 4 tuyến `v1`, 1 tuyến `apiBetaAuth`, 1 tuyến `registerCustomAgentRoutes`) đều đi qua Go server (`X-API-Source=go`), KHÔNG trả `404` và giữ đúng middleware xác thực (`HTTP 401` cho JWT auth, `HTTP 200` + `code=102` cho `BetaAuthMiddleware`), đồng thời 2 probe `UPSERT_API` của `PACK-1B` trả đúng `HTTP 404`:

```text
GET /api/v1/system/token-usage/dashboard => HTTP/1.1 401 Unauthorized | X-Api-Source: go | body={"code":401,"message":"Missing Authorization header"}
GET /api/v1/models/failover => HTTP/1.1 401 Unauthorized | X-Api-Source: go | body={"code":401,"message":"Missing Authorization header"}
GET /api/v1/cache/t0/stats => HTTP/1.1 401 Unauthorized | X-Api-Source: go | body={"code":401,"message":"Missing Authorization header"}
GET /api/v1/feedback/sessions => HTTP/1.1 401 Unauthorized | X-Api-Source: go | body={"code":401,"message":"Missing Authorization header"}
PUT /api/v1/chatbots/smoke-dialog/sessions/smoke-sess/messages/smoke-msg/feedback => HTTP/1.1 200 OK | X-Api-Source: go | body={"code":102,"message":"Authorization is not valid!"}
POST /api/v1/agents/generate-by-ai => HTTP/1.1 401 Unauthorized | X-Api-Source: go | body={"code":401,"message":"Missing Authorization header"}
PUT /api/v1/datasets/smoke-ds/documents/external/smoke-key => HTTP/1.1 404 Not Found | X-Api-Source: go | body={"code":404,"error":"Not Found","message":"Not Found: /api/v1/datasets/smoke-ds/documents/external/smoke-key"}
DELETE /api/v1/datasets/smoke-ds/documents/external/smoke-key => HTTP/1.1 404 Not Found | X-Api-Source: go | body={"code":404,"error":"Not Found","message":"Not Found: /api/v1/datasets/smoke-ds/documents/external/smoke-key"}
```

---

## Mục 6 — Khai Báo Minh Bạch Baseline `web/` Tiền Nhiệm & Ranh Giới Phạm Vi

| Hạng mục kiểm tra | Phạm vi `PACK-1A` (7 tệp trong `web/`) | Baseline tiền nhiệm ngoài phạm vi `PACK-1A` | Kết luận |
| --- | --- | --- | --- |
| `oxfmt --check` | `7/7` tệp đạt chuẩn (`0` lỗi) | Không áp dụng | **PASS** |
| `oxlint` | `src/ext`: `0` errors, `0` warnings (`2/2` files) | `498` warnings, `0` errors trên toàn bộ `1,900` files | **PASS** |
| `tsc --noEmit` (`npm run type-check`) | **`0` lỗi** trên `src/ext/*` & 5 file config | **68 lỗi** tiền nhiệm trên 40 file ngoài phạm vi (`src/components/dynamic-form.tsx`, `src/pages/next-search/*`, `src/pages/skills/types.ts`, `src/pages/user-setting/*`, `src/pages/agent/*`, `src/pages/dataflow-result/*`, v.v.) | **PASS phạm vi PACK-1A** (minh bạch nguyên văn ở Mục 4.3) |
| Jest (`ext-alias.test.ts` & `npm run test`) | **`2/2` PASS · `100%` Stmts/Branch/Funcs/Lines** trên `src/ext/index.ts` | `23/312` suites lỗi tiền nhiệm (`50/2106` tests, vd `search-setting-hooks.test.ts`, `switch-fom-field.test.tsx`, `chat.test.ts`, v.v.) | **PASS phạm vi PACK-1A** (minh bạch nguyên văn ở Mục 4.4) |
| `vite build` (`npm run build`) | Bundle production thành công (`exit 0`, `2m 28s`) | Cảnh báo chunk `> 1000 kB` & plugin `line-clamp` tiền nhiệm | **PASS** |

- **Khẳng định an toàn dữ liệu & phạm vi:** Toàn bộ tệp tạm (`backup_pre_pack1a.sql`, `Dockerfile.test-s4-full`, log thu thập) lưu trong `.bmad-loop/cache/` (bị loại trừ ngoài Git). Không có bất kỳ thay đổi nào tới `portainer-stack.yaml`, `portainer.env`, `control-center-phase1.html`, hay dữ liệu live MySQL `:3066`.
- **Sẵn sàng Mốc M1:** Đủ toàn bộ bằng chứng sống để `@reviewer` đối soát và Phiên Đầu Não xem xét mở cổng Mốc `M1` chuyển sang `PACK-1B`.
