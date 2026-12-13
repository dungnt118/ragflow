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

import message from '@/components/ui/message';
import {
  IApplyEmbdMigrationPayload,
  IEmbdMigrationSummary,
  IFlushT0CachePayload,
  IOSSFailoverConfig,
  IOSSFailoverStatus,
  IT0CacheStats,
  applyEmbdMigration,
  flushT0Cache,
  getModelFailoverStatus,
  getT0CacheStats,
  inspectEmbdMigration,
  resetModelFailoverBreakers,
  updateModelFailoverConfig,
} from '@/services/runtime-governance-service';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

export const RuntimeGovernanceKeys = {
  failover: () => ['runtimeGovernance', 'failover'] as const,
  t0CacheStats: () => ['runtimeGovernance', 't0CacheStats'] as const,
  embdMigrationInspect: (verifyDimension: boolean) =>
    ['runtimeGovernance', 'embdMigrationInspect', verifyDimension] as const,
};

export const useFetchModelFailover = () => {
  const { data, isFetching, refetch, isError } = useQuery<IOSSFailoverStatus>({
    queryKey: RuntimeGovernanceKeys.failover(),
    gcTime: 0,
    queryFn: async () => {
      const { data: res } = await getModelFailoverStatus();
      if (!res || res.code !== 0) {
        throw new Error(res?.message || 'Failed to load model failover config');
      }
      return res.data as IOSSFailoverStatus;
    },
  });

  return { data, loading: isFetching, isError, refetch };
};

export const useUpdateModelFailover = () => {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const { mutateAsync, isPending } = useMutation({
    mutationFn: async (config: IOSSFailoverConfig) => {
      const { data: res } = await updateModelFailoverConfig(config);
      if (!res || res.code !== 0) {
        throw new Error(res?.message || 'Failed to update failover config');
      }
      return res.data as IOSSFailoverConfig;
    },
    onSuccess: () => {
      message.success(t('message.modified'));
      queryClient.invalidateQueries({
        queryKey: RuntimeGovernanceKeys.failover(),
      });
    },
  });

  return { updateFailover: mutateAsync, loading: isPending };
};

export const useResetModelFailover = () => {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const { mutateAsync, isPending } = useMutation({
    mutationFn: async () => {
      const { data: res } = await resetModelFailoverBreakers();
      if (!res || res.code !== 0) {
        throw new Error(res?.message || 'Failed to reset circuit breakers');
      }
      return res.data as { cleared?: number };
    },
    onSuccess: () => {
      message.success(t('message.operated'));
      queryClient.invalidateQueries({
        queryKey: RuntimeGovernanceKeys.failover(),
      });
    },
  });

  return { resetFailover: mutateAsync, loading: isPending };
};

export const useFetchT0CacheStats = () => {
  const { data, isFetching, refetch, isError } = useQuery<IT0CacheStats>({
    queryKey: RuntimeGovernanceKeys.t0CacheStats(),
    gcTime: 0,
    queryFn: async () => {
      const { data: res } = await getT0CacheStats();
      if (!res || res.code !== 0) {
        throw new Error(res?.message || 'Failed to load T0 cache stats');
      }
      return res.data as IT0CacheStats;
    },
  });

  return { data, loading: isFetching, isError, refetch };
};

export const useFlushT0Cache = () => {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const { mutateAsync, isPending } = useMutation({
    mutationFn: async (payload?: IFlushT0CachePayload) => {
      const { data: res } = await flushT0Cache(payload);
      if (!res || res.code !== 0) {
        throw new Error(res?.message || 'Failed to flush T0 cache');
      }
      return res.data;
    },
    onSuccess: () => {
      message.success(t('message.operated'));
      queryClient.invalidateQueries({
        queryKey: RuntimeGovernanceKeys.t0CacheStats(),
      });
    },
  });

  return { flushCache: mutateAsync, loading: isPending };
};

export const useInspectEmbdMigration = (verifyDimension = false) => {
  const { data, isFetching, refetch, isError } =
    useQuery<IEmbdMigrationSummary>({
      queryKey: RuntimeGovernanceKeys.embdMigrationInspect(verifyDimension),
      enabled: false,
      gcTime: 0,
      queryFn: async () => {
        const { data: res } = await inspectEmbdMigration({
          verify_dimension: verifyDimension,
        });
        if (!res || res.code !== 0) {
          throw new Error(
            res?.message || 'Failed to inspect legacy embedding IDs',
          );
        }
        return res.data as IEmbdMigrationSummary;
      },
    });

  return { data, loading: isFetching, isError, inspect: refetch };
};

export const useApplyEmbdMigration = () => {
  const { t } = useTranslation();
  const { mutateAsync, isPending, data } = useMutation({
    mutationFn: async (payload: IApplyEmbdMigrationPayload) => {
      const { data: res } = await applyEmbdMigration(payload);
      if (!res || res.code !== 0) {
        throw new Error(res?.message || 'Failed to apply embd_id migration');
      }
      return res.data as IEmbdMigrationSummary;
    },
    onSuccess: () => {
      message.success(t('message.operated'));
    },
  });

  return { applyMigration: mutateAsync, loading: isPending, result: data };
};
