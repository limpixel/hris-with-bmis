import { flushPromises, mount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { afterEach, describe, expect, it, vi } from 'vitest'

import SystemStatusPage from '../SystemStatusPage.vue'

function mountPage() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return mount(SystemStatusPage, {
    global: { plugins: [[VueQueryPlugin, { queryClient }]] },
  })
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('SystemStatusPage', () => {
  it('names the dependency that is down', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(
        async () =>
          new Response(
            JSON.stringify({
              error: {
                code: 'DEPENDENCY_UNAVAILABLE',
                message: 'Service is not ready',
                details: [{ field: 'redis', code: 'UNAVAILABLE' }],
                request_id: 'req-1',
              },
            }),
            { status: 503 },
          ),
      ),
    )

    const wrapper = mountPage()
    await flushPromises()

    expect(wrapper.get('[role="status"]').text()).toBe('Sebagian layanan tidak tersedia')
    expect(wrapper.text()).toContain('redis: tidak tersedia')
  })
})
