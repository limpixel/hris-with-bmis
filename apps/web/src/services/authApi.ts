import { z } from 'zod';

import { deleteJson, getJson } from '../http/client';
import { clearToken, getToken, saveToken } from './session';

const loginResponseSchema = z.object({ token: z.string().min(1) });

export type LoginOutcome = { ok: true } | { ok: false; message: string };

// The API decodes the Basic header as bytes, so encode the credentials as UTF-8.
function basicAuth(username: string, password: string): string {
  const bytes = new TextEncoder().encode(`${username}:${password}`);
  let binary = '';
  for (const byte of bytes) binary += String.fromCharCode(byte);
  return `Basic ${btoa(binary)}`;
}

export async function login(username: string, password: string): Promise<LoginOutcome> {
  const result = await getJson('/login', loginResponseSchema, {
    headers: { Authorization: basicAuth(username, password) },
  });

  if (result.ok) {
    saveToken(result.data.token);
    return { ok: true };
  }
  if (result.error.status === 401) {
    return { ok: false, message: 'Username atau kata sandi salah.' };
  }
  if (result.error.status === 0) {
    return { ok: false, message: 'Tidak dapat menghubungi server. Pastikan API berjalan.' };
  }
  return { ok: false, message: result.error.message };
}

/** Ends the local session even when the server cannot be reached. */
export async function logout(): Promise<void> {
  const token = getToken();
  clearToken();
  if (!token) return;
  await deleteJson('/logout', z.undefined(), { headers: { Authorization: `Bearer ${token}` } });
}
