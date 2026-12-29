---
id: 4
type: story
title: "[PACK-1A · LIVE GATE M1] Backup MySQL, Deploy Docker Desktop :3060, Verify Schema Live :3066 & Nộp Return Evidence Bundle"
parent: epic-pack-1a-rfx1-foundation
covers: [REQ-07, REQ-08]
okrs: [OKR-1, OKR-2]
invariants: [INV-1, INV-2, INV-3, INV-4, INV-5]
context:
  - _bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - _bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md
  - portainer-stack.yaml
after: [1, 2, 3]
refined: true
hitl: false
risk: high
---

# [PACK-1A · LIVE GATE M1] Backup MySQL, Deploy Docker Desktop :3060, Verify Schema Live :3066 & Nộp Return Evidence Bundle

## Description

Thực thi cổng kiểm chứng sống Mốc M1 sau khi 3 Story `S1..S3` đã merge: sao lưu live MySQL `rag_flow`, chạy trọn bộ Go CGO unit tests (`./build.sh --test ./internal/...`) + `/ragflow/bin/ragflow_server --help` và full Frontend (`lint`, `type-check`, `test`, `build`), rebuild và deploy cụm Docker Desktop `:3060` (`portainer-stack.yaml` + `portainer.env`), xác nhận trực tiếp trên live MySQL `:3066` hai bảng mới `custom_schema_version` & `external_document_sync_map` cùng `database_version = 2`, và xuất nguyên văn tệp `RETURN_EVIDENCE_BUNDLE_PACK1A.md`.

## Requirements

- **REQ-07 (OKR-2) — docker-3060-live-schema-deploy:** WHEN PACK-1A builds and deploys to Docker `:3060` after MySQL backup, live MySQL `:3066` shall contain both new custom tables.
- **REQ-08 (OKR-2) — pack1a-return-evidence-bundle:** WHEN PACK-1A verification completes, the run shall emit `RETURN_EVIDENCE_BUNDLE_PACK1A.md` containing verbatim all four mandatory evidence sections plus Docker proof.

## Invariants & Boundaries

- Binding invariants: `INV-1` (`zero-custom-migration-slot`), `INV-2` (`rfx1-thin-seam-and-go-only`), `INV-3` (`gorm-explicit-binding`), `INV-4` (`preserve-ee-alias-and-nine-clusters`), `INV-5` (`mandatory-backup-and-docker-m1`).
- Must not change: Không được sửa đổi `portainer-stack.yaml`, `portainer.env`, hay xóa dữ liệu live trên MySQL `:3066`; không được tóm tắt miệng kết quả kiểm chứng trong `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (phải dán nguyên văn command output).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| REQ-07a | Chạy `docker exec ragflow-mysql mysqldump ... rag_flow > .bmad-loop/cache/backup_pre_pack1a.sql`; build image `dungnt118/freepbx:ragflow` (`NEED_MIRROR=0`, dùng BuildKit cache mounts `ragflow_gomod`, `ragflow_gobuild`, `ragflow_native_libs`); chạy `docker compose -f portainer-stack.yaml --env-file portainer.env up -d --force-recreate ragflow` | File backup MySQL không rỗng; `/ragflow/bin/ragflow_server --help` exit `0` (`0` panic); `ragflow-server` trạng thái `Up`; `GET http://localhost:3060/` trả `200`; `docker logs --tail 50 ragflow-server` sạch lỗi migration/startup | Live Docker Desktop `:3060` |
| REQ-07b | Truy vấn trực tiếp live MySQL `:3066` (`docker exec ragflow-mysql mysql ...`) kiểm tra `custom_schema_version`, `external_document_sync_map`, `llm_usage_log`, `database_version` | Bảng `custom_schema_version` có bản ghi áp dụng; bảng `external_document_sync_map` có đủ cột + `SHOW INDEX` thấy `idx_ext_doc_sync_key` (unique), `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`; cột `llm_usage_log.failover_from_model_id` giữ nguyên; `database_version` vẫn giữ đủ `0, 1, 2 ("Preserve sync task identity in logs")` | Live MySQL `:3066` SQL query |
| REQ-08 | Kiểm tra `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` | Có đủ nguyên văn: (1) `audit_upstream_delta.ps1 -SkipFetch` (`0` custom slot `v000*.go`), (2) `git status --short` & `git diff --numstat`, (3) `./build.sh --test ./internal/...` & `/ragflow/bin/ragflow_server --help`, (4) `cd web && npm run lint && npm run type-check && npm run test && npm run build`, và (5) bằng chứng backup MySQL + Docker `:3060` `200` + live MySQL `:3066` `SHOW CREATE TABLE` / `SHOW INDEX` + smoke route custom | Audit file `RETURN_EVIDENCE_BUNDLE_PACK1A.md` |

Verify: Docker `:3060` `Up/200`, live MySQL `:3066` xác nhận đủ 2 bảng mới + `database_version = 2`, và `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` chứa nguyên văn đủ 4 mục bắt buộc + bằng chứng live.

## References

- parent — `_bmad-output/epic-pack-1a-rfx1-foundation/epic-pack-1a-rfx1-foundation.md`, section Done when
- spec — `_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md`, section 3
- checklist — `_bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md`, section 1

## Notes

- Tạo mới `_bmad-output/epic-pack-1a-rfx1-foundation/RETURN_EVIDENCE_BUNDLE_PACK1A.md` (lưu file backup SQL vào `.bmad-loop/cache/` để không làm bẩn git tree).
- Điểm kiểm tra bổ sung cho ticket `risk: high`: gọi thử smoke HTTP tới 2–3 route custom đã chuyển vào `internal/router/custom_routes.go` trên `http://localhost:3060` (xác nhận không trả `404` và giữ đúng middleware xác thực `401`/JSON chuẩn).
- Baseline web/ có 68 lỗi tsc --noEmit tiền nhiệm (src/components/dynamic-form.tsx, src/pages/next-search/*, src/pages/skills/types.ts, src/pages/user-setting/*) và 23/312 Jest suites lỗi tiền nhiệm (vd: preprocessLaTeX whitespace, i18next mock); 7 file S3 đạt 0 lỗi oxfmt/oxlint/tsc và 100% coverage ext-alias.test.ts.
- S1 export sẵn extschema.TableCustomSchemaVersion, extschema.TableExternalDocumentSyncMap, extschema.CustomSchemaVersion, extschema.ExternalDocumentSyncMap và 3 bản ghi phiên bản (rfx02_001_llm_usage_failover, rfx02_002_v000002_sync_log_identity_repair, rfx02_003_external_document_sync_map) để kiểm chứng trên live MySQL :3066 và PACK-1B tái sử dụng. S2 xác nhận 21+4=25 tuyến custom trong internal/router/custom_routes.go (1 hook mỗi file router.go và agent_routes.go).
