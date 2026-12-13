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
import { HEADER_MCP_AUTHORIZATION } from '@/hooks/use-dynamic-mcp-auth-bridge';
import { KeyRound, X } from 'lucide-react';
import { ChangeEvent, useCallback } from 'react';

interface McpTestAuthPopoverProps {
  token: string;
  onTokenChange: (next: string) => void;
}

export function buildExtraHeadersForTestToken(
  token: string,
): Record<string, string> | undefined {
  const trimmed = token.trim();
  return trimmed ? { [HEADER_MCP_AUTHORIZATION]: trimmed } : undefined;
}

/**
 * RAM-only popover for supplying an ephemeral X-MCP-Authorization header
 * during in-app Agent Chat / Explore / Single-Node Debug testing.
 */
export function McpTestAuthPopover({
  token,
  onTokenChange,
}: McpTestAuthPopoverProps) {
  const hasToken = token.trim().length > 0;

  const handleChange = useCallback(
    (e: ChangeEvent<HTMLInputElement>) => {
      onTokenChange(e.target.value);
    },
    [onTokenChange],
  );

  const handleClear = useCallback(() => {
    onTokenChange('');
  }, [onTokenChange]);

  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant={hasToken ? 'secondary' : 'outline'}
          size="sm"
          className="gap-1.5 text-xs"
          title="Temporary X-MCP-Authorization header for testing Dynamic MCP tools (RAM only)"
        >
          <KeyRound className="size-3.5" />
          <span>{hasToken ? 'MCP Auth Active' : 'MCP Test Auth'}</span>
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-80 space-y-2 p-3" align="end">
        <div className="flex items-center justify-between">
          <span className="text-xs font-medium text-text-primary">
            Dynamic MCP Test Header (RAM only)
          </span>
          {hasToken && (
            <Button
              type="button"
              variant="transparent"
              size="icon-xs"
              onClick={handleClear}
              aria-label="Clear temporary MCP token"
            >
              <X className="size-3.5" />
            </Button>
          )}
        </div>
        <p className="text-[11px] text-text-secondary">
          Forwarded as <code>X-MCP-Authorization</code> for test requests only.
          Cleared on reload.
        </p>
        <Input
          type="password"
          value={token}
          onChange={handleChange}
          placeholder="Bearer <token> or raw user credential"
          autoComplete="off"
        />
      </PopoverContent>
    </Popover>
  );
}
