import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import axios from 'axios'
import i18n from '@src/i18n'
import { clearReload } from '@utils/reload-guard'
import TimeoutView from './_timeout.vue'

vi.mock('axios', () => ({ default: { get: vi.fn(), defaults: { headers: { common: {} } } } }))

const healthy = { headers: { 'content-type': 'application/json; charset=utf-8' }, data: { status: 'ok' } }

async function mountTimeout() {
  const wrapper = mount(TimeoutView, {
    global: {
      plugins: [i18n],
      stubs: { Layout: { template: '<div class="layout"><slot /></div>' }, LoadingView: true },
    },
  })
  await flushPromises()
  return wrapper
}

describe('timeout view', () => {
  let reload

  beforeEach(() => {
    window.sessionStorage.clear()
    vi.resetAllMocks()
    reload = vi.fn()
    vi.stubGlobal('location', { ...window.location, reload })
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('reloads once when the server is up, and not again on the next failure', async () => {
    axios.get.mockResolvedValue(healthy)

    let wrapper = await mountTimeout()
    expect(axios.get).toHaveBeenCalledWith('/api/health/live')
    expect(reload).toHaveBeenCalledTimes(1)
    expect(wrapper.find('h1').exists()).toBe(false)

    // The page reloaded and the code failed to load again: no second reload.
    wrapper = await mountTimeout()
    expect(reload).toHaveBeenCalledTimes(1)
    expect(wrapper.find('h1').text()).toBe(i18n.global.t('timeout'))
  })

  it('reloads again after a page has loaded successfully', async () => {
    axios.get.mockResolvedValue(healthy)
    await mountTimeout()
    clearReload()
    await mountTimeout()
    expect(reload).toHaveBeenCalledTimes(2)
  })

  it('does not reload when the ping returns an HTML page', async () => {
    axios.get.mockResolvedValue({ headers: { 'content-type': 'text/html; charset=utf-8' }, data: '<!DOCTYPE html>' })
    const wrapper = await mountTimeout()
    expect(reload).not.toHaveBeenCalled()
    expect(wrapper.find('h1').text()).toBe(i18n.global.t('timeout'))
  })

  it('does not reload when the server is down', async () => {
    axios.get.mockRejectedValue(new Error('Network Error'))
    const wrapper = await mountTimeout()
    expect(reload).not.toHaveBeenCalled()
    expect(wrapper.find('h1').exists()).toBe(true)
  })
})
