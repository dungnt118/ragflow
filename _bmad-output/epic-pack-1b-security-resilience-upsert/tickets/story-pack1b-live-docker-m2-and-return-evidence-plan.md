---
title: '[PACK-1B · LIVE GATE M2] Backup MySQL, Full Build/Test, Deploy :3060 + :18000, GATE-01..09 & Return Evidence Bundle'
type: chore
ticket: 7
created: '2026-12-30'
status: built
baseline_revision: '9940f511f6effb7ce73378439b0e19f183c9d5fb'
route: full
route_source: pinned
risk: high
review: thorough
review_source: pinned
lenses_ran: [blind-hunter, edge-case-hunter, verification-gap, intent-alignment]
review_loop_iteration: 0
followup_review_recommended: false
context:
  - _bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - _bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md
  - portainer-stack.yaml
  - docker/docker-compose.local-ai-hub.yml
  - internal/e2e/closedloop/full_platform_e2e_test.go
warnings: [oversized]
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-13, REQ-14, INV-1, INV-2, INV-3, INV-4, INV-5, INV-6, OKR-1, OKR-2, OKR-3

**Problem:** Toàn bộ 6 Story `S1..S6` của tiểu gói `PACK-1B` đã hợp nhất tại commit `9940f511f6effb7ce73378439b0e19f183c9d5fb`, nhưng chưa có bằng chứng thực thi sống trên cụm Docker Desktop cục bộ (`:3060` + `:18000`), chưa kiểm chứng hồi quy toàn cục `GATE-01..09`, chưa sao lưu live MySQL trước khi deploy và chưa xuất hồ sơ bàn giao nguyên văn `RETURN_EVIDENCE_BUNDLE_PACK1B.md` cho cổng Mốc `M2`.

**Approach:** Thực thi tuần tự cổng kiểm chứng sống Mốc `M2` trên cùng revision `9940f511f`: kiểm toán `RFX-1`, sao lưu live MySQL `rag_flow`, chạy trọn bộ kiểm thử Go CGO + `local-ai-hub` + Frontend diff-scoped & production build, rebuild & deploy Docker `:3060` và `:18000`, chạy hồi quy `GATE-01..09` cùng 6 kịch bản sống `Live-1..6`, dọn sạch dữ liệu test tạm, quét rò rỉ secret `LEAKS=0` và đóng gói nguyên văn 5 mục bằng chứng vào `RETURN_EVIDENCE_BUNDLE_PACK1B.md`.

## Boundaries & Constraints

**Always:**
- `INV-1`: `0` tệp custom trong `internal/migration/v000*.go`; giữ nguyên bảng `external_document_sync_map` từ `PACK-1A`.
- `INV-2`: Mã mới `PACK-1B` cô lập trong `internal/ext/`, `*_custom.go`, `custom_routes.go`, `web/src/ext/`; spine hooks `<= 15` dòng thêm mới.
- `INV-3`: `0` rò token `X-MCP-Authorization` trong tool-text/SSE/logs/DB/Return Evidence Bundle (`LEAKS=0`), `0` dòng sửa `web/src/components/floating-chat-widget.tsx`.
- `INV-4`: Mọi truy vấn GORM trên định danh chuỗi dùng explicit binding.
- `INV-5`: Bảo toàn `@/ee`, 9 cụm tính năng custom và `GATE-01..09` PASS 100%.
- `INV-6`: Bắt buộc hoàn tất sao lưu live MySQL `.bmad-loop/cache/backup_pre_pack1b.sql` (`size > 0`, `-- MySQL dump`..`-- Dump completed`) trước khi recreate container `ragflow-server`, và chạy đủ 6 kịch bản sống `Live-1..6` trên `:3060` + `:18000`.

