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
import {
  AlertCircle,
  CheckCircle2,
  ChevronDown,
  ChevronUp,
  Loader2,
} from 'lucide-react';
import React, { useCallback, useState } from 'react';
import { ToolNarrationState, type ToolNarrationStep } from '../types';

export interface ToolNarrationBarProps {
  steps: ToolNarrationStep[];
  isStreaming: boolean;
}

/**
 * Compact collapsible tool execution timeline shown above assistant answers.
 */
export const ToolNarrationBar: React.FC<ToolNarrationBarProps> = ({
  steps,
  isStreaming,
}) => {
  const [expanded, setExpanded] = useState(false);

  const handleToggle = useCallback(() => {
    setExpanded((prev) => !prev);
  }, []);

  if (steps.length === 0) {
    return null;
  }

  const runningStep = steps.find(
    (step) => step.state === ToolNarrationState.Running,
  );
  const errorCount = steps.filter(
    (step) => step.state === ToolNarrationState.Error,
  ).length;

  const summaryText =
    isStreaming && runningStep
      ? `${runningStep.label}...`
      : errorCount > 0
        ? `Hoàn tất ${steps.length} bước (${errorCount} lỗi)`
        : `Đã thực hiện ${steps.length} bước tra cứu`;

  return (
    <div
      className="mb-1.5 w-full max-w-full overflow-hidden rounded-lg border border-border-default bg-bg-card/80 text-xs"
      data-testid="tool-narration-bar"
    >
      <button
        type="button"
        onClick={handleToggle}
        aria-expanded={expanded}
        className="flex min-h-[44px] w-full items-center justify-between gap-2 px-2.5 text-left text-text-secondary transition-colors hover:bg-bg-base hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
      >
        <span className="flex min-w-0 items-center gap-1.5">
          {isStreaming && runningStep ? (
            <Loader2 className="size-3.5 shrink-0 animate-spin text-accent-primary" />
          ) : errorCount > 0 ? (
            <AlertCircle className="size-3.5 shrink-0 text-state-warning" />
          ) : (
            <CheckCircle2 className="size-3.5 shrink-0 text-state-success" />
          )}
          <span className="truncate font-medium">{summaryText}</span>
        </span>
        {expanded ? (
          <ChevronUp className="size-3.5 shrink-0" />
        ) : (
          <ChevronDown className="size-3.5 shrink-0" />
        )}
      </button>

      {expanded && (
        <ul className="m-0 list-none space-y-1 border-t border-border-default px-2.5 py-2">
          {steps.map((step) => (
            <li
              key={step.id}
              className="flex items-center justify-between gap-2 text-[11px]"
            >
              <span className="flex min-w-0 items-center gap-1.5">
                <span
                  className={cn(
                    'size-1.5 shrink-0 rounded-full',
                    step.state === ToolNarrationState.Running &&
                      'animate-pulse bg-accent-primary',
                    step.state === ToolNarrationState.Completed &&
                      'bg-state-success',
                    step.state === ToolNarrationState.Error && 'bg-state-error',
                  )}
                />
                <span className="truncate text-text-primary">{step.label}</span>
              </span>
              {typeof step.elapsedMs === 'number' && step.elapsedMs > 0 && (
                <span className="shrink-0 text-text-secondary">
                  {step.elapsedMs >= 1000
                    ? `${(step.elapsedMs / 1000).toFixed(1)}s`
                    : `${step.elapsedMs}ms`}
                </span>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
};
