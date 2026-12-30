import { SharedFrom } from '@/constants/chat';
import { useSharedTurnAuthReplay } from '@/ext/mcp-auth-bridge';
import { useSetModalState } from '@/hooks/common-hooks';
import { useFetchExternalAgentInputs } from '@/hooks/use-agent-request';
import { useDynamicMcpAuthBridge } from '@/hooks/use-dynamic-mcp-auth-bridge';
import { IEventList } from '@/hooks/use-send-message';
import {
  buildRequestBody,
  useSendAgentMessage,
} from '@/pages/agent/chat/use-send-agent-message';
import { BeginQuery } from '@/pages/agent/interface';
import { isEmpty } from 'lodash';
import trim from 'lodash/trim';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'react-router';
import { AgentDialogueMode } from '../constant';

export const useSendButtonDisabled = (value: string) => {
  return trim(value) === '';
};

const DATA_PREFIX = 'data_';
const TASK_MODE_AUTH_GRACE_MS = 500;

interface SharedChatSearchParams {
  from: SharedFrom;
  sharedId: string | null;
  release: string | null;
  locale: string | null;
  theme: string | null;
  manualAuth: boolean;
  streamToolNarration: 'true' | 'false' | null;
  data: Record<string, string>;
  visibleAvatar: boolean;
}

export const useGetSharedChatSearchParams = () => {
  const [searchParams] = useSearchParams();
  const data = Object.fromEntries(
    Array.from(searchParams.entries())
      .filter(([key]) => key.startsWith(DATA_PREFIX))
      .map(([key, value]) => [key.replace(DATA_PREFIX, ''), value]),
  );
  const manualAuthParam = searchParams.get('manual_auth');
  const rawNarration = searchParams
    .get('stream_tool_narration')
    ?.trim()
    .toLowerCase();
  const streamToolNarration =
    rawNarration === 'true' || rawNarration === 'false' ? rawNarration : null;
  return {
    from: searchParams.get('from') as SharedFrom,
    sharedId: searchParams.get('shared_id'),
    release: searchParams.get('release'),
    locale: searchParams.get('locale'),
    theme: searchParams.get('theme'),
    manualAuth: manualAuthParam === '1' || manualAuthParam === 'true',
    streamToolNarration,
    data,
    visibleAvatar: searchParams.get('visible_avatar')
      ? searchParams.get('visible_avatar') !== '1'
      : true,
  } as SharedChatSearchParams;
};

