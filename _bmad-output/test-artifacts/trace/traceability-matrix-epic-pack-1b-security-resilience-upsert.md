---
runScope: 'epic'
runKey: 'epic-pack-1b-security-resilience-upsert'
targetType: 'epic'
targetId: 'epic-pack-1b-security-resilience-upsert'
targetLabel: 'PACK-1B Security, Resilience & UPSERT_API'
workflowStatus: 'completed'
stepsCompleted:
  - 'step-01-load-context'
  - 'step-02-discover-tests'
  - 'step-03-map-criteria'
  - 'step-04-analyze-gaps'
  - 'step-05-gate-decision'
lastStep: 'step-05-gate-decision'
lastSaved: '2026-12-30'
workflowType: 'testarch-trace'
collectionStatus: 'COLLECTED'
sourceSha: 'e640fd6cfbd085440ffcf4aaaeb7fa8278a06901'
coverageBasis: 'acceptance_criteria'
oracleConfidence: 'high'
oracleResolutionMode: 'formal_requirements'
oracleSources:
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-agent-enforced-doc-scope-lock-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-external-document-upsert-api-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-gateway-ratelimit-and-wildcard-origin-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-mode5-budget-and-local-ai-hub-faults-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-mcp-graceful-fallback-and-401-sse-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-frontend-auth-bridge-and-wildcard-origin-plan.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-live-docker-m2-and-return-evidence-plan.md'
externalPointerStatus: 'not_used'
oracleGranularity: 'criteria'
inputDocuments:
  - 'AGENTS.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md'
  - '_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md'
  - '_bmad-output/test-artifacts/automate/automation-summary-epic-pack-1b-security-resilience-upsert.md'
  - '_bmad-output/test-artifacts/nfr/nfr-assessment-epic-pack-1b-security-resilience-upsert.md'
oracleLedger:
  - { id: 'REQ-01', priority: 'P0', okr: 'OKR-1', story: 'S1', requirement: 'server-dsl-scope-loading: WHEN RunAgent builds root, the server shall load server-side locked_doc_ids, locked_meta_data_filter, strict_metadata_scope, and fallback canvas dataset IDs from DSL.' }
  - { id: 'REQ-02', priority: 'P0', okr: 'OKR-1', story: 'S1', requirement: 'block-client-scope-override: WHEN server locks, strict_metadata_scope, or public embed_web apply, withAgentEnforcedDocScope shall ignore userInput scope keys and fail closed on empty strict matches.' }
  - { id: 'REQ-03', priority: 'P0', okr: 'OKR-2', story: 'S2', requirement: 'external-document-upsert: WHEN a caller invokes PUT /api/v1/datasets/:dataset_id/documents/external/:source_key, the server shall enforce update ACL, map sync keys with RestAPIConnector coexistence, and return 201 or 200.' }
  - { id: 'REQ-04', priority: 'P0', okr: 'OKR-2', story: 'S2', requirement: 'external-document-delete: WHEN a caller invokes DELETE /api/v1/datasets/:dataset_id/documents/external/:source_key, the server shall enforce delete ACL, purge matched assets, and return HTTP 200 idempotently.' }
  - { id: 'REQ-05', priority: 'P0', okr: 'OKR-1', story: 'S3', requirement: 'public-completion-rate-limit: WHEN public requests to chatbot, agentbot, or OpenAI completion routes exceed configured token-bucket limits, the gateway shall return HTTP 429 with Retry-After.' }
  - { id: 'REQ-06', priority: 'P0', okr: 'OKR-1', story: 'S3', requirement: 'wildcard-origin-and-chatbot-parity: The gateway shall permit up to 500 origins with single-label https://*.qltn.vn wildcards and enforce origin checks across Chatbot, Agentbot, and CORS.' }
  - { id: 'REQ-07', priority: 'P1', okr: 'OKR-2', story: 'S4', requirement: 'mode5-token-budget-64k: WHEN RAGFLOW_AGENTIC_TOKEN_BUDGET is unset, agentic_pipeline.go shall enforce a default budget of 64_000 tokens while keeping environment overrides intact.' }
  - { id: 'REQ-08', priority: 'P1', okr: 'OKR-2', story: 'S4', requirement: 'local-ai-hub-fault-mocks: tools/local-ai-hub/main.go shall simulate 401 TOKEN_EXPIRED, 401 CREDENTIAL_REVOKED, 403, 429, 503, 12s timeout, and isError=true faults without breaking GATE-09.' }
  - { id: 'REQ-09', priority: 'P0', okr: 'OKR-1', story: 'S5', requirement: 'mcp-fallback-and-redaction: WHEN an outbound MCP call fails with timeout, 5xx, 503, 429, 403, or isError=true, MCPToolAdapter shall return redacted text with nil error.' }
  - { id: 'REQ-10', priority: 'P0', okr: 'OKR-1', story: 'S5', requirement: 'mcp-401-sse-t0-and-local-http: WHEN dynamic MCP returns 401, the server shall emit typed SSE auth events, bypass T0 cache, and gate local http:// headers.' }
  - { id: 'REQ-11', priority: 'P0', okr: 'OKR-1', story: 'S6', requirement: 'frontend-reactive-auth-bridge: WHEN SSE emits mcp_auth_expired, the frontend bridge shall post RAGFLOW_WIDGET_AUTH_EXPIRED, wait up to 4s for SET_AUTH, and replay at most once per turn.' }
  - { id: 'REQ-12', priority: 'P1', okr: 'OKR-1', story: 'S6', requirement: 'frontend-wildcard-origin-and-cap: origin-matcher.ts, use-dynamic-mcp-auth-bridge.ts, and embed-dialog/index.tsx shall enforce single-label wildcards up to 500 origins and verify vite.config.ts alias precedence.' }
  - { id: 'REQ-13', priority: 'P0', okr: 'OKR-3', story: 'S7', requirement: 'live-docker-m2-verification: WHEN PACK-1B deploys to Docker :3060 and local-ai-hub :18000, live probes shall verify all six SPEC.md scenarios and zero regression across GATE-01..09.' }
  - { id: 'REQ-14', priority: 'P1', okr: 'OKR-3', story: 'S7', requirement: 'pack1b-return-evidence-bundle: WHEN PACK-1B verification completes, the run shall write RETURN_EVIDENCE_BUNDLE_PACK1B.md containing verbatim all five mandatory evidence sections from SPEC.md.' }
  - { id: 'INV-1', priority: 'P0', okr: 'OKR-3', story: 'S2, S7', requirement: 'zero-custom-migration-slot: Zero custom files in internal/migration/v000*.go and reuse external_document_sync_map from internal/ext/schema/ensure.go.' }
  - { id: 'INV-2', priority: 'P0', okr: 'OKR-3', story: 'S1..S7', requirement: 'rfx1-thin-seam-boundary: Isolate new code under internal/ext/, *_custom.go, custom_routes.go, and web/src/ext/, keeping spine hooks at most 15 lines.' }
  - { id: 'INV-3', priority: 'P0', okr: 'OKR-1', story: 'S5, S6, S7', requirement: 'zero-token-leak-and-no-widget-v2: Never log, persist, or T0-cache X-MCP-Authorization tokens while leaving floating-chat-widget.tsx untouched.' }
  - { id: 'INV-4', priority: 'P0', okr: 'OKR-2', story: 'S2, S7', requirement: 'gorm-explicit-binding: New GORM queries on string identifiers shall bind parameters explicitly using Where("id = ?", id) or named column clauses.' }
  - { id: 'INV-5', priority: 'P0', okr: 'OKR-3', story: 'S1..S7', requirement: 'preserve-nine-custom-clusters: Preserve @/ee alias resolution, GATE-01..09, and all nine existing custom clusters without regression.' }
  - { id: 'INV-6', priority: 'P0', okr: 'OKR-3', story: 'S7', requirement: 'mandatory-backup-and-live-m2: Back up MySQL rag_flow before deploying PACK-1B to Docker :3060 and execute all six live scenarios.' }
