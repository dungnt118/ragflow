---
id: 4
type: story
title: "[AI-QA · Control Brain] Thẩm Định Độc Lập Handback EvidenceAtlas & Nghiệm Thu 3 Stage Gates E2E Giai Đoạn 1"
parent: epic-phase1-atlas-dagflow-docgen-sync
covers: [P1-REQ-11, P1-REQ-12]
okrs: []
invariants: [INV-1, INV-2, INV-3, INV-4, INV-5, INV-6]
context:
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/epic-phase1-atlas-dagflow-docgen-sync.md
  - _bmad-output/test-artifacts/test-design/test-design-epic-phase1-atlas-dagflow-docgen-sync.md
  - _bmad-output/epic-phase1-atlas-dagflow-docgen-sync/handoff-evidence-atlas/HANDOFF_SPEC_EVIDENCE_ATLAS_PHASE1.md
after: [1, 2, 3]
blocks: []
refined: true
hitl: false
risk: high
plan_checkpoint: true
---

# [AI-QA · Control Brain] Thẩm Định Độc Lập Handback EvidenceAtlas & Nghiệm Thu 3 Stage Gates E2E Giai Đoạn 1

## Description

Phiên Đầu não đóng vai trò **Kiểm soát Chất lượng & Thẩm định Độc lập (`[🤖 AI-QA]`)** thực hiện 2 nhiệm vụ chốt chặn cuối Giai đoạn 1: (1) thẩm định trực tiếp mã nguồn & bằng chứng bàn giao từ Agent `EVIDENCE-ATLAS` ngay sau Story 2 theo 7 tiêu chí kiểm tra chéo (trước khi mở Story 3 `H1`); (2) chạy nghiệm thu E2E liên thông thực tế giữa EvidenceAtlas `:3071` và DagFlow `:3060` để chốt thông qua **3 Stage Gates (`G1-GATE-01..03`)** mở đường sang Giai đoạn 2 *(nếu trong lúc test thật phát hiện bug UI `REST_API` như rơi `poll_timestamp_field` khi `show_advanced` tắt hoặc lỗi `query_params`, mới mở hotfix đúng lỗi đó)*.

- **Chủ sở hữu duy nhất:** `[🤖 AI-QA]` *(Phiên Đầu não điều phối kiểm chứng độc lập)*.
- **Handoff:** After `[1, 2, 3]` | Blocks `[]`.

## Requirements (Atomic EARS)

- **P1-REQ-11 (Control Brain Independent Audit):** WHEN the EvidenceAtlas Agent submits its Return Evidence Bundle for Stories 1 & 2, THE Control Brain SHALL independently inspect the actual git diff, migration `116`, `verify:disciplines`, `AD-10` deletions count, and live `:3071` HTTP responses (`200/206/304/403` + `?status=DRAFT` preservation) BEFORE authorizing `[👤 HUMAN]` to run Story 3 (`H1`).
- **P1-REQ-12a (E2E Sync, Media & Prune Verification):** WHEN Story 3 (`H1`) completes initial sync into DataSet 1, THE QA verification SHALL prove on live data (`:3071 ↔ :3060`) that: (1) 100% `APPROVED` docs sync as `.md` with `0` `DRAFT` docs pulled into DS1; (2) re-syncing unchanged docs triggers `0` redundant chunk rebuilds; (3) multi-image docs render all images via RAGFlow MinIO Carousel (`img_id`); (4) video docs render clickable `[▶ ...]` hyperlinks streaming `206 Partial Content`; (5) archiving or soft-deleting 1 test doc causes `OpenPrune` to delete its chunks/MinIO images AND causes its old `/public-media/` URL to return `403/404`.
- **P1-REQ-12b (Pilot BQL Quality & Cost Gate):** WHEN executing the Pilot BQL verification suite (S6 v2 / Kho 1 sample) against the isolated Pilot BQL Bot, THE system SHALL achieve `PASS >= 85%`, `Avg_Tokens <= 15,000`, `Timeout 75s = 0%`, and `0%` cross-role leak with Resident channels.

## Invariants & Boundaries

- Binding invariants: `INV-1`, `INV-2`, `INV-3`, `INV-4`, `INV-5`, `INV-6`.
- Must not change: Cấm bỏ qua bằng chứng thực thi thật; cấm dùng dữ liệu giả mạo hoặc mớm tri thức ngoài luồng.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| G1-GATE-01 | Kiểm tra độc lập Return Evidence Bundle của Agent `EVIDENCE-ATLAS` ngay sau Story 2 | 7/7 hạng mục checklist tại `test-design` Mục 3 đạt PASS | Control Brain Code & API Audit |
| G1-GATE-02 | Chạy kịch bản E2E `TC-P1-07` (Sync 1 → Sync 2 → Edit → Archive/Delete → Prune + Kiểm tra Ảnh/Video + UI `REST_API`) | `0` Draft lọt DS1, `0` re-embed thừa, `100%` ảnh MinIO hiện đẹp, `100%` video Range 206, `OpenPrune` dọn sạch bài xóa & URL cũ trả `403/404` | Live E2E (`:3071` ↔ `:3060`) |
| G1-GATE-03 | Chạy kịch bản `TC-P1-08` trên Bot Pilot BQL | `PASS >= 85%`, `Avg <= 15K tok`, `Timeout = 0%`, `0%` dùng chung kênh Cư dân | Pilot Benchmark Report |

Verify: Xuất biên bản ký duyệt chốt Giai đoạn 1 (`G1-GATE-01..03 = PASS`) trước khi kích hoạt Lộ trình Giai đoạn 2.

## References

- epic — `_bmad-output/epic-phase1-atlas-dagflow-docgen-sync/epic-phase1-atlas-dagflow-docgen-sync.md` (`Done when`)
- test-design — `_bmad-output/test-artifacts/test-design/test-design-epic-phase1-atlas-dagflow-docgen-sync.md` (`TC-P1-07`, `TC-P1-08`, Mục 3)
