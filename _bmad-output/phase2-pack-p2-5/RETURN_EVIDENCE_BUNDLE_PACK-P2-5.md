# Return Evidence Bundle — `PACK-P2-5`: RagFlowMaster Widget v2 (RFX-2 Vòng 0)

- **Gói triển khai:** `PACK-P2-5` (`AI-118` · RAID `D18 = OK` · `CONTRACT-04 v1.0.0` · `RFX-2 Vòng 0`)
- **Kho mã nguồn:** `d:\PROJECTS\RagFlowMaster`
- **Nhánh làm việc:** `feat/pack-p2-5-widget-v2-ring0` (tách từ `feat/pack-p2-4-t0-cache-stabilize @ bb948a99b`)
- **Tag rollback Git:** `pre-pack-p2-5-20270102` (`bb948a99b`)
- **Commit mã nguồn:**
  - `d2c3fac42` — `feat(ext/widget-v2): implement RFX-2 Ring-0 Widget v2 with Mermaid, Lightbox, Video Range 206, Draft Confirm, and Host Context`
  - `d06d9207d` — `fix(ext/widget-v2): scope light/dark CSS theme tokens and portal lightbox and mermaid modals`
- **Phiên bản đang chạy (`https://faq.demego.vn` Stack `#110`, Endpoint `#3`):** `v1.1.0-custom-wave5-108-gd06d9207d`
- **Chunk Widget v2 trên Production:** `/ragflow/web/dist/chunk/js/index-BvtsbFlr.js`
- **Image Production đã push & deploy:**
  - `dungnt118/freepbx:ragflow-pack-p2-5-d06d9207d`
  - `dungnt118/freepbx:ragflow`
  - Manifest Digest: `sha256:512561335d2bbc1990bc20f16dd2e722188db3bd35b6d7375612fd04f7134536`
  - Config Image ID: `sha256:6cdc484c7d50c319b563657c88f87e8f4001101256759c65951120a2a3606f0c`
