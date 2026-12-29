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

/**
 * Maximum number of explicit or single-label wildcard origins allowed in
 * `widget_auth_config.allowed_parent_origins` (1:1 with `internal/ext/gateway/origin.go`).
 */
export const MaxAllowedParentOrigins = 500;

export type OriginValidationResult =
  | { ok: true; value: string }
  | { ok: false; error: string };

export interface ParseAllowedParentOriginsResult {
  origins: string[];
  error?: string;
}

export interface ResolveSafeOriginOptions {
  allowedOrigins?: string[] | null;
  lastVerifiedOrigin?: string | null;
  referrer?: string | null;
}

interface ParsedOriginParts {
  scheme: 'http' | 'https';
  host: string;
  port: string;
  isIpv6: boolean;
}

function hasControlChars(value: string): boolean {
  for (let i = 0; i < value.length; i += 1) {
    const code = value.charCodeAt(i);
    if (code < 0x20 || code === 0x7f) {
      return true;
    }
  }
  return false;
}

function hasDisallowedOriginChars(value: string): boolean {
  for (let i = 0; i < value.length; i += 1) {
    const code = value.charCodeAt(i);
    if (code <= 0x20 || code === 0x7f) {
      return true;
    }
  }
  return false;
}

function isAllDigits(value: string): boolean {
  if (!value) {
    return false;
  }
  for (let i = 0; i < value.length; i += 1) {
    const code = value.charCodeAt(i);
    if (code < 0x30 || code > 0x39) {
      return false;
    }
  }
  return true;
}

function isValidDnsLabel(label: string): boolean {
  if (label.length === 0 || label.length > 63) {
    return false;
  }
  if (label.startsWith('-') || label.endsWith('-')) {
    return false;
  }
  for (let i = 0; i < label.length; i += 1) {
    const code = label.charCodeAt(i);
    const isLower = code >= 0x61 && code <= 0x7a;
    const isDigit = code >= 0x30 && code <= 0x39;
    if (!isLower && !isDigit && code !== 0x2d) {
      return false;
    }
  }
  return true;
}

function isValidIpv4(host: string): boolean {
  const octets = host.split('.');
  if (octets.length !== 4) {
    return false;
  }
  for (const octet of octets) {
    if (!isAllDigits(octet)) {
      return false;
    }
    if (octet.length > 1 && octet.startsWith('0')) {
      return false;
    }
    const n = Number(octet);
    if (!Number.isInteger(n) || n < 0 || n > 255) {
      return false;
    }
  }
  return true;
}

function isValidIpv6(host: string): boolean {
  if (
    !host ||
    !host.includes(':') ||
    host.includes('*') ||
    host.includes('[') ||
    host.includes(']') ||
    hasDisallowedOriginChars(host)
  ) {
    return false;
  }
  try {
    const parsed = new URL(`http://[${host}]`);
    return parsed.hostname.startsWith('[') && parsed.hostname.endsWith(']');
  } catch {
    return false;
  }
}

function validatePort(
  authority: string,
  port: string,
  rawOrigin: string,
): { ok: true; value: string } | { ok: false; error: string } {
  if (authority.endsWith(':')) {
    return { ok: false, error: `Origin "${rawOrigin}" has empty port.` };
  }
  if (!port) {
    return { ok: true, value: '' };
  }
  if (!isAllDigits(port)) {
    return {
      ok: false,
      error: `Origin "${rawOrigin}" has invalid port "${port}".`,
    };
  }
  const parsedPort = Number(port);
  if (!Number.isInteger(parsedPort) || parsedPort < 1 || parsedPort > 65535) {
    return {
      ok: false,
      error: `Origin "${rawOrigin}" has out-of-range port "${port}".`,
    };
  }
  return { ok: true, value: port };
}

