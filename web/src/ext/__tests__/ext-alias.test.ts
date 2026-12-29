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

import apiPrivate from '@/ee/utils/api-private';
import { ExtNamespace } from '@/ext';
import { ExtNamespace as ExtNamespaceFromIndex } from '@/ext/index';

describe('RFX-03 @/ext alias resolution', () => {
  it('resolves barrel and subpath imports through @/ext', () => {
    expect(ExtNamespace).toBe('rfx-1-ext');
    expect(ExtNamespaceFromIndex).toBe(ExtNamespace);
  });

  it('preserves @/ee resolution to src/ee-stub', () => {
    expect(apiPrivate).toEqual({});
  });
});
