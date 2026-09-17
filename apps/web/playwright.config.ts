import { existsSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

import { defineConfig, devices } from '@playwright/test'

import { e2eStacks } from './tests/e2e/stacks'

// Reuse the passwords docker compose gave Redis and PostgreSQL, so the suite
// runs against the same containers developers start with `pnpm infra:up`.
const rootEnvFile = fileURLToPath(new URL('../../.env', import.meta.url))
if (existsSync(rootEnvFile)) process.loadEnvFile(rootEnvFile)

function requireEnv(name: string): string {
  const value = process.env[name]
  if (!value)
    throw new Error(`${name} is not set: fill in the repo-root .env, then run pnpm infra:up`)
  return value
}

const redisAddr = process.env.REDIS_ADDR ?? 'localhost:6379'
const redisPassword = requireEnv('REDIS_PASSWORD')
const postgresAddr = `localhost:${process.env.POSTGRES_PORT ?? '5432'}`
const postgresPassword = requireEnv('POSTGRES_PASSWORD')

const postgresURL = (addr: string) => {
  const url = new URL(`postgres://${addr}`)
  url.username = process.env.POSTGRES_USER ?? 'hris'
  url.password = postgresPassword
  url.pathname = `/${process.env.POSTGRES_DB ?? 'hris'}`
  url.search = 'sslmode=disable&connect_timeout=1'
  return url.toString()
}

// Nothing listens on port 1, so readiness reports that dependency as down.
const closedAddr = '127.0.0.1:1'

// Each stack is a `vite preview` of the production build proxying to its own
// API process. Different stacks put the API in different states, so the
// failure paths are exercised for real instead of being mocked.
const apiServer = (port: number, deps: { redis: string; postgres: string }) => ({
  command: 'go -C ../api run ./cmd/api',
  url: `http://127.0.0.1:${port}/api/healthz`,
  env: {
    APP_ENV: 'development',
    HTTP_ADDR: `127.0.0.1:${port}`,
    REDIS_ADDR: deps.redis,
    REDIS_PASSWORD: redisPassword,
    DATABASE_URL: postgresURL(deps.postgres),
    LOG_LEVEL: 'warn',
  },
  reuseExistingServer: false,
  timeout: 120_000,
})

const webServer = (port: number, apiPort: number) => ({
  command: `pnpm exec vite preview --port ${port} --strictPort`,
  url: `http://localhost:${port}`,
  env: { API_PROXY_TARGET: `http://127.0.0.1:${apiPort}` },
  reuseExistingServer: false,
})

export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  reporter: process.env.CI ? 'dot' : 'list',
  use: {
    trace: 'on-first-retry',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: [
    apiServer(e2eStacks.healthy.apiPort, { redis: redisAddr, postgres: postgresAddr }),
    webServer(e2eStacks.healthy.webPort, e2eStacks.healthy.apiPort),
    apiServer(e2eStacks.redisDown.apiPort, { redis: closedAddr, postgres: postgresAddr }),
    webServer(e2eStacks.redisDown.webPort, e2eStacks.redisDown.apiPort),
    apiServer(e2eStacks.postgresDown.apiPort, { redis: redisAddr, postgres: closedAddr }),
    webServer(e2eStacks.postgresDown.webPort, e2eStacks.postgresDown.apiPort),
    // No API process at all: the proxy itself fails.
    webServer(e2eStacks.apiDown.webPort, e2eStacks.apiDown.apiPort),
  ],
})
