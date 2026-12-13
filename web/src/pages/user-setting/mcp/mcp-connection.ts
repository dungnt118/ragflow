// Editing an imported server must not replace its authentication scheme or
// custom headers unless the user actually changes the token field.
import {
  IMCPAuthPolicy,
  MCPAuthMode,
  MCPAuthScheme,
} from '@/interfaces/database/mcp';

export const TokenMask = '********';

export type Connection = {
  headers?: Record<string, string>;
  variables?: Record<string, unknown> & { auth_policy?: IMCPAuthPolicy };
};

const RFC7230_HEADER_REGEX = /^[A-Za-z0-9!#$%&'*+\-.^_`|~]{1,64}$/;

const FORBIDDEN_TARGET_HEADERS = new Set([
  'host',
  'content-length',
  'transfer-encoding',
  'connection',
  'keep-alive',
  'upgrade',
  'te',
  'trailer',
  'proxy-connection',
  'content-type',
  'accept',
  'mcp-session-id',
  'origin',
  'referer',
  'cookie',
  'x-forwarded-for',
  'x-real-ip',
]);

export function validateTargetHeader(header: string): string | null {
  const trimmed = header.trim();
  if (!trimmed) {
    return null;
  }
  if (!RFC7230_HEADER_REGEX.test(trimmed)) {
    return 'Target header must be a valid HTTP header token.';
  }
  if (FORBIDDEN_TARGET_HEADERS.has(trimmed.toLowerCase())) {
    return `Header "${trimmed}" is reserved and cannot be used.`;
  }
  return null;
}

// Resolve arbitrary ${name} and bare $name placeholders against the variables
// to classify the header without rewriting unrelated templates.
function isAuthorizationHeader(
  key: string,
  variables: Record<string, unknown>,
) {
  const lookup = (match: string, name: string) =>
    Object.prototype.hasOwnProperty.call(variables, name)
      ? String(variables[name])
      : match;
  // Braced forms first, then bare $name (require a word-leading name so
  // "$$literal" is not treated as a placeholder).
  const resolved = key
    .replace(/\$\{([^}]*)\}/g, lookup)
    .replace(/\$([A-Za-z][\w ]*)/g, lookup);
  return [key, resolved].some((name) =>
    ['authorization', 'authorization_token'].includes(name.toLowerCase()),
  );
}

export function connectionFields(
  value: string | undefined,
  current: Connection,
  authPolicy?: Partial<IMCPAuthPolicy>,
) {
  const mode: MCPAuthMode =
    authPolicy?.mode === 'dynamic' ? 'dynamic' : 'static';
  const targetHeader = authPolicy?.target_header?.trim() || 'Authorization';
  const scheme: MCPAuthScheme =
    authPolicy?.scheme === 'bearer' ? 'bearer' : 'passthrough';

  const headers = { ...current.headers };
  const nextVariables: Record<string, unknown> = { ...current.variables };

  if (mode === 'dynamic') {
    delete nextVariables.authorization_token;
    for (const key of Object.keys(headers)) {
      if (
        key.toLowerCase() === targetHeader.toLowerCase() ||
        isAuthorizationHeader(key, current.variables ?? {})
      ) {
        delete headers[key];
      }
    }
    nextVariables.auth_policy = {
      mode: 'dynamic',
      target_header: targetHeader,
      scheme,
      ...(authPolicy?.auth_scope ? { auth_scope: authPolicy.auth_scope } : {}),
    };
    return {
      variables: nextVariables,
      headers,
    };
  }

  const storedToken = current.variables?.authorization_token;
  const token = value === TokenMask ? storedToken : value;
  const unchanged =
    value === TokenMask || (token || '') === (storedToken || '');
  if (!unchanged) {
    for (const key of Object.keys(headers)) {
      if (
        isAuthorizationHeader(key, current.variables ?? {}) ||
        isAuthorizationHeader(key, {
          ...current.variables,
          authorization_token: token,
        })
      ) {
        delete headers[key];
      }
    }
    if (token) headers.Authorization = 'Bearer ${authorization_token}';
  }
  nextVariables.authorization_token = token;
  if (authPolicy || current.variables?.auth_policy) {
    nextVariables.auth_policy = {
      mode: 'static',
      target_header: 'Authorization',
      scheme: 'passthrough',
    };
  }
  return {
    variables: nextVariables,
    headers,
  };
}
