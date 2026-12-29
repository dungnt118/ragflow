---
workflowType: 'tea-automate'
workflowMode: 'expand'
workflowStatus: completed
epicId: 'epic-pack-1b-security-resilience-upsert'
baselineCommit: 'b71b0c11bbcfab14615cf6b08720ffd3ddb908ce'
lastSaved: '2026-12-30'
gateDecision: 'PASS'
---

# Báo Cáo Mở Rộng Tự Động Hóa Kiểm Thử (`bmad-tea-automate` · Expand Mode) — `epic-pack-1b-security-resilience-upsert`

## 1. Tóm Tắt Cổng Chất Lượng (`EPIC_QUALITY_GATE` — Tầng 1)

- **Epic:** `epic-pack-1b-security-resilience-upsert` (`PACK-1B` · Giai đoạn 1 · Mốc M2)
- **Nhánh / Baseline kiểm định:** `feat/connect-to-atlas` @ `b71b0c11bbcfab14615cf6b08720ffd3ddb908ce` (`0` thay đổi mã sản phẩm so với Live Gate S7)
- **Kết luận cổng:** **PASS (100% kiểm thử hành vi mới + hồi quy gói liên quan + RFX-1/RFX-02 + Live Stack Liveness)**
- **Phạm vi sửa đổi:** Chỉ bổ sung `3` tệp kiểm thử hành vi xuyên-story (đầy đủ header Apache-2.0) và tệp báo cáo này; `0` dòng sửa mã sản phẩm; `0` sửa giảm assertion cũ.

## 2. Phân Tách Kiểm Thử Hành Vi (Behavioral Tests) vs Kiểm Tra Tĩnh / Ranh Giới (Static & Boundary Checks)

### 2.1 Kiểm Thử Hành Vi Xuyên-Story Mới Bổ Sung (Behavioral Tests — Thực thi thật)

