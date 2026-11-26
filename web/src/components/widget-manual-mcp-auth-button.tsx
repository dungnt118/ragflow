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

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import { cn } from '@/lib/utils';
import { Check, KeyRound, X } from 'lucide-react';
import { ChangeEvent, useCallback, useState } from 'react';

export interface WidgetManualMcpAuthButtonProps {
  hasAuth: boolean;
  onApplyAuth: (raw: string) => { ok: boolean; reason?: string };
  onClearAuth: () => void;
  variant?: 'header-dark' | 'embed-bar';
}

const VALIDATION_MESSAGES: Record<string, string> = {
  empty: 'Enter a token before applying.',
  too_large: 'Token exceeds the 16 KB header limit.',
  control_char: 'Token contains invalid control characters or newlines.',
  disabled: 'Dynamic MCP Auth is disabled for this widget.',
};

/**
 * Compact RAM-only popover letting QA engineers or standalone widget users
 * supply, rotate, or clear an ephemeral X-MCP-Authorization credential directly
 * from the Agent Share or Floating Chat Widget header.
 */
export function WidgetManualMcpAuthButton({
  hasAuth,
  onApplyAuth,
  onClearAuth,
  variant = 'header-dark',
}: WidgetManualMcpAuthButtonProps) {
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState('');
  const [errorReason, setErrorReason] = useState<string | null>(null);

  const handleDraftChange = useCallback((e: ChangeEvent<HTMLInputElement>) => {
    setDraft(e.target.value);
    setErrorReason(null);
  }, []);

  const handleApply = useCallback(() => {
    const result = onApplyAuth(draft);
    if (!result.ok) {
      setErrorReason(
        VALIDATION_MESSAGES[result.reason || ''] ||
          'Invalid X-MCP-Authorization value.',
      );
      return;
    }
    setDraft('');
    setErrorReason(null);
    setOpen(false);
  }, [draft, onApplyAuth]);

  const handleClear = useCallback(() => {
    onClearAuth();
    setDraft('');
    setErrorReason(null);
    setOpen(false);
  }, [onClearAuth]);

  const triggerClassName =
    variant === 'header-dark'
      ? cn(
          'relative min-h-11 min-w-11 px-2.5 rounded-full text-white hover:bg-white/20 flex items-center justify-center gap-1 transition-colors',
          hasAuth && 'bg-white/20',
        )
      : cn(
          'relative min-h-11 min-w-11 gap-1.5 text-xs',
          hasAuth && 'border-accent-primary text-accent-primary',
        );

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant={variant === 'header-dark' ? 'transparent' : 'outline'}
          size={variant === 'header-dark' ? 'icon' : 'sm'}
          className={triggerClassName}
          data-testid="widget-manual-mcp-auth-trigger"
          title="Dynamic MCP Auth Key (RAM only)"
          aria-label="Dynamic MCP Auth Key"
        >
          <KeyRound className="size-4" />
          {variant === 'embed-bar' && (
            <span className="hidden sm:inline">
              {hasAuth ? 'MCP Key Active' : 'MCP Key'}
            </span>
          )}
          {hasAuth && (
            <span
              className="absolute top-2 right-2 size-2 rounded-full bg-emerald-400"
              aria-hidden="true"
            />
          )}
        </Button>
      </PopoverTrigger>
      <PopoverContent
        className="w-[min(320px,calc(100vw-24px))] space-y-3 p-3"
        align="end"
      >
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-semibold text-text-primary">
            Dynamic MCP Auth (RAM only)
          </span>
          <span
            className={cn(
              'text-[11px] font-medium px-2 py-0.5 rounded-full',
              hasAuth
                ? 'bg-emerald-500/15 text-emerald-600'
                : 'bg-muted text-text-secondary',
            )}
          >
            {hasAuth ? 'Active' : 'No Key — Tools Omitted'}
          </span>
        </div>
        <p className="text-[11px] text-text-secondary">
          Sent in RAM as <code>X-MCP-Authorization</code>. Cleared on reload or
          reset; never saved to disk or storage.
        </p>
        <Input
          data-testid="widget-manual-mcp-auth-input"
          type="password"
          value={draft}
          onChange={handleDraftChange}
          placeholder="Bearer <token> or raw user token"
          autoComplete="off"
          className="min-h-11"
        />
        {errorReason && (
          <p className="text-xs text-destructive" role="alert">
            {errorReason}
          </p>
        )}
        <div className="flex flex-wrap items-center justify-end gap-2">
          {hasAuth && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="min-h-11 gap-1 text-xs"
              data-testid="widget-manual-mcp-auth-clear"
              onClick={handleClear}
            >
              <X className="size-3.5" />
              <span>Clear &amp; Reset Session</span>
            </Button>
          )}
          <Button
            type="button"
            size="sm"
            className="min-h-11 gap-1 text-xs"
            data-testid="widget-manual-mcp-auth-apply"
            onClick={handleApply}
          >
            <Check className="size-3.5" />
            <span>Apply Key</span>
          </Button>
        </div>
      </PopoverContent>
    </Popover>
  );
}
