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

import {
  extractNormalizedOrigin,
  isAllowedParentOrigin,
  isWildcardOriginPattern,
  matchOriginPattern,
  MaxAllowedParentOrigins,
  normalizeOriginPattern,
  parseAllowedParentOrigins,
  resolveSafeParentOrigin,
  resolveSafeReadyTargets,
} from '@/ext/origin-matcher';

describe('origin-matcher (1:1 parity with internal/ext/gateway/origin.go)', () => {
  it('[GW-02] normalizes valid exact and single-label wildcard patterns', () => {
    const validCases: Array<[string, string]> = [
      ['https://*.qltn.vn', 'https://*.qltn.vn'],
      ['  HTTPS://*.QLTN.VN  ', 'https://*.qltn.vn'],
      ['https://*.qltn.vn:8443', 'https://*.qltn.vn:8443'],
      ['http://*.app.local:3000', 'http://*.app.local:3000'],
      ['https://Portal.Demego.VN:8443', 'https://portal.demego.vn:8443'],
      ['http://localhost:3060', 'http://localhost:3060'],
      ['http://127.0.0.1:8080', 'http://127.0.0.1:8080'],
      ['http://[::1]:3000', 'http://[::1]:3000'],
      ['https://qltn.vn', 'https://qltn.vn'],
    ];

    for (const [raw, want] of validCases) {
      expect(normalizeOriginPattern(raw)).toEqual({ ok: true, value: want });
    }
    expect(isWildcardOriginPattern('https://*.qltn.vn')).toBe(true);
    expect(isWildcardOriginPattern('https://qltn.vn')).toBe(false);
  });

  it('[GW-02] rejects invalid wildcards, IPs, paths, queries, userinfo, and control chars', () => {
    const invalidCases = [
      '',
      '   ',
      '*',
      'https://*',
      'https://*.',
      'https://*.com',
      'https://*.vn',
      'https://*.localhost',
      'https://*.*.qltn.vn',
      'https://foo*.qltn.vn',
      'https://*foo.qltn.vn',
      'https://a.*.qltn.vn',
      'https://*.168.1.1',
      'https://*.1.1.1',
      'https://*.0.0.1',
      'https://*.[::1]',
      'https://*.qltn.vn/',
      'https://*.qltn.vn/path',
      'https://*.qltn.vn?foo=1',
      'https://*.qltn.vn?',
      'https://*.qltn.vn#frag',
      'https://user:pass@*.qltn.vn',
      'https://user@portal.qltn.vn',
      'ftp://*.qltn.vn',
      'javascript:alert(1)',
      'https://*.qltn.vn:',
      'https://*.qltn.vn:0',
      'https://*.qltn.vn:65536',
      'https://*.qltn.vn:abc',
      'https://*.qltn..vn',
      'https://*.-qltn.vn',
      'https://*.qltn-.vn',
      'https://toa nha.qltn.vn',
      'https://portal.qltn.vn\r\n',
    ];

    for (const raw of invalidCases) {
      const result = normalizeOriginPattern(raw);
      expect(result.ok).toBe(false);
    }
  });

  it('[GW-02] enforces MaxAllowedParentOrigins = 500, rejects 501, and forbids mixing *', () => {
    expect(MaxAllowedParentOrigins).toBe(500);

    const exactly500 = [
      'https://*.qltn.vn',
      ...Array.from({ length: 499 }, (_, i) => `https://b-${i + 1}.qltn.vn`),
    ].join('\n');
    const parsed500 = parseAllowedParentOrigins(exactly500);
    expect(parsed500.error).toBeUndefined();
    expect(parsed500.origins).toHaveLength(500);
    expect(parsed500.origins[0]).toBe('https://*.qltn.vn');

    // Duplicates are deduplicated before enforcing the 500 cap.
    const withDuplicate = `${exactly500}\nhttps://*.qltn.vn`;
    expect(parseAllowedParentOrigins(withDuplicate).origins).toHaveLength(500);

    const over500 = `${exactly500}\nhttps://b-500.qltn.vn`;
    const parsed501 = parseAllowedParentOrigins(over500);
    expect(parsed501.origins).toEqual([]);
    expect(parsed501.error).toContain('500');

    expect(
      parseAllowedParentOrigins('*\nhttps://*.qltn.vn').error,
    ).toBeDefined();
    expect(parseAllowedParentOrigins('*')).toEqual({ origins: [] });
    expect(parseAllowedParentOrigins('https://*.com').error).toBeDefined();
  });

  it('[GW-03] matches single-label subdomains case-insensitively and rejects negative matrix', () => {
    const longLabel = 'a'.repeat(64);
    const cases: Array<[string, string, boolean]> = [
      ['https://*.qltn.vn', 'https://toa-nha-25.qltn.vn', true],
      ['https://*.qltn.vn', 'HTTPS://TOA-NHA-25.QLTN.VN', true],
      ['https://*.qltn.vn', 'https://a.qltn.vn', true],
      ['https://*.qltn.vn', 'https://123.qltn.vn', true],
      [
        'https://*.qltn.vn',
        'https://toa-nha-25.qltn.vn/embed/chat?tenant=1',
        true,
      ],
      ['https://*.qltn.vn:8443', 'https://toa-nha-25.qltn.vn:8443', true],
      ['https://qltn.vn', 'https://qltn.vn', true],
      // Negative matrix
      ['https://*.qltn.vn', 'http://toa-nha-25.qltn.vn', false],
      ['https://*.qltn.vn', 'https://qltn.vn', false],
      ['https://*.qltn.vn', 'https://a.b.qltn.vn', false],
      ['https://*.qltn.vn', 'https://evil-qltn.vn', false],
      ['https://*.qltn.vn', 'https://qltn.vn.evil.com', false],
      ['https://*.qltn.vn', 'https://toa-nha-25.qltn.vn:8443', false],
      ['https://*.qltn.vn:8443', 'https://toa-nha-25.qltn.vn', false],
      ['https://*.qltn.vn', 'https://*.qltn.vn', false],
      ['https://*.qltn.vn', 'https://-bad.qltn.vn', false],
      ['https://*.qltn.vn', 'https://bad-.qltn.vn', false],
      ['https://*.qltn.vn', 'https://bad_sub.qltn.vn', false],
      ['https://*.qltn.vn', `https://${longLabel}.qltn.vn`, false],
      ['https://*.qltn.vn', 'https://.qltn.vn', false],
      ['https://*.com', 'https://foo.com', false],
      ['https://*', 'https://qltn.vn', false],
      ['https://*.qltn.vn', 'https://user@toa-nha-25.qltn.vn', false],
    ];

    for (const [pattern, candidate, want] of cases) {
      expect(matchOriginPattern(pattern, candidate)).toBe(want);
    }

    // Strict runtime origin checks reject paths and literal wildcards.
    expect(
      isAllowedParentOrigin('https://toa-nha-25.qltn.vn', [
        'https://*.qltn.vn',
      ]),
    ).toBe(true);
    expect(
      isAllowedParentOrigin('https://toa-nha-25.qltn.vn/path', [
        'https://*.qltn.vn',
      ]),
    ).toBe(false);
    expect(
      isAllowedParentOrigin('https://*.qltn.vn', ['https://*.qltn.vn']),
    ).toBe(false);
    expect(extractNormalizedOrigin('https://*.qltn.vn').ok).toBe(false);
  });

  it('[GW-03] never emits wildcard patterns in safe postMessage targets', () => {
    // 1. Pinned lastVerifiedOrigin wins.
    expect(
      resolveSafeReadyTargets({
        allowedOrigins: ['https://*.qltn.vn'],
        lastVerifiedOrigin: 'https://toa-nha-25.qltn.vn',
        referrer: 'https://other.qltn.vn/page',
      }),
    ).toEqual(['https://toa-nha-25.qltn.vn']);

    // 2. Matching document.referrer pins concrete subdomain origin.
    expect(
      resolveSafeReadyTargets({
        allowedOrigins: ['https://*.qltn.vn'],
        referrer: 'https://toa-nha-25.qltn.vn/cms/dashboard?tab=1',
      }),
    ).toEqual(['https://toa-nha-25.qltn.vn']);

    // 3. Disallowed document.referrer blocks AUTH_READY completely.
    expect(
      resolveSafeReadyTargets({
        allowedOrigins: ['https://*.qltn.vn'],
        referrer: 'https://evil-qltn.vn/phish',
      }),
    ).toEqual([]);

    // 4. Empty referrer with wildcard allowlist uses '*' for non-secret AUTH_READY
    //    and NEVER passes 'https://*.qltn.vn' to postMessage.
    const emptyRefTargets = resolveSafeReadyTargets({
      allowedOrigins: ['https://*.qltn.vn'],
      referrer: '',
    });
    expect(emptyRefTargets).toEqual(['*']);
    expect(emptyRefTargets).not.toContain('https://*.qltn.vn');

    // 5. Sensitive control events never fall back to '*' or wildcard patterns
    //    when allowlist is restricted and no verified origin/referrer exists.
    expect(
      resolveSafeParentOrigin({
        allowedOrigins: ['https://*.qltn.vn'],
        lastVerifiedOrigin: null,
        referrer: '',
      }),
    ).toBeNull();
    expect(
      resolveSafeParentOrigin({
        allowedOrigins: ['https://*.qltn.vn'],
        lastVerifiedOrigin: 'https://toa-nha-25.qltn.vn',
        referrer: '',
      }),
    ).toBe('https://toa-nha-25.qltn.vn');
  });
});
