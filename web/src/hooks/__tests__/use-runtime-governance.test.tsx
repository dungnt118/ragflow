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

import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import { createElement } from 'react';
import {
  RuntimeGovernanceKeys,
  useApplyEmbdMigration,
  useFetchModelFailover,
  useFetchT0CacheStats,
  useFlushT0Cache,
  useInspectEmbdMigration,
  useResetModelFailover,
  useUpdateModelFailover,
} from '../use-runtime-governance';

const mockGetModelFailoverStatus = jest.fn();
const mockUpdateModelFailoverConfig = jest.fn();
const mockResetModelFailoverBreakers = jest.fn();
const mockGetT0CacheStats = jest.fn();
const mockFlushT0Cache = jest.fn();
const mockInspectEmbdMigration = jest.fn();
const mockApplyEmbdMigration = jest.fn();

jest.mock('@/services/runtime-governance-service', () => ({
  getModelFailoverStatus: (...args: any[]) =>
    mockGetModelFailoverStatus(...args),
  updateModelFailoverConfig: (...args: any[]) =>
    mockUpdateModelFailoverConfig(...args),
  resetModelFailoverBreakers: (...args: any[]) =>
    mockResetModelFailoverBreakers(...args),
  getT0CacheStats: (...args: any[]) => mockGetT0CacheStats(...args),
  flushT0Cache: (...args: any[]) => mockFlushT0Cache(...args),
  inspectEmbdMigration: (...args: any[]) => mockInspectEmbdMigration(...args),
  applyEmbdMigration: (...args: any[]) => mockApplyEmbdMigration(...args),
}));

jest.mock('@/components/ui/message', () => ({
  __esModule: true,
  default: {
    success: jest.fn(),
    error: jest.fn(),
  },
}));

jest.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

function createWrapper() {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });
  const Wrapper = ({ children }: { children?: any }) =>
    createElement(QueryClientProvider, { client: queryClient }, children);
  return { queryClient, wrapper: Wrapper };
}

describe('use-runtime-governance', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  it('builds stable query keys', () => {
    expect(RuntimeGovernanceKeys.failover()).toEqual([
      'runtimeGovernance',
      'failover',
    ]);
    expect(RuntimeGovernanceKeys.t0CacheStats()).toEqual([
      'runtimeGovernance',
      't0CacheStats',
    ]);
    expect(RuntimeGovernanceKeys.embdMigrationInspect(true)).toEqual([
      'runtimeGovernance',
      'embdMigrationInspect',
      true,
    ]);
  });

  it('fetches, updates, and resets OSS model failover config', async () => {
    const statusPayload = {
      config: {
        chat: ['gpt-backup'],
        embedding: [],
        rerank: [],
        cooldown_seconds: 60,
      },
      tripped: [],
      stats: { failover_count: 2 },
    };
    mockGetModelFailoverStatus.mockResolvedValue({
      data: { code: 0, data: statusPayload },
    });
    mockUpdateModelFailoverConfig.mockResolvedValue({
      data: { code: 0, data: statusPayload.config },
    });
    mockResetModelFailoverBreakers.mockResolvedValue({
      data: { code: 0, data: { cleared: 1 } },
    });

    const { queryClient, wrapper } = createWrapper();
    const invalidateSpy = jest.spyOn(queryClient, 'invalidateQueries');

    const { result: fetchHook } = renderHook(() => useFetchModelFailover(), {
      wrapper,
    });
    await waitFor(() => expect(fetchHook.current.data).toEqual(statusPayload));

    const { result: updateHook } = renderHook(() => useUpdateModelFailover(), {
      wrapper,
    });
    await act(async () => {
      await updateHook.current.updateFailover(statusPayload.config);
    });
    expect(mockUpdateModelFailoverConfig).toHaveBeenCalledWith(
      statusPayload.config,
    );
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: RuntimeGovernanceKeys.failover(),
    });

    const { result: resetHook } = renderHook(() => useResetModelFailover(), {
      wrapper,
    });
    await act(async () => {
      await resetHook.current.resetFailover();
    });
    expect(mockResetModelFailoverBreakers).toHaveBeenCalledTimes(1);
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: RuntimeGovernanceKeys.failover(),
    });
  });

  it('fetches and flushes T0 cache stats', async () => {
    const statsPayload = {
      enabled: true,
      ttl_seconds: 300,
      hits: 14,
      misses: 6,
      hit_rate: 0.7,
    };
    mockGetT0CacheStats.mockResolvedValue({
      data: { code: 0, data: statsPayload },
    });
    mockFlushT0Cache.mockResolvedValue({
      data: { code: 0, data: { flushed: 14 } },
    });

    const { queryClient, wrapper } = createWrapper();
    const invalidateSpy = jest.spyOn(queryClient, 'invalidateQueries');

    const { result: statsHook } = renderHook(() => useFetchT0CacheStats(), {
      wrapper,
    });
    await waitFor(() => expect(statsHook.current.data).toEqual(statsPayload));

    const { result: flushHook } = renderHook(() => useFlushT0Cache(), {
      wrapper,
    });
    await act(async () => {
      await flushHook.current.flushCache({});
    });
    expect(mockFlushT0Cache).toHaveBeenCalledWith({});
    expect(invalidateSpy).toHaveBeenCalledWith({
      queryKey: RuntimeGovernanceKeys.t0CacheStats(),
    });
  });

  it('inspects and applies legacy embd_id migration on explicit trigger', async () => {
    const summaryPayload = {
      dry_run: true,
      total: 3,
      ready: 2,
      updated: 0,
      skipped: 1,
      items: [],
    };
    mockInspectEmbdMigration.mockResolvedValue({
      data: { code: 0, data: summaryPayload },
    });
    mockApplyEmbdMigration.mockResolvedValue({
      data: {
        code: 0,
        data: { ...summaryPayload, dry_run: false, updated: 2 },
      },
    });

    const { wrapper } = createWrapper();
    const { result: inspectHook } = renderHook(
      () => useInspectEmbdMigration(true),
      { wrapper },
    );
    expect(mockInspectEmbdMigration).not.toHaveBeenCalled();

    await act(async () => {
      await inspectHook.current.inspect();
    });
    expect(mockInspectEmbdMigration).toHaveBeenCalledWith({
      verify_dimension: true,
    });

    const { result: applyHook } = renderHook(() => useApplyEmbdMigration(), {
      wrapper,
    });
    await act(async () => {
      await applyHook.current.applyMigration({
        dry_run: false,
        verify_dimension: true,
      });
    });
    expect(mockApplyEmbdMigration).toHaveBeenCalledWith({
      dry_run: false,
      verify_dimension: true,
    });
  });
});
