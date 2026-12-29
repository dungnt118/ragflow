---
epic: epic-pack-1a-rfx1-foundation
date: 2026-12-29
verdict: accepted-with-open-items
criteria: declared
headless: true
---

# Báo Cáo Retrospective — `epic-pack-1a-rfx1-foundation` (`PACK-1A` · Giai đoạn 1 · Mốc `M1`)

## Epic summary

- **Epic:** [epic-pack-1a-rfx1-foundation.md](epic-pack-1a-rfx1-foundation.md) — **PACK-1A (Giai đoạn 1 · Mốc M1): Dọn móng Downstream RFX-1, Seam Mở Rộng & Kiểm Chứng Sống Docker :3060**
- **Nhánh & phạm vi kiểm toán:** `feat/connect-to-atlas`, dải commit đóng băng `53189192a834a36ec48ef87ccd793b0c98c55b3b..63ee350768be206d6e2bad2b9142eab7fa483f78` (kèm đồng bộ artifact TEA Tầng 2 tại `ca8aa2a6363270f93276ca71ab0404816ff23e67`)
- **Chế độ thực thi:** `bmad-retrospective -H epic-pack-1a-rfx1-foundation` (headless; bỏ qua Phase 3 Team Discussion theo đặc tả)
- **Trạng thái hoàn tất ticket (`tickets.py status epic-pack-1a-rfx1-foundation`):**
  - Tổng số ticket: **`4/4` đã `done`** (`state: done`, `status: done`)
  - `pending_tickets`: **rỗng (`[]`)** — không có ticket chưa hoàn thành
  - Ticket đang dừng ở trạng thái `built` (chưa chốt `done`): **không có (`0`)**

### Bảng tiến độ ticket & dải commit theo kế hoạch (`git_evidence.py`)

Tất cả `baseline_revision` đều nằm trên lịch sử tổ tiên của `63ee35076` (`git merge-base --is-ancestor` thoát `0`). Do Wave 1 (`S1`, `S2`, `S3`) chạy song song từ cùng baseline `53189192a` trên 3 worktree cô lập (`autopilot/s3`, `autopilot/s2`, `autopilot/s1`) và hợp nhất thành 3 merge commit riêng trên first-parent spine, dải diff của từng ticket được phục hồi theo quy tắc `Shared baseline` kết hợp tổng hợp toàn Epic:

| Ticket | Story / Handle | Trạng thái | Baseline kế hoạch | Dải phục hồi (`git_evidence.py`) | Commit triển khai / Merge / Mark-done | Tệp & biến động non-merge (`added`/`deleted`/`net`) |
| --- | --- | --- | --- | --- | --- | --- |
| `1` (`S1`) | [Mở rộng `ext/schema` (`custom_schema_version` & `external_document_sync_map`)](tickets/story-pack1a-ext-schema-version-and-sync-map.md) · [Plan](tickets/story-pack1a-ext-schema-version-and-sync-map-plan.md) | `done` | `53189192a` | `93176de77..c140e087f` | `46f9aec82` / `c140e087f` / `ab454e5ba` | 4 tệp trong `merge_files`: `+897/-7` (`ensure.go` `+118/-7`, `models.go` `+66`, `ensure_test.go` `+556`, plan `+157`) |
| `2` (`S2`) | [Thin-seam `internal/router/custom_routes.go` (1 dòng hook)](tickets/story-pack1a-custom-routes-thin-seam.md) · [Plan](tickets/story-pack1a-custom-routes-thin-seam-plan.md) | `done` | `53189192a` | `3f82992d0..93176de77` | `83efcac9f` / `93176de77` / `6e04f8493` | 5 tệp trong `merge_files`: `+597/-39` (`router.go` `+2/-35`, `agent_routes.go` `+2/-4`, `custom_routes.go` `+105`, `custom_routes_test.go` `+353`, plan `+135`) |
| `3` (`S3`) | [Frontend alias `@/ext/*` thuần seam & xác nhận dead-code](tickets/story-pack1a-web-ext-alias-and-dead-code-check.md) · [Plan](tickets/story-pack1a-web-ext-alias-and-dead-code-check-plan.md) | `done` | `53189192a` | `53189192a..3f82992d0` | `e50a87e11` / `3f82992d0` / `81473adfe` | 8 tệp: `+158/-0` (5 config FE `+7`, `web/src/ext/index.ts` `+22`, `ext-alias.test.ts` `+30`, plan `+99`) |
| `4` (`S4`) + TEA Tầng 1 | [Live Gate M1 Docker `:3060` / MySQL `:3066` & Return Evidence Bundle](tickets/story-pack1a-live-docker-m1-and-return-evidence.md) · [Plan](tickets/story-pack1a-live-docker-m1-and-return-evidence-plan.md) | `done` | `ab454e5ba` | `ab454e5ba..63ee35076` | `f25ca55ea` / `943d6def4` / `30267a13a` (TEA) / `63ee35076` | 6 tệp: `+2,361/-1` (`RETURN_EVIDENCE_BUNDLE_PACK1A.md` `+1,291`, 3 test biên TEA `+746`, automation summary `+147`, plan `+175`) |
| **Toàn Epic** | `1,2,3,4` (`53189192a..63ee35076`) | **4/4 `done`** | `53189192a` | `53189192a..63ee35076` | `13` commits (`merge_count: 4`, `merges_measured: 4`) | **24 tệp**, `+4,013/-46` dòng gộp, `binary_revisions: 0`, `0` conflict-resolution churn riêng trong `merge_files` |

### Tóm tắt truy vết (`tickets.py trace epic-pack-1a-rfx1-foundation`)

- **Trạng thái tổng:** `clean: true`, `refined: true`
- **Requirements (`REQ-01..REQ-08`):** `8/8` được phủ (`uncovered_ids: []`, `dangling_covers: []`, `covers_drift: []`)
- **Invariants (`INV-1..INV-5`):** `5/5` được gán và ràng buộc đúng (`dangling_invariants: []`)
- **OKRs (`OKR-1`, `OKR-2`):** `2/2` có ánh xạ đầy đủ (`unmapped_okrs: []`):
  - `OKR-1` (`RFX-1 migration safety & extension seam isolation`): phủ bởi `REQ-01`, `REQ-03`, `REQ-05` trên các story `1, 2, 3` (và được kiểm chứng tổng hợp ở `4`).
  - `OKR-2` (`Live Docker :3060 & MySQL :3066 M1 verification`): phủ bởi `REQ-02`, `REQ-07`, `REQ-08` trên các story `1, 4`.
- **Plan links (`plan_coverage`):** `4/4` ticket có plan đầy đủ (`missing_ids: []`, `missing_context: []`).

### Kiểm kê bằng chứng (Evidence Inventory & Narrowed Scope)

- **Bằng chứng đã đọc đầy đủ:**
  - Tệp Epic [epic-pack-1a-rfx1-foundation.md](epic-pack-1a-rfx1-foundation.md), [tickets/tickets.toml](tickets/tickets.toml), đủ 4 tệp Story và 4 tệp Plan `*-plan.md`.
  - Các tài liệu đồng hành được dẫn chiếu: [SPEC.md](../program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md) (§1–§3), [CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md](../program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md) (§2.1–§2.2), [RETURN_EVIDENCE_AUDIT_CHECKLIST.md](../program-phase1-ecosystem-foundation/RETURN_EVIDENCE_AUDIT_CHECKLIST.md) (§1), [ragflow-custom-extension-architecture-and-sync-workflow.md](../../docs/architecture/ragflow-custom-extension-architecture-and-sync-workflow.md) (§1–§2), [AGENTS.md](../../AGENTS.md).
  - Các ADR hiện hữu: [adr-custom-extension-seam-architecture.md](../../docs/decisions/adr-custom-extension-seam-architecture.md), [adr-custom-schema-migration-isolation.md](../../docs/decisions/adr-custom-schema-migration-isolation.md).
  - Hồ sơ chạy & cổng chất lượng: [RETURN_EVIDENCE_BUNDLE_PACK1A.md](RETURN_EVIDENCE_BUNDLE_PACK1A.md) (1,291 dòng, 95,020 bytes), [automation-summary-epic-pack-1a-rfx1-foundation.md](../test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md) (`#26`, commit `30267a13a`), [traceability-matrix-epic-pack-1a-rfx1-foundation.md](../test-artifacts/trace/traceability-matrix-epic-pack-1a-rfx1-foundation.md), [e2e-trace-summary-epic-pack-1a-rfx1-foundation.json](../test-artifacts/trace/e2e-trace-summary-epic-pack-1a-rfx1-foundation.json), [gate-decision-epic-pack-1a-rfx1-foundation.json](../test-artifacts/trace/gate-decision-epic-pack-1a-rfx1-foundation.json), và [nfr-assessment-epic-pack-1a-rfx1-foundation.md](../test-artifacts/nfr/nfr-assessment-epic-pack-1a-rfx1-foundation.md) (`#31`, commit `ca8aa2a63`).
  - Toàn bộ diff hợp nhất `.bmad-loop/cache/epic-retro.diff` (`53189192a..63ee35076`) và mã nguồn trực tiếp của toàn bộ tệp Go/TS/config liên quan.
