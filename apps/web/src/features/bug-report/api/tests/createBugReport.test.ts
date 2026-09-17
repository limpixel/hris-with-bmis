// @vitest-environment node
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiContractError } from '@/http/client'
import { createBugReport } from '../createBugReport'

const input = { title: 'Tombol simpan', description: 'Tombol simpan tidak merespons' }

function stubFetch(status: number, body: unknown) {
  const fetchMock = vi.fn<typeof fetch>(async () => new Response(JSON.stringify(body), { status }))
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

function validationFailed(details: { field: string; code: string }[]) {
  return {
    error: {
      code: 'VALIDATION_FAILED',
      message: 'Some fields are invalid',
      details,
      request_id: 'req-1',
    },
  }
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('createBugReport', () => {
  it('sends the report from the web platform and returns its id', async () => {
    const fetchMock = stubFetch(201, {
      id: '0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b',
      ...input,
      platform: 'web',
      created_at: '2026-09-17T08:04:05Z',
    })

    await expect(createBugReport(input)).resolves.toEqual({
      status: 'created',
      id: '0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b',
    })
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/bug-reports',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ ...input, platform: 'web' }),
      }),
    )
  })

  it('explains each invalid field in Indonesian', async () => {
    stubFetch(
      400,
      validationFailed([
        { field: 'title', code: 'TOO_SHORT' },
        { field: 'description', code: 'TOO_LONG' },
      ]),
    )

    await expect(createBugReport(input)).resolves.toEqual({
      status: 'invalid',
      fieldErrors: {
        title: 'Judul minimal 5 karakter.',
        description: 'Deskripsi maksimal 5000 karakter.',
      },
    })
  })

  it.each([
    ['REQUIRED', 'Judul wajib diisi.'],
    ['INVALID', 'Judul berisi karakter yang tidak diizinkan.'],
    ['SOMETHING_NEW', 'Judul tidak valid.'],
  ])('explains the %s code', async (code, message) => {
    stubFetch(400, validationFailed([{ field: 'title', code }]))

    await expect(createBugReport(input)).resolves.toEqual({
      status: 'invalid',
      fieldErrors: { title: message },
    })
  })

  it('reports a failure when only the platform is invalid, which the user cannot fix', async () => {
    stubFetch(400, validationFailed([{ field: 'platform', code: 'INVALID' }]))

    await expect(createBugReport(input)).resolves.toEqual({
      status: 'failed',
      message: 'Some fields are invalid',
      requestId: 'req-1',
    })
  })

  it('reports the feature as disabled', async () => {
    stubFetch(404, {
      error: {
        code: 'FEATURE_DISABLED',
        message: 'This feature is not available',
        request_id: 'req-2',
      },
    })

    await expect(createBugReport(input)).resolves.toEqual({ status: 'disabled' })
  })

  it('reports a failure with the request id when the database is down', async () => {
    stubFetch(503, {
      error: {
        code: 'DEPENDENCY_UNAVAILABLE',
        message: 'Service is temporarily unavailable',
        request_id: 'req-3',
      },
    })

    await expect(createBugReport(input)).resolves.toEqual({
      status: 'failed',
      message: 'Service is temporarily unavailable',
      requestId: 'req-3',
    })
  })

  it('throws when a created report breaks the contract', async () => {
    stubFetch(201, { id: 42 })

    await expect(createBugReport(input)).rejects.toBeInstanceOf(ApiContractError)
  })
})
