import { flushPromises, mount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'

import LoginPage from '../LoginPage.vue'

async function mountLogin() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { template: '<p>dashboard</p>' } },
      { path: '/login', component: LoginPage },
    ],
  })
  await router.push('/login')
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const wrapper = mount(LoginPage, {
    global: { plugins: [router, [VueQueryPlugin, { queryClient }]] },
  })
  return { router, wrapper }
}

function stubLogin(response: Response) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => response),
  )
}

async function submit(wrapper: Awaited<ReturnType<typeof mountLogin>>['wrapper']) {
  await wrapper.get('#login-username').setValue('admin')
  await wrapper.get('#login-password').setValue('rahasia')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
}

afterEach(() => {
  window.localStorage.clear()
  vi.unstubAllGlobals()
})

describe('LoginPage', () => {
  it('stores the token and goes to the dashboard after a successful login', async () => {
    stubLogin(
      new Response(JSON.stringify({ token: 'session-token' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )
    const { router, wrapper } = await mountLogin()

    await submit(wrapper)

    expect(window.localStorage.getItem('hris_token')).toBe('session-token')
    expect(router.currentRoute.value.fullPath).toBe('/')
  })

  it('shows the credentials error and keeps the token empty when rejected', async () => {
    stubLogin(new Response('Invalid credentials', { status: 401 }))
    const { router, wrapper } = await mountLogin()

    await submit(wrapper)

    expect(wrapper.get('[role="alert"]').text()).toContain('Nama pengguna atau kata sandi salah.')
    expect(window.localStorage.getItem('hris_token')).toBeNull()
    expect(router.currentRoute.value.fullPath).toBe('/login')
  })

  it('does not call the API when the form is empty', async () => {
    const fetchMock = vi.fn<typeof fetch>()
    vi.stubGlobal('fetch', fetchMock)
    const { wrapper } = await mountLogin()

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(fetchMock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Nama pengguna wajib diisi.')
    expect(wrapper.text()).toContain('Kata sandi wajib diisi.')
  })
})
