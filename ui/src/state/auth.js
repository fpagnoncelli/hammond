import axios from 'axios'
import { defineStore } from 'pinia'
import { syncPush, turnPushOff } from '@utils/push'
import { useVehiclesStore } from './vehicles'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    currentUser: getSavedState('auth.currentUser'),
    initialized: getSavedState('system.initialized'),
  }),
  getters: {
    // Whether the user is currently logged in.
    loggedIn: (state) => !!state.currentUser,
    isInitialized: (state) => state.initialized == null || state.initialized.initialized,
  },
  actions: {
    // Run once when the app starts (see src/state/index.js).
    init() {
      this.systemInitialized()
      setDefaultAuthHeaders(this.currentUser)
      this.validate()
      if (this.currentUser) syncPush()
      window.addEventListener('storage', ({ key }) => {
        if (key !== 'auth.currentUser' && key !== null) return
        const email = this.currentUser?.email
        // Another user, or none: start again with their data.
        if (this.readSaved()?.email !== email) window.location.reload()
      })
    },
    // Takes over the session another tab has renewed or closed.
    readSaved() {
      this.currentUser = getSavedState('auth.currentUser')
      setDefaultAuthHeaders(this.currentUser)
      return this.currentUser
    },
    setCurrentUser(newValue) {
      // Data kept for offline use (see src/sw.js) belongs to the previous user.
      const changed = newValue?.email !== this.currentUser?.email
      if (changed) {
        window.caches?.delete('hammond-data')
      }
      this.currentUser = newValue
      saveState('auth.currentUser', newValue)
      setDefaultAuthHeaders(newValue)
      if (changed && newValue) syncPush()
    },
    // With two-step login on, a missing code fails with status 401 and totpRequired.
    logIn({ username, password, code = '' } = {}) {
      if (this.loggedIn) return this.validate()
      return axios.post('/api/login', { email: username, password, code }).then((response) => {
        const user = response.data
        this.setCurrentUser(user)
        useVehiclesStore().fetchMasters()
        return user
      })
    },
    // Single sign-on settings; without the OIDC endpoint (older server), only
    // the password login is offered.
    fetchOidcConfig() {
      return axios
        .get('/api/auth/oidc/config')
        .then((response) => ({
          enabled: !!response.data.enabled,
          providerName: response.data.providerName || '',
          passwordLogin: response.data.passwordLogin !== false,
          passwordReset: !!response.data.passwordReset,
        }))
        .catch(() => ({ enabled: false, providerName: '', passwordLogin: true, passwordReset: false }))
    },
    // Trades the one-time code from the OIDC callback for the same session
    // a password login returns.
    logInWithOidcCode(code) {
      return axios.post('/api/auth/oidc/exchange', { code }).then((response) => {
        const user = response.data
        this.setCurrentUser(user)
        useVehiclesStore().fetchMasters()
        return user
      })
    },
    // Logs out the current user.
    async logOut() {
      await turnPushOff().catch((err) => console.log(err))
      this.setCurrentUser(null)
    },
    // Validates the current user's token and refreshes it
    // with new data from the API.
    validate() {
      if (!this.currentUser) return Promise.resolve(null)
      const { refreshToken } = this.currentUser
      // Logged out, or renewed by another tab, while waiting for the answer.
      const isOutdated = () => getSavedState('auth.currentUser')?.refreshToken !== refreshToken
      return axios
        .post('/api/refresh', { refreshToken })
        .then((response) => {
          if (isOutdated()) return this.readSaved()
          const user = response.data
          this.setCurrentUser(user)
          return user
        })
        .catch((error) => {
          // Offline, or Hammond is restarting: the session is still good.
          if (error.response?.status !== 401) return this.currentUser
          if (isOutdated()) return this.readSaved()
          this.setCurrentUser(null)
          return null
        })
    },
    systemInitialized() {
      return axios.get('/api/system/status').then((response) => {
        const data = response.data
        this.initialized = data
        saveState('system.initialized', data)
        return data
      })
    },
  },
})

// ===
// Private helpers
// ===

function getSavedState(key) {
  return JSON.parse(window.localStorage.getItem(key))
}

function saveState(key, state) {
  window.localStorage.setItem(key, JSON.stringify(state))
}

function setDefaultAuthHeaders(currentUser) {
  axios.defaults.headers.common.Authorization = currentUser ? currentUser.token : ''
}
