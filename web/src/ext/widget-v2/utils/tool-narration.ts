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

import { MessageEventType, type IEventList } from '@/hooks/use-send-message';
import { ToolNarrationState, type ToolNarrationStep } from '../types';

const RetrievingTagPattern = /<retrieving>([\s\S]*?)<\/retrieving>/gi;

function mapToolLabel(rawName: string, componentType?: string): string {
  const normalized = `${rawName} ${componentType ?? ''}`.toLowerCase();
  if (
    normalized.includes('search_my_dateset') ||
    normalized.includes('retrieval') ||
    normalized.includes('knowledge') ||
    normalized.includes('dataset')
  ) {
    return 'Tra cứu kho tri thức';
  }
  if (
    normalized.includes('mcp') ||
    normalized.includes('qltn') ||
    normalized.includes('guide') ||
    normalized.includes('draft')
  ) {
    return 'Truy vấn dữ liệu QLTN';
  }
  if (normalized.includes('agent')) {
    return 'Phân tích & tổng hợp';
  }
  if (normalized.includes('message') || normalized.includes('answer')) {
    return 'Soạn phản hồi';
  }
  if (normalized.includes('llm') || normalized.includes('generate')) {
    return 'Xử lý ngôn ngữ';
  }
  if (rawName.trim()) {
    return rawName.trim();
  }
  return 'Đang xử lý yêu cầu';
}

function isHiddenStructuralNode(componentType?: string): boolean {
  const lower = (componentType ?? '').toLowerCase();
  return lower === 'begin' || lower === 'beginid' || lower === 'start';
}

/**
 * Converts agent SSE node telemetry events into compact Vietnamese tool narration steps.
 */
export function buildToolNarrationSteps(
  events: IEventList | undefined,
  content?: string,
): ToolNarrationStep[] {
  const stepMap = new Map<string, ToolNarrationStep>();

  if (Array.isArray(events)) {
    for (const ev of events) {
      if (
        ev.event !== MessageEventType.NodeStarted &&
        ev.event !== MessageEventType.NodeFinished &&
        ev.event !== MessageEventType.NodeLogs
      ) {
        continue;
      }
      const data = ev.data as
        | {
            component_id?: string;
            component_name?: string;
            component_type?: string;
            error?: string | null;
            elapsed_time?: number;
            logs?: { name?: string };
          }
        | undefined;
      if (!data || isHiddenStructuralNode(data.component_type)) {
        continue;
      }

      const rawName =
        data.logs?.name || data.component_name || data.component_type || '';
      const id =
        data.component_id ||
        data.logs?.name ||
        `${ev.event}-${data.component_name ?? 'step'}`;
      const existing = stepMap.get(id);

      let nextState = existing?.state ?? ToolNarrationState.Running;
      if (data.error) {
        nextState = ToolNarrationState.Error;
      } else if (
        ev.event === MessageEventType.NodeFinished ||
        ev.event === MessageEventType.NodeLogs
      ) {
        nextState = ToolNarrationState.Completed;
      } else if (ev.event === MessageEventType.NodeStarted && !existing) {
        nextState = ToolNarrationState.Running;
      }

      const elapsedMs =
        typeof data.elapsed_time === 'number' &&
        Number.isFinite(data.elapsed_time)
          ? Math.round(data.elapsed_time * 1000)
          : existing?.elapsedMs;

      stepMap.set(id, {
        id,
        label: mapToolLabel(rawName, data.component_type),
        toolName: rawName || undefined,
        state: nextState,
        elapsedMs,
      });
    }
  }

  if (stepMap.size === 0 && content) {
    RetrievingTagPattern.lastIndex = 0;
    let idx = 0;
    let match = RetrievingTagPattern.exec(content);
    while (match !== null) {
      const snippet = match[1].replace(/\s+/g, ' ').trim();
      if (snippet) {
        stepMap.set(`retrieving-${idx}`, {
          id: `retrieving-${idx}`,
          label: mapToolLabel(snippet),
          toolName: snippet.slice(0, 64),
          state: ToolNarrationState.Completed,
        });
        idx += 1;
      }
      match = RetrievingTagPattern.exec(content);
    }
  }

  return Array.from(stepMap.values());
}
