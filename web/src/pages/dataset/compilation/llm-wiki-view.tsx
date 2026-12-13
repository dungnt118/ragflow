import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { GenerateType } from '@/constants/knowledge';
import {
  useGenerateStatus,
  usePauseDatasetCompilation,
  useResumeDatasetCompilation,
  useTraceRunData,
} from '@/hooks/use-dataset-generate';
import {
  useFetchArtifactTopicList,
  useFetchKnowledgeBaseConfiguration,
} from '@/hooks/use-knowledge-request';
import { Pause, Play } from 'lucide-react';
import { useCallback, useState } from 'react';
import { useTranslation } from 'react-i18next';

import {
  CompilationViewLayout,
  CompilationViewProps,
} from './compilation-view-layout';
import { LeftPanelTab, ViewMode } from './constants';
import CompilationEmptyState from './empty-state';
import { useCompilationArtifact } from './hooks/use-compilation-artifact';
import { useRunEndEffect } from './hooks/use-run-end-effect';
import { CompilationLoadingCard } from './loading-card';
import { WikiLeftPanel } from './wiki-left-panel';
import { WikiDetailContent } from '@/ee/pages/dataset/compilation/wiki-detail-content';

export function LlmWikiView(viewProps: CompilationViewProps) {
  const { t } = useTranslation();
  const [leftTab, setLeftTab] = useState<LeftPanelTab>(LeftPanelTab.Contents);
  useFetchKnowledgeBaseConfiguration();
  const { topics, loading: topicListLoading } = useFetchArtifactTopicList();
  const { selectedArtifact, handleSelectArtifact, clearSelectedArtifact } =
    useCompilationArtifact();

  const { data: artifactRunData } = useTraceRunData(GenerateType.Artifact);
  const { status: artifactStatus } = useGenerateStatus(artifactRunData);
  const { pauseCompilation, loading: pausing } = usePauseDatasetCompilation();
  const { resumeCompilation, loading: resuming } =
    useResumeDatasetCompilation();

  useRunEndEffect(artifactStatus);

  const handleLeftTabChange = useCallback((value: string) => {
    setLeftTab(value as LeftPanelTab);
  }, []);

  const handlePause = useCallback(() => {
    void pauseCompilation(
      t('knowledgeCompilation.manualPauseReason', {
        defaultValue: 'Paused by operator from console',
      }),
    );
  }, [pauseCompilation, t]);

  const handleResume = useCallback(() => {
    void resumeCompilation();
  }, [resumeCompilation]);

  const isLoading = topicListLoading && topics.length === 0;
  const isEmpty = topics.length === 0 && !topicListLoading;
  const compilationState = artifactRunData?.compilationState ?? '';
  const showStateBar =
    !isEmpty &&
    (compilationState === 'paused' ||
      compilationState === 'running' ||
      compilationState === 'pending');

  if (isLoading) {
    return (
      <CompilationViewLayout {...viewProps}>
        <CompilationLoadingCard />
      </CompilationViewLayout>
    );
  }

  if (isEmpty) {
    return (
      <CompilationViewLayout {...viewProps}>
        <CompilationEmptyState type={ViewMode.LlmWiki} data={artifactRunData} />
      </CompilationViewLayout>
    );
  }

  return (
    <CompilationViewLayout
      {...viewProps}
      defaultLeftSize={25}
      showRightPanel={Boolean(selectedArtifact)}
      navigation={
        <WikiLeftPanel
          tab={leftTab}
          onTabChange={handleLeftTabChange}
          selectedArtifact={selectedArtifact}
          onSelectArtifact={handleSelectArtifact}
          onClearArtifact={clearSelectedArtifact}
        />
      }
    >
      {showStateBar && (
        <div
          className="mb-3 flex flex-wrap items-center justify-between gap-2 rounded-md border border-border-button bg-bg-card px-3 py-2 text-xs"
          data-testid="wiki-compilation-banner"
        >
          <div className="flex min-w-0 items-center gap-2">
            <Badge
              variant="secondary"
              className={
                compilationState === 'paused'
                  ? 'border border-state-warning/40 bg-state-warning/10 text-state-warning'
                  : 'bg-accent-primary/10 text-accent-primary'
              }
            >
              {compilationState === 'paused'
                ? t('knowledgeCompilation.statusPaused', {
                    defaultValue: 'Paused',
                  })
                : t('knowledgeCompilation.compiling', {
                    defaultValue: 'Compiling…',
                  })}
            </Badge>
            <span className="truncate text-text-secondary">
              {artifactRunData?.compilationError ||
                `${artifactRunData?.inflight ?? 0} processing / ${artifactRunData?.backlog ?? 0} queued`}
            </span>
          </div>
          <div className="flex shrink-0 items-center gap-2">
            {compilationState === 'paused' ? (
              <Button
                type="button"
                size="sm"
                disabled={resuming}
                onClick={handleResume}
                data-testid="resume-compilation-btn"
              >
                <Play className="mr-1.5 size-3.5" />
                {t('knowledgeCompilation.resume', { defaultValue: 'Resume' })}
              </Button>
            ) : (
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={pausing}
                onClick={handlePause}
                data-testid="pause-compilation-btn"
              >
                <Pause className="mr-1.5 size-3.5" />
                {t('knowledgeCompilation.pause', { defaultValue: 'Pause' })}
              </Button>
            )}
          </div>
        </div>
      )}
      {selectedArtifact && (
        <WikiDetailContent
          selectedArtifact={selectedArtifact}
          onSelectArtifact={handleSelectArtifact}
        />
      )}
    </CompilationViewLayout>
  );
}
