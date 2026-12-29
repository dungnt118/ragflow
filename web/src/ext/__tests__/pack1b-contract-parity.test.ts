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

import { execFileSync } from 'node:child_process';
import path from 'node:path';

import {
  createMcpAuthRefreshCoordinator,
  createSharedTurnAuthController,
  DefaultAuthRefreshTimeoutMs,
  isAllowedParentOrigin,
  MaxAllowedParentOrigins,
  McpAuthSseEventType,
  parseAllowedParentOrigins,
  parseMcpAuthSseEvent,
  resolveSafeParentOrigin,
  resolveSafeReadyTargets,
} from '@/ext';

const repoRoot = path.resolve(__dirname, '../../../..');

describe('PACK-1B cross-story contract parity (S3/S5 <-> S6 & INV-3)', () => {
  describe('S3 <-> S6 wildcard origin matrix, 500/501 cap, and postMessage safety', () => {
    it('[P0] matches single-label https://*.qltn.vn parity matrix identically to Go gateway', () => {
      const allowlist = ['https://*.qltn.vn'];
      const matrix: Array<[string, boolean]> = [
        ['https://tenant-a.qltn.vn', true],
        ['https://bql01.qltn.vn', true],
        ['https://qltn.vn', false],
        ['https://a.b.qltn.vn', false],
        ['http://tenant-a.qltn.vn', false],
        ['https://tenant-a.qltn.vn:8443', false],
        ['https://*.qltn.vn', false],
        ['https://evil-qltn.vn', false],
      ];

      for (const [origin, expected] of matrix) {
        expect(isAllowedParentOrigin(origin, allowlist)).toBe(expected);
      }
    });

    it('[P0] accepts exactly 500 unique origins and rejects 501', () => {
      expect(MaxAllowedParentOrigins).toBe(500);

      const origins500 = Array.from(
        { length: 500 },
        (_, idx) => `https://tenant-${idx + 1}.qltn.vn`,
      ).join('\n');
      const okResult = parseAllowedParentOrigins(origins500);
      expect(okResult.error).toBeUndefined();
      expect(okResult.origins).toHaveLength(500);

      const origins501 = `${origins500}\nhttps://tenant-501.qltn.vn`;
      const failResult = parseAllowedParentOrigins(origins501);
      expect(failResult.origins).toEqual([]);
      expect(failResult.error).toContain('500');
    });

    it('[P0] never returns wildcard pattern for postMessage targetOrigin', () => {
      const allowlist = ['https://*.qltn.vn'];

      const readyWithoutReferrer = resolveSafeReadyTargets({
        allowedOrigins: allowlist,
      });
      expect(readyWithoutReferrer.some((t) => t.includes('*.'))).toBe(false);

      const sensitiveWithoutVerified = resolveSafeParentOrigin({
        allowedOrigins: allowlist,
      });
      expect(sensitiveWithoutVerified).toBeNull();

      const sensitiveWithVerified = resolveSafeParentOrigin({
        allowedOrigins: allowlist,
        lastVerifiedOrigin: 'https://tenant-a.qltn.vn',
      });
      expect(sensitiveWithVerified).toBe('https://tenant-a.qltn.vn');
    });
  });

  describe('S5 <-> S6 SSE auth signal contract and bounded reactive replay', () => {
    beforeEach(() => {
      jest.useFakeTimers();
    });

    afterEach(() => {
      jest.useRealTimers();
    });

    it('[P0] parses Go S5 mcp_auth_expired payload, waits for SET_AUTH, and replays at most once per turn', async () => {
      const coordinator = createMcpAuthRefreshCoordinator();
      coordinator.setToken('Bearer expired-jwt-1', null);

      const refreshRequests: Array<{
        errorCode?: string;
        tool?: string;
        timeoutMs: number;
      }> = [];
      const abortCurrentStream = jest.fn();
      const clearStreamState = jest.fn();
      const replayTurn = jest.fn();
      const handleAuthCleared = jest.fn();

      const controller = createSharedTurnAuthController<{ prompt: string }>({
        isEnabled: () => true,
        requestAuthRefresh: (meta, timeoutMs) => {
          refreshRequests.push({ ...meta, timeoutMs });
          return coordinator.waitForFreshAuth(
            timeoutMs,
            coordinator.getVersion(),
          );
        },
        handleAuthCleared,
        abortCurrentStream,
        clearStreamState,
        replayTurn,
      });

      const sseFrame = {
        event: 'mcp_auth_expired',
        data: { error_code: 'TOKEN_EXPIRED', tool: 'qltn_lookup_bill' },
      };
      expect(parseMcpAuthSseEvent(sseFrame)).toEqual({
        type: McpAuthSseEventType.AuthExpired,
        errorCode: 'TOKEN_EXPIRED',
        tool: 'qltn_lookup_bill',
      });

      controller.beginTurn({ prompt: 'kiem tra cong no' });
      expect(controller.handleSseEvent(sseFrame)).toBe(true);
      expect(refreshRequests).toEqual([
        {
          errorCode: 'TOKEN_EXPIRED',
          tool: 'qltn_lookup_bill',
          timeoutMs: DefaultAuthRefreshTimeoutMs,
        },
      ]);

      coordinator.setToken('Bearer fresh-jwt-2', Date.now() + 60_000);
      await Promise.resolve();
      await Promise.resolve();

      expect(abortCurrentStream).toHaveBeenCalledTimes(1);
      expect(clearStreamState).not.toHaveBeenCalled();
      jest.advanceTimersByTime(250);
      expect(clearStreamState).toHaveBeenCalledTimes(1);
      expect(replayTurn).toHaveBeenCalledTimes(1);
      expect(replayTurn).toHaveBeenCalledWith({ prompt: 'kiem tra cong no' });

      // Second mcp_auth_expired within the same turn must NOT trigger a second replay.
      expect(controller.handleSseEvent(sseFrame)).toBe(true);
      expect(refreshRequests).toHaveLength(1);
      expect(replayTurn).toHaveBeenCalledTimes(1);
      expect(handleAuthCleared).not.toHaveBeenCalled();

      controller.dispose();
      coordinator.dispose();
    });

    it('[P0] wipes auth immediately with zero replay on Go S5 mcp_auth_cleared payload', () => {
      const coordinator = createMcpAuthRefreshCoordinator();
      coordinator.setToken('Bearer revoked-jwt', null);

      const handleAuthCleared = jest.fn(() => coordinator.clearToken());
      const replayTurn = jest.fn();

      const controller = createSharedTurnAuthController<{ prompt: string }>({
        isEnabled: () => true,
        requestAuthRefresh: jest.fn(),
        handleAuthCleared,
        abortCurrentStream: jest.fn(),
        clearStreamState: jest.fn(),
        replayTurn,
      });

      const clearedFrame = {
        event: 'mcp_auth_cleared',
        data: { error_code: 'CREDENTIAL_REVOKED', tool: 'qltn_lookup_bill' },
      };
      expect(parseMcpAuthSseEvent(clearedFrame)).toEqual({
        type: McpAuthSseEventType.AuthCleared,
        errorCode: 'CREDENTIAL_REVOKED',
        tool: 'qltn_lookup_bill',
      });

      controller.beginTurn({ prompt: 'kiem tra cong no' });
      expect(controller.handleSseEvent(clearedFrame)).toBe(true);
      expect(handleAuthCleared).toHaveBeenCalledWith({
        errorCode: 'CREDENTIAL_REVOKED',
        tool: 'qltn_lookup_bill',
      });
      expect(coordinator.getToken()).toBeNull();
      expect(replayTurn).not.toHaveBeenCalled();

      controller.dispose();
      coordinator.dispose();
    });
  });

  describe('INV-3 boundary guard', () => {
    it('[P0] confirms zero modifications to floating-chat-widget.tsx across PACK-1B', () => {
      const diffOutput = execFileSync(
        'git',
        [
          'diff',
          '--numstat',
          '92efb6251..HEAD',
          '--',
          'web/src/components/floating-chat-widget.tsx',
        ],
        { cwd: repoRoot, encoding: 'utf8' },
      ).trim();

      expect(diffOutput).toBe('');
    });
  });
});
