export type Readiness =
  | { status: 'ready'; dependencies: string[] }
  | { status: 'not_ready'; failing: string[]; requestId: string | null }
  | { status: 'unreachable'; message: string; requestId: string | null }