---

# Ma Trận Truy Vết Yêu Cầu & Quyết Định Cổng Chất Lượng — `PACK-1B Security, Resilience & UPSERT_API`

- **Mục tiêu (`Target`):** `epic-pack-1b-security-resilience-upsert` — `PACK-1B Security, Resilience & UPSERT_API`
- **Ngày đánh giá:** `2026-12-30` (`2026-12-29T22:16:30.000Z`)
- **Commit đóng băng (`source_sha`):** `e640fd6cfbd085440ffcf4aaaeb7fa8278a06901` (`feat/connect-to-atlas`)
- **Người đánh giá:** `tea-gate-pack1b` (Master Test Architect · Tầng 2 Epic Quality Gate)
- **Coverage Oracle:** `acceptance_criteria` (`formal_requirements`, `oracleGranularity: criteria` — 20 tiêu chí chính thức `REQ-01..REQ-14` + `INV-1..INV-6`, đối soát kèm `OKR-1..OKR-3` và `Done when`)
- **Độ tin cậy Oracle (`Oracle Confidence`):** `high`
- **Bất biến mã sản phẩm sau build S7 (`9940f511f..e640fd6cf`):** `git diff --name-status 9940f511f..e640fd6cf` xác nhận **`0` tệp mã nguồn sản phẩm thay đổi** sau khi build & deploy `dungnt118/freepbx:ragflow` (`sha256:7c4fcc5a...`) và `ragflow-local-ai-hub:local` (`sha256:a612a788...`) tại S7; chỉ bổ sung `RETURN_EVIDENCE_BUNDLE_PACK1B.md`, kế hoạch S7, 3 tệp test hành vi xuyên-story Tầng 1 (`#47`) và `automation-summary-epic-pack-1b-security-resilience-upsert.md`.

---

> Quy trình `bmad-tea-trace` không sửa mã nguồn sản phẩm. Mọi phân loại `FULL` đều tuân thủ nghiêm ngặt **Khóa Trung Thực Hành Vi**: không tiêu chí hành vi nào được chấm `FULL` nếu chỉ có kiểm thử tĩnh (regex/AST/grep đọc mã).

## PHASE 1: REQUIREMENTS TRACEABILITY

### Coverage Summary

| Priority | Total Criteria | FULL Coverage | Coverage % | Threshold (`gate_policy`) | Status |
| --- | ---: | ---: | ---: | --- | --- |
| P0 | 16 | 16 | 100% | `100%` (`skill defaults`) | ✅ PASS |
| P1 | 4 | 4 | 100% | Target `90%` / Min `80%` (`skill defaults`) | ✅ PASS |
| P2 | 0 | 0 | N/A | — | N/A |
| P3 | 0 | 0 | N/A | — | N/A |
| **Total** | **20** | **20** | **100%** | Min `80%` (`skill defaults`) | ✅ **PASS** |

