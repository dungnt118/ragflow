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

'use client';

import { UseFormReturn, useWatch } from 'react-hook-form';
import { z } from 'zod';

import { SelectWithSearch } from '@/components/originui/select-with-search';
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import { IModalProps } from '@/interfaces/common';
import { buildOptions } from '@/utils/form';
import { loader } from '@monaco-editor/react';
import { Info } from 'lucide-react';
import { ChangeEvent, useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { validateTargetHeader } from './mcp-connection';

loader.config({ paths: { vs: '/vs' } });

export const FormId = 'EditMcpForm';

export enum ServerType {
  SSE = 'sse',
  StreamableHttp = 'streamable-http',
}

const ServerTypeOptions = buildOptions(ServerType);

const AuthModeOptions = [
  { label: 'Static (Server Token)', value: 'static' },
  { label: 'Dynamic (Forward Session Header)', value: 'dynamic' },
];

const AuthSchemeOptions = [
  { label: 'Passthrough (forward header value as-is)', value: 'passthrough' },
  { label: 'Bearer (prefix "Bearer " when omitted)', value: 'bearer' },
];

export function useBuildFormSchema() {
  const { t } = useTranslation();

  const FormSchema = z.object({
    name: z
      .string()
      .min(1, {
        message: t('common.mcp.namePlaceholder'),
      })
      .regex(/^[a-zA-Z0-9_-]{1,64}$/, {
        message: t('common.mcp.nameRequired'),
      })
      .trim(),
    url: z
      .string()
      .url()
      .min(1, {
        message: t('common.mcp.urlPlaceholder'),
      })
      .trim(),
    server_type: z
      .string()
      .min(1, {
        message: t('common.pleaseSelect'),
      })
      .trim(),
    authorization_token: z.string().optional(),
    auth_mode: z.enum(['static', 'dynamic']).default('static'),
    target_header: z
      .string()
      .optional()
      .refine((val) => !val?.trim() || validateTargetHeader(val) === null, {
        message:
          'Target header must be a valid non-reserved HTTP header token.',
      }),
    scheme: z.enum(['passthrough', 'bearer']).default('passthrough'),
    temporary_test_token: z.string().optional(),
  });

  return FormSchema;
}

export function EditMcpForm({
  form,
  onOk,
  onConfigFieldChange,
  readOnly = false,
}: IModalProps<any> & {
  form: UseFormReturn<any>;
  onConfigFieldChange: (kind: 'endpoint' | 'policy' | 'secret') => void;
  readOnly?: boolean;
}) {
  const { t } = useTranslation();
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  const FormSchema = useBuildFormSchema();
  const authMode = useWatch({ control: form.control, name: 'auth_mode' });

  const onSubmit = useCallback(
    (data: z.infer<typeof FormSchema>) => {
      onOk?.(data);
    },
    [onOk],
  );

  const handleEndpointInputChange = useCallback(
    (onChange: (value: string) => void) =>
      (e: ChangeEvent<HTMLInputElement>) => {
        onChange(e.target.value.trim());
        onConfigFieldChange('endpoint');
      },
    [onConfigFieldChange],
  );

  const handleServerTypeChange = useCallback(
    (onChange: (value: string) => void) => (value: string) => {
      onChange(value);
      onConfigFieldChange('endpoint');
    },
    [onConfigFieldChange],
  );

  const handleAuthModeChange = useCallback(
    (onChange: (value: string) => void) => (value: string) => {
      onChange(value);
      onConfigFieldChange('policy');
    },
    [onConfigFieldChange],
  );

  const handleTargetHeaderChange = useCallback(
    (onChange: (value: string) => void) =>
      (e: ChangeEvent<HTMLInputElement>) => {
        onChange(e.target.value.trim());
        onConfigFieldChange('policy');
      },
    [onConfigFieldChange],
  );

  const handleSecretChange = useCallback(
    (onChange: (value: string) => void) =>
      (e: ChangeEvent<HTMLInputElement>) => {
        onChange(e.target.value.trim());
        onConfigFieldChange('secret');
      },
    [onConfigFieldChange],
  );

  return (
    <Form {...form}>
      <form
        onSubmit={form.handleSubmit(onSubmit)}
        className="space-y-4 sm:space-y-5"
        id={FormId}
      >
        <FormField
          control={form.control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel required>{t('common.name')}</FormLabel>
              <FormControl>
                <Input
                  placeholder={t('common.mcp.namePlaceholder')}
                  {...field}
                  autoComplete="off"
                  disabled={readOnly}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={form.control}
          name="url"
          render={({ field }) => (
            <FormItem>
              <FormLabel required>{t('mcp.url')}</FormLabel>
              <FormControl>
                <Input
                  placeholder={t('common.mcp.urlPlaceholder')}
                  {...field}
                  autoComplete="off"
                  disabled={readOnly}
                  onChange={handleEndpointInputChange(field.onChange)}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={form.control}
          name="server_type"
          render={({ field }) => (
            <FormItem>
              <FormLabel required>{t('mcp.serverType')}</FormLabel>
              <FormControl>
                <SelectWithSearch
                  {...field}
                  options={ServerTypeOptions}
                  disabled={readOnly}
                  onChange={handleServerTypeChange(field.onChange)}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="auth_mode"
          render={({ field }) => (
            <FormItem>
              <div className="flex items-center gap-1.5">
                <FormLabel>Authentication Mode</FormLabel>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Info className="size-3.5 text-text-secondary cursor-help" />
                  </TooltipTrigger>
                  <TooltipContent className="max-w-xs text-xs">
                    Static uses one server token. Dynamic forwards each chat/API
                    request&apos;s X-MCP-Authorization header and omits tools
                    silently if no valid header is provided (no static
                    fallback).
                  </TooltipContent>
                </Tooltip>
              </div>
              <FormControl>
                <SelectWithSearch
                  value={field.value || 'static'}
                  options={AuthModeOptions}
                  disabled={readOnly}
                  onChange={handleAuthModeChange(field.onChange)}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        {authMode === 'dynamic' ? (
          <div className="space-y-4 rounded-md border border-border-button bg-bg-card p-3 sm:p-4">
            <div className="rounded-md border border-state-warning/30 bg-state-warning/10 p-2.5 text-xs text-text-primary">
              Saving in <strong>Dynamic</strong> mode purges any persisted
              static token or matching header. Chat sessions without an
              authorization header will skip this MCP server&apos;s tools and
              answer using remaining datasets/tools.
            </div>
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="target_header"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Upstream Target Header</FormLabel>
                    <FormControl>
                      <Input
                        placeholder="Authorization"
                        {...field}
                        autoComplete="off"
                        disabled={readOnly}
                        onChange={handleTargetHeaderChange(field.onChange)}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="scheme"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Header Format Scheme</FormLabel>
                    <FormControl>
                      <SelectWithSearch
                        value={field.value || 'passthrough'}
                        options={AuthSchemeOptions}
                        disabled={readOnly}
                        onChange={handleAuthModeChange(field.onChange)}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
            <FormField
              control={form.control}
              name="temporary_test_token"
              render={({ field }) => (
                <FormItem>
                  <div className="flex items-center gap-1.5">
                    <FormLabel>Temporary Test Token (RAM only)</FormLabel>
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <Info className="size-3.5 text-text-secondary cursor-help" />
                      </TooltipTrigger>
                      <TooltipContent className="max-w-xs text-xs">
                        Used only during tool discovery / Test and cleared when
                        this dialog closes. Never stored in database.
                      </TooltipContent>
                    </Tooltip>
                  </div>
                  <FormControl>
                    <Input
                      placeholder="Optional Bearer/raw token to discover or refresh tools"
                      {...field}
                      autoComplete="off"
                      type="password"
                      disabled={readOnly}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </div>
        ) : (
          <FormField
            control={form.control}
            name="authorization_token"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Authorization Token</FormLabel>
                <FormControl>
                  <Input
                    placeholder={t('common.mcp.tokenPlaceholder')}
                    {...field}
                    autoComplete="off"
                    type="password"
                    disabled={readOnly}
                    onChange={handleSecretChange(field.onChange)}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        )}
      </form>
    </Form>
  );
}
