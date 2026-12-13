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
import { SelectWithSearch } from '@/components/originui/select-with-search';
import { Button, ButtonLoading } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { SharedFrom } from '@/constants/chat';
import {
  LanguageAbbreviation,
  LanguageAbbreviationMap,
  ThemeEnum,
} from '@/constants/common';
import { IModalProps } from '@/interfaces/common';
import { Routes } from '@/routes';
import { zodResolver } from '@hookform/resolvers/zod';
import { isEmpty, trim } from 'lodash';
import { ExternalLink, Info } from 'lucide-react';
import { memo, useCallback, useEffect, useMemo } from 'react';
import { useForm, useWatch } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';
import {
  oneDark,
  oneLight,
} from 'react-syntax-highlighter/dist/esm/styles/prism';
import { z } from 'zod';
import { RAGFlowFormItem } from '../ragflow-form';
import { SwitchFormField } from '../switch-form-field';
import { useIsDarkTheme } from '../theme-provider';
import { Input } from '../ui/input';
import { Textarea } from '../ui/textarea';
import { Tooltip, TooltipContent, TooltipTrigger } from '../ui/tooltip';

const MAX_EMBED_USER_ID_LENGTH = 255;
const MAX_ALLOWED_PARENT_ORIGINS = 20;

export function parseAllowedParentOrigins(raw: string | undefined): {
  origins: string[];
  error?: string;
} {
  const entries = (raw || '')
    .split(/[\n,]/)
    .map((s) => s.trim())
    .filter(Boolean);
  if (entries.length === 0) {
    return { origins: [] };
  }
  const hasWildcard = entries.some((entry) => entry === '*');
  const explicitEntries = entries.filter((entry) => entry !== '*');
  if (hasWildcard && explicitEntries.length > 0) {
    return {
      origins: [],
      error: "Cannot mix '*' with explicit parent origins.",
    };
  }
  if (hasWildcard) {
    return { origins: [] };
  }
  const normalized: string[] = [];
  const seen = new Set<string>();
  for (const item of explicitEntries) {
    try {
      const parsed = new URL(item);
      if (
        (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') ||
        (parsed.pathname !== '' && parsed.pathname !== '/') ||
        parsed.search ||
        parsed.hash ||
        parsed.username ||
        parsed.password
      ) {
        return {
          origins: [],
          error: `Invalid origin "${item}". Expected http(s)://host[:port].`,
        };
      }
      const clean = parsed.origin;
      if (!seen.has(clean)) {
        seen.add(clean);
        normalized.push(clean);
      }
    } catch {
      return {
        origins: [],
        error: `Invalid origin "${item}". Expected http(s)://host[:port].`,
      };
    }
  }
  if (normalized.length > MAX_ALLOWED_PARENT_ORIGINS) {
    return {
      origins: [],
      error: `At most ${MAX_ALLOWED_PARENT_ORIGINS} explicit origins allowed.`,
    };
  }
  return { origins: normalized };
}

const FormSchema = z
  .object({
    visibleAvatar: z.boolean(),
    published: z.boolean(),
    locale: z.string(),
    embedType: z.enum(['fullscreen', 'widget']),
    enableStreaming: z.boolean(),
    muteWidget: z.boolean(),
    theme: z.enum([ThemeEnum.Light, ThemeEnum.Dark]),
    userId: z.string().max(MAX_EMBED_USER_ID_LENGTH).optional(),
    dynamicMcpAuthEnabled: z.boolean().default(false),
    strictOriginCheck: z.boolean().default(false),
    allowedParentOriginsText: z
      .string()
      .default('')
      .superRefine((val, ctx) => {
        const { error } = parseAllowedParentOrigins(val);
        if (error) {
          ctx.addIssue({ code: z.ZodIssueCode.custom, message: error });
        }
      }),
    streamToolNarration: z.boolean().default(true),
    toolNarrationPrompt: z.string().max(2000).default(''),
    tokenBudget: z.preprocess(
      (val) =>
        val === '' || val === null || val === undefined
          ? undefined
          : Number(val),
      z.number().int().min(0).optional(),
    ),
    widgetTitle: z.string(),
    widgetSubtitle: z.string(),
    widgetFooterText: z.string(),
    widgetFooterLink: z.string(),
    widgetAccentColor: z.string(),
    widgetBackgroundColor: z.string(),
    widgetTextColor: z.string(),
    widgetHeaderTextColor: z.string(),
    widgetFooterTextColor: z.string(),
  })
  .superRefine((val, ctx) => {
    if (
      val.strictOriginCheck &&
      parseAllowedParentOrigins(val.allowedParentOriginsText).origins.length ===
        0
    ) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ['allowedParentOriginsText'],
        message:
          'Strict origin check requires at least one explicit http(s) origin.',
      });
    }
  });

