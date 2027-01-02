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

import { WidgetManualMcpAuthButton } from '@/components/widget-manual-mcp-auth-button';
import { MessageCircle, Minimize2, RotateCcw, X } from 'lucide-react';
import React from 'react';

export interface WidgetHeaderProps {
  title: string;
  subtitle: string;
  accentColor: string;
  accentColorStrong: string;
  headerTextColor: string;
  isFromAgent: boolean;
  hasDynamicAuth: boolean;
  showManualAuthControl: boolean;
  onApplyManualAuth?: (
    raw: string,
  ) => { ok: true } | { ok: false; reason: string };
  onClearManualAuth?: () => void;
  onReset: () => void;
  showWindowControls?: boolean;
  onMinimize?: () => void;
  onClose?: () => void;
}

/**
 * Widget v2 header bar with dynamic MCP badge, Reset conversation button,
 * and 44px touch targets tailored for desktop drawers and mobile Safari.
 */
export const WidgetHeader: React.FC<WidgetHeaderProps> = ({
  title,
  subtitle,
  accentColor,
  accentColorStrong,
  headerTextColor,
  isFromAgent,
  hasDynamicAuth,
  showManualAuthControl,
  onApplyManualAuth,
  onClearManualAuth,
  onReset,
  showWindowControls = false,
  onMinimize,
  onClose,
}) => {
  return (
    <header
      className="flex shrink-0 items-center justify-between gap-2 px-3 py-2 text-white"
      style={{
        background: `linear-gradient(to right, ${accentColor}, ${accentColorStrong})`,
      }}
      data-testid="widget-v2-header"
    >
      <div className="flex min-w-0 flex-1 items-center gap-2.5">
        <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-white/20">
          <MessageCircle size={18} />
        </div>
        <div className="min-w-0 flex-1">
          <div className="flex min-w-0 items-center gap-1.5">
            <h3
              className="truncate text-sm font-semibold leading-tight"
              style={{ color: headerTextColor }}
              title={title}
            >
              {title}
            </h3>
            {hasDynamicAuth && (
              <span
                className="shrink-0 rounded-full bg-white/20 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white"
                data-testid="widget-v2-mcp-badge"
              >
                MCP
              </span>
            )}
          </div>
          <p
            className="truncate text-xs opacity-90"
            style={{ color: headerTextColor }}
            title={subtitle}
          >
            {subtitle}
          </p>
        </div>
      </div>

      <div className="flex shrink-0 items-center gap-0.5">
        {isFromAgent &&
          showManualAuthControl &&
          onApplyManualAuth &&
          onClearManualAuth && (
            <WidgetManualMcpAuthButton
              variant="header-dark"
              hasAuth={hasDynamicAuth}
              onApplyAuth={onApplyManualAuth}
              onClearAuth={onClearManualAuth}
            />
          )}
        <button
          type="button"
          onClick={onReset}
          title="Làm mới cuộc trò chuyện"
          aria-label="Làm mới cuộc trò chuyện"
          className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-full text-white transition-colors hover:bg-white/20 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white"
          data-testid="widget-v2-reset-btn"
        >
          <RotateCcw size={17} />
        </button>
        {showWindowControls && onMinimize && (
          <button
            type="button"
            onClick={onMinimize}
            title="Thu gọn"
            aria-label="Thu gọn khung trợ lý"
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-full text-white transition-colors hover:bg-white/20 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white"
          >
            <Minimize2 size={17} />
          </button>
        )}
        {showWindowControls && onClose && (
          <button
            type="button"
            onClick={onClose}
            title="Đóng"
            aria-label="Đóng khung trợ lý"
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-full text-white transition-colors hover:bg-white/20 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white"
          >
            <X size={18} />
          </button>
        )}
      </div>
    </header>
  );
};
