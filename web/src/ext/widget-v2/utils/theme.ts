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

import type { WidgetThemeConfig } from '../types';

export const DefaultAccentColor = '#2563eb';
export const DefaultBackgroundColor = '#ffffff';
export const DefaultTextColor = '#111827';
export const DefaultHeaderTextColor = '#ffffff';
export const DefaultFooterTextColor = '#111827';

/**
 * Normalizes a hex color string and falls back when invalid.
 */
export function normalizeHexColor(
  value: string | null,
  fallback: string,
): string {
  return value && /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.test(value.trim())
    ? value.trim()
    : fallback;
}

/**
 * Darkens a hex color to derive hover and gradient stops for widget chrome.
 */
export function darkenHexColor(hexColor: string, amount = 0.14): string {
  const normalizedHex = hexColor.replace('#', '');
  const expandedHex =
    normalizedHex.length === 3
      ? normalizedHex
          .split('')
          .map((char) => `${char}${char}`)
          .join('')
      : normalizedHex;
  const channels = expandedHex.match(/.{2}/g);
  if (!channels) {
    return hexColor;
  }

  return `#${channels
    .map((channel) => {
      const value = parseInt(channel, 16);
      const adjusted = Math.max(
        0,
        Math.min(255, Math.round(value * (1 - amount))),
      );
      return adjusted.toString(16).padStart(2, '0');
    })
    .join('')}`;
}

/**
 * Validates a widget footer link and only allows HTTP(S) destinations.
 */
export function normalizeWidgetFooterLink(
  value: string | null,
): string | undefined {
  const trimmed = value?.trim();
  if (!trimmed) {
    return undefined;
  }
  const candidate = /^[a-z][a-z\d+.-]*:/i.test(trimmed)
    ? trimmed
    : `https://${trimmed}`;

  try {
    const parsed = new URL(candidate);
    if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
      return parsed.toString();
    }
  } catch {
    return undefined;
  }
  return undefined;
}

/**
 * Parses widget appearance and behavior flags from the iframe query string.
 */
export function parseWidgetThemeConfig(search: string): WidgetThemeConfig {
  const urlParams = new URLSearchParams(search);
  const widgetAccentColor = normalizeHexColor(
    urlParams.get('widget_accent_color'),
    DefaultAccentColor,
  );

  return {
    mode: urlParams.get('mode') || 'full',
    enableStreaming: urlParams.get('streaming') !== 'false',
    isMuted: urlParams.get('muted') === 'true',
    widgetVersion: urlParams.get('widget_version'),
    widgetV1: urlParams.get('widget_v1'),
    widgetTitle: urlParams.get('widget_title') || undefined,
    widgetSubtitle: urlParams.get('widget_subtitle') || undefined,
    widgetFooter: urlParams.get('widget_footer') || undefined,
    widgetFooterLink: normalizeWidgetFooterLink(
      urlParams.get('widget_footer_link'),
    ),
    widgetAccentColor,
    widgetAccentColorStrong: darkenHexColor(widgetAccentColor, 0.14),
    widgetBackgroundColor: normalizeHexColor(
      urlParams.get('widget_background_color'),
      DefaultBackgroundColor,
    ),
    widgetTextColor: normalizeHexColor(
      urlParams.get('widget_text_color'),
      DefaultTextColor,
    ),
    widgetHeaderTextColor: normalizeHexColor(
      urlParams.get('widget_header_text_color'),
      DefaultHeaderTextColor,
    ),
    widgetFooterTextColor: normalizeHexColor(
      urlParams.get('widget_footer_text_color'),
      DefaultFooterTextColor,
    ),
  };
}