*Ghi chú mức ưu tiên (`priorityBasis: inferred`): Theo `test-priorities-matrix.md`, 16 tiêu chí bảo mật, chống rò dữ liệu, toàn vẹn DB/ACL, chống crash Eino, rate-limit, live M2 và 6 bất biến cứng được xếp `P0` (`REQ-01..06`, `REQ-09..11`, `REQ-13`, `INV-1..6`); 4 tiêu chí budget/mock/config/bundle được xếp `P1` (`REQ-07`, `REQ-08`, `REQ-12`, `REQ-14`).*

---

### Khóa Trung Thực Hành Vi: Tách Bạch Kiểm Thử Thực Thi Hành Vi vs Kiểm Tra Tĩnh

| Tiêu chí | Loại yêu cầu | Kiểm thử Thực thi Hành vi Thật (Go CGO / SQLite / miniredis / Gin / Jest / Live `:3060`/`:18000` / `GATE-01..09`) | Kiểm tra Tĩnh / Cấu hình Bổ trợ | Kết luận trung thực |
| --- | --- | --- | --- | --- |
| `REQ-01` | Hành vi Scope/DSL | Go CGO unit & service tests (`SL-01`, `SL-06`, `SL-07`: `agent_scope_test.go`, `agent_scope_lock_test.go`, `pack1b_cross_story_boundary_test.go`) chạy 4 đường vào + `chatMetadataDocIDs` + `Live-1` `:3060` | `git diff --numstat` `agent.go` (`+14/-76` gồm cả S1+S5) | **FULL** (hành vi thật + live) |
| `REQ-02` | Hành vi Bảo mật Scope | Go CGO tests (`SL-01..SL-05`, `SL-07`, `TestPack1B_S1_S5_*`) kiểm chứng bỏ qua `userInput` + `NormalizeAgentInput` + `embed_web` + fail-closed `[]string{}` + `Live-1` (Case 1A/1B `:3060`) | Kiểm tra sâu hàm `ResolveAgentEnforcedDocScope` | **FULL** (hành vi thật + live) |
| `REQ-03` | Hành vi API/DB `PUT` | Go CGO SQLite + Gin HTTP + `-race` tests (`UP-01..07`: `service_test.go`, `handler_test.go`, `pack1b_upsert_gateway_boundary_test.go`) 10-goroutine race, ACL, `connector2kb`, `DocumentIDResolver` + `Live-6` `:3060` | `git diff --numstat` `custom_routes.go` (`+4/-0`) | **FULL** (hành vi thật + live) |
| `REQ-04` | Hành vi API/DB `DELETE` | Go CGO SQLite + Gin HTTP (`UP-05`, `UP-07`, `UP-08`: `service_test.go`, `handler_test.go`, `custom_routes_boundary_test.go`) xóa doc/chunks/MinIO/sync map, dangling recovery, idempotent `200` + `Live-6` Step 4–5 `:3060` | Xác nhận `GET`/`POST` trả JSON `404` | **FULL** (hành vi thật + live) |
| `REQ-05` | Hành vi Gateway `429` | Go CGO `miniredis` + Gin HTTP + in-memory fallback (`GW-05..GW-07`: `ratelimit_test.go`, `cors_test.go`, `pack1b_cross_story_boundary_test.go`) cho đủ 3 tuyến completion + anti-XFF + `Live-4` (20 `200` + 5 `429` `Retry-After=1`) | `git diff --numstat` `router.go` (`+4/-3`) | **FULL** (hành vi thật + live) |
| `REQ-06` | Hành vi Origin & CORS | Go CGO SQLite + Gin HTTP (`GW-01`, `GW-02`, `GW-04`: `origin_test.go`, `widget_auth_test.go`, `cors_test.go`, `bot_origin_test.go`, `pack1b_cross_story_boundary_test.go`) đủ 7 endpoints + CORS + 500/501 + `Live-5` `:3060` | `git diff --numstat` `bot.go` (`+14/-3`), `cors.go` (`+12/-6`) | **FULL** (hành vi thật + live) |
| `REQ-07` | Hành vi Budget Mode 5 | Go CGO tests (`M5-01`, `M5-02`: `agentic_budget_test.go`, `TestPack1B_S4_*`) chạy thực `agentic_rag.Run` tiêu thụ `>= 64_000` token hủy bằng `common.ErrTokenBudget` + tổng hợp từ `SynthModel` | `agentic_pipeline.go` (`+6/-2`), `environments.go` (`+2/-5`) | **FULL** (hành vi thật) |
| `REQ-08` | Hành vi Mock Hub `:18000` | Pure-Go HTTP `-race` tests (`M5-03`: `tools/local-ai-hub/main_test.go` 4 suites + 9 subtests) + S4 direct hub probes (`Live-2`: `/mcp/fault/503`, `?fault=429`, `tool_error`, `expired-token`, `revoked-token`) + `GATE-09` PASS | `/health` xác nhận `counters.mcp_faults` | **FULL** (hành vi thật + live) |
| `REQ-09` | Hành vi MCP Fallback | Go CGO tests (`MCP-01`, `MCP-02`, `MCP-04`, `MCP-06`: `fallback_test.go`, `auth_test.go`, `mcp_test.go`, `agent_tool_history_test.go`) + `Live-2` (`503` `0.06s`, `timeout12s` `10.04s`, `0` crash) | `mcp.go` (`+3/-20`), allowlist `auth_policy.go` | **FULL** (hành vi thật + live) |
| `REQ-10` | Hành vi SSE `401` / T0 / `http://` | Go CGO tests (`MCP-03`, `MCP-07`, `MCP-08`: `auth_test.go`, `fallback_test.go`, `chat_pipeline_t0_auth_test.go`, `TestPack1B_S1_S5_*`) chạy thực `RunAgent`, `t0Eligible`, `CallTool` 3 tổ hợp cờ + `Live-3` (`TOKEN_EXPIRED` & `CREDENTIAL_REVOKED`) | `chat_pipeline.go` (`+4/-0`), `mcp_call.go` (`+6/-4`) | **FULL** (hành vi thật + live) |
| `REQ-11` | Hành vi FE Auth Bridge | Jest fake-timer + SSE stream thật (`MCP-03`, `MCP-05`: `mcp-auth-bridge.test.ts`, `use-dynamic-mcp-auth-bridge.test.ts`, `pack1b-contract-parity.test.ts`) xác minh `4000ms` wait, `200ms` backoff, cap `1` replay/turn, `mcp_auth_cleared` `0` retry | `use-send-*.ts` (`<= 14` dòng thêm), `vite build` `EXIT=0` | **FULL** (hành vi thật) |
| `REQ-12` | Hành vi FE Origin & Alias | Jest unit + React Testing Library (`GW-02`, `GW-03`: `origin-matcher.test.ts`, `pack1b-contract-parity.test.ts`, `embed-dialog/__tests__/index.test.tsx`, `ext-seam-boundary.test.ts`) + `npm run build` (`EXIT=0`) | `AI-RETRO-02` kiểm tra thứ tự alias 5/5 toolchain gồm `vite.config.ts` | **FULL** (hành vi thật + kiểm tra config) |
| `REQ-13` | Hành vi Live M2 & E2E | Thực thi sống Docker `:3060` + `:18000`: **6/6** `Live-1..Live-6` PASS, **11/11** `GATE-01..09` (`-tags e2e`, `--network ragflow_net`) PASS, liveness `200` xác nhận lại ở Tầng 1 (`#47`) | `docker inspect` khớp Image SHA, `CLEANUP_CHECK=0` | **FULL** (hành vi sống + E2E) |
| `REQ-14` | Hồ sơ bàn giao M2 | Kiểm toán trực tiếp đủ 5 mục nguyên văn `SPEC.md §3` trên `RETURN_EVIDENCE_BUNDLE_PACK1B.md` (1,365 dòng) + quét tự động 9 secret `portainer.env` (`LEAKS=0`) + `BOM_COUNT=0` | Đối chiếu từng log với Mục 1..6 | **FULL** (kiểm toán hồ sơ đầy đủ) |
| `INV-1` | Bất biến `RFX-02` | Full Go CGO suite `161/161` packages PASS gồm `internal/migration` & `internal/ext/schema` (`0` duplicate slot panic) + `Live-6` dùng trực tiếp `external_document_sync_map` trên live MySQL | `audit_upstream_delta.ps1 -SkipFetch`: `RFX-02 custom slot violations : 0`; `0` sửa `internal/migration/`, `ensure.go`, `models.go` | **FULL** (hành vi thật + audit tĩnh) |
| `INV-2` | Bất biến `RFX-1` Seam | Full Go CGO `161/161` + Jest `6/6` suites + `vite build` `EXIT=0` + `0` import cycle (`internal/ext/{scope,sync,gateway,mcp}`) | `git diff --numstat 92efb6251..HEAD`: 100% tệp xương sống upstream `<= 14` dòng thêm (`<= 15`), Invasive Ratio `78.2% -> 74.9%`, `0` `.py` | **FULL** (hành vi thật + audit tĩnh) |
| `INV-3` | Bất biến Zero Token Leak | Go CGO (`MCP-06`, `MCP-07`, `TestCallTool_BlocksRedirect*`, `TestPack1B_S1_S5_*`) + Jest (`pack1b-contract-parity.test.ts` + `mcp-auth-bridge.test.ts`) + `Live-3` (`leak_sse=False`, `leak_log=False`) | `git diff --numstat 92efb6251..HEAD -- web/src/components/floating-chat-widget.tsx` = `0`; Secret scan `LEAKS=0` | **FULL** (hành vi thật + live + tĩnh) |
| `INV-4` | Bất biến GORM Binding | Go CGO `TestExplicitGORMParameterBindingAndMySQLOnConflictDryRun` (`service_test.go:1212`) SQLite + MySQL `DryRun` chứng minh `WHERE ... = ?` và `ON DUPLICATE KEY UPDATE` + `Live-6` MySQL 8.0.40 thật | Kiểm toán truy vấn trong `internal/ext/sync/service.go` | **FULL** (hành vi thật + live) |
| `INV-5` | Bất biến Không Hồi Quy | Full Go CGO `161/161` packages + `ext-seam-boundary.test.ts` (`@/ee` -> `@/ext` -> `@`) + `GATE-01..09` **11/11 PASS** (`-tags e2e`) + `TestDefaultMCPAndRerankPreservedForGate09` | `0` sửa giảm assertion cũ (`agent_mcp_dynamic_test.go` giữ nguyên) | **FULL** (hành vi thật + E2E) |
| `INV-6` | Bất biến Backup & Live M2 | Thực thi thật `mysqldump` tạo `.bmad-loop/cache/backup_pre_pack1b.sql` (`992,416` bytes, SHA-256 `1EF65B78...3CD2F`, lúc `04:46:39` trước deploy `04:55:20`) + `6/6` `Live-1..6` PASS + liveness `:3060`/`:18000` `200` | Xác nhận file backup trên đĩa (`Length=992416`) | **FULL** (hành vi sống thật) |