- **Trạng thái Governance (`G2-INV-04` / `NO SELF-SIGN-OFF`):**
  - `0` chỉnh sửa trong `e:\HEADLESS_CORE_2025\AIGateway-Codinator\`.
  - `0` thao tác đóng/cập nhật task trên BO-Demego (chờ Control Brain thẩm định độc lập).

---

## 1. Kiểm Chứng Bất Biến Thép (`RFX-2 Vòng 0`, PA 2 `postMessage`, An Ninh)

| Bất biến | Tiêu chuẩn | Kết quả đo thực tế | Trạng thái |
|---|---|---|---|
| Cô lập `web/src/ext/widget-v2/` | Toàn bộ code Widget v2 nằm trong `web/src/ext/widget-v2/`, test trong `web/src/ext/__tests__/` | `24` file mới hoàn toàn dưới `web/src/ext/` (`20` file code + `4` file test) | **PASS** |
| `0` sửa widget cũ | `0` diff trên `web/src/components/floating-chat-widget.tsx` | `git diff --stat pre-pack-p2-5-20270102..HEAD -- web/src/components/floating-chat-widget.tsx` rỗng (`0` thay đổi) | **PASS** |
| Thin-seam lõi ≤ 3 dòng | Chỉ chuyển điểm vào route `/chats/widget` | `web/src/pages/next-chats/widget/index.tsx`: đúng `+2/-2` dòng (`import { WidgetV2Entry }` & `<WidgetV2Entry />`) | **PASS** |
| `ext-seam-boundary` & `pack1b-contract-parity` | Không vi phạm ranh giới import & giữ parity hợp đồng PA 2 | `npx jest src/ext/__tests__ --no-cache`: `12/12` suites, `57/57` tests **PASS** | **PASS** |
| `RFX-02 = 0` | `0` file custom trong `internal/migration/v000*.go`; `0` trùng ID | `RFX-02 custom slot violations : 0` (`Zero migration ID collisions`) | **PASS** |
| Bảo toàn 100% PA 2 `postMessage` | Đủ 8 sự kiện PA 2 + `DEMEPRO_WIDGET_HOST_CONTEXT`, strict origin pinning qua `@/ext/origin-matcher` | Handshake live `WIDGET_UNREAD_COUNT` → `WIDGET_READY` → `RAGFLOW_WIDGET_AUTH_READY` → `RAGFLOW_WIDGET_AUTH_ACK`; `CONFIRM_DRAFT` / `CONFIRM_DRAFT_RESULT` khớp `DraftIdPattern` | **PASS** |
| Không lộ MCP JWT & An ninh Prod | `0` JWT trong URL / `localStorage` / `sessionStorage`; `ALLOW_ANY_HOST=0` | `jwt_in_url: false`, `jwt_in_localstorage: false`, `localStorageKeys: ["lng", "ragflow-ui-theme"]`, `ALLOW_ANY_HOST=0`, `strict_origin_check`: `evil -> 403`, `sandbox -> 200` | **PASS** |
| Hygiene secrets | Không in/commit PAT, token, `beta_token`, thông tin `portainer.env` | Đã kiểm báo cáo JSON & toàn bộ file trong `_bmad-output/phase2-pack-p2-5/` — `0` secret | **PASS** |

### Thin-Seam Duy Nhất Ngoài `web/src/ext/` (`web/src/pages/next-chats/widget/index.tsx`)

```diff
-import FloatingChatWidget from '@/components/floating-chat-widget';
+import { WidgetV2Entry } from '@/ext/widget-v2';
...
-      <FloatingChatWidget />
+      <WidgetV2Entry />
```

---

## 2. Danh Sách Thay Đổi & Kết Quả `audit_upstream_delta.ps1 -SkipFetch`

### 2.1. `git diff --stat pre-pack-p2-5-20270102..d06d9207d`

```text
25 files changed, 6476 insertions(+), 2 deletions(-)
```

- **Module mới trong `web/src/ext/widget-v2/` (20 files):**
  - Entry & Types & Styles: `index.tsx`, `types.ts`, `widget-v2.module.less`
  - Utils: `utils/theme.ts`, `utils/host-context.ts`, `utils/media-classifier.ts`, `utils/draft-parser.ts`, `utils/tool-narration.ts`
  - Hooks: `hooks/use-widget-v2-host-bridge.ts`, `hooks/use-widget-v2-sounds.ts`
  - Components: `mermaid-diagram.tsx`, `atlas-image-gallery.tsx`, `atlas-video-card.tsx`, `draft-confirm-card.tsx`, `tool-narration-bar.tsx`, `widget-v2-markdown.tsx`, `widget-header.tsx`, `host-context-banner.tsx`, `widget-composer.tsx`, `widget-v2-shell.tsx`
- **Unit & Integration Tests mới trong `web/src/ext/__tests__/` (4 files):**
  - `widget-v2-boundary.test.ts`
  - `widget-v2-parsers.test.ts`
  - `widget-v2-host-bridge.test.tsx`
  - `widget-v2-components.test.tsx`
- **File lõi duy nhất sửa:** `web/src/pages/next-chats/widget/index.tsx` (`+2/-2`).

### 2.2. `audit_upstream_delta.ps1 -SkipFetch` (tại `d06d9207d`)

- `Target: upstream/main @ 3ddb91079` | `Merge-Base: 43ee1ef65` | `Upstream +779 | Fork +193 | Upstream Reverts: 5`
- **`RFX-02 custom slot violations : 0`** (`Zero migration ID collisions`)
- `Total custom files : 801 (Added: 266 | Modified Core: 535)`
- **`Invasive Ratio : 66.8%`** (giảm từ `68.8%` tại baseline `bb948a99b`)
- **`Core spine files modified > 15 lines : 283`** (giữ nguyên, không tăng thêm file nào)

---

## 3. Quality Gates (Trên Commit Cuối `d06d9207d`)

| Lệnh kiểm tra | Kết quả | Ghi chú |
|---|---|---|
| `npx oxfmt --check` | **PASS (exit 0)** | Định dạng sạch |
| `npx oxlint src/ext/widget-v2 src/ext/__tests__ src/pages/next-chats/widget` | **PASS (0 errors)** | `12` warnings react-compiler |
| `npm run type-check` (`tsc --noEmit`) | **PASS (exit 0)** | 0 lỗi kiểu dữ liệu |
| `npx jest src/ext/__tests__ --no-cache` | **PASS (`12/12` suites, `57/57` tests)** | Gồm `ext-seam-boundary`, `pack1b-contract-parity`, `use-send-shared-message.integration`, và 4 bộ `widget-v2-*` |
| `npm run test` (Full Jest) | **PASS (`323/323` suites, `2216/2216` tests, exit 0)** | Có lỗi có sẵn từ istanbul HTML report khi ghi `<define:import.meta.env>.html`, không làm fail Jest |
| `NODE_OPTIONS=--max-old-space-size=8192 npm run build` | **PASS (exit 0, `58.36s`)** | Vite production build sạch |
| `audit_upstream_delta.ps1 -SkipFetch` | **PASS (`RFX-02 = 0`, `Invasive 66.8%`)** | Không vi phạm ranh giới |

---

## 4. Production Deploy & Health Check (`https://faq.demego.vn`, Stack `#110`)