function parseAuthority(
  authority: string,
  rawOrigin: string,
):
  | { ok: true; host: string; port: string; isIpv6: boolean }
  | { ok: false; error: string } {
  if (!authority) {
    return { ok: false, error: `Origin "${rawOrigin}" missing host.` };
  }
  if (authority.includes('@')) {
    return {
      ok: false,
      error: `Origin "${rawOrigin}" must not contain credentials.`,
    };
  }
  if (authority.includes('\\')) {
    return { ok: false, error: `Malformed origin "${rawOrigin}".` };
  }

  if (authority.startsWith('[')) {
    const closeIdx = authority.indexOf(']');
    if (closeIdx <= 1) {
      return { ok: false, error: `Malformed origin "${rawOrigin}".` };
    }
    const host = authority.slice(1, closeIdx).toLowerCase();
    const rest = authority.slice(closeIdx + 1);
    let port = '';
    if (rest.length > 0) {
      if (!rest.startsWith(':')) {
        return { ok: false, error: `Malformed origin "${rawOrigin}".` };
      }
      port = rest.slice(1);
    }
    const checkedPort = validatePort(authority, port, rawOrigin);
    if (!checkedPort.ok) {
      return checkedPort;
    }
    return { ok: true, host, port: checkedPort.value, isIpv6: true };
  }

  if (authority.includes('[') || authority.includes(']')) {
    return { ok: false, error: `Malformed origin "${rawOrigin}".` };
  }

  const colonIdx = authority.indexOf(':');
  let host = authority;
  let port = '';
  if (colonIdx >= 0) {
    if (authority.indexOf(':', colonIdx + 1) >= 0) {
      return { ok: false, error: `Malformed origin "${rawOrigin}".` };
    }
    host = authority.slice(0, colonIdx);
    port = authority.slice(colonIdx + 1);
  }
  host = host.toLowerCase();
  if (!host) {
    return { ok: false, error: `Origin "${rawOrigin}" missing host.` };
  }
  const checkedPort = validatePort(authority, port, rawOrigin);
  if (!checkedPort.ok) {
    return checkedPort;
  }
  return { ok: true, host, port: checkedPort.value, isIpv6: false };
}

function validateExactHost(
  host: string,
  isIpv6: boolean,
  rawOrigin: string,
): { ok: true } | { ok: false; error: string } {
  if (isIpv6) {
    if (!isValidIpv6(host)) {
      return {
        ok: false,
        error: `Origin "${rawOrigin}" has invalid IPv6 host.`,
      };
    }
    return { ok: true };
  }
  if (isValidIpv4(host)) {
    return { ok: true };
  }
  if (host.startsWith('.') || host.endsWith('.') || host.includes('..')) {
    return { ok: false, error: `Origin "${rawOrigin}" has malformed host.` };
  }
  const labels = host.split('.');
  for (const label of labels) {
    if (!isValidDnsLabel(label)) {
      return {
        ok: false,
        error: `Origin "${rawOrigin}" has invalid host label "${label}".`,
      };
    }
  }
  return { ok: true };
}

function validatePatternHost(
  host: string,
  isIpv6: boolean,
  rawOrigin: string,
): { ok: true } | { ok: false; error: string } {
  if (!host.includes('*')) {
    return validateExactHost(host, isIpv6, rawOrigin);
  }
  if (isIpv6) {
    return {
      ok: false,
      error: `Invalid wildcard origin "${rawOrigin}": IP wildcards are not allowed.`,
    };
  }
  if (!host.startsWith('*.')) {
    return {
      ok: false,
      error: `Invalid wildcard origin "${rawOrigin}": must use single-label *.domain.tld.`,
    };
  }
  const base = host.slice(2);
  if (!base || base.includes('*')) {
    return {
      ok: false,
      error: `Invalid wildcard origin "${rawOrigin}": multiple or bare wildcards are not allowed.`,
    };
  }
  if (isValidIpv4(base)) {
    return {
      ok: false,
      error: `Invalid wildcard origin "${rawOrigin}": IP wildcards are not allowed.`,
    };
  }
  if (base.startsWith('.') || base.endsWith('.') || base.includes('..')) {
    return {
      ok: false,
      error: `Invalid wildcard origin "${rawOrigin}": malformed base domain.`,
    };
  }
  const labels = base.split('.');
  if (labels.length < 2) {
    return {
      ok: false,
      error: `Invalid wildcard origin "${rawOrigin}": single-label TLD wildcard is not allowed.`,
    };
  }
  for (const label of labels) {
    if (!isValidDnsLabel(label)) {
      return {
        ok: false,
        error: `Invalid wildcard origin "${rawOrigin}": invalid domain label "${label}".`,
      };
    }
  }
  if (isAllDigits(labels[labels.length - 1])) {
    return {
      ok: false,
      error: `Invalid wildcard origin "${rawOrigin}": numeric TLD / IP wildcard is not allowed.`,
    };
  }
  return { ok: true };
}

function formatOriginParts(parts: ParsedOriginParts): string {
  const hostText = parts.isIpv6 ? `[${parts.host}]` : parts.host;
  return parts.port
    ? `${parts.scheme}://${hostText}:${parts.port}`
    : `${parts.scheme}://${hostText}`;
}

