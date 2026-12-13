import { z } from 'zod'

import { env } from '@/env'
import { getToken } from '@/services/session'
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

type Method = 'GET' | 'POST' | 'PUT' | 'DELETE'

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

/** Sends a body as JSON with PUT; used by partial-update endpoints. */
export function putJson<T>(
  path: string,
  body: unknown,
  schema: z.ZodType<T>,
  options: RequestOptions = {},
): Promise<ApiResult<T>> {
  return requestJson('PUT', path, body, schema, options)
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
  method: Method,
  path: string,
  body: unknown,
  schema: z.ZodType<T>,
  options: RequestOptions,
): Promise<ApiResult<T>> {
  const timeout = AbortSignal.timeout(options.timeoutMs ?? DEFAULT_TIMEOUT_MS)
  const signal = options.signal ? AbortSignal.any([options.signal, timeout]) : timeout

  const headers: Record<string, string> = { Accept: 'application/json' }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`
  Object.assign(headers, options.headers)

  let response: Response
  try {
    response = await fetch(`${env.VITE_API_ORIGIN}/api${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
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
  const { body: responseBody, text } = await readBody(response)

  if (response.ok) {
    const parsed = schema.safeParse(responseBody)
    if (!parsed.success) throw new ApiContractError(path, requestId, parsed.error.issues)
    return { ok: true, data: parsed.data }
  }

  const parsed = errorEnvelopeSchema.safeParse(responseBody)
  if (!parsed.success) {
    // Some endpoints answer errors as plain text; proxies use their own bodies.
    return failure({
      status: response.status,
      code: clientErrorCodes.unexpectedResponse,
      message: text.slice(0, 200) || 'The server returned an unexpected response',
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

async function readBody(response: Response): Promise<{ body: unknown; text: string }> {
  const text = await response.text()
  if (!text) return { body: undefined, text: '' }
  try {
    return { body: JSON.parse(text) as unknown, text }
  } catch (cause: unknown) {
    // A non-JSON body is a plain-text error for failed requests and a contract
    // mismatch for successful ones, where schema validation reports it.
    if (cause instanceof SyntaxError) return { body: undefined, text }
    throw cause
  }
}

function failure(
  error: Pick<ApiError, 'status' | 'code' | 'message'> & Partial<ApiError>,
): ApiResult<never> {
  return { ok: false, error: { details: [], requestId: null, ...error } }
}
