// @vitest-environment node
import { afterEach, describe, expect, it, vi } from 'vitest'
import { z } from 'zod'

import { postJson } from '../client'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('postJson', () => {
  it('sends the body as JSON and returns the validated response', async () => {
    const fetchMock = vi.fn<typeof fetch>(
      async () => new Response(JSON.stringify({ id: 'r-1' }), { status: 201 }),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await postJson('/v1/things', { name: 'a' }, z.object({ id: z.string() }))

    expect(result).toEqual({ ok: true, data: { id: 'r-1' } })
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/things',
      expect.objectContaining({
        method: 'POST',
        body: '{"name":"a"}',
        headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      }),
    )
  })

  it('returns the error envelope with its details', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(
        async () =>
          new Response(
            JSON.stringify({
              error: {
                code: 'VALIDATION_FAILED',
                message: 'Some fields are invalid',
                details: [{ field: 'name', code: 'REQUIRED' }],
                request_id: 'req-1',
              },
            }),
            { status: 400 },
          ),
      ),
    )

    const result = await postJson('/v1/things', {}, z.object({ id: z.string() }))

    expect(result).toEqual({
      ok: false,
      error: {
        status: 400,
        code: 'VALIDATION_FAILED',
        message: 'Some fields are invalid',
        details: [{ field: 'name', code: 'REQUIRED' }],
        requestId: 'req-1',
      },
    })
  })
})