function parsePatternParts(
  raw: string,
): { ok: true; parts: ParsedOriginParts } | { ok: false; error: string } {
  if (hasControlChars(raw)) {
    return {
      ok: false,
      error: `Origin "${raw}" contains control characters.`,
    };
  }
  const trimmed = raw.trim();
  if (!trimmed) {
    return { ok: false, error: 'Origin cannot be empty.' };
  }
  if (hasDisallowedOriginChars(trimmed)) {
    return {
      ok: false,
      error: `Origin "${raw}" contains whitespace or control characters.`,
    };
  }
  if (trimmed.includes('?') || trimmed.includes('#')) {
    return {
      ok: false,
      error: `Origin "${raw}" must contain only scheme://host[:port] without path, query, or fragment.`,
    };
  }
  const schemeMatch = /^(https?):\/\/(.*)$/i.exec(trimmed);
  if (!schemeMatch) {
    return {
      ok: false,
      error: `Origin "${raw}" must use http:// or https://.`,
    };
  }
  const scheme = schemeMatch[1].toLowerCase() as 'http' | 'https';
  const rest = schemeMatch[2];
  if (rest.includes('/')) {
    return {
      ok: false,
      error: `Origin "${raw}" must contain only scheme://host[:port] without path, query, or fragment.`,
    };
  }
  const auth = parseAuthority(rest, raw);
  if (!auth.ok) {
    return auth;
  }
  const hostCheck = validatePatternHost(auth.host, auth.isIpv6, raw);
  if (!hostCheck.ok) {
    return hostCheck;
  }
  return {
    ok: true,
    parts: {
      scheme,
      host: auth.host,
      port: auth.port,
      isIpv6: auth.isIpv6,
    },
  };
}

function parseCandidateParts(
  raw: string,
  strictOriginOnly: boolean,
): { ok: true; parts: ParsedOriginParts } | { ok: false; error: string } {
  if (hasControlChars(raw)) {
    return {
      ok: false,
      error: `Origin "${raw}" contains control characters.`,
    };
  }
  const trimmed = raw.trim();
  if (!trimmed) {
    return { ok: false, error: 'Origin cannot be empty.' };
  }
  if (strictOriginOnly) {
    const parsed = parsePatternParts(trimmed);
    if (!parsed.ok) {
      return parsed;
    }
    if (parsed.parts.host.includes('*')) {
      return {
        ok: false,
        error: `Origin "${raw}" must not contain wildcard.`,
      };
    }
    return parsed;
  }

  const schemeMatch = /^(https?):\/\/(.*)$/i.exec(trimmed);
  if (!schemeMatch) {
    return {
      ok: false,
      error: `Origin "${raw}" must use http:// or https://.`,
    };
  }
  const scheme = schemeMatch[1].toLowerCase() as 'http' | 'https';
  const afterScheme = schemeMatch[2];
  let endIdx = afterScheme.length;
  for (const sep of ['/', '?', '#']) {
    const idx = afterScheme.indexOf(sep);
    if (idx >= 0 && idx < endIdx) {
      endIdx = idx;
    }
  }
  const authority = afterScheme.slice(0, endIdx);
  if (hasDisallowedOriginChars(authority)) {
    return {
      ok: false,
      error: `Origin "${raw}" contains whitespace or control characters.`,
    };
  }
  const auth = parseAuthority(authority, raw);
  if (!auth.ok) {
    return auth;
  }
  if (auth.host.includes('*')) {
    return {
      ok: false,
      error: `Origin "${raw}" must not contain wildcard.`,
    };
  }
  const hostCheck = validateExactHost(auth.host, auth.isIpv6, raw);
  if (!hostCheck.ok) {
    return hostCheck;
  }
  return {
    ok: true,
    parts: {
      scheme,
      host: auth.host,
      port: auth.port,
      isIpv6: auth.isIpv6,
    },
  };
}

function matchParts(
  pattern: ParsedOriginParts,
  candidate: ParsedOriginParts,
): boolean {
  if (pattern.scheme !== candidate.scheme || pattern.port !== candidate.port) {
    return false;
  }
  if (pattern.host.startsWith('*.')) {
    if (candidate.isIpv6) {
      return false;
    }
    const suffix = pattern.host.slice(1); // ".domain.tld"
    if (!candidate.host.endsWith(suffix)) {
      return false;
    }
    const subdomain = candidate.host.slice(
      0,
      candidate.host.length - suffix.length,
    );
    return isValidDnsLabel(subdomain);
  }
  return pattern.isIpv6 === candidate.isIpv6 && pattern.host === candidate.host;
}

