---
id: 7
type: story
title: "[PACK-1B · LIVE GATE M2] Backup MySQL, Full Build/Test, Deploy :3060 + :18000, GATE-01..09 & Return Evidence Bundle"
parent: epic-pack-1b-security-resilience-upsert
covers: [REQ-13, REQ-14]
okrs: [OKR-1, OKR-2, OKR-3]
invariants: [INV-1, INV-2, INV-3, INV-4, INV-5, INV-6]
context:
  - _bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - _bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md
  - portainer-stack.yaml
  - docker/docker-compose.local-ai-hub.yml
  - internal/e2e/closedloop/full_platform_e2e_test.go
after: [1, 2, 3, 4, 5, 6]
refined: true
hitl: false
risk: high
---

# [PACK-1B · LIVE GATE M2] Backup MySQL, Full Build/Test, Deploy :3060 + :18000, GATE-01..09 & Return Evidence Bundle

## Description

Thực thi cổng kiểm chứng sống Mốc M2 tuần tự sau khi 6 Story `S1..S6` đã merge lên nhánh chính:

1. Chạy kiểm toán ranh giới `RFX-1`: `audit_upstream_delta.ps1 -SkipFetch`, `git status --short` & `git diff --numstat` (chứng minh `0` custom `internal/migration/v000*.go`, spine hooks `<= 15` dòng, `0` dòng sửa `floating-chat-widget.tsx`).
2. Sao lưu live MySQL `rag_flow` ra `.bmad-loop/cache/backup_pre_pack1b.sql` (chạy trước khi recreate container).
3. Chạy trọn bộ build & kiểm thử:
   - Go CGO full unit suite (`./build.sh --test ./internal/...`) trong Docker BuildKit `ragflow-go-builder:wave6` (cache mounts `ragflow_gomod`, `ragflow_gobuild`, `ragflow_native_libs`, kèm `/usr/share/infinity/resource`).
   - `tools/local-ai-hub` `go test -v ./...`.
   - Rebuild production image `dungnt118/freepbx:ragflow` (`NEED_MIRROR=0`) + kiểm tra `/ragflow/bin/ragflow_server --help` exit `0` (`0` panic).
   - Rebuild & restart `ragflow-local-ai-hub:local` (`docker/docker-compose.local-ai-hub.yml`).
   - Frontend `web/`: diff-scoped `oxfmt --check`, `oxlint`, filtered `tsc --noEmit` (`0` lỗi trên mọi tệp `PACK-1B`), targeted Jest suites + `npm run build` (`exit 0`).
4. Deploy `dungnt118/freepbx:ragflow` lên Docker Desktop `:3060` (`portainer-stack.yaml` + `portainer.env`), xác nhận `Up` và `GET http://localhost:3060/` + `http://localhost:18000/health` trả `200`.
5. Chạy hồi quy `GATE-01..09` (`internal/e2e/closedloop/` trong `--network ragflow_net` với `-tags e2e`) và kiểm chứng đủ **6 kịch bản sống `SPEC.md §3.4`** (có thể bổ sung `TestPack1B_GATE10_*` không làm ảnh hưởng `GATE-01..09`).
6. Xuất nguyên văn `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` đủ 5 mục tại `SPEC.md §3` (kèm quét secret `LEAKS=0` trên diff).

## Requirements

- **REQ-13 (OKR-3) — live-docker-m2-verification:** WHEN PACK-1B deploys to Docker `:3060` and `local-ai-hub :18000`, live probes shall verify all six `SPEC.md` scenarios and zero regression across `GATE-01..09`.
- **REQ-14 (OKR-3) — pack1b-return-evidence-bundle:** WHEN PACK-1B verification completes, the run shall write `RETURN_EVIDENCE_BUNDLE_PACK1B.md` containing verbatim all five mandatory evidence sections from `SPEC.md`.

## Invariants & Boundaries

