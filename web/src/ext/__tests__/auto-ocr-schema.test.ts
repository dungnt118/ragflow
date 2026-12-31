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

import { FileType } from '@/constants/file';
import { FormSchema } from '@/pages/agent/form/parser-form/schema';
import { transformParserParams } from '@/pages/agent/utils';

describe('scan PDF OCR fallback setting', () => {
  it('retains auto_ocr_on_empty_scan in PDF schema and transformParserParams', () => {
    const parsed = FormSchema.parse({
      setups: [
        {
          fileFormat: FileType.PDF,
          parse_method: 'DeepDOC',
          auto_ocr_on_empty_scan: true,
        },
      ],
    });
    expect(parsed.setups[0]).toMatchObject({
      auto_ocr_on_empty_scan: true,
    });

    const transformed = transformParserParams({
      setups: parsed.setups,
    });
    expect((transformed as Record<string, any>)[FileType.PDF]).toMatchObject({
      auto_ocr_on_empty_scan: true,
    });
  });
});
