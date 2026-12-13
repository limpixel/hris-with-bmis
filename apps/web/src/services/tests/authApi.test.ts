import { afterEach, describe, expect, it, vi } from 'vitest';

import { login } from '../authApi';
import { clearToken, getToken } from '../session';

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
});

describe('login', () => {
  it('stores the token returned by the API', async () => {
    const fetchMock = vi.fn<typeof fetch>(
      async () => new Response(JSON.stringify({ token: 'tok-1' }), { status: 200 }),
    );
    vi.stubGlobal('fetch', fetchMock);

    const result = await login('admin', 'rahasia');

    expect(result).toEqual({ ok: true });
    expect(getToken()).toBe('tok-1');
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/login',
      expect.objectContaining({
        method: 'GET',
        headers: expect.objectContaining({ Authorization: expect.stringMatching(/^Basic /) }),
      }),
    );
  });

  it('reports wrong credentials without storing a token', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response('Invalid credentials', { status: 401 })));

    const result = await login('admin', 'salah');

    expect(result.ok).toBe(false);
    expect(getToken()).toBeNull();
  });
});
