import { z } from 'zod'

import { getJson } from '@/http/client'

const loginResponseSchema = z.object({ token: z.string().min(1) })

export type LoginResult =
  | { status: 'ok'; token: string }
  | { status: 'invalid-credentials' }
  | { status: 'unavailable' }
  | { status: 'failed'; requestId: string | null }

// The API decodes the Basic header as bytes, so encode the credentials as UTF-8.
function basicAuth(username: string, password: string): string {
  const bytes = new TextEncoder().encode(`${username}:${password}`)
  let binary = ''
  for (const byte of bytes) binary += String.fromCharCode(byte)
  return `Basic ${btoa(binary)}`
}

export async function login(username: string, password: string): Promise<LoginResult> {
  const result = await getJson('/login', loginResponseSchema, {
    headers: { Authorization: basicAuth(username, password) },
  })

  if (result.ok) return { status: 'ok', token: result.data.token }
  if (result.error.status === 401) return { status: 'invalid-credentials' }
  if (result.error.status === 0) return { status: 'unavailable' }
  return { status: 'failed', requestId: result.error.requestId }
}
