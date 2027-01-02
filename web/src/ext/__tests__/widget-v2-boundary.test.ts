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

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';

const repoRoot = path.resolve(__dirname, '../../../..');
const widgetV2Root = path.resolve(__dirname, '../widget-v2');

function collectFiles(dir: string): string[] {
  const results: string[] = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      results.push(...collectFiles(full));
    } else if (/\.(ts|tsx|less)$/.test(entry.name)) {
      results.push(full);
    }
  }
  return results;
}

describe('RFX-2 Ring-0 Widget v2 boundary guard', () => {
  it('[P0] confirms zero modifications to floating-chat-widget.tsx (history and working tree)', () => {
    const historyDiff = execFileSync(
      'git',
      [
        'diff',
        '--numstat',
        '92efb6251..HEAD',
        '--',
        'web/src/components/floating-chat-widget.tsx',
      ],
      { cwd: repoRoot, encoding: 'utf8' },
    ).trim();
    expect(historyDiff).toBe('');

    const workingDiff = execFileSync(
      'git',
      [
        'diff',
        '--numstat',
        '--',
        'web/src/components/floating-chat-widget.tsx',
      ],
      { cwd: repoRoot, encoding: 'utf8' },
    ).trim();
    expect(workingDiff).toBe('');
  });

  it('[P0] keeps web/src/pages/next-chats/widget/index.tsx thin-seam <= 3 lines', () => {
    const numstat = execFileSync(
      'git',
      [
        'diff',
        '--numstat',
        '43ee1ef65',
        '--',
        'web/src/pages/next-chats/widget/index.tsx',
      ],
      { cwd: repoRoot, encoding: 'utf8' },
    ).trim();

    const parts = numstat.split('\t');
    expect(parts.length).toBeGreaterThanOrEqual(3);
    expect(Number(parts[0])).toBeLessThanOrEqual(3);
    expect(Number(parts[1])).toBeLessThanOrEqual(3);

    const content = fs.readFileSync(
      path.join(repoRoot, 'web/src/pages/next-chats/widget/index.tsx'),
      'utf8',
    );
    expect(content).toContain("from '@/ext/widget-v2'");
    expect(content).toContain('<WidgetV2Entry />');
  });

  it('[P0] ensures all Widget v2 source files carry Apache-2.0 header and never persist MCP tokens', () => {
    const files = collectFiles(widgetV2Root);
    expect(files.length).toBeGreaterThanOrEqual(10);

    for (const file of files) {
      const text = fs.readFileSync(file, 'utf8');
      expect(text).toContain('Licensed under the Apache License, Version 2.0');
      expect(text).not.toMatch(/localStorage\.(setItem|getItem)\s*\(/);
      expect(text).not.toMatch(/sessionStorage\.(setItem|getItem)\s*\(/);
    }
  });
});
