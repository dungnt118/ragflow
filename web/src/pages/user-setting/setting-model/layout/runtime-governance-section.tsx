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

import { ConfirmDeleteDialog } from '@/components/confirm-delete-dialog';
import {
  SelectWithSearch,
  SelectWithSearchFlagOptionType,
} from '@/components/originui/select-with-search';
import { TruncatedText } from '@/components/truncated-text';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { useFetchAllAddedModels } from '@/hooks/use-llm-request';
import {
  useApplyEmbdMigration,
  useFetchModelFailover,
  useFetchT0CacheStats,
  useFlushT0Cache,
  useInspectEmbdMigration,
  useResetModelFailover,
  useUpdateModelFailover,
} from '@/hooks/use-runtime-governance';
import { IOSSFailoverConfig } from '@/services/runtime-governance-service';
import { RefreshCw, RotateCcw, ShieldCheck, Trash2, X } from 'lucide-react';
import { ChangeEvent, useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';

type ChainKind = 'chat' | 'embedding' | 'rerank';

const ChainKinds: Array<{ kind: ChainKind; modelTypeKey: string }> = [
  { kind: 'chat', modelTypeKey: 'chat' },
  { kind: 'embedding', modelTypeKey: 'embedding' },
  { kind: 'rerank', modelTypeKey: 'rerank' },
];

export function RuntimeGovernanceSection() {
  const { t } = useTranslation();

  // Failover config & circuit breaker state.
  const { data: failoverStatus, loading: failoverLoading } =
    useFetchModelFailover();
  const { updateFailover, loading: savingFailover } = useUpdateModelFailover();
  const { resetFailover, loading: resettingFailover } = useResetModelFailover();

  // Added models for selecting fallback chains.
  const { data: addedModels } = useFetchAllAddedModels();

  const [draftConfig, setDraftConfig] = useState<IOSSFailoverConfig>({
    chat: [],
    embedding: [],
    rerank: [],
    cooldown_seconds: 60,
  });

  useEffect(() => {
    if (failoverStatus?.config) {
      setDraftConfig({
        chat: failoverStatus.config.chat ?? [],
        embedding: failoverStatus.config.embedding ?? [],
        rerank: failoverStatus.config.rerank ?? [],
        cooldown_seconds: failoverStatus.config.cooldown_seconds || 60,
      });
    }
  }, [failoverStatus]);

  const modelLabelMap = useMemo(() => {
    const map = new Map<string, string>();
    for (const m of addedModels) {
      map.set(
        m.model_id,
        `${m.name} (${m.instance_name ? `${m.instance_name} · ` : ''}${m.provider_name})`,
      );
    }
    return map;
  }, [addedModels]);

  const optionsByKind = useMemo(() => {
    const build = (typeKey: string): SelectWithSearchFlagOptionType[] =>
      addedModels
        .filter(
          (m) =>
            Array.isArray(m.model_type) &&
            m.model_type.includes(typeKey) &&
            (!m.status || m.status === 'active'),
        )
        .map((m) => ({
          value: m.model_id,
          label: modelLabelMap.get(m.model_id) || m.name,
        }));

    return {
      chat: build('chat'),
      embedding: build('embedding'),
      rerank: build('rerank'),
    };
  }, [addedModels, modelLabelMap]);

  const handleAddBackup = useCallback(
    (kind: ChainKind) => (modelId: string) => {
      if (!modelId) return;
      setDraftConfig((prev) => {
        if (prev[kind].includes(modelId)) return prev;
        return {
          ...prev,
          [kind]: [...prev[kind], modelId],
        };
      });
    },
    [],
  );

  const handleRemoveBackup = useCallback(
    (kind: ChainKind, modelId: string) => () => {
      setDraftConfig((prev) => ({
        ...prev,
        [kind]: prev[kind].filter((id) => id !== modelId),
      }));
    },
    [],
  );

  const handleCooldownChange = useCallback(
    (e: ChangeEvent<HTMLInputElement>) => {
      const next = Number.parseInt(e.target.value || '60', 10);
      setDraftConfig((prev) => ({
        ...prev,
        cooldown_seconds: Number.isFinite(next) ? Math.max(5, next) : 60,
      }));
    },
    [],
  );

  const handleSaveFailover = useCallback(async () => {
    await updateFailover(draftConfig);
  }, [draftConfig, updateFailover]);

  const handleResetBreakers = useCallback(async () => {
    await resetFailover();
  }, [resetFailover]);

  // T0 scoped cache state.
  const {
    data: t0Stats,
    loading: t0Loading,
    refetch: refetchT0Stats,
  } = useFetchT0CacheStats();
  const { flushCache, loading: flushingT0 } = useFlushT0Cache();

  const handleRefreshT0 = useCallback(() => {
    void refetchT0Stats();
  }, [refetchT0Stats]);

  const handleFlushT0 = useCallback(async () => {
    await flushCache({});
  }, [flushCache]);

  // Legacy embd_id zero-reindex migration state.
  const [verifyDimension, setVerifyDimension] = useState(false);
  const {
    data: embdInspectData,
    loading: inspectingEmbd,
    inspect: runEmbdInspect,
  } = useInspectEmbdMigration(verifyDimension);
  const {
    applyMigration,
    loading: applyingEmbd,
    result: applyResult,
  } = useApplyEmbdMigration();

  const migrationSummary = applyResult ?? embdInspectData;

  const handleToggleVerifyDimension = useCallback(
    (checked: boolean | 'indeterminate') => {
      setVerifyDimension(checked === true);
    },
    [],
  );

  const handleInspectEmbd = useCallback(() => {
    void runEmbdInspect();
  }, [runEmbdInspect]);

  const handleDryRunEmbd = useCallback(() => {
    void applyMigration({
      dry_run: true,
      verify_dimension: verifyDimension,
    });
  }, [applyMigration, verifyDimension]);

  const handleApplyEmbd = useCallback(async () => {
    await applyMigration({
      dry_run: false,
      verify_dimension: verifyDimension,
    });
    await runEmbdInspect();
  }, [applyMigration, runEmbdInspect, verifyDimension]);

  const hitRatePct = t0Stats ? (t0Stats.hit_rate * 100).toFixed(1) : '0.0';

  return (
    <section className="space-y-4" data-testid="runtime-governance-section">
      <div className="space-y-1">
        <h3 className="text-lg font-medium text-text-primary">
          {t('setting.runtimeGovernanceTitle')}
        </h3>
        <p className="text-xs text-text-secondary">
          {t('setting.runtimeGovernanceDescription')}
        </p>
      </div>

      {/* Card 1: OSS Model Fallback Chain & Circuit Breakers */}
      <Card
        className="border-border-button bg-bg-card shadow-none"
        data-testid="runtime-failover-card"
      >
        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="min-w-0 space-y-1">
            <CardTitle className="text-base font-medium text-text-primary">
              {t('setting.failoverChainTitle')}
            </CardTitle>
            <CardDescription className="text-xs text-text-secondary">
              {t('setting.failoverChainDescription')}
            </CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="secondary">
              {t('setting.failoverActivations', {
                count: failoverStatus?.stats?.failover_count ?? 0,
              })}
            </Badge>
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={resettingFailover || failoverLoading}
              onClick={handleResetBreakers}
              data-testid="reset-failover-breakers-btn"
            >
              <RotateCcw className="mr-1.5 size-3.5" />
              {t('setting.resetBreakers')}
            </Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
            {ChainKinds.map(({ kind }) => {
              const selectedIds = draftConfig[kind];
              const options = optionsByKind[kind].filter(
                (opt) => !selectedIds.includes(String(opt.value)),
              );
              return (
                <div
                  key={kind}
                  className="space-y-2 rounded-md border border-border-button p-3"
                >
                  <div className="text-xs font-medium uppercase text-text-secondary">
                    {t(`setting.failoverType_${kind}`)}
                  </div>
                  <SelectWithSearch
                    options={options}
                    value=""
                    onChange={handleAddBackup(kind)}
                    placeholder={t('setting.selectBackupModelPlaceholder')}
                    allowClear={false}
                  />
                  <div className="flex flex-wrap gap-1.5">
                    {selectedIds.length === 0 ? (
                      <span className="text-xs text-text-disabled">
                        {t('setting.noBackupModelsConfigured')}
                      </span>
                    ) : (
                      selectedIds.map((id, idx) => (
                        <Badge
                          key={id}
                          variant="secondary"
                          className="flex max-w-full min-w-0 items-center gap-1 pr-1"
                        >
                          <span className="shrink-0 text-[10px] text-text-secondary">
                            #{idx + 1}
                          </span>
                          <TruncatedText className="truncate min-w-0 text-xs">
                            {modelLabelMap.get(id) || id}
                          </TruncatedText>
                          <Button
                            type="button"
                            variant="ghost"
                            size="icon"
                            className="size-4 shrink-0 p-0"
                            onClick={handleRemoveBackup(kind, id)}
                            aria-label={t('common.remove')}
                          >
                            <X className="size-3" />
                          </Button>
                        </Badge>
                      ))
                    )}
                  </div>
                </div>
              );
            })}
          </div>

          <div className="flex flex-wrap items-end justify-between gap-3 border-t border-border-button pt-3">
            <div className="flex items-center gap-2">
              <label className="text-xs text-text-secondary">
                {t('setting.failoverCooldownSeconds')}
              </label>
              <Input
                type="number"
                min={5}
                max={3600}
                className="h-8 w-24"
                value={draftConfig.cooldown_seconds}
                onChange={handleCooldownChange}
                data-testid="failover-cooldown-input"
              />
            </div>
            <Button
              type="button"
              size="sm"
              disabled={savingFailover}
              onClick={handleSaveFailover}
              data-testid="save-failover-config-btn"
            >
              {t('common.save')}
            </Button>
          </div>

          {(failoverStatus?.tripped?.length ?? 0) > 0 && (
            <div className="space-y-1.5 rounded-md border border-state-warning/30 bg-state-warning/10 p-3 text-xs">
              <div className="font-medium text-state-warning">
                {t('setting.trippedBreakersTitle')}
              </div>
              {failoverStatus?.tripped.map((tr) => (
                <div
                  key={tr.model_id}
                  className="flex flex-wrap items-center justify-between gap-2 text-text-primary"
                >
                  <TruncatedText className="truncate min-w-0 font-medium">
                    {modelLabelMap.get(tr.model_id) || tr.model_id}
                  </TruncatedText>
                  <span className="text-text-secondary">
                    {tr.remaining_seconds}s · {tr.reason}
                  </span>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      {/* Card 2: T0 Scoped Response Cache */}
      <Card
        className="border-border-button bg-bg-card shadow-none"
        data-testid="runtime-t0-cache-card"
      >
        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="min-w-0 space-y-1">
            <div className="flex flex-wrap items-center gap-2">
              <CardTitle className="text-base font-medium text-text-primary">
                {t('setting.t0CacheTitle')}
              </CardTitle>
              <Badge
                variant="secondary"
                className={
                  t0Stats?.enabled
                    ? 'text-state-success'
                    : 'text-text-secondary'
                }
              >
                {t0Stats?.enabled
                  ? t('setting.enabled')
                  : t('setting.disabled')}
              </Badge>
            </div>
            <CardDescription className="text-xs text-text-secondary">
              {t('setting.t0CacheDescription')}
            </CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={t0Loading}
              onClick={handleRefreshT0}
              data-testid="refresh-t0-cache-btn"
            >
              <RefreshCw className="mr-1.5 size-3.5" />
              {t('setting.refresh')}
            </Button>
            <ConfirmDeleteDialog
              title={t('setting.t0CacheFlushConfirmTitle')}
              content={{
                node: (
                  <p className="text-sm text-text-secondary">
                    {t('setting.t0CacheFlushConfirmDescription')}
                  </p>
                ),
              }}
              okButtonText={t('setting.flushCache')}
              onOk={handleFlushT0}
              confirmButtonTestId="confirm-flush-t0-cache-btn"
            >
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={flushingT0}
                data-testid="flush-t0-cache-btn"
              >
                <Trash2 className="mr-1.5 size-3.5" />
                {t('setting.flushCache')}
              </Button>
            </ConfirmDeleteDialog>
          </div>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-2 gap-3 text-xs sm:grid-cols-4">
            <div className="rounded-md border border-border-button p-2.5">
              <div className="text-text-secondary">{t('setting.t0Ttl')}</div>
              <div className="mt-1 text-base font-semibold text-text-primary">
                {t0Stats?.ttl_seconds ?? 300}s
              </div>
            </div>
            <div className="rounded-md border border-border-button p-2.5">
              <div className="text-text-secondary">{t('setting.t0Hits')}</div>
              <div className="mt-1 text-base font-semibold text-text-primary">
                {t0Stats?.hits ?? 0}
              </div>
            </div>
            <div className="rounded-md border border-border-button p-2.5">
              <div className="text-text-secondary">{t('setting.t0Misses')}</div>
              <div className="mt-1 text-base font-semibold text-text-primary">
                {t0Stats?.misses ?? 0}
              </div>
            </div>
            <div className="rounded-md border border-border-button p-2.5">
              <div className="text-text-secondary">
                {t('setting.t0HitRate')}
              </div>
              <div className="mt-1 text-base font-semibold text-accent-primary">
                {hitRatePct}%
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Card 3: Legacy embd_id Zero-Reindex Migration */}
      <Card
        className="border-border-button bg-bg-card shadow-none"
        data-testid="runtime-embd-migration-card"
      >
        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="min-w-0 space-y-1">
            <CardTitle className="flex items-center gap-1.5 text-base font-medium text-text-primary">
              <ShieldCheck className="size-4 text-accent-primary" />
              {t('setting.embdMigrationTitle')}
            </CardTitle>
            <CardDescription className="text-xs text-text-secondary">
              {t('setting.embdMigrationDescription')}
            </CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={inspectingEmbd}
              onClick={handleInspectEmbd}
              data-testid="inspect-embd-migration-btn"
            >
              {t('setting.inspectLegacyDatasets')}
            </Button>
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={applyingEmbd}
              onClick={handleDryRunEmbd}
              data-testid="dry-run-embd-migration-btn"
            >
              {t('setting.dryRun')}
            </Button>
            <ConfirmDeleteDialog
              title={t('setting.embdMigrationApplyConfirmTitle')}
              content={{
                node: (
                  <p className="text-sm text-text-secondary">
                    {t('setting.embdMigrationApplyConfirmDescription')}
                  </p>
                ),
              }}
              okButtonText={t('setting.applyMigration')}
              onOk={handleApplyEmbd}
              confirmButtonTestId="confirm-apply-embd-migration-btn"
            >
              <Button
                type="button"
                size="sm"
                disabled={applyingEmbd}
                data-testid="apply-embd-migration-btn"
              >
                {t('setting.applyMigration')}
              </Button>
            </ConfirmDeleteDialog>
          </div>
        </CardHeader>
        <CardContent className="space-y-3">
          <label className="flex cursor-pointer items-center gap-2 text-xs text-text-secondary">
            <Checkbox
              checked={verifyDimension}
              onCheckedChange={handleToggleVerifyDimension}
            />
            <span>{t('setting.verifyVectorDimensions')}</span>
          </label>

          {migrationSummary && (
            <div className="space-y-2">
              <div className="flex flex-wrap items-center gap-2 text-xs">
                <Badge variant="secondary">
                  Total: {migrationSummary.total}
                </Badge>
                <Badge variant="secondary">
                  Ready: {migrationSummary.ready}
                </Badge>
                <Badge variant="secondary">
                  Updated: {migrationSummary.updated}
                </Badge>
                <Badge variant="secondary">
                  Skipped: {migrationSummary.skipped}
                </Badge>
              </div>
              {migrationSummary.items.length > 0 && (
                <div className="max-h-56 overflow-auto rounded-md border border-border-button">
                  <table className="w-full text-left text-xs">
                    <thead className="border-b border-border-button bg-bg-input text-text-secondary">
                      <tr>
                        <th className="px-3 py-2">{t('common.name')}</th>
                        <th className="px-3 py-2">embd_id</th>
                        <th className="px-3 py-2">
                          {t('setting.targetModel')}
                        </th>
                        <th className="px-3 py-2">{t('setting.status')}</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-border-button">
                      {migrationSummary.items.map((item) => (
                        <tr key={item.dataset_id}>
                          <td className="max-w-44 px-3 py-2">
                            <TruncatedText className="truncate font-medium text-text-primary">
                              {item.dataset_name}
                            </TruncatedText>
                          </td>
                          <td className="max-w-52 px-3 py-2">
                            <TruncatedText className="truncate text-text-secondary">
                              {item.current_embd_id}
                            </TruncatedText>
                          </td>
                          <td className="max-w-44 px-3 py-2">
                            <TruncatedText className="truncate text-text-secondary">
                              {item.target_model_name || '-'}
                            </TruncatedText>
                          </td>
                          <td className="px-3 py-2">
                            <Badge variant="secondary">{item.status}</Badge>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          )}
        </CardContent>
      </Card>
    </section>
  );
}
