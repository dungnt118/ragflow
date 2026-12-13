import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';

import {
  LucideBookText,
  LucideFolderOpen,
  LucideLogs,
  LucideSettings,
  LucideTextSearch,
} from 'lucide-react';

import {
  SecondarySidebar,
  SecondarySidebarMenu,
} from '@/components/secondary-sidebar';
import { useDatasetSidebarExtraItems } from '@/ee/hooks/use-dataset-sidebar-extra-items';
import { useDetailSidebarNavigation } from '@/hooks/logic-hooks/navigate-hooks';
import { useSecondPathName } from '@/hooks/route-hook';
import { Routes } from '@/routes';

import { RunningStatus, RunningStatusOld } from '@/constants/knowledge';
import { IDataset } from '@/interfaces/database/dataset';
import { useParams } from 'react-router';

type DatasetSidebarProps = {
  dataset: IDataset;
  onCollapse: () => void;
  onMenuSelect: () => void;
};

export function DatasetSidebar({
  dataset: data,
  onCollapse,
  onMenuSelect,
}: DatasetSidebarProps) {
  const pathName = useSecondPathName();
  const { id } = useParams();
  const { t } = useTranslation();
  const { locationState, onBack } = useDetailSidebarNavigation(Routes.Datasets);
  const extraItems = useDatasetSidebarExtraItems();

  const connectors = data?.connectors ?? [];
  const hasFailedConnector = connectors.some(
    (c) =>
      c.status === RunningStatus.FAIL ||
      (c.status as string) === RunningStatusOld.FAIL,
  );
  const hasStoppedConnector = connectors.some(
    (c) =>
      c.status === RunningStatus.CANCEL ||
      (c.status as string) === RunningStatusOld.CANCEL,
  );

  const items = useMemo(() => {
    const connectorDot = hasFailedConnector ? (
      <span
        className="ml-auto size-2 rounded-full bg-state-error shrink-0"
        aria-label="Sync failed"
      />
    ) : hasStoppedConnector ? (
      <span
        className="ml-auto size-2 rounded-full bg-state-warning shrink-0"
        aria-label="Sync stopped"
      />
    ) : null;

    const list = [
      {
        icon: <LucideFolderOpen className="size-4 shrink-0" />,
        label: t(`knowledgeDetails.subbarFiles`),
        key: Routes.Files,
      },
      {
        icon: <LucideTextSearch className="size-4 shrink-0" />,
        label: t(`knowledgeDetails.testing`),
        key: Routes.DatasetTesting,
      },
      {
        icon: <LucideLogs className="size-4 shrink-0" />,
        label: connectorDot ? (
          <span className="flex w-full items-center gap-2 min-w-0">
            <span className="truncate">{t(`knowledgeDetails.overview`)}</span>
            {connectorDot}
          </span>
        ) : (
          t(`knowledgeDetails.overview`)
        ),
        key: Routes.DataSetOverview,
      },
      {
        icon: <LucideSettings className="size-4 shrink-0" />,
        label: connectorDot ? (
          <span className="flex w-full items-center gap-2 min-w-0">
            <span className="truncate">{t('common.configuration')}</span>
            {connectorDot}
          </span>
        ) : (
          t('common.configuration')
        ),
        key: Routes.DataSetSetting,
      },
      {
        icon: <LucideBookText className="size-4 shrink-0" />,
        label: 'Artifacts',
        key: Routes.Compilation,
      },
    ];

    return [...list, ...extraItems].map((item) => ({
      ...item,
      active: `/${pathName}` === item.key,
      to: `${Routes.DatasetBase}${item.key}/${id}`,
      state: locationState,
      onSelect: onMenuSelect,
    }));
  }, [
    extraItems,
    hasFailedConnector,
    hasStoppedConnector,
    id,
    locationState,
    onMenuSelect,
    pathName,
    t,
  ]);

  return (
    <SecondarySidebar title={data.name} onBack={onBack} onCollapse={onCollapse}>
      <SecondarySidebarMenu items={items} navigationLabel={data.name} />
    </SecondarySidebar>
  );
}
