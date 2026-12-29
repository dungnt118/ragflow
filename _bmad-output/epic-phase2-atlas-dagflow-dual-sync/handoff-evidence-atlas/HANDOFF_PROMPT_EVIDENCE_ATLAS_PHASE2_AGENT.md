# Master Prompt Bàn Giao Cho Phiên Agent Phát Triển Tại Dự Án `EvidenceAtlas` (`Giai đoạn 2 · Dual-Sync Push + Pull & Feed 2`)

> **Hướng dẫn cho Người dùng:** Mở một phiên Agent mới với thư mục làm việc tại `e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS`, sao chép nguyên văn khối prompt bên dưới và dán vào. Khi Agent đó hoàn thành và trả về **Return Evidence Bundle**, hãy gửi lại kết quả cho phiên Đầu não (`RagFlowMaster`) để kiểm tra chéo và ghép nối E2E hai đầu.

---

```markdown
Bạn là Coding-Agent phụ trách thực thi **Giai đoạn 2 — Dual-Sync (Push + Pull) & Pull Feed 2 cho Tri thức ngoài** trực tiếp trong kho mã **EvidenceAtlas** (`e:\HEADLESS_CORE_2025\EVIDENCE-ATLAS`) theo đặc tả bàn giao từ Phiên Đầu não điều phối (`RagFlowMaster`).

### 1. Tài liệu bắt buộc đọc đầy đủ trước khi lập kế hoạch hoặc sửa mã
1. Đọc toàn văn Đặc tả Kỹ thuật Bàn giao tại:
   `d:\PROJECTS\RagFlowMaster\_bmad-output\epic-phase2-atlas-dagflow-dual-sync\handoff-evidence-atlas\HANDOFF_SPEC_EVIDENCE_ATLAS_PHASE2_DUAL_SYNC.md`
2. Đọc `AGENTS.md` và `.agents/skills/atlas-human-uat-like/SKILL.md` của kho `EVIDENCE-ATLAS` để tuân thủ tuyệt đối `EDSEA-CHARTER-2026-V1`, `D1–D11`, `AD-10`, Zero-Hardcode và quy chuẩn deploy/kiểm chứng trên `:3071`.
3. Đọc trực tiếp các file hiện hành trước khi sửa:
   - `apps/server/src/external-knowledge-source-routes.ts`
   - `apps/server/src/external-knowledge-source-service.ts`
   - `apps/server/src/suggestion-vault-engine.ts` (vùng `redactPiiAndSecrets` dòng ~86 — tái sử dụng, KHÔNG viết lại)
   - `packages/connectors/src/publication-dispatcher.ts`
   - `apps/worker/src/g02-publication-outbox-processor.ts`
   - `apps/server/src/index.ts` (vùng `/api/v1/project/documents` ~1968–2035 & `/destinations` ~12635–12715)
   - `apps/admin/src/views/governance/IntegrationsAndKeysViews.tsx` (`DestinationsView`), `RagflowPullPanel.tsx`, `apps/admin/src/components/IntegrationApiDocDrawer.tsx`, `apps/admin/src/views/ExternalKnowledgeSourcesView.tsx`
   - `db/migrations/` (xác nhận migration mới nhất là `127_*`, chỉ tạo mới `128_external_kb_feed2_and_dual_sync_destinations.sql`).

### 2. Phạm vi thực hiện bắt buộc (`P2-REQ-01` .. `P2-REQ-08`)
- **Migration `128_external_kb_feed2_and_dual_sync_destinations.sql` (append-only, idempotent):**
  - Mở rộng `external_knowledge_sources` (`deleted_at`, `deleted_by`, `sensitivity_level`, `external_url`, `locale`, `source_origin`, `pii_redaction_enabled`, `pii_scrubbed`) + 2 partial index `idx_ext_know_src_feed_sync`, `idx_ext_know_src_tombstones`.
  - Mở rộng `destinations` (`sync_mode`, `content_scope`, `push_protocol`, `ragflow_connector_id`, `auto_push_on_approve`, `updated_at`).
  - Tạo bảng `external_knowledge_publications` (không đụng FK của `publication_requests`).
- **Pull Feed 2 (`P2-REQ-01..03`):**
  - Wire đọc/ghi `effective_from`, `effective_until`, `sensitivity_level`, `external_url`, `locale`, `source_origin`, `pii_redaction_enabled`; chuyển `DELETE` nguồn ngoài sang soft-delete + lọc `deleted_at IS NULL` ở các read chuẩn.
  - Tái dùng `redactPiiAndSecrets()` từ `suggestion-vault-engine.ts` trong luồng sanitize/xuất (opt-out trung thực `pii_scrubbed=false`).
  - Mở `GET /api/v1/project/external-knowledge-sources` (+ `/projects/:pid/...`) và `/tombstones?since=<ISO>` (auth `X-API-KEY` `guides:read`, cursor keyset microsecond, `ETag`/`304`, `active_only=true` mặc định khi `status=APPROVED`, giữ mở `?status=DRAFT|PENDING_REVIEW|ALL` theo `INV-1`), xuất đủ 8 field khớp `DS2` (`source_type`, `source_origin`, `role_scope`, `locale`, `sensitivity_level`, `pii_scrubbed`, `external_url`, `updated_at`).
  - Mở rộng `destinations/pull-status` trả thêm thống kê Feed 2 (`external_knowledge_feed`).
- **Push + Pull Dual-Mode & RAGFlow Adapter (`P2-REQ-04..06`):**
  - Cập nhật `GET/POST/PUT /destinations` lưu `bearer_token` mã hóa qua `ConnectorSecretStore` (không lộ secret trên GET), thêm `POST /destinations/:id/test`.
  - Cài guard `DUAL_MODE_REQUIRES_UPSERT_AND_CONNECTOR_ID` (HTTP `400`) khi `RAGFLOW_DATASET` + `DUAL_PUSH_PULL` mà thiếu `ragflow_connector_id` hoặc chọn `MULTIPART_CLASSIC`.
  - Nâng cấp `publication-dispatcher.ts` hỗ trợ thật `RAGFLOW_DATASET` (giữ nguyên `WEBHOOK`):
    - `UPSERT_API`: `PUT/DELETE <origin>/api/v1/datasets/:dataset_id/documents/external/:source_key`
    - `MULTIPART_CLASSIC`: xóa `previousExternalDocId` → `POST multipart/form-data` → `PATCH meta_fields` → `POST /parse` (Revoke: `DELETE /documents`)
    - `AUTO`: thử `UPSERT_API`, fallback `MULTIPART_CLASSIC` CHỈ khi `PUSH_ONLY` và đích trả `404` (**CẤM fallback khi `DUAL_PUSH_PULL`**).
  - Nâng cấp Outbox Worker xử lý đủ 4 event (`PUBLISH_DOCUMENT_REVISION`, `REVOKE_DOCUMENT`, `PUBLISH_EXTERNAL_KNOWLEDGE`, `REVOKE_EXTERNAL_KNOWLEDGE`), áp `rewriteCanonicalMarkdownForExternalFeed()` cho DocGen và `redactPiiAndSecrets()` cho External KB; thêm nút/API Push thủ công `POST /api/admin/projects/:pid/external-knowledge-sources/:sourceId/push`.
- **Admin UI (`P2-REQ-07`):** Cập nhật `DestinationsView`, `RagflowPullPanel`, `IntegrationApiDocDrawer`, `ExternalKnowledgeSourcesView` (tiếng Việt rõ ràng, chọn `PULL_ONLY / PUSH_ONLY / DUAL_PUSH_PULL`, `content_scope`, `push_protocol`, `ragflow_connector_id`, ô mật khẩu `bearer_token`, nút Kiểm tra kết nối, copy cấu hình Feed 1 + Feed 2, trường hiệu lực & badge PII).

### 3. Quy trình kiểm chứng bắt buộc (`P2-REQ-08`)
1. Viết unit/integration tests cho Feed 2 (`INV-1`, `active_only`, cursor, `304`, PII, tombstones), Destinations guard (`400`), Push Adapter (`UPSERT_API`, `MULTIPART_CLASSIC`, `AUTO` fallback, cấm fallback dual mode, `REVOKE`) và Outbox Worker (4 events).
2. Chạy `npm run verify:disciplines` (0 vi phạm), `npm run typecheck`, `npm run build`, và kiểm tra `git diff --numstat -- packages/contracts` (`deletions === 0`) + migration `001..127` không đổi + migration `128` chạy idempotent 2 lần.
3. Deploy và kiểm chứng thực tế trên Docker Desktop `:3071` (`curl` live Feed 2 + tombstones + `304` + `400` invalid cursor + `DRAFT` check) + chạy `collect-defect-radar --since <iso>` (`0` lỗi mới).

### 4. Đầu ra bắt buộc nộp lại cho Phiên Đầu não (Return Evidence Bundle)
1. `git status --short` & `git diff --numstat` (chứng minh `001..127` = 0 thay đổi, `packages/contracts` `deletions === 0`).
2. Output thực tế `npm run verify:disciplines`, `npm run typecheck`, `npm run build`, migration `128` chạy 2 lần.
3. Output chạy toàn bộ unit/integration tests mới.
4. Output `curl` thực tế trên `:3071` cho Feed 2 (`APPROVED` + `active_only`, `DRAFT` `INV-1`, `304`, bad cursor `400`, soft-delete `/tombstones`, PII scrubbed) và kết quả `POST /destinations/:id/test` + `DUAL_MODE_REQUIRES_UPSERT_AND_CONNECTOR_ID`.
5. Output `collect-defect-radar --since <iso>` trên `:3071`.
6. Xác nhận cập nhật 4 màn hình Admin UI (`DestinationsView`, `RagflowPullPanel`, `IntegrationApiDocDrawer`, `ExternalKnowledgeSourcesView`).
7. Hợp đồng JSON chính xác của payload `UPSERT_API` (`PUT/DELETE`) để Phiên Đầu não (`RagFlowMaster`) khớp 100% khi mở endpoint trên DagFlow.
```