---

### Detailed Mapping (REQ-01..REQ-14 & INV-1..INV-6)

#### REQ-01 (P0 · S1 · OKR-1) — `server-dsl-scope-loading`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `internal/ext/scope/agent_scope_test.go:29` (`TestSL01_ServerLockedDocIDsCannotBeOverriddenByUserInput`)
  - `internal/ext/scope/agent_scope_test.go:51` (`TestSL01_GlobalsScopeLoadedAndMutationSafe`)
  - `internal/ext/scope/agent_scope_test.go:330` (`TestSL06_FallbackDatasetIDsCollectedFromCanvasComponents`)
  - `internal/service/agent_scope_lock_test.go:194` (`TestSL07_AllFourEntryPointsEnforceServerDocScope` — phủ `AgentbotCompletion` draft + `release=true` + follow-up `RestoreSessionState`, `RunAgent`, resume `__resume_data__`, và `manual` filter fallback qua `chatMetadataDocIDs`)
  - `internal/service/pack1b_cross_story_boundary_test.go:41` (`TestPack1B_S1_S5_EmbedWebScopeLockWithDynamicMCP401AndT0Bypass`)
- **Live Proof:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-1` (`Case 1A`: `saw_doc_A=True leaked_doc_B=False`).

#### REQ-02 (P0 · S1 · OKR-1) — `block-client-scope-override`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `internal/ext/scope/agent_scope_test.go:79` (`TestSL03_CaseWhitespaceNestedFilterAndEmbedWebVariantsIgnored`)
  - `internal/ext/scope/agent_scope_test.go:212` (`TestSL04_EmptyOrNullClientPayloadCannotClearServerLock`)
  - `internal/ext/scope/agent_scope_test.go:240` (`TestSL05_StrictMetadataScopeFailsClosed`)
  - `internal/ext/scope/agent_scope_test.go:413` (`TestResolveAgentEnforcedDocScope_IntersectAndInternalNarrowing`)
  - `internal/service/agent_scope_lock_test.go:157` (`TestSL02_NormalizeAgentInputDescriptorCannotOverrideServerScope`)
  - `internal/service/pack1b_cross_story_boundary_test.go:41` (`TestPack1B_S1_S5_EmbedWebScopeLockWithDynamicMCP401AndT0Bypass`)
- **Live Proof:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-1` (`Case 1B`: strict fail-closed `0-match` vs forged `docA+docB`, `leaked_any_doc=False`).