- **Bằng chứng thiếu / phạm vi thu hẹp (Narrowed Scope — ghi nhận minh bạch):**
  - **Previous retrospective:** Không có tệp retrospective tiền nhiệm (`epic-pack-1a-rfx1-foundation` là standalone epic `after: []`, quét `_bmad-output/**/*retrospective*.md` trả về `0` tệp).
  - **Session logs:** Có nhật ký bảng tin swarm đầy đủ (`#1..#31` — ghi rõ luồng bàn giao, review, merge, stall monitor `#20`, TEA healing rounds `#26`), nhưng **không có raw LLM transcript** từng phiên worker riêng lẻ; bài học quy trình chỉ dẫn xuất từ bảng tin swarm và các tệp `*-plan.md`.
  - **Subagent delegation (`bmad-review`):** Skill `.agents/skills/bmad-review/` không có `workflow.md` (dùng `SKILL.md` + `resolve_customization.py`) và phiên worker swarm bị cấm gọi `swarm{action:"add"}` cũng như không được cấp `invoke_subagent`. Toàn bộ 3 ống kính mã nguồn (`adversarial`, `edge-case-hunter`, `verification-gap`) đã được nạp nguyên văn từ `.agents/skills/bmad-review/references/lens-*.md` và thực thi tuần tự in-process ở độ sâu `inherit` trên toàn bộ diff `.bmad-loop/cache/epic-retro.diff`.

---

## Findings

Mọi phát hiện dưới đây đều được kiểm chứng trực tiếp trên tệp mã nguồn, commit hoặc log sống tại mốc `63ee35076` (và đồng bộ TEA tại `ca8aa2a63`). **0 phát hiện chặn (`blocking`) nằm trong phạm vi `PACK-1A`.**

### 1. Aggregate Views (Phân tích tổng thể toàn Epic)

