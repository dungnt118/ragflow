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

import CopyToClipboard from '@/components/copy-to-clipboard';
import FeedbackDialog from '@/components/feedback-dialog';
import { FeedbackSummaryBadge } from '@/components/feedback-summary-badge';
import PdfSheet from '@/components/pdf-drawer';
import { useClickDrawer } from '@/components/pdf-drawer/hooks';
import { Modal } from '@/components/ui/modal/modal';
import { Spin } from '@/components/ui/spin';
import { MessageType, SharedFrom } from '@/constants/chat';
import {
  useFetchExternalAgentInputs,
  useUploadAgentFileWithProgress,
} from '@/hooks/use-agent-request';
import {
  useFeedback,
  useFetchExternalChatInfo,
} from '@/hooks/use-chat-request';
import type { IMessage } from '@/interfaces/database/chat';
import type {
  IFeedbackDetail,
  IFeedbackRequestBody,
} from '@/interfaces/request/chat';
import { cn } from '@/lib/utils';
import i18n, { changeLanguageAsync } from '@/locales/config';
import DebugContent from '@/pages/agent/debug-content';
import { buildBeginInputListFromObject } from '@/pages/agent/form/begin-form/utils';
import { useCacheChatLog } from '@/pages/agent/hooks/use-cache-chat-log';
import { useAwaitComponentData } from '@/pages/agent/hooks/use-chat-logic';
import { useSendNextSharedMessage } from '@/pages/agent/hooks/use-send-shared-message';
import {
  useGetSharedChatSearchParams,
  useSendSharedMessage,
} from '@/pages/next-chats/hooks/use-send-shared-message';
import { removeThinkSection } from '@/utils/chat';
import isEmpty from 'lodash/isEmpty';
import {
  Compass,
  MessageCircle,
  Star,
  ThumbsDown,
  ThumbsUp,
  X,
} from 'lucide-react';
import React, {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { useTranslation } from 'react-i18next';
import { useWidgetV2HostBridge } from '../hooks/use-widget-v2-host-bridge';
import { useWidgetV2Sounds } from '../hooks/use-widget-v2-sounds';
import type { AttachedUploadItem, WidgetThemeConfig } from '../types';
import {
  formatQueryWithHostContext,
  parseHostContextFromUserMessage,
} from '../utils/host-context';
import { parseWidgetThemeConfig } from '../utils/theme';
import { buildToolNarrationSteps } from '../utils/tool-narration';
import styles from '../widget-v2.module.less';
import { HostContextBanner } from './host-context-banner';
import { ToolNarrationBar } from './tool-narration-bar';
import { WidgetComposer } from './widget-composer';
import { WidgetHeader } from './widget-header';
import { WidgetV2Markdown } from './widget-v2-markdown';

const PrologueMessageId = 'prologue';
const StreamStallTimeoutMs = 1000;
const NoopSendFormMessage = () => {};

interface AwaitInteractionProps {
  message: IMessage;
  isActive: boolean;
  sendLoading: boolean;
  buildInputList: ReturnType<typeof useAwaitComponentData>['buildInputList'];
  handleOk: ReturnType<typeof useAwaitComponentData>['handleOk'];
}

const AwaitInteraction: React.FC<AwaitInteractionProps> = ({
  message,
  isActive,
  sendLoading,
  buildInputList,
  handleOk,
}) => {
  const { t } = useTranslation();

  if (isActive) {
    return (
      <DebugContent
        className="[&_input]:text-inherit [&_textarea]:text-inherit"
        parameters={buildInputList(message)}
        message={message}
        ok={handleOk(message)}
        isNext={false}
        loading={sendLoading}
        btnText={t('common.submit')}
      />
    );
  }

  if (message?.data?.tips) {
    return (
      <p className="whitespace-pre-wrap text-sm leading-relaxed">
        {message.data.tips}
      </p>
    );
  }

  return null;
};

interface WidgetV2ViewProps {
  conversationId: string;
  locale: string | null;
  from: SharedFrom;
  theme: WidgetThemeConfig;
  infoData: any;
  infoLoading: boolean;
  hookResult: any;
  allowUpload: boolean;
  isUploading: boolean;
  attachments: AttachedUploadItem[];
  onSelectFiles: (files: File[]) => void;
  onRemoveAttachment: (id: string) => void;
  onClearAttachments: () => void;
  currentEventListWithoutMessageById?: (messageId: string) => any[];
  onClearEventList?: () => void;
  onParentClearAuth?: () => void;
}

const WidgetV2View: React.FC<WidgetV2ViewProps> = ({
  conversationId,
  locale,
  from,
  theme,
  infoData,
  infoLoading,
  hookResult,
  allowUpload,
  isUploading,
  attachments,
  onSelectFiles,
  onRemoveAttachment,
  onClearAttachments,
  currentEventListWithoutMessageById,
  onClearEventList,
  onParentClearAuth,
}) => {
  const { t } = useTranslation();
  const isFromAgent = from === SharedFrom.Agent;
  const { playNotificationSound, playResponseSound } = useWidgetV2Sounds(
    theme.isMuted,
  );

  const [isOpen, setIsOpen] = useState(false);
  const [isMinimized, setIsMinimized] = useState(false);
  const [isLoaded, setIsLoaded] = useState(false);
  const [inputValue, setInputValue] = useState('');
  const [lastResponseId, setLastResponseId] = useState<string | null>(null);
  const [displayMessages, setDisplayMessages] = useState<any[]>([]);
  const [beginParamsSubmitted, setBeginParamsSubmitted] = useState(false);
  const [stalledStreamContent, setStalledStreamContent] = useState<
    string | undefined
  >();
  const [activeFeedbackMsg, setActiveFeedbackMsg] = useState<{
    id: string;
    thumbup?: boolean;
    feedback?: string;
    feedback_detail?: IFeedbackDetail;
  } | null>(null);

  const messagesEndRef = useRef<HTMLDivElement>(null);
  const pendingSendRef = useRef<string | null>(null);

  const {
    handlePressEnter,
    handleInputChange,
    value: hookValue,
    sendLoading,
    derivedMessages,
    setDerivedMessages,
    hasError,
    stopOutputMessage,
    findReferenceByMessageId,
    addNewestOneAnswer,
    isTaskMode,
    hasDynamicAuth,
    setManualAuth,
    clearManualAuth,
    showManualAuthControl,
    sendFormMessage,
    inputsData,
    ok: submitBeginParams,
    resetSession,
    removeAllMessagesExceptFirst,
    streamSessionId,
    requestedSessionId,
  } = hookResult;

  const configLoaded = Boolean(infoData?.title !== undefined) && !infoLoading;
  const allowedParentOrigins =
    infoData?.widget_auth_config?.allowed_parent_origins ?? null;

  const {
    hostContext,
    hostContextEnabled,
    toggleHostContext,
    dismissHostContext,
    draftStates,
    requestDraftConfirm,
    resetDraftStates,
  } = useWidgetV2HostBridge({
    enabled: true,
    allowedParentOrigins,
    configLoaded,
    onParentClearAuth: () => {
      setDisplayMessages([]);
      setInputValue('');
      setLastResponseId(null);
      onClearAttachments();
      onParentClearAuth?.();
    },
  });

  const { buildInputList, handleOk, isWaiting } = useAwaitComponentData({
    derivedMessages: derivedMessages ?? [],
    sendFormMessage: sendFormMessage ?? NoopSendFormMessage,
  });

  const hasAwaitInputs = useCallback(
    (message: IMessage) => buildInputList(message).length > 0,
    [buildInputList],
  );

  const beginInputs = inputsData?.inputs;
  const hasBeginInputs = isFromAgent && !isEmpty(beginInputs);
  const canShowBeginDialog =
    theme.mode === 'window' || (theme.mode === 'full' && isOpen);

  const handleSubmitBeginParams = useCallback(
    (params: any[]) => {
      submitBeginParams?.(params);
      setBeginParamsSubmitted(true);
    },
    [submitBeginParams],
  );

  // Flush pending send once hookValue matches the submitted payload (race-free turn.beginTurn).
  useEffect(() => {
    const pending = pendingSendRef.current;
    if (pending === null) {
      return;
    }
    if (hookValue === pending) {
      pendingSendRef.current = null;
      if (isFromAgent) {
        handlePressEnter();
      } else {
        handlePressEnter({ enableThinking: '0', enableInternet: false });
      }
      setInputValue('');
      onClearAttachments();
    }
  }, [handlePressEnter, hookValue, isFromAgent, onClearAttachments]);

  // Seed agent prologue from /inputs since graph store is empty on widget routes.
  useEffect(() => {
    if (!isFromAgent || isTaskMode) {
      return;
    }
    if (infoData?.prologue) {
      addNewestOneAnswer?.({
        answer: infoData.prologue,
        id: PrologueMessageId,
      });
    }
  }, [addNewestOneAnswer, infoData?.prologue, isFromAgent, isTaskMode]);

  useEffect(() => {
    const timer = setTimeout(() => {
      setIsLoaded(true);
      try {
        window.parent.postMessage({ type: 'WIDGET_READY' }, '*');
      } catch {
        // Ignore detached iframe postMessage failures.
      }
    }, 50);

    if (locale && i18n.language !== locale) {
      changeLanguageAsync(locale, { persist: false });
    }

    return () => clearTimeout(timer);
  }, [locale]);

  useEffect(() => {
    if (!derivedMessages) {
      setDisplayMessages([]);
      return;
    }
    if (theme.enableStreaming) {
      setDisplayMessages(derivedMessages);
      return;
    }
    const completeMessages = derivedMessages.filter(
      (msg: any, index: number) => {
        if (msg.role === MessageType.User) return true;
        if (msg.role === MessageType.Assistant) {
          return !sendLoading || index < derivedMessages.length - 1;
        }
        return true;
      },
    );
    setDisplayMessages(completeMessages);
  }, [derivedMessages, sendLoading, theme.enableStreaming]);

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [displayMessages]);

  useEffect(() => {
    if (theme.mode !== 'window' || !window.parent || window.parent === window) {
      return;
    }
    try {
      window.parent.postMessage(
        {
          type: 'WIDGET_UNREAD_COUNT',
          count: displayMessages.length,
        },
        '*',
      );
    } catch {
      // Ignore postMessage failure in detached frames.
    }
  }, [displayMessages.length, theme.mode]);

  useEffect(() => {
    if (derivedMessages && derivedMessages.length > 0 && !sendLoading) {
      const lastMessage = derivedMessages[derivedMessages.length - 1];
      if (
        lastMessage.role === MessageType.Assistant &&
        lastMessage.id !== lastResponseId &&
        derivedMessages.length > 1
      ) {
        setLastResponseId(lastMessage.id || '');
        playResponseSound();
      }
    }
  }, [derivedMessages, lastResponseId, playResponseSound, sendLoading]);

  const isInitialLoading =
    (infoLoading || sendLoading) && (displayMessages?.length ?? 0) === 0;
  const lastDisplayMessage = displayMessages?.at(-1);
  const latestStreamContent = lastDisplayMessage?.content;

  useEffect(() => {
    if (!sendLoading) {
      return undefined;
    }
    const snapshot = latestStreamContent;
    const timer = setTimeout(
      () => setStalledStreamContent(snapshot),
      StreamStallTimeoutMs,
    );
    return () => clearTimeout(timer);
  }, [latestStreamContent, sendLoading]);

  const isStreamStalled =
    sendLoading &&
    stalledStreamContent !== undefined &&
    stalledStreamContent === latestStreamContent;

  const isAwaitingReply =
    sendLoading &&
    !isInitialLoading &&
    (!theme.enableStreaming ||
      lastDisplayMessage?.role === MessageType.User ||
      isStreamStalled);

  const activeSessionId =
    streamSessionId ||
    requestedSessionId ||
    derivedMessages?.find((m: any) => m.session_id || m.conversationId)
      ?.session_id ||
    derivedMessages?.find((m: any) => m.session_id || m.conversationId)
      ?.conversationId ||
    '';

  const { feedback: submitFeedback, loading: feedbackLoading } = useFeedback({
    sessionId: activeSessionId,
    isShared: true,
    isAgent: isFromAgent,
    targetId: conversationId,
    channel: 'widget',
  });

  const feedbackConfig = infoData?.feedback_config;
  const isFeedbackEnabled =
    feedbackConfig?.enabled !== undefined
      ? Boolean(feedbackConfig.enabled)
      : true;
  const isMultiCriteria =
    feedbackConfig?.mode === 'multi_criteria' &&
    Array.isArray(feedbackConfig?.criteria) &&
    feedbackConfig.criteria.length > 0;

  const applyWidgetFeedbackPatch = useCallback(
    (
      msgId: string,
      patch: {
        thumbup?: boolean;
        feedback?: string;
        feedback_detail?: IFeedbackDetail;
      },
    ) => {
      setDerivedMessages?.((prev: any[]) =>
        Array.isArray(prev)
          ? prev.map((m) => (m.id === msgId ? { ...m, ...patch } : m))
          : prev,
      );
      setDisplayMessages((prev) =>
        Array.isArray(prev)
          ? prev.map((m) => (m.id === msgId ? { ...m, ...patch } : m))
          : prev,
      );
    },
    [setDerivedMessages],
  );

  const handleWidgetFeedbackSubmit = useCallback(
    async (params: IFeedbackRequestBody) => {
      const targetMsgId = params.messageId || activeFeedbackMsg?.id;
      if (!targetMsgId) return;
      const ret = await submitFeedback({
        ...params,
        messageId: targetMsgId,
        channel: 'widget',
      });
      const code = typeof ret === 'number' ? ret : ret?.code;
      if (code === 0) {
        const serverDetail =
          typeof ret === 'object' ? ret?.data?.feedback_detail : undefined;
        applyWidgetFeedbackPatch(targetMsgId, {
          thumbup:
            typeof ret === 'object' && ret?.data?.thumbup !== undefined
              ? Boolean(ret.data.thumbup)
              : params.thumbup,
          feedback: params.feedback,
          feedback_detail:
            serverDetail ||
            (params.csat_score !== undefined || params.criteria !== undefined
              ? {
                  csat_score: params.csat_score,
                  criteria: params.criteria,
                  comment: params.feedback,
                  channel: 'widget',
                }
              : undefined),
        });
        setActiveFeedbackMsg(null);
      }
    },
    [activeFeedbackMsg?.id, applyWidgetFeedbackPatch, submitFeedback],
  );

  const handleInputTextChange = useCallback(
    (event: React.ChangeEvent<HTMLTextAreaElement>) => {
      setInputValue(event.target.value);
      handleInputChange(event);
    },
    [handleInputChange],
  );

  const handleSendMessage = useCallback(() => {
    const trimmed = inputValue.trim();
    if (
      !trimmed ||
      sendLoading ||
      isWaiting ||
      isInitialLoading ||
      isUploading
    ) {
      return;
    }

    const outgoing = formatQueryWithHostContext(
      trimmed,
      hostContext,
      hostContextEnabled,
    );

    if (hookValue === outgoing) {
      pendingSendRef.current = null;
      if (isFromAgent) {
        handlePressEnter();
      } else {
        handlePressEnter({ enableThinking: '0', enableInternet: false });
      }
      setInputValue('');
      onClearAttachments();
      return;
    }

    pendingSendRef.current = outgoing;
    handleInputChange({
      target: { value: outgoing },
      currentTarget: { value: outgoing },
      preventDefault: () => {},
    } as any);
  }, [
    handleInputChange,
    handlePressEnter,
    hookValue,
    hostContext,
    hostContextEnabled,
    inputValue,
    isFromAgent,
    isInitialLoading,
    isUploading,
    isWaiting,
    onClearAttachments,
    sendLoading,
  ]);

  const handleComposerKeyDown = useCallback(
    (event: React.KeyboardEvent<HTMLTextAreaElement>) => {
      if (
        event.key === 'Enter' &&
        !event.shiftKey &&
        !event.nativeEvent.isComposing
      ) {
        event.preventDefault();
        handleSendMessage();
      }
    },
    [handleSendMessage],
  );

  const handleStopGeneration = useCallback(() => {
    stopOutputMessage?.();
  }, [stopOutputMessage]);

  const handleResetConversation = useCallback(() => {
    pendingSendRef.current = null;
    stopOutputMessage?.();
    if (typeof resetSession === 'function') {
      resetSession();
    } else if (typeof removeAllMessagesExceptFirst === 'function') {
      removeAllMessagesExceptFirst();
    }
    onClearEventList?.();
    onClearAttachments();
    resetDraftStates();
    setInputValue('');
    setLastResponseId(null);
    if (isFromAgent && !isTaskMode && infoData?.prologue) {
      addNewestOneAnswer?.({
        answer: infoData.prologue,
        id: PrologueMessageId,
      });
    }
  }, [
    addNewestOneAnswer,
    infoData?.prologue,
    isFromAgent,
    isTaskMode,
    onClearAttachments,
    onClearEventList,
    removeAllMessagesExceptFirst,
    resetDraftStates,
    resetSession,
    stopOutputMessage,
  ]);

  const handleWheelScroll = useCallback(
    (event: React.WheelEvent<HTMLDivElement>) => {
      const element = event.currentTarget;
      const isAtTop = element.scrollTop === 0;
      const isAtBottom =
        element.scrollTop + element.clientHeight >= element.scrollHeight - 1;
      if ((isAtTop && event.deltaY < 0) || (isAtBottom && event.deltaY > 0)) {
        event.preventDefault();
        try {
          window.parent.postMessage(
            { type: 'SCROLL_PASSTHROUGH', deltaY: event.deltaY },
            '*',
          );
        } catch {
          // Ignore detached iframe postMessage failures.
        }
      }
    },
    [],
  );

  const handleToggleChat = useCallback(() => {
    setIsOpen((prev) => {
      const next = !prev;
      if (next) {
        setIsMinimized(false);
        playNotificationSound();
      } else {
        setIsMinimized(false);
      }
      return next;
    });
  }, [playNotificationSound]);

  const handleMinimizeChat = useCallback(() => {
    setIsMinimized(true);
  }, []);

  const handleCloseFeedback = useCallback(() => {
    setActiveFeedbackMsg(null);
  }, []);

  const { visible, hideModal, documentId, selectedChunk, clickDocumentButton } =
    useClickDrawer();

  const displayTitle =
    theme.widgetTitle || infoData?.title || t('chat.chatSupport');
  const displaySubtitle = theme.widgetSubtitle || t('chat.replyInstantly');

  const cssVars = useMemo(
    () =>
      ({
        '--wv2-accent': theme.widgetAccentColor,
        '--wv2-bg': theme.widgetBackgroundColor,
        '--wv2-text': theme.widgetTextColor,
        '--wv2-header-text': theme.widgetHeaderTextColor,
        '--wv2-footer-text': theme.widgetFooterTextColor,
        '--bg-input': `color-mix(in srgb, ${theme.widgetTextColor} 5%, transparent)`,
        '--border-button': `color-mix(in srgb, ${theme.widgetTextColor} 20%, transparent)`,
        color: theme.widgetTextColor,
      }) as React.CSSProperties,
    [theme],
  );

  const renderMessageToolbar = (message: any, index: number) => {
    const canRate =
      isFeedbackEnabled &&
      index > 0 &&
      Boolean(message.id) &&
      message.id !== PrologueMessageId;

    return (
      <div className="space-y-1 pt-1">
        <div className="flex items-center justify-end gap-1" role="toolbar">
          <CopyToClipboard
            text={removeThinkSection(message.content)}
            className="border-0"
            size="icon-xs"
          />
          {canRate &&
            (isMultiCriteria ? (
              <button
                type="button"
                onClick={() =>
                  setActiveFeedbackMsg({
                    id: message.id,
                    thumbup: message.thumbup,
                    feedback: message.feedback,
                    feedback_detail: message.feedback_detail,
                  })
                }
                className={cn(
                  'inline-flex min-h-[32px] items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium transition-colors',
                  message.thumbup === true
                    ? 'border-state-success/50 bg-state-success/5 text-state-success'
                    : message.thumbup === false
                      ? 'border-state-error/50 bg-state-error/5 text-state-error'
                      : 'border-border-default text-text-secondary hover:border-border-button',
                )}
              >
                <Star className="size-3" />
                <span>
                  {message.feedback_detail?.csat_score
                    ? `${message.feedback_detail.csat_score}/5`
                    : 'Đánh giá'}
                </span>
              </button>
            ) : (
              <>
                <button
                  type="button"
                  title="Hài lòng"
                  aria-label="Hài lòng"
                  onClick={() =>
                    handleWidgetFeedbackSubmit({
                      messageId: message.id,
                      thumbup: true,
                    })
                  }
                  className={cn(
                    'rounded p-1.5 transition-colors',
                    message.thumbup === true
                      ? 'bg-state-success/5 text-state-success'
                      : 'text-text-secondary hover:bg-bg-card',
                  )}
                >
                  <ThumbsUp className="size-3.5" />
                </button>
                <button
                  type="button"
                  title="Chưa hài lòng"
                  aria-label="Chưa hài lòng"
                  onClick={() =>
                    setActiveFeedbackMsg({
                      id: message.id,
                      thumbup: false,
                      feedback: message.feedback,
                      feedback_detail: message.feedback_detail,
                    })
                  }
                  className={cn(
                    'rounded p-1.5 transition-colors',
                    message.thumbup === false
                      ? 'bg-state-error/5 text-state-error'
                      : 'text-text-secondary hover:bg-bg-card',
                  )}
                >
                  <ThumbsDown className="size-3.5" />
                </button>
              </>
            ))}
        </div>
        {index > 0 && (
          <FeedbackSummaryBadge
            thumbup={message.thumbup}
            feedback={message.feedback}
            feedbackDetail={message.feedback_detail}
            feedbackConfig={feedbackConfig}
          />
        )}
      </div>
    );
  };

  const renderMessageRow = (message: any, index: number) => {
    const isUser = message.role === MessageType.User;
    const isStreamingCurrent =
      !isUser &&
      theme.enableStreaming &&
      sendLoading &&
      index === displayMessages.length - 1;

    if (isUser) {
      const parsedUser = parseHostContextFromUserMessage(message.content || '');
      return (
        <div key={message.id || index} className="flex justify-end">
          <div
            className="min-w-0 max-w-[85%] break-words rounded-2xl rounded-br-md px-3.5 py-2 text-white"
            style={{ backgroundColor: theme.widgetAccentColor }}
          >
            {parsedUser.contextLabel && (
              <div className="mb-1 inline-flex max-w-full items-center gap-1 rounded-full bg-white/20 px-2 py-0.5 text-[11px] font-medium">
                <Compass className="size-3 shrink-0" />
                <span className="truncate">{parsedUser.contextLabel}</span>
              </div>
            )}
            <p className="whitespace-pre-wrap text-sm leading-relaxed">
              {parsedUser.body}
            </p>
            {Array.isArray(message.files) && message.files.length > 0 && (
              <div className="mt-1.5 flex flex-wrap gap-1">
                {message.files.map((file: File, fileIdx: number) => (
                  <span
                    key={`${file.name}-${fileIdx}`}
                    className="max-w-full truncate rounded bg-white/20 px-1.5 py-0.5 text-[11px]"
                  >
                    {file.name}
                  </span>
                ))}
              </div>
            )}
          </div>
        </div>
      );
    }

    const events =
      isFromAgent && message.id && currentEventListWithoutMessageById
        ? currentEventListWithoutMessageById(message.id)
        : undefined;
    const narrationSteps =
      index > 0 && message.id !== PrologueMessageId
        ? buildToolNarrationSteps(events, message.content)
        : [];

    if (hasAwaitInputs(message)) {
      return (
        <div key={message.id || index} className="flex justify-start">
          <div
            className="w-full min-w-0 break-words rounded-2xl rounded-bl-md bg-bg-card px-3.5 py-2.5"
            style={{ color: theme.widgetTextColor }}
          >
            <AwaitInteraction
              message={message}
              isActive={index === displayMessages.length - 1}
              sendLoading={sendLoading}
              buildInputList={buildInputList}
              handleOk={handleOk}
            />
          </div>
        </div>
      );
    }

    return (
      <div key={message.id || index} className="flex justify-start">
        <div
          className="min-w-0 w-full max-w-[95%] break-words rounded-2xl rounded-bl-md px-3.5 py-2.5"
          style={{
            backgroundColor: 'rgba(148, 163, 184, 0.14)',
            color: theme.widgetTextColor,
          }}
        >
          {narrationSteps.length > 0 && (
            <ToolNarrationBar
              steps={narrationSteps}
              isStreaming={isStreamingCurrent}
            />
          )}
          <WidgetV2Markdown
            loading={isStreamingCurrent}
            content={message.content || ''}
            reference={
              findReferenceByMessageId?.(message.id) ||
              message.reference || {
                doc_aggs: [],
                chunks: [],
                total: 0,
              }
            }
            clickDocumentButton={clickDocumentButton}
            draftStates={draftStates}
            onConfirmDraft={requestDraftConfirm}
          />
          {renderMessageToolbar(message, index)}
        </div>
      </div>
    );
  };

  const beginParamsDialog = hasBeginInputs &&
    canShowBeginDialog &&
    !beginParamsSubmitted &&
    submitBeginParams && (
      <Modal
        open
        title={t('flow.beginInput')}
        closable={false}
        showfooter={false}
        maskClosable={false}
        size="small"
        className="w-[calc(100vw-2rem)]"
      >
        <div className="mb-4" style={cssVars}>
          <DebugContent
            className="[&_input]:text-inherit [&_textarea]:text-inherit"
            parameters={buildBeginInputListFromObject(beginInputs ?? {})}
            ok={handleSubmitBeginParams}
            isNext={false}
            btnText={t('common.submit')}
          />
        </div>
      </Modal>
    );

  const chatPanelBody = (showWindowControls: boolean) => (
    <div
      className={cn(
        styles.widgetV2Root,
        'flex h-full w-full flex-col overflow-hidden',
      )}
      style={{
        ...cssVars,
        backgroundColor: theme.widgetBackgroundColor,
      }}
      data-testid="widget-v2-shell"
    >
      <WidgetHeader
        title={displayTitle}
        subtitle={displaySubtitle}
        accentColor={theme.widgetAccentColor}
        accentColorStrong={theme.widgetAccentColorStrong}
        headerTextColor={theme.widgetHeaderTextColor}
        isFromAgent={isFromAgent}
        hasDynamicAuth={Boolean(hasDynamicAuth)}
        showManualAuthControl={Boolean(showManualAuthControl)}
        onApplyManualAuth={setManualAuth}
        onClearManualAuth={clearManualAuth}
        onReset={handleResetConversation}
        showWindowControls={showWindowControls}
        onMinimize={handleMinimizeChat}
        onClose={handleToggleChat}
      />

      {!isMinimized && (
        <>
          {hostContext && (
            <HostContextBanner
              context={hostContext}
              enabled={hostContextEnabled}
              onToggle={toggleHostContext}
              onDismiss={dismissHostContext}
            />
          )}

          <div
            className="min-h-0 flex-1 space-y-3 overflow-y-auto overflow-x-hidden px-3 py-3"
            onWheel={handleWheelScroll}
            data-testid="widget-v2-messages"
          >
            {isInitialLoading && (
              <div className="flex h-full items-center justify-center">
                <Spin size="large" />
              </div>
            )}
            {displayMessages?.map((message, index) =>
              renderMessageRow(message, index),
            )}
            {isAwaitingReply && (
              <div
                className="flex justify-start pl-2"
                aria-label="Đang trả lời"
              >
                <div className="flex space-x-1 rounded-2xl bg-bg-card px-3 py-2">
                  <div
                    className="h-2 w-2 animate-bounce rounded-full"
                    style={{ backgroundColor: theme.widgetAccentColor }}
                  />
                  <div
                    className="h-2 w-2 animate-bounce rounded-full"
                    style={{
                      backgroundColor: theme.widgetAccentColor,
                      animationDelay: '0.1s',
                    }}
                  />
                  <div
                    className="h-2 w-2 animate-bounce rounded-full"
                    style={{
                      backgroundColor: theme.widgetAccentColor,
                      animationDelay: '0.2s',
                    }}
                  />
                </div>
              </div>
            )}
            <div ref={messagesEndRef} />
          </div>

          <WidgetComposer
            value={inputValue}
            placeholder={t('chat.typeYourMessage')}
            accentColor={theme.widgetAccentColor}
            textColor={theme.widgetTextColor}
            backgroundColor={theme.widgetBackgroundColor}
            footerText={theme.widgetFooter}
            footerLink={theme.widgetFooterLink}
            footerTextColor={theme.widgetFooterTextColor}
            disabled={Boolean(hasError) || isWaiting || isInitialLoading}
            sendLoading={sendLoading}
            allowUpload={allowUpload}
            isUploading={isUploading}
            attachments={attachments}
            onChange={handleInputTextChange}
            onKeyDown={handleComposerKeyDown}
            onSend={handleSendMessage}
            onStop={handleStopGeneration}
            onSelectFiles={onSelectFiles}
            onRemoveAttachment={onRemoveAttachment}
          />
        </>
      )}
    </div>
  );

  if (!conversationId) {
    return (
      <div className="fixed bottom-5 right-5 z-50">
        <div className="rounded-lg bg-state-error p-4 text-sm text-white shadow-lg">
          Lỗi: Thiếu mã cuộc trò chuyện (shared_id).
        </div>
      </div>
    );
  }

  return (
    <>
      {theme.mode === 'window' ? (
        <div
          className={cn(
            'fixed inset-0 z-50 h-dvh w-full max-w-full overflow-hidden transition-opacity duration-300',
            isLoaded ? 'opacity-100' : 'opacity-0',
          )}
        >
          {chatPanelBody(false)}
        </div>
      ) : (
        <div
          className={cn(
            'transition-opacity duration-300',
            isLoaded ? 'opacity-100' : 'opacity-0',
          )}
        >
          {isOpen && (
            <div
              className={cn(
                'fixed bottom-24 right-2 z-50 overflow-hidden rounded-2xl border border-border-default shadow-2xl transition-all duration-300 ease-out sm:right-6',
                isMinimized
                  ? 'h-16 w-[min(360px,calc(100vw-16px))]'
                  : 'h-[min(600px,calc(100dvh-112px))] w-[min(400px,calc(100vw-16px))]',
              )}
            >
              {chatPanelBody(true)}
            </div>
          )}

          <div className="fixed bottom-5 right-5 z-50">
            <button
              type="button"
              onClick={handleToggleChat}
              aria-label={isOpen ? 'Đóng trợ lý AI' : 'Mở trợ lý AI'}
              className={cn(
                'flex h-14 w-14 items-center justify-center rounded-full text-white shadow-lg transition-transform duration-200',
                isOpen ? 'scale-95' : 'scale-100 hover:scale-105',
              )}
              style={{ backgroundColor: theme.widgetAccentColor }}
            >
              {isOpen ? <X size={24} /> : <MessageCircle size={24} />}
            </button>
            {!isOpen && displayMessages.length > 0 && (
              <div className="absolute -right-1.5 -top-1.5 flex h-6 w-6 items-center justify-center rounded-full bg-state-error text-xs font-bold text-white">
                {displayMessages.length > 9 ? '9+' : displayMessages.length}
              </div>
            )}
          </div>
        </div>
      )}

      {beginParamsDialog}

      {visible && (
        <PdfSheet
          visible={visible}
          hideModal={hideModal}
          documentId={documentId}
          chunk={selectedChunk}
          width="100vw"
          height="100vh"
        />
      )}

      {activeFeedbackMsg && (
        <FeedbackDialog
          visible={Boolean(activeFeedbackMsg)}
          hideModal={handleCloseFeedback}
          onOk={handleWidgetFeedbackSubmit}
          loading={feedbackLoading}
          feedbackConfig={feedbackConfig}
          initialFeedback={activeFeedbackMsg.feedback}
          initialThumbup={activeFeedbackMsg.thumbup}
          initialDetail={activeFeedbackMsg.feedback_detail}
        />
      )}
    </>
  );
};