**Never:**
- Không chỉnh sửa bất kỳ tệp tracked nào trên `$MAIN_ROOT`, không sửa `portainer-stack.yaml`, `portainer.env`, `docker/docker-compose.local-ai-hub.yml`, `floating-chat-widget.tsx`, `internal/ext/schema/ensure.go`, `internal/ext/schema/models.go`.
- Không in mật khẩu từ `portainer.env` ra stdout, log hay tệp Markdown; mọi giá trị bí mật phải che `<REDACTED>`.
- Không tóm tắt miệng bằng chứng hoặc bỏ qua bất kỳ kịch bản nào trong 5 mục `SPEC.md §3` và 6 kịch bản `Live-1..6`.
- Không để tồn đọng bản ghi test tạm (`pack1b_smoke_` / `clt_`) trên live stack sau khi kết thúc kiểm chứng.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| INV-1 | RFX-1 & Migration Audit | `audit_upstream_delta.ps1 -SkipFetch`, `git diff --numstat 92efb6251..HEAD` | `RFX-02 custom slot violations : 0`, `0` dòng sửa tệp cấm, spine hooks `<= 15` dòng | Báo `blocked` nếu phát hiện vi phạm |
| INV-6 | Live MySQL Pre-Deploy Backup | `mysqldump` DB `rag_flow` trên `ragflow-mysql` trước recreate | Tạo `.bmad-loop/cache/backup_pre_pack1b.sql` (`size > 0`), có `-- MySQL dump`, `-- Dump completed` và SHA-256 | Dừng deploy ngay nếu dump lỗi |
| OKR-3 | Full Go CGO + Hub + FE Gate | `./build.sh --test ./internal/...`, `tools/local-ai-hub` `go test`, FE diff-scoped `oxfmt`/`oxlint`/`tsc` + Jest + `npm run build`, `--help` | Toàn bộ unit suite PASS, `--help` exit `0` (`0` panic), FE build exit `0` | Báo `blocked` kèm log lỗi thật |
| REQ-13 | Live-1 Scope Lock | Gửi `locked_meta_data_filter` / `locked_doc_ids` giả từ client vào Agent khóa scope trên `:3060` | Server bỏ qua/chặn payload giả, `0%` rò chéo tài liệu ngoài scope | Báo `blocked` nếu lọt chunk ngoài scope |
| REQ-13 | Live-2 MCP Fallback (`timeout12s`, `503`) | Agent gọi `local-ai-hub :18000` trigger `timeout12s` và `503` | `0%` crash Eino, LLM trả lời mềm bằng KB, `counters.mcp_faults` tăng | Báo `blocked` nếu sập phiên hoặc crash |
| REQ-13 | Live-3 Dynamic Auth `401 TOKEN_EXPIRED` | Agent gọi Dynamic MCP `http://ragflow-local-ai-hub:8000/mcp` với `Bearer expired-token` (kèm override env tạm `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false` rồi hoàn nguyên) | SSE phát `event: mcp_auth_expired` (`TOKEN_EXPIRED`), không lộ chuỗi `expired-token` | Hoàn nguyên container `ragflow-server` dù pass hay fail |
| REQ-13 | Live-4 Rate Limit `429` | Burst vượt ngưỡng burst `20` trên tuyến completion công cộng `:3060` | Trả `HTTP 429` kèm header `Retry-After` > 0 | Ghi nhận nguyên văn status & header |
| REQ-13 | Live-5 Wildcard Origin `*.qltn.vn` | Gọi bot cấu hình `https://*.qltn.vn` với `Origin: https://toa-nha-25.qltn.vn` và `Origin: https://evil.com` | `toa-nha-25.qltn.vn` PASS, `evil.com` trả `HTTP 403` | Kiểm chứng đồng bộ Chatbot/Agentbot |
| REQ-13 | Live-6 UPSERT_API Idempotent | `PUT` lần 1 -> `PUT` lần 2 đảo thứ tự key `meta_fields` -> `PUT` lần 3 đổi nội dung -> `DELETE` lần 1 -> `DELETE` lần 2 trên `:3060` + MySQL/MinIO/ES thật | `201 created` -> `200 unchanged` (`0` re-embed) -> `200 updated` -> `200 deleted` -> `200 not_found_idempotent` | Dọn sạch dataset/doc tạm sau test |
| INV-5 | GATE-01..09 Regression | Chạy `internal/e2e/closedloop/` với `-tags e2e` trên `--network ragflow_net` | 9/9 cụm tính năng custom PASS 100% (`0` hồi quy) | Báo `blocked` nếu bất kỳ GATE nào FAIL |
| REQ-14 | Return Evidence Bundle & Secret Scan | Xuất `RETURN_EVIDENCE_BUNDLE_PACK1B.md` và quét mọi secret `portainer.env` trên diff + bundle | Đủ nguyên văn 5 mục `SPEC.md §3`, `LEAKS=0` | Chặn bàn giao nếu `LEAKS > 0` |

