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

import fs from 'node:fs';
import path from 'node:path';

import conf from '@/conf.json';
import apiPrivate from '@/ee/utils/api-private';
import { handleEnterpriseResponseError } from '@/ee/utils/response-private';
import {
  ExtNamespace,
  MaxAllowedParentOrigins,
  WidgetAuthEventType,
} from '@/ext';
import storybookConfig from '../../../.storybook/main';
import jestConfig from '../../../jest.config';

const webRoot = path.resolve(__dirname, '../../..');

describe('RFX-03 @/ext cross-toolchain seam boundary', () => {
  it('[P0] resolves @/ee, @/ext, and @ aliases side-by-side without shadowing', async () => {
    expect(ExtNamespace).toBe('rfx-1-ext');
    expect(MaxAllowedParentOrigins).toBe(500);
    expect(WidgetAuthEventType.AuthExpired).toBe('RAGFLOW_WIDGET_AUTH_EXPIRED');
    expect(apiPrivate).toEqual({});
    expect(await handleEnterpriseResponseError({ code: 500 })).toBe(false);
    expect(conf.appName).toBe('RAGFlow');
  });

  it('[P0] orders @/ee -> @/ext -> @ across Jest, TypeScript, Tailwind, Storybook, and Vite configs (AI-RETRO-02)', async () => {
    // 1. Jest moduleNameMapper order and targets
    const mapper = jestConfig.moduleNameMapper as Record<string, string>;
    const jestKeys = Object.keys(mapper);
    const eeIdx = jestKeys.indexOf('^@/ee/(.*)$');
    const extExactIdx = jestKeys.indexOf('^@/ext$');
    const extSubIdx = jestKeys.indexOf('^@/ext/(.*)$');
    const rootIdx = jestKeys.indexOf('^@/(.*)$');

    expect(eeIdx).toBeGreaterThanOrEqual(0);
    expect(extExactIdx).toBeGreaterThan(eeIdx);
    expect(extSubIdx).toBeGreaterThan(extExactIdx);
    expect(rootIdx).toBeGreaterThan(extSubIdx);
    expect(mapper['^@/ee/(.*)$']).toBe('<rootDir>/src/ee-stub/$1');
    expect(mapper['^@/ext$']).toBe('<rootDir>/src/ext');
    expect(mapper['^@/ext/(.*)$']).toBe('<rootDir>/src/ext/$1');
    expect(mapper['^@/(.*)$']).toBe('<rootDir>/src/$1');

    // 2. tsconfig.json compilerOptions.paths order and targets
    const tsconfigRaw = fs.readFileSync(
      path.join(webRoot, 'tsconfig.json'),
      'utf8',
    );
    const tsconfig = JSON.parse(tsconfigRaw) as {
      compilerOptions: { paths: Record<string, string[]> };
    };
    const tsKeys = Object.keys(tsconfig.compilerOptions.paths);
    const tsEeIdx = tsKeys.indexOf('@/ee/*');
    const tsExtExactIdx = tsKeys.indexOf('@/ext');
    const tsExtSubIdx = tsKeys.indexOf('@/ext/*');
    const tsRootIdx = tsKeys.indexOf('@/*');

    expect(tsEeIdx).toBeGreaterThanOrEqual(0);
    expect(tsExtExactIdx).toBeGreaterThan(tsEeIdx);
    expect(tsExtSubIdx).toBeGreaterThan(tsExtExactIdx);
    expect(tsRootIdx).toBeGreaterThan(tsExtSubIdx);
    expect(tsconfig.compilerOptions.paths['@/ee/*']).toEqual(['src/ee-stub/*']);
    expect(tsconfig.compilerOptions.paths['@/ext']).toEqual(['src/ext']);
    expect(tsconfig.compilerOptions.paths['@/ext/*']).toEqual(['src/ext/*']);
    expect(tsconfig.compilerOptions.paths['@/*']).toEqual(['src/*']);

    // 3. tailwind.config.js scans both ee-stub and ext
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const tailwindConfig = require('../../../tailwind.config.js') as {
      content: string[];
    };
    expect(tailwindConfig.content).toContain('./src/ee-stub/**/*.{ts,tsx}');
    expect(tailwindConfig.content).toContain('./src/ext/**/*.{ts,tsx}');

    // 4. Storybook webpackFinal runtime execution preserves alias precedence
    expect(typeof storybookConfig.webpackFinal).toBe('function');
    const resolvedWebpack = await storybookConfig.webpackFinal!(
      { resolve: { alias: {} } },
      {} as never,
    );
    const sbAlias = resolvedWebpack.resolve?.alias as Record<string, string>;
    const sbKeys = Object.keys(sbAlias);
    expect(sbKeys.indexOf('@/ee')).toBeGreaterThanOrEqual(0);
    expect(sbKeys.indexOf('@/ext')).toBeGreaterThan(sbKeys.indexOf('@/ee'));
    expect(sbKeys.indexOf('@')).toBeGreaterThan(sbKeys.indexOf('@/ext'));
    expect(sbAlias['@/ee']).toBe(path.resolve(webRoot, 'src/ee-stub'));
    expect(sbAlias['@/ext']).toBe(path.resolve(webRoot, 'src/ext'));
    expect(sbAlias['@']).toBe(path.resolve(webRoot, 'src'));

    // 5. vite.config.ts resolve.alias preserves '@/ee' < '@/ext' < '@' (AI-RETRO-02)
    const viteConfigRaw = fs.readFileSync(
      path.join(webRoot, 'vite.config.ts'),
      'utf8',
    );
    const aliasBlockMatch =
      /resolve:\s*\{[\s\S]*?alias:\s*\{([\s\S]*?)\}/m.exec(viteConfigRaw);
    expect(aliasBlockMatch).not.toBeNull();
    const aliasEntries: Array<{ key: string; target: string }> = [];
    const entryRegex =
      /['"]([^'"]+)['"]\s*:\s*path\.resolve\(\s*__dirname\s*,\s*['"]([^'"]+)['"]\s*\)/g;
    let match: RegExpExecArray | null = entryRegex.exec(aliasBlockMatch![1]);
    while (match !== null) {
      aliasEntries.push({ key: match[1], target: match[2] });
      match = entryRegex.exec(aliasBlockMatch![1]);
    }
    const viteKeys = aliasEntries.map((entry) => entry.key);
    const viteTargets = Object.fromEntries(
      aliasEntries.map((entry) => [entry.key, entry.target]),
    );
    const viteEeIdx = viteKeys.indexOf('@/ee');
    const viteExtIdx = viteKeys.indexOf('@/ext');
    const viteRootIdx = viteKeys.indexOf('@');

    expect(viteEeIdx).toBeGreaterThanOrEqual(0);
    expect(viteExtIdx).toBeGreaterThan(viteEeIdx);
    expect(viteRootIdx).toBeGreaterThan(viteExtIdx);
    expect(viteTargets['@/ee']).toBe('./src/ee-stub');
    expect(viteTargets['@/ext']).toBe('./src/ext');
    expect(viteTargets['@']).toBe('./src');
  });

  it('[P1] confirms retired mobile-bottom-nav.tsx remains absent (REQ-06)', () => {
    const retiredPath = path.join(
      webRoot,
      'src/layouts/components/mobile-bottom-nav.tsx',
    );
    expect(fs.existsSync(retiredPath)).toBe(false);
  });
});
