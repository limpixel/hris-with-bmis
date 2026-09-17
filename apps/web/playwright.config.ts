import { existsSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

import { defineConfig, devices } from '@playwright/test'

import { e2eStacks } from './tests/e2e/stacks'

// Reuse the password docker compose gave Redis, so the suite runs against the
// same container developers start with `pnpm infra:up`.
const rootEnvFile = fileURLToPath(new URL('../../.env', import.meta.url))
if (existsSync(rootEnvFile)) process.loadEnvFile(rootEnvFile)

const redisAddr = process.env.REDIS_ADDR ?? 'localhost:6379'
const redisPassword = process.env.REDIS_PASSWORD
if (!redisPassword) {
  throw new Error('REDIS_PASSWORD is not set: fill in the repo-root .env, then run pnpm infra:up')
}

// Each stack is a `vite preview` of the production build proxying to its own
// API process. Different stacks put the API in different states, so the
// failure paths are exercised for real instead of being mocked.
const apiServer = (port: number, redis: string) => ({
  command: 'go -C ../api run ./cmd/api',
  url: `http://127.0.0.1:${port}/api/healthz`,
  env: {
    APP_ENV: 'development',
    HTTP_ADDR: `127.0.0.1:${port}`,
    REDIS_ADDR: redis,
    REDIS_PASSWORD: redisPassword,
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
    apiServer(e2eStacks.healthy.apiPort, redisAddr),
    webServer(e2eStacks.healthy.webPort, e2eStacks.healthy.apiPort),
    // Nothing listens on this Redis port, so readiness reports redis as down.
    apiServer(e2eStacks.redisDown.apiPort, '127.0.0.1:1'),
    webServer(e2eStacks.redisDown.webPort, e2eStacks.redisDown.apiPort),
    // No API process at all: the proxy itself fails.
    webServer(e2eStacks.apiDown.webPort, e2eStacks.apiDown.apiPort),
  ],
})
