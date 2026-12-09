import { z } from 'zod'

import { deleteJson } from '@/http/client'
import { clearToken, getToken } from '../session'

/** Ends the local session even when the server cannot be reached. */
export async function logout(): Promise<void> {
  const token = getToken()
  clearToken()
  if (!token) return
  await deleteJson('/logout', z.undefined(), {
    headers: { Authorization: `Bearer ${token}` },
  })
}