- **Deploy:** Portainer Stack `#110` (Endpoint `#3`) cập nhật sang `dungnt118/freepbx:ragflow-pack-p2-5-d06d9207d` → `STACK_UPDATE_OK Id=110 Status=1`.
- **Container & Env:** `CONTAINER_STATE=running`, `IMAGE=sha256:6cdc484c7d50c319b563657c88f87e8f4001101256759c65951120a2a3606f0c`, `ALLOW_ANY_HOST=0`, `/ragflow/VERSION=v1.1.0-custom-wave5-108-gd06d9207d`.
- **Healthcheck:** `GET https://faq.demego.vn/api/v1/system/healthz` → **`HTTP 200`**:
  ```json
  {"db":"ok","redis":"ok","doc_engine":"ok","storage":"ok","message_queue":"ok","status":"ok"}
  ```
- **Strict Origin Check:**
  - `Origin: https://evil.example.com` → **`HTTP 403`**
  - `Origin: https://mulberrylane.sandbox.demego.vn` → **`HTTP 200`**
- **Lưu ý phiên bản trước:** Bản deploy đầu `d2c3fac42` đã được thay thế bởi `d06d9207d` sau bước kiểm tra ảnh chụp màn hình để cô lập CSS token sáng/tối (`buildWidgetThemeCssVars`) và portal modal (`AtlasImageLightbox` & `MermaidDiagram` fullscreen) lên `document.body` với `z-[9999]`.

### Backup & Rollback Artifacts

| Hạng mục | Đường dẫn / Tag | Ghi chú |
|---|---|---|
| Git Rollback Tag | `pre-pack-p2-5-20270102` | Trỏ tới `bb948a99b` |
| Prod Host Rollback Docker Tag (Endpoint `#3`) | `dungnt118/freepbx:ragflow-rollback-pre-pack-p2-5-20270102` | Pre-deploy `ImageID=sha256:e80cee66c7b7bc4905bb5d592dc5a448931a831240325fcd05fad490048cd2a0` |
| Backup Stack `#110` YAML | `backups/portainer-stack-110-pre-pack-p2-5-20270102-clean.yaml` (và `...-171506.yaml`) | `DIFF_LINES=0` so với bản pre-pack-p2-4 (`LIVE_LEN=9397`), UTF-8 không BOM, giữ local (không commit) |

**Quy trình Rollback tức thì (0 thay đổi schema DB):** Đổi image service `ragflow` trong Portainer Stack `#110` về `dungnt118/freepbx:ragflow-rollback-pre-pack-p2-5-20270102` và redeploy stack.

---

## 5. Kiểm Chứng Playwright Thực Tế Trên `https://mulberrylane.sandbox.demego.vn`

