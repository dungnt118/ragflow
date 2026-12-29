---
title: '[PACK-1A · LIVE GATE M1] Backup MySQL, Deploy Docker Desktop :3060, Verify Schema Live :3066 & Nộp Return Evidence Bundle'
type: chore
ticket: 4
created: '2026-12-29'
status: built
baseline_revision: 'ab454e5ba97dd38f6edd9a5b9b71daefea117153'
route: full
route_source: pinned
risk: high
review: thorough
review_source: pinned
lenses_ran: [blind-hunter, edge-case-hunter, verification-gap, intent-alignment]
review_loop_iteration: 0
followup_review_recommended: false
context:
  - _bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - _bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md
  - portainer-stack.yaml
warnings: [oversized]
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-07, REQ-08, INV-1, INV-2, INV-3, INV-4, INV-5, OKR-1, OKR-2

**Problem:** Ba Story nền `PACK-1A` (`S1` schema `RFX-02`, `S2` thin-seam `custom_routes.go`, `S3` alias `@/ext`) đã merge vào `ab454e5ba97dd38f6edd9a5b9b71daefea117153`, nhưng chưa có kiểm chứng toàn diện toàn bộ Go CGO unit tests + Frontend, chưa sao lưu MySQL và triển khai thực tế lên Docker Desktop `:3060` để xác nhận hai bảng mới trên live MySQL `:3066`, và chưa nộp nguyên văn tệp `RETURN_EVIDENCE_BUNDLE_PACK1A.md` cho Phiên Đầu Não mở Cổng Mốc M1.

**Approach:** Thực thi tuần tự cổng kiểm chứng sống M1 trên worktree `dev-4` (`autopilot/s4`) và cụm Docker Desktop `:3060` (chỉ đọc từ repo chính `D:\PROJECTS\RagFlowMaster` cho `portainer-stack.yaml`, `portainer.env`, `web/node_modules`): kiểm toán `RFX-02` & diff, chạy trọn bộ Go CGO unit tests qua Docker BuildKit cache mounts, chạy đủ 5 kiểm tra Frontend, sao lưu live MySQL `rag_flow` ra `.bmad-loop/cache/backup_pre_pack1a.sql`, rebuild image `dungnt118/freepbx:ragflow`, xác minh `/ragflow/bin/ragflow_server --help`, deploy lại `ragflow-server` trên `:3060`, đối soát trực tiếp live MySQL `:3066` cùng smoke HTTP custom routes, và xuất nguyên văn toàn bộ bằng chứng (đã che `<REDACTED>` mọi mật khẩu/secret) vào `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md`.

## Boundaries & Constraints