export type WidgetSettings = z.infer<typeof FormSchema>;

export const defaultWidgetSettings: WidgetSettings = {
  embedType: 'fullscreen',
  theme: ThemeEnum.Light,
  visibleAvatar: false,
  published: false,
  locale: '',
  userId: '',
  dynamicMcpAuthEnabled: false,
  strictOriginCheck: false,
  allowedParentOriginsText: '',
  streamToolNarration: true,
  toolNarrationPrompt: '',
  tokenBudget: undefined,
  enableStreaming: false,
  muteWidget: false,
  widgetTitle: '',
  widgetSubtitle: '',
  widgetFooterText: '',
  widgetFooterLink: '',
  widgetAccentColor: '#2563eb',
  widgetBackgroundColor: '#ffffff',
  widgetTextColor: '#111827',
  widgetHeaderTextColor: '#ffffff',
  widgetFooterTextColor: '#111827',
};

type IProps = IModalProps<any> & {
  token: string;
  from: SharedFrom;
  beta: string;
  isAgent: boolean;
  initialWidgetSettings?: Partial<WidgetSettings>;
  onSaveWidgetSettings?: (settings: WidgetSettings) => Promise<unknown>;
  savingWidgetSettings?: boolean;
};

const normalizeHexColor = (value: string | undefined, fallback: string) => {
  const normalizedValue = value?.trim() ?? '';
  return /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.test(normalizedValue)
    ? normalizedValue
    : fallback;
};

/**
 * Builds the embed code preview and customization UI for shared chat and agent widgets.
 */
