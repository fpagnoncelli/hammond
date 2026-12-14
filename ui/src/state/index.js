import { useAuthStore } from './auth'
import { useOfflineStore } from './offline'
import { useUsersStore } from './users'
import { useUtilsStore } from './utils'
import { useVehiclesStore } from './vehicles'

export { useAuthStore, useOfflineStore, useUsersStore, useUtilsStore, useVehiclesStore }

// Runs every store's init action once the app starts, in the order the
// Vuex modules used to run (auth, users, utils, vehicles).
export function initStores() {
  useOfflineStore().init()
  useAuthStore().init()
  useUsersStore().init()
  useUtilsStore().init()
  useVehiclesStore().init()
}