#### 1.1 Architecture Delta (Biến động kiến trúc & đồ thị phụ thuộc)
- **Đánh giá chung — Sạch (0 chu trình phụ thuộc, 0 vi phạm phân tầng):**
  - [internal/ext/schema/models.go](../../internal/ext/schema/models.go) & [internal/ext/schema/ensure.go](../../internal/ext/schema/ensure.go) chỉ phụ thuộc thư viện chuẩn Go (`context`, `errors`, `fmt`, `slices`, `time`) và `gorm.io/gorm` + `gorm.io/gorm/clause` — hoàn toàn không kéo `internal/entity`, `internal/dao`, `internal/service`, hay `internal/migration`, giúp `PACK-1B` (`internal/ext/sync`) tái sử dụng sạch.
  - [internal/ext/schema/startup_boundary_test.go](../../internal/ext/schema/startup_boundary_test.go) dùng đúng `package schema_test` khi kiểm thử chéo `internal/migration` + `internal/entity` + `internal/ext/schema`, tránh import cycle.
  - [internal/router/custom_routes.go](../../internal/router/custom_routes.go) cắt giảm trực tiếp xâm lấn lõi trên [internal/router/router.go](../../internal/router/router.go) (`+2/-35`, ròng `-33` dòng) và [internal/router/agent_routes.go](../../internal/router/agent_routes.go) (`+2/-4`, ròng `-2` dòng); đối chiếu `git diff v1.1.0..63ee35076` xác nhận chỉ còn `CORSMiddleware()`, `MCPDynamicAuthMiddleware()` trên 8 tuyến lõi, và đúng 1 dòng hook trên mỗi tệp (`router.go:697`, `agent_routes.go:95`).
  - Frontend thêm đường seam `@/ext` đặt đúng thứ tự `@/ee → @/ext → @` trên đủ 5 toolchain ([vite.config.ts](../../web/vite.config.ts#L101-L104), [tsconfig.json](../../web/tsconfig.json#L24-L27), [jest.config.ts](../../web/jest.config.ts#L23-L26), [tailwind.config.js](../../web/tailwind.config.js#L11-L12), [.storybook/main.ts](../../web/.storybook/main.ts#L57-L59)); [web/src/ext/index.ts](../../web/src/ext/index.ts) có `0` import ngược vào lõi.
  - *Bối cảnh toàn nhánh:* `Invasive Ratio` toàn fork giảm `78.6% → 78.2%` ([RETURN_EVIDENCE_BUNDLE_PACK1A.md](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L127-L138), `#15`), phản ánh đúng phạm vi P0/P1 của `PACK-1A` (các hotspot P2 như `chat_channel.go`, `floating-chat-widget.tsx`, `vi.ts`, `chat_pipeline.go` nằm ngoài M1).

#### 1.2 God-Class / Size Growth
- **Đánh giá chung — Sạch (0 god-class tăng trưởng):**
  - Đo thực tế từ `git_evidence.py` (`merges_measured = merge_count = 4`, `binary_revisions = 0`) và số dòng tệp trước/sau `53189192a..63ee35076`:
    - Các tệp production đều nhỏ gọn, đơn nhiệm: `ensure.go` (`105 → 204` dòng có nội dung / `230` dòng tổng), `models.go` (`66` dòng), `custom_routes.go` (`105` dòng), `web/src/ext/index.ts` (`22` dòng).
    - Các tệp lõi upstream lớn giảm kích thước: `router.go` (`654 → 624` dòng có nội dung), `agent_routes.go` (`125 → 122`).
    - Các tệp tăng dung lượng nhiều nhất đều là bằng chứng hoặc kiểm thử phẳng theo hàm độc lập: `RETURN_EVIDENCE_BUNDLE_PACK1A.md` (`1,291` dòng bắt buộc dán nguyên văn theo `REQ-08`), `ensure_test.go` (`728` dòng tổng gồm 10 hàm test), `startup_boundary_test.go` (`363` dòng), `custom_routes_test.go` (`353` dòng), `custom_routes_boundary_test.go` (`274` dòng).

#### 1.3 Duplication Map
- **`AGG-01` — Trùng lặp helper SQLite & fixture bảng legacy giữa `ensure_test.go` và `startup_boundary_test.go`**
  - **Nguồn:** [internal/ext/schema/ensure_test.go](../../internal/ext/schema/ensure_test.go#L40-L88) (`46f9aec82`) và [internal/ext/schema/startup_boundary_test.go](../../internal/ext/schema/startup_boundary_test.go#L31-L43) & [L163-L185](../../internal/ext/schema/startup_boundary_test.go#L163-L185) (`30267a13a`).
  - **Chi tiết:** `openTestDB(t)` và `openBoundaryTestDB(t)` lặp y nguyên logic mở SQLite `?_pragma=foreign_keys(1)` + `t.Cleanup(pool.Close)`; bộ struct tối giản `miniConnector`/`miniKB`/`miniUser`/`dbVersionRow` lặp lại `legacyConnector`/`legacyKnowledgebase`/`legacyUser` (phát sinh tự nhiên vì `startup_boundary_test.go` đặt ở `package schema_test`).
  - **Disposition (instance):** `accept as-is` (tách `package schema_test` là cần thiết để gọi `internal/migration` không tạo cycle).
  - **Upstream prevention:** Nếu bổ sung nhiều test `schema_test` ở `PACK-1B`, cân nhắc tách helper `internal/ext/schema/testhelper` chỉ khi có từ 3 tệp test trở lên dùng chung.

- **`AGG-02` — Trùng lặp danh mục 25 tuyến custom giữa `custom_routes_test.go` và `custom_routes_boundary_test.go`**
  - **Nguồn:** [internal/router/custom_routes_test.go](../../internal/router/custom_routes_test.go#L84-L96), [L158-L179](../../internal/router/custom_routes_test.go#L158-L179), [L233-L239](../../internal/router/custom_routes_test.go#L233-L239) (`83efcac9f`) và [internal/router/custom_routes_boundary_test.go](../../internal/router/custom_routes_boundary_test.go#L47-L78) (`30267a13a`).
  - **Chi tiết:** Cả hai tệp cùng khai báo danh sách 25 tuyến custom (`2` beta + `19` v1 + `4` agent). Do `custom_routes_boundary_test.go` kiểm tra `seen[key]` theo kiểu chứa tập tối thiểu (`>= 25` tuyến) nên không bị vỡ khi `PACK-1B` thêm route mới, nhưng có sự lặp danh mục giữa 2 tệp trong cùng `package router`.
  - **Disposition (instance):** `accept as-is` (cả hai đều gọn và rõ mục đích khác nhau: kiểm middleware chi tiết vs kiểm duy nhất toàn bảng tuyến).
  - **Upstream prevention:** Ở `PACK-1B`, cân nhắc gom bảng mô tả route test dùng chung trong `package router` khi mở rộng thêm `UPSERT_API`.

- **`AGG-03` — Lặp nhẹ assertion `@/ext` và `apiPrivate` giữa `ext-alias.test.ts` và `ext-seam-boundary.test.ts`**
  - **Nguồn:** [web/src/ext/__tests__/ext-alias.test.ts](../../web/src/ext/__tests__/ext-alias.test.ts#L17-L29) (`e50a87e11`) và [web/src/ext/__tests__/ext-seam-boundary.test.ts](../../web/src/ext/__tests__/ext-seam-boundary.test.ts#L20-L35) (`30267a13a`).
  - **Disposition (instance):** `accept as-is` (`ext-seam-boundary.test.ts` kiểm thêm tầng 3 `@/conf.json`, `handleEnterpriseResponseError`, 4 config toolchain và vắng mặt `mobile-bottom-nav.tsx`).
  - **Upstream prevention:** Không cần thay đổi quy trình.

#### 1.4 Pattern Divergence
- **`AGG-04` — Chưa đồng nhất mẫu phòng thủ đa replica (`!m.HasColumn`) giữa hàm mới và 2 hàm tiền nhiệm trong `internal/ext/schema/ensure.go`**
  - **Nguồn:** [internal/ext/schema/ensure.go](../../internal/ext/schema/ensure.go#L128-L156) (`ensureTableAndIndexes`, `46f9aec82`) so với [ensure.go](../../internal/ext/schema/ensure.go#L180-L200) (`ensureLLMUsageFailoverColumn` và `repairUpstreamV000002SyncLogIdentity`).
  - **Chi tiết:** `ensureTableAndIndexes` có cơ chế re-check khi gặp lỗi đua khởi động đa replica (`if err := m.AddColumn(model, field.DBName); err != nil && !m.HasColumn(model, field.DBName)`) và truyền `field.DBName`, còn 2 hàm tiền nhiệm bên dưới gọi thẳng `m.AddColumn(model, ...)` không có re-check `!m.HasColumn(...)` và truyền tên field Go (`"FailoverFromModelID"`, `"ConnectorName"`).
  - **Disposition (instance):** `defer` (không chặn M1 vì `llm_usage_log.failover_from_model_id` và `sync_logs` đã tồn tại trên live DB `:3066`, đồng thời môi trường hiện tại chạy single-process; xử lý đồng bộ trong `PACK-1B`).
  - **Upstream prevention:** Khi vá cơ chế đồng thời cho một hàm trong tệp schema, kiểm tra toàn bộ các hàm DDL anh em trong cùng tệp thay vì chỉ vá hàm mới thêm.

#### 1.5 Spec-to-Implementation Reconciliation
- **`AGG-05` — Sai lệch số liệu tóm tắt tuyến custom giữa văn bản Story (`18 + 4 = 22`) và mã nguồn thực tế (`21 + 4 = 25`)**
  - **Nguồn:** [story-pack1a-custom-routes-thin-seam.md](tickets/story-pack1a-custom-routes-thin-seam.md#L22), [tickets/tickets.toml](tickets/tickets.toml#L34) so với bảng Verification [story-pack1a-custom-routes-thin-seam.md](tickets/story-pack1a-custom-routes-thin-seam.md#L36), [internal/router/custom_routes.go](../../internal/router/custom_routes.go#L30-L104) (`83efcac9f`), và `git diff v1.1.0..53189192a -- internal/router/router.go`.
  - **Chi tiết:** Đoạn mô tả ngắn ghi "18 tuyến API custom trong `router.go`", nhưng chính bảng Verification liệt kê đủ 10 nhóm wildcard (`models/failover*` = 3 tuyến, `system/token-usage/*` = 6 tuyến) tương ứng đúng **21 tuyến** trong `router.go` + **4 tuyến** trong `agent_routes.go` = **25 tuyến**. Mã nguồn thực thi đúng `INV-4` và đã ghi chú minh bạch ở `story-2-plan.md` & `story-4.md`.
  - **Disposition (instance):** `defer` (đề xuất Spec Reconciliation để `bmad-agent-po` hiệu đính chữ "18" → "21" nếu cần lưu trữ đồng nhất; không cần sửa code).
  - **Upstream prevention:** Khi PO viết story refactor route/endpoint, đếm tự động từ `git diff v1.1.0..HEAD` thay vì cộng nhẩm nhóm wildcard.

- **`AGG-06` — Sai lệch chỉ số dòng dẫn chiếu hook `cmd/ragflow_server.go` (`:349` trong đặc tả vs `:375` trong mã nguồn) & vị trí file hook so với `SPEC.md` ban đầu**
  - **Nguồn:** [epic-pack-1a-rfx1-foundation.md](epic-pack-1a-rfx1-foundation.md#L77), [L93](epic-pack-1a-rfx1-foundation.md#L93), [story-pack1a-ext-schema-version-and-sync-map.md](tickets/story-pack1a-ext-schema-version-and-sync-map.md#L22), [automation-summary-epic-pack-1a-rfx1-foundation.md](../test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md#L49) so với [cmd/ragflow_server.go](../../cmd/ragflow_server.go#L375) và [SPEC.md](../program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md#L24).
  - **Chi tiết:** Đặc tả và báo cáo TEA dẫn `cmd/ragflow_server.go:349` (chỉ số dòng trước các đợt cherry-pick Wave 6), trong khi điểm gọi thực tế là `cmd/ragflow_server.go:375` (khớp `story-1-plan.md:68` và `story-4-plan.md:75`). Ngoài ra, `SPEC.md` §2 ban đầu nêu đặt hook tại `internal/dao/database.go`, còn Epic đã khóa quyết định giữ tại `cmd/ragflow_server.go` (`epic.md:93`).
  - **Disposition (instance):** `defer` (đề xuất Spec Reconciliation; hành vi mã nguồn chính xác).
  - **Upstream prevention:** Dẫn chiếu theo tên hàm (`runServer` trong `cmd/ragflow_server.go`) thay vì số dòng cứng trong tài liệu Epic/Story.

- **`AGG-07` — Khoản nợ baseline tiền nhiệm của `web/` ngoài phạm vi `PACK-1A` so với chữ viết `Done when` mục 2 (`epic.md:68`)**
  - **Nguồn:** [epic-pack-1a-rfx1-foundation.md](epic-pack-1a-rfx1-foundation.md#L68), [RETURN_EVIDENCE_BUNDLE_PACK1A.md](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L738-L933) (Mục 4.3, 4.4, 6), [nfr-assessment-epic-pack-1a-rfx1-foundation.md](../test-artifacts/nfr/nfr-assessment-epic-pack-1a-rfx1-foundation.md#L280-L300) (`maintainability-web-ci-baseline-green-gate: CONCERNS`).
  - **Chi tiết:** Toàn bộ 7 tệp `web/` thuộc `PACK-1A` + 1 tệp TEA mới đạt **`0` lỗi `oxfmt`/`oxlint`/`tsc`**, **`5/5` Jest tests PASS** (`100%` coverage trên `web/src/ext/index.ts`), và **`npm run build` exit `0`**. Tuy nhiên baseline repo tiền nhiệm ngoài phạm vi `PACK-1A` đang có sẵn **68 lỗi `tsc --noEmit` trên 40 file** (`src/components/dynamic-form.tsx`, `src/pages/next-search/*`, `src/pages/skills/types.ts`, `src/pages/user-setting/*`, v.v., `EXIT=2`) và **23/312 Jest suites lỗi tiền nhiệm** (`50/2,106` tests, `EXIT=1`), cùng `498` cảnh báo `oxlint` tiền nhiệm. Khoản nợ này hoàn toàn không do `PACK-1A` gây ra nhưng làm toàn bộ cổng `npm run type-check`/`npm run test` mức toàn repo không xanh và cần được theo dõi tách biệt.
  - **Disposition (instance):** `defer` (Open Item ngoài phạm vi `PACK-1A`, đề xuất mở ticket dọn nợ `web/` hoặc bật CI diff-ratchet trước `M2`).
  - **Upstream prevention:** Trong đặc tả `Done when` của các Epic tiếp theo (`PACK-1B`), kiểm tra baseline `tsc`/`jest` ngay bước lập kế hoạch để phân định rõ cổng scoped vs cổng full-repo ratchet.

- **`AGG-08` — Đối chiếu mở rộng schema `external_document_sync_map` với `CONTRACT-02` §2.1**
  - **Nguồn:** [internal/ext/schema/models.go](../../internal/ext/schema/models.go#L53-L65) (`46f9aec82`) vs [CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md](../program-phase1-ecosystem-foundation/contracts/CONTRACT-02-atlas-ragflow-feed1-and-upsert-api.md#L61-L67).
  - **Chi tiết:** Ngoài 6 cột tối thiểu nêu ở rule 5 (`dataset_id`, `source_namespace`, `source_key`, `connector_id`, `document_id`, `content_sha256`), triển khai S1 bổ sung đầy đủ `id`, `meta_fields_sha256` (phục vụ trực tiếp rule 2 kiểm tra đổi `meta_fields`), `create_time`, `update_time` cùng 2 index tra cứu `idx_ext_doc_sync_doc`, `idx_ext_doc_sync_conn`. Khớp 100% `story-1.md:36` và `CONTRACT-02`.
  - **Disposition (instance):** `accept as-is` (tăng tính đầy đủ cho `PACK-1B`).
  - **Upstream prevention:** Không cần thay đổi.

---

### 2. Diff-Scope `bmad-review` (3 Ống Kính Mã Nguồn trên `.bmad-loop/cache/epic-retro.diff`, độ sâu `inherit`, in-process)

*(Ghi chú thu hẹp phạm vi: do runtime worker không cấp subagent, 3 ống kính `verification-gap`, `edge-case-hunter`, và `adversarial` được thực thi tuần tự in-process trên toàn bộ diff `53189192a..63ee35076`, ưu tiên soi ranh giới liên ticket.)*

#### 2.1 Verification-Gap Lens (`references/lens-verification-gap.md`)

- **`VG-01` (`broken-verification-gap` / `regression-gap`) — `web/vite.config.ts` không được kiểm tra thứ tự alias trong Jest và chưa có consumer runtime trong `web/src/`**
  - **Location:** [web/vite.config.ts](../../web/vite.config.ts#L101-L104) và [web/src/ext/__tests__/ext-seam-boundary.test.ts](../../web/src/ext/__tests__/ext-seam-boundary.test.ts#L37-L99) (`e50a87e11`, `30267a13a`).
  - **Consumer:** Trình đóng gói Vite production & dev server (`web/vite.config.ts:101-104`) khi `PACK-1B` bắt đầu import `@/ext/*` từ mã ứng dụng.
  - **Evidence:** `git grep -n '@/ext' -- web/` xác nhận `100%` lệnh `import ... from '@/ext'` hiện chỉ nằm trong 2 tệp test (`ext-alias.test.ts:18-19`, `ext-seam-boundary.test.ts:23`), chưa có consumer nào trong `web/src/` (ngoài `__tests__`) nên `npm run build` chưa thực sự đi qua đường phân giải alias `'@/ext'`; đồng thời `ext-seam-boundary.test.ts:37-99` chỉ kiểm tra 4/5 cấu hình (Jest, TypeScript, Tailwind, Storybook) mà bỏ sót `vite.config.ts`.
  - **Guard snippet:** Bổ sung kiểm tra `web/vite.config.ts` trong `web/src/ext/__tests__/ext-seam-boundary.test.ts` (xác nhận thứ tự `'@/ee' < '@/ext' < '@'` và đích `./src/ext`) trước hoặc ngay đầu `PACK-1B`.
  - **Potential consequence:** Nếu một đợt merge upstream làm đảo thứ tự `'@/ext'` xuống sau `'@'` trong `vite.config.ts`, cả Jest lẫn `vite build` hiện tại vẫn xanh cho đến khi `PACK-1B` thêm consumer runtime đầu tiên. *(Trùng tín hiệu với Quick Win #1 của `nfr-assessment` và recommendation #2 của `e2e-trace-summary`.)*
  - **Disposition (instance):** `defer` (theo dõi thực hiện đầu `PACK-1B`; không chặn M1 vì `vite.config.ts:101-104` đã được xác minh trực tiếp đúng thứ tự và `vite build` PASS).
  - **Upstream prevention:** Với yêu cầu cấu hình đa toolchain (`N` file config), bài test biên phải duyệt đủ `N/N` file trong cùng một bảng kiểm chứng.

- **`VG-02` (`regression-gap`) — Chưa có unit test đồng thời (concurrent) hoặc ép lỗi DDL để thực thi nhánh re-check trong `ensureTableAndIndexes`**
  - **Location:** [internal/ext/schema/ensure.go](../../internal/ext/schema/ensure.go#L128-L156) và [internal/ext/schema/ensure_test.go](../../internal/ext/schema/ensure_test.go#L191-L525) (`46f9aec82`).
  - **Consumer:** [cmd/ragflow_server.go](../../cmd/ragflow_server.go#L375) khi nhiều tiến trình/replica cùng khởi động trên MySQL/PostgreSQL.
  - **Evidence:** Toàn bộ 10 hàm test trong `ensure_test.go` và 3 hàm test trong `startup_boundary_test.go` đều gọi `EnsureCustomSchema` tuần tự trong 1 goroutine; nhánh `!m.HasTable(model)` / `!m.HasColumn(...)` / `!m.HasIndex(...)` sau lỗi DDL chỉ mới có `TestEnsureCustomSchemaPropagatesCancelledContextError` kiểm tra trường hợp context bị hủy.
  - **Guard snippet:** Thêm test chạy đồng thời nhiều goroutine `EnsureCustomSchema` (và/hoặc kiểm chứng DB chỉ đọc trả lỗi thực) trong `internal/ext/schema/ensure_test.go`.
  - **Potential consequence:** Refactor sai điều kiện `&& !m.HasTable(...)` có thể âm thầm nuốt lỗi DDL thật hoặc gây lỗi đua khởi động mà bộ test tuần tự không phát hiện.
  - **Disposition (instance):** `defer` (bổ sung ở `PACK-1B`).
  - **Upstream prevention:** Mọi bản vá xử lý concurrency/race trong review pass nên đi kèm test thực thi nhánh race tương ứng.

- **`VG-03` (`regression-gap`) — Chưa có test mức `cmd/` khóa vị trí gọi `EnsureCustomSchema` trong luồng `ragflow_server --migrate`**
  - **Location:** [cmd/ragflow_server.go](../../cmd/ragflow_server.go#L360-L380) và [internal/ext/schema/startup_boundary_test.go](../../internal/ext/schema/startup_boundary_test.go#L54-L153).
  - **Consumer:** `runServer` tại `cmd/ragflow_server.go:375-379` khi vận hành chế độ `--migrate` (trước khi trả sớm `if serverType == common.ServerTypeMigrate { return nil }`).
  - **Evidence:** `git grep -n "EnsureCustomSchema"` cho thấy chỉ có 1 điểm gọi production tại `cmd/ragflow_server.go:375`, không có test trong `cmd/` kiểm chứng `--migrate` thực sự gọi `EnsureCustomSchema`.
  - **Guard snippet:** Bổ sung test tích hợp nhẹ cho đường dẫn `--migrate` (hoặc tách helper khởi tạo DB/migration trong `cmd/`) ở đợt `PACK-1B`.
  - **Potential consequence:** Khi merge upstream sửa khối `needsMigration` ở `cmd/ragflow_server.go`, việc đặt nhầm `if serverType == common.ServerTypeMigrate { return nil }` lên trên dòng 375 sẽ bỏ qua `EnsureCustomSchema` ở chế độ `--migrate` mà test package `schema_test` không bắt được.
  - **Disposition (instance):** `accept as-is` cho M1 (`defer` sang `PACK-1B` khi đụng tới luồng khởi động/migration).
  - **Upstream prevention:** Khóa ranh giới entrypoint bằng smoke test `--migrate` khi nâng cấp upstream.

#### 2.2 Edge-Case Hunter Lens (`references/lens-edge-case-hunter.md` — Path Tracing + Deletion Check + Claims Check)

- **`EC-01` (`edge-case`) — Thiếu re-check `!m.HasColumn(...)` trên `ensureLLMUsageFailoverColumn` và `repairUpstreamV000002SyncLogIdentity`**
  - **Location:** [internal/ext/schema/ensure.go](../../internal/ext/schema/ensure.go#L180-L200)
  - **Trigger condition:** Hai replica cùng khởi động trên DB cũ trước khi cột `failover_from_model_id` hoặc 5 cột `sync_logs` tồn tại.
  - **Guard snippet:** `if err := m.AddColumn(model, col); err != nil && !m.HasColumn(model, col) { return err }`
  - **Potential consequence:** Replica thứ 2 gặp lỗi duplicate column khi `AddColumn` chạy đua. *(Trùng tín hiệu `AGG-04`.)*
  - **Disposition:** `defer` (khép cùng `PACK-1B`).

- **`EC-02` (`edge-case`) — `ensureTableAndIndexes` chỉ kiểm tra `m.HasIndex(model, name)` theo tên index**
  - **Location:** [internal/ext/schema/ensure.go](../../internal/ext/schema/ensure.go#L142-L156)
  - **Trigger condition:** Bảng `external_document_sync_map` đã tồn tại từ trước nhưng index `idx_ext_doc_sync_key` được tạo thủ công sai kiểu (non-unique hoặc thiếu cột).
  - **Guard snippet:** Ghi rõ hợp đồng schema hội tụ tăng tiến (không tự `DROP INDEX` live DB), hoặc bổ sung bước verify metadata cột/uniqueness nếu cần phát hiện schema drift ở `PACK-1B`.
  - **Potential consequence:** Khóa trùng `(dataset_id, source_namespace, source_key)` có thể bị chèn nếu môi trường có bảng tạo tay lệch chuẩn.
  - **Disposition:** `defer` (môi trường live `:3066` đã xác minh `Non_unique = 0` trên đúng 3 cột tại `RETURN_EVIDENCE_BUNDLE_PACK1A.md:1232-1235`).

- **`EC-03` (`edge-case`) — `EnsureCustomSchema` luôn chạy DDL kể cả trên các mode tách vai trò không có `requireMigration`**
  - **Location:** [cmd/ragflow_server.go](../../cmd/ragflow_server.go#L365-L378) và [internal/ext/schema/ensure.go](../../internal/ext/schema/ensure.go#L75-L115)
  - **Trigger condition:** Khởi chạy `ragflow_server --mode api|ingestion|syncer` với tài khoản DB bị hạn chế quyền `CREATE/ALTER`.
  - **Guard snippet:** Tài liệu hóa yêu cầu quyền DB hoặc chỉ ghi nhận/kiểm tra khi `!requireMigration` nếu triển khai phân tách quyền DB về sau.
  - **Potential consequence:** Tiến trình tách vai trò có thể không khởi động được nếu bảng/cột custom chưa được `--migrate` tạo trước bằng tài khoản có quyền DDL.
  - **Disposition:** `accept as-is` (hạ tầng hiện tại chạy single-process `ragflow_standalone` trên Docker `:3060` và Portainer Stack #110).

- **`EC-04` (`edge-case`) — `recordCustomSchemaVersion` dùng `DoNothing` theo `id`, không cập nhật lại `summary` nếu tái sử dụng cùng ID phiên bản**
  - **Location:** [internal/ext/schema/ensure.go](../../internal/ext/schema/ensure.go#L165-L178)
  - **Trigger condition:** Nhà phát triển sửa đổi cột bảng trong `PACK-1B` nhưng tái dùng lại hằng `rfx02_003_external_document_sync_map` thay vì tạo `rfx02_004_*`.
  - **Guard snippet:** Luôn cấp mã `rfx02_004_*` mới cho mọi thay đổi schema tiếp theo; giữ bất biến `applied_at` của step cũ.
  - **Potential consequence:** Bảng `custom_schema_version` không phản ánh bản ghi kiểm toán cho bước thay đổi mới.
  - **Disposition:** `accept as-is` (đúng thiết kế bất biến; đã có quy ước `rfx02_001..003`).

- **`EC-05` (`edge-case`) — `registerCustomRoutes` không nil-guard các handler con trên `*Router`**
  - **Location:** [internal/router/custom_routes.go](../../internal/router/custom_routes.go#L34-L88)
  - **Trigger condition:** Caller tạo `&Router{}` thiếu handler con (`botHandler`, `datasetsHandler`, ...) và request vượt qua `AuthMiddleware`/`BetaAuthMiddleware`.
  - **Guard snippet:** Giữ mẫu khởi tạo đầy đủ qua `NewRouter(...)` giống `internal/router/router.go`; chỉ bổ sung lưu ý trong test harness.
  - **Potential consequence:** Panic nil receiver tại thời điểm xử lý request nếu router không được dựng bằng `NewRouter(...)` (hành vi đồng nhất với `router.go` lõi).
  - **Disposition:** `accept as-is`.

- **`EC-06` (`claim`, confidence: `high`) & `EC-07` (`claim`, confidence: `high`) — Lệch số liệu tài liệu (`18` vs `21` tuyến custom; `cmd/ragflow_server.go:349` vs `:375`)**
  - Đã ghi nhận đầy đủ tại `AGG-05` và `AGG-06` (`disposition: defer` — Spec Reconciliation cho `bmad-agent-po`).

- **Deletion check (Step 3):** Đã kiểm tra trọn bộ 46 dòng bị xóa trong `53189192a..63ee35076` (`-35` ở `router.go`, `-4` ở `agent_routes.go`, `-7` ở `ensure.go`, `-4` dòng `status: built` trong 4 plan). **0 deletion regression, 0 orphaned reference.**

#### 2.3 Adversarial Lens (`references/lens-adversarial.md` — kiểm toán toàn diện 10+ điểm cải tiến có dẫn chứng)

1. **[web/vite.config.ts:101-104](../../web/vite.config.ts#L101-L104) & [ext-seam-boundary.test.ts:37-99](../../web/src/ext/__tests__/ext-seam-boundary.test.ts#L37-L99):** Thiếu kiểm chứng lập trình cho `vite.config.ts` trong Jest và chưa có consumer runtime trong `web/src/` *(overlap `VG-01`, disposition: `defer`)*.
2. **[internal/ext/schema/ensure.go:180-200](../../internal/ext/schema/ensure.go#L180-L200):** Hai hàm DDL tiền nhiệm chưa đồng nhất mẫu re-check `!m.HasColumn(...)` với `ensureTableAndIndexes` *(overlap `AGG-04`/`EC-01`, disposition: `defer`)*.
3. **[internal/ext/schema/ensure.go:142-156](../../internal/ext/schema/ensure.go#L142-L156):** `m.HasIndex(model, name)` kiểm theo tên index, chưa đối chiếu định nghĩa uniqueness/cột *(overlap `EC-02`, disposition: `defer`)*.
4. **[internal/ext/schema/ensure_test.go:191-525](../../internal/ext/schema/ensure_test.go#L191-L525):** Thiếu test đồng thời nhiều goroutine xác minh nhánh phục hồi đua DDL trong `ensureTableAndIndexes` *(overlap `VG-02`, disposition: `defer`)*.
5. **[internal/ext/schema/ensure.go:196-214](../../internal/ext/schema/ensure.go#L196-L214):** `repairUpstreamV000002SyncLogIdentity` chỉ chạy câu `UPDATE sync_logs` backfill khi `addedOrMissing == true`; nếu một DB fork cũ từng thêm đủ 5 cột nhưng gián đoạn trước khi backfill xong, lần khởi động sau sẽ không tự backfill lại các hàng `NULL` *(kế thừa mã tiền nhiệm, disposition: `accept as-is`)*.
6. **[cmd/ragflow_server.go:360-379](../../cmd/ragflow_server.go#L360-L379):** Chưa có test mức `cmd/` bảo vệ việc `--migrate` chạy `EnsureCustomSchema` trước lệnh `return nil` ở dòng 378 *(overlap `VG-03`/`EC-03`, disposition: `defer`)*.
7. **[internal/router/router.go:697](../../internal/router/router.go#L697) & [custom_routes.go:29-39](../../internal/router/custom_routes.go#L29-L39):** Lời gọi `r.registerCustomRoutes(apiBetaAuth, v1)` đặt lồng trong khối `{ ... }` của nhóm `v1` (có `AuthMiddleware`) nhưng nhận cả `apiBetaAuth` từ scope ngoài — đúng về ngữ nghĩa Go nhưng dễ gây hiểu nhầm cho người đọc rằng `apiBetaAuth` chịu `AuthMiddleware`; nên giữ 1 dòng comment ngắn giải thích khi đụng tới ở `PACK-1B` *(disposition: `accept as-is`, đã được `TestCustomBetaAuthRoutesRegistered` khóa chặt)*.
8. **[internal/ext/schema/ensure_test.go:40-88](../../internal/ext/schema/ensure_test.go#L40-L88) & [startup_boundary_test.go:31-43,163-185](../../internal/ext/schema/startup_boundary_test.go#L31-L43):** Trùng lặp helper SQLite và fixture bảng legacy giữa hai tệp test *(overlap `AGG-01`, disposition: `accept as-is`)*.
9. **[RETURN_EVIDENCE_BUNDLE_PACK1A.md:738-933](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L738-L933) (Mục 4.3, 4.4, 6):** Nợ baseline tiền nhiệm `web/` (68 lỗi `tsc --noEmit` trên 40 file + 23/312 Jest suites lỗi) làm đỏ cổng CI toàn kho Frontend, có nguy cơ che lấp hồi quy mới ở `PACK-1B` nếu chưa có ticket dọn nợ hoặc diff-ratchet *(overlap `AGG-07`, disposition: `defer` — tracked external open item)*.
10. **[RETURN_EVIDENCE_BUNDLE_PACK1A.md:1145-1164](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L1145-L1164):** Tài khoản `wecom` tiền nhiệm (`338289ecc69a4ea7b52e92cfd5ac2058`) thiếu trường `secret` trong DB live local phát 2 dòng `error` định kỳ vào `docker logs ragflow-server`, gây nhiễu khi giám sát vận hành *(ngoài phạm vi `PACK-1A`, disposition: `defer` — local DB hygiene)*.
11. **[RETURN_EVIDENCE_BUNDLE_PACK1A.md:191-213](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L191-L213) vs `git diff --stat 53189192a..63ee35076`:** Do `RETURN_EVIDENCE_BUNDLE_PACK1A.md` được xuất ở Ticket 4 (trước TEA Tầng 1 `30267a13a`), bảng `git diff --numstat` bên trong phản ánh đúng 18 tệp của `S1..S3` tại mốc `ab454e5ba`, còn toàn Epic đến `63ee35076` có 24 tệp (thêm 2 tệp S4 + 4 tệp TEA Tầng 1, `0` tệp production thay đổi sau `ab454e5ba` — đã được `traceability-matrix` xác nhận rõ ràng) *(disposition: `accept as-is`)*.

---

## Behavior verification

Hệ thống đã được kiểm chứng thực thi đầu-cuối (end-to-end) ở cả tầng tự động lẫn môi trường Docker Desktop sống `:3060` + MySQL `:3066`, với **4 lớp xác minh độc lập**:

1. **Thực thi Go CGO & Frontend tự động (Ticket 4 `#22` + TEA Tầng 1 `#26`):**
   - Full Go CGO unit suite (`./build.sh --test ./internal/...` qua Docker BuildKit `ragflow-go-builder:wave6`): **PASS `157/157` unique packages** (`159` dòng `ok` gồm 2 lượt native re-run, `0` FAIL) ([RETURN_EVIDENCE_BUNDLE_PACK1A.md](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L335-L660)).
   - Binary production `/ragflow/bin/ragflow_server --help` trên image `sha256:84f8dc15d0a3...`: **PASS** (`EXIT=0`, `0` panic) ([RETURN_EVIDENCE_BUNDLE_PACK1A.md](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L662-L698)).
   - Bộ test biên xuyên-story TEA Tầng 1 (`30267a13a`, 10 test hành vi mới trên 3 tệp): **PASS 100%** (`ok ragflow/internal/ext/schema 1.441s`, `ok ragflow/internal/migration 3.066s`, `ok ragflow/internal/router 0.052s`, `5/5` Jest tests trong `web/src/ext/__tests__/`, `0` skipped) ([automation-summary-epic-pack-1a-rfx1-foundation.md](../test-artifacts/automate/automation-summary-epic-pack-1a-rfx1-foundation.md#L73-L114)).
   - Frontend: `oxfmt --check` PASS (`7/7`), `oxlint src/ext` PASS (`0` errors, `0` warnings), `npm run lint` PASS (`0` errors), `0` lỗi `tsc` trên toàn bộ tệp `PACK-1A`, `npm run build` (`vite build`) PASS (`EXIT=0`, `13,685` modules) ([RETURN_EVIDENCE_BUNDLE_PACK1A.md](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L701-L988)).
2. **Xác nhận độc lập Docker `:3060` & Live MySQL `:3066` (Ticket 4 `#22`, Reviewer `#23`, TEA Tầng 1 `#26`):**
   - Backup MySQL `.bmad-loop/cache/backup_pre_pack1a.sql` tạo trước deploy (`989,690` bytes, SHA-256 `3569339D...`, `-- Dump completed on 2026-12-29 23:06:48`).
   - Live MySQL `:3066` xác nhận: `custom_schema_version` có đủ 3 dòng (`rfx02_001_llm_usage_failover`, `rfx02_002_v000002_sync_log_identity_repair`, `rfx02_003_external_document_sync_map`); `external_document_sync_map` có đủ 10 cột + `UNIQUE KEY idx_ext_doc_sync_key(dataset_id, source_namespace, source_key)` (`Non_unique=0`) + `idx_ext_doc_sync_doc` + `idx_ext_doc_sync_conn`; `llm_usage_log.failover_from_model_id` (`varchar(64) NOT NULL`) giữ nguyên; `database_version` giữ đủ `0, 1, 2 ("Preserve sync task identity in logs")` ([RETURN_EVIDENCE_BUNDLE_PACK1A.md](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L1174-L1261)).
   - Quét secret đối chiếu 9 khóa nhạy cảm trong `portainer.env` trên toàn bộ 24 tệp thuộc Epic: **`LEAKS=0`**.
3. **Quan sát trực tiếp của `retro-auditor-pack1a` trên cụm sống `:3060` (`2026-12-29`, read-only):**
   - `docker inspect ragflow-server` → `/ragflow-server | Image=sha256:84f8dc15d0a3cda717af13f3523afa63285e1a88bb1df2fc9a3aa22c24746bf2 | State=running`.
   - `GET http://localhost:3060/` → `HTTP 200`; `GET http://localhost:3060/api/v1/system/ping` → `HTTP 200`.
   - 5 tuyến custom JWT (`GET /api/v1/system/token-usage/dashboard`, `GET /api/v1/models/failover`, `GET /api/v1/cache/t0/stats`, `GET /api/v1/feedback/sessions`, `POST /api/v1/agents/generate-by-ai`) → đều trả **`HTTP 401`** (đúng `AuthMiddleware` qua `custom_routes.go`, không `404`).
   - 1 tuyến custom BetaAuth (`PUT /api/v1/chatbots/retro-check/sessions/s1/messages/m1/feedback`) → **`HTTP 200`** kèm `{"code":102,"message":"Authorization is not valid!"}` (đúng `BetaAuthMiddleware`).
   - Probe phạm vi `PACK-1B` (`PUT /api/v1/datasets/retro-ds/documents/external/retro-key`) → **`HTTP 404`** (xác nhận 0 rò `UPSERT_API`).

---

## Previous-retro follow-through

Không có mục nào cần theo dõi từ retrospective trước: `epic-pack-1a-rfx1-foundation` là standalone epic đầu tiên (`after: []`) và không tồn tại tệp `*-retrospective.md` nào trước đó trong `_bmad-output/` (đã quét đệ quy toàn bộ `_bmad-output/` với `0` kết quả khớp).

---

## Action items

*(Toàn bộ mục dưới đây được **đề xuất**, không tự động chỉnh sửa mã nguồn hay ticket theo nguyên tắc Phase 4.)*

| ID | Phân loại | Nội dung hành động cụ thể | Nguồn chứng cứ | Chủ sở hữu đề xuất | Mốc xử lý |
| --- | --- | --- | --- | --- | --- |
| `AI-RETRO-01` | Open Item ngoài phạm vi `PACK-1A` (Tracked Debt · Proposed Remediation) | Mở ticket dọn nợ kỹ thuật độc lập cho `web/` (68 lỗi `tsc --noEmit` tiền nhiệm trên 40 file & 23/312 Jest suites lỗi tiền nhiệm) hoặc thiết lập CI diff-ratchet chặn lỗi mới trước khi khóa cổng `M2`. | `AGG-07`, [RETURN_EVIDENCE_BUNDLE_PACK1A.md](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L738-L933), [nfr-assessment](../test-artifacts/nfr/nfr-assessment-epic-pack-1a-rfx1-foundation.md#L280-L300) | Frontend Lead | Trước Mốc `M2` (`PACK-1B`) |
| `AI-RETRO-02` | Proposed Remediation (Non-blocking) | Bổ sung kiểm chứng thứ tự alias `@/ee → @/ext → @` của `web/vite.config.ts` vào `web/src/ext/__tests__/ext-seam-boundary.test.ts` để khóa lập trình đủ 5/5 cấu hình Frontend trong Jest. | `VG-01`, [web/vite.config.ts](../../web/vite.config.ts#L101-L104), [ext-seam-boundary.test.ts](../../web/src/ext/__tests__/ext-seam-boundary.test.ts#L37-L99), [e2e-trace-summary](../test-artifacts/trace/e2e-trace-summary-epic-pack-1a-rfx1-foundation.json#L139-L144) | Frontend Dev (`PACK-1B`) | Đầu `PACK-1B` |
| `AI-RETRO-03` | Proposed Remediation (Non-blocking) | Đồng nhất lớp bảo vệ đua đa replica (`!m.HasColumn(...)`) cho `ensureLLMUsageFailoverColumn` & `repairUpstreamV000002SyncLogIdentity`, đồng thời bổ sung unit test đồng thời (concurrent goroutine) cho nhánh re-check DDL của `ensureTableAndIndexes`. | `AGG-04`, `EC-01`, `VG-02`, [internal/ext/schema/ensure.go](../../internal/ext/schema/ensure.go#L128-L200) | Backend Dev (`PACK-1B`) | Trong `PACK-1B` |
| `AI-RETRO-04` | Proposed Spec Reconciliation (chờ người dùng / `bmad-agent-po` duyệt) | Hiệu đính đồng bộ hai chi tiết mô tả tài liệu (không ảnh hưởng code): (a) con số tóm tắt `18` → `21` tuyến custom của `router.go` (tổng `25`) trong [story-2](tickets/story-pack1a-custom-routes-thin-seam.md#L22) / [tickets.toml](tickets/tickets.toml#L34); (b) tham chiếu `cmd/ragflow_server.go:349` → `cmd/ragflow_server.go:375` (hoặc tên hàm `runServer`) và đồng bộ ghi chú vị trí hook so với `SPEC.md` §2. | `AGG-05`, `AGG-06`, `EC-06`, `EC-07`, [cmd/ragflow_server.go](../../cmd/ragflow_server.go#L375) | `bmad-agent-po` (Sofia) | Sau khi duyệt đóng M1 |
| `AI-RETRO-05` | Ops Hygiene (ngoài phạm vi `PACK-1A`) | Vô hiệu hóa hoặc bổ sung cấu hình `secret` cho tài khoản `wecom` tiền nhiệm `338289ecc69a4ea7b52e92cfd5ac2058` trên DB local `:3066` để làm sạch log vận hành trước đợt kiểm thử `PACK-1B`. | Adversarial #10, [RETURN_EVIDENCE_BUNDLE_PACK1A.md](RETURN_EVIDENCE_BUNDLE_PACK1A.md#L1145-L1164), [nfr-assessment](../test-artifacts/nfr/nfr-assessment-epic-pack-1a-rfx1-foundation.md#L317) | Local Docker Ops / Dev | Trước Live Gate `PACK-1B` |
| `AI-RETRO-06` | Process Lesson | Chuẩn hóa mẫu `Dockerfile.test` BuildKit CGO cho full suite `./internal/...` (đã bao gồm `COPY conf`, `docker`, `test` và `/usr/share/infinity/resource`) nhằm tránh lặp lại lỗi thiếu fixture ở lượt chạy đầu như Ticket 4 (`story-4-plan.md`), và tiếp tục duy trì cơ chế `@reviewer` độc lập trên swarm board mỗi khi worker không có `invoke_subagent`. | [story-4-plan.md](tickets/story-pack1a-live-docker-m1-and-return-evidence-plan.md#L100), `#13`, `#22` | Swarm Coordinator / DevOps | Áp dụng cho `PACK-1B` |

---

## Decision records

Đã rà soát toàn bộ quyết định trong `<intent-contract>`, `Design Notes`, và `Implementation Notes` của 4 tệp kế hoạch đối chiếu với 2 ADR đã có trong `docs/decisions/`:

- **Quyết định đã được ghi nhận sẵn (không tạo trùng):**
  - Chuẩn hóa extension trên compile-time thin-seam (`internal/ext/`, `custom_routes.go`, `@/ext`) → đã có [adr-custom-extension-seam-architecture.md](../../docs/decisions/adr-custom-extension-seam-architecture.md).
  - Cô lập schema custom khỏi `internal/migration/v000xxx_*.go` bằng `internal/ext/schema/ensure.go` chạy sau `migration.Migrate` → đã có [adr-custom-schema-migration-isolation.md](../../docs/decisions/adr-custom-schema-migration-isolation.md).

- **Quyết định đạt tiêu chí ADR — ĐỀ XUẤT (chế độ headless chỉ đề xuất, chưa ghi tệp vào `docs/decisions/`):**

1. **`docs/decisions/adr-external-document-sync-map-composite-key-budget.md`** — *Trạng thái: Proposed (chưa duyệt / chưa ghi file)*
   - **Nguồn:** [story-pack1a-ext-schema-version-and-sync-map-plan.md](tickets/story-pack1a-ext-schema-version-and-sync-map-plan.md#L140-L152) (`Design Notes`), commit `46f9aec82`; ràng buộc `REQ-02`, `INV-3`.
   - **Bản nháp nội dung đề xuất (ASD-STE100):**
     > `ExternalDocumentSyncMap` enforces unique composite key `idx_ext_doc_sync_key` across `(dataset_id VARCHAR(64), source_namespace VARCHAR(96), source_key VARCHAR(255))` with nullable `connector_id` and non-AutoMigrate convergence (`ensureTableAndIndexes`), using explicit `Where("id = ?", id)` queries (`story-pack1a-ext-schema-version-and-sync-map-plan.md`, commit `46f9aec82`; `REQ-02`, `INV-3`). Under MySQL `utf8mb4`, the composite key spans 1,660 bytes, safely below the 3,072-byte InnoDB limit while supporting 36-character UUIDs. Named indexes and explicit GORM bindings prevent MySQL 1091 phantom drops, SQLite table rebuilds, and GORM v1.25.7 raw-WHERE string-ID failures once `PACK-1B` writes production sync rows.

2. **`docs/decisions/adr-custom-routes-subgroups-and-single-hook-signature.md`** — *Trạng thái: Proposed (chưa duyệt / chưa ghi file)*
   - **Nguồn:** [story-pack1a-custom-routes-thin-seam-plan.md](tickets/story-pack1a-custom-routes-thin-seam-plan.md#L102-L108) (`Design Notes`), commit `83efcac9f`; ràng buộc `REQ-03`, `REQ-04`, `INV-4`.
   - **Bản nháp nội dung đề xuất (ASD-STE100):**
     > Custom HTTP routes mount through two fixed single-line hooks, `r.registerCustomRoutes(apiBetaAuth, v1)` in `internal/router/router.go` and `registerCustomAgentRoutes(g, h)` in `internal/router/agent_routes.go`, while re-declaring local Gin sub-groups with `ToggleChat`, `ToggleDataset`, `ToggleFile`, and `ToggleModel` inside `internal/router/custom_routes.go` (`story-pack1a-custom-routes-thin-seam-plan.md`, commit `83efcac9f`; `REQ-03`, `REQ-04`, `INV-4`). Gin merges sub-group routes onto the shared radix tree and preserves the full Enterprise toggle middleware chain. This keeps the upstream core hook signature stable even when upstream refactors internal route groups.

---

## Acceptance verdict

- **Verdict:** **`accepted-with-open-items`**
- **Criteria basis:** **`declared`** (đánh giá trực tiếp trên `Requirements REQ-01..08`, `Invariants INV-1..5`, `OKRs OKR-1..2`, và `Done when` trong [epic-pack-1a-rfx1-foundation.md](epic-pack-1a-rfx1-foundation.md))
- **Cơ sở bằng chứng tổng hợp 3 tầng Epic Quality Gate:**
  1. **Độ hoàn tất giao hàng:** `tickets.py status epic-pack-1a-rfx1-foundation` xác nhận **`4/4` ticket `done`**, `pending_tickets = []`; `tickets.py trace` báo **`clean: true`**, `8/8` `REQ`, `5/5` `INV`, `2/2` `OKR` được phủ đầy đủ.
  2. **Tầng 1 TEA Automate + Story Live Gate (`#26`, commit `30267a13a`):** Bổ sung `10/10` test hành vi xuyên-story PASS 100% (`0` skipped), tái xác nhận độc lập Docker `:3060` + MySQL `:3066` + `RFX-02 = 0` + `0` secret leaks (`defect_radar = 0_blocking`).
  3. **Tầng 2 TEA Trace & NFR (`#31`, commit `ca8aa2a63`):**
     - [gate-decision-epic-pack-1a-rfx1-foundation.json](../test-artifacts/trace/gate-decision-epic-pack-1a-rfx1-foundation.json): **`gate_status: "PASS"`**, P0 `9/9 (100%)`, P1 `4/4 (100%)`, Overall `13/13 (100%)`, `43` unique automated tests PASS trên 9 tệp, `critical_open: 0`, `rejected_evidence: []`.
     - [nfr-assessment-epic-pack-1a-rfx1-foundation.md](../test-artifacts/nfr/nfr-assessment-epic-pack-1a-rfx1-foundation.md): **`10/11` PASS**, `0` FAIL, **`blockers: false`** (`Security: PASS`, `Performance: PASS`, `Reliability: PASS`, `Maintainability: CONCERNS` chỉ do khoản nợ baseline `web/` tiền nhiệm ngoài phạm vi `PACK-1A`).
  4. **Tầng 3 Retrospective Audit (`retro-auditor-pack1a`):** `0` lỗi P0/High/blocking trong phạm vi `PACK-1A`, `0` deletion regression, `0` vi phạm bất biến `INV-1..5`, và kiểm chứng trực tiếp trên Docker `:3060` xác nhận `ragflow-server` đang chạy đúng image `sha256:84f8dc15d0a3...`, 6/6 custom routes giữ đúng auth middleware và `UPSERT_API` trả `404`.
  5. **Lý do chọn `accepted-with-open-items` thay vì `accepted`:** Mọi tiêu chí trong phạm vi `PACK-1A` đều đạt 100% và đủ điều kiện mở cổng Mốc `M1` sang `PACK-1B`, nhưng còn khoản nợ hệ thống tiền nhiệm ở `web/` (68 lỗi `tsc` & 23/312 Jest suites ngoài phạm vi `PACK-1A` khiến NFR Maintainability ở mức `CONCERNS`), cùng các mục cải tiến trì hoãn có tên rõ ràng (`AI-RETRO-01..06`) cần theo dõi minh bạch thay vì ẩn đi.

---

## Open questions

1. **Định hướng xử lý nợ baseline `web/` trước Mốc `M2` (`AI-RETRO-01`):** Con người muốn ưu tiên tách một ticket dọn sạch 68 lỗi `tsc --noEmit` & 23 Jest suites tiền nhiệm ngay trước `PACK-1B`, hay áp dụng cơ chế CI diff-ratchet (khóa 0 lỗi mới trên các tệp thay đổi) và dọn dần khi merge upstream `v1.2.0`?
2. **Phê duyệt 2 đề xuất ADR (`Decision records`):** Con người có phê duyệt ghi chính thức `adr-external-document-sync-map-composite-key-budget.md` và `adr-custom-routes-subgroups-and-single-hook-signature.md` vào `docs/decisions/` hay giữ nguyên trong hồ sơ kế hoạch?
3. **Hiệu đính đặc tả (`AI-RETRO-04`):** Có cần giao `bmad-agent-po` (Sofia) cập nhật đồng nhất chữ "18 → 21" tuyến và số dòng `cmd/ragflow_server.go:375` trong các tệp lịch sử của Epic đã hoàn tất, hay chỉ áp dụng quy tắc mới cho Epic `PACK-1B`?

---

## Assumptions

*(Ghi nhận đầy đủ theo quy chuẩn chạy `-H` / headless không có tương tác con người:)*

1. **Chọn Epic đầu vào:** Phân giải trực tiếp `-H epic-pack-1a-rfx1-foundation` sang thư mục `_bmad-output/epic-pack-1a-rfx1-foundation/` qua `tickets.py status epic-pack-1a-rfx1-foundation`.
2. **Trạng thái hoàn tất ticket:** `pending_tickets` rỗng (`4/4` ticket `done`), do đó không có bước chấp nhận retro qua ticket dang dở và quy tắc cưỡng chế `rejected` không kích hoạt.
3. **Bỏ qua Phase 3 Team Discussion:** Thực thi đúng chế độ headless (`never open the team discussion`).
4. **Phán quyết máy (`accepted-with-open-items`):** Được quyết định thuần túy từ bằng chứng thực thi và kết quả 3 tầng cổng chất lượng (`TEA Automate` + `TEA Trace PASS` + `TEA NFR 0 blockers / 1 pre-existing web/ CONCERNS` + kiểm toán diff/runtime của `retro-auditor-pack1a`), chưa có bước override từ con người.
5. **Đề xuất hạng mục hành động & ADR:** Toàn bộ 6 action items (`AI-RETRO-01..06`) và 2 ADR (`adr-external-document-sync-map-composite-key-budget.md`, `adr-custom-routes-subgroups-and-single-hook-signature.md`) chỉ dừng ở trạng thái **đề xuất**, không tự sửa mã nguồn, không ghi file ADR, không sửa epic/story/plan và không gọi `tickets.py mark`.
6. **Phân tách phạm vi `web/` tiền nhiệm:** Ghi nhận minh bạch 68 lỗi `tsc` và 23/312 Jest suites tiền nhiệm tại `web/` là khoản nợ hệ thống tách biệt ngoài phạm vi `PACK-1A` (cùng quan điểm thống nhất với `S3`, `S4`, `tea-expander-pack1a`, và `tea-gate-pack1a`).
