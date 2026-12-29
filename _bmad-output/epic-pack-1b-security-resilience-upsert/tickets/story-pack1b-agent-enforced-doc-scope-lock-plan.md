---
title: '[PACK-1B · M2] Vá withAgentEnforcedDocScope trong internal/ext/scope và thin hook agent.go'
type: bugfix
ticket: '1'
created: '2026-12-30'
status: built
baseline_revision: '92efb62517a9f76cc95c1518efb8850903140433'
route: full
route_source: pinned
risk: high
review: thorough
review_source: pinned
lenses_ran:
  - blind-hunter
  - edge-case-hunter
  - verification-gap
  - intent-alignment
review_loop_iteration: 0
followup_review_recommended: false
context:
  - _bmad-output/epic-pack-1b-security-resilience-upsert/epic-pack-1b-security-resilience-upsert.md
  - _bmad-output/program-phase1-ecosystem-foundation/handoff-packs/pack-1-ragflow/SPEC.md
  - internal/service/agent.go
warnings:
  - oversized
deferred: []
---

<intent-contract>

## Intent

**Traces:** REQ-01, REQ-02, INV-2, INV-5, OKR-1, OKR-3

**Problem:** Trong `internal/service/agent.go`, `RunAgent` không nạp các khóa phạm vi tài liệu phía server từ Canvas DSL vào `root`, còn `withAgentEnforcedDocScope` lại ưu tiên đọc `userInput` trước `root`, không bỏ qua input trình duyệt trên tuyến public `embed_web`, thiếu fallback thu thập `dataset_ids`/`kb_ids` từ components và không fail-closed khi `strict_metadata_scope=true`. Lỗ hổng này cho phép caller ghi đè hoặc vô hiệu hóa phạm vi tài liệu đã khóa.

**Approach:** Cô lập toàn bộ logic khóa phạm vi tài liệu phía server vào gói mở rộng `internal/ext/scope/agent_scope.go` (`PopulateRootScopeFromDSL`, `WithEmbedWeb`, `IsEmbedWeb`, `ResolveAgentEnforcedDocScope`), thu gọn `withAgentEnforcedDocScope` và nạp `root` trên `internal/service/agent.go` thành thin hook `<= 15` dòng thêm mới, và phủ đủ kịch bản kiểm chứng `SL-01..SL-07` ở cả gói `internal/ext/scope` lẫn `internal/service`.

## Boundaries & Constraints

**Always:**
- `INV-2` (`rfx1-thin-seam-boundary`): Toàn bộ logic mới đặt trong `internal/ext/scope/`; tổng số dòng thêm mới vào `internal/service/agent.go` phải `<= 15` dòng (`git diff --numstat`).
- `INV-5` (`preserve-nine-custom-clusters`): Bảo toàn nguyên vẹn 9 cụm tính năng custom, hành vi consumer `common.EnforcedDocScopeFromContext`, và không làm hồi quy test hiện có của `internal/service`.
- Mọi file Go mới phải có header bản quyền Apache-2.0 chuẩn.
- Không đột biến `dsl` hay `filterCfg` đầu vào; thu thập `dataset_ids` theo thứ tự tất định (sort component key) và thu hẹp (intersect) nếu `ctx` bên ngoài đã có sẵn enforced scope.