</intent-contract>

## Code Map

- `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` -- Tệp deliverable chính (tạo mới trong `$REPO_ROOT`), lưu nguyên văn 5 mục bằng chứng Mốc `M2` đối chiếu theo mẫu `RETURN_EVIDENCE_BUNDLE_PACK1A.md`.
- `_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-live-docker-m2-and-return-evidence-plan.md` -- Kế hoạch triển khai & sổ nhật ký review của Ticket `7` trong `$REPO_ROOT`.
- `.agents/skills/ragflow_merge_upstream/scripts/audit_upstream_delta.ps1` -- Script kiểm toán `RFX-02` và khoảng cách upstream (chỉ đọc).
- `portainer-stack.yaml`, `portainer.env`, `docker/docker-compose.local-ai-hub.yml` -- Cấu hình chạy Docker Desktop `:3060` và `:18000` trên `$MAIN_ROOT` (chỉ đọc, cấm sửa).
- `internal/e2e/closedloop/` -- Bộ E2E `GATE-01..09` (`wave1..4_e2e_test.go`, `full_platform_e2e_test.go`) chạy trong Docker network `ragflow_net` với `-tags e2e`.
- `tools/local-ai-hub/main.go` -- Mock AI/MCP Hub `:18000` cung cấp `/mcp/fault/<mode>`, `?fault=&phase=`, `X-Mock-MCP-Fault`, Bearer mock tokens và `/health` (`counters.mcp_faults`).
- `internal/ext/scope/agent_scope.go`, `internal/ext/sync/handler.go`, `internal/ext/gateway/ratelimit.go`, `internal/ext/mcp/fallback.go` -- Các module mục tiêu cần kiểm chứng sống ở `Live-1..6` (chỉ đọc, không sửa trừ khi phát hiện lỗi phải báo `blocked`).

## Tasks & Acceptance

