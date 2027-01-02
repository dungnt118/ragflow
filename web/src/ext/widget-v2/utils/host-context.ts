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

import type { HostPageContext } from '../types';

export const MaxHostPathnameLength = 160;
export const MaxHostModuleKeyLength = 64;
export const MaxHostPageTitleLength = 120;

const SensitiveValuePatterns: readonly RegExp[] = [
  /^Bearer\s+/i,
  /^eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+/,
  /^umcp_/i,
  /(?:^|[?&;\s])(?:token|access_token|refresh_token|id_token|jwt|password|secret|authorization)=/i,
];

const HostContextPrefixPattern =
  /^\[Trang hiện tại:\s*([^\]\n]+?)(?:\s*\((\/[^)\n]*)\))?\]\n([\s\S]*)$/;

function stripControlChars(raw: string): string {
  let out = '';
  for (let i = 0; i < raw.length; i += 1) {
    const code = raw.charCodeAt(i);
    if (code >= 0x20 && code !== 0x7f) {
      out += raw[i];
    }
  }
  return out;
}

function isSensitiveValue(value: string): boolean {
  return SensitiveValuePatterns.some((pattern) => pattern.test(value));
}

function sanitizeTextField(raw: unknown, maxLength: number): string {
  if (typeof raw !== 'string') {
    return '';
  }
  const cleaned = stripControlChars(raw).replace(/\s+/g, ' ').trim();
  if (!cleaned || isSensitiveValue(cleaned)) {
    return '';
  }
  return cleaned.slice(0, maxLength);
}

function sanitizePathname(raw: unknown): string {
  if (typeof raw !== 'string') {
    return '';
  }
  let cleaned = stripControlChars(raw).trim();
  if (!cleaned) {
    return '';
  }
  const queryIdx = cleaned.indexOf('?');
  if (queryIdx >= 0) {
    cleaned = cleaned.slice(0, queryIdx);
  }
  const hashIdx = cleaned.indexOf('#');
  if (hashIdx >= 0) {
    cleaned = cleaned.slice(0, hashIdx);
  }
  cleaned = cleaned.replace(/[\r\n\t]+/g, '').trim();
  if (!cleaned || isSensitiveValue(cleaned)) {
    return '';
  }
  if (!cleaned.startsWith('/')) {
    cleaned = `/${cleaned}`;
  }
  // Collapse accidental double slashes without dropping single root slash.
  cleaned = cleaned.replace(/\/{2,}/g, '/');
  return cleaned.slice(0, MaxHostPathnameLength);
}

/**
 * Sanitizes `DEMEPRO_WIDGET_HOST_CONTEXT` payloads from the embedding CMS.
 * Strips query/hash, control characters, and credential-like strings so only
 * safe navigation metadata ever reaches UI state or prompts.
 */
export function sanitizeHostPageContext(raw: unknown): HostPageContext | null {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) {
    return null;
  }
  const record = raw as Record<string, unknown>;
  const pathname = sanitizePathname(record.pathname);
  const moduleKey = sanitizeTextField(record.moduleKey, MaxHostModuleKeyLength);
  const pageTitle = sanitizeTextField(record.pageTitle, MaxHostPageTitleLength);

  if (!pathname && !moduleKey && !pageTitle) {
    return null;
  }

  return {
    pathname,
    moduleKey,
    pageTitle,
  };
}

/**
 * Formats a concise human-readable label for a sanitized host context.
 */
export function getHostContextLabel(ctx: HostPageContext): string {
  return ctx.pageTitle || ctx.moduleKey || ctx.pathname;
}

/**
 * Attaches active CMS screen context to an outgoing question when enabled.
 * Leaves the question untouched when disabled or absent to keep FAQ T0 cache keys exact.
 */
export function formatQueryWithHostContext(
  question: string,
  ctx: HostPageContext | null,
  enabled: boolean,
): string {
  const trimmed = question.trim();
  if (!trimmed || !ctx || !enabled) {
    return question;
  }
  const label = getHostContextLabel(ctx).replace(/[[\]]/g, '').trim();
  const safePath = ctx.pathname.replace(/[()]/g, '').trim();
  if (!label && !safePath) {
    return question;
  }
  const header =
    safePath && label !== safePath
      ? `[Trang hiện tại: ${label} (${safePath})]`
      : `[Trang hiện tại: ${label || safePath}]`;
  return `${header}\n${trimmed}`;
}

/**
 * Separates an optional `[Trang hiện tại: ...]` context prefix from a user bubble
 * so the UI can display it as a compact badge above the user's message.
 */
export function parseHostContextFromUserMessage(content: string): {
  contextLabel: string | null;
  contextPath: string | null;
  body: string;
} {
  if (!content) {
    return { contextLabel: null, contextPath: null, body: '' };
  }
  const match = HostContextPrefixPattern.exec(content);
  if (!match) {
    return { contextLabel: null, contextPath: null, body: content };
  }
  return {
    contextLabel: match[1].trim() || null,
    contextPath: match[2]?.trim() || null,
    body: match[3],
  };
}
