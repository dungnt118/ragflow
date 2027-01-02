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

import type { DraftCardItem, DraftDetailEntry } from '../types';

/**
 * Exact draft identifier pattern matching `FRONTEND/cms/packages/ai-chat/src/postMessageBridge.ts`.
 */
export const DraftIdPattern = /^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$/;

const DraftFencePattern = /```(qltn-draft|draft|json)\s*\r?\n([\s\S]*?)```/gi;
const ConfirmUrlPattern =
  /\/api\/user-mcp\/drafts\/([A-Za-z0-9][A-Za-z0-9._:-]{0,127})\/confirm(?:\?([^)\s"'`<>]+))?/gi;
const InlineDraftIdPattern =
  /(?:draftId|draft_id|Mã bản nháp)\s*[:=]\s*`?([A-Za-z0-9][A-Za-z0-9._:-]{0,127})`?/gi;
const InlineRegcodePattern =
  /(?:regcode|Mã dự án|Nơi làm việc)\s*[:=]\s*`?([A-Za-z0-9][A-Za-z0-9._-]{0,63})`?/i;

const MaxDetailEntries = 8;
const MaxDetailValueLen = 140;

function readStringField(
  obj: Record<string, unknown>,
  keys: readonly string[],
): string | undefined {
  for (const key of keys) {
    const val = obj[key];
    if (typeof val === 'string') {
      const trimmed = val.trim();
      if (trimmed) {
        return trimmed;
      }
    }
  }
  return undefined;
}

function formatDetailValue(raw: unknown): string {
  if (raw === null || raw === undefined) {
    return '';
  }
  if (typeof raw === 'string') {
    return raw.trim().slice(0, MaxDetailValueLen);
  }
  if (typeof raw === 'number' || typeof raw === 'boolean') {
    return String(raw);
  }
  try {
    return JSON.stringify(raw).slice(0, MaxDetailValueLen);
  } catch {
    return '';
  }
}

function extractDetails(obj: Record<string, unknown>): DraftDetailEntry[] {
  const source =
    (obj.details &&
    typeof obj.details === 'object' &&
    !Array.isArray(obj.details)
      ? (obj.details as Record<string, unknown>)
      : null) ||
    (obj.fields && typeof obj.fields === 'object' && !Array.isArray(obj.fields)
      ? (obj.fields as Record<string, unknown>)
      : null) ||
    (obj.payload &&
    typeof obj.payload === 'object' &&
    !Array.isArray(obj.payload)
      ? (obj.payload as Record<string, unknown>)
      : null);

  if (!source) {
    return [];
  }

  const entries: DraftDetailEntry[] = [];
  for (const [key, rawValue] of Object.entries(source)) {
    if (entries.length >= MaxDetailEntries) {
      break;
    }
    const value = formatDetailValue(rawValue);
    if (value) {
      entries.push({ key, value });
    }
  }
  return entries;
}

function parseDraftObject(rawJson: string): DraftCardItem | null {
  let parsed: unknown;
  try {
    parsed = JSON.parse(rawJson.trim());
  } catch {
    return null;
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    return null;
  }
  const obj = parsed as Record<string, unknown>;
  const rawDraftId = readStringField(obj, ['draftId', 'draft_id']);
  if (!rawDraftId || !DraftIdPattern.test(rawDraftId)) {
    return null;
  }

  const toolName = readStringField(obj, ['toolName', 'tool_name', 'action']);
  const title =
    readStringField(obj, ['title', 'label']) ||
    (toolName
      ? `Bản nháp thao tác: ${toolName}`
      : 'Bản nháp QLTN chờ xác nhận');

  return {
    draftId: rawDraftId,
    title,
    toolName,
    summary: readStringField(obj, ['summary', 'description', 'message']),
    regcode: readStringField(obj, ['regcode', 'tenant', 'tenant_regcode']),
    status: readStringField(obj, ['status']),
    expiresAt: readStringField(obj, ['expiresAt', 'expires_at']),
    details: extractDetails(obj),
  };
}

/**
 * Extracts QLTN User-MCP draft confirmation cards from assistant Markdown.
 * Supports both fenced structured blocks (`qltn-draft`/`draft`/`json`) and
 * inline confirm URLs or `draftId` markers while deduplicating by `draftId`.
 */
export function extractDraftCardsFromMarkdown(markdown: string): {
  drafts: DraftCardItem[];
  cleanedMarkdown: string;
} {
  if (!markdown) {
    return { drafts: [], cleanedMarkdown: '' };
  }

  const drafts: DraftCardItem[] = [];
  const seenIds = new Set<string>();

  const registerDraft = (item: DraftCardItem) => {
    if (!DraftIdPattern.test(item.draftId) || seenIds.has(item.draftId)) {
      return;
    }
    seenIds.add(item.draftId);
    drafts.push(item);
  };

  // Format A: fenced JSON blocks carrying a valid draftId / draft_id.
  const cleanedMarkdown = markdown.replace(
    DraftFencePattern,
    (fullMatch, lang: string, body: string) => {
      const card = parseDraftObject(body);
      if (!card) {
        return fullMatch;
      }
      registerDraft(card);
      const lowerLang = lang.toLowerCase();
      if (
        lowerLang === 'qltn-draft' ||
        lowerLang === 'draft' ||
        lowerLang === 'json'
      ) {
        return '';
      }
      return fullMatch;
    },
  );

  // Format B1: explicit confirm URLs like /api/user-mcp/drafts/{id}/confirm?regcode=T01
  const textWithoutFences = cleanedMarkdown.replace(/```[\s\S]*?```/g, '');
  ConfirmUrlPattern.lastIndex = 0;
  let urlMatch = ConfirmUrlPattern.exec(textWithoutFences);
  while (urlMatch !== null) {
    const draftId = urlMatch[1];
    let regcode: string | undefined;
    if (urlMatch[2]) {
      try {
        const params = new URLSearchParams(urlMatch[2]);
        const rawRegcode = params.get('regcode')?.trim();
        if (rawRegcode) {
          regcode = rawRegcode;
        }
      } catch {
        regcode = undefined;
      }
    }
    registerDraft({
      draftId,
      title: 'Bản nháp QLTN chờ xác nhận',
      regcode,
      details: [],
    });
    urlMatch = ConfirmUrlPattern.exec(textWithoutFences);
  }

  // Format B2: inline markers such as `draftId: drf_abc123` or `Mã bản nháp: drf_abc123`
  InlineDraftIdPattern.lastIndex = 0;
  let inlineMatch = InlineDraftIdPattern.exec(textWithoutFences);
  while (inlineMatch !== null) {
    const draftId = inlineMatch[1].replace(/[.:]+$/, '');
    const regcodeMatch = InlineRegcodePattern.exec(textWithoutFences);
    registerDraft({
      draftId,
      title: 'Bản nháp QLTN chờ xác nhận',
      regcode: regcodeMatch ? regcodeMatch[1] : undefined,
      details: [],
    });
    inlineMatch = InlineDraftIdPattern.exec(textWithoutFences);
  }

  return {
    drafts,
    cleanedMarkdown: cleanedMarkdown.replace(/\n{3,}/g, '\n\n').trim(),
  };
}
