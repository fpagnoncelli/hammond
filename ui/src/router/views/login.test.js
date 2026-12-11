import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { Button, Field, Input, createOruga } from '@oruga-ui/oruga-next'
import axios from 'axios'
import i18n, { applyUserLanguage } from '@src/i18n'
import Login from './login.vue'

vi.mock('axios', () => {
  const instance = {
    defaults: { headers: { common: {} } },
    get: vi.fn(),
    post: vi.fn(),
  }
  return { default: instance }
})

async function mountLogin(query = {}) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/login', name: 'login', component: Login },
      { path: '/', name: 'home', component: { render: () => null } },
    ],
  })
  await router.push({ name: 'login', query })
  const wrapper = mount(Login, {
    global: {
      plugins: [router, i18n, createOruga({}, [Button, Field, Input])],
      stubs: { Layout: { template: '<div><slot /></div>' }, BaseIcon: true },
    },
  })
  await flushPromises()
  return wrapper
}

const oidcButton = (wrapper) => wrapper.findAll('button').find((b) => b.text().startsWith('Log in with'))

describe('login page', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    applyUserLanguage('en')
    vi.resetAllMocks()
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('shows only the password form when SSO is not configured (or the server is older)', async () => {
    axios.get.mockRejectedValueOnce(Object.assign(new Error('404'), { response: { status: 404 } }))
    const wrapper = await mountLogin()
    expect(wrapper.find('input[type=password]').exists()).toBe(true)
    expect(oidcButton(wrapper)).toBeUndefined()
  })

  it('offers the provider button next to the password form', async () => {
    axios.get.mockResolvedValueOnce({ data: { enabled: true, providerName: 'Keycloak', passwordLogin: true } })
    const wrapper = await mountLogin()
    expect(wrapper.find('input[type=password]').exists()).toBe(true)
    expect(oidcButton(wrapper).text()).toBe('Log in with Keycloak')
  })

  it('hides the password form when password login is off, and redirects to the provider', async () => {
    axios.get.mockResolvedValueOnce({ data: { enabled: true, providerName: 'Keycloak', passwordLogin: false } })
    const assign = vi.fn()
    vi.stubGlobal('location', { ...window.location, assign })
    const wrapper = await mountLogin()
    expect(wrapper.find('input[type=password]').exists()).toBe(false)
    await oidcButton(wrapper).trigger('click')
    expect(assign).toHaveBeenCalledWith('/api/auth/oidc/login')
  })

  it('shows the translated SSO error', async () => {
    axios.get.mockResolvedValue({ data: { enabled: true, providerName: 'Keycloak', passwordLogin: true } })
    let wrapper = await mountLogin({ oidcError: 'not_registered' })
    expect(wrapper.find('.message-body').text()).toBe(i18n.global.t('oidcerror.not_registered'))

    wrapper = await mountLogin({ oidcError: 'something-else' })
    expect(wrapper.find('.message-body').text()).toBe(i18n.global.t('oidcerror.failed'))

    applyUserLanguage('it')
    wrapper = await mountLogin({ oidcError: 'disabled' })
    expect(wrapper.find('.message-body').text()).toBe('Questo utente è disattivato.')
    expect(oidcButton(wrapper)).toBeUndefined()
    expect(wrapper.text()).toContain('Accedi con Keycloak')
  })
})