#### REQ-03 (P0 · S2 · OKR-2) — `external-document-upsert`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `internal/ext/sync/service_test.go:370` (`TestUpsertCreateThenUnchangedWithReorderedMeta` — `201 created` -> `200 unchanged`, `0` MinIO put / `0` re-parse)
  - `internal/ext/sync/service_test.go:456` (`TestUpsertMetaOnlyAndContentChangeAutoParseFalseAndTrue` — meta-only `0` re-parse; content update xóa chunk cũ kể cả `auto_parse=false`)
  - `internal/ext/sync/service_test.go:631` (`TestUpsertConcurrentSameKeySerializesWithoutDuplicateError` — 10 goroutines)
  - `internal/ext/sync/service_test.go:709` (`TestValidationAndFilenameSanitization` — path traversal `../../etc/passwd` -> `passwd.md`)
  - `internal/ext/sync/service_test.go:836` (`TestUpsertConnectorCoexistenceAndValidation` — `connector2kb`, `DocumentIDResolver`, dọn orphan doc khi đổi `connector_id`)
  - `internal/ext/sync/service_test.go:1063` (`TestDanglingSyncMapRowRecoveryOnPutAndDelete`)
  - `internal/ext/sync/handler_test.go:81,193,254,429,524` (`TestHandlerPutAndDeleteHTTPStatuses`, `TestHandlerBadRequestCases`, `TestHandlerAuthAndDatasetACL`, `TestHandlerConnectorIDPutAndDelete`, `TestHandlerLazyResolveServiceRaceFree` với `-race`)
  - `internal/router/pack1b_upsert_gateway_boundary_test.go:32,54` (`TestPack1B_S2_CustomRoutesExposeExternalUpsertAndDeleteEndpoints`, `TestPack1B_S2_ExternalUpsertHandlerRejectsMalformedJSONWith400`)