**Never:**
- Không sửa `internal/common/doc_scope.go` (`WithEnforcedDocScope`, `EnforcedDocScopeFromContext`, `IntersectDocScopes`) hay các consumer downstream (`agentic_rag`, `chat_pipeline`, `agent/tool`).
- Không thêm logic MCP Graceful Fallback / SSE auth events (thuộc Story `5`, ticket `5`), không sửa file thuộc Story `2..7`, không thêm file vào `internal/migration/v000*.go`, không thêm mã Python.
- Không làm mềm hoặc xóa assertion của các test hiện có; không sửa `tickets.toml` hay `epic-*.md`.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| REQ-01 | Nạp khóa server từ DSL (`SL-01`, `SL-07`) | `dsl` hoặc `dsl["globals"]` có `locked_doc_ids`, `locked_meta_data_filter`, `strict_metadata_scope`; `dsl["components"]` có Retrieval/Agent `dataset_ids`/`kb_ids` | `PopulateRootScopeFromDSL` ghi khóa server vào `root["__server_*__"]` (deep copy) và nạp trước khi `withAgentEnforcedDocScope` chạy trên cả 4 đường vào (bản `release=true` đọc từ `versionRow.DSL`) | `root == nil` hoặc `dsl == nil` không panic; xóa khóa `__server_*__` cũ trên `root` trước khi ghi |
| REQ-02 | Chặn ghi đè từ `userInput` trực tiếp & sau `NormalizeAgentInput` (`SL-01`, `SL-02`) | Server khóa `locked_doc_ids: ["doc-a"]`; caller gửi `inputs: {"locked_doc_ids": ["doc-evil"]}` hoặc descriptor `{type:"line", value:["doc-evil"]}` | `userInput` bị bỏ qua hoàn toàn; `EnforcedDocScopeFromContext` trả `["doc-a"]`, `0` tài liệu `doc-evil` | Không lỗi; giữ nguyên khóa server |
| REQ-02 | Chặn biến thể tên khóa, map lồng, filter phá khóa & public `embed_web` (`SL-03`) | Caller gửi `LOCKED_DOC_IDS`, `locked_doc_ids `, `{"inputs":{"locked_doc_ids":[...]}}`, `{"__server_locked_doc_ids__":...}`, `locked_meta_data_filter: {"logic":"or"/"method":"disabled"}`, `strict_metadata_scope: false` khi có server lock / strict / `embed_web` | Toàn bộ `userInput` bị bỏ qua; tuyến `embed_web` trên canvas không khóa server cũng không tin `userInput` | Không lỗi; chỉ áp dụng khóa server nếu có |
| REQ-02 | Chặn xóa trắng khóa server (`SL-04`) | Caller gửi `locked_doc_ids: []`, `null`, hoặc `locked_meta_data_filter: {}` lên canvas có khóa server | Khóa server giữ nguyên, không bị hạ thành `nil` (unrestricted) hay bị rỗng hóa | Không lỗi |
| REQ-02 | Fail-closed chế độ strict (`SL-05`) | `strict_metadata_scope=true` với filter trả rỗng / `nil` / `NoMatchDocIDSentinel` (`"-999"`), thiếu `dataset_ids` và không có KB fallback, hoặc thiếu cả lock lẫn filter | Trả `common.WithEnforcedDocScope(ctx, []string{})` (`ok == true`, `len == 0`) | Fail-closed `0` tài liệu |
| REQ-01 | Fallback `dataset_ids`/`kb_ids` từ Canvas components (`SL-06`) | `locked_meta_data_filter` không khai báo `dataset_ids`, nhưng `dsl["components"]` có Retrieval (`obj.params` hoặc flat `params`) hoặc Agent `params.tools` chứa `dataset_ids`/`kb_ids` | Thu thập `dataset_ids` fallback (ưu tiên `dataset_ids` trên `kb_ids` trong cùng node) và gọi `evalMeta` đúng KB | Bỏ qua chuỗi rỗng, dedupe theo thứ tự tất định |
| INV-5 | Khả năng thu hẹp nội bộ khi không khóa & bảo toàn scope ngoài (`SL-07`) | Non-`embed_web`, không khóa server, `strict_metadata_scope=false`; caller nội bộ gửi `locked_doc_ids` hoặc `ctx` ngoài đã có scope | Caller nội bộ vẫn thu hẹp được; nếu `ctx` ngoài đã có scope thì chỉ intersect, không nới rộng | Kiểu `locked_doc_ids` sai định dạng -> fail-closed `[]string{}` |

</intent-contract>

## Code Map

