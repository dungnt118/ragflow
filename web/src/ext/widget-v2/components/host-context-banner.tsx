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

import { cn } from '@/lib/utils';
import { Compass, X } from 'lucide-react';
import React from 'react';
import type { HostPageContext } from '../types';
import { getHostContextLabel } from '../utils/host-context';

export interface HostContextBannerProps {
  context: HostPageContext;
  enabled: boolean;
  onToggle: () => void;
  onDismiss: () => void;
}

/**
 * Shows the active CMS screen context received via `DEMEPRO_WIDGET_HOST_CONTEXT`.
 * Users can toggle whether to attach it to outgoing messages or dismiss it.
 */
export const HostContextBanner: React.FC<HostContextBannerProps> = ({
  context,
  enabled,
  onToggle,
  onDismiss,
}) => {
  const label = getHostContextLabel(context);

  return (
    <div
      className="flex shrink-0 items-center justify-between gap-1 border-b border-border-default bg-bg-card px-2 py-0.5 text-xs"
      data-testid="host-context-banner"
    >
      <button
        type="button"
        onClick={onToggle}
        title={context.pathname ? `${label} (${context.pathname})` : label}
        aria-pressed={enabled}
        className={cn(
          'flex min-h-[44px] min-w-0 flex-1 items-center gap-1.5 rounded-md px-1.5 text-left transition-colors hover:bg-bg-base focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent',
          enabled ? 'text-text-primary' : 'text-text-disabled line-through',
        )}
        data-testid="host-context-toggle"
      >
        <Compass className="size-3.5 shrink-0 text-accent-primary" />
        <span className="min-w-0 flex-1 truncate">
          {enabled ? 'Đang xem: ' : 'Đã tắt ngữ cảnh: '}
          <strong className="font-medium">{label}</strong>
        </span>
      </button>
      <button
        type="button"
        onClick={onDismiss}
        aria-label="Ẩn ngữ cảnh trang hiện tại"
        className="inline-flex min-h-[44px] min-w-[44px] shrink-0 items-center justify-center rounded-md text-text-secondary hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
      >
        <X className="size-3.5" />
      </button>
    </div>
  );
};