- **Live Proof:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-6` Step 1–3 (`201 created` -> `200 unchanged` `embed_delta=0` -> `200 updated`).

#### REQ-04 (P0 · S2 · OKR-2) — `external-document-delete`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `internal/ext/sync/service_test.go:1063,1138` (`TestDanglingSyncMapRowRecoveryOnPutAndDelete`, `TestDeleteIdempotentFullCleanup`)
  - `internal/ext/sync/handler_test.go:81,254,429` (ACL `OperationDeleteContent`, `200 deleted` & `200 not_found_idempotent`, `?connector_id=`)
  - `internal/router/custom_routes_test.go:146,299` & `internal/router/custom_routes_boundary_test.go:34,93,209` (`DELETE` đăng ký dưới `AuthMiddleware + ToggleDataset`, `GET`/`POST` trả JSON `404`)
- **Live Proof:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-6` Step 4–5 (`200 deleted` `mysql_rows=0` -> `200 not_found_idempotent`).

#### REQ-05 (P0 · S3 · OKR-1) — `public-completion-rate-limit`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `internal/ext/gateway/ratelimit_test.go:146` (`TestPublicCompletionRateLimit_AllThreeRoutesBurst429_GW05`)
  - `internal/ext/gateway/ratelimit_test.go:202` (`TestPublicCompletionRateLimit_AntiXForwardedForSpoofing_GW06`)
  - `internal/ext/gateway/ratelimit_test.go:252` (`TestPublicCompletionRateLimit_MiniredisAndDownFallback_GW07`)
  - `internal/ext/gateway/ratelimit_test.go:369` (`TestMemoryTokenBucketLimiter_BoundedEvictionRefillAndConcurrency`)
  - `internal/router/cors_test.go:300` (`TestRouterSetup_PublicCompletionRateLimitWired_GW05` — kiểm chứng middleware trên đủ 3 tuyến completion)
  - `internal/service/pack1b_cross_story_boundary_test.go:209` (`TestPack1B_S3_GatewayWildcardOriginAndRateLimit429`)
- **Live Proof:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-4` (25 burst requests -> 20 `200` + 5 `429`, `Retry-After='1'`, `{"code":107,"message":"Too many requests. Please retry later."}`).

#### REQ-06 (P0 · S3 · OKR-1) — `wildcard-origin-and-chatbot-parity`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `internal/ext/gateway/origin_test.go:24,95,142` (`TestNormalizeOriginPattern_ValidAndInvalid`, `TestMatchOrigin_WildcardMatrixGW01`, `TestMatchOriginList`)
  - `internal/entity/widget_auth_test.go:25,89` (`TestWidgetAuthConfig_StrictOriginValidationAndEnforcement`, `TestWidgetAuthConfig_WildcardAndMax500Origins_GW01_GW02`)
  - `internal/router/cors_test.go:32,223` (`TestCORSMiddleware_AllEnvStates`, `TestCORSMiddleware_WildcardSubdomainOrigin_GW04`)
  - `internal/handler/bot_origin_test.go:88,203,261` (`TestBotHandler_WildcardOriginParityAll7Endpoints_GW04`, `TestBotHandler_ChatbotCompletionAndInfoEnforceBotScope_GW04`, `TestBotService_WidgetAuthConfigAndChatPromptValidation_SQLite`)
  - `internal/service/pack1b_cross_story_boundary_test.go:209` (`TestPack1B_S3_GatewayWildcardOriginAndRateLimit429`)
- **Live Proof:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-5` (`https://toa-nha-25.qltn.vn` -> `200`/`200`; `evil.com`, `a.b.qltn.vn`, `qltn.vn` -> `403`/`403` trên cả Chatbot & Agentbot; CORS `Expose-Headers` gồm `Retry-After`).

#### REQ-07 (P1 · S4 · OKR-2) — `mode5-token-budget-64k`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `internal/service/agentic_budget_test.go:85` (`TestAgenticBudgetDefaultAndEnvOverrides` — unset `64_000`, override, `0`, negative, malformed)
  - `internal/service/agentic_budget_test.go:158` (`TestAgenticBudgetBoundary64K`)
  - `internal/service/agentic_budget_test.go:176` (`TestAgenticBudgetExhaustionStopsLoopAndReturnsSynthesizedAnswer`)
  - `internal/service/pack1b_cross_story_boundary_test.go:279` (`TestPack1B_S4_Mode5DefaultTokenBudget64KAndEnvOverride`)

#### REQ-08 (P1 · S4 · OKR-2) — `local-ai-hub-fault-mocks`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `tools/local-ai-hub/main_test.go:93` (`TestDefaultMCPAndRerankPreservedForGate09`)
  - `tools/local-ai-hub/main_test.go:191` (`TestMCPFaultTriggerA_BearerTokensAndPhaseCallDefault` — 9 subtests)
  - `tools/local-ai-hub/main_test.go:330` (`TestMCPFaultTriggerBAndC_QueryRouteHeaderPhasesAndToolError`)
  - `tools/local-ai-hub/main_test.go:466` (`TestMCPFaultTimeout12s_ContextAwareCancellation`)
- **Live Proof:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §3.2 (`go test -v ./...` PASS `0.103s`), §4.3 `Live-2` (direct hub probes + `hub_mcp_faults=38->45`), §5 `GATE-09` PASS.