/**
 * Validates and normalizes an allowed parent origin pattern:
 * - Exact origin: `http(s)://host[:port]`
 * - Single-label DNS wildcard: `http(s)://*.domain.tld[:port]`
 */
export function normalizeOriginPattern(raw: string): OriginValidationResult {
  const parsed = parsePatternParts(raw);
  if (!parsed.ok) {
    return parsed;
  }
  return { ok: true, value: formatOriginParts(parsed.parts) };
}

/**
 * Extracts and normalizes `scheme://host[:port]` from an Origin or Referer URL.
 * Rejects wildcard hosts so literal `https://*.domain.tld` cannot spoof an Origin.
 */
export function extractNormalizedOrigin(raw: string): OriginValidationResult {
  const parsed = parseCandidateParts(raw, false);
  if (!parsed.ok) {
    return parsed;
  }
  return { ok: true, value: formatOriginParts(parsed.parts) };
}

/**
 * Reports whether `pattern` is a valid single-label wildcard origin pattern.
 */
export function isWildcardOriginPattern(pattern: string): boolean {
  const parsed = parsePatternParts(pattern);
  return parsed.ok && parsed.parts.host.startsWith('*.');
}

/**
 * Reports whether `rawCandidate` (Origin or Referer URL) matches `pattern`.
 */
export function matchOriginPattern(
  pattern: string,
  rawCandidate: string,
): boolean {
  const parsedPattern = parsePatternParts(pattern);
  if (!parsedPattern.ok) {
    return false;
  }
  const parsedCandidate = parseCandidateParts(rawCandidate, false);
  if (!parsedCandidate.ok) {
    return false;
  }
  return matchParts(parsedPattern.parts, parsedCandidate.parts);
}

/**
 * Checks whether a runtime `MessageEvent.origin` is allowed by `allowedOrigins`.
 * Empty/unset allowlist or bare `"*"` permits all origins per DEC-03.
 */
export function isAllowedParentOrigin(
  origin: string,
  allowedOrigins?: string[] | null,
): boolean {
  if (!allowedOrigins || allowedOrigins.length === 0) {
    return true;
  }
  if (allowedOrigins.some((item) => item.trim() === '*')) {
    return true;
  }
  const parsedCandidate = parseCandidateParts(origin, true);
  if (!parsedCandidate.ok) {
    return false;
  }
  for (const rawItem of allowedOrigins) {
    const trimmed = rawItem.trim();
    if (!trimmed) {
      continue;
    }
    const candidatePattern = !trimmed.includes('*')
      ? trimmed.replace(/\/+$/, '')
      : trimmed;
    const parsedPattern = parsePatternParts(candidatePattern);
    if (!parsedPattern.ok) {
      continue;
    }
    if (matchParts(parsedPattern.parts, parsedCandidate.parts)) {
      return true;
    }
  }
  return false;
}

/**
 * Parses and validates newline/comma-separated parent origin patterns for UI forms.
 * Enforces the 500-origin cap, single-label wildcards, and no mixing with bare `"*"`.
 */
export function parseAllowedParentOrigins(
  raw: string | undefined,
): ParseAllowedParentOriginsResult {
  const rawEntries = (raw || '')
    .split(/\r?\n|,/)
    .filter((entry) => entry.trim().length > 0 || hasControlChars(entry));

  if (rawEntries.length === 0) {
    return { origins: [] };
  }

  const hasBareWildcard = rawEntries.some((entry) => entry.trim() === '*');
  const explicitEntries = rawEntries.filter((entry) => entry.trim() !== '*');
  if (hasBareWildcard && explicitEntries.length > 0) {
    return {
      origins: [],
      error: "Cannot mix '*' with explicit parent origins.",
    };
  }
  if (hasBareWildcard) {
    return { origins: [] };
  }

  const normalized: string[] = [];
  const seen = new Set<string>();
  for (const item of explicitEntries) {
    const checked = normalizeOriginPattern(item);
    if (!checked.ok) {
      return {
        origins: [],
        error: checked.error,
      };
    }
    if (!seen.has(checked.value)) {
      seen.add(checked.value);
      normalized.push(checked.value);
      if (normalized.length > MaxAllowedParentOrigins) {
        return {
          origins: [],
          error: `At most ${MaxAllowedParentOrigins} explicit or wildcard origins allowed.`,
        };
      }
    }
  }

  return { origins: normalized };
}

