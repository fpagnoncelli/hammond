import axios from 'axios'
import { defineStore } from 'pinia'
import { parseISO } from 'date-fns'
import { useAuthStore } from './auth'

export const useVehiclesStore = defineStore('vehicles', {
  state: () => ({
    vehicles: [],
    roleMasters: [],
    fuelUnitMasters: [],
    distanceUnitMasters: [],
    currencyMasters: [],
    fuelTypeMasters: [],
    quickEntries: [],
    vehicleStats: new Map(),
  }),
  getters: {
    unprocessedQuickEntries: (state) => state.quickEntries.filter((o) => o.processDate == null),
    processedQuickEntries: (state) => state.quickEntries.filter((o) => o.processDate != null),
  },
  actions: {
    init() {
      if (useAuthStore().currentUser) {
        this.fetchVehicles()
        this.fetchMasters()
        this.fetchQuickEntries({ force: true })
      }
    },
    fetchMasters() {
      return axios.get('/api/masters').then((response) => {
        this.fuelUnitMasters = response.data.fuelUnits
        this.fuelTypeMasters = response.data.fuelTypes
        this.currencyMasters = response.data.currencies
        this.distanceUnitMasters = response.data.distanceUnits
        this.roleMasters = response.data.roles
        return response.data
      })
    },
    fetchVehicles() {
      return axios.get('/api/me/vehicles').then((response) => {
        this.vehicles = response.data
        return response.data
      })
    },
    fetchQuickEntries({ force } = {}) {
      if (this.quickEntries && !force) {
        return Promise.resolve(this.quickEntries)
      }
      return axios.get('/api/me/quickEntries').then((response) => {
        this.quickEntries = response.data
        return response.data
      })
    },
    async fetchVehicleById({ vehicleId }) {
      // The list is also there offline, single vehicles may not be.
      if (!this.vehicles.length) {
        await this.fetchVehicles()
      }
      const matchedVehicle = this.vehicles.find((vehicle) => vehicle.id === vehicleId)
      if (matchedVehicle) {
        return matchedVehicle
      }
      return axios.get('/api/vehicles/' + vehicleId).then((response) => response.data)
    },
    fetchFillupById({ vehicleId, fillupId }) {
      return axios.get(`/api/vehicles/${vehicleId}/fillups/${fillupId}`).then((response) => {
        const data = response.data
        data.date = parseISO(data.date)
        return data
      })
    },
    deleteFillupById({ vehicleId, fillupId }) {
      return axios.delete(`/api/vehicles/${vehicleId}/fillups/${fillupId}`).then((response) => response.data)
    },
    fetchExpenseById({ vehicleId, expenseId }) {
      return axios.get(`/api/vehicles/${vehicleId}/expenses/${expenseId}`).then((response) => {
        const data = response.data
        data.date = parseISO(data.date)
        return data
      })
    },
    deleteExpenseById({ vehicleId, expenseId }) {
      return axios.delete(`/api/vehicles/${vehicleId}/expenses/${expenseId}`).then((response) => response.data)
    },
    fetchAttachmentsByVehicleId({ vehicleId }) {
      return axios.get(`/api/vehicles/${vehicleId}/attachments`).then((response) => response.data)
    },
    fetchUsersByVehicleId({ vehicleId }) {
      return axios.get(`/api/vehicles/${vehicleId}/users`).then((response) => response.data)
    },
    fetchFuelSubtypesByVehicleId({ vehicleId }) {
      return axios.get(`/api/vehicles/${vehicleId}/fuelSubTypes`).then((response) => response.data)
    },
    fetchStatsByVehicleId({ vehicleId, force }) {
      if (this.vehicleStats.has(vehicleId) && !force) {
        return Promise.resolve(this.vehicleStats.get(vehicleId))
      }
      return axios.get(`/api/vehicles/${vehicleId}/stats`).then((response) => {
        const data = response.data
        data.vehicleId = vehicleId
        this.vehicleStats.set(vehicleId, data)
        return data
      })
    },
    setQuickEntryAsProcessed({ id }) {
      return axios.post(`/api/quickEntries/${id}/process`, {}).then((response) => {
        this.fetchQuickEntries({ force: true })
        return response.data
      })
    },
    deleteQuickEntry({ id }) {
      return axios.delete(`/api/quickEntries/${id}`).then((response) => {
        this.fetchQuickEntries({ force: true })
        return response.data
      })
    },
  },
})
