// Ports are shared by playwright.config.ts (which starts the servers) and the
// specs (which pick a stack), so they are defined once here. They avoid the
// dev defaults 5173 and 8080 so the suite can run beside `pnpm dev:*`.
export const e2eStacks = {
  healthy: { webPort: 4173, apiPort: 18080 },
  redisDown: { webPort: 4174, apiPort: 18081 },
  apiDown: { webPort: 4175, apiPort: 18082 },
  postgresDown: { webPort: 4176, apiPort: 18083 },
} as const

export function stackURL(stack: keyof typeof e2eStacks): string {
  return `http://localhost:${e2eStacks[stack].webPort}`
}
