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

import api from '@/utils/api';
import { registerNextServer } from '@/utils/register-server';

export interface IOSSFailoverConfig {
  chat: string[];
  embedding: string[];
  rerank: string[];
  cooldown_seconds: number;
}

export interface ITrippedModelState {
  model_id: string;
  reason: string;
  tripped_at: number;
  expires_at: number;
  remaining_seconds: number;
}

export interface IOSSFailoverStats {
  failover_count: number;
  last_failover_at?: number;
  last_from_model?: string;
  last_to_model?: string;
}

export interface IOSSFailoverStatus {
  config: IOSSFailoverConfig;
  tripped: ITrippedModelState[];
  stats: IOSSFailoverStats;
}

export interface IT0CacheStats {
  enabled: boolean;
  ttl_seconds: number;
  hits: number;
  misses: number;
  hit_rate: number;
}

export interface IEmbdMigrationItem {
  dataset_id: string;
  dataset_name: string;
  current_embd_id: string;
  current_tenant_embd_id?: string;
  target_model_id?: string;
  target_model_name?: string;
  target_provider_name?: string;
  indexed_dimension?: number;
  target_dimension?: number;
  chunk_num: number;
  status:
    | 'already_migrated'
    | 'ready'
    | 'unmatched'
    | 'dimension_mismatch'
    | 'migrated';
  reason?: string;
}

export interface IEmbdMigrationSummary {
  dry_run: boolean;
  total: number;
  ready: number;
  updated: number;
  skipped: number;
  items: IEmbdMigrationItem[];
}

export interface IApplyEmbdMigrationPayload {
  dry_run?: boolean;
  dataset_ids?: string[];
  verify_dimension?: boolean;
}

export interface IFlushT0CachePayload {
  app_type?: string;
  app_id?: string;
}

const methods = {
  getModelFailover: {
    url: api.modelFailover,
    method: 'get',
  },
  updateModelFailover: {
    url: api.modelFailover,
    method: 'put',
  },
  resetModelFailover: {
    url: api.modelFailoverReset,
    method: 'post',
  },
  inspectEmbdMigration: {
    url: api.embdMigrationInspect,
    method: 'get',
  },
  applyEmbdMigration: {
    url: api.embdMigrationApply,
    method: 'post',
  },
  getT0CacheStats: {
    url: api.t0CacheStats,
    method: 'get',
  },
  flushT0Cache: {
    url: api.t0CacheFlush,
    method: 'post',
  },
} as const;

const runtimeGovernanceService =
  registerNextServer<keyof typeof methods>(methods);

export const getModelFailoverStatus = () =>
  runtimeGovernanceService.getModelFailover({}, true);

export const updateModelFailoverConfig = (data: IOSSFailoverConfig) =>
  runtimeGovernanceService.updateModelFailover({ data }, true);

export const resetModelFailoverBreakers = () =>
  runtimeGovernanceService.resetModelFailover({ data: {} }, true);

export const inspectEmbdMigration = (params?: {
  dataset_ids?: string;
  verify_dimension?: boolean;
}) => runtimeGovernanceService.inspectEmbdMigration({ params }, true);

export const applyEmbdMigration = (data: IApplyEmbdMigrationPayload) =>
  runtimeGovernanceService.applyEmbdMigration({ data }, true);

export const getT0CacheStats = () =>
  runtimeGovernanceService.getT0CacheStats({}, true);

export const flushT0Cache = (data?: IFlushT0CachePayload) =>
  runtimeGovernanceService.flushT0Cache({ data: data ?? {} }, true);

export default runtimeGovernanceService;
