import { expect, test } from '@playwright/test'

import { stackURL } from './stacks'

test.describe('system status page', () => {
  test.describe('when every service is up', () => {
    test.use({ baseURL: stackURL('healthy') })

    test('shows every dependency as healthy', async ({ page }) => {
      await page.goto('/system-status')

      await expect(page.getByRole('heading', { name: 'Status sistem' })).toBeVisible()
      await expect(page.getByText('Semua layanan berjalan')).toBeVisible()
      await expect(page.getByRole('listitem')).toHaveText(['postgres: ok', 'redis: ok'])
    })

    test('re-checks the API when asked', async ({ page }) => {
      await page.goto('/system-status')
      await expect(page.getByText('Semua layanan berjalan')).toBeVisible()

      const readiness = page.waitForResponse('**/api/readyz')
      await page.getByRole('button', { name: 'Periksa ulang' }).click()

      expect((await readiness).status()).toBe(200)
      await expect(page.getByRole('button', { name: 'Periksa ulang' })).toBeEnabled()
    })
  })

  test.describe('when redis is down', () => {
    test.use({ baseURL: stackURL('redisDown') })

    test('names redis as unavailable with a traceable request id', async ({ page }) => {
      await page.goto('/system-status')

      await expect(page.getByRole('status')).toHaveText('Sebagian layanan tidak tersedia')
      await expect(page.getByRole('listitem')).toHaveText(['redis: tidak tersedia'])
      await expect(page.getByText(/^ID permintaan: \S+$/)).toBeVisible()
    })
  })

  test.describe('when postgres is down', () => {
    test.use({ baseURL: stackURL('postgresDown') })

    test('names postgres as unavailable', async ({ page }) => {
      await page.goto('/system-status')

      await expect(page.getByRole('status')).toHaveText('Sebagian layanan tidak tersedia')
      await expect(page.getByRole('listitem')).toHaveText(['postgres: tidak tersedia'])
    })
  })

  test.describe('when the API is down', () => {
    test.use({ baseURL: stackURL('apiDown') })

    test('says the API cannot be reached', async ({ page }) => {
      await page.goto('/system-status')

      await expect(page.getByRole('alert')).toHaveText('API tidak dapat dihubungi')
    })
  })
})
