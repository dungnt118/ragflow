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

import { useDocumentImageUrl } from '@/components/image';
import { cn } from '@/lib/utils';
import {
  ChevronLeft,
  ChevronRight,
  ExternalLink,
  ImageOff,
  RotateCcw,
  X,
  ZoomIn,
  ZoomOut,
} from 'lucide-react';
import React, { useCallback, useEffect, useState } from 'react';
import { createPortal } from 'react-dom';
import type { GalleryImageItem } from '../types';
import styles from '../widget-v2.module.less';

const MinLightboxZoom = 1;
const MaxLightboxZoom = 3;
const LightboxZoomStep = 0.5;

const ResolvedImageElement: React.FC<{
  item: GalleryImageItem;
  className?: string;
  style?: React.CSSProperties;
  onError?: () => void;
}> = ({ item, className, style, onError }) => {
  const internalSrc = useDocumentImageUrl(
    item.isInternalChunk ? item.imageId || '' : '',
    item.isInternalChunk ? item.documentId : undefined,
  );
  const src = item.isInternalChunk ? internalSrc : item.src;

  if (!src) {
    return (
      <div className="flex h-36 w-full items-center justify-center rounded-lg bg-bg-card text-xs text-text-secondary">
        Đang tải ảnh...
      </div>
    );
  }

  return (
    <img
      src={src}
      alt={item.alt}
      className={className}
      style={style}
      loading="lazy"
      onError={onError}
    />
  );
};

export interface AtlasImageCarouselProps {
  images: GalleryImageItem[];
  onOpenLightbox: (index: number) => void;
}

/**
 * Displays Atlas/document images in a responsive snap carousel when multiple
 * screenshots exist, or a crisp single preview card when only one image exists.
 */
export const AtlasImageCarousel: React.FC<AtlasImageCarouselProps> = ({
  images,
  onOpenLightbox,
}) => {
  const [activeIndex, setActiveIndex] = useState(0);
  const [brokenMap, setBrokenMap] = useState<Record<number, boolean>>({});

  const safeIndex = Math.min(activeIndex, Math.max(0, images.length - 1));

  const handlePrev = useCallback(() => {
    setActiveIndex((prev) => (prev <= 0 ? images.length - 1 : prev - 1));
  }, [images.length]);

  const handleNext = useCallback(() => {
    setActiveIndex((prev) => (prev >= images.length - 1 ? 0 : prev + 1));
  }, [images.length]);

  const handleMarkBroken = useCallback((idx: number) => {
    setBrokenMap((prev) => ({ ...prev, [idx]: true }));
  }, []);

  const handleOpenCurrent = useCallback(() => {
    onOpenLightbox(safeIndex);
  }, [onOpenLightbox, safeIndex]);

  if (images.length === 0) {
    return null;
  }

  const currentItem = images[safeIndex];
  const isBroken = Boolean(brokenMap[safeIndex]);

  return (
    <div
      className="my-2 w-full max-w-full overflow-hidden rounded-xl border border-border-default bg-bg-card"
      data-testid="atlas-image-carousel"
    >
      <div className="relative flex w-full items-center justify-center bg-bg-base">
        {isBroken ? (
          <div className="flex min-h-[120px] w-full flex-col items-center justify-center gap-2 p-4 text-center text-xs text-text-secondary">
            <ImageOff className="size-6 text-text-disabled" />
            <span>Không thể tải ảnh xem trước.</span>
            {currentItem.src && (
              <a
                href={currentItem.src}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex min-h-[44px] items-center gap-1 rounded-lg border border-border-button px-3 text-xs font-medium text-text-primary hover:bg-bg-card"
              >
                <ExternalLink className="size-3.5" />
                <span>Mở ảnh gốc</span>
              </a>
            )}
          </div>
        ) : (
          <button
            type="button"
            onClick={handleOpenCurrent}
            aria-label={`Phóng to ảnh: ${currentItem.alt}`}
            className="block w-full cursor-zoom-in overflow-hidden bg-transparent p-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
            data-testid={`atlas-image-trigger-${safeIndex}`}
          >
            <ResolvedImageElement
              item={currentItem}
              className="mx-auto block max-h-[220px] w-full object-contain"
              onError={() => handleMarkBroken(safeIndex)}
            />
          </button>
        )}

        {images.length > 1 && (
          <span
            className="pointer-events-none absolute right-2 top-2 rounded-full bg-bg-card/90 px-2 py-0.5 text-xs font-medium text-text-primary shadow-sm"
            data-testid="atlas-carousel-counter"
          >
            {safeIndex + 1} / {images.length}
          </span>
        )}
      </div>

      <div className="flex items-center justify-between gap-2 border-t border-border-default px-2 py-1">
        <div className="min-w-0 flex-1">
          <p
            className="truncate text-xs font-medium text-text-primary"
            title={currentItem.alt}
          >
            {currentItem.alt}
          </p>
          {currentItem.isAtlas && (
            <span className="text-[11px] text-text-secondary">
              Ảnh từ EvidenceAtlas
            </span>
          )}
        </div>

        {images.length > 1 && (
          <div className="flex shrink-0 items-center gap-0.5">
            <button
              type="button"
              onClick={handlePrev}
              aria-label="Ảnh trước"
              className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-text-secondary hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
            >
              <ChevronLeft className="size-4" />
            </button>
            <button
              type="button"
              onClick={handleNext}
              aria-label="Ảnh tiếp theo"
              className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-text-secondary hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
            >
              <ChevronRight className="size-4" />
            </button>
          </div>
        )}
      </div>

      {images.length > 1 && (
        <div
          className={cn(
            styles.carouselTrack,
            'flex gap-2 overflow-x-auto border-t border-border-default bg-bg-base px-2 py-2',
          )}
        >
          {images.map((img, idx) => (
            <button
              key={`${img.src}-${idx}`}
              type="button"
              onClick={() => setActiveIndex(idx)}
              aria-label={`Chọn ảnh ${idx + 1}`}
              className={cn(
                styles.carouselSlide,
                'min-h-[44px] min-w-[56px] shrink-0 overflow-hidden rounded-md border p-0 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent',
                idx === safeIndex
                  ? 'border-border-accent ring-1 ring-border-accent'
                  : 'border-border-default opacity-75 hover:opacity-100',
              )}
            >
              <ResolvedImageElement
                item={img}
                className="h-11 w-14 object-cover"
              />
            </button>
          ))}
        </div>
      )}
    </div>
  );
};