**Execution:**
- [x] `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` (Mục 1 & 2) -- Thu thập nguyên văn `audit_upstream_delta.ps1 -SkipFetch`, `git status --short`, `git log --oneline 92efb6251..HEAD`, `git diff --numstat 92efb6251..HEAD` và đối soát spine hooks `<= 15` dòng / `0` sửa tệp cấm -- Chứng minh `INV-1`, `INV-2`, `INV-3`.
- [x] `.bmad-loop/cache/backup_pre_pack1b.sql` (trên `$MAIN_ROOT`, gitignored) -- Thực thi `mysqldump` live MySQL `rag_flow`, xác minh kích thước `> 0`, header `-- MySQL dump`, footer `-- Dump completed` và SHA-256 trước khi recreate container -- Thực thi bất biến `INV-6`.
- [x] `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` (Mục 3) -- Chạy full Go CGO unit suite (`./build.sh --test ./internal/...`) trong `ragflow-go-builder:wave6`, `tools/local-ai-hub` `go test -v ./...`, Frontend diff-scoped `oxfmt`/`oxlint`/`tsc` + Jest mục tiêu + `npm run build`, rebuild `dungnt118/freepbx:ragflow` (`NEED_MIRROR=0`) + verify `--help` exit `0` -- Chứng minh chất lượng build/test `OKR-3`.
- [x] Docker Desktop `:3060` + `:18000` (trên `$MAIN_ROOT`) -- Rebuild & restart `ragflow-local-ai-hub:local`, deploy `ragflow` từ `portainer-stack.yaml` + `portainer.env`, kiểm tra `docker ps`, `docker logs --tail 80 ragflow-server` (tách riêng nhiễu `wecom`), `GET http://localhost:3060/` (`200`) và `GET http://localhost:18000/health` (`200`) -- Chuẩn bị môi trường kiểm chứng sống Mốc `M2`.
- [x] `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` (Mục 4 & 5) -- Chạy hồi quy `GATE-01..09` (`-tags e2e`, `--network ragflow_net`) và thực thi đầy đủ 6 kịch bản sống `Live-1..6` (dùng override compose tạm cho `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false` trong `Live-3` rồi hoàn nguyên container về đúng `portainer-stack.yaml` nguyên bản), dọn sạch toàn bộ tài nguyên `pack1b_smoke_` -- Chứng minh `REQ-13`, `INV-5`, `INV-6`.
- [x] `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` -- Hoàn thiện đầy đủ nguyên văn 5 mục `SPEC.md §3`, chạy quét toàn bộ giá trị secret từ `portainer.env` trên diff & bundle xác nhận `LEAKS=0`, đảm bảo `$MAIN_ROOT` sạch và commit gọn trên nhánh `autopilot/s7` -- Hoàn thành `REQ-14`, `INV-3`.

**Acceptance Criteria:**
- REQ-13: WHEN `PACK-1B` is deployed to Docker Desktop `:3060` and `ragflow-local-ai-hub :18000`, live probes shall pass 100% across `Live-1..6` and `GATE-01..09` with zero regression and zero lingering `pack1b_smoke_` resources.
- REQ-14: WHEN live verification completes, `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` shall record verbatim outputs for all five mandatory sections of `SPEC.md §3` with `LEAKS=0` against every secret in `portainer.env`.
- INV-1: WHEN `audit_upstream_delta.ps1 -SkipFetch` runs on the final branch, the output shall report `RFX-02 custom slot violations : 0` and zero custom `internal/migration/v000*.go` files.
- INV-6: WHEN `ragflow-server` is recreated, `.bmad-loop/cache/backup_pre_pack1b.sql` shall already exist on disk with non-zero size, valid dump header/footer, and recorded SHA-256.
- OKR-3: WHEN full Go CGO tests, `tools/local-ai-hub` tests, `ragflow_server --help`, and Frontend diff-scoped checks plus `npm run build` execute, every gate shall exit `0` with zero new errors on `PACK-1B` files.

## Implementation Notes

- **Kiểm toán `RFX-1` & `git diff` (`92efb6251..9940f511f`):** `audit_upstream_delta.ps1 -SkipFetch` trả `EXIT=0`, `RFX-02 custom slot violations : 0`, Invasive Ratio giảm `78.2% -> 74.9%`; `0` dòng sửa trên mọi tệp cấm (`floating-chat-widget.tsx`, `ensure.go`, `models.go`, `internal/migration/`, `portainer-stack.yaml`, `docker/docker-compose.local-ai-hub.yml`); toàn bộ tệp xương sống upstream thêm `<= 14` dòng hook.
- **Sao lưu Live MySQL (`INV-6`):** Hoàn tất `.bmad-loop/cache/backup_pre_pack1b.sql` (`992,416` bytes, `StderrBytes=0`, `-- MySQL dump 10.13` .. `-- Dump completed on 2026-12-30 04:46:39`, SHA-256 `1EF65B7861F45067F0DC727FD7C1C63749709AE418B3BD6EC9D0AC1D5623CD2F`) trước khi recreate `ragflow-server`.
- **Full Build & Tests (`OKR-3`):**
  - Full Go CGO unit suite (`./build.sh --test ./internal/...` trên `ragflow-go-builder:wave6`): `EXIT=0`, `161/161` unique packages PASS (`163` dòng `ok`, `0` FAIL).
  - `tools/local-ai-hub` `go test -v ./...`: `EXIT=0`, PASS (`0.103s`).
  - Frontend (`D:\PROJECTS\RagFlowMaster\web`): `oxfmt --check` (`13/13` PASS), `oxlint` (`src/ext/` `0` errors / `0` warnings; `13` tệp `0` errors / `16` warnings tiền nhiệm), `tsc --noEmit` (`0` lỗi trên `13` tệp `PACK-1B`, `68` lỗi baseline tiền nhiệm giữ nguyên), Jest mục tiêu (`6/6` suites, `25/25` tests PASS gồm `AI-RETRO-02`), `npm run build` (`EXIT=0`).
  - Production image `dungnt118/freepbx:ragflow` (`sha256:7c4fcc5a18957a5e0a30ac9b0f8723020cc5a6db09088eebeb98a2c4b2d5e04f`) + `/ragflow/bin/ragflow_server --help` (`EXIT=0`, `0` panic); `ragflow-local-ai-hub:local` (`sha256:a612a788b39a6e94a07f65afb90d8ad9a5aaff260eb3639697349b7953fc7615`) lên `:18000` có `counters.mcp_faults`.
