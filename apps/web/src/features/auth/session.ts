const TOKEN_KEY = 'hris_token'

// Unit tests of the HTTP client run in a Node environment without a window.
function storage(): Storage | null {
  return typeof window === 'undefined' ? null : window.localStorage
}

export function getToken(): string | null {
  return storage()?.getItem(TOKEN_KEY) ?? null
}

export function saveToken(token: string): void {
  storage()?.setItem(TOKEN_KEY, token)
}

export function clearToken(): void {
  storage()?.removeItem(TOKEN_KEY)
}
