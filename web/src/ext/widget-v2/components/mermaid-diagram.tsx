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

import { useIsDarkTheme } from '@/components/theme-provider';
import { cn } from '@/lib/utils';
import DOMPurify from 'dompurify';
import {
  Check,
  Code2,
  Copy,
  Maximize2,
  Minimize2,
  RotateCcw,
  ZoomIn,
  ZoomOut,
} from 'lucide-react';
import React, { useCallback, useEffect, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import styles from '../widget-v2.module.less';

export interface MermaidApiLike {
  initialize: (config: Record<string, unknown>) => void;
  render: (id: string, text: string) => Promise<{ svg: string }>;
}

export interface MermaidDiagramProps {
  source: string;
  isStreaming?: boolean;
  isDarkTheme?: boolean;
  loadMermaid?: () => Promise<MermaidApiLike>;
}

const MinZoom = 0.5;
const MaxZoom = 3;
const ZoomStep = 0.25;

let mermaidRenderQueue: Promise<void> = Promise.resolve();
let mermaidSeq = 0;

function enqueueMermaidRender(task: () => Promise<void>): Promise<void> {
  const next = mermaidRenderQueue.then(task, task);
  mermaidRenderQueue = next.then(
    () => undefined,
    () => undefined,
  );
  return next;
}

const defaultLoadMermaid = async (): Promise<MermaidApiLike> => {
  const mod = await import('mermaid');
  return (mod.default ?? mod) as unknown as MermaidApiLike;
};

/**
 * Renders Mermaid diagrams safely inside Widget v2 with strict SVG sanitization,
 * pointer drag-to-pan, zoom controls, source toggle, and fullscreen inspection.
 */
export const MermaidDiagram: React.FC<MermaidDiagramProps> = ({
  source,
  isStreaming = false,
  isDarkTheme: isDarkThemeProp,
  loadMermaid = defaultLoadMermaid,
}) => {
  const appIsDarkTheme = useIsDarkTheme();
  const isDarkTheme = isDarkThemeProp ?? false;
  void appIsDarkTheme;
  const baseId = useId().replace(/[^a-zA-Z0-9_-]/g, '');
  const [svgMarkup, setSvgMarkup] = useState<string>('');
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [rendering, setRendering] = useState<boolean>(true);
  const [showSource, setShowSource] = useState<boolean>(false);
  const [copied, setCopied] = useState<boolean>(false);
  const [isFullscreen, setIsFullscreen] = useState<boolean>(false);

  const [zoom, setZoom] = useState<number>(1);
  const [pan, setPan] = useState<{ x: number; y: number }>({ x: 0, y: 0 });
  const dragOriginRef = useRef<{
    pointerId: number;
    startX: number;
    startY: number;
    originX: number;
    originY: number;
  } | null>(null);

  const trimmedSource = source.trim();

  useEffect(() => {
    if (!trimmedSource) {
      setSvgMarkup('');
      setErrorMessage(null);
      setRendering(false);
      return;
    }

    let cancelled = false;
    const delayMs = isStreaming ? 300 : 0;
    const timer = setTimeout(() => {
      setRendering(true);
      void enqueueMermaidRender(async () => {
        if (cancelled) {
          return;
        }
        try {
          const mermaid = await loadMermaid();
          mermaid.initialize({
            startOnLoad: false,
            securityLevel: 'strict',
            theme: isDarkTheme ? 'dark' : 'default',
            flowchart: {
              htmlLabels: false,
              useMaxWidth: true,
            },
            sequence: {
              useMaxWidth: true,
            },
          });
          mermaidSeq += 1;
          const renderId = `wv2_mmd_${baseId}_${mermaidSeq}`;
          const { svg } = await mermaid.render(renderId, trimmedSource);
          const sanitized = DOMPurify.sanitize(svg, {
            USE_PROFILES: { svg: true, svgFilters: true },
          });
          if (!cancelled) {
            setSvgMarkup(sanitized);
            setErrorMessage(null);
            setRendering(false);
          }
        } catch (err) {
          if (!cancelled) {
            setSvgMarkup('');
            setErrorMessage(
              err instanceof Error
                ? err.message
                : 'Không thể dựng sơ đồ Mermaid.',
            );
            setRendering(false);
          }
        }
      });
    }, delayMs);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [baseId, isDarkTheme, isStreaming, loadMermaid, trimmedSource]);

  useEffect(() => {
    if (!isFullscreen) {
      return undefined;
    }
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setIsFullscreen(false);
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isFullscreen]);

  const handleZoomIn = useCallback(() => {
    setZoom((prev) => Math.min(MaxZoom, Number((prev + ZoomStep).toFixed(2))));
  }, []);

  const handleZoomOut = useCallback(() => {
    setZoom((prev) => Math.max(MinZoom, Number((prev - ZoomStep).toFixed(2))));
  }, []);

  const handleResetView = useCallback(() => {
    setZoom(1);
    setPan({ x: 0, y: 0 });
  }, []);

  const handleToggleSource = useCallback(() => {
    setShowSource((prev) => !prev);
  }, []);

  const handleCopySource = useCallback(async () => {
    try {
      await navigator.clipboard?.writeText(trimmedSource);
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    } catch {
      // Ignore clipboard failures in restricted iframes.
    }
  }, [trimmedSource]);

  const handleOpenFullscreen = useCallback(() => {
    setIsFullscreen(true);
  }, []);

  const handleCloseFullscreen = useCallback(() => {
    setIsFullscreen(false);
  }, []);

  const handlePointerDown = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      if (event.button !== 0 && event.pointerType === 'mouse') {
        return;
      }
      event.currentTarget.setPointerCapture?.(event.pointerId);
      dragOriginRef.current = {
        pointerId: event.pointerId,
        startX: event.clientX,
        startY: event.clientY,
        originX: pan.x,
        originY: pan.y,
      };
    },
    [pan.x, pan.y],
  );

  const handlePointerMove = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      const origin = dragOriginRef.current;
      if (!origin || origin.pointerId !== event.pointerId) {
        return;
      }
      setPan({
        x: origin.originX + (event.clientX - origin.startX),
        y: origin.originY + (event.clientY - origin.startY),
      });
    },
    [],
  );

  const handlePointerUp = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      if (dragOriginRef.current?.pointerId === event.pointerId) {
        dragOriginRef.current = null;
      }
    },
    [],
  );

  const zoomPercent = Math.round(zoom * 100);

  const toolbar = (fullscreenMode: boolean) => (
    <div className="flex flex-wrap items-center justify-between gap-1 border-b border-border-default bg-bg-card px-2 py-1">
      <span className="truncate px-1 text-xs font-medium text-text-secondary">
        Sơ đồ Mermaid
      </span>
      <div className="flex flex-wrap items-center gap-0.5">
        <button
          type="button"
          onClick={handleZoomOut}
          aria-label="Thu nhỏ sơ đồ"
          title="Thu nhỏ"
          className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-text-secondary transition-colors hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
        >
          <ZoomOut className="size-4" />
        </button>
        <span
          className="min-w-[40px] text-center text-xs font-medium text-text-primary"
          data-testid="mermaid-zoom-readout"
        >
          {zoomPercent}%
        </span>
        <button
          type="button"
          onClick={handleZoomIn}
          aria-label="Phóng to sơ đồ"
          title="Phóng to"
          className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-text-secondary transition-colors hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
        >
          <ZoomIn className="size-4" />
        </button>
        <button
          type="button"
          onClick={handleResetView}
          aria-label="Đặt lại tỷ lệ sơ đồ"
          title="Đặt lại 100%"
          className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-text-secondary transition-colors hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
        >
          <RotateCcw className="size-4" />
        </button>
        <button
          type="button"
          onClick={handleToggleSource}
          aria-label="Xem mã nguồn Mermaid"
          title="Xem mã nguồn"
          className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-text-secondary transition-colors hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
        >
          <Code2 className="size-4" />
        </button>
        <button
          type="button"
          onClick={handleCopySource}
          aria-label="Sao chép mã Mermaid"
          title="Sao chép mã"
          className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-text-secondary transition-colors hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
        >
          {copied ? (
            <Check className="size-4 text-state-success" />
          ) : (
            <Copy className="size-4" />
          )}
        </button>
        <button
          type="button"
          onClick={
            fullscreenMode ? handleCloseFullscreen : handleOpenFullscreen
          }
          aria-label={fullscreenMode ? 'Đóng toàn màn hình' : 'Mở rộng sơ đồ'}
          title={fullscreenMode ? 'Đóng' : 'Toàn màn hình'}
          className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-text-secondary transition-colors hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
        >
          {fullscreenMode ? (
            <Minimize2 className="size-4" />
          ) : (
            <Maximize2 className="size-4" />
          )}
        </button>
      </div>
    </div>
  );

  const canvasBody = (fullscreenMode: boolean) => {
    if (showSource) {
      return (
        <pre className="m-0 max-h-[280px] overflow-auto bg-bg-base p-3 text-xs leading-relaxed text-text-primary">
          <code>{trimmedSource}</code>
        </pre>
      );
    }

    if (rendering && !svgMarkup) {
      return (
        <div
          className="flex min-h-[120px] items-center justify-center p-4 text-xs text-text-secondary"
          data-testid="mermaid-loading"
        >
          Đang dựng sơ đồ Mermaid...
        </div>
      );
    }

    if (errorMessage) {
      return (
        <div
          className="space-y-2 bg-state-error/5 p-3 text-xs text-state-error"
          data-testid="mermaid-error"
        >
          <p className="font-medium">
            Không thể hiển thị sơ đồ Mermaid. Hiển thị mã nguồn gốc:
          </p>
          <pre className="max-h-[200px] overflow-auto rounded-lg border border-border-default bg-bg-base p-2 text-text-primary">
            <code>{trimmedSource}</code>
          </pre>
          <p className="break-words text-text-secondary">{errorMessage}</p>
        </div>
      );
    }

    return (
      <div
        className={cn(
          styles.mermaidViewport,
          'relative w-full overflow-hidden bg-bg-base',
          fullscreenMode ? 'flex-1 min-h-0' : 'min-h-[120px] max-h-[320px]',
        )}
        onPointerDown={handlePointerDown}
        onPointerMove={handlePointerMove}
        onPointerUp={handlePointerUp}
        onPointerCancel={handlePointerUp}
        data-testid="mermaid-viewport"
      >
        <div
          className="flex w-full items-center justify-center p-3"
          style={{
            transform: `translate(${pan.x}px, ${pan.y}px) scale(${zoom})`,
            transformOrigin: 'center center',
            transition: dragOriginRef.current
              ? 'none'
              : 'transform 120ms ease-out',
          }}
          dangerouslySetInnerHTML={{ __html: svgMarkup }}
        />
      </div>
    );
  };

  return (
    <>
      <div
        className="my-2 w-full max-w-full overflow-hidden rounded-xl border border-border-default bg-bg-card"
        data-testid="mermaid-diagram"
      >
        {toolbar(false)}
        {canvasBody(false)}
      </div>

      {isFullscreen &&
        (() => {
          const modalNode = (
            <div
              role="dialog"
              aria-modal="true"
              aria-label="Sơ đồ Mermaid toàn màn hình"
              className="fixed inset-0 z-[9999] flex flex-col p-2 sm:p-4"
              style={{
                backgroundColor: isDarkTheme ? '#0f172a' : '#f8fafc',
                color: isDarkTheme ? '#f8fafc' : '#0f172a',
              }}
              data-testid="mermaid-fullscreen-modal"
            >
              <div
                className="flex flex-1 flex-col overflow-hidden rounded-xl border shadow-xl"
                style={{
                  backgroundColor: isDarkTheme ? '#1e293b' : '#ffffff',
                  borderColor: isDarkTheme ? '#334155' : '#cbd5e1',
                }}
              >
                {toolbar(true)}
                {canvasBody(true)}
              </div>
            </div>
          );
          return typeof document !== 'undefined'
            ? createPortal(modalNode, document.body)
            : modalNode;
        })()}
    </>
  );
};