export interface AtlasImageLightboxProps {
  images: GalleryImageItem[];
  initialIndex: number;
  open: boolean;
  onClose: () => void;
}

/**
 * Full-viewport accessible Lightbox modal for zooming and stepping through images.
 */
export const AtlasImageLightbox: React.FC<AtlasImageLightboxProps> = ({
  images,
  initialIndex,
  open,
  onClose,
}) => {
  const [activeIndex, setActiveIndex] = useState(initialIndex);
  const [zoom, setZoom] = useState(1);

  useEffect(() => {
    if (open) {
      setActiveIndex(
        Math.max(0, Math.min(initialIndex, Math.max(0, images.length - 1))),
      );
      setZoom(1);
    }
  }, [images.length, initialIndex, open]);

  const handlePrev = useCallback(() => {
    setZoom(1);
    setActiveIndex((prev) => (prev <= 0 ? images.length - 1 : prev - 1));
  }, [images.length]);

  const handleNext = useCallback(() => {
    setZoom(1);
    setActiveIndex((prev) => (prev >= images.length - 1 ? 0 : prev + 1));
  }, [images.length]);

  const handleZoomIn = useCallback(() => {
    setZoom((prev) =>
      Math.min(MaxLightboxZoom, Number((prev + LightboxZoomStep).toFixed(2))),
    );
  }, []);

  const handleZoomOut = useCallback(() => {
    setZoom((prev) =>
      Math.max(MinLightboxZoom, Number((prev - LightboxZoomStep).toFixed(2))),
    );
  }, []);

  const handleResetZoom = useCallback(() => {
    setZoom(1);
  }, []);

  useEffect(() => {
    if (!open) {
      return undefined;
    }
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        onClose();
      } else if (event.key === 'ArrowLeft' && images.length > 1) {
        handlePrev();
      } else if (event.key === 'ArrowRight' && images.length > 1) {
        handleNext();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [handleNext, handlePrev, images.length, onClose, open]);

  if (!open || images.length === 0) {
    return null;
  }

  const currentItem = images[Math.min(activeIndex, images.length - 1)];

  const lightboxNode = (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Xem ảnh phóng to"
      className="fixed inset-0 z-[9999] flex flex-col"
      style={{
        backgroundColor: 'rgba(15, 23, 42, 0.96)',
        color: '#ffffff',
      }}
      data-testid="atlas-image-lightbox"
    >
      <div
        className="flex flex-wrap items-center justify-between gap-2 px-2 py-1"
        style={{
          backgroundColor: 'rgba(15, 23, 42, 0.98)',
          borderBottom: '1px solid rgba(255, 255, 255, 0.14)',
        }}
      >
        <div className="min-w-0 flex-1 px-1">
          <p className="truncate text-sm font-medium text-white">
            {currentItem.alt}
          </p>
          <p className="text-xs text-white/75">
            {activeIndex + 1} / {images.length} · {Math.round(zoom * 100)}%
          </p>
        </div>
        <div className="flex shrink-0 items-center gap-0.5">
          <button
            type="button"
            onClick={handleZoomOut}
            aria-label="Thu nhỏ ảnh"
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-white hover:bg-white/15"
          >
            <ZoomOut className="size-4" />
          </button>
          <button
            type="button"
            onClick={handleZoomIn}
            aria-label="Phóng to ảnh"
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-white hover:bg-white/15"
          >
            <ZoomIn className="size-4" />
          </button>
          <button
            type="button"
            onClick={handleResetZoom}
            aria-label="Đặt lại kích thước ảnh"
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-white hover:bg-white/15"
          >
            <RotateCcw className="size-4" />
          </button>
          {currentItem.src && !currentItem.isInternalChunk && (
            <a
              href={currentItem.src}
              target="_blank"
              rel="noopener noreferrer"
              aria-label="Mở ảnh ở tab mới"
              className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-white hover:bg-white/15"
            >
              <ExternalLink className="size-4" />
            </a>
          )}
          <button
            type="button"
            onClick={onClose}
            aria-label="Đóng hộp phóng to ảnh"
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-white hover:bg-white/15"
            data-testid="lightbox-close-btn"
          >
            <X className="size-5" />
          </button>
        </div>
      </div>

      <div className="relative flex flex-1 items-center justify-center overflow-auto p-3">
        {images.length > 1 && (
          <button
            type="button"
            onClick={handlePrev}
            aria-label="Ảnh trước"
            className="absolute left-2 top-1/2 z-10 inline-flex min-h-[44px] min-w-[44px] -translate-y-1/2 items-center justify-center rounded-full text-white shadow-md hover:bg-white/20"
            style={{
              backgroundColor: 'rgba(15, 23, 42, 0.78)',
              border: '1px solid rgba(255, 255, 255, 0.2)',
            }}
            data-testid="lightbox-prev-btn"
          >
            <ChevronLeft className="size-5" />
          </button>
        )}

        <ResolvedImageElement
          item={currentItem}
          className="max-h-full max-w-full rounded-lg object-contain transition-transform duration-150"
          style={{
            transform: `scale(${zoom})`,
            transformOrigin: 'center center',
          }}
        />

        {images.length > 1 && (
          <button
            type="button"
            onClick={handleNext}
            aria-label="Ảnh tiếp theo"
            className="absolute right-2 top-1/2 z-10 inline-flex min-h-[44px] min-w-[44px] -translate-y-1/2 items-center justify-center rounded-full text-white shadow-md hover:bg-white/20"
            style={{
              backgroundColor: 'rgba(15, 23, 42, 0.78)',
              border: '1px solid rgba(255, 255, 255, 0.2)',
            }}
            data-testid="lightbox-next-btn"
          >
            <ChevronRight className="size-5" />
          </button>
        )}
      </div>
    </div>
  );

  return typeof document !== 'undefined'
    ? createPortal(lightboxNode, document.body)
    : lightboxNode;
};