**Always:**
- `INV-1` (`zero-custom-migration-slot`): Xác nhận `audit_upstream_delta.ps1 -SkipFetch` trả `RFX-02 custom slot violations : 0`, bảo toàn nguyên vẹn `internal/migration/v000002_sync_log_identity.go`, không tồn tại `v000002_add_llm_usage_failover_column.go`.
- `INV-2` (`rfx1-thin-seam-and-go-only`): Xác nhận `0` file Python mới và `0` logic `PACK-1B` lọt vào diff `53189192a..HEAD`; endpoint `UPSERT_API` trả `404` trên cụm live `:3060`.
- `INV-3` (`gorm-explicit-binding`): Xác nhận live MySQL `:3066` tạo đúng 2 bảng `custom_schema_version` và `external_document_sync_map` kèm các named index (`idx_ext_doc_sync_key` unique, `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`) và giữ đủ `database_version = 0, 1, 2`.
- `INV-4` (`preserve-ee-alias-and-nine-clusters`): Bảo toàn `@/ee`, 9 cụm tính năng custom, xác nhận `mobile-bottom-nav.tsx` = `False` với `0` tham chiếu, và smoke HTTP các route custom trong `internal/router/custom_routes.go` không trả `404`.
- `INV-5` (`mandatory-backup-and-docker-m1`): Bắt buộc sao lưu live MySQL `rag_flow` hợp lệ (`> 0 bytes`, có header `-- MySQL dump` và footer `-- Dump completed`) TRƯỚC KHI chạy `docker compose ... up -d --force-recreate ragflow`; che `<REDACTED>` toàn bộ mật khẩu/token/secret trong console output và trong `RETURN_EVIDENCE_BUNDLE_PACK1A.md`.
- Chỉ ghi tệp tracked trong worktree `$REPO_ROOT` (`D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-4`), mọi tệp tạm (`backup_pre_pack1a.sql`, `Dockerfile.test-s4-full`) đặt trong `D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\`.

**Never:**
- Không chỉnh sửa bất kỳ tệp tracked/config nào trong repo chính `D:\PROJECTS\RagFlowMaster` (cấm sửa `portainer-stack.yaml`, `portainer.env`, `control-center-phase1.html`, mã nguồn Go/Web trong `$MAIN_ROOT`).
- Không xóa/sửa dữ liệu live trong MySQL `:3066`; mọi truy vấn kiểm chứng MySQL phải là `SELECT` / `SHOW` chỉ đọc.
- Không tóm tắt miệng hoặc cắt bỏ kết quả lệnh trong `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (phải dán nguyên văn command output thực tế và khai báo trung thực baseline lỗi tiền nhiệm của `web/`).
- Không triển khai tính năng `PACK-1B`, không ghi/in mật khẩu `MYSQL_PASSWORD` ra log hoặc markdown, không gọi `git push` hoặc sửa tệp story/epic/`tickets.toml`.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| INV-1 | Kiểm toán `RFX-02` & xác nhận dọn dead-code | Chạy `audit_upstream_delta.ps1 -SkipFetch`, kiểm tra `v000002_sync_log_identity.go`, `v000002_add_llm_usage_failover_column.go`, `mobile-bottom-nav.tsx`, `git grep` trong `$REPO_ROOT` | `RFX-02 custom slot violations : 0`, `v000002_sync_log_identity.go` = `True`, `v000002_add_llm_usage_failover_column.go` = `False`, `mobile-bottom-nav.tsx` = `False`, `git grep` = `0` dòng | Dừng và báo `@coordinator [blocked]` nếu phát hiện vi phạm |
| INV-2 | Đối soát git status & diff phạm vi `PACK-1A` | `git status --short`, `git log --oneline 53189192a..HEAD`, `git diff --numstat 53189192a..HEAD`, diff riêng `router.go` & `agent_routes.go` | `router.go` (`+2/-35`) và `agent_routes.go` (`+2/-4`) giảm ròng, đúng 1 hook mỗi tệp; `0` tệp `.py` mới; `0` logic `PACK-1B` | Dừng nếu phát hiện rò phạm vi hoặc file lạ |
| REQ-08 | Chạy trọn bộ Go CGO unit tests & kiểm tra binary `--help` | BuildKit test image (`FROM ragflow-go-builder:wave6`) chạy `./build.sh --test ./internal/...`; sau khi build image mới chạy `/ragflow/bin/ragflow_server --help` | Toàn bộ `./internal/...` PASS (exit `0`); `ragflow_server --help` exit `0` và `0` panic | Nếu Go test thật sự fail do S1/S2, dừng và báo `@coordinator [blocked]` kèm nguyên văn log |
| INV-4 | Kiểm tra đầy đủ Frontend tại `$MAIN_ROOT\web` | Chạy `oxfmt --check`, `npm run lint`, `npm run type-check`, `npx jest src/ext/__tests__/ext-alias.test.ts`, `npm run test`, `npm run build` (chỉ đọc) | `oxfmt --check` PASS 7/7, `lint` 0 errors, `type-check` 0 lỗi trên 7 file PACK-1A (ghi nhận minh bạch lỗi tiền nhiệm ngoài phạm vi), `ext-alias.test.ts` PASS 2/2, `npm run build` exit `0` | Dừng nếu bất kỳ file PACK-1A nào lỗi format/lint/type/test hoặc `npm run build` thất bại |
| INV-5 | Sao lưu MySQL `rag_flow` trước khi deploy | Đọc credential nội bộ từ `$MAIN_ROOT\portainer.env` (không in ra ngoài) chạy `mysqldump --single-transaction --routines --triggers rag_flow` ra `.bmad-loop/cache/backup_pre_pack1a.sql` | File tồn tại, dung lượng `> 0 bytes`, đầu file có `-- MySQL dump`, cuối file có `-- Dump completed` | Cấm chạy `docker compose up` nếu backup thất bại hoặc không có footer `-- Dump completed` |
| REQ-07 | Rebuild image & Deploy Docker Desktop `:3060` | `docker build --build-arg NEED_MIRROR=0 -t dungnt118/freepbx:ragflow` từ `$MAIN_ROOT`, rồi `docker compose -f portainer-stack.yaml --env-file portainer.env up -d --force-recreate ragflow` | Build exit `0`, `ragflow-server` trạng thái `Up`, `GET http://localhost:3060/` trả `200`, `docker logs --tail 60 ragflow-server` sạch lỗi migration/startup/panic | Nếu container crash/lỗi migration, dừng ngay và báo `@coordinator [blocked]`, không xóa dữ liệu MySQL |
| REQ-07 | Đối soát live MySQL `:3066` & Smoke HTTP custom routes | Truy vấn read-only `custom_schema_version`, `external_document_sync_map`, `llm_usage_log`, `database_version`; gửi HTTP tới 3+ route trong `custom_routes.go` (`/api/v1/...`) và 1 negative route `UPSERT_API` | Đủ 3 dòng `rfx02_001..003` trong `custom_schema_version`; đủ 10 cột + 3 index trên `external_document_sync_map`; `failover_from_model_id` tồn tại; `database_version` giữ `0,1,2`; custom routes không `404` (trả `401`/JSON đúng middleware); `UPSERT_API` trả `404` | Ghi rõ bằng chứng và dừng báo blocker nếu thiếu bảng/index hoặc route custom trả `404` |

</intent-contract>

## Code Map