- `internal/ext/scope/agent_scope.go` (tạo mới) -- Gói mở rộng cô lập chứa hằng số khóa server (`RootKeyServer*`), `PopulateRootScopeFromDSL`, `CollectDSLDatasetIDs`, `WithEmbedWeb`, `IsEmbedWeb`, `ResolveAgentEnforcedDocScope`, `MetadataFilterEvaluator`.
- `internal/service/agent.go` -- Sửa tối thiểu (`<= 15` dòng thêm mới): thêm import `ragflow/internal/ext/scope`; gọi `scope.PopulateRootScopeFromDSL(root, scopeDSL)` trong `RunAgent` sau `root := map[string]any{...}` (dùng `versionRow.DSL` khi `versionRow != nil && len(versionRow.DSL) > 0` để tránh `RestoreSessionState` làm mất lock trong `globals`); truyền `dsl` vào `withAgentEnforcedDocScope` tại dòng `2681`; rút gọn `withAgentEnforcedDocScope` (dòng `3647-3722`) thành thin adapter gọi `scope.ResolveAgentEnforcedDocScope` với `scope.WithEmbedWeb` và `ChatPipelineService.chatMetadataDocIDs`.
- `internal/service/bot.go` (chỉ đọc, không sửa) -- Dòng `315-348`: `AgentbotCompletion` gắn `agentEmbedWebContextKey{}` và gọi `runReleasedAgent` (`release=true`) hoặc `RunAgent` (draft).
- `internal/service/agent_input.go` (chỉ đọc, không sửa) -- `NormalizeAgentInput` mở gói Begin form descriptor `{type, value}`.
- `internal/service/metadata_filter.go` (chỉ đọc, không sửa) -- Dòng `95` (`NoMatchDocIDSentinel = "-999"`) và dòng `895` (`chatMetadataDocIDs`).
- `internal/common/doc_scope.go` (chỉ đọc, không sửa) -- Tái sử dụng `common.WithEnforcedDocScope`, `common.EnforcedDocScopeFromContext`, `common.IntersectDocScopes`.
- `internal/ext/scope/agent_scope_test.go` (tạo mới) -- Unit tests phủ `SL-01`, `SL-03`, `SL-04`, `SL-05`, `SL-06`, edge cases `entity.JSONMap`, `globals`, nested tools, `embed_web`, outer scope intersection.
- `internal/service/agent_scope_lock_test.go` (tạo mới) -- Service tests phủ `SL-02` (`NormalizeAgentInput`) và `SL-07` (cả 4 đường vào: `AgentbotCompletion` draft + `release=true`, `RunAgent` trực tiếp cho `/agents/:id/run` & `/agents/chat/completions`, và resume interrupt `__resume_data__`).

## Tasks & Acceptance

**Execution:**
- [x] `internal/ext/scope/agent_scope.go` -- Triển khai `PopulateRootScopeFromDSL`, `CollectDSLDatasetIDs`, `WithEmbedWeb`, `IsEmbedWeb`, `ResolveAgentEnforcedDocScope` kèm header Apache-2.0 -- Cô lập 100% logic khóa phạm vi phía server đúng chuẩn `RFX-1` (`REQ-01`, `REQ-02`, `INV-2`).
- [x] `internal/service/agent.go` -- Nối thin hook trong `RunAgent` (`PopulateRootScopeFromDSL`), cập nhật lời gọi dòng `2681` và rút gọn `withAgentEnforcedDocScope` thành thin adapter (`<= 15` dòng thêm mới) -- Đảm bảo cả 4 đường vào dùng cùng một đường thực thi khóa phạm vi (`REQ-01`, `REQ-02`, `INV-2`, `INV-5`).
- [x] `internal/ext/scope/agent_scope_test.go` -- Viết bộ unit test đầy đủ cho `SL-01`, `SL-03`, `SL-04`, `SL-05`, `SL-06` và các biên bảo mật (`globals`, `versionRow` snapshot, nested `tools`, `embed_web`, outer scope) -- Kiểm chứng khóa phạm vi độc lập không phụ thuộc DB (`REQ-01`, `REQ-02`, `OKR-1`).
- [x] `internal/service/agent_scope_lock_test.go` -- Viết bộ service test cho `SL-02` và `SL-07` qua `AgentbotCompletion` (draft + `release=true`), `RunAgent` (`/agents/:id/run` & `/agents/chat/completions` sau `NormalizeAgentInput`) và chu trình `UserFillUp` resume `__resume_data__` -- Chứng minh thực thi end-to-end trong `internal/service` (`REQ-01`, `REQ-02`, `INV-5`, `OKR-1`, `OKR-3`).

