import { beforeEach, describe, expect, it, vi } from 'vitest'
import axios from 'axios'
import { createPinia, setActivePinia } from 'pinia'
import i18n from '@src/i18n'
import { useAuthStore } from './auth'
import { useUsersStore } from './users'
import { useVehiclesStore } from './vehicles'

vi.mock('axios', () => {
  const instance = {
    defaults: { headers: { common: {} } },
    get: vi.fn(),
    post: vi.fn(),
    delete: vi.fn(),
  }
  return { default: instance }
})

beforeEach(() => {
  window.localStorage.clear()
  vi.resetAllMocks()
  axios.defaults.headers.common = {}
  setActivePinia(createPinia())
})

describe('auth store', () => {
  it('stores the current user and sets the Authorization header', () => {
    const auth = useAuthStore()
    expect(auth.loggedIn).toBe(false)

    auth.setCurrentUser({ token: 'some-token' })
    expect(auth.loggedIn).toBe(true)
    expect(axios.defaults.headers.common.Authorization).toBe('some-token')
    expect(JSON.parse(window.localStorage.getItem('auth.currentUser'))).toEqual({ token: 'some-token' })

    auth.setCurrentUser(null)
    expect(axios.defaults.headers.common.Authorization).toBe('')
  })

  it('reads the user saved by the previous UI', () => {
    window.localStorage.setItem('auth.currentUser', JSON.stringify({ token: 't', role: 'ADMIN' }))
    window.localStorage.setItem('system.initialized', JSON.stringify({ initialized: true }))
    setActivePinia(createPinia())
    const auth = useAuthStore()
    expect(auth.currentUser.role).toBe('ADMIN')
    expect(auth.isInitialized).toBe(true)
  })

  it('logs in and loads the masters', async () => {
    const user = { id: 1, token: 'tok', refreshToken: 'r' }
    axios.post.mockResolvedValueOnce({ data: user })
    axios.get.mockResolvedValueOnce({
      data: { fuelUnits: [1], fuelTypes: [2], currencies: [{ code: 'EUR' }], distanceUnits: [3], roles: [4] },
    })
    const auth = useAuthStore()
    await expect(auth.logIn({ username: 'a@b.c', password: 'pw' })).resolves.toEqual(user)
    expect(axios.post).toHaveBeenCalledWith('/api/login', { email: 'a@b.c', password: 'pw', code: '' })
    expect(axios.get).toHaveBeenCalledWith('/api/masters')
  })

  it('drops the user when the token cannot be refreshed', async () => {
    const auth = useAuthStore()
    auth.setCurrentUser({ token: 'old', refreshToken: 'r' })
    axios.post.mockRejectedValueOnce(Object.assign(new Error('401'), { response: { status: 401 } }))
    await expect(auth.validate()).resolves.toBeNull()
    expect(auth.currentUser).toBeNull()
  })

  it.each([undefined, { status: 502 }])('keeps the user when the server cannot be reached (%o)', async (response) => {
    const auth = useAuthStore()
    const user = { token: 'old', refreshToken: 'r' }
    auth.setCurrentUser(user)
    axios.post.mockRejectedValueOnce(Object.assign(new Error('unreachable'), { response }))
    await expect(auth.validate()).resolves.toEqual(user)
    expect(auth.currentUser).toEqual(user)
  })

  it.each([
    ['closed', null],
    ['renewed', { token: 'new', refreshToken: 'r2', email: 'a' }],
  ])('keeps a session %s by another tab during a refresh', async (_, saved) => {
    for (const answer of [
      () => axios.post.mockResolvedValueOnce({ data: { token: 'late', refreshToken: 'r3', email: 'a' } }),
      () => axios.post.mockRejectedValueOnce(Object.assign(new Error('401'), { response: { status: 401 } })),
    ]) {
      const auth = useAuthStore()
      auth.setCurrentUser({ token: 'old', refreshToken: 'r', email: 'a' })
      answer()
      const validated = auth.validate()
      window.localStorage.setItem('auth.currentUser', JSON.stringify(saved))
      await expect(validated).resolves.toEqual(saved)
      expect(auth.currentUser).toEqual(saved)
      expect(JSON.parse(window.localStorage.getItem('auth.currentUser'))).toEqual(saved)
    }
  })

  it('reads the OIDC settings, and falls back to password login without them', async () => {
    const auth = useAuthStore()
    axios.get.mockResolvedValueOnce({ data: { enabled: true, providerName: 'Keycloak', passwordLogin: false } })
    await expect(auth.fetchOidcConfig()).resolves.toEqual({
      enabled: true,
      providerName: 'Keycloak',
      passwordLogin: false,
      passwordReset: false,
    })
    expect(axios.get).toHaveBeenCalledWith('/api/auth/oidc/config')

    axios.get.mockRejectedValueOnce(Object.assign(new Error('404'), { response: { status: 404 } }))
    await expect(auth.fetchOidcConfig()).resolves.toEqual({ enabled: false, providerName: '', passwordLogin: true, passwordReset: false })
  })

  it('exchanges the OIDC code for a session stored like a password login', async () => {
    const user = { name: 'Ann', email: 'ann@example.test', token: 'tok', refreshToken: 'r', role: 'USER' }
    axios.post.mockResolvedValueOnce({ data: user })
    axios.get.mockResolvedValueOnce({ data: {} })
    const auth = useAuthStore()
    await expect(auth.logInWithOidcCode('one-time')).resolves.toEqual(user)
    expect(axios.post).toHaveBeenCalledWith('/api/auth/oidc/exchange', { code: 'one-time' })
    expect(auth.currentUser).toEqual(user)
    expect(axios.defaults.headers.common.Authorization).toBe('tok')
    expect(JSON.parse(window.localStorage.getItem('auth.currentUser'))).toEqual(user)
  })
})

describe('users store', () => {
  it('applies the language of /api/me', async () => {
    axios.get.mockResolvedValueOnce({ data: { id: 1, language: 'it', currency: 'EUR' } })
    const users = useUsersStore()
    await users.fetchMe()
    expect(users.me.currency).toBe('EUR')
    expect(i18n.global.locale.value).toBe('it')

    // Cached afterwards.
    await users.fetchMe()
    expect(axios.get).toHaveBeenCalledTimes(1)
  })
})

describe('vehicles store', () => {
  it('splits quick entries by processing state', () => {
    const vehicles = useVehiclesStore()
    vehicles.quickEntries = [{ id: 1, processDate: null }, { id: 2, processDate: '2024-01-01' }]
    expect(vehicles.unprocessedQuickEntries.map((x) => x.id)).toEqual([1])
    expect(vehicles.processedQuickEntries.map((x) => x.id)).toEqual([2])
  })
})