- **Deploy `:3060`/`:18000`, `GATE-01..09` & `Live-1..6` (`REQ-13`, `INV-5`, `INV-6`):**
  - `GATE-01..09` (`ragflow-e2e-runner:wave6` trên `--network ragflow_net` trỏ `http://ragflow-server` nginx `:80`): **11/11 PASS (`EXIT=0`)**.
  - `Live-1..Live-6`: **6/6 PASS (`EXIT=0`)** trên `:3060` + `:18000` (Live-1 Scope Lock `0%` rò chéo + fail-closed; Live-2 MCP `503` & `timeout12s` `10.04s` `0` crash + S4 direct hub probes; Live-3 Dynamic `401 TOKEN_EXPIRED` -> SSE `mcp_auth_expired` & `401 CREDENTIAL_REVOKED` -> `mcp_auth_cleared`, `leak_sse=False`, `leak_log=False`, đã hoàn nguyên container về chuẩn `portainer-stack.yaml` và xóa override tạm; Live-4 Rate Limit 20 pass + 5 `HTTP 429` `Retry-After=1`; Live-5 Wildcard `https://*.qltn.vn` Chatbot+Agentbot `200`/`403` parity; Live-6 UPSERT_API `201 created` -> `200 unchanged` `embed_delta=0` -> `200 updated` -> `200 deleted` -> `200 not_found_idempotent`). Dọn sạch 100%: `CLEANUP_CHECK: kb=0 canvas=0 dialog=0 mcp=0 sync_map=0`.
- **Return Evidence Bundle & Secret Scan (`REQ-14`, `INV-3`):** Đã xuất [RETURN_EVIDENCE_BUNDLE_PACK1B.md](../RETURN_EVIDENCE_BUNDLE_PACK1B.md) nguyên văn đủ 5 mục `SPEC.md §3` (`1,365` dòng); quét toàn bộ `9` secret từ `portainer.env` trên `git diff 92efb6251..HEAD` và bundle trả `LEAKS=0`.

## Plan Change Log

## Review Triage Log

