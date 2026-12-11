import axios from 'axios'
import { defineStore } from 'pinia'
import { useAuthStore } from './auth'
import { useUsersStore } from './users'

export const useUtilsStore = defineStore('utils', {
  state: () => ({
    isMobile: false,
    settings: null,
  }),
  actions: {
    init() {
      this.checkSize()
      if (useAuthStore().currentUser) {
        this.getSettings()
      }
    },
    checkSize() {
      this.isMobile = window.innerWidth < 600
      return this.isMobile
    },
    getSettings() {
      return axios.get(`/api/settings`).then((response) => {
        this.settings = response.data
        return response.data
      })
    },
    saveSettings({ settings }) {
      return axios.post(`/api/settings`, { ...settings }).then((response) => {
        this.getSettings()
        return response.data
      })
    },
    saveUserSettings({ settings }) {
      return axios.post(`/api/me/settings`, { ...settings }).then((response) => {
        useUsersStore().forceMe()
        return response.data
      })
    },
  },
})
