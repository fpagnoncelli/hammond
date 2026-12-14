import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import axios from 'axios'
import { pushState, syncPush, turnPushOff, turnPushOn } from './push'

vi.mock('axios', () => ({
  default: { get: vi.fn(), post: vi.fn(() => Promise.resolve()), delete: vi.fn(() => Promise.resolve()) },
}))

const key = (text) => new TextEncoder().encode(text).buffer
let current

function subscription(serverKey) {
  return {
    endpoint: 'https://push.example.test/1',
    options: { applicationServerKey: serverKey },
    toJSON: () => ({ endpoint: 'https://push.example.test/1', keys: {} }),
    unsubscribe: vi.fn(async () => (current = null)),
  }
}

const manager = {
  getSubscription: async () => current,
  subscribe: vi.fn(async ({ applicationServerKey }) => (current = subscription(key(atob(applicationServerKey))))),
}

describe('push notifications', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    current = null
    vi.stubGlobal('Notification', { permission: 'default', requestPermission: vi.fn(async () => 'granted') })
    vi.stubGlobal('navigator', { language: 'en', serviceWorker: { getRegistration: async () => ({ pushManager: manager }) } })
  })
  afterEach(() => vi.unstubAllGlobals())

  it('turns on and off', async () => {
    expect(await pushState()).toBe('off')
    await turnPushOn(btoa('server'))
    expect(await pushState()).toBe('on')
    expect(axios.post.mock.calls[0][1]).toMatchObject({ endpoint: 'https://push.example.test/1' })
    await turnPushOff()
    expect(await pushState()).toBe('off')
    expect(axios.delete).toHaveBeenCalledOnce()
  })

  it('stays off without the permission', async () => {
    Notification.requestPermission.mockResolvedValue('denied')
    await turnPushOn(btoa('server'))
    expect(manager.subscribe).not.toHaveBeenCalled()
    Notification.permission = 'denied'
    expect(await pushState()).toBe('blocked')
  })

  it('subscribes again when the server has a new key', async () => {
    await syncPush()
    expect(axios.get).not.toHaveBeenCalled()

    current = subscription(key('old'))
    axios.get.mockResolvedValue({ data: { pushKey: btoa('new') } })
    await syncPush()
    await syncPush()
    expect(manager.subscribe).toHaveBeenCalledOnce()
    expect(axios.post).toHaveBeenCalledTimes(2)
  })

  it('does not turn on again when the user logs out meanwhile', async () => {
    current = subscription(key('server'))
    axios.get.mockImplementation(async () => {
      await turnPushOff()
      return { data: { pushKey: btoa('server').replace(/=+$/, '') } }
    })
    await syncPush()
    expect(await pushState()).toBe('off')
  })

  it('is not there without a service worker', async () => {
    vi.stubGlobal('navigator', { language: 'en' })
    expect(await pushState()).toBe('unsupported')
    await turnPushOff()
    await syncPush()
    expect(axios.get).not.toHaveBeenCalled()
  })
})
