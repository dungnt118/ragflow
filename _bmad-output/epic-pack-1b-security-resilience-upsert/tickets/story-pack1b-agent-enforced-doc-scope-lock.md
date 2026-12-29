---
id: 1
type: story
title: "[PACK-1B · M2] Vá withAgentEnforcedDocScope trong internal/ext/scope và thin hook agent.go"
parent: epic-pack-1b-security-resilience-upsert
covers: [REQ-01, REQ-02]
okrs: [OKR-1, OKR-3]
invariants: [INV-2, INV-5]
context:
  - _bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - internal/service/agent.go
after: []
refined: true
hitl: false
risk: high
---

# [PACK-1B · M2] Vá withAgentEnforcedDocScope trong internal/ext/scope và thin hook agent.go

## Description

Tạo gói mở rộng mới `internal/ext/scope/agent_scope.go` (header Apache-2.0) chứa toàn bộ logic khóa phạm vi tài liệu phía server cho Agent Canvas, và rút gọn `withAgentEnforcedDocScope` trong `internal/service/agent.go` thành thin adapter (tổng số dòng thêm mới trên `agent.go` `<= 15` dòng, giảm ròng ~55 dòng so với hiện tại):

1. `PopulateRootScopeFromDSL(root, dsl)`: gọi trong `RunAgent` (`internal/service/agent.go:2252`) ngay sau khi khởi tạo `root` để nạp các khóa server-side `locked_doc_ids`, `locked_meta_data_filter`, `strict_metadata_scope` (kiểm tra cả top-level `dsl` và `dsl["globals"]`) vào các khóa dự phòng server (ví dụ `__server_locked_doc_ids__`, `__server_locked_meta_data_filter__`, `__server_strict_metadata_scope__`) cùng danh sách `dataset_ids`/`kb_ids` thu thập fallback từ `dsl["components"]` (`__server_dsl_dataset_ids__`).
2. `ResolveAgentEnforcedDocScope(ctx, root, dsl, userInput, evalMeta)`:
   - Khi có khóa server-side (`locked_doc_ids` hoặc `locked_meta_data_filter`), `strict_metadata_scope=true`, hoặc request đến từ public `embed_web` (`/agentbots/`): **bỏ qua hoàn toàn** mọi khóa scope từ `userInput` (kể cả sau khi `NormalizeAgentInput` mở gói `{value: ...}`, biến thể hoa/thường hoặc map lồng).
   - Khi `locked_meta_data_filter` thiếu `dataset_ids`, dùng fallback `dataset_ids`/`kb_ids` từ Canvas components; nếu `strict_metadata_scope=true` mà kết quả lọc rỗng/`nil` hoặc thiếu KB thì **fail-closed** bằng `common.WithEnforcedDocScope(ctx, []string{})` (`0` tài liệu).
   - Áp dụng đồng bộ trên cả 4 đường vào (`POST /api/v1/agentbots/:id/completions` gồm cả `release=true`, `POST /api/v1/agents/:id/run`, `POST /api/v1/agents/chat/completions`, và resume interrupt `__resume_data__`).

## Requirements

- **REQ-01 (OKR-1) — server-dsl-scope-loading:** WHEN `RunAgent` builds `root`, the server shall load server-side `locked_doc_ids`, `locked_meta_data_filter`, `strict_metadata_scope`, and fallback canvas dataset IDs from DSL.
- **REQ-02 (OKR-1) — block-client-scope-override:** WHEN server locks, `strict_metadata_scope`, or public `embed_web` apply, `withAgentEnforcedDocScope` shall ignore `userInput` scope keys and fail closed on empty strict matches.

## Invariants & Boundaries

- Binding invariants: `INV-2` (`rfx1-thin-seam-boundary`), `INV-5` (`preserve-nine-custom-clusters`).
- Must not change: Không sửa chen `> 15` dòng vào `internal/service/agent.go`; không thay đổi hành vi `common.EnforcedDocScopeFromContext` hay các consumer downstream đang đúng; không thêm logic MCP SSE (được làm ở Story 5); bắt buộc gắn header bản quyền Apache-2.0 cho mọi file mới.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| SL-01 | Canvas có `dsl["locked_doc_ids"] = ["doc-a"]`, caller gửi `inputs: {"locked_doc_ids": ["doc-evil"]}` | Scope hiệu lực giữ nguyên `["doc-a"]`, `0` tài liệu `doc-evil` | `internal/ext/scope/agent_scope_test.go` |
| SL-02 | Caller gửi Begin form descriptor `inputs: {"locked_doc_ids": {"type": "line", "value": ["doc-evil"]}}` (`NormalizeAgentInput`) | Scope sau normalize vẫn giữ nguyên khóa server-side | `internal/service/agent_scope_lock_test.go` |
| SL-03 | Caller gửi `LOCKED_DOC_IDS`, `locked_doc_ids `, map lồng `{"inputs": {"locked_doc_ids": [...]}}`, hoặc `locked_meta_data_filter` có `"logic": "or"` / `"method": "disabled"` | Toàn bộ khóa client bị bỏ qua khi có server lock / `strict_metadata_scope` / `embed_web` | `agent_scope_test.go` |
| SL-04 | Caller gửi `locked_doc_ids: []`, `null`, hoặc `locked_meta_data_filter: {}` lên Canvas đang khóa server | Khóa server không bị xóa thành `nil` (unrestricted) | `agent_scope_test.go` |
| SL-05 | `strict_metadata_scope=true` với filter không khớp tài liệu nào hoặc thiếu `dataset_ids` (và không có KB fallback) | Trả về `common.WithEnforcedDocScope(ctx, []string{})` (fail-closed `0` docs) | `agent_scope_test.go` |
| SL-06 | `locked_meta_data_filter` không lặp `dataset_ids`, nhưng `dsl["components"]` có Retrieval/Agent node chứa `dataset_ids` | Fallback thu thập `dataset_ids` từ component và đánh giá filter đúng | `agent_scope_test.go` |
| SL-07 | Cả 4 đường vào (`agentbots` draft + `release=true`, `agents/:id/run`, `agents/chat/completions`, resume interrupt) | `root` được nạp từ DSL trước khi gọi `withAgentEnforcedDocScope`; bản `release=true` dùng lock của bản released | `internal/service/agent_scope_lock_test.go` |

Verify: `./build.sh --test ./internal/ext/scope/... ./internal/service/...` (trong Docker BuildKit CGO container `ragflow-go-builder:wave6`) PASS 100%, và `git diff --numstat -- internal/service/agent.go` giữ phần thêm mới `<= 15` dòng.

## References

- parent — `_bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md`, Requirements REQ-01..02
- spec — `_bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md`, Section 2 (PACK-1B item 1)

## Notes

- Tạo mới: `internal/ext/scope/agent_scope.go`, `internal/ext/scope/agent_scope_test.go`, `internal/service/agent_scope_lock_test.go`.
- Xác nhận vị trí `agentEmbedWebContextKey` trong `internal/service/` để nhận diện đường public `embed_web` chính xác.
