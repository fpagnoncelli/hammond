import axios from 'axios'
import { defineStore } from 'pinia'
import { applyUserLanguage } from '@src/i18n'
import { useAuthStore } from './auth'

export const useUsersStore = defineStore('users', {
  state: () => ({
    me: null,
  }),
  actions: {
    init() {
      if (useAuthStore().currentUser != null) {
        this.fetchMe()
      }
    },
    cacheMyUser(newUser) {
      this.me = newUser
      applyUserLanguage(newUser && newUser.language)
    },
    loadMe() {
      return axios
        .get('/api/me')
        .then((response) => {
          this.cacheMyUser(response.data)
          return response.data
        })
        .catch((error) => {
          if (error.response && error.response.status === 401) {
            this.cacheMyUser(null)
          } else {
            console.warn(error)
          }
          return null
        })
    },
    // Reloads /api/me, e.g. after the user changed their settings.
    forceMe() {
      return this.loadMe()
    },
    // Returns the cached /api/me, loading it the first time.
    fetchMe() {
      if (this.me) {
        return Promise.resolve(this.me)
      }
      return this.loadMe()
    },
    users() {
      return axios
        .get('/api/users')
        .then((response) => response.data)
        .catch((error) => {
          if (!error.response || error.response.status !== 401) {
            console.warn(error)
          }
          return null
        })
    },
  },
})