- Binding invariants: `INV-1`, `INV-2`, `INV-3`, `INV-4`, `INV-5`, `INV-6`.
- Must not change: Không sửa `portainer-stack.yaml`, `portainer.env`, `docker/docker-compose.local-ai-hub.yml` hay xóa dữ liệu live MySQL `:3066`; không tóm tắt miệng bằng chứng (bắt buộc dán nguyên văn output lệnh); tách riêng nhiễu log tiền nhiệm `wecom` (`338289ecc69a4ea7b52e92cfd5ac2058`) khi đánh giá `docker logs ragflow-server`.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| Live-1 | Client gửi giả `locked_meta_data_filter` / `locked_doc_ids` vào Agent đang khóa scope trên `:3060` | Bị chặn/bỏ qua, `0%` rò chéo tài liệu | Live probe `:3060` |
| Live-2 | Gọi Agent kết nối `local-ai-hub :18000` với trigger `timeout12s` & `503` | `0%` crash Eino, LLM trả lời mềm bằng Kho tri thức | Live probe `:3060` + `:18000` |
| Live-3 | Gọi Agent Dynamic Auth với `Bearer expired-token` (`401 TOKEN_EXPIRED`) | SSE phát `mcp_auth_expired` (`TOKEN_EXPIRED`), không lộ token | Live probe `:3060` + `:18000` |
| Live-4 | Bắn burst vượt ngưỡng Rate Limit trên tuyến completion công cộng | Trả `HTTP 429` kèm `Retry-After` dương | Live probe `:3060` |
| Live-5 | Gọi bot cấu hình `https://*.qltn.vn` với `Origin: https://toa-nha-25.qltn.vn` vs `https://evil.com` | `toa-nha-25.qltn.vn` PASS, `evil.com` trả `HTTP 403` | Live probe `:3060` |
| Live-6 | Gọi `PUT .../documents/external/:source_key` 2 lần liên tiếp cùng `source_key`, sau đó `DELETE` 2 lần | `201 created` -> `200 unchanged` (`0` re-embed), `DELETE` `200 deleted` -> `200 not_found_idempotent` | Live probe `:3060` |
| GATE-01..09 | Chạy `internal/e2e/closedloop/` với `-tags e2e` trên `--network ragflow_net` | `0` hồi quy trên 9 cụm tính năng custom | E2E runner Docker |
| Bundle | Đọc `RETURN_EVIDENCE_BUNDLE_PACK1B.md` | Có đủ nguyên văn 5 mục `SPEC.md §3` + `LEAKS=0` | Audit file |

Verify: Docker `:3060` & `:18000` `Up/200`, `GATE-01..09` + 6 live probes PASS 100%, và `RETURN_EVIDENCE_BUNDLE_PACK1B.md` đầy đủ nguyên văn 5 mục.

## References

- parent — `_bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md`, Requirements REQ-13..14 & Done when
- spec — `_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md`, Section 3
- checklist — `_bmad-output/program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md`, Section 1

## Notes

- Tạo mới `_bmad-output/epic-pack-1b-security-resilience-upsert/RETURN_EVIDENCE_BUNDLE_PACK1B.md` (lưu `backup_pre_pack1b.sql` trong `.bmad-loop/cache/`).
- Dọn sạch tài liệu/bot/dataset test tạm sau khi kiểm chứng live (hoặc đặt prefix `pack1b_smoke_`).
- Xác nhận container `ragflow-server` có `ALLOW_ANY_HOST=1` / `RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false` khi test `http://ragflow-local-ai-hub:8000/mcp` (nếu thiếu cấu hình local env trong phiên test, truyền ghi chú rõ trong Return Evidence Bundle mà không sửa cứng `portainer.env`).
- Story 7 (LIVE GATE M2) can kiem chung song PUT 201 -> PUT 200 unchanged (dao key meta_fields) -> PUT 200 updated -> DELETE 200 deleted -> DELETE 200 not_found_idempotent tren Docker :3060 voi MySQL that (GET_LOCK & ON DUPLICATE KEY UPDATE) + MinIO/Infinity; luu y base image ragflow-go-builder:wave6 cu hon PACK-1A nen Dockerfile test can COPY conf va internal/ext.
- Tu S5 (#24): SSE contract da verify event=mcp_auth_expired|mcp_auth_cleared data={error_code:<CODE>,tool:<tool>}; S7 test local http:// can ALLOW_ANY_HOST=true + RAGFLOW_MCP_DYNAMIC_AUTH_REQUIRE_HTTPS=false.
- Tu S4 (#36): Ticket 7 (Live Docker M2) can rebuild ragflow-local-ai-hub:local de kiem chung song /mcp/fault/<mode>, ?fault=&phase=, X-Mock-MCP-Fault, Bearer mock tokens va counters.mcp_faults tren /health.
