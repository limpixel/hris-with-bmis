import { beforeEach, describe, expect, it, vi } from 'vitest'

import { login } from '../login'
import { logout } from '../logout'

type Captured = { url: string; init?: RequestInit }

function stubFetch(response: Response): Captured[] {
  const calls: Captured[] = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string, init?: RequestInit) => {
      calls.push({ url, init })
      return response
    }),
  )
  return calls
}

function authorization(call: Captured | undefined): string | undefined {
  return (call?.init?.headers as Record<string, string> | undefined)?.Authorization
}

beforeEach(() => {
  window.localStorage.clear()
})

describe('login', () => {
  it('sends the credentials as Basic auth and returns the token', async () => {
    const calls = stubFetch(
      new Response(JSON.stringify({ token: 'session-token' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )

    const result = await login('admin', 'rahasia')

    expect(result).toEqual({ status: 'ok', token: 'session-token' })
    expect(calls[0]?.url).toBe('/api/login')
    expect(calls[0]?.init?.method).toBe('GET')
    expect(authorization(calls[0])).toBe(`Basic ${btoa('admin:rahasia')}`)
  })

  it('reports wrong credentials separately from server failures', async () => {
    stubFetch(new Response('Invalid credentials', { status: 401 }))

    await expect(login('admin', 'salah')).resolves.toEqual({ status: 'invalid-credentials' })
  })

  it('reports an unreachable server', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => {
        throw new TypeError('network down')
      }),
    )

    await expect(login('admin', 'rahasia')).resolves.toEqual({ status: 'unavailable' })
  })
})

describe('logout', () => {
  it('clears the local token even when the server is asked to end the session', async () => {
    window.localStorage.setItem('hris_token', 'session-token')
    const calls = stubFetch(new Response(null, { status: 204 }))

    await logout()

    expect(window.localStorage.getItem('hris_token')).toBeNull()
    expect(calls[0]?.url).toBe('/api/logout')
    expect(calls[0]?.init?.method).toBe('DELETE')
    expect(authorization(calls[0])).toBe('Bearer session-token')
  })
})
