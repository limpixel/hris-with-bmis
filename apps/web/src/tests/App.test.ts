import { flushPromises, mount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'

import App from '../App.vue'

function stubFeatureFlags(response: Response) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string) =>
      url.endsWith('/api/v1/feature-flags') ? response : new Response('{}', { status: 404 }),
    ),
  )
}

async function mountApp() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { template: '<p>home</p>' }, meta: { public: true } },
      { path: '/bug-report', component: { template: '<p>bug report</p>' }, meta: { public: true } },
    ],
  })
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const wrapper = mount(App, { global: { plugins: [router, [VueQueryPlugin, { queryClient }]] } })
  await router.isReady()
  await flushPromises()
  return wrapper
}

function linkNames(wrapper: Awaited<ReturnType<typeof mountApp>>) {
  return wrapper
    .get('nav')
    .findAll('a')
    .map((link) => link.text())
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('App navigation', () => {
  it('links to the bug report form while its flag is enabled', async () => {
    stubFeatureFlags(new Response(JSON.stringify({ flags: { bug_report: true } })))

    const wrapper = await mountApp()

    expect(linkNames(wrapper)).toEqual(['Status sistem', 'Laporkan bug'])
  })

  it('hides the bug report link while its flag is disabled', async () => {
    stubFeatureFlags(new Response(JSON.stringify({ flags: { bug_report: false } })))

    const wrapper = await mountApp()

    expect(linkNames(wrapper)).toEqual(['Status sistem'])
  })

  it('hides the bug report link when the flags cannot be read', async () => {
    stubFeatureFlags(new Response('<html>Bad Gateway</html>', { status: 502 }))

    const wrapper = await mountApp()

    expect(linkNames(wrapper)).toEqual(['Status sistem'])
  })
})