**Acceptance Criteria:**
- REQ-01: WHEN a canvas executes via `agentbots` (draft or `release=true`), `agents/:id/run`, `agents/chat/completions`, or interrupt resume, the system shall enforce the server-side `locked_doc_ids`, `locked_meta_data_filter` (using canvas component `dataset_ids`/`kb_ids` fallback when omitted), and `strict_metadata_scope` defined on the active DSL (top-level or `globals`), with `release=true` enforcing the released version's locks.
- REQ-02: WHEN server-side locks, `strict_metadata_scope=true`, or public `embed_web` apply, the system shall ignore all client-supplied `userInput` scope keys (raw, `NormalizeAgentInput`-unwrapped, case/whitespace-varied, nested, or empty/null) and fail closed with an empty document whitelist (`[]string{}`) whenever strict metadata evaluation yields empty, `nil`, sentinel `"-999"`, or has no datasets.
- INV-2 / OKR-3: WHEN `git diff --numstat -- internal/service/agent.go` is measured, the system shall add at most `15` lines to `internal/service/agent.go` and isolate all new scope-lock code under `internal/ext/scope/` with Apache-2.0 headers.
- INV-5 / OKR-1: WHEN `./build.sh --test ./internal/ext/scope/... ./internal/service/...` runs in `ragflow-go-builder:wave6`, all `SL-01..SL-07` checks and existing `internal/service` tests shall pass with zero document leakage and zero regressions.

## Implementation Notes

- Đã tạo gói mở rộng `internal/ext/scope/agent_scope.go` (header Apache-2.0) với `PopulateRootScopeFromDSL`, `CollectDSLDatasetIDs`, `WithEmbedWeb`, `IsEmbedWeb`, `ResolveAgentEnforcedDocScope`.
- Đã nối thin hook trên `internal/service/agent.go` (`12` dòng thêm mới `<= 15`, xóa `76` dòng cũ): nạp `versionRow.DSL` (nếu có) hoặc `dsl` vào `root` ngay trong `RunAgent`, truyền `dsl` vào `withAgentEnforcedDocScope`, và rút gọn `withAgentEnforcedDocScope` thành adapter gọi `scope.ResolveAgentEnforcedDocScope`.
- Lưu ý cho Story 5 (`ticket 5`) khi chạm `internal/service/agent.go`: giữ nguyên lời gọi `scope.PopulateRootScopeFromDSL` sau khởi tạo `root` tại `RunAgent` và dòng `ctx2 = s.withAgentEnforcedDocScope(ctx2, root, dsl, userInput)` trong `buildRunFunc`; tổng ngân sách dòng thêm mới trên `agent.go` hiện là `+12/-76`.
- Đã xác minh trong Docker BuildKit `ragflow-go-builder:wave6`: `gofmt -l` sạch `0` file, toàn bộ `./internal/ext/scope/...`, `./internal/service/...` (gồm tất cả subpackages + `TestSL01..SL07` chạy verbose) và native unit tests đều PASS 100% (`exit 0`). Lưu ý khi chạy toàn bộ `./internal/service/...` trong container tối giản cần `COPY conf /ragflow/conf` và `COPY test/fixtures /ragflow/test/fixtures` cho các test có sẵn của `service/chunk`, `service/dataset`, `service/document`, `service/nlp`.

## Plan Change Log

## Review Triage Log

