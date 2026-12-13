import { PageFrame } from '@/components/page-frame';
import { SettingsFormContainer } from '@/components/settings-form-container';
import { ButtonLoading } from '@/components/ui/button';
import { useFetchAgent, useSaveAgent } from '@/hooks/use-agent-request';
import { hasManagePermissionPermission } from '@/ee/utils/permission-util';
import { useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { useBuildDslData } from '../hooks/use-build-dsl';
import {
  AgentSettingId,
  SettingForm,
  SettingFormSchemaType,
} from './setting-form';

export default function AgentSetting() {
  const { t } = useTranslation();
  const { saveAgent, loading } = useSaveAgent();
  const { data: agent } = useFetchAgent();
  const { buildDslData } = useBuildDslData();
  const readOnly = !hasManagePermissionPermission(
    agent.operator_permission ?? 0,
  );

  const submit = useCallback(
    async (values: SettingFormSchemaType) => {
      const { feedback_config, ...rest } = values;
      const currentDsl = buildDslData();
      await saveAgent({
        ...rest,
        dsl: {
          ...currentDsl,
          feedback_config,
        },
      });
    },
    [buildDslData, saveAgent],
  );

  return (
    <PageFrame className="overflow-y-auto">
      <SettingsFormContainer className="p-5">
        <header className="pb-8">
          <h1 className="text-xl font-semibold text-text-primary">
            {t('flow.setting')}
          </h1>
        </header>
        <SettingForm submit={submit} readOnly={readOnly} />
        {!readOnly && (
          <footer className="mt-8 flex justify-end">
            <ButtonLoading
              type="submit"
              form={AgentSettingId}
              loading={loading}
            >
              {t('common.save')}
            </ButtonLoading>
          </footer>
        )}
      </SettingsFormContainer>
    </PageFrame>
  );
}