Báo cáo máy đọc chi tiết: [`playwright-verification-report.json`](./playwright-verification-report.json)

### 5.1. Công Bố Minh Bạch Về Ngữ Cảnh Kiểm Thử

1. **Trạng thái `env.js` của `PACK-P2-1B` trên Sandbox:** Tại thời điểm kiểm chứng, `GET https://mulberrylane.sandbox.demego.vn/env.js` trả `HTTP 200` nhưng chưa bật cờ `ai_chat_widget` (`PACK-P2-1B` chạy song song chưa rollout ra Sandbox). Playwright đã mở đúng origin `https://mulberrylane.sandbox.demego.vn` và gắn trực tiếp iframe Production `https://faq.demego.vn/chats/widget?shared_id=dcfab15b42b541fa95208b73822acc01&from=agent&mode=window&locale=vi&release=true&auth=<beta_token>` (đọc read-only từ `INFRA-DEMEGO`, không in/lưu token) trong container tương đương `.dp-ai-chat-panel`.
2. **Kiểm chứng Rich Cards trên bundle Production thật:**
   - **Luồng Live Agent (`dcfab15b...`):** Chạy thật 100% — nhận `DEMEPRO_WIDGET_HOST_CONTEXT`, handshake PA 2, thấy nút Stop khi stream, Reset hoạt động. Câu hỏi *"Thời gian làm việc của BQL tòa nhà là khi nào?"* nhận phản hồi backend `"Token budget exceeded (76797/64000 tokens). Execution stopped safely."` kèm thanh narration `"Hoàn tất 2 bước (2 lỗi)"` (ngoài phạm vi `PACK-P2-5`, ghi nhận để Control Brain theo dõi cùng `PACK-P2-1A` / tối ưu token budget).
   - **Luồng Rich Cards (Mermaid, Lightbox, Video Range 206, Draft Confirm):** Do Agent live dừng bởi token budget, Playwright bơm SSE xác định + video H.264 MP4 faststart thật (`2,858` bytes) phục vụ qua `HTTP 206 Partial Content` trực tiếp vào bundle Widget v2 đang chạy trên `https://faq.demego.vn` để kiểm chứng hiển thị, tương tác, và `postMessage` thực tế.

### 5.2. Kết Quả Kiểm Tra Desktop (`1440px`) & Mobile (`390x844`)

| Hạng mục | Kết quả đo thực tế | Trạng thái |
|---|---|---|
| `iframe_loaded` | `true` (từ `https://faq.demego.vn` nhúng trong `https://mulberrylane.sandbox.demego.vn`) | **PASS** |
| Handshake PA 2 | `WIDGET_UNREAD_COUNT` → `WIDGET_READY` → `RAGFLOW_WIDGET_AUTH_READY` → `RAGFLOW_WIDGET_AUTH_ACK` | **PASS** |
| `DEMEPRO_WIDGET_HOST_CONTEXT` | Hiển thị banner: `"Đang xem: Hóa đơn & công nợ Mulberry Lane"` | **PASS** |
| Stop / Reset / Upload | `stop_button_seen_during_stream: true`, `reset_clicked: true`, 3 nút `44x44` px | **PASS** |
| Mermaid Diagram | Render SVG sắc nét, zoom kiểm chứng `100% -> 125% -> 100%` | **PASS** |
| Atlas Image Carousel & Lightbox | Render `1 / 2`, Lightbox portal lên `document.body` phủ trọn phía trên `WidgetHeader` | **PASS** |
| Atlas Video Range `206` | Render thẻ `<video controls>` phát được thật (`atlas_video_ready_state: 4`) | **PASS** |
| Draft Confirm 1 chạm | Bắn `RAGFLOW_WIDGET_CONFIRM_DRAFT` (`draftId: "drf_ml_pilot_001"`, `regcode: "MULBERRYLANE"`) đúng origin; chuyển sang `"Đã xác nhận thành công"` khi nhận `RAGFLOW_WIDGET_CONFIRM_DRAFT_RESULT { ok: true }` | **PASS** |
| Desktop `1440px` layout | `scrollWidth=408 / clientWidth=408`, `hasHorizontalOverflow: false`, `textareaFontSize: "16px"` | **PASS** |
| Mobile `390x844` layout | `html/body/shell/msg scrollWidth=372 === clientWidth=372`, `hasHorizontalOverflow: false`, `textareaFontSize: "16px"`, touch target `reset/upload/send` = `44x44`, `draft-confirm-btn` = `275x44` | **PASS** |

