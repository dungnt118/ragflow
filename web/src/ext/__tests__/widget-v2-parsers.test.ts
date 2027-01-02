/*
 *  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

import { MessageEventType } from '@/hooks/use-send-message';
import { ToolNarrationState } from '@/ext/widget-v2/types';
import { extractDraftCardsFromMarkdown } from '@/ext/widget-v2/utils/draft-parser';
import {
  formatQueryWithHostContext,
  parseHostContextFromUserMessage,
  sanitizeHostPageContext,
} from '@/ext/widget-v2/utils/host-context';
import {
  classifyVideoUrl,
  extractMarkdownImages,
  extractVideoCardsFromMarkdown,
  isSafeHttpUrl,
  isSafeImageSrc,
} from '@/ext/widget-v2/utils/media-classifier';
import {
  buildWidgetThemeCssVars,
  hexToRgbTriplet,
  isDarkHexColor,
  parseWidgetThemeConfig,
} from '@/ext/widget-v2/utils/theme';
import { buildToolNarrationSteps } from '@/ext/widget-v2/utils/tool-narration';

describe('Widget v2 pure utilities & parsers', () => {
  describe('host-context sanitization and round-trip', () => {
    it('strips query/hash and keeps clean Vietnamese pageTitle', () => {
      const ctx = sanitizeHostPageContext({
        pathname: '/billing/invoices?token=secret123#section-2',
        moduleKey: 'billing',
        pageTitle: 'Hóa đơn & công nợ cư dân',
      });
      expect(ctx).toEqual({
        pathname: '/billing/invoices',
        moduleKey: 'billing',
        pageTitle: 'Hóa đơn & công nợ cư dân',
      });
    });

    it('rejects JWT/Bearer/PAT strings in all fields', () => {
      const ctx = sanitizeHostPageContext({
        pathname: 'Bearer abc.def',
        moduleKey: 'eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiIxIn0.sig',
        pageTitle: 'umcp_secret_pat_123',
      });
      expect(ctx).toBeNull();
    });

    it('formats and parses host context prefix when enabled and leaves query untouched when disabled', () => {
      const ctx = {
        pathname: '/residents/cards',
        moduleKey: 'residents',
        pageTitle: 'Thẻ cư dân',
      };
      expect(formatQueryWithHostContext('Cách cấp lại thẻ?', ctx, false)).toBe(
        'Cách cấp lại thẻ?',
      );

      const formatted = formatQueryWithHostContext(
        'Cách cấp lại thẻ?',
        ctx,
        true,
      );
      expect(formatted).toBe(
        '[Trang hiện tại: Thẻ cư dân (/residents/cards)]\nCách cấp lại thẻ?',
      );
      expect(parseHostContextFromUserMessage(formatted)).toEqual({
        contextLabel: 'Thẻ cư dân',
        contextPath: '/residents/cards',
        body: 'Cách cấp lại thẻ?',
      });
    });
  });

  describe('media-classifier (Atlas Images & Range 206 Videos)', () => {
    it('classifies signed Atlas Range 206 video URLs by pathname ignoring query string', () => {
      const mp4Url =
        'https://atlas.demego.vn/api/v1/public-media/projects/p1/artifacts/guide.mp4?rev=2&sig=abc123';
      expect(classifyVideoUrl(mp4Url)).toEqual({
        isVideo: true,
        mimeType: 'video/mp4',
        isAtlas: true,
      });

      const webmUrl = 'https://cdn.example.com/demo/walkthrough.webm?v=1';
      expect(classifyVideoUrl(webmUrl)).toEqual({
        isVideo: true,
        mimeType: 'video/webm',
        isAtlas: false,
      });

      expect(
        classifyVideoUrl('https://atlas.demego.vn/docs/guide.html?file=a.mp4')
          .isVideo,
      ).toBe(false);
    });

    it('extracts unique markdown & HTML images while skipping code fences, videos, and unsafe URLs', () => {
      const md = [
        'Hướng dẫn:',
        '![Bước 1](https://atlas.demego.vn/api/v1/public-media/projects/p1/artifacts/step1.png?rev=1&sig=aaa)',
        '![Bước 1 lặp](https://atlas.demego.vn/api/v1/public-media/projects/p1/artifacts/step1.png?rev=1&sig=aaa)',
        '<img src="https://atlas.demego.vn/api/v1/public-media/projects/p1/artifacts/step2.jpg?rev=1&sig=bbb" alt="Bước 2" />',
        '```md',
        '![Ignore in code](https://example.com/ignore.png)',
        '```',
        '![XSS](javascript:alert(1))',
        '[▶ Video hướng dẫn](https://atlas.demego.vn/api/v1/public-media/projects/p1/artifacts/guide.mp4?rev=2&sig=ccc)',
      ].join('\n\n');

      const images = extractMarkdownImages(md);
      expect(images).toHaveLength(2);
      expect(images[0].alt).toBe('Bước 1');
      expect(images[0].isAtlas).toBe(true);
      expect(images[1].alt).toBe('Bước 2');

      const videos = extractVideoCardsFromMarkdown(md);
      expect(videos).toEqual([
        {
          src: 'https://atlas.demego.vn/api/v1/public-media/projects/p1/artifacts/guide.mp4?rev=2&sig=ccc',
          title: 'Video hướng dẫn',
          mimeType: 'video/mp4',
          isAtlas: true,
        },
      ]);

      expect(isSafeHttpUrl('javascript:alert(1)')).toBe(false);
      expect(isSafeImageSrc('data:text/html;base64,PHNjcmlwdD4=')).toBe(false);
      expect(isSafeImageSrc('data:image/png;base64,AAAA')).toBe(true);
    });
  });

  describe('draft-parser (QLTN User-MCP Draft Cards)', () => {
    it('extracts structured fenced draft blocks and strips raw JSON fence', () => {
      const md = [
        'Tôi đã tạo bản nháp điều chỉnh phí gửi xe:',
        '```qltn-draft',
        JSON.stringify({
          draftId: 'drf_ml_001',
          toolName: 'plugin.billing.adjust_fee',
          title: 'Điều chỉnh phí gửi xe căn A-1205',
          summary: 'Giảm 50% phí xe máy tháng 01/2027',
          regcode: 'MULBERRYLANE',
          details: { apartment: 'A-1205', amount: '60.000đ' },
        }),
        '```',
        'Vui lòng kiểm tra trước khi xác nhận.',
      ].join('\n');

      const { drafts, cleanedMarkdown } = extractDraftCardsFromMarkdown(md);
      expect(drafts).toHaveLength(1);
      expect(drafts[0]).toMatchObject({
        draftId: 'drf_ml_001',
        toolName: 'plugin.billing.adjust_fee',
        regcode: 'MULBERRYLANE',
        details: [
          { key: 'apartment', value: 'A-1205' },
          { key: 'amount', value: '60.000đ' },
        ],
      });
      expect(cleanedMarkdown).not.toContain('```qltn-draft');
      expect(cleanedMarkdown).toContain(
        'Vui lòng kiểm tra trước khi xác nhận.',
      );
    });

    it('extracts inline confirm URLs and draftId markers with deduplication', () => {
      const md =
        'Xác nhận tại /api/user-mcp/drafts/drf_url_42/confirm?regcode=T01 hoặc xem mã draftId: `drf_url_42` và Mã bản nháp: drf_txt_99.';
      const { drafts } = extractDraftCardsFromMarkdown(md);
      expect(drafts.map((d) => d.draftId)).toEqual([
        'drf_url_42',
        'drf_txt_99',
      ]);
      expect(drafts[0].regcode).toBe('T01');
    });

    it('rejects malformed draft identifiers containing slashes or scripts', () => {
      const md = '```json\n{"draftId":"../evil/<script>"}\n```';
      const { drafts, cleanedMarkdown } = extractDraftCardsFromMarkdown(md);
      expect(drafts).toEqual([]);
      expect(cleanedMarkdown).toContain('```json');
    });
  });

  describe('tool-narration and theme parsing', () => {
    it('maps SSE node events into Vietnamese narration steps', () => {
      const steps = buildToolNarrationSteps([
        {
          event: MessageEventType.NodeStarted,
          message_id: 'm1',
          session_id: 's1',
          created_at: 1,
          task_id: 't1',
          data: {
            component_id: 'n-kb',
            component_name: 'search_my_dateset',
            component_type: 'Retrieval',
            inputs: {},
            outputs: {},
            error: null,
            elapsed_time: 0,
            created_at: 1,
            thoughts: '',
          },
        },
        {
          event: MessageEventType.NodeFinished,
          message_id: 'm1',
          session_id: 's1',
          created_at: 2,
          task_id: 't1',
          data: {
            component_id: 'n-kb',
            component_name: 'search_my_dateset',
            component_type: 'Retrieval',
            inputs: {},
            outputs: {},
            error: null,
            elapsed_time: 0.42,
            created_at: 2,
            thoughts: '',
          },
        },
      ]);

      expect(steps).toEqual([
        {
          id: 'n-kb',
          label: 'Tra cứu kho tri thức',
          toolName: 'search_my_dateset',
          state: ToolNarrationState.Completed,
          elapsedMs: 420,
        },
      ]);
    });

    it('parses theme config safely and rejects javascript footer links', () => {
      const theme = parseWidgetThemeConfig(
        '?mode=window&widget_accent_color=%231677ff&widget_footer_link=javascript:alert(1)&streaming=false',
      );
      expect(theme.mode).toBe('window');
      expect(theme.widgetAccentColor).toBe('#1677ff');
      expect(theme.widgetFooterLink).toBeUndefined();
      expect(theme.enableStreaming).toBe(false);
    });

    it('derives scoped RGB triplets and light/dark contrast tokens from widget background', () => {
      expect(isDarkHexColor('#ffffff')).toBe(false);
      expect(isDarkHexColor('#0f172a')).toBe(true);
      expect(hexToRgbTriplet('#111827')).toBe('17 24 39');
      expect(hexToRgbTriplet('#2563eb')).toBe('37 99 235');

      const lightTheme = parseWidgetThemeConfig(
        '?widget_background_color=%23ffffff&widget_text_color=%23111827&widget_accent_color=%232563eb',
      );
      const vars = buildWidgetThemeCssVars(lightTheme);
      expect(vars['--bg-base']).toBe('#ffffff');
      expect(vars['--bg-card']).toBe('#f8fafc');
      expect(vars['--text-primary']).toBe('17 24 39');
      expect(vars['--accent-primary']).toBe('37 99 235');
      expect(vars['--border-default']).toBe('#e2e8f0');

      const darkTheme = parseWidgetThemeConfig(
        '?widget_background_color=%230f172a&widget_text_color=%23f8fafc',
      );
      const darkVars = buildWidgetThemeCssVars(darkTheme);
      expect(darkVars['--bg-card']).toBe('#1e293b');
      expect(darkVars['--text-primary']).toBe('248 250 252');
    });
  });
});