### 2026-12-30 — Review pass (pass 1, thorough)
- verdicts: 10 findings — high 0, medium 2, low 3, false 5, maybe-false 0
- findings:
  - `[medium]` `[patch]` `CollectDSLDatasetIDs` chỉ duyệt `params["tools"].([]any)` nên bỏ sót `[]map[string]any` khi DSL tạo trực tiếp trong Go — đã vá `internal/ext/scope/agent_scope.go` hỗ trợ cả `[]any` lẫn `[]map[string]any` và bổ sung test tại `internal/ext/scope/agent_scope_test.go`.
  - `[low]` `[patch]` `parseBoolFlag` chưa nhận cờ số `1`/`0` (`int`/`int64`/`float64`) cho `strict_metadata_scope` — đã vá `parseBoolFlag` nhận `0`/`1` nguyên/thực và bổ sung test kiểm chứng `float64(1)`.
  - `[low]` `[patch]` `asStringMap` trả `(nil, true)` cho typed-nil map (như `entity.JSONMap(nil)`) — đã bổ sung `isNilValue` và chốt `if rv.IsNil() { return nil, false }` trong `asStringMap` kèm test kiểm chứng typed-nil không bị coi là filter hỏng ở chế độ non-strict.
  - `[medium]` `[patch]` `verification-gap` & `intent-alignment`: `internal/service/agent_scope_lock_test.go` chưa chạy end-to-end nhánh `locked_meta_data_filter` `method: "manual"` thiếu `dataset_ids` đi qua adapter `agent.go` -> `ChatPipelineService.chatMetadataDocIDs` -> `NoMatchDocIDSentinel` — đã bổ sung subtest `manual_locked_meta_data_filter_without_dataset_ids_uses_component_fallback_through_chatMetadataDocIDs` trong `TestSL07` và xác minh PASS.
  - `[false]` `[reject]` `PopulateRootScopeFromDSL` không xóa `RootKeyEmbedWeb` — phản chứng: `RunAgent` luôn cấp phát `root` mới cho từng lượt chạy, `agent.go` truyền `embed_web` qua `scope.WithEmbedWeb(ctx, ...)`, và xóa `RootKeyEmbedWeb` sẽ tạo rủi ro hạ cấp cờ `embed_web` nếu caller đặt trước.
  - `[false]` `[reject]` `locked_meta_data_filter` thiếu `dataset_ids` khi `strict_metadata_scope=false` không fail-closed — phản chứng: khớp đúng hợp đồng `REQ-02`/`SL-05` và `internal/service/metadata_filter.go:896`, đồng thời vẫn kích hoạt `hasServerFilter=true` để chặn hoàn toàn `userInput`.
  - `[false]` `[reject]` `RunAgent` truyền `versionRow.DSL` thay vì `dsl` khi `versionRow != nil` — phản chứng: `dslpkg.NormalizeForRun` không thêm khóa scope hay `dataset_ids`, `CollectDSLDatasetIDs` đọc được cả `obj.params` lẫn `params`, và đọc `versionRow.DSL` ngăn `RestoreSessionState` làm mất lock `globals` ở lượt chạy sau (đã chứng minh qua subtest 1B2).
  - `[false]` `[reject]` `root["locked_doc_ids"]` không có tiền tố kết hợp với `userInput["locked_meta_data_filter"]` khi `!ignoreUserInput` — phản chứng: không đạt tới được từ `RunAgent` (vì `PopulateRootScopeFromDSL` luôn dùng khóa `__server_*__`), và ngay cả gọi trực tiếp thì `IntersectDocScopes` chỉ thu hẹp, không nới rộng.
  - `[false]` `[reject]` `CollectDSLDatasetIDs` dùng `continue` sau `obj.params` bỏ qua `comp["params"]` — phản chứng: khớp quy ước chuẩn hóa tại `internal/agent/dsl/normalize.go:365` nơi component chuẩn chỉ có `obj.params` hoặc `params` phẳng, không có hai cấu hình lệch nhau.
  - `[low]` `[reject]` `cloneAnyValue` gọi `common.DeepCopyMap` có thể không deep-copy nested custom map type — lý do từ chối: GORM giải mã `JSONMap` qua `encoding/json` thành `map[string]any`/`[]any` chuẩn, không phát sinh nested `entity.JSONMap` trong sử dụng thực tế; tự thêm đệ quy phản xạ làm tăng phức tạp không cần thiết.

### 2026-12-30 — Review pass (follow-up pass 2, thorough)
- verdicts: 6 findings — high 0, medium 0, low 1, false 5, maybe-false 0
- findings:
  - `[false]` `[reject]` `PopulateRootScopeFromDSL` không xóa `RootKeyEmbedWeb` — carried: giữ nguyên phản chứng pass 1; `root` mới mỗi lần chạy và không được hạ cấp cờ `embed_web`.
  - `[false]` `[reject]` `locked_meta_data_filter` thiếu `dataset_ids` ở chế độ non-strict — carried: giữ nguyên phản chứng pass 1 theo `REQ-02`/`SL-05`.
  - `[false]` `[reject]` `RunAgent` dùng `versionRow.DSL` cho `PopulateRootScopeFromDSL` — carried: giữ nguyên phản chứng pass 1, chống `RestoreSessionState` xóa lock `globals`.
  - `[false]` `[reject]` `root["locked_doc_ids"]` không tiền tố khi `!ignoreUserInput` — carried: giữ nguyên phản chứng pass 1, không đạt tới qua `RunAgent` và chỉ intersect.
  - `[false]` `[reject]` `CollectDSLDatasetIDs` dùng `continue` sau `obj.params` — carried: giữ nguyên phản chứng pass 1 theo `dsl/normalize.go:365`.
  - `[low]` `[reject]` `cloneAnyValue` dùng `common.DeepCopyMap` — carried: giữ nguyên lý do pass 1; 4 patch mới kiểm tra sạch không phát sinh lỗi hồi quy hay khoảng trống kiểm chứng nào (`0` patch mới).