const AgentWidgetV2Container: React.FC<{
  conversationId: string;
  locale: string | null;
  theme: WidgetThemeConfig;
}> = ({ conversationId, locale, theme }) => {
  const { addEventList, clearEventList, currentEventListWithoutMessageById } =
    useCacheChatLog();
  const { data: infoData, loading: infoLoading } =
    useFetchExternalAgentInputs();
  const { uploadAgentFile, loading: uploadLoading } =
    useUploadAgentFileWithProgress(conversationId);

  const [attachments, setAttachments] = useState<AttachedUploadItem[]>([]);
  const attachmentsRef = useRef<AttachedUploadItem[]>([]);
  attachmentsRef.current = attachments;

  const revokePreviewUrls = useCallback((items: AttachedUploadItem[]) => {
    for (const item of items) {
      if (item.previewUrl) {
        try {
          URL.revokeObjectURL(item.previewUrl);
        } catch {
          // Ignore revoke failures.
        }
      }
    }
  }, []);

  useEffect(() => {
    return () => {
      revokePreviewUrls(attachmentsRef.current);
    };
  }, [revokePreviewUrls]);

  const clearAttachments = useCallback(() => {
    revokePreviewUrls(attachmentsRef.current);
    setAttachments([]);
  }, [revokePreviewUrls]);

  const hookResult = useSendNextSharedMessage(addEventList, () => {
    clearEventList();
    clearAttachments();
  });

  const handleSelectFiles = useCallback(
    async (files: File[]) => {
      for (const file of files) {
        const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
        const isImage = file.type.startsWith('image/');
        const previewUrl =
          isImage && typeof URL.createObjectURL === 'function'
            ? URL.createObjectURL(file)
            : undefined;

        setAttachments((prev) => [
          ...prev,
          {
            id,
            file,
            name: file.name,
            isImage,
            previewUrl,
            progress: 0,
            uploading: true,
          },
        ]);

        try {
          const ret = await uploadAgentFile({
            files: [file],
            options: {
              onProgress: (_f: File, percent: number) => {
                setAttachments((prev) =>
                  prev.map((item) =>
                    item.id === id ? { ...item, progress: percent } : item,
                  ),
                );
              },
              onSuccess: () => {
                setAttachments((prev) =>
                  prev.map((item) =>
                    item.id === id
                      ? { ...item, uploading: false, progress: 100 }
                      : item,
                  ),
                );
              },
              onError: (_f: File, err: Error) => {
                setAttachments((prev) =>
                  prev.map((item) =>
                    item.id === id
                      ? {
                          ...item,
                          uploading: false,
                          error: err?.message || 'Tải lên thất bại',
                        }
                      : item,
                  ),
                );
              },
            },
          });
          if (ret?.data) {
            hookResult.appendUploadResponseList?.(ret.data, [file]);
          }
        } catch (err) {
          setAttachments((prev) =>
            prev.map((item) =>
              item.id === id
                ? {
                    ...item,
                    uploading: false,
                    error:
                      err instanceof Error ? err.message : 'Tải lên thất bại',
                  }
                : item,
            ),
          );
        }
      }
    },
    [hookResult, uploadAgentFile],
  );

  const handleRemoveAttachment = useCallback(
    (id: string) => {
      const target = attachmentsRef.current.find((item) => item.id === id);
      if (target) {
        if (target.previewUrl) {
          try {
            URL.revokeObjectURL(target.previewUrl);
          } catch {
            // Ignore revoke failures.
          }
        }
        hookResult.removeFile?.(target.file);
      }
      setAttachments((prev) => prev.filter((item) => item.id !== id));
    },
    [hookResult],
  );

  return (
    <WidgetV2View
      conversationId={conversationId}
      locale={locale}
      from={SharedFrom.Agent}
      theme={theme}
      infoData={infoData}
      infoLoading={infoLoading}
      hookResult={hookResult}
      allowUpload={Boolean(conversationId)}
      isUploading={uploadLoading}
      attachments={attachments}
      onSelectFiles={handleSelectFiles}
      onRemoveAttachment={handleRemoveAttachment}
      onClearAttachments={clearAttachments}
      currentEventListWithoutMessageById={currentEventListWithoutMessageById}
      onClearEventList={clearEventList}
      onParentClearAuth={clearEventList}
    />
  );
};