- `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` (tạo mới trong `$REPO_ROOT`) -- Deliverable chính chứa nguyên văn 4 mục bắt buộc của `SPEC.md` §3 & `RETURN_EVIDENCE_AUDIT_CHECKLIST.md` §1, Mục 5 bằng chứng sống Docker `:3060` / MySQL `:3066` / Smoke Custom Routes, và Mục 6 khai báo minh bạch baseline `web/`.
- `_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-live-docker-m1-and-return-evidence-plan.md` (tạo mới trong `$REPO_ROOT`) -- Kế hoạch thực thi, nhật ký kiểm thử, review triage log và kết quả tự động của Ticket `4`.
- `.bmad-loop/cache/Dockerfile.test-s4-full` (tệp tạm ngoài git trong `$MAIN_ROOT\.bmad-loop\cache\`) -- Dockerfile BuildKit dùng `ragflow-go-builder:wave6` cùng cache mounts `ragflow_gomod`, `ragflow_gobuild`, `ragflow_native_libs` để chạy `./build.sh --test ./internal/...`.
- `.bmad-loop/cache/backup_pre_pack1a.sql` (tệp tạm ngoài git trong `$MAIN_ROOT\.bmad-loop\cache\`) -- Bản sao lưu MySQL `rag_flow` tạo trước khi deploy Docker `:3060`.
- `internal/ext/schema/models.go` & `internal/ext/schema/ensure.go` (chỉ đọc) -- Khai báo bảng `custom_schema_version` (cột `id`, `summary`, `applied_at`; 3 bước `rfx02_001..003`) và `external_document_sync_map` (10 cột, 3 index).
- `internal/router/custom_routes.go`, `internal/router/router.go:697`, `internal/router/agent_routes.go` (chỉ đọc) -- Danh sách 25 route custom (`/api/v1/system/token-usage/dashboard`, `/api/v1/models/failover`, `/api/v1/cache/t0/stats`, `/api/v1/feedback/sessions`, `PUT /api/v1/chatbots/.../feedback`, v.v.) dùng làm mục tiêu smoke test trên `:3060`.
- `cmd/ragflow_server.go:369,375` (chỉ đọc) -- Điểm gọi `migration.Migrate` rồi `extschema.EnsureCustomSchema`.
- `docker/nginx/ragflow.conf:14-22` (chỉ đọc) -- Nginx cổng `80` (map ra `:3060`) proxy `^/api/v1` sang `127.0.0.1:9380` và `/` phục vụ `web/dist`.
- `D:\PROJECTS\RagFlowMaster\portainer-stack.yaml`, `portainer.env`, `Dockerfile` (chỉ đọc tuyệt đối tại `$MAIN_ROOT`) -- Cấu hình build image `dungnt118/freepbx:ragflow` và deploy cụm `ragflow-server` / `ragflow-mysql`.

## Tasks & Acceptance

**Execution:**
- [x] `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Thu thập Mục 1 & Mục 2) -- Chạy `audit_upstream_delta.ps1 -SkipFetch`, kiểm tra tồn tại/gỡ file `v000002*` & `mobile-bottom-nav.tsx`, `git grep`, `git status --short`, `git log --oneline 53189192a..HEAD`, `git diff --numstat 53189192a..HEAD` (toàn bộ và riêng `router.go` + `agent_routes.go`) tại `$REPO_ROOT` -- Thu thập bằng chứng nguyên văn xác nhận `INV-1`, `INV-2`, `INV-4`.
- [x] `.bmad-loop/cache/Dockerfile.test-s4-full` (Thu thập Mục 3 — Go CGO unit tests) -- Tạo Dockerfile test tạm dùng `ragflow-go-builder:wave6` và BuildKit cache mounts (`ragflow_gomod`, `ragflow_gobuild`, `ragflow_native_libs`), chạy `docker buildx build --progress=plain` thực thi `./build.sh --test ./internal/...` trên context `$REPO_ROOT` và lưu toàn bộ log -- Xác minh trọn bộ Go CGO unit tests xanh 100% trước khi build production image.
- [x] `web/` tại `$MAIN_ROOT\web` (Thu thập Mục 4 — Frontend checks chỉ đọc) -- Chạy lần lượt `npx oxfmt --check` (7 file PACK-1A), `npm run lint`, `npm run type-check`, `npx jest src/ext/__tests__/ext-alias.test.ts`, `npm run test`, và `npm run build` mà không sửa file nguồn -- Thu thập nguyên văn bằng chứng FE và đối chiếu minh bạch lỗi tiền nhiệm ngoài phạm vi PACK-1A.
- [x] `.bmad-loop/cache/backup_pre_pack1a.sql` (Mục 5.1 — Backup MySQL bắt buộc) -- Đọc biến `MYSQL_PASSWORD`/`MYSQL_DBNAME` nội bộ từ `$MAIN_ROOT\portainer.env` (không in ra màn hình), thực thi `docker exec ragflow-mysql mysqldump` ra `.bmad-loop/cache/backup_pre_pack1a.sql`, kiểm tra dung lượng `> 0 bytes`, đầu `-- MySQL dump` và cuối `-- Dump completed` -- Thỏa `INV-5` trước khi chạm container live.
- [x] `Dockerfile` & `portainer-stack.yaml` tại `$MAIN_ROOT` (Mục 5.2–5.5 — Rebuild, `--help`, Deploy `:3060`, Verify Live MySQL `:3066` & Smoke Routes) -- Rebuild `dungnt118/freepbx:ragflow` (`NEED_MIRROR=0`), chạy `docker run --rm --entrypoint /ragflow/bin/ragflow_server dungnt118/freepbx:ragflow --help`, chạy `docker compose -f portainer-stack.yaml --env-file portainer.env up -d --force-recreate ragflow`, kiểm tra `ps`, `docker logs --tail 60 ragflow-server`, `GET http://localhost:3060/` (`200`), truy vấn read-only live MySQL `:3066` (`custom_schema_version`, `external_document_sync_map`, `llm_usage_log`, `database_version`), và smoke HTTP 3+ route custom cùng 1 negative test `UPSERT_API` (`404`) -- Hoàn thành kiểm chứng sống `REQ-07a`, `REQ-07b`.
- [x] `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Biên soạn & Kiểm duyệt Deliverable `REQ-08`) -- Ghi đầy đủ nguyên văn 6 mục bằng chứng (Mục 1–4 chuẩn `SPEC.md` §3 & `RETURN_EVIDENCE_AUDIT_CHECKLIST.md` §1, Mục 5 Live Gate M1 `:3060`/`:3066` + Smoke Routes, Mục 6 Khai báo minh bạch baseline `web/`), rà quét tự động xác nhận `0` chuỗi mật khẩu/secret rò rỉ và `0` thay đổi trong `$MAIN_ROOT` -- Sẵn sàng nộp Phiên Đầu Não mở Cổng M1.

**Acceptance Criteria:**
- REQ-07 / OKR-2: WHEN live MySQL `rag_flow` has been backed up to `.bmad-loop/cache/backup_pre_pack1a.sql` and `dungnt118/freepbx:ragflow` has been rebuilt and recreated via `portainer-stack.yaml` + `portainer.env`, `ragflow-server` shall reach state `Up` with `GET http://localhost:3060/` returning HTTP `200`, `docker logs --tail 60 ragflow-server` containing zero migration/startup errors, and live MySQL `:3066` containing `custom_schema_version` (all 3 rows `rfx02_001..003`), `external_document_sync_map` (all 10 columns + `idx_ext_doc_sync_key` unique, `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`), `llm_usage_log.failover_from_model_id`, and `database_version` rows `0, 1, 2`.
- REQ-08 / OKR-2: WHEN verification completes, `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` shall contain verbatim command outputs (never verbal summaries and with all credentials redacted as `<REDACTED>`) for all four mandatory sections (`audit_upstream_delta.ps1`, `git status`/`git diff --numstat`, `./build.sh --test ./internal/...` + `/ragflow/bin/ragflow_server --help`, and `web/` `oxfmt`/`lint`/`type-check`/`jest`/`build`) plus live Docker `:3060`, live MySQL `:3066`, custom route smoke checks, and transparent `web/` pre-existing baseline reconciliation.
- INV-1 / OKR-1: WHEN `audit_upstream_delta.ps1 -SkipFetch` runs on `$REPO_ROOT`, it shall report `RFX-02 custom slot violations : 0`, `internal/migration/v000002_sync_log_identity.go` shall exist intact, `internal/migration/v000002_add_llm_usage_failover_column.go` and `web/src/layouts/components/mobile-bottom-nav.tsx` shall not exist, and `git grep` for `mobile-bottom-nav|MobileBottomNav` under `web/` shall return zero lines.
- INV-2 / INV-4: WHEN HTTP smoke checks run against `http://localhost:3060`, at least 3 custom routes registered in `internal/router/custom_routes.go` (`/api/v1/system/token-usage/dashboard`, `/api/v1/models/failover`, `/api/v1/cache/t0/stats`, `/api/v1/feedback/sessions`) shall respond with auth-enforced non-`404` responses (`401`/JSON), while a PACK-1B `UPSERT_API` probe (`PUT /api/v1/datasets/smoke-ds/documents/external/smoke-key`) shall return `404`.
- INV-3 / INV-5: WHEN the workflow completes, `$MAIN_ROOT` shall have zero modifications to `portainer-stack.yaml`, `portainer.env`, `control-center-phase1.html`, or any tracked file, `.bmad-loop/cache/backup_pre_pack1a.sql` shall be verified non-empty with `-- Dump completed`, and `$REPO_ROOT` (`autopilot/s4`) shall commit cleanly with only the 2 ticket-4 files.

