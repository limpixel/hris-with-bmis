import { z } from 'zod'

import { getToken } from '@/features/auth/session'
import { env } from '@/env'
import type { components } from './schema.gen'

const DEFAULT_TIMEOUT_MS = 10_000

const errorEnvelopeSchema = z.object({
  error: z.object({
    code: z.string(),
    message: z.string(),
    details: z.array(z.object({ field: z.string(), code: z.string() })).optional(),
    request_id: z.string(),
  }),
}) satisfies z.ZodType<components['schemas']['ErrorEnvelope']>

/** Error codes produced by this client rather than by the API. */
export const clientErrorCodes = {
  timeout: 'CLIENT_TIMEOUT',
  network: 'CLIENT_NETWORK',
  unexpectedResponse: 'CLIENT_UNEXPECTED_RESPONSE',
} as const

export type ApiError = {
  /** 0 when no HTTP response was received. */
  status: number
  code: string
  message: string
  details: { field: string; code: string }[]
  requestId: string | null
}

export type ApiResult<T> = { ok: true; data: T } | { ok: false; error: ApiError }

/** A 2xx response whose body does not match the contract: a server bug, not a user-facing state. */
export class ApiContractError extends Error {
  constructor(
    readonly path: string,
    readonly requestId: string | null,
    readonly issues: z.core.$ZodIssue[],
  ) {
    super(`response from ${path} does not match the API contract`)
    this.name = 'ApiContractError'
  }
}

type RequestOptions = {
  signal?: AbortSignal
  timeoutMs?: number
  headers?: Record<string, string>
}

export function getJson<T>(
  path: string,
  schema: z.ZodType<T>,
  options: RequestOptions = {},
): Promise<ApiResult<T>> {
  return requestJson('GET', path, undefined, schema, options)
}

/** Sends `body` as JSON. Results and errors are handled exactly as in `getJson`. */
export function postJson<T>(
  path: string,
  body: unknown,
  schema: z.ZodType<T>,
  options: RequestOptions = {},
): Promise<ApiResult<T>> {
  return requestJson('POST', path, body, schema, options)
}

/** Sends a bodyless DELETE. A 204 response is valid when `schema` accepts undefined. */
export function deleteJson<T>(
  path: string,
  schema: z.ZodType<T>,
  options: RequestOptions = {},
): Promise<ApiResult<T>> {
  return requestJson('DELETE', path, undefined, schema, options)
}

async function requestJson<T>(
  method: 'GET' | 'POST' | 'DELETE',
  path: string,
  body: unknown,
  schema: z.ZodType<T>,
  options: RequestOptions,
): Promise<ApiResult<T>> {
  const timeout = AbortSignal.timeout(options.timeoutMs ?? DEFAULT_TIMEOUT_MS)
  const signal = options.signal ? AbortSignal.any([options.signal, timeout]) : timeout
  const headers: Record<string, string> = { Accept: 'application/json', ...options.headers }
  const token = getToken()
  if (token && !headers.Authorization) headers.Authorization = `Bearer ${token}`
  if (method === 'POST') headers['Content-Type'] = 'application/json'

  let response: Response
  try {
    response = await fetch(`${env.VITE_API_ORIGIN}/api${path}`, {
      method,
      headers,
      ...(method === 'POST' ? { body: JSON.stringify(body) } : {}),
      signal,
    })
  } catch (cause: unknown) {
    // A caller-initiated abort is a cancellation, not a failure; rethrow so
    // the query library can discard it.
    if (options.signal?.aborted) throw cause
    return failure({
      status: 0,
      code: timeout.aborted ? clientErrorCodes.timeout : clientErrorCodes.network,
      message: timeout.aborted
        ? 'The server took too long to respond'
        : 'Could not reach the server',
    })
  }

  const requestId = response.headers.get('X-Request-ID')
  const responseBody = await readJson(response)

  if (response.ok) {
    const parsed = schema.safeParse(responseBody)
    if (!parsed.success) throw new ApiContractError(path, requestId, parsed.error.issues)
    return { ok: true, data: parsed.data }
  }

  const parsed = errorEnvelopeSchema.safeParse(responseBody)
  if (!parsed.success) {
    // Proxies and gateways answer with their own bodies when the API is down.
    return failure({
      status: response.status,
      code: clientErrorCodes.unexpectedResponse,
      message: 'The server returned an unexpected response',
      requestId,
    })
  }
  const { error } = parsed.data
  return failure({
    status: response.status,
    code: error.code,
    message: error.message,
    details: error.details ?? [],
    requestId: error.request_id,
  })
}

async function readJson(response: Response): Promise<unknown> {
  try {
    return await response.json()
  } catch (cause: unknown) {
    // A non-JSON body is reported through schema validation, which already
    // knows how to describe a mismatch; anything else is unexpected.
    if (cause instanceof SyntaxError) return undefined
    throw cause
  }
}

function failure(
  error: Pick<ApiError, 'status' | 'code' | 'message'> & Partial<ApiError>,
): ApiResult<never> {
  return { ok: false, error: { details: [], requestId: null, ...error } }
}