export const useSendNextSharedMessage = (
  addEventList: (data: IEventList, messageId: string) => void,
  onClearAuth?: () => void,
) => {
  const {
    from,
    sharedId: conversationId,
    release,
    manualAuth,
    streamToolNarration,
  } = useGetSharedChatSearchParams();
  const botType = from === SharedFrom.Agent ? 'agentbots' : 'chatbots';
  const releaseEnabled = release === 'true';
  const urlQueryParams = new URLSearchParams();
  if (releaseEnabled) {
    urlQueryParams.set('release', 'true');
  }
  if (streamToolNarration !== null) {
    urlQueryParams.set('stream_tool_narration', streamToolNarration);
  }
  const querySuffix = urlQueryParams.toString();
  const url = `/api/v1/${botType}/${conversationId}/completions${querySuffix ? `?${querySuffix}` : ''}`;
  const { data: inputsData, loading: inputsLoading } =
    useFetchExternalAgentInputs({
      release: releaseEnabled,
    });

  const configLoaded =
    Boolean(inputsData?.title !== undefined) && !inputsLoading;
  const dynamicAuthEnabled = Boolean(
    from === SharedFrom.Agent &&
    inputsData?.widget_auth_config?.dynamic_mcp_auth_enabled,
  );
  const isInIframe =
    typeof window !== 'undefined' &&
    Boolean(window.parent) &&
    window.parent !== window;
  const showManualAuthControl =
    dynamicAuthEnabled && (!isInIframe || manualAuth);

  const hardResetRef = useRef<(() => void) | undefined>(undefined);
  const turn = useSharedTurnAuthReplay<any>();
  const onClearAuthRef = useRef(onClearAuth);
  onClearAuthRef.current = onClearAuth;
  const handleBridgeClear = useCallback(() => {
    turn.resetTurn();
    hardResetRef.current?.();
    onClearAuthRef.current?.();
  }, [turn]);

  const { getExtraHeaders, hasAuth, setManualAuth, clearManualAuth, ...auth } =
    useDynamicMcpAuthBridge({
      enabled: dynamicAuthEnabled,
      agentId: conversationId,
      allowedParentOrigins:
        inputsData?.widget_auth_config?.allowed_parent_origins,
      configLoaded,
      onClearAuth: handleBridgeClear,
    });

  const [params, setParams] = useState<BeginQuery[]>([]);
  const sendedTaskMessage = useRef(false);

  const isTaskMode = inputsData.mode === AgentDialogueMode.Task;

  const {
    visible: parameterDialogVisible,
    hideModal: hideParameterDialog,
    showModal: showParameterDialog,
  } = useSetModalState();

  const { handlePressEnter, hardResetForLogout, ...ret } = useSendAgentMessage({
    url,
    addEventList,
    beginParams: params,
    isShared: true,
    isTaskMode,
    releaseMode: releaseEnabled,
    getExtraHeaders,
    onSseEvent: turn.handleSseEvent,
  });

  hardResetRef.current = hardResetForLogout;
  turn.bindRuntime({ enabled: dynamicAuthEnabled, ...auth, ...ret });

  const ok = useCallback(
    (params: BeginQuery[]) => {
      if (isTaskMode) {
        const msgBody = buildRequestBody('');
        turn.beginTurn({ message: msgBody, beginInputs: params });
        ret.sendMessage({
          message: msgBody,
          beginInputs: params,
        });
      } else {
        setParams(params);
      }

      hideParameterDialog();
    },
    [hideParameterDialog, isTaskMode, ret, turn],
  );

  const onPressEnter = useCallback(() => {
    const draft = ret.value;
    if (handlePressEnter()) {
      turn.beginTurn({ message: buildRequestBody(draft), beginInputs: params });
    }
  }, [handlePressEnter, params, ret.value, turn]);

  useEffect(() => {
    if (
      !configLoaded ||
      !isTaskMode ||
      !isEmpty(inputsData?.inputs) ||
      sendedTaskMessage.current
    ) {
      return;
    }

    const isInIframe =
      typeof window !== 'undefined' &&
      Boolean(window.parent) &&
      window.parent !== window;

    if (!isInIframe || !dynamicAuthEnabled || hasAuth) {
      sendedTaskMessage.current = true;
      ok([]);
      return;
    }

    // In task mode with dynamic auth enabled inside an iframe, allow up to 500ms
    // for parent SET_AUTH before auto-starting; StrictMode cleanup cancels cleanly.
    const timer = window.setTimeout(() => {
      if (!sendedTaskMessage.current) {
        sendedTaskMessage.current = true;
        ok([]);
      }
    }, TASK_MODE_AUTH_GRACE_MS);

    return () => {
      window.clearTimeout(timer);
    };
  }, [
    configLoaded,
    dynamicAuthEnabled,
    hasAuth,
    inputsData?.inputs,
    isTaskMode,
    ok,
  ]);

  return {
    ...ret,
    sendFormMessage: turn.sendFormMessage,
    hardResetForLogout,
    hasError: false,
    parameterDialogVisible,
    inputsData,
    isTaskMode,
    hideParameterDialog,
    showParameterDialog,
    ok,
    handlePressEnter: onPressEnter,
    dynamicAuthEnabled,
    hasDynamicAuth: hasAuth,
    setManualAuth,
    clearManualAuth,
    showManualAuthControl,
  };
};