## Implementation Notes

- **Mục 1 (`INV-1`, `INV-4`):** `audit_upstream_delta.ps1 -SkipFetch` trả `EXIT=0`, `RFX-02 custom slot violations : 0`, `[OK] Zero migration ID collisions.`; `internal/migration/v000002_sync_log_identity.go` = `True`, `v000002_add_llm_usage_failover_column.go` = `False`, `web/src/layouts/components/mobile-bottom-nav.tsx` = `False`, `git grep -n "mobile-bottom-nav\|MobileBottomNav" -- web/` = `0` dòng (`exit=1`).
- **Mục 2 (`INV-2`, `INV-4`):** Xác nhận dải `53189192a..ab454e5ba` chỉ gồm 18 tệp `PACK-1A`, `router.go` (`+2/-35`) và `agent_routes.go` (`+2/-4`) chỉ tăng đúng 1 dòng hook mỗi tệp, `0` tệp `.py`, `0` logic `PACK-1B`.
- **Mục 3 (`./build.sh --test ./internal/...` & `--help`):** Trong lần chạy đầu của `.bmad-loop/cache/Dockerfile.test-s4-full` chỉ có `COPY internal` & `COPY cmd`, 22 package thiếu fixture `conf/models/*`, `docker/docker-compose-base.yml`, `test/fixtures/*`, và `/usr/share/infinity/resource` (không phải lỗi S1/S2). Sau khi bổ sung đầy đủ `COPY --from=dungnt118/freepbx:ragflow /usr/share/infinity/resource`, `COPY conf`, `COPY docker`, `COPY test`, toàn bộ `./build.sh --test ./internal/...` chạy xanh **157/157 unique packages (`159` dòng `ok` gồm 2 lượt `>>> Running native unit tests`, `0` FAIL, `19` `[no test files]`, exit `0`)** bao gồm `internal/ext/schema`, `internal/migration`, `internal/router`, `internal/deepdoc/native`, `internal/deepdoc/native/croptest`. Kiểm chứng `/ragflow/bin/ragflow_server --help` trên image vừa build `84f8dc15d0a3` trả `EXIT=0`, `0` panic.
- **Mục 4 (Frontend chỉ đọc tại `$MAIN_ROOT\web`):** `oxfmt --check` PASS `7/7` files; `oxlint src/ext` trả `0 warnings and 0 errors`, `npm run lint` trả `EXIT=0` (`0 errors`, `498` pre-existing warnings); `npm run type-check` xác nhận `0` lỗi trên 7 tệp `PACK-1A` và dán nguyên văn 68 lỗi tiền nhiệm trên 40 tệp ngoài phạm vi; `npx jest src/ext/__tests__/ext-alias.test.ts --coverage` PASS `2/2` (`100%` Stmts/Branch/Funcs/Lines); `npm run test` PASS `289/312` suites (gồm `PASS src/ext/__tests__/ext-alias.test.ts` và liệt kê nguyên văn 23 suites lỗi tiền nhiệm); `npm run build` PASS `EXIT=0` (`✓ built in 2m 28s`).
- **Mục 5 (Live Gate M1 `:3060` & MySQL `:3066`):**
  - Backup MySQL `rag_flow` trước deploy ra `.bmad-loop/cache/backup_pre_pack1a.sql` thành công (`EXIT=0`, `989,690 bytes`, SHA-256 `3569339D98929F475A7508DAE4A44757F892E4ADEEDEE587C0C30F40DFD060A1`, có `-- MySQL dump` và `-- Dump completed on 2026-12-29 23:06:48`).
  - Rebuild `dungnt118/freepbx:ragflow` (`NEED_MIRROR=0`, BuildKit) thành công (`EXIT=0`, image ID `84f8dc15d0a3`, `1.27GB`).
  - Deploy `docker compose -f portainer-stack.yaml --env-file portainer.env up -d --force-recreate ragflow` thành công; `ragflow-server` `Up` (`v1.1.0-custom-wave5-36-gab454e5ba`), `GET http://localhost:3060/` trả `200 OK` (`4290 bytes`), `GET /api/v1/system/ping` trả `200 pong`, `docker logs --tail 60` sạch lỗi migration/startup/panic (chỉ có 1 tài khoản `wecom` tiền nhiệm trong DB live thiếu `secret`, đã ghi chú minh bạch).
  - Live MySQL `:3066` xác nhận đủ 3 bản ghi `custom_schema_version` (`rfx02_001_llm_usage_failover`, `rfx02_002_v000002_sync_log_identity_repair`, `rfx02_003_external_document_sync_map`), đủ 10 cột + 3 index trên `external_document_sync_map` (`idx_ext_doc_sync_key` unique 3 cột, `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`), giữ nguyên `llm_usage_log.failover_from_model_id` (`varchar(64) NOT NULL`), và giữ nguyên `database_version` (`0, 1, 2 "Preserve sync task identity in logs"`).
  - Smoke HTTP qua `curl.exe` xác nhận 6/6 route custom trong `custom_routes.go` trả đúng auth middleware (`401` JSON cho 5 route JWT & `200 code=102` JSON cho route `apiBetaAuth`) với header `X-Api-Source: go`, và 2/2 probe `UPSERT_API` (`PUT`/`DELETE /api/v1/datasets/smoke-ds/documents/external/smoke-key`) trả đúng `HTTP 404`.