#### REQ-09 (P0 · S5 · OKR-1) — `mcp-fallback-and-redaction`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `internal/ext/mcp/fallback_test.go:38,113,122,221,256` (`MCP-01`, `context.Canceled`, `MCP-02` UTF-8 & redaction, `MCP-04` 403/429, `MCP-06` JSON-RPC redaction)
  - `internal/mcp/client/auth_test.go:204,279` (`TestCallTool_BlocksRedirectCrossOriginSSEAndUpstream401BodyLeak`, `TestCallTool_MCP03_MCP04_MCP06_StatusClassificationAndNoRawBodyLeak`)
  - `internal/agent/tool/mcp_test.go:402,450` (`TestMCPToolAdapter_InvokableRunIsError`, `TestMCPToolAdapter_InvokableRunGracefulFallbackAndSSE`)
  - `internal/service/agent_tool_history_test.go:27` (`TestRunAgent_ToolHistoryPersists` — HTTP `500` graceful fallback + `tool_hard_error`)
- **Live Proof:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-2` (`Case 2A` HTTP `503` -> `[MCP_FALLBACK]` `errors=0`, `Case 2B` `timeout12s` -> `[MCP_FALLBACK]` sau `10.04s` `errors=0`).

#### REQ-10 (P0 · S5 · OKR-1) — `mcp-401-sse-t0-and-local-http`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `internal/ext/mcp/fallback_test.go:155` (`TestHandleCallError_MCP03_Dynamic401EmitsTypedSSE`)
  - `internal/mcp/client/auth_test.go:440` (`TestCallTool_MCP08_CleartextHTTPMatrix`)
  - `internal/service/chat_pipeline_t0_auth_test.go:42,60,137` (`TestT0Eligible_MCP07_BypassWhenRuntimeAuthPresent`, `TestWriteChatbotRunEvent_MCPAuthSignalsContract`, `TestRunAgent_DynamicMCP401EmitsSSEAndFallsBack`)
  - `internal/service/pack1b_cross_story_boundary_test.go:41` (`TestPack1B_S1_S5_EmbedWebScopeLockWithDynamicMCP401AndT0Bypass`)
- **Live Proof:** `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3 `Live-3` (`Case 3A` `TOKEN_EXPIRED` -> SSE `mcp_auth_expired`, `Case 3B` `CREDENTIAL_REVOKED` -> SSE `mcp_auth_cleared`, stack chuẩn xác nhận `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false` vắng mặt -> HTTPS-only default active).

#### REQ-11 (P0 · S6 · OKR-1) — `frontend-reactive-auth-bridge`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `web/src/ext/__tests__/mcp-auth-bridge.test.ts:55,100,181,214,263,290,299` (constants, `MCP-05 (a/b/c)` `4s` wait + `200ms` backoff + max `1` replay/turn + timeout keeps KB fallback, `MCP-03` immediate RAM wipe `0` retries, `useSendMessageBySSE` live SSE forwarding without polluting `answerList`)
  - `web/src/hooks/__tests__/use-dynamic-mcp-auth-bridge.test.ts:69,218` (`GW-03 & MCP-03 & MCP-05` wildcard pinning, `expiresAt`, reactive refresh & SSE clear)
  - `web/src/ext/__tests__/pack1b-contract-parity.test.ts:102,172` (1:1 contract parity với Go S5 SSE payload `mcp_auth_expired` & `mcp_auth_cleared`)

#### REQ-12 (P1 · S6 · OKR-1) — `frontend-wildcard-origin-and-cap`
- **Coverage:** FULL ✅
- **Behavioral Tests:**
  - `web/src/ext/__tests__/origin-matcher.test.ts:30,50,94,122,176` (`GW-02` normalize/reject/500 vs 501, `GW-03` single-label match + never emit wildcard to `postMessage`)
  - `web/src/ext/__tests__/pack1b-contract-parity.test.ts:37,55,72` (1:1 Go/TS parity matrix, 500 vs 501, safe `postMessage`)
  - `web/src/components/embed-dialog/__tests__/index.test.tsx:89` (`[GW-02] accepts 500 origins including https://*.qltn.vn and rejects 501 or invalid wildcards`)
  - `web/src/ext/__tests__/ext-seam-boundary.test.ts:34,43` (`AI-RETRO-02`: `@/ee -> @/ext -> @` trên đủ 5/5 toolchain gồm `vite.config.ts`) + `npm run build` (`EXIT=0`).