### 2026-12-30 — Review pass (`blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`)
- verdicts: 3 findings — high 0, medium 1, low 1, false 1, maybe-false 0
- findings:
  - `[medium]` `[patch]` (`blind-hunter` / `verification-gap`) Bảng tóm tắt Mục 6 & Đầu trang của `RETURN_EVIDENCE_BUNDLE_PACK1B.md` ghi lệch số đếm so với log nguyên văn ở Mục 3.4 (`oxlint` ghi `0 warnings` trong khi log 3.4.2 ghi `16 warnings, 0 errors` trên 13 tệp và `0/0` trên `src/ext/`; Jest ghi `5/5 suites` trong khi log 3.4.4 chạy `6/6 suites · 25/25 tests`) — Đã sửa bộ sinh `.bmad-loop/cache/gen_bundle_pack1b.py`, đối chiếu thực thi `npx oxlint src/ext/` (`0/0`), tái tạo `RETURN_EVIDENCE_BUNDLE_PACK1B.md` khớp 100% với log nguyên văn và chạy lại quét `LEAKS=0`.
  - `[low]` `[patch]` (`blind-hunter` / `edge-case-hunter`) Ký tự UTF-8 BOM (`\ufeff`) đầu các tệp log PowerShell 5.1 bị lọt vào đầu khối code Markdown và có dòng `System.Management.Automation.RemoteException` trong log Jest 3.4.4 — Đã chuyển sang đọc `utf-8-sig` + lọc dòng wrapper PowerShell trong Jest, xác nhận `BOM_COUNT=0`.
  - `[false]` `[reject]` (`intent-alignment`) Nghi vấn liệu `Live-3` dùng override tạm `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false` có làm thay đổi stack chuẩn `portainer-stack.yaml` / `portainer.env` hay không — Bác bỏ bằng bằng chứng đĩa & runtime: `git status --porcelain` trên `$MAIN_ROOT` trống hoàn toàn, tệp override tạm trong `.bmad-loop/cache/` đã bị xóa trong khối `finally`, và `docker inspect ragflow-server` sau kiểm chứng (Mục 4.4) chỉ còn `ALLOW_ANY_HOST=1` (`override_removed=True`).

## Auto Run Result

- **Status:** built
- **Summary of implemented change:** Hoàn tất cổng kiểm chứng sống Mốc `M2` cho toàn bộ tiểu gói `PACK-1B` (`9940f511f`): kiểm toán `RFX-1` (`RFX-02=0`), sao lưu live MySQL (`backup_pre_pack1b.sql`), chạy full Go CGO (`161/161` packages), `tools/local-ai-hub` (`go test`), Frontend diff-scoped + Jest (`6/6` suites, `25/25` tests) + `npm run build`, build & deploy Docker `:3060` + `:18000`, xác nhận `GATE-01..09` (`11/11` PASS) và `Live-1..6` (`6/6` PASS, `CLEANUP_CHECK=0`), xuất nguyên văn [RETURN_EVIDENCE_BUNDLE_PACK1B.md](../RETURN_EVIDENCE_BUNDLE_PACK1B.md) với `LEAKS=0`.
- **Files changed:**
  - `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` -- Hồ sơ bằng chứng nguyên văn đủ 5 mục `SPEC.md §3` cho Cổng Mốc `M2`.
  - `_bmad-output/epic-pack-1b-security-resilience-upsert/tickets/story-pack1b-live-docker-m2-and-return-evidence-plan.md` -- Kế hoạch triển khai, ghi chú thực thi và sổ triage review của Ticket `7`.
- **Review findings breakdown:** Patched `1` medium (đồng bộ số đếm bảng tóm tắt `oxlint` `0/16` & `src/ext/` `0/0` + Jest `6/6 suites · 25/25 tests` khớp 100% log nguyên văn), patched `1` low (loại bỏ UTF-8 BOM `\ufeff` & wrapper Jest), deferred `0`, rejected `1` false (`Live-3` override tạm đã hoàn nguyên sạch 100%, không sửa `portainer-stack.yaml`/`portainer.env`).
- **Follow-up review recommendation:** `false` (patched counts by verdict: `high=0, medium=1, low=1`; toàn bộ bản vá chỉ là căn chỉnh bảng tóm tắt Markdown và định dạng BOM đã được xác minh trực tiếp trên đĩa với `BOM_COUNT=0` và `LEAKS=0`).
- **Verification performed:** `audit_upstream_delta.ps1 -SkipFetch` (`EXIT=0`, `RFX-02=0`), `mysqldump` (`EXIT=0`, `992,416` bytes), Go CGO `./build.sh --test ./internal/...` (`EXIT=0`, `161/161` packages), `tools/local-ai-hub` `go test -v ./...` (`EXIT=0`), `ragflow_server --help` (`EXIT=0`), Frontend `oxfmt`/`oxlint`/`tsc`/`jest`/`npm run build` (`EXIT=0`, `0` lỗi PACK-1B), `GATE-01..09` (`EXIT=0`, `11/11` PASS), `Live-1..6` (`EXIT=0`, `6/6` PASS), secret scan (`SECRETS_CHECKED=9`, `LEAKS=0`).
- **Residual risks:** Không có rủi ro mở trong phạm vi `PACK-1B`; tiếp tục ghi nhận minh bạch `68` lỗi `tsc` tiền nhiệm ngoài phạm vi `PACK-1B` trên `web/` và `2` dòng log lỗi tài khoản `wecom` tiền nhiệm `338289ecc69a4ea7b52e92cfd5ac2058` trên DB live.