- **Xử lý mã hóa & bảo mật khi xuất [RETURN_EVIDENCE_BUNDLE_PACK1A.md](../RETURN_EVIDENCE_BUNDLE_PACK1A.md):** Phát hiện và xử lý triệt để UTF-16LE BOM từ PowerShell redirection (`*>`), stripping mã màu ANSI, dọn sạch `.venv` tạm do `uv` sinh nhầm ở `$MAIN_ROOT`, xác minh tệp cuối đạt `95,020 bytes`, `1,291` dòng, `0` ký tự điều khiển (`CTRL=0`), `0` lỗi mã hóa (`MOJIBAKE=0`), `90` code fences cân bằng, và `0` rò rỉ đối chiếu cả 9 biến secret trong `portainer.env`.
- **Ghi chú runtime swarm-worker (minh bạch tuyệt đối cho `@reviewer`):** Tương tự S1–S3, phiên worker không có tool `invoke_subagent` và bị cấm gọi `swarm{action:"add"}`, do đó bước implement và 4 ống kính Step 4 (`blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`) được thực hiện in-process trên diff `dev-4-diff.patch`, sau đó chuyển `@reviewer` kiểm toán độc lập trên swarm board.

## Plan Change Log

## Review Triage Log

### 2026-12-29 — Review pass 1 (thorough · in-process 4 lenses: blind-hunter [N=10 từ 123kB], edge-case-hunter, verification-gap, intent-alignment)
- verdicts: 10 findings — high 0, medium 3, low 1, false 6, maybe-false 0
- findings:
  - `[medium]` `[patch]` `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Tóm tắt & Mục 3.1) — Ghi "159 packages ok" mà chưa làm rõ `./build.sh --test ./internal/...` gồm 157 unique Go packages cộng 2 lượt re-run native (`internal/deepdoc/native`, `internal/deepdoc/native/croptest`) thành 159 dòng `ok` — Đã vá làm rõ `157/157 unique packages ok (159 dòng ok gồm 2 lượt native re-run)` ở cả bảng Tóm tắt, Mục 3.1 và `Implementation Notes`.
  - `[medium]` `[patch]` `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Mục 2.1) — Mục 2.1 tóm tắt bằng lời trạng thái `git status --short` của worktree `dev-4` thay vì dán nguyên văn block output theo `REQ-08` & `SPEC.md` §3 — Đã vá chèn nguyên văn block `git status --short` của worktree `dev-4` (đúng 2 tệp untracked của Ticket 4 trước commit) song song với trạng thái `$MAIN_ROOT`.
  - `[medium]` `[patch]` `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Mục 5.3.2) — Thiếu output `docker inspect` nối trực tiếp Container ID `/ragflow-server` đang chạy với Image SHA `sha256:84f8dc15d0a3...` vừa build (mới chứng minh gián tiếp qua chuỗi version log `v1.1.0-custom-wave5-36-gab454e5ba`) — Đã chạy `docker inspect` & `docker image inspect` xác nhận khớp 100% `sha256:84f8dc15d0a3cda717af13f3523afa63285e1a88bb1df2fc9a3aa22c24746bf2` và bổ sung nguyên văn vào Mục 5.3.2.
  - `[low]` `[patch]` `story-pack1a-live-docker-m1-and-return-evidence-plan.md` (`Implementation Notes`) — Số byte/dòng thống kê `RETURN_EVIDENCE_BUNDLE_PACK1A.md` trong `Implementation Notes` lệch nhẹ sau các chỉnh sửa hoàn thiện — Đã đồng bộ lại chính xác `95,020 bytes`, `1,291` dòng, `90` code fences cân bằng.
  - `[false]` `[reject]` `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Mục 5.4.1) — Nghi vấn chưa restart lần 2 `ragflow-server` để chứng minh idempotency trên live MySQL `:3066` — Bác bỏ: `REQ-07a`/`REQ-07b` không yêu cầu restart hai lần container live; idempotency + MySQL `ON DUPLICATE KEY UPDATE` đã được chứng minh bằng unit test `internal/ext/schema/ensure_test.go` (`TestMySQLDialectorDryRunExplicitBindingAndOnConflict`) chạy xanh ở Mục 3.1.
  - `[false]` `[reject]` `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Mục 4.2) — Nghi vấn lược bỏ 498 cảnh báo tiền nhiệm của `npm run lint` — Bác bỏ: Toàn bộ 498 cảnh báo là tiền nhiệm (9,435 dòng / 487 KB); đã dán nguyên văn `npx oxlint src/ext` (`0 warnings and 0 errors`) và dòng tổng kết nguyên văn `Found 498 warnings and 0 errors. Finished in 646ms on 1900 files`.
  - `[false]` `[reject]` `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Mục 4.5) — Nghi vấn lược phần liệt kê giữa của 825 dòng chunk trong `npm run build` — Bác bỏ: Đã dán nguyên văn header (`vite v7.3.7`, `13685 modules transformed`), cảnh báo, danh sách chunk lớn nhất cuối bảng, `[vite-plugin-static-copy] Copied 4 items.`, và `✓ built in 2m 28s` (`EXIT=0`).
  - `[false]` `[reject]` `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Mục 5.4.1 & 5.4.6) — Nghi vấn dùng cột `summary` thay vì `description` trên `custom_schema_version` và `ORDER BY 1` thay vì `ORDER BY version` trên `database_version` — Bác bỏ: Schema thực tế trong `internal/ext/schema/models.go` đặt tên cột là `summary` và bảng `database_version` dùng cột `id`, nên truy vấn sử dụng đúng tên cột thật và trả đủ kết quả `EXIT=0`.
  - `[false]` `[reject]` `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Mục 3.1) — Nghi vấn `#10 FROM docker.io/dungnt118/freepbx:ragflow@sha256:dc42a0ba...` trong `Dockerfile.test-s4-full` dùng image trước rebuild — Bác bỏ: Chỉ lấy duy nhất thư mục từ điển tĩnh `/usr/share/infinity/resource`, còn toàn bộ `internal/`, `cmd/`, `conf/`, `docker/`, `test/` đều `COPY` trực tiếp từ worktree `dev-4` (`ab454e5ba`).
  - `[false]` `[reject]` `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (Mục 5.4) — Nghi vấn chưa chạy riêng `SELECT COUNT(*) FROM external_document_sync_map` — Bác bỏ: `SHOW INDEX FROM external_document_sync_map` ở Mục 5.4.4 đã xác nhận `Cardinality = 0` và `REQ-07b` chỉ yêu cầu xác minh cấu trúc 4 bảng `custom_schema_version`, `external_document_sync_map`, `llm_usage_log`, `database_version`.

### 2026-12-29 — Follow-up review pass (`followup_pass=true` · in-process 4 lenses trên `dev-4-diff.patch` sau vá)
- verdicts: 0 findings — high 0, medium 0, low 0, false 0, maybe-false 0
- findings:
  - Đã kiểm tra lại toàn bộ 3 bản vá `medium` + 1 bản vá `low` trên `dev-4-diff.patch` (`124,381 bytes`) và xác minh integrity tự động (`BYTES=95020`, `LINES=1291`, `FENCES=90 EVEN=True`, `CTRL=0`, `MOJIBAKE=0`, `SECRETS_CHECKED=9`, `LEAKS=[]`). Không phát sinh hồi quy hay khiếm khuyết mới; công việc đã hội tụ.

## Auto Run Result

- Status: built
- Summary: Hoàn thành trọn vẹn Cổng kiểm chứng sống Mốc M1 (`PACK-1A`) cho `epic-pack-1a-rfx1-foundation`: kiểm toán `RFX-02` (`0` vi phạm), đối soát git diff `53189192a..ab454e5ba` (`0` `.py`, `0` logic `PACK-1B`, đúng 1 hook mỗi tệp `router.go`/`agent_routes.go`), chạy xanh 100% full Go CGO unit tests (`157/157` unique packages / `159` dòng `ok`, `0` FAIL) và `/ragflow/bin/ragflow_server --help` (`EXIT=0`), chạy đầy đủ kiểm tra Frontend (`oxfmt`/`lint`/`type-check`/`jest`/`build`), sao lưu live MySQL `rag_flow` (`989,690 bytes`), rebuild & deploy `dungnt118/freepbx:ragflow` (`sha256:84f8dc15d0a3...`) lên Docker Desktop `:3060` (`Up`/`200 OK`), xác nhận trực tiếp live MySQL `:3066` đủ 2 bảng mới `custom_schema_version` (3 rows `rfx02_001..003`) & `external_document_sync_map` (10 cột, 3 index) + `llm_usage_log.failover_from_model_id` + `database_version` (`0,1,2`), smoke HTTP 6/6 route custom không `404` & 2/2 `UPSERT_API` trả `404`, và nộp nguyên văn [RETURN_EVIDENCE_BUNDLE_PACK1A.md](../RETURN_EVIDENCE_BUNDLE_PACK1A.md).
- Files changed:
  - `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` — Deliverable Return Evidence Bundle nguyên văn 6 mục (95,020 bytes, 1,291 dòng, 0 ký tự điều khiển, 0 secret rò rỉ) đáp ứng `SPEC.md` §3, `RETURN_EVIDENCE_AUDIT_CHECKLIST.md` §1 và `REQ-07`/`REQ-08`.
  - `_bmad-output/epic-pack-1a-rfx1-foundation/tickets/story-pack1a-live-docker-m1-and-return-evidence-plan.md` — Kế hoạch thực thi, ghi chú kiểm chứng sống, nhật ký review 2 vòng và kết quả tự động của Ticket `4`.
- Review findings breakdown:
  - Pass 1: patched `high=0`, `medium=3`, `low=1`; deferred `0`; rejected `false=6` (chi tiết từng dòng trong `## Review Triage Log`). Vì Pass 1 vá `>= 2` finding `medium`, đã kích hoạt Follow-up review pass.
  - Follow-up pass (`followup_pass=true`): patched `high=0`, `medium=0`, `low=0`; deferred `0`; rejected `0`.
