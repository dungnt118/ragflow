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

import FloatingChatWidget from '@/components/floating-chat-widget';
import React from 'react';
import { WidgetV2Shell } from './components/widget-v2-shell';

/**
 * Ring-0 entry point for Widget v2 (`web/src/ext/widget-v2/`).
 * Keeps legacy launcher iframes (`mode=master|button`) and explicit v1 opt-out
 * (`widget_version=v1` / `widget_v1=1`) on the untouched upstream widget.
 */
export const WidgetV2Entry: React.FC = () => {
  const search = typeof window !== 'undefined' ? window.location.search : '';
  const params = new URLSearchParams(search);
  const mode = (params.get('mode') || 'full').trim().toLowerCase();
  const version = (params.get('widget_version') || '').trim().toLowerCase();
  const forceV1 = params.get('widget_v1') === '1';

  if (mode === 'master' || mode === 'button' || version === 'v1' || forceV1) {
    return <FloatingChatWidget />;
  }

  return <WidgetV2Shell />;
};

export * from './types';
export { WidgetV2Shell } from './components/widget-v2-shell';
