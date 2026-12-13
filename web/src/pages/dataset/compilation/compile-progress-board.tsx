import { IconFontFill } from '@/components/icon-font';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { GenerateStatus } from '@/constants/knowledge';
import {
  ITraceInfo,
  usePauseDatasetCompilation,
  useResumeDatasetCompilation,
} from '@/hooks/use-dataset-generate';
import { Pause, Play } from 'lucide-react';
import { useCallback } from 'react';
import { useTranslation } from 'react-i18next';

import { ProgressLogPanel } from './progress-log-panel';

type CompileProgressBoardProps = {
  status: GenerateStatus;
  data?: ITraceInfo;
  label: string;
};

// Go-backend compile progress board: surfaces scheduler inflight/backlog
// counts, terminal paused/error states (e.g. 401/402/403), and Pause/Resume
// operator controls.
export function CompileProgressBoard({
  status,
  data,
  label,
}: CompileProgressBoardProps) {
  const { t } = useTranslation();
  const { pauseCompilation, loading: pausing } = usePauseDatasetCompilation();
  const { resumeCompilation, loading: resuming } =
    useResumeDatasetCompilation();

  const compilationState = data?.compilationState ?? '';
  const isPaused = compilationState === 'paused';
  const canPause =
    compilationState === 'running' || compilationState === 'pending';
  const canResume = isPaused || status === GenerateStatus.Failed;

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

  return (
    <div className="grid h-full w-full grid-cols-1 items-center gap-6 p-6 md:grid-cols-[1fr_auto_1fr]">
      <div className="hidden md:block" />
      <div className="flex max-w-md flex-col items-center gap-4 text-center">
        {isPaused ? (
          <div className="flex flex-col items-center gap-2">
            <Badge
              variant="secondary"
              className="border border-state-warning/40 bg-state-warning/10 text-state-warning"
            >
              {t('knowledgeCompilation.statusPaused', {
                defaultValue: 'Paused',
              })}
            </Badge>
            <span className="break-words text-sm text-text-primary">
              {data?.compilationError ||
                t('knowledgeCompilation.pausedDescription', {
                  defaultValue:
                    'Compilation is paused to prevent repeated upstream billing/quota retries.',
                })}
            </span>
          </div>
        ) : status === GenerateStatus.Failed ? (
          <div className="flex flex-col items-center gap-2 text-state-error">
            <IconFontFill name="reparse" className="size-8" />
            <span className="break-words text-sm text-text-primary">
              {data?.compilationError || t('message.operated')}
            </span>
          </div>
        ) : (
          <div className="flex flex-col items-center gap-2 text-text-secondary">
            <span className="text-4xl font-medium text-accent-primary">
              {t('knowledgeCompilation.compiling', {
                defaultValue: 'Compiling…',
              })}
            </span>
            <span>
              {t('knowledgeCompilation.compilingCounts', {
                inflight: data?.inflight ?? 0,
                backlog: data?.backlog ?? 0,
                defaultValue: '{{inflight}} processing / {{backlog}} queued',
              })}
            </span>
          </div>
        )}
        <div className="flex flex-wrap items-center justify-center gap-2 text-text-primary">
          <span>{label}</span>
          {canPause && (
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
          {canResume && (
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
          )}
        </div>
      </div>
      <div className="flex min-h-0 h-full justify-end">
        <ProgressLogPanel progressMsg={data?.progress_msg} />
      </div>
    </div>
  );
}