| Tệp kiểm thử | Ngôn ngữ / Runner | Ranh giới Story được phủ | Kịch bản hành vi đã thực thi & PASS |
| --- | --- | --- | --- |
| `internal/service/pack1b_cross_story_boundary_test.go` | Go CGO (`./build.sh --test ./internal/service`, `ragflow-go-builder:wave6`) | **S1 + S3 + S4 + S5** | 1. `TestPack1B_S1_S5_EmbedWebScopeLockWithDynamicMCP401AndT0Bypass`: Nạp khóa phạm vi server-side từ Canvas DSL (`PopulateRootScopeFromDSL`) + `ResolveAgentEnforcedDocScope` trong ngữ cảnh `embed_web`, bác bỏ `userInput` cố ghi đè, thu thập fallback `dataset_ids` từ component DSL, fail-closed `[]string{}` khi `strict_metadata_scope` không khớp; xác minh `t0Eligible` trả `false` khi gắn `X-MCP-Authorization` vào cùng context; gọi `extmcp.HandleCallError` với `UpstreamAuthError` 401 `TOKEN_EXPIRED` và `CREDENTIAL_REVOKED`, xác minh trả `err == nil`, giữ từ khóa `unavailable`, phát SSE JSON frame qua `WriteChatbotRunEvent` (`mcp_auth_expired` / `mcp_auth_cleared`, chỉ gồm `error_code` & `tool`) và `0` rò rỉ bearer token.<br>2. `TestPack1B_S3_GatewayWildcardOriginAndRateLimit429`: Khẳng định `MaxAllowedParentOrigins == 500`, ma trận dương/âm single-label `https://*.qltn.vn` qua `MatchStrictOriginList`, và thực thi Gin HTTP middleware `PublicCompletionRateLimitMiddleware("chatbot")` với burst=2: 2 request đầu `200`, request thứ 3 trả `429` + header `Retry-After >= 1`, IP độc lập khác trên cùng `dialog_id` vẫn `200`.<br>3. `TestPack1B_S4_Mode5DefaultTokenBudget64KAndEnvOverride`: Xác minh `defaultAgenticTokenBudget == 64000`, `resolveAgenticTokenBudget()` mặc định `64000` khi unset và tôn trọng biến môi trường `RAGFLOW_AGENTIC_TOKEN_BUDGET=128000`. |
| `internal/router/pack1b_upsert_gateway_boundary_test.go` | Go CGO (`./build.sh --test ./internal/router`, `ragflow-go-builder:wave6`) | **S2 (`UPSERT_API` + `custom_routes.go`)** | 1. `TestPack1B_S2_CustomRoutesExposeExternalUpsertAndDeleteEndpoints`: Chạy `registerCustomRoutes` trên Gin engine thật, xác nhận tuyến `PUT` và `DELETE` `/api/v1/datasets/:dataset_id/documents/external/:source_key` được đăng ký đầy đủ.<br>2. `TestPack1B_S2_ExternalUpsertHandlerRejectsMalformedJSONWith400`: Gửi HTTP `PUT` với JSON lỗi tới `extsync.NewHandler`, xác nhận trả HTTP `400` + `common.CodeBadRequest` sạch sẽ, không panic. |
| `web/src/ext/__tests__/pack1b-contract-parity.test.ts` | TypeScript / Jest (`npx jest src/ext/__tests__/`) | **S3/S5 (BE) <-> S6 (FE) + INV-3** | 1. Ma trận dương/âm `https://*.qltn.vn` trên `isAllowedParentOrigin` khớp 1:1 với Go gateway (`tenant-a.qltn.vn`, `bql01.qltn.vn` PASS; apex, multi-label, `http://`, port lạ, literal `*.qltn.vn`, `evil-qltn.vn` REJECT).<br>2. Cap `500` vs `501` origins trên `parseAllowedParentOrigins`.<br>3. An toàn `postMessage`: `resolveSafeReadyTargets` và `resolveSafeParentOrigin` không bao giờ trả chuỗi chứa `*.`; fail-closed `null` khi không có origin đã xác thực.<br>4. Hợp đồng SSE 1:1 với Go S5: đưa payload `{ event: 'mcp_auth_expired', data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_lookup_bill' } }` vào `createSharedTurnAuthController` + `createMcpAuthRefreshCoordinator`, xác nhận chờ `4000ms`, abort stream, đợi backoff rồi `clearStreamState` + replay tối đa `1` lần/turn (sự kiện lặp lần 2 bị chặn); `mcp_auth_cleared` (`CREDENTIAL_REVOKED`) xóa token ngay và `0` replay. |

### 2.2 Kiểm Tra Tĩnh & Ranh Giới Kiến Trúc (Static & Boundary Checks)

- **INV-3 Guard trong `pack1b-contract-parity.test.ts`:** Chạy `git diff --numstat 92efb6251..HEAD -- web/src/components/floating-chat-widget.tsx` xác nhận `0` dòng thay đổi.
- **RFX-1 / RFX-02 Audit (`audit_upstream_delta.ps1 -SkipFetch` trên `b71b0c11b`):**
  - `RFX-02 custom slot violations : 0` (`[OK] Zero migration ID collisions.`)
  - `Invasive Ratio: 74.9%` (giảm từ `78.2%` của `PACK-1A`)
- **Frontend Static Hygiene trên tệp mới (`web/src/ext/__tests__/pack1b-contract-parity.test.ts`):**
  - `npx oxfmt --check`: `EXIT=0` (`All matched files use the correct format`)
  - `npx oxlint`: `EXIT=0` (`0 warnings, 0 errors`)
  - `npx tsc --noEmit`: `0` lỗi trên `pack1b-contract-parity.test.ts`

## 3. Kết Quả Thực Thi Kiểm Thử & Tự Chữa Lành (Run-and-Heal Log)