## Design Notes

- **Khóa dự phòng `root` & chống mất lock khi `RestoreSessionState`:** `PopulateRootScopeFromDSL` xóa toàn bộ khóa `__server_*__` cũ trên `root` trước khi deep-copy từ `dsl`, đồng thời đặt `root["__server_scope_loaded__"] = true`. Trong `RunAgent`, khi `versionRow != nil && len(versionRow.DSL) > 0`, truyền `versionRow.DSL` cho `PopulateRootScopeFromDSL` vì `dslpkg.RestoreSessionState` có thể ghi đè `dsl["globals"]` từ `existingSession.RuntimeState` ở lượt chạy sau; nhờ đó bản `release=true` luôn giữ nguyên lock bất biến của version đã publish.
- **Nhận diện `embed_web` không hạ cấp:** `scope.WithEmbedWeb(ctx, enabled)` chỉ gắn cờ khi `enabled == true` và trả nguyên `ctx` khi `false`, tránh hạ cấp ngữ cảnh `embed_web` đã gắn sẵn.
- **Thu thập `dataset_ids` từ `dsl["components"]`:** Quét cả `comp["obj"]["params"]` lẫn `comp["params"]` theo thứ tự key đã sort, đồng thời đệ quy vào `params["tools"]` (tối đa độ sâu 16) cho node `Agent`. Trong cùng một node/tool, nếu tồn tại khóa `dataset_ids` (non-nil) thì ưu tiên hoàn toàn `dataset_ids` (khớp quy ước `production_chain_fixes_test.go`), chỉ fallback `kb_ids` khi `dataset_ids` vắng mặt/nil.
- **Thin adapter `agent.go` (~13 dòng thêm mới):**
```go
func (s *AgentService) withAgentEnforcedDocScope(ctx context.Context, root, dsl map[string]any, userInput any) context.Context {
	return scope.ResolveAgentEnforcedDocScope(scope.WithEmbedWeb(ctx, ctx.Value(agentEmbedWebContextKey{}) == true), root, dsl, userInput, func(c context.Context, f map[string]any, kbs []string) []string {
		j := entity.JSONMap(f)
		return (&ChatPipelineService{MetadataSvc: NewMetadataService()}).chatMetadataDocIDs(c, &entity.Chat{MetaDataFilter: &j}, "", nil, nil, kbs)
	})
}
```
- **Chuẩn hóa sentinel & intersect với outer scope:** `ResolveAgentEnforcedDocScope` chuẩn hóa `[]string{"-999"}` (`NoMatchDocIDSentinel`) thành `[]string{}` và nếu `ctx` đầu vào đã có `common.EnforcedDocScopeFromContext(ctx)` thì luôn giao (`common.IntersectDocScopes`) thay vì ghi đè.

## Verification

**Commands:**
- `docker buildx build --progress=plain --build-arg CACHE_BUST=$(Get-Date -Format yyyyMMddHHmmss) -f "D:\PROJECTS\RagFlowMaster\.bmad-loop\cache\Dockerfile.test-dev1" "D:\PROJECTS\RagFlowMaster\.bmad-loop\runs\dev-1"` -- expected: `./build.sh --test ./internal/ext/scope/... ./internal/service/...` PASS 100%, exit code `0`.
- `git diff --numstat -- internal/service/agent.go` -- expected: số dòng thêm mới `<= 15`.

## Auto Run Result