#### REQ-13 (P0 · S7 · OKR-3) — `live-docker-m2-verification`
- **Coverage:** FULL ✅
- **Live & E2E Execution Proof:**
  - `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §4.3: **6/6** `Live-1..Live-6` PASS 100% trên `:3060` + `:18000`, `CLEANUP_CHECK: kb=0 canvas=0 dialog=0 mcp=0 sync_map=0`.
  - `RETURN_EVIDENCE_BUNDLE_PACK1B.md` §5: **11/11** `internal/e2e/closedloop/` (`GATE-01..09`, `-tags e2e`, `--network ragflow_net`) PASS `EXIT=0`.
  - `automation-summary-epic-pack-1b-security-resilience-upsert.md` §4: xác nhận lại liveness `GET :3060/` = `200`, `GET :18000/health` = `200`, toàn bộ container `Up`/`healthy`.

#### REQ-14 (P1 · S7 · OKR-3) — `pack1b-return-evidence-bundle`
- **Coverage:** FULL ✅
- **Artifact & Security Audit Proof:**
  - `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` (1,365 dòng) chứa nguyên văn đủ 5 mục `SPEC.md §3` (Mục 1 `audit_upstream_delta.ps1`, Mục 2 Git/numstat/RFX-1, Mục 3 Full Go CGO `161/161` + `local-ai-hub` + `--help` + FE, Mục 4 Backup MySQL + Deploy + `Live-1..6`, Mục 5 `GATE-01..09`) kèm Mục 6 minh bạch baseline `web/` và quét secret `LEAKS=0` (`BOM_COUNT=0`).

#### INV-1..INV-6 (P0 · Cross-Epic)
- **`INV-1` (FULL ✅):** `audit_upstream_delta.ps1 -SkipFetch` -> `RFX-02 custom slot violations : 0`; `0` dòng sửa `internal/migration/`, `ensure.go`, `models.go`; `internal/migration` & `internal/ext/schema` PASS trong full Go CGO `161/161`.
- **`INV-2` (FULL ✅):** `git diff --numstat 92efb6251..HEAD` xác nhận 100% tệp xương sống upstream `<= 14` dòng thêm (`<= 15`), Invasive Ratio giảm `78.2% -> 74.9%`, `0` tệp `.py`, `0` import cycle.
- **`INV-3` (FULL ✅):** `git diff --numstat 92efb6251..HEAD -- web/src/components/floating-chat-widget.tsx` = `0` (khóa bởi `pack1b-contract-parity.test.ts:213`); `MCP-06`, `MCP-07`, `Live-3` (`leak_sse=False`, `leak_log=False`), secret scan `LEAKS=0`.
- **`INV-4` (FULL ✅):** `internal/ext/sync/service_test.go:1212` (`TestExplicitGORMParameterBindingAndMySQLOnConflictDryRun`) kiểm chứng `DryRun` SQLite & MySQL explicit parameter binding + `Live-6` trên MySQL 8.0.40 thật.
- **`INV-5` (FULL ✅):** `ext-seam-boundary.test.ts:34,43` (`@/ee -> @/ext -> @`), `GATE-01..09` **11/11 PASS**, `161/161` Go packages PASS, `TestDefaultMCPAndRerankPreservedForGate09` PASS.
- **`INV-6` (FULL ✅):** `.bmad-loop/cache/backup_pre_pack1b.sql` (`992,416` bytes, SHA-256 `1EF65B78...3CD2F`, `-- Dump completed on 2026-12-30 04:46:39` trước deploy `04:55:20`) tồn tại trên đĩa + **6/6** `Live-1..6` PASS.

---

### Đối Soát OKR-1..OKR-3 & `Done when`

| Mục tiêu | Mức đạt được | Bằng chứng đối chiếu |
| --- | --- | --- |
| `OKR-1` (Scope Lock, MCP Fallback, Rate Limit `429`, Wildcard `*.qltn.vn`, FE Bridge) | **EXCELLENT** ✅ | Đạt đủ `SL-01..07`, `MCP-01..08`, `GW-01..07`, `Live-1..5`, `LEAKS=0`, `0` sửa `floating-chat-widget.tsx` |
| `OKR-2` (`UPSERT_API`, Mode 5 `64_000`, `local-ai-hub` Faults) | **EXCELLENT** ✅ | Đạt đủ `UP-01..08`, `M5-01..03`, `Live-6`, `GATE-09` không hồi quy |
| `OKR-3` (`RFX-1` & Bằng chứng sống M2) | **EXCELLENT** ✅ | `RFX-02=0`, spine hooks `<= 14`, `backup_pre_pack1b.sql`, `161/161` Go CGO, `AI-RETRO-02`, `RETURN_EVIDENCE_BUNDLE_PACK1B.md` đủ 5 mục |
| `Done when` (4 gạch đầu dòng trong `epic-pack-1b-security-resilience-upsert.md`) | **4/4 ĐẠT 100%** ✅ | Mọi tiêu chí `Done when` đều có bằng chứng thực thi thực tế nguyên văn tại commit `e640fd6cf` |

---

## PHASE 2: QUALITY GATE DECISION

- **Gate Basis:** `priority_thresholds` (`skill defaults`: `p0_required=100%`, `p1_target=90%`, `p1_minimum=80%`, `overall_minimum=80%`)
- **Kết quả đo:** `P0 = 100% (16/16)` · `P1 = 100% (4/4)` · `Overall = 100% (20/20)` · `Critical/High Open = 0`
- **Tích hợp NFR (`nfr-assessment-epic-pack-1b-security-resilience-upsert.md`):** Security **PASS**, Reliability/Resilience **PASS**, Performance/Cost **PASS**, Maintainability **CONCERNS** (chỉ do baseline tiền nhiệm `web/` `68` lỗi `tsc` & `23/312` Jest suites ngoài phạm vi `PACK-1B`; **`0` blockers**).
- **Quyết định Cổng Chất Lượng (`gate_status`):** **`PASS`** ✅

### Khuyến nghị hậu-cổng (Non-Blocking)
1. *(MEDIUM · Pre-existing Debt)* Tiếp tục theo dõi ticket dọn nợ baseline `web/` (`68` lỗi `tsc --noEmit` & `23/312` Jest suites tiền nhiệm ngoài phạm vi `PACK-1B`) và làm sạch tài khoản `wecom` thiếu `secret` trên DB local để log startup đạt `0` dòng `error`.
2. *(LOW)* Giữ nguyên quy trình diff-ratchet + Tầng 1/Tầng 2 TEA khi bước sang Mốc `M3` (ghép 4-Stack Mesh).
