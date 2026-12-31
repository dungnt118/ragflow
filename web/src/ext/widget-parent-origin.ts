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

import { extractNormalizedOrigin } from './origin-matcher';

export const HeaderWidgetParentOrigin = 'X-Widget-Parent-Origin';

const PublicBotPath = /^\/api\/v1\/(agentbots|chatbots)\//;

/**
 * Origin of the page embedding this window, or null when not framed or unknown.
 * Both sources are set by the browser, so the embedding page cannot forge them.
 */
export function resolveWidgetParentOrigin(win: Window = window): string | null {
  if (win.parent === win) {
    return null;
  }
  const raw = win.location.ancestorOrigins?.[0] || win.document.referrer;
  const parsed = extractNormalizedOrigin(raw);
  return parsed.ok ? parsed.value : null;
}

/**
 * Inside an iframe, attaches `X-Widget-Parent-Origin` to same-origin
 * agentbot/chatbot calls made through either `fetch` or `XMLHttpRequest`.
 */
export function installWidgetParentOriginHeader(win: Window = window): void {
  const parentOrigin = resolveWidgetParentOrigin(win);
  if (!parentOrigin) {
    return;
  }

  const isPublicBotCall = (url: string | URL) => {
    const target = new URL(url, win.location.href);
    return (
      target.origin === win.location.origin &&
      PublicBotPath.test(target.pathname)
    );
  };

  const originalFetch = (win as Window & typeof globalThis).fetch;
  if (originalFetch) {
    (win as Window & typeof globalThis).fetch = (input, init) => {
      const isRequest = typeof input === 'object' && 'url' in input;
      if (!isPublicBotCall(isRequest ? input.url : input)) {
        return originalFetch.call(win, input, init);
      }
      const headers = new Headers(
        init?.headers ?? (isRequest ? input.headers : undefined),
      );
      headers.set(HeaderWidgetParentOrigin, parentOrigin);
      return originalFetch.call(win, input, { ...init, headers });
    };
  }

  const xhr = (win as Window & typeof globalThis).XMLHttpRequest.prototype;
  const originalOpen = xhr.open;
  const originalSend = xhr.send;
  const publicBotRequests = new WeakSet<XMLHttpRequest>();

  xhr.open = function (
    this: XMLHttpRequest,
    ...args: Parameters<XMLHttpRequest['open']>
  ) {
    if (isPublicBotCall(args[1])) {
      publicBotRequests.add(this);
    } else {
      publicBotRequests.delete(this);
    }
    return originalOpen.apply(this, args);
  } as XMLHttpRequest['open'];

  xhr.send = function (this: XMLHttpRequest, body) {
    if (publicBotRequests.has(this)) {
      this.setRequestHeader(HeaderWidgetParentOrigin, parentOrigin);
    }
    return originalSend.call(this, body);
  };
}