const ChatWidgetV2Container: React.FC<{
  conversationId: string;
  locale: string | null;
  theme: WidgetThemeConfig;
}> = ({ conversationId, locale, theme }) => {
  const { data: infoData, loading: infoLoading } = useFetchExternalChatInfo();
  const hookResult = useSendSharedMessage();

  return (
    <WidgetV2View
      conversationId={conversationId}
      locale={locale}
      from={SharedFrom.Chat}
      theme={theme}
      infoData={infoData}
      infoLoading={infoLoading}
      hookResult={hookResult}
      allowUpload={false}
      isUploading={false}
      attachments={[]}
      onSelectFiles={() => {}}
      onRemoveAttachment={() => {}}
      onClearAttachments={() => {}}
    />
  );
};

/**
 * Widget v2 shell routing cleanly into separate Agent and Chat containers
 * so React hook call order stays strictly unconditional.
 */
export const WidgetV2Shell: React.FC = () => {
  const {
    sharedId: conversationId,
    locale,
    from = SharedFrom.Chat,
  } = useGetSharedChatSearchParams();

  const theme = useMemo(
    () =>
      parseWidgetThemeConfig(
        typeof window !== 'undefined' ? window.location.search : '',
      ),
    [],
  );

  if (from === SharedFrom.Agent) {
    return (
      <AgentWidgetV2Container
        conversationId={conversationId || ''}
        locale={locale}
        theme={theme}
      />
    );
  }

  return (
    <ChatWidgetV2Container
      conversationId={conversationId || ''}
      locale={locale}
      theme={theme}
    />
  );
};
