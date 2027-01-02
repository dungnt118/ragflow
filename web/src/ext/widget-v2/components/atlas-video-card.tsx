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

import { ExternalLink, Film, RotateCcw } from 'lucide-react';
import React, { useCallback, useState } from 'react';
import type { VideoCardItem } from '../types';

export interface AtlasVideoCardProps {
  video: VideoCardItem;
}

/**
 * Renders a Range-206-ready inline video preview card for EvidenceAtlas clips.
 * Provides retry and external-tab fallbacks when streaming fails or is blocked.
 */
export const AtlasVideoCard: React.FC<AtlasVideoCardProps> = ({ video }) => {
  const [hasError, setHasError] = useState(false);
  const [retryCount, setRetryCount] = useState(0);

  const handleVideoError = useCallback(() => {
    setHasError(true);
  }, []);

  const handleRetry = useCallback(() => {
    setHasError(false);
    setRetryCount((prev) => prev + 1);
  }, []);

  return (
    <div
      className="my-2 w-full max-w-full overflow-hidden rounded-xl border border-border-default bg-bg-card"
      data-testid="atlas-video-card"
    >
      <div className="flex items-center justify-between gap-2 border-b border-border-default px-3 py-1.5">
        <div className="flex min-w-0 items-center gap-2">
          <Film className="size-4 shrink-0 text-accent-primary" />
          <div className="min-w-0">
            <p
              className="truncate text-xs font-semibold text-text-primary"
              title={video.title}
            >
              {video.title}
            </p>
            <p className="truncate text-[11px] text-text-secondary">
              {video.isAtlas
                ? 'Video EvidenceAtlas · Range 206'
                : 'Video hướng dẫn'}
            </p>
          </div>
        </div>
        <a
          href={video.src}
          target="_blank"
          rel="noopener noreferrer"
          aria-label="Mở video ở tab mới"
          title="Mở ở tab mới"
          className="inline-flex min-h-[44px] min-w-[44px] shrink-0 items-center justify-center rounded-lg text-text-secondary transition-colors hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
        >
          <ExternalLink className="size-4" />
        </a>
      </div>

      {hasError ? (
        <div
          className="flex flex-col items-center gap-2 bg-bg-base p-4 text-center text-xs text-text-secondary"
          data-testid="atlas-video-error"
        >
          <p className="break-words">
            Không thể phát video trực tiếp trong khung chat. Bạn có thể thử tải
            lại hoặc mở ở tab mới.
          </p>
          <div className="flex flex-wrap items-center justify-center gap-2">
            <button
              type="button"
              onClick={handleRetry}
              className="inline-flex min-h-[44px] items-center gap-1.5 rounded-lg border border-border-button bg-bg-card px-3 text-xs font-medium text-text-primary hover:bg-bg-base"
              data-testid="atlas-video-retry"
            >
              <RotateCcw className="size-3.5" />
              <span>Thử tải lại</span>
            </button>
            <a
              href={video.src}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex min-h-[44px] items-center gap-1.5 rounded-lg border border-border-button bg-bg-card px-3 text-xs font-medium text-text-primary hover:bg-bg-base"
            >
              <ExternalLink className="size-3.5" />
              <span>Mở ở tab mới</span>
            </a>
          </div>
        </div>
      ) : (
        <div className="bg-bg-base">
          <video
            key={`${video.src}-${retryCount}`}
            controls
            playsInline
            preload="metadata"
            onError={handleVideoError}
            className="block max-h-[240px] w-full bg-black object-contain"
            data-testid="atlas-video-player"
          >
            <source src={video.src} type={video.mimeType} />
            Trình duyệt không hỗ trợ phát video trực tiếp.
          </video>
        </div>
      )}
    </div>
  );
};