- **Status:** built
- **Summary:** Đã cô lập hoàn toàn cơ chế khóa phạm vi tài liệu phía server cho Agent Canvas vào `internal/ext/scope/agent_scope.go` (`PopulateRootScopeFromDSL`, `CollectDSLDatasetIDs`, `WithEmbedWeb`, `IsEmbedWeb`, `ResolveAgentEnforcedDocScope`), thu gọn `internal/service/agent.go` thành thin hook `+12/-76` dòng (`<= 15` dòng thêm mới theo `INV-2`), và phủ đầy đủ `SL-01..SL-07` cùng 4 đường vào thực thi trong bộ test unit + service.
- **Files changed:**
  - `internal/ext/scope/agent_scope.go` — Gói mở rộng cô lập khóa phạm vi tài liệu server-side, fallback `dataset_ids`/`kb_ids` từ components, cờ `embed_web` không hạ cấp và cơ chế fail-closed strict mode.
  - `internal/service/agent.go` — Thin hook (`+12/-76` dòng): nạp server scope vào `root` trong `RunAgent` (ưu tiên `versionRow.DSL` khi có để chống `RestoreSessionState` xóa lock `globals`) và ủy quyền `withAgentEnforcedDocScope` sang `scope.ResolveAgentEnforcedDocScope`.
  - `internal/ext/scope/agent_scope_test.go` — Unit tests phủ `SL-01`, `SL-03`, `SL-04`, `SL-05`, `SL-06`, biến thể `globals`, typed `[]map[string]any`, numeric `strict_metadata_scope`, typed-nil `JSONMap`, malformed config và outer scope intersection.
  - `internal/service/agent_scope_lock_test.go` — Service end-to-end tests phủ `SL-02` (`NormalizeAgentInput`) và `SL-07` qua `AgentbotCompletion` (draft, `release=true`, follow-up `release=true` rỗng `RuntimeState.globals`, unlocked `embed_web`), `RunAgent` trực tiếp, resume `UserFillUp` (`__resume_data__`), strict fail-closed và `manual locked_meta_data_filter` dùng fallback `kb-1` qua `chatMetadataDocIDs`.
- **Review findings breakdown:**
  - Pass 1 (`blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`): 4 patched (`high: 0, medium: 2, low: 2`), 0 deferred, 6 rejected (`5 false`, `1 low` — đầy đủ lý do trong `## Review Triage Log`). Kích hoạt follow-up pass theo quy tắc `>= 2 medium patched`.
  - Follow-up Pass 2 (`blind-hunter`, `edge-case-hunter`, `verification-gap`, `intent-alignment`): 0 patched (`high: 0, medium: 0, low: 0`), 0 deferred, 6 carried rejected (`5 false`, `1 low`).
- **Follow-up review recommendation:** `false` (đã chạy trọn vẹn follow-up pass 2 và hội tụ với `0` patch mới; pass 1 patched: `high=0, medium=2, low=2`; pass 2 patched: `high=0, medium=0, low=0`).
- **Verification performed:**
  - `git diff --numstat -- internal/service/agent.go` -> `12 76 internal/service/agent.go` (`<= 15` dòng thêm mới, PASS).
  - Docker BuildKit CGO `ragflow-go-builder:wave6` (`Dockerfile.test-dev1`): `gofmt -l` sạch (`0` file), `./build.sh --test ./internal/ext/scope/... ./internal/service/...` PASS 100% toàn bộ 16 packages (`internal/ext/scope`, `internal/service`, `chunk`, `chunkversion`, `dataset`, `datasetartifact`, `datasetversion`, `document`, `file`, `graph`, `ingestprogress`, `nav`, `nlp`, `wikisearch`, `youcom`, cùng `deepdoc/native` & `croptest`), `go test -v ./internal/ext/scope/...` PASS, `./build.sh --test -v -run 'TestSL' ./internal/service` PASS 100%, `docker_exit=0`.
- **Residual risks:** Không có rủi ro mở trong phạm vi Story 1; Story 5 (`ticket 5`) khi chạm `internal/service/agent.go` cần giữ nguyên 2 điểm móc `scope.PopulateRootScopeFromDSL` (sau khởi tạo `root` trong `RunAgent`) và `withAgentEnforcedDocScope` trong `buildRunFunc` và chú ý ngân sách dòng thêm mới `<= 15` trên `agent.go`.