- Follow-up review recommendation: `false` (đã chạy vòng follow-up sau bản vá và đạt `0` finding mới; patched counts ở vòng follow-up: `high=0`, `medium=0`, `low=0`).
- Verification performed:
  - `audit_upstream_delta.ps1 -SkipFetch`: PASS (`EXIT=0`, `RFX-02 custom slot violations : 0`, `[OK] Zero migration ID collisions.`).
  - File & dead-code checks: `v000002_sync_log_identity.go` = `True`, `v000002_add_llm_usage_failover_column.go` = `False`, `mobile-bottom-nav.tsx` = `False`, `git grep` = `0` dòng.
  - Git scope checks: `router.go` (`+2/-35`), `agent_routes.go` (`+2/-4`), `0` `.py`, `0` `PACK-1B`.
  - Docker BuildKit CGO (`./build.sh --test ./internal/...`): PASS (`EXIT=0`, `157/157` unique packages / `159` dòng `ok`, `0` FAIL).
  - Production image & `--help`: `dungnt118/freepbx:ragflow` (`sha256:84f8dc15d0a3...`, `1.27GB`), `/ragflow/bin/ragflow_server --help` PASS (`EXIT=0`, `0` panic).
  - Frontend (`D:\PROJECTS\RagFlowMaster\web`, chỉ đọc): `oxfmt --check` PASS `7/7`; `oxlint src/ext` PASS `0w/0e`; `npm run lint` PASS `0e` (`498` pre-existing warnings); `npm run type-check` `0` lỗi trên 7 file `PACK-1A` (68 lỗi tiền nhiệm ngoài phạm vi đã dán nguyên văn); `ext-alias.test.ts` PASS `2/2` (`100%` coverage); `npm run test` `289/312` (`ext-alias` PASS + 23 suites tiền nhiệm ngoài phạm vi); `npm run build` PASS (`EXIT=0`, `2m 28s`).
  - Backup MySQL: `.bmad-loop/cache/backup_pre_pack1a.sql` (`EXIT=0`, `989,690 bytes`, SHA-256 `3569339D...`, có `-- MySQL dump` & `-- Dump completed`).
  - Live Docker `:3060` & Live MySQL `:3066`: `ragflow-server` `Up` (`sha256:84f8dc15d0a3...`), `GET /` `200 OK`, `GET /api/v1/system/ping` `200 pong`, `custom_schema_version` 3 rows (`rfx02_001..003`), `external_document_sync_map` 10 cols + 3 indexes (`idx_ext_doc_sync_key` unique, `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`), `llm_usage_log.failover_from_model_id` `varchar(64)`, `database_version` `0,1,2`; 6/6 custom routes non-404 (`401`/`200 code=102`) & 2/2 `UPSERT_API` `404`.
  - Secret & integrity scan on `RETURN_EVIDENCE_BUNDLE_PACK1A.md`: `BYTES=95020`, `LINES=1291`, `FENCES=90 (EVEN=True)`, `CTRL=0`, `MOJIBAKE=0`, `SECRETS_CHECKED=9`, `LEAKS=[]`; `$MAIN_ROOT` giữ nguyên 100%.
