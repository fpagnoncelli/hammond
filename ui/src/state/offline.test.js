import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import axios from 'axios'
import { useAuthStore } from './auth'
import { useOfflineStore } from './offline'

vi.mock('@utils/notify', () => ({ toastSuccess: vi.fn() }))
vi.mock('axios', () => ({
  default: { get: vi.fn(), post: vi.fn(), defaults: { headers: { common: {} } } },
}))

const url = '/api/vehicles/v1/fillups'
const unreachable = new Error('Network Error')
const httpError = (status, data) => Object.assign(new Error(String(status)), { response: { status, data } })

// What POST answers, by path; everything else works.
let fillups
beforeEach(() => {
  window.localStorage.clear()
  setActivePinia(createPinia())
  fillups = vi.fn((data) => ({ data: { id: data.id } }))
  axios.get.mockResolvedValue({ data: [] })
  axios.post.mockImplementation(async (path, data) =>
    path === url ? fillups(data) : { data: useAuthStore().currentUser }
  )
  useAuthStore().currentUser = { email: 'ann@example.test', token: 't', refreshToken: 'r' }
})

async function saveOffline(totalAmount) {
  fillups.mockRejectedValueOnce(unreachable)
  expect(await useOfflineStore().save(url, { totalAmount })).toBe(false)
}

describe('offline entries', () => {
  it('keeps nothing when the server answers', async () => {
    const offline = useOfflineStore()
    expect(await offline.save(url, { totalAmount: 10 })).toBe(true)
    fillups.mockRejectedValueOnce(httpError(422))
    await expect(offline.save(url, { totalAmount: 10 })).rejects.toThrow('422')
    expect(offline.entries).toEqual([])
  })

  it('sends what was kept, with the same id, also after a restart', async () => {
    await saveOffline(10)
    const { id } = fillups.mock.calls[0][0]
    expect(id).toMatch(/^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/)

    setActivePinia(createPinia())
    useAuthStore().currentUser = { email: 'ann@example.test' }
    await useOfflineStore().sync()
    expect(fillups).toHaveBeenLastCalledWith({ id, totalAmount: 10 })
    expect(useOfflineStore().entries).toEqual([])
  })

  it('stops at a lost connection and keeps the rest', async () => {
    await saveOffline(1)
    await saveOffline(2)
    fillups.mockClear()
    fillups.mockResolvedValueOnce({ data: { id: 'x' } }).mockRejectedValueOnce(unreachable)
    await useOfflineStore().sync()
    expect(useOfflineStore().waiting.map((e) => e.data.totalAmount)).toEqual([2])
  })

  it('does not take the login page of a network for a saved entry', async () => {
    fillups.mockResolvedValueOnce({ data: '<html>' })
    expect(await useOfflineStore().save(url, {})).toBe(false)
  })

  it('shows refused entries until they are discarded', async () => {
    const offline = useOfflineStore()
    await saveOffline(1)
    fillups.mockRejectedValueOnce(httpError(404, { errors: { vehicle: 'vehicle not found' } }))
    await offline.sync()
    expect(offline.waiting).toEqual([])
    expect(offline.refused[0].error).toBe('vehicle not found')
    offline.discard(offline.refused[0].id)
    expect(offline.entries).toEqual([])
  })

  it('does not send the entries of another user', async () => {
    await saveOffline(1)
    fillups.mockClear()
    useAuthStore().currentUser = { email: 'bob@example.test' }
    await useOfflineStore().sync()
    expect(fillups).not.toHaveBeenCalled()
    expect(useOfflineStore().entries).toHaveLength(1)
  })
})