### 3.1 Lần chạy Go CGO qua Docker BuildKit (`ragflow-go-builder:wave6`, `.bmad-loop/cache/Dockerfile.tea-pack1b`)
- **Vòng 1 (Phát hiện & chữa lành lỗi cấu trúc test):**
  - Tách phần kiểm thử `UPSERT_API` ra `internal/router/pack1b_upsert_gateway_boundary_test.go` để tránh import cycle `internal/service -> internal/ext/sync -> internal/service`.
  - Dùng đúng kiểu `common.ErrorCode` cho JSON decode response và `&mcpclient.UpstreamAuthError` cho nhánh 401 dynamic auth.
- **Vòng cuối (PASS 100%, `EXIT=0`):**
  - `ok ragflow/internal/service 20.596s`
  - `ok ragflow/internal/router 0.090s`
  - `ok ragflow/internal/ext/gateway 1.524s`
  - `ok ragflow/internal/ext/mcp 0.020s`
  - `ok ragflow/internal/ext/schema 8.543s`
  - `ok ragflow/internal/ext/scope 0.012s`
  - `ok ragflow/internal/ext/sync 0.481s`
  - `ok ragflow/internal/deepdoc/native 0.005s`
  - `ok ragflow/internal/deepdoc/native/croptest 0.005s`

### 3.2 Lần chạy Frontend (`web/`)
- **Vòng 1 (Chữa lành thứ tự assertion backoff):** `clearStreamState` được gọi sau cửa sổ backoff `200ms` trước khi `replayTurn` chạy; cập nhật assertion xác minh cả trước và sau `jest.advanceTimersByTime(250)`.
- **Vòng cuối (PASS 100%, `EXIT=0`):**
  - `npx jest src/ext/__tests__/`: **5/5 suites PASS, 23/23 tests PASS** (`origin-matcher.test.ts`, `ext-alias.test.ts`, `pack1b-contract-parity.test.ts`, `mcp-auth-bridge.test.ts`, `ext-seam-boundary.test.ts`).
  - `EXIT_CODES: fmt=0 check=0 lint=0 jest=0 tsc_new_file_errors=0`.

## 4. Kiểm Chứng Liveness Hiện Tại & Tái Sử Dụng Bằng Chứng Live Gate S7

Không có bất kỳ commit mã sản phẩm nào sau `b71b0c11b` (S7). Toàn bộ bằng chứng Live Gate M2 trong `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` được tái sử dụng hợp lệ và xác nhận lại sức khỏe runtime:

- **Liveness Check trực tiếp (2026-12-30):**
  - `docker ps --filter name=ragflow`: `ragflow-server` (`Up`), `ragflow-local-ai-hub` (`Up (healthy)`), `ragflow-mysql`, `ragflow-es01`, `ragflow-kvrocks`, `ragflow-nats`, `ragflow-minio` đều `Up (healthy)`.
  - `GET http://localhost:3060/`: **HTTP 200**.
  - `GET http://localhost:18000/health`: **HTTP 200**.
- **Bằng chứng Live Gate S7 tái sử dụng (`RETURN_EVIDENCE_BUNDLE_PACK1B.md`):**
  - Backup MySQL: `.bmad-loop/cache/backup_pre_pack1b.sql` (`992,416` bytes, SHA-256 `1EF65B78...3CD2F`).
  - Full Go CGO unit suite: **161/161** unique packages PASS (`0` FAIL), `tools/local-ai-hub` `go test` PASS, `/ragflow/bin/ragflow_server --help` `EXIT=0`.
  - Frontend: diff-scoped `oxfmt`/`oxlint`/`tsc` (`0` lỗi PACK-1B) + Jest (`6/6` suites, `25/25` tests) + `npm run build` (`EXIT=0`).
  - Regression E2E `GATE-01..09`: **11/11 PASS** (`EXIT=0`).
  - Live Probes `Live-1..6` trên `:3060` + `:18000`: **6/6 PASS**, `LEAKS=0`, `CLEANUP_CHECK: kb=0 canvas=0 dialog=0 mcp=0 sync_map=0`.