/**
 * Resolves concrete, SyntaxError-safe `targetOrigin` values for `RAGFLOW_WIDGET_AUTH_READY`.
 * Never returns a wildcard pattern such as `"https://*.qltn.vn"`.
 */
export function resolveSafeReadyTargets({
  allowedOrigins,
  lastVerifiedOrigin,
  referrer,
}: ResolveSafeOriginOptions): string[] {
  if (lastVerifiedOrigin) {
    const verified = parseCandidateParts(lastVerifiedOrigin, true);
    if (verified.ok) {
      const normalized = formatOriginParts(verified.parts);
      if (isAllowedParentOrigin(normalized, allowedOrigins)) {
        return [normalized];
      }
    }
  }

  if (
    !allowedOrigins ||
    allowedOrigins.length === 0 ||
    allowedOrigins.some((item) => item.trim() === '*')
  ) {
    return ['*'];
  }

  const trimmedReferrer = referrer?.trim() ?? '';
  if (trimmedReferrer) {
    const ref = extractNormalizedOrigin(trimmedReferrer);
    if (ref.ok) {
      return isAllowedParentOrigin(ref.value, allowedOrigins)
        ? [ref.value]
        : [];
    }
  }

  const exactTargets: string[] = [];
  const seen = new Set<string>();
  let hasWildcardPattern = false;
  for (const rawItem of allowedOrigins) {
    const trimmed = rawItem.trim();
    if (!trimmed) {
      continue;
    }
    const candidatePattern = !trimmed.includes('*')
      ? trimmed.replace(/\/+$/, '')
      : trimmed;
    const parsed = parsePatternParts(candidatePattern);
    if (!parsed.ok) {
      continue;
    }
    if (parsed.parts.host.startsWith('*.')) {
      hasWildcardPattern = true;
      continue;
    }
    const exact = formatOriginParts(parsed.parts);
    if (!seen.has(exact)) {
      seen.add(exact);
      exactTargets.push(exact);
    }
  }

  if (hasWildcardPattern) {
    // Referrer unavailable while wildcard allowlist is configured: AUTH_READY
    // carries no secrets, so '*' avoids postMessage SyntaxError while SET_AUTH
    // still enforces strict origin validation on the reply.
    return ['*'];
  }

  return exactTargets;
}

/**
 * Resolves a single concrete, verified `targetOrigin` for sensitive auth control
 * events (`RAGFLOW_WIDGET_AUTH_EXPIRED`, `RAGFLOW_WIDGET_AUTH_CLEARED`, `ACK`).
 * Never returns a wildcard pattern like `"https://*.qltn.vn"` and never falls back
 * to `"*"` when an explicit/wildcard allowlist is active.
 */
export function resolveSafeParentOrigin({
  allowedOrigins,
  lastVerifiedOrigin,
  referrer,
}: ResolveSafeOriginOptions): string | null {
  if (lastVerifiedOrigin) {
    const verified = parseCandidateParts(lastVerifiedOrigin, true);
    if (verified.ok) {
      const normalized = formatOriginParts(verified.parts);
      if (isAllowedParentOrigin(normalized, allowedOrigins)) {
        return normalized;
      }
    }
  }

  const trimmedReferrer = referrer?.trim() ?? '';
  if (trimmedReferrer) {
    const ref = extractNormalizedOrigin(trimmedReferrer);
    if (ref.ok && isAllowedParentOrigin(ref.value, allowedOrigins)) {
      return ref.value;
    }
  }

  if (
    !allowedOrigins ||
    allowedOrigins.length === 0 ||
    allowedOrigins.some((item) => item.trim() === '*')
  ) {
    return '*';
  }

  const exactTargets: string[] = [];
  const seen = new Set<string>();
  let hasWildcardPattern = false;
  for (const rawItem of allowedOrigins) {
    const trimmed = rawItem.trim();
    if (!trimmed) {
      continue;
    }
    const candidatePattern = !trimmed.includes('*')
      ? trimmed.replace(/\/+$/, '')
      : trimmed;
    const parsed = parsePatternParts(candidatePattern);
    if (!parsed.ok) {
      continue;
    }
    if (parsed.parts.host.startsWith('*.')) {
      hasWildcardPattern = true;
      continue;
    }
    const exact = formatOriginParts(parsed.parts);
    if (!seen.has(exact)) {
      seen.add(exact);
      exactTargets.push(exact);
    }
  }

  if (!hasWildcardPattern && exactTargets.length === 1) {
    return exactTargets[0];
  }

  return null;
}