*Ghi chú thẩm mỹ nhỏ (không chặn nghiệm thu):* Trên drawer hẹp `410px` (ảnh `02`), thanh toolbar Mermaid có 7 nút `44px` nên icon fullscreen xuống hàng thứ 2 và nhãn SVG ở mức zoom `100%` hơi nhỏ nhưng vẫn đọc rõ, không tràn ngang, zoom/fullscreen hoạt động bình thường.

### 5.3. Ảnh Chụp Thực Tế (Đã Xác Minh Bằng Mắt Trên `d06d9207d`)

| STT | File | Nội dung đã xác minh |
|---|---|---|
| 01 | [`01-desktop-1440-live-mulberrylane.png`](./screenshots/01-desktop-1440-live-mulberrylane.png) | Desktop `1440px` live trên `mulberrylane.sandbox.demego.vn`: giao diện sáng sắc nét, banner Host Context, badge MCP, context pill trong user bubble, live narration bar, nút Upload/Send/Reset `44px`. |
| 02 | [`02-desktop-1440-mermaid-carousel.png`](./screenshots/02-desktop-1440-mermaid-carousel.png) | Desktop `1440px`: Mermaid SVG light-mode + thanh công cụ zoom/reset/source/copy/fullscreen + Atlas Image Carousel (`1 / 2`, tương phản cao). |
| 03 | [`03-desktop-1440-video206-draft.png`](./screenshots/03-desktop-1440-video206-draft.png) | Desktop `1440px`: thẻ Video Range `206` phát được (`0:00 / 0:02`) + thẻ `DraftConfirmCard` trạng thái đã xác nhận màu xanh (`Đã xác nhận thành công`). |
| 04 | [`04-desktop-1440-atlas-lightbox.png`](./screenshots/04-desktop-1440-atlas-lightbox.png) | Desktop `1440px`: `AtlasImageLightbox` portal toàn màn hình với nền tối đặc che trọn `WidgetHeader` và `WidgetComposer`, nút Prev/Next/Zoom/Close rõ nét. |
| 05 | [`05-mobile-390-widget-v2.png`](./screenshots/05-mobile-390-widget-v2.png) | Mobile `390x844`: drawer sạch, chữ tiếng Việt rõ, Host Context banner đọc tốt, `0` tràn ngang, nút Upload/Send/Reset `44px`. |
| 06 | [`06-mobile-390-rich-cards.png`](./screenshots/06-mobile-390-rich-cards.png) | Mobile `390x844`: thẻ Video Range `206` + `DraftConfirmCard` nút xác nhận full-width `44px`, `0` tràn ngang. |

---

## 6. Ghi Nhận Ngoài Phạm Vi Để Control Brain Theo Dõi

1. **`PACK-P2-1B` (`env.js` Sandbox):** Chờ rollout cờ `ai_chat_widget` lên `https://mulberrylane.sandbox.demego.vn/env.js` để thực hiện kiểm chứng E2E tự động tải widget qua shell CMS mặc định.
2. **Agent Production `dcfab15b...` token budget (`76797/64000`):** Câu hỏi live trên `faq.demego.vn` đã chạm trần `token_budget = 64000` và dừng an toàn; cần Control Brain đánh giá cùng `PACK-P2-1A` / tối ưu nén context.
3. **Jest istanbul coverage HTML report:** Lỗi có sẵn `ENOENT ... <define:import.meta.env>.html` khi xuất báo cáo coverage HTML; không ảnh hưởng kết quả test (`323/323` suites, `2216/2216` tests PASS, exit `0`).
