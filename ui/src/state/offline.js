import axios from 'axios'
import { defineStore } from 'pinia'
import i18n from '@src/i18n'
import { toastSuccess } from '@utils/notify'
import { useAuthStore } from './auth'
import { useVehiclesStore } from './vehicles'

const storageKey = 'offline.entries'

const readEntries = () => JSON.parse(window.localStorage.getItem(storageKey)) || []
const isUnreachable = (error) => !error.response || error.response.status >= 502

// crypto.randomUUID only exists on HTTPS.
function newId() {
  const hex = Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, '0')).join('')
  return hex.replace(/(.{8})(.{4})(.{4})(.{4})(.{12})/, '$1-$2-$3-$4-$5')
}

// New fillups and expenses that could not reach the server: they are kept in the
// browser and sent when it answers again. The id is chosen here, so sending one
// twice does not create it twice.
export const useOfflineStore = defineStore('offline', {
  state: () => ({
    online: true,
    sending: false,
    entries: readEntries(),
  }),
  getters: {
    mine: (state) => state.entries.filter((entry) => entry.user === useAuthStore().currentUser?.email),
    waiting() {
      return this.mine.filter((entry) => !entry.error)
    },
    refused() {
      return this.mine.filter((entry) => entry.error)
    },
  },
  actions: {
    init() {
      axios.interceptors.response.use(
        (response) => {
          this.online = !response.headers['x-offline']
          return response
        },
        (error) => {
          this.online = !isUnreachable(error)
          return Promise.reject(error)
        }
      )
      window.addEventListener('online', () => this.sync())
      window.addEventListener('offline', () => (this.online = false))
      window.addEventListener('storage', () => (this.entries = readEntries()))
      document.addEventListener('visibilitychange', () => document.hidden || this.sync())
      setInterval(() => (this.online && !this.waiting.length) || this.sync(), 30000)
      this.sync()
    },
    update(change) {
      const entries = change(readEntries())
      window.localStorage.setItem(storageKey, JSON.stringify(entries))
      this.entries = entries
    },
    // Resolves to false when the entry is kept for later.
    async save(url, data) {
      const id = newId()
      const entry = { id, user: useAuthStore().currentUser.email, url, data: { ...data, id } }
      if (this.online) {
        try {
          await this.post(entry)
          return true
        } catch (error) {
          if (!isUnreachable(error)) throw error
        }
      }
      this.update((entries) => [...entries, entry])
      return false
    },
    async post({ url, data }) {
      const response = await axios.post(url, data, { timeout: 15000 })
      // A login page of a Wi-Fi network or a proxy also answers 200.
      if (!response.data?.id) throw new Error('not an answer from Hammond')
    },
    discard(id) {
      this.update((entries) => entries.filter((entry) => entry.id !== id))
    },
    async sync() {
      if (this.sending) return
      this.sending = true
      try {
        await axios.get('/api/health/live')
        if (this.waiting.length) await this.sendWaiting()
      } catch (e) {
        // Still unreachable: the next attempt is in 30 seconds.
      } finally {
        this.sending = false
      }
    },
    async sendWaiting() {
      // The token may have expired in the meantime.
      await useAuthStore().validate()
      let sent = 0
      for (const entry of this.waiting) {
        try {
          await this.post(entry)
          this.discard(entry.id)
          sent++
        } catch (error) {
          if (isUnreachable(error) || error.response.status === 401) break
          const reason = Object.values(error.response.data?.errors || {}).join(', ') || error.message
          this.update((entries) => entries.map((e) => (e.id === entry.id ? { ...e, error: reason } : e)))
        }
      }
      if (sent) {
        toastSuccess(i18n.global.t('offline.sent', sent))
        useVehiclesStore().fetchVehicles()
      }
    },
  },
})
