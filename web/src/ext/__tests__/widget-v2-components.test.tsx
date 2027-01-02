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

import {
  AtlasImageCarousel,
  AtlasImageLightbox,
} from '@/ext/widget-v2/components/atlas-image-gallery';
import { AtlasVideoCard } from '@/ext/widget-v2/components/atlas-video-card';
import { DraftConfirmCard } from '@/ext/widget-v2/components/draft-confirm-card';
import { HostContextBanner } from '@/ext/widget-v2/components/host-context-banner';
import { MermaidDiagram } from '@/ext/widget-v2/components/mermaid-diagram';
import { WidgetComposer } from '@/ext/widget-v2/components/widget-composer';
import { WidgetHeader } from '@/ext/widget-v2/components/widget-header';
import { DraftConfirmStatus } from '@/ext/widget-v2/types';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { useState } from 'react';

type MermaidApiLike =
  import('@/ext/widget-v2/components/mermaid-diagram').MermaidApiLike;

jest.mock('@/components/theme-provider', () => ({
  useIsDarkTheme: () => false,
}));

jest.mock('@/components/image', () => ({
  __esModule: true,
  default: () => null,
  useDocumentImageUrl: () => '',
}));

describe('Widget v2 UI components', () => {
  it('renders MermaidDiagram SVG, supports zoom/reset, source toggle, fullscreen, and error fallback', async () => {
    const fakeMermaid: MermaidApiLike = {
      initialize: jest.fn(),
      render: jest.fn(async () => ({
        svg: '<svg data-testid="mock-mermaid-svg"><text>Flow</text></svg>',
      })),
    };

    render(
      <MermaidDiagram
        source={'flowchart TD\n  A[Start] --> B[End]'}
        loadMermaid={async () => fakeMermaid}
      />,
    );

    await waitFor(() => {
      expect(screen.getByTestId('mock-mermaid-svg')).toBeInTheDocument();
    });
    expect(screen.getByTestId('mermaid-zoom-readout')).toHaveTextContent(
      '100%',
    );

    fireEvent.click(screen.getByLabelText('Phóng to sơ đồ'));
    expect(screen.getByTestId('mermaid-zoom-readout')).toHaveTextContent(
      '125%',
    );

    fireEvent.click(screen.getByLabelText('Đặt lại tỷ lệ sơ đồ'));
    expect(screen.getByTestId('mermaid-zoom-readout')).toHaveTextContent(
      '100%',
    );

    fireEvent.click(screen.getByLabelText('Mở rộng sơ đồ'));
    expect(screen.getByTestId('mermaid-fullscreen-modal')).toBeInTheDocument();
    fireEvent.keyDown(window, { key: 'Escape' });
    expect(
      screen.queryByTestId('mermaid-fullscreen-modal'),
    ).not.toBeInTheDocument();

    fireEvent.click(screen.getByLabelText('Xem mã nguồn Mermaid'));
    expect(screen.getByText(/flowchart TD/)).toBeInTheDocument();

    const failingMermaid: MermaidApiLike = {
      initialize: jest.fn(),
      render: jest.fn(async () => {
        throw new Error('Syntax error');
      }),
    };
    render(
      <MermaidDiagram
        source="bad diagram"
        loadMermaid={async () => failingMermaid}
      />,
    );
    await waitFor(() => {
      expect(screen.getByTestId('mermaid-error')).toBeInTheDocument();
    });
  });

  it('renders AtlasImageCarousel & AtlasImageLightbox with prev/next navigation and Escape close', () => {
    const images = [
      {
        src: 'https://atlas.demego.vn/api/v1/public-media/projects/p1/artifacts/1.png?rev=1&sig=a',
        alt: 'Ảnh 1',
        isAtlas: true,
      },
      {
        src: 'https://atlas.demego.vn/api/v1/public-media/projects/p1/artifacts/2.png?rev=1&sig=b',
        alt: 'Ảnh 2',
        isAtlas: true,
      },
    ];

    const Harness = () => {
      const [open, setOpen] = useState(false);
      const [idx, setIdx] = useState(0);
      return (
        <>
          <AtlasImageCarousel
            images={images}
            onOpenLightbox={(nextIdx) => {
              setIdx(nextIdx);
              setOpen(true);
            }}
          />
          <AtlasImageLightbox
            images={images}
            initialIndex={idx}
            open={open}
            onClose={() => setOpen(false)}
          />
        </>
      );
    };

    render(<Harness />);
    expect(screen.getByTestId('atlas-carousel-counter')).toHaveTextContent(
      '1 / 2',
    );
    fireEvent.click(screen.getByTestId('atlas-image-trigger-0'));
    expect(screen.getByTestId('atlas-image-lightbox')).toBeInTheDocument();
    fireEvent.click(screen.getByTestId('lightbox-next-btn'));
    expect(screen.getByText(/2 \/ 2/)).toBeInTheDocument();
    fireEvent.keyDown(window, { key: 'Escape' });
    expect(
      screen.queryByTestId('atlas-image-lightbox'),
    ).not.toBeInTheDocument();
  });

  it('renders AtlasVideoCard for signed Range 206 URL and shows retry fallback on error', () => {
    const videoUrl =
      'https://atlas.demego.vn/api/v1/public-media/projects/p1/artifacts/guide.mp4?rev=2&sig=abc';
    render(
      <AtlasVideoCard
        video={{
          src: videoUrl,
          title: 'Hướng dẫn chốt chỉ số nước',
          mimeType: 'video/mp4',
          isAtlas: true,
        }}
      />,
    );

    const videoEl = screen.getByTestId('atlas-video-player');
    expect(videoEl).toHaveAttribute('preload', 'metadata');
    expect(videoEl).toHaveAttribute('playsinline');
    expect(videoEl.querySelector('source')).toHaveAttribute(
      'type',
      'video/mp4',
    );

    fireEvent.error(videoEl);
    expect(screen.getByTestId('atlas-video-error')).toBeInTheDocument();
    fireEvent.click(screen.getByTestId('atlas-video-retry'));
    expect(screen.getByTestId('atlas-video-player')).toBeInTheDocument();
  });

  it('renders DraftConfirmCard states and triggers 1-tap callback without double-firing', () => {
    const onConfirm = jest.fn();
    const draft = {
      draftId: 'drf_ml_007',
      title: 'Tạo thông báo bảo trì thang máy',
      toolName: 'plugin.ops.create_notice',
      summary: 'Gửi thông báo tới block A',
      regcode: 'MULBERRYLANE',
      details: [{ key: 'block', value: 'A' }],
    };

    const { rerender } = render(
      <DraftConfirmCard draft={draft} onConfirm={onConfirm} />,
    );
    fireEvent.click(screen.getByTestId('draft-confirm-btn-drf_ml_007'));
    expect(onConfirm).toHaveBeenCalledWith('drf_ml_007', 'MULBERRYLANE');

    rerender(
      <DraftConfirmCard
        draft={draft}
        confirmState={{
          status: DraftConfirmStatus.Confirming,
          message: 'Đang chờ xác nhận...',
        }}
        onConfirm={onConfirm}
      />,
    );
    expect(screen.getByTestId('draft-confirm-btn-drf_ml_007')).toBeDisabled();

    rerender(
      <DraftConfirmCard
        draft={draft}
        confirmState={{
          status: DraftConfirmStatus.Confirmed,
          message: 'Đã xác nhận bản nháp thành công.',
        }}
        onConfirm={onConfirm}
      />,
    );
    expect(
      screen.getByTestId('draft-confirm-btn-drf_ml_007'),
    ).toHaveTextContent('Đã xác nhận thành công');
  });

  it('renders WidgetHeader Reset, HostContextBanner toggle, and WidgetComposer Stop/Upload actions', () => {
    const onReset = jest.fn();
    const onStop = jest.fn();
    const onSend = jest.fn();
    const onToggle = jest.fn();
    const onDismiss = jest.fn();
    const onSelectFiles = jest.fn();

    const { rerender } = render(
      <>
        <WidgetHeader
          title="Trợ lý AI DemePro"
          subtitle="Phản hồi tức thì"
          accentColor="#1677ff"
          accentColorStrong="#0958d9"
          headerTextColor="#ffffff"
          isFromAgent
          hasDynamicAuth
          showManualAuthControl={false}
          onReset={onReset}
        />
        <HostContextBanner
          context={{
            pathname: '/fees',
            moduleKey: 'fees',
            pageTitle: 'Bảng kê phí dịch vụ',
          }}
          enabled
          onToggle={onToggle}
          onDismiss={onDismiss}
        />
        <WidgetComposer
          value="Xin chào"
          placeholder="Nhập câu hỏi..."
          accentColor="#1677ff"
          textColor="#111827"
          backgroundColor="#ffffff"
          footerTextColor="#111827"
          disabled={false}
          sendLoading
          allowUpload
          isUploading={false}
          attachments={[]}
          onChange={jest.fn()}
          onKeyDown={jest.fn()}
          onSend={onSend}
          onStop={onStop}
          onSelectFiles={onSelectFiles}
          onRemoveAttachment={jest.fn()}
        />
      </>,
    );

    expect(screen.getByTestId('widget-v2-mcp-badge')).toHaveTextContent('MCP');
    fireEvent.click(screen.getByTestId('widget-v2-reset-btn'));
    expect(onReset).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByTestId('host-context-toggle'));
    expect(onToggle).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByTestId('widget-v2-stop-btn'));
    expect(onStop).toHaveBeenCalledTimes(1);

    rerender(
      <WidgetComposer
        value="Xin chào"
        placeholder="Nhập câu hỏi..."
        accentColor="#1677ff"
        textColor="#111827"
        backgroundColor="#ffffff"
        footerTextColor="#111827"
        disabled={false}
        sendLoading={false}
        allowUpload
        isUploading={false}
        attachments={[]}
        onChange={jest.fn()}
        onKeyDown={jest.fn()}
        onSend={onSend}
        onStop={onStop}
        onSelectFiles={onSelectFiles}
        onRemoveAttachment={jest.fn()}
      />,
    );
    fireEvent.click(screen.getByTestId('widget-v2-send-btn'));
    expect(onSend).toHaveBeenCalledTimes(1);
    const file = new File(['abc'], 'hoa-don.png', { type: 'image/png' });
    fireEvent.change(screen.getByTestId('widget-v2-file-input'), {
      target: { files: [file] },
    });
    expect(onSelectFiles).toHaveBeenCalledWith([file]);
  });
});