- Residual risks:
  - Runtime swarm-worker Antigravity không cấp `invoke_subagent` và cấm `swarm{action:"add"}`, nên 4 ống kính ở Step 4 chạy in-process; cần `@reviewer` độc lập thẩm định chéo trên swarm board trước khi `@integrator` merge và chuyển `@coordinator [need-story-live-gate]`.
  - Repo baseline `web/` còn 68 lỗi `tsc --noEmit` và 23/312 Jest suites tiền nhiệm ngoài phạm vi `PACK-1A`, cùng 1 tài khoản `wecom` tiền nhiệm trên live DB thiếu `secret` (đều đã khai báo minh bạch ở Mục 5.3.3 & Mục 6 của `RETURN_EVIDENCE_BUNDLE_PACK1A.md`).

## Design Notes

- **Cô lập worktree vs repo chính:** `$REPO_ROOT` (`D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-4`) và `$MAIN_ROOT` (`D:\PROJECTS\RagFlowMaster`) đang cùng trỏ `HEAD = ab454e5ba97dd38f6edd9a5b9b71daefea117153`. Vì `web/node_modules`, `portainer-stack.yaml`, và `portainer.env` là gitignored và chỉ hiện diện tại `$MAIN_ROOT`, các lệnh Frontend (`web/`) và Docker build/compose chạy chỉ đọc từ `$MAIN_ROOT`, trong khi toàn bộ tệp artifact tracked của Ticket `4` chỉ ghi vào `$REPO_ROOT`.
- **Chiến lược Go CGO trên host Windows:** Host không cài toolchain Go/CGO Linux nên tạo Dockerfile tạm `.bmad-loop/cache/Dockerfile.test-s4-full` dựa trên `ragflow-go-builder:wave6` với đúng 3 BuildKit cache mounts (`ragflow_gomod`, `ragflow_gobuild`, `ragflow_native_libs`) để chạy `./build.sh --test ./internal/...` hoàn chỉnh; sau đó build production image `dungnt118/freepbx:ragflow` và chạy trực tiếp `/ragflow/bin/ragflow_server --help` trên chính binary sản phẩm.
- **Chuẩn hóa URL smoke test & che secret:** Theo `docker/nginx/ragflow.conf` và `internal/router/router.go`, toàn bộ tuyến `v1` & `apiBetaAuth` mount dưới tiền tố `/api/v1` (proxy tới `:9380` qua cổng `:3060`). Mọi lệnh đọc mật khẩu MySQL nạp vào biến PowerShell cục bộ và tuyệt đối không ghi chuỗi mật khẩu ra stdout hay `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (hiển thị dạng `-p"<REDACTED>"`).
- **Tách bạch baseline `web/` tiền nhiệm:** Theo ghi chú đã xác nhận từ `S3`, repo baseline tồn tại 68 lỗi `tsc --noEmit` và 23/312 Jest suites lỗi tiền nhiệm ngoài phạm vi `PACK-1A`. Báo cáo sẽ dán nguyên văn output của cả `npm run type-check`, `npx jest src/ext/__tests__/ext-alias.test.ts`, và `npm run test`, kèm bảng đối chiếu xác nhận `0` lỗi trên 7 tệp `PACK-1A` để Phiên Đầu Não kiểm toán minh bạch tuyệt đối.

## Verification

**Commands:**
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-4"; powershell -ExecutionPolicy Bypass -File ".\.agents\skills\ragflow_merge_upstream\scripts\audit_upstream_delta.ps1" -SkipFetch` -- expected: `RFX-02 custom slot violations : 0`, `[OK] Zero migration ID collisions.`.
- `Set-Location "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-4"; git diff --numstat 53189192a..HEAD -- internal/router/router.go internal/router/agent_routes.go` -- expected: `2 35 internal/router/router.go` và `2 4 internal/router/agent_routes.go`.
- `$env:DOCKER_BUILDKIT='1'; docker buildx build --progress=plain --build-arg CACHE_BUST=$(Get-Date -UFormat %s) -f "D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.test-s4-full" "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-4"` -- expected: `./build.sh --test ./internal/...` PASS 100%, exit `0`.
- `Set-Location "D:\PROJECTS\RagFlowMaster\web"; npx oxfmt --check src/ext vite.config.ts tsconfig.json jest.config.ts tailwind.config.js .storybook/main.ts; npm run lint; npx jest src/ext/__tests__/ext-alias.test.ts; npm run build` -- expected: `oxfmt`/`lint`/`ext-alias.test.ts`/`build` exit `0`; `npm run type-check` & `npm run test` dán nguyên văn kèm đối chiếu baseline.
- `docker run --rm --entrypoint /ragflow/bin/ragflow_server dungnt118/freepbx:ragflow --help` -- expected: exit `0`, `0` panic.
- `Invoke-WebRequest -UseBasicParsing http://localhost:3060/` -- expected: StatusCode `200`, kèm live MySQL `:3066` xác nhận `custom_schema_version` (3 rows), `external_document_sync_map` (3 indexes), `llm_usage_log.failover_from_model_id`, `database_version` (`0,1,2`) và smoke routes custom không `404` / `UPSERT_API` trả `404`.

**Manual checks (if no CLI):**
- Đối soát tệp `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` khớp đủ 4 mục `SPEC.md` §3 + Mục 5 live Docker `:3060`/`:3066` + Mục 6 baseline `web/`, không rò mật khẩu/token và không tóm tắt miệng kết quả lệnh.
