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

import type { GalleryImageItem, VideoCardItem } from '../types';

const VideoMimeByExtension: Record<string, string> = {
  '.mp4': 'video/mp4',
  '.m4v': 'video/mp4',
  '.webm': 'video/webm',
  '.mov': 'video/quicktime',
  '.ogv': 'video/ogg',
};

const VideoExtensionPattern = /\.(mp4|webm|mov|m4v|ogv)$/i;
const AtlasPublicMediaPathPattern = /\/api\/v1\/public-media\//i;
const FencedCodeBlockPattern = /```[\s\S]*?```/g;
const MarkdownImagePattern = /!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)/g;
const HtmlImgPattern = /<img\b[^>]*\bsrc=["']([^"']+)["'][^>]*>/gi;
const HtmlAltPattern = /\balt=["']([^"']*)["']/i;
const MarkdownLinkPattern = /(?<!!)\[([^\]]+)\]\(([^)\s]+)(?:\s+"[^"]*")?\)/g;
const LeadingPlaySymbolPattern = /^[▶►▸▷]\s*/;

/**
 * Allows only explicit HTTP(S) URLs (rejects javascript:, vbscript:, data:).
 */
export function isSafeHttpUrl(raw: string): boolean {
  const trimmed = raw?.trim();
  if (!trimmed) {
    return false;
  }
  try {
    const parsed = new URL(trimmed, 'https://placeholder.local');
    if (trimmed.startsWith('/') && !trimmed.startsWith('//')) {
      return true;
    }
    return parsed.protocol === 'http:' || parsed.protocol === 'https:';
  } catch {
    return false;
  }
}

/**
 * Allows HTTP(S), safe root-relative paths, and inline `data:image/*` URIs.
 */
export function isSafeImageSrc(raw: string): boolean {
  const trimmed = raw?.trim();
  if (!trimmed) {
    return false;
  }
  if (/^data:image\/(?:png|jpe?g|gif|webp|avif|bmp);base64,/i.test(trimmed)) {
    return true;
  }
  return isSafeHttpUrl(trimmed);
}

/**
 * Reports whether a URL points at the EvidenceAtlas Public Media Bridge.
 */
export function isAtlasPublicMediaUrl(raw: string): boolean {
  const trimmed = raw?.trim();
  if (!trimmed || !isSafeHttpUrl(trimmed)) {
    return false;
  }
  try {
    const parsed = new URL(trimmed, 'https://placeholder.local');
    return AtlasPublicMediaPathPattern.test(parsed.pathname);
  } catch {
    return false;
  }
}

/**
 * Classifies a URL as a Range-206-streamable video by checking `parsed.pathname`
 * so HMAC query parameters (`?rev=2&sig=...`) do not hide the file extension.
 */
export function classifyVideoUrl(raw: string): {
  isVideo: boolean;
  mimeType: string;
  isAtlas: boolean;
} {
  const trimmed = raw?.trim();
  if (!trimmed || !isSafeHttpUrl(trimmed)) {
    return { isVideo: false, mimeType: '', isAtlas: false };
  }
  try {
    const parsed = new URL(trimmed, 'https://placeholder.local');
    const extMatch = VideoExtensionPattern.exec(parsed.pathname);
    if (!extMatch) {
      return {
        isVideo: false,
        mimeType: '',
        isAtlas: AtlasPublicMediaPathPattern.test(parsed.pathname),
      };
    }
    const extKey = `.${extMatch[1].toLowerCase()}`;
    return {
      isVideo: true,
      mimeType: VideoMimeByExtension[extKey] || 'video/mp4',
      isAtlas: AtlasPublicMediaPathPattern.test(parsed.pathname),
    };
  } catch {
    return { isVideo: false, mimeType: '', isAtlas: false };
  }
}

function stripCodeFences(markdown: string): string {
  return markdown.replace(FencedCodeBlockPattern, '');
}

/**
 * Extracts unique, safe image items from assistant Markdown for carousel/lightbox navigation.
 */
export function extractMarkdownImages(markdown: string): GalleryImageItem[] {
  if (!markdown) {
    return [];
  }
  const source = stripCodeFences(markdown);
  const items: GalleryImageItem[] = [];
  const seen = new Set<string>();

  const pushImage = (srcRaw: string, altRaw: string) => {
    const src = srcRaw.trim();
    if (!isSafeImageSrc(src) || seen.has(src)) {
      return;
    }
    if (classifyVideoUrl(src).isVideo) {
      return;
    }
    seen.add(src);
    items.push({
      src,
      alt: altRaw.trim() || 'Hình ảnh hướng dẫn',
      isAtlas: isAtlasPublicMediaUrl(src),
    });
  };

  MarkdownImagePattern.lastIndex = 0;
  let match = MarkdownImagePattern.exec(source);
  while (match !== null) {
    pushImage(match[2], match[1]);
    match = MarkdownImagePattern.exec(source);
  }

  HtmlImgPattern.lastIndex = 0;
  let htmlMatch = HtmlImgPattern.exec(source);
  while (htmlMatch !== null) {
    const altMatch = HtmlAltPattern.exec(htmlMatch[0]);
    pushImage(htmlMatch[1], altMatch ? altMatch[1] : '');
    htmlMatch = HtmlImgPattern.exec(source);
  }

  return items;
}

/**
 * Extracts unique video preview cards from Markdown hyperlinks such as
 * `[▶ Hướng dẫn tạo phiếu](https://atlas.demego.vn/api/v1/public-media/.../guide.mp4?rev=1&sig=...)`.
 */
export function extractVideoCardsFromMarkdown(
  markdown: string,
): VideoCardItem[] {
  if (!markdown) {
    return [];
  }
  const source = stripCodeFences(markdown);
  const videos: VideoCardItem[] = [];
  const seen = new Set<string>();

  MarkdownLinkPattern.lastIndex = 0;
  let match = MarkdownLinkPattern.exec(source);
  while (match !== null) {
    const rawCaption = match[1].trim();
    const rawUrl = match[2].trim();
    const info = classifyVideoUrl(rawUrl);
    if (info.isVideo && !seen.has(rawUrl)) {
      seen.add(rawUrl);
      const cleanTitle =
        rawCaption.replace(LeadingPlaySymbolPattern, '').trim() ||
        'Video hướng dẫn';
      videos.push({
        src: rawUrl,
        title: cleanTitle,
        mimeType: info.mimeType,
        isAtlas: info.isAtlas,
      });
    }
    match = MarkdownLinkPattern.exec(source);
  }

  return videos;
}
