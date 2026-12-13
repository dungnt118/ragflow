import {
  connectionFields,
  TokenMask,
  validateTargetHeader,
} from '../mcp-connection';

describe('mcp-connection auth_policy helpers', () => {
  it('validates target headers and blocks reserved headers', () => {
    expect(validateTargetHeader('')).toBeNull();
    expect(validateTargetHeader('X-ERP-Token')).toBeNull();
    expect(validateTargetHeader('Authorization')).toBeNull();
    expect(validateTargetHeader('Host')).toContain('reserved');
    expect(validateTargetHeader('Mcp-Session-Id')).toContain('reserved');
    expect(validateTargetHeader('Bad Header')).toContain('valid HTTP header');
  });

  it('purges static authorization_token and matching header when switching to dynamic mode', () => {
    const result = connectionFields(
      TokenMask,
      {
        headers: {
          Authorization: 'Bearer stale-admin',
          'X-Workspace': 'prod',
        },
        variables: {
          authorization_token: 'stale-admin',
          tools: { ping: { name: 'ping' } },
        },
      },
      {
        mode: 'dynamic',
        target_header: 'Authorization',
        scheme: 'bearer',
      },
    );

    expect(result.variables.authorization_token).toBeUndefined();
    expect(result.headers.Authorization).toBeUndefined();
    expect(result.headers['X-Workspace']).toBe('prod');
    expect(result.variables.auth_policy).toEqual({
      mode: 'dynamic',
      target_header: 'Authorization',
      scheme: 'bearer',
    });
    expect(result.variables.tools).toEqual({ ping: { name: 'ping' } });
  });

  it('preserves static TokenMask behavior when staying in static mode', () => {
    const result = connectionFields(TokenMask, {
      headers: { Authorization: 'Bearer ${authorization_token}' },
      variables: { authorization_token: 'keep-secret' },
    });

    expect(result.variables.authorization_token).toBe('keep-secret');
    expect(result.headers.Authorization).toBe('Bearer ${authorization_token}');
  });
});
