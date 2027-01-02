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
import dayjs from 'dayjs';
import {
  AlertTriangle,
  CheckCircle2,
  ClipboardCheck,
  Loader2,
  ShieldCheck,
  XCircle,
} from 'lucide-react';
import React, { useCallback } from 'react';
import {
  DraftConfirmStatus,
  type DraftCardItem,
  type DraftConfirmState,
} from '../types';

export interface DraftConfirmCardProps {
  draft: DraftCardItem;
  confirmState?: DraftConfirmState;
  onConfirm: (draftId: string, regcode?: string) => void;
}

function formatExpiry(raw?: string): string | null {
  if (!raw) {
    return null;
  }
  const parsed = dayjs(raw);
  if (!parsed.isValid()) {
    return raw;
  }
  return parsed.format('DD/MM/YYYY HH:mm');
}

/**
 * Displays a 1-tap QLTN draft confirmation card. Clicking never mutates data
 * directly from inside the iframe — it emits `RAGFLOW_WIDGET_CONFIRM_DRAFT`
 * so the parent CMS opens the human-only `DraftConfirmDialog`.
 */
export const DraftConfirmCard: React.FC<DraftConfirmCardProps> = ({
  draft,
  confirmState,
  onConfirm,
}) => {
  const status = confirmState?.status ?? DraftConfirmStatus.Idle;
  const isConfirming = status === DraftConfirmStatus.Confirming;
  const isConfirmed = status === DraftConfirmStatus.Confirmed;
  const isRetryable =
    status === DraftConfirmStatus.Declined ||
    status === DraftConfirmStatus.Error;
  const expiryLabel = formatExpiry(draft.expiresAt);

  const handleConfirmClick = useCallback(() => {
    if (isConfirming || isConfirmed) {
      return;
    }
    onConfirm(draft.draftId, draft.regcode);
  }, [draft.draftId, draft.regcode, isConfirmed, isConfirming, onConfirm]);

  return (
    <div
      className={cn(
        'my-2 w-full max-w-full overflow-hidden rounded-xl border p-3',
        isConfirmed
          ? 'border-state-success/40 bg-state-success/5'
          : isRetryable
            ? 'border-state-warning/40 bg-bg-card'
            : 'border-border-accent/40 bg-bg-card',
      )}
      data-testid={`draft-confirm-card-${draft.draftId}`}
    >
      <div className="flex items-start gap-2">
        <div className="mt-0.5 shrink-0 text-accent-primary">
          <ClipboardCheck className="size-4" />
        </div>
        <div className="min-w-0 flex-1 space-y-1">
          <p className="break-words text-sm font-semibold text-text-primary">
            {draft.title}
          </p>
          {draft.summary && (
            <p className="break-words text-xs leading-relaxed text-text-secondary">
              {draft.summary}
            </p>
          )}
        </div>
      </div>

      <dl className="mt-2.5 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 rounded-lg bg-bg-base p-2 text-xs">
        <dt className="font-medium text-text-secondary">Mã bản nháp</dt>
        <dd className="min-w-0 break-all font-mono text-text-primary">
          {draft.draftId}
        </dd>
        {draft.regcode && (
          <>
            <dt className="font-medium text-text-secondary">Dự án</dt>
            <dd className="min-w-0 break-words text-text-primary">
              {draft.regcode}
            </dd>
          </>
        )}
        {draft.toolName && (
          <>
            <dt className="font-medium text-text-secondary">Thao tác</dt>
            <dd className="min-w-0 break-all font-mono text-text-primary">
              {draft.toolName}
            </dd>
          </>
        )}
        {expiryLabel && (
          <>
            <dt className="font-medium text-text-secondary">Hết hạn</dt>
            <dd className="min-w-0 break-words text-text-primary">
              {expiryLabel}
            </dd>
          </>
        )}
        {draft.details.map((entry) => (
          <React.Fragment key={entry.key}>
            <dt className="truncate font-medium text-text-secondary">
              {entry.key}
            </dt>
            <dd className="min-w-0 break-words text-text-primary">
              {entry.value}
            </dd>
          </React.Fragment>
        ))}
      </dl>

      <div className="mt-2 flex items-start gap-1.5 text-[11px] text-text-secondary">
        <ShieldCheck className="mt-0.5 size-3.5 shrink-0" />
        <span className="break-words">
          Xác nhận sẽ mở hộp thoại bảo mật trên CMS để bạn tự duyệt bằng tài
          khoản thật.
        </span>
      </div>

      {confirmState?.message && (
        <div
          className={cn(
            'mt-2 flex items-start gap-1.5 rounded-lg p-2 text-xs',
            status === DraftConfirmStatus.Confirmed &&
              'bg-state-success/5 text-state-success',
            status === DraftConfirmStatus.Declined &&
              'bg-state-warning/5 text-state-warning',
            status === DraftConfirmStatus.Error &&
              'bg-state-error/5 text-state-error',
            status === DraftConfirmStatus.Confirming &&
              'bg-bg-base text-text-secondary',
          )}
          data-testid={`draft-confirm-status-${draft.draftId}`}
        >
          {status === DraftConfirmStatus.Confirmed && (
            <CheckCircle2 className="mt-0.5 size-4 shrink-0" />
          )}
          {status === DraftConfirmStatus.Declined && (
            <AlertTriangle className="mt-0.5 size-4 shrink-0" />
          )}
          {status === DraftConfirmStatus.Error && (
            <XCircle className="mt-0.5 size-4 shrink-0" />
          )}
          {status === DraftConfirmStatus.Confirming && (
            <Loader2 className="mt-0.5 size-4 shrink-0 animate-spin" />
          )}
          <span className="min-w-0 break-words">{confirmState.message}</span>
        </div>
      )}

      <div className="mt-2.5">
        {isConfirmed ? (
          <button
            type="button"
            disabled
            className="inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded-lg border border-state-success/40 bg-state-success/5 px-3 text-sm font-medium text-state-success"
            data-testid={`draft-confirm-btn-${draft.draftId}`}
          >
            <CheckCircle2 className="size-4" />
            <span>Đã xác nhận thành công</span>
          </button>
        ) : (
          <button
            type="button"
            onClick={handleConfirmClick}
            disabled={isConfirming}
            className={cn(
              'inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded-lg px-3 text-sm font-medium text-white transition-opacity focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent disabled:cursor-not-allowed disabled:opacity-65',
            )}
            style={{ backgroundColor: 'var(--wv2-accent, #2563eb)' }}
            data-testid={`draft-confirm-btn-${draft.draftId}`}
          >
            {isConfirming ? (
              <>
                <Loader2 className="size-4 animate-spin" />
                <span>Đang chờ xác nhận trên CMS...</span>
              </>
            ) : (
              <span>
                {isRetryable ? 'Thử lại xác nhận' : 'Xác nhận bản nháp'}
              </span>
            )}
          </button>
        )}
      </div>
    </div>
  );
};
