// @vitest-environment node
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiContractError } from '@/http/client'
import { fetchReadiness } from '../fetchReadiness'

function stubFetch(status: number, body: unknown, headers: Record<string, string> = {}) {
  const payload = typeof body === 'string' ? body : JSON.stringify(body)
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => new Response(payload, { status, headers })),
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('fetchReadiness', () => {
  it('reports ready with the checked dependencies', async () => {
    stubFetch(200, { status: 'ok', checks: { redis: 'ok' } })

    await expect(fetchReadiness()).resolves.toEqual({ status: 'ready', dependencies: ['redis'] })
  })

  it('reports the failing dependencies when the API is not ready', async () => {
    stubFetch(503, {
      error: {
        code: 'DEPENDENCY_UNAVAILABLE',
        message: 'Service is not ready',
        details: [{ field: 'redis', code: 'UNAVAILABLE' }],
        request_id: 'req-1',
      },
    })

    await expect(fetchReadiness()).resolves.toEqual({
      status: 'not_ready',
      failing: ['redis'],
      requestId: 'req-1',
    })
  })

  it('reports unreachable when a proxy answers instead of the API', async () => {
    stubFetch(502, '<html>Bad Gateway</html>')

    await expect(fetchReadiness()).resolves.toMatchObject({ status: 'unreachable' })
  })

  it('reports unreachable when the network request fails', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => {
        throw new TypeError('fetch failed')
      }),
    )

    await expect(fetchReadiness()).resolves.toMatchObject({ status: 'unreachable' })
  })

  it('throws when a successful response breaks the contract', async () => {
    stubFetch(200, { status: 'ok' }, { 'X-Request-ID': 'req-2' })

    await expect(fetchReadiness()).rejects.toBeInstanceOf(ApiContractError)
  })
})
