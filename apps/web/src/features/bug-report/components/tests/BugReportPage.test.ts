import { flushPromises, mount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { afterEach, describe, expect, it, vi } from 'vitest'

import BugReportPage from '../BugReportPage.vue'

type Api = {
  flagEnabled: boolean
  createReport?: () => Promise<Response>
}

function stubApi({ flagEnabled, createReport }: Api) {
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>(async (input, init) => {
      const url = String(input)
      if (url.endsWith('/api/v1/feature-flags')) {
        return new Response(JSON.stringify({ flags: { bug_report: flagEnabled } }))
      }
      if (url.endsWith('/api/v1/bug-reports') && init?.method === 'POST' && createReport) {
        return createReport()
      }
      throw new Error(`unexpected request to ${url}`)
    }),
  )
}

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status })
}

async function mountPage() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const wrapper = mount(BugReportPage, {
    global: { plugins: [[VueQueryPlugin, { queryClient }]] },
  })
  await flushPromises()
  return wrapper
}

async function fillAndSubmit(wrapper: Awaited<ReturnType<typeof mountPage>>) {
  await wrapper.get('input').setValue('Tombol simpan')
  await wrapper.get('textarea').setValue('Tombol simpan tidak merespons')
  await wrapper.get('form').trigger('submit')
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('BugReportPage', () => {
  it('says the feature is unavailable while its flag is disabled', async () => {
    stubApi({ flagEnabled: false })

    const wrapper = await mountPage()

    expect(wrapper.text()).toContain('Fitur pelaporan bug tidak tersedia.')
    expect(wrapper.find('form').exists()).toBe(false)
  })

  it('shows the report id and clears the form once the report is stored', async () => {
    stubApi({
      flagEnabled: true,
      createReport: async () =>
        json(201, {
          id: 'report-1',
          title: 'Tombol simpan',
          description: 'Tombol simpan tidak merespons',
          platform: 'web',
          created_at: '2026-09-17T08:04:05Z',
        }),
    })
    const wrapper = await mountPage()

    await fillAndSubmit(wrapper)
    await flushPromises()

    expect(wrapper.get('[role="status"]').text()).toBe(
      'Terima kasih, laporan terkirim. ID laporan: report-1',
    )
    expect(wrapper.get('input').element.value).toBe('')
    expect(wrapper.get('textarea').element.value).toBe('')
  })

  it('shows each error under its field and keeps what was typed', async () => {
    stubApi({
      flagEnabled: true,
      createReport: async () =>
        json(400, {
          error: {
            code: 'VALIDATION_FAILED',
            message: 'Some fields are invalid',
            details: [{ field: 'title', code: 'TOO_SHORT' }],
            request_id: 'req-1',
          },
        }),
    })
    const wrapper = await mountPage()

    await fillAndSubmit(wrapper)
    await flushPromises()

    const title = wrapper.get('input')
    expect(title.attributes('aria-invalid')).toBe('true')
    expect(wrapper.get(`#${title.attributes('aria-describedby')}`).text()).toBe(
      'Judul minimal 5 karakter.',
    )
    expect(wrapper.get('textarea').attributes('aria-invalid')).toBeUndefined()
    expect(title.element.value).toBe('Tombol simpan')
  })

  it('disables the button while the report is being sent', async () => {
    stubApi({ flagEnabled: true, createReport: () => new Promise(() => {}) })
    const wrapper = await mountPage()

    await fillAndSubmit(wrapper)

    const button = wrapper.get('button')
    expect(button.text()).toBe('Mengirim…')
    expect(button.attributes('disabled')).toBeDefined()
  })

  it('says the feature was switched off when the API rejects the report', async () => {
    stubApi({
      flagEnabled: true,
      createReport: async () =>
        json(404, {
          error: {
            code: 'FEATURE_DISABLED',
            message: 'This feature is not available',
            request_id: 'req-2',
          },
        }),
    })
    const wrapper = await mountPage()

    await fillAndSubmit(wrapper)
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toBe('Fitur pelaporan bug sedang dinonaktifkan.')
  })

  it('shows the request id when the report could not be stored', async () => {
    stubApi({
      flagEnabled: true,
      createReport: async () =>
        json(503, {
          error: {
            code: 'DEPENDENCY_UNAVAILABLE',
            message: 'Service is temporarily unavailable',
            request_id: 'req-3',
          },
        }),
    })
    const wrapper = await mountPage()

    await fillAndSubmit(wrapper)
    await flushPromises()

    const alert = wrapper.get('[role="alert"]').text()
    expect(alert).toContain('Laporan gagal dikirim.')
    expect(alert).toContain('ID permintaan: req-3')
    expect(wrapper.get('input').element.value).toBe('Tombol simpan')
  })
})