function EmbedDialog({
  hideModal,
  token = '',
  from,
  beta = '',
  isAgent,
  initialWidgetSettings,
  onSaveWidgetSettings,
  savingWidgetSettings,
  visible,
}: IProps) {
  const { t } = useTranslation();
  const isDarkTheme = useIsDarkTheme();

  const form = useForm<z.infer<typeof FormSchema>>({
    resolver: zodResolver(FormSchema),
    defaultValues: {
      ...defaultWidgetSettings,
      ...initialWidgetSettings,
    },
  });

  useEffect(() => {
    if (visible) {
      form.reset({
        ...defaultWidgetSettings,
        ...initialWidgetSettings,
      });
    }
  }, [form, initialWidgetSettings, visible]);

  const values = useWatch({ control: form.control });

  const languageOptions = useMemo(() => {
    return Object.values(LanguageAbbreviation).map((x) => ({
      label: LanguageAbbreviationMap[x],
      value: x,
    }));
  }, []);

  const generateIframeSrc = useCallback(() => {
    const {
      visibleAvatar,
      published,
      locale,
      embedType,
      enableStreaming,
      muteWidget,
      theme,
      userId,
      widgetTitle,
      widgetSubtitle,
      widgetFooterText,
      widgetFooterLink,
      widgetAccentColor,
      widgetBackgroundColor,
      widgetTextColor,
      widgetHeaderTextColor,
      widgetFooterTextColor,
    } = values;
    const baseRoute =
      embedType === 'widget'
        ? Routes.ChatWidget
        : from === SharedFrom.Agent
          ? Routes.AgentShare
          : Routes.ChatShare;

    const src = new URL(`${location.origin}${baseRoute}`);
    src.searchParams.append('shared_id', token);
    src.searchParams.append('from', from);
    src.searchParams.append('auth', beta);

    if (published) {
      src.searchParams.append('release', 'true');
    }
    if (visibleAvatar) {
      src.searchParams.append('visible_avatar', '1');
    }
    if (locale) {
      src.searchParams.append('locale', locale);
    }
    if (embedType === 'widget') {
      src.searchParams.append('mode', 'master');
      src.searchParams.append('streaming', String(enableStreaming));
      src.searchParams.append('muted', String(muteWidget));
      if (!isEmpty(trim(widgetTitle))) {
        src.searchParams.append('widget_title', widgetTitle ?? '');
      }
      if (!isEmpty(trim(widgetSubtitle))) {
        src.searchParams.append('widget_subtitle', widgetSubtitle ?? '');
      }
      if (!isEmpty(trim(widgetFooterText))) {
        src.searchParams.append('widget_footer', widgetFooterText ?? '');
      }
      if (!isEmpty(trim(widgetFooterLink))) {
        src.searchParams.append('widget_footer_link', widgetFooterLink ?? '');
      }
      src.searchParams.append(
        'widget_accent_color',
        normalizeHexColor(widgetAccentColor, '#2563eb'),
      );
      src.searchParams.append(
        'widget_background_color',
        normalizeHexColor(widgetBackgroundColor, '#ffffff'),
      );
      src.searchParams.append(
        'widget_text_color',
        normalizeHexColor(widgetTextColor, '#111827'),
      );
      src.searchParams.append(
        'widget_header_text_color',
        normalizeHexColor(widgetHeaderTextColor, '#ffffff'),
      );
      src.searchParams.append(
        'widget_footer_text_color',
        normalizeHexColor(widgetFooterTextColor, '#111827'),
      );
    }
    if (theme && embedType === 'fullscreen') {
      src.searchParams.append('theme', theme);
    }
    if (!isEmpty(trim(userId))) {
      src.searchParams.append('userId', userId!);
    }

    return src.toString();
  }, [beta, from, token, values]);

  const text = useMemo(() => {
    const iframeSrc = generateIframeSrc();
    const { embedType, dynamicMcpAuthEnabled } = values;
    const authBridgeSnippet = dynamicMcpAuthEnabled
      ? `
  if(e.data.type==='RAGFLOW_WIDGET_AUTH_READY'){
    e.source?.postMessage({type:'RAGFLOW_WIDGET_SET_AUTH',authorization:window.__USER_TOKEN__||''},e.origin);
  }`
      : '';
    const logoutSnippet = dynamicMcpAuthEnabled
      ? `
// Call on user logout to wipe RAM token & chat state:
// document.getElementById('chat-win')?.contentWindow?.postMessage({type:'RAGFLOW_WIDGET_CLEAR_AUTH'},'${location.origin}');`
      : '';

    if (embedType === 'widget') {
      return `<iframe
  src="${iframeSrc}"
  style="position:fixed;bottom:0;right:0;width:100px;height:100px;border:none;background:transparent;z-index:9999"
  frameborder="0"
  allow="microphone;camera"
></iframe>
<script>
window.addEventListener('message',e=>{
  if(e.origin!=='${location.origin}')return;${authBridgeSnippet}
  if(e.data.type==='CREATE_CHAT_WINDOW'){
    if(document.getElementById('chat-win'))return;
    const i=document.createElement('iframe');
    i.id='chat-win';i.src=e.data.src;
    i.style.cssText='position:fixed;bottom:104px;right:12px;width:min(380px,calc(100vw - 24px));height:500px;max-height:calc(100vh - 120px);border:none;background:transparent;z-index:9998;display:none';
    i.frameBorder='0';i.allow='microphone;camera';
    document.body.appendChild(i);
  }else if(e.data.type==='TOGGLE_CHAT'){
    const w=document.getElementById('chat-win');
    if(w)w.style.display=e.data.isOpen?'block':'none';
  }else if(e.data.type==='SCROLL_PASSTHROUGH')window.scrollBy(0,e.data.deltaY);
});${logoutSnippet}
</script>
`;
    } else {
      const fullscreenAuthBridge = dynamicMcpAuthEnabled
        ? `
<script>
window.addEventListener('message',e=>{
  if(e.origin!=='${location.origin}')return;
  if(e.data?.type==='RAGFLOW_WIDGET_AUTH_READY'){
    e.source?.postMessage({type:'RAGFLOW_WIDGET_SET_AUTH',authorization:window.__USER_TOKEN__||''},e.origin);
  }
});
</script>`
        : '';
      return `<iframe
  id="ragflow-chat-iframe"
  src="${iframeSrc}"
  style="width: 100%; height: 100%; min-height: 600px"
  frameborder="0"
></iframe>${fullscreenAuthBridge}
`;
    }
  }, [generateIframeSrc, values]);

  const handleOpenInNewTab = useCallback(() => {
    const iframeSrc = generateIframeSrc();
    window.open(iframeSrc, '_blank');
  }, [generateIframeSrc]);

  const handleSaveWidgetSettings = useCallback(async () => {
    if (!onSaveWidgetSettings) {
      return;
    }
    const valid = await form.trigger();
    if (!valid) {
      return;
    }
    const nextValues = {
      ...defaultWidgetSettings,
      ...form.getValues(),
    };
    const ret = await onSaveWidgetSettings(nextValues);
    if (!ret || typeof ret !== 'object' || !('code' in ret) || ret.code === 0) {
      form.reset(nextValues);
    }
  }, [form, onSaveWidgetSettings]);

  return (
    <Dialog open={visible} onOpenChange={hideModal}>
      <DialogContent className="w-[calc(100vw-24px)] sm:max-w-4xl max-h-[90vh] flex flex-col">
        <DialogHeader>
          <DialogTitle>{t('common.embedIntoSite')}</DialogTitle>
        </DialogHeader>

        <section className="w-full flex-1 overflow-y-auto pr-1 space-y-5 text-sm text-text-secondary">
          <Form {...form}>
            <form className="space-y-5">
              <Tabs defaultValue="embed" className="w-full">
                <TabsList className="grid w-full grid-cols-2">
                  <TabsTrigger value="embed">Embed Setup</TabsTrigger>
                  <TabsTrigger value="widget">Widget Customization</TabsTrigger>
                </TabsList>
                <TabsContent value="embed" className="space-y-5">
                  <FormField
                    control={form.control}
                    name="embedType"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('chat.embedType')}</FormLabel>
                        <FormControl>
                          <RadioGroup
                            onValueChange={field.onChange}
                            value={field.value}
                            className="flex flex-col space-y-2"
                          >
                            <div className="flex items-center space-x-2">
                              <RadioGroupItem
                                value="fullscreen"
                                id="fullscreen"
                              />
                              <Label htmlFor="fullscreen" className="text-sm">
                                {t('chat.fullscreenChat')}
                              </Label>
                            </div>
                            <div className="flex items-center space-x-2">
                              <RadioGroupItem value="widget" id="widget" />
                              <Label htmlFor="widget" className="text-sm">
                                {t('chat.floatingWidget')}
                              </Label>
                            </div>
                          </RadioGroup>
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  {values.embedType === 'fullscreen' && (
                    <FormField
                      control={form.control}
                      name="theme"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>{t('chat.theme')}</FormLabel>
                          <FormControl>
                            <RadioGroup
                              onValueChange={field.onChange}
                              value={field.value}
                              className="flex flex-row space-x-4"
                            >
                              <div className="flex items-center space-x-2">
                                <RadioGroupItem
                                  value={ThemeEnum.Light}
                                  id="light"
                                />
                                <Label htmlFor="light" className="text-sm">
                                  {t('chat.light')}
                                </Label>
                              </div>
                              <div className="flex items-center space-x-2">
                                <RadioGroupItem
                                  value={ThemeEnum.Dark}
                                  id="dark"
                                />
                                <Label htmlFor="dark" className="text-sm">
                                  {t('chat.dark')}
                                </Label>
                              </div>
                            </RadioGroup>
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  )}
                  <SwitchFormField
                    name="visibleAvatar"
                    label={t('chat.avatarHidden')}
                  ></SwitchFormField>
                  {isAgent && (
                    <SwitchFormField
                      name="published"
                      label={t('chat.published')}
                      tooltip={t('chat.publishedTooltip')}
                    ></SwitchFormField>
                  )}
                  {values.embedType === 'widget' && (
                    <SwitchFormField
                      name="enableStreaming"
                      label={t('chat.enableStreaming')}
                    ></SwitchFormField>
                  )}
                  {values.embedType === 'widget' && (
                    <SwitchFormField
                      name="muteWidget"
                      label={t('chat.muteWidget')}
                    ></SwitchFormField>
                  )}
                  <RAGFlowFormItem name="locale" label={t('chat.locale')}>
                    <SelectWithSearch
                      options={languageOptions}
                    ></SelectWithSearch>
                  </RAGFlowFormItem>
                  {isAgent && (
                    <RAGFlowFormItem
                      name="userId"
                      label={t('flow.userId')}
                      tooltip={t('chat.embedUserIdTooltip')}
                    >
                      <Input
                        maxLength={MAX_EMBED_USER_ID_LENGTH}
                        placeholder={t('chat.embedUserIdPlaceholder')}
                      ></Input>
                    </RAGFlowFormItem>
                  )}
                  {isAgent && (
                    <div className="space-y-4 rounded-md border border-border-button bg-bg-card p-3 sm:p-4">
                      <SwitchFormField
                        name="dynamicMcpAuthEnabled"
                        label="Dynamic Outbound MCP Authorization (postMessage bridge)"
                        tooltip="Opt-in: enables parent application postMessage handshake to pass session user tokens into dynamic MCP tools without blocking legacy embeds."
                      ></SwitchFormField>
                      {form.formState.isDirty && (
                        <div className="rounded-md border border-state-warning/30 bg-state-warning/10 p-2.5 text-xs text-text-primary">
                          Unsaved widget settings: click Save widget settings
                          before copying the embed code.
                        </div>
                      )}
                      {values.published && (
                        <div className="rounded-md border border-state-warning/30 bg-state-warning/10 p-2.5 text-xs text-text-primary">
                          Save widget settings AND re-publish if using{' '}
                          <code>release=true</code> so public widgets load this
                          updated <code>widget_auth_config</code>.
                        </div>
                      )}
                      <FormField
                        control={form.control}
                        name="allowedParentOriginsText"
                        render={({ field }) => (
                          <FormItem>
                            <div className="flex items-center gap-1.5">
                              <FormLabel>
                                Allowed Parent Origins (empty = Allow-All *)
                              </FormLabel>
                              <Tooltip>
                                <TooltipTrigger asChild>
                                  <Info className="size-3.5 text-text-secondary cursor-help" />
                                </TooltipTrigger>
                                <TooltipContent className="max-w-xs text-xs">
                                  Leave empty (or enter *) to allow any
                                  embedding origin for frictionless testing. For
                                  stricter lockdown later, list up to 20 origins
                                  (e.g. https://erp.company.local).
                                </TooltipContent>
                              </Tooltip>
                            </div>
                            <FormControl>
                              <Textarea
                                rows={2}
                                placeholder="* (empty = Allow-All) or one http(s)://host[:port] per line"
                                {...field}
                              />
                            </FormControl>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                      <SwitchFormField
                        name="strictOriginCheck"
                        label="Strict Parent Origin Check"
                        tooltip="Block widget embeds from parent origins outside the explicit allowlist above."
                      ></SwitchFormField>
                      {parseAllowedParentOrigins(
                        values.allowedParentOriginsText,
                      ).origins.length === 0 && (
                        <div
                          className="rounded-md border border-state-warning/30 bg-state-warning/10 p-2.5 text-xs text-text-primary"
                          data-testid="widget-wildcard-origin-warning"
                        >
                          {values.strictOriginCheck
                            ? 'Strict origin check is enabled with an empty/wildcard allowlist. Add at least one explicit http(s) origin before saving.'
                            : 'Wildcard (*) origin mode active: any website can embed this widget. Add explicit parent origins and enable Strict Parent Origin Check for production lockdown.'}
                        </div>
                      )}
                    </div>
                  )}
                  {isAgent && (
                    <div className="space-y-4 rounded-md border border-border-button bg-bg-card p-3 sm:p-4">
                      <SwitchFormField
                        name="streamToolNarration"
                        label="Show intermediate tool narration"
                        tooltip="Controls whether intermediate text generated before tool calls is streamed to Widget/API callers. Turn off to display only the final synthesized answer, or customize below via a server-side prompt overlay."
                      ></SwitchFormField>
                      {form.formState.isDirty && (
                        <div className="rounded-md border border-state-warning/30 bg-state-warning/10 p-2.5 text-xs text-text-primary">
                          Unsaved widget settings: click Save widget settings so
                          narration preferences apply.
                        </div>
                      )}
                      {values.published && (
                        <div className="rounded-md border border-state-warning/30 bg-state-warning/10 p-2.5 text-xs text-text-primary">
                          Save widget settings AND re-publish if using{' '}
                          <code>release=true</code> so public widgets load this
                          updated configuration.
                        </div>
                      )}
                      {values.streamToolNarration && (
                        <FormField
                          control={form.control}
                          name="toolNarrationPrompt"
                          render={({ field }) => (
                            <FormItem>
                              <div className="flex items-center gap-1.5">
                                <FormLabel>
                                  Tool Narration Prompt Overlay (sys_prompt
                                  override)
                                </FormLabel>
                                <Tooltip>
                                  <TooltipTrigger asChild>
                                    <Info className="size-3.5 text-text-secondary cursor-help" />
                                  </TooltipTrigger>
                                  <TooltipContent className="max-w-xs text-xs">
                                    Appended server-side to the Agent system
                                    prompt whenever intermediate narration is
                                    enabled (never exposed publicly via
                                    /inputs). Use this to forbid technical terms
                                    like schema/API names during lookup.
                                  </TooltipContent>
                                </Tooltip>
                              </div>
                              <FormControl>
                                <Textarea
                                  rows={3}
                                  maxLength={2000}
                                  placeholder="Ví dụ: Chỉ nói tối đa 1 câu thân thiện bằng ngôn ngữ nghiệp vụ trước khi tra cứu, tuyệt đối không nhắc schema, API, tham số hay lỗi cú pháp."
                                  {...field}
                                />
                              </FormControl>
                              <FormMessage />
                            </FormItem>
                          )}
                        />
                      )}
                      <FormField
                        control={form.control}
                        name="tokenBudget"
                        render={({ field }) => (
                          <FormItem>
                            <div className="flex items-center gap-1.5">
                              <FormLabel>
                                Max Token Budget (per session/run, 0 =
                                unlimited)
                              </FormLabel>
                              <Tooltip>
                                <TooltipTrigger asChild>
                                  <Info className="size-3.5 text-text-secondary cursor-help" />
                                </TooltipTrigger>
                                <TooltipContent className="max-w-xs text-xs">
                                  Optional hard token ceiling stored on
                                  dsl.token_budget to bound multi-turn or deep
                                  agent loops.
                                </TooltipContent>
                              </Tooltip>
                            </div>
                            <FormControl>
                              <Input
                                type="number"
                                min={0}
                                step={1000}
                                placeholder="e.g. 64000 (empty = unlimited)"
                                data-testid="agent-token-budget-input"
                                value={field.value ?? ''}
                                onChange={(e) =>
                                  field.onChange(
                                    e.target.value === ''
                                      ? undefined
                                      : Number(e.target.value),
                                  )
                                }
                              />
                            </FormControl>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                    </div>
                  )}
                </TabsContent>
                <TabsContent value="widget" className="space-y-5">
                  <div className="rounded-md border border-border p-3 text-xs text-text-secondary">
                    These settings apply to the floating widget embed.
                  </div>
                  <div className="grid gap-4 md:grid-cols-2">
                    <RAGFlowFormItem name="widgetTitle" label="Widget title">
                      <Input placeholder="Chat Support"></Input>
                    </RAGFlowFormItem>
                    <RAGFlowFormItem name="widgetSubtitle" label="Subtitle">
                      <Input placeholder="We typically reply instantly"></Input>
                    </RAGFlowFormItem>
                    <RAGFlowFormItem
                      name="widgetFooterText"
                      label="Footer text"
                    >
                      <Input placeholder="Powered by RAGFlow"></Input>
                    </RAGFlowFormItem>
                    <RAGFlowFormItem
                      name="widgetFooterLink"
                      label="Footer redirect link"
                    >
                      <Input placeholder="https://ragflow.io"></Input>
                    </RAGFlowFormItem>
                    <FormField
                      control={form.control}
                      name="widgetAccentColor"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>Widget accent color</FormLabel>
                          <FormControl>
                            <div className="flex items-center gap-3">
                              <Input
                                type="color"
                                value={normalizeHexColor(
                                  field.value,
                                  '#2563eb',
                                )}
                                onChange={field.onChange}
                                className="h-10 w-16 p-1"
                              />
                              <Input {...field}></Input>
                            </div>
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <FormField
                      control={form.control}
                      name="widgetBackgroundColor"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>Background color</FormLabel>
                          <FormControl>
                            <div className="flex items-center gap-3">
                              <Input
                                type="color"
                                value={normalizeHexColor(
                                  field.value,
                                  '#ffffff',
                                )}
                                onChange={field.onChange}
                                className="h-10 w-16 p-1"
                              />
                              <Input {...field}></Input>
                            </div>
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <FormField
                      control={form.control}
                      name="widgetTextColor"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>Text color</FormLabel>
                          <FormControl>
                            <div className="flex items-center gap-3">
                              <Input
                                type="color"
                                value={normalizeHexColor(
                                  field.value,
                                  '#111827',
                                )}
                                onChange={field.onChange}
                                className="h-10 w-16 p-1"
                              />
                              <Input {...field}></Input>
                            </div>
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <FormField
                      control={form.control}
                      name="widgetHeaderTextColor"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>Header text color</FormLabel>
                          <FormControl>
                            <div className="flex items-center gap-3">
                              <Input
                                type="color"
                                value={normalizeHexColor(
                                  field.value,
                                  '#ffffff',
                                )}
                                onChange={field.onChange}
                                className="h-10 w-16 p-1"
                              />
                              <Input {...field}></Input>
                            </div>
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <FormField
                      control={form.control}
                      name="widgetFooterTextColor"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>Footer text color</FormLabel>
                          <FormControl>
                            <div className="flex items-center gap-3">
                              <Input
                                type="color"
                                value={normalizeHexColor(
                                  field.value,
                                  '#111827',
                                )}
                                onChange={field.onChange}
                                className="h-10 w-16 p-1"
                              />
                              <Input {...field}></Input>
                            </div>
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  </div>
                </TabsContent>
              </Tabs>
            </form>
          </Form>
          <div>
            <span>{t('search.embedCode')}</span>
            <div className="relative">
              <CopyToClipboard
                text={text}
                className="absolute right-3 top-3 z-10 border border-border bg-background/90 backdrop-blur-sm"
              />
              <SyntaxHighlighter
                className="max-h-[350px] overflow-auto scrollbar-auto pr-14"
                language="html"
                style={isDarkTheme ? oneDark : oneLight}
              >
                {text}
              </SyntaxHighlighter>
            </div>
          </div>
          <div className="flex gap-3">
            {isAgent && onSaveWidgetSettings && (
              <ButtonLoading
                onClick={handleSaveWidgetSettings}
                loading={savingWidgetSettings}
                className="flex-1"
                variant="secondary"
              >
                {t('flow.save')} widget settings
              </ButtonLoading>
            )}
            <Button
              onClick={handleOpenInNewTab}
              className={isAgent && onSaveWidgetSettings ? 'flex-1' : 'w-full'}
              variant="secondary"
            >
              <ExternalLink className="mr-2 h-4 w-4" />
              {t('common.openInNewTab')}
            </Button>
          </div>
          <div className=" font-medium mt-4 mb-1">
            {t(isAgent ? 'flow' : 'chat', { keyPrefix: 'header' })}
            <span className="ml-1 inline-block">ID</span>
          </div>
          <div className="bg-bg-card rounded-lg flex items-center justify-between p-2">
            <span>{token} </span>
            <CopyToClipboard text={token}></CopyToClipboard>
          </div>
          <a
            className="cursor-pointer text-accent-primary inline-block"
            href={
              isAgent
                ? 'https://ragflow.io/docs/dev/http_api_reference#create-session-with-agent'
                : 'https://ragflow.io/docs/dev/http_api_reference#create-session-with-chat-assistant'
            }
            target="_blank"
            rel="noreferrer"
          >
            {t(`${isAgent ? 'flow' : 'chat'}.howUseId`)}
          </a>
        </section>
      </DialogContent>
    </Dialog>
  );
}

export default memo(EmbedDialog);