## Design Notes

- **Kỹ thuật chạy `Live-3` (`http://ragflow-local-ai-hub:8000/mcp`):** Hiện tại `portainer-stack.yaml` đã đặt `ALLOW_ANY_HOST=1` nhưng chưa đặt `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false` (mặc định production là `true`). Để kiểm chứng cả 2 khía cạnh mà KHÔNG sửa `portainer-stack.yaml` hay `portainer.env`: (1) ghi nhận rõ cấu hình mặc định bảo mật HTTPS trên stack chuẩn, (2) chỉ riêng lúc chạy probe `Live-3` truyền thêm tệp compose override tạm trong `$MAIN_ROOT\.bmad-loop\cache\compose.live3-http.override.yml` bổ sung `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false`, và (3) ngay sau khi `Live-3` kết thúc lập tức chạy lại `docker compose -f portainer-stack.yaml --env-file portainer.env up -d --force-recreate ragflow` để hoàn nguyên container về 100% cấu hình mặc định và xóa tệp override tạm.
- **Tái sử dụng quy chuẩn bằng chứng M1:** Cấu trúc `RETURN_EVIDENCE_BUNDLE_PACK1B.md` bám sát bố cục 5 mục của `SPEC.md §3` và mẫu đã duyệt `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (kèm bảng tóm tắt cổng M2, đối chiếu SHA image đang chạy, và mục tách bạch baseline tiền nhiệm `web/` + nhiễu log `wecom`).

## Verification

**Commands:**
- `powershell -ExecutionPolicy Bypass -File "D:\PROJECTS\RagFlowMaster\.agents\skills\ragflow_merge_upstream\scripts\audit_upstream_delta.ps1" -SkipFetch` -- expected: `EXIT=0`, `RFX-02 custom slot violations : 0`.
- `docker run --rm -v "D:\PROJECTS\RagFlowMaster\tools\local-ai-hub:/src" -w /src ragflow-go-builder:wave6 go test -v ./...` -- expected: `EXIT=0`, `PASS`.
- Docker BuildKit full Go CGO `./build.sh --test ./internal/...` trên `ragflow-go-builder:wave6` -- expected: `EXIT=0`, `0` FAIL.
- `docker run --rm --entrypoint /ragflow/bin/ragflow_server dungnt118/freepbx:ragflow --help` -- expected: `EXIT=0`, `0` panic.
- Frontend checks trong `D:\PROJECTS\RagFlowMaster\web`: diff-scoped `oxfmt --check`, `oxlint`, filtered `tsc --noEmit`, targeted Jest + `npm run build` -- expected: `EXIT=0`.
- Closed-loop E2E `GATE-01..09` (`-tags e2e`, `--network ragflow_net`) + 6 live probes `Live-1..6` -- expected: `PASS 100%`.
- Secret leak scan từ `portainer.env` trên `git diff 92efb6251..HEAD` và `RETURN_EVIDENCE_BUNDLE_PACK1B.md` -- expected: `LEAKS=0`.
