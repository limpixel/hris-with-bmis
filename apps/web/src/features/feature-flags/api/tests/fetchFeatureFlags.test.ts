// @vitest-environment node
import { afterEach, describe, expect, it, vi } from 'vitest'

import { fetchFeatureFlags } from '../fetchFeatureFlags'

function stubFetch(status: number, body: unknown) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => new Response(JSON.stringify(body), { status })),
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('fetchFeatureFlags', () => {
  it('returns the flags reported by the API', async () => {
    stubFetch(200, { flags: { bug_report: true } })

    await expect(fetchFeatureFlags()).resolves.toEqual({ bug_report: true })
  })

  it('ignores flags this client does not know', async () => {
    stubFetch(200, { flags: { bug_report: false, payroll: true } })

    await expect(fetchFeatureFlags()).resolves.toEqual({ bug_report: false })
  })

  it('turns every flag off when the API cannot read them', async () => {
    stubFetch(503, {
      error: {
        code: 'DEPENDENCY_UNAVAILABLE',
        message: 'Service is temporarily unavailable',
        request_id: 'req-1',
      },
    })

    await expect(fetchFeatureFlags()).resolves.toEqual({ bug_report: false })
  })

  it('turns every flag off when the API cannot be reached', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => {
        throw new TypeError('fetch failed')
      }),
    )

    await expect(fetchFeatureFlags()).resolves.toEqual({ bug_report: false })
  })
})
