import { ConfirmDeleteDialog } from '@/components/confirm-delete-dialog';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { useResyncDatasetIndex } from '@/hooks/use-dataset-generate';
import { RefreshCw } from 'lucide-react';
import { useCallback } from 'react';
import { useTranslation } from 'react-i18next';

interface RebuildDatasetIndexCardProps {
  datasetId: string;
}

export function RebuildDatasetIndexCard({
  datasetId,
}: RebuildDatasetIndexCardProps) {
  const { t } = useTranslation();
  const { rebuildIndex, loading } = useResyncDatasetIndex();

  const handleConfirm = useCallback(async () => {
    await rebuildIndex({ datasetId, deleteExisting: true });
  }, [datasetId, rebuildIndex]);

  return (
    <Card
      className="border-border-button bg-bg-card shadow-none"
      data-testid="rebuild-dataset-index-card"
    >
      <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0 space-y-1">
          <CardTitle className="text-base font-medium text-text-primary">
            {t('knowledgeConfiguration.rebuildDatasetIndexTitle')}
          </CardTitle>
          <CardDescription className="text-xs text-text-secondary">
            {t('knowledgeConfiguration.rebuildDatasetIndexDescription')}
          </CardDescription>
        </div>
        <ConfirmDeleteDialog
          title={t('knowledgeConfiguration.rebuildDatasetIndexConfirmTitle')}
          content={{
            node: (
              <p className="text-sm text-text-secondary">
                {t(
                  'knowledgeConfiguration.rebuildDatasetIndexConfirmDescription',
                )}
              </p>
            ),
          }}
          okButtonText={t('knowledgeConfiguration.rebuildDatasetIndexAction')}
          onOk={handleConfirm}
          confirmButtonTestId="confirm-rebuild-dataset-index-btn"
        >
          <Button
            type="button"
            variant="outline"
            disabled={loading}
            data-testid="rebuild-dataset-index-btn"
          >
            <RefreshCw className="mr-1.5 size-4" />
            {t('knowledgeConfiguration.rebuildDatasetIndexAction')}
          </Button>
        </ConfirmDeleteDialog>
      </CardHeader>
      <CardContent className="pt-0 text-xs text-text-secondary">
        {t('knowledgeConfiguration.rebuildDatasetIndexHint')}
      </CardContent>
    </Card>
  );
}
