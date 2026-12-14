import { defineAsyncComponent, h } from 'vue'
import { useAuthStore } from '@state/auth'
import { useUsersStore } from '@state/users'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import LoadingView from '@views/_loading.vue'
import TimeoutView from '@views/_timeout.vue'
import NotFoundView from '@views/_404.vue'
import UnreachableView from '@views/_unreachable.vue'
import { clearReload } from '@utils/reload-guard'

const notFound = { name: '404', query: { resource: 'User' } }
// Where to go when a page's data cannot be loaded.
const loadError = (error) => ({ name: error.response?.status < 500 ? '404' : 'unreachable' })
const currentUserProps = () => ({ user: useAuthStore().currentUser || {} })

// The auth store, once it knows whether the server has been set up. On the
// first visit nothing is saved yet, so wait for /api/system/status.
async function systemStatus() {
  const auth = useAuthStore()
  if (auth.initialized == null) {
    await auth.systemInitialized().catch(() => {})
  }
  return auth
}

// Loads the vehicle (and optionally a fillup or expense) for the route into
// `meta.tmp`, from where the route's `props` function reads it.
async function loadVehicle(routeTo, extra) {
  try {
    const vehicles = useVehiclesStore()
    const { vehicleId } = routeTo.params
    routeTo.meta.tmp.vehicle = await vehicles.fetchVehicleById({ vehicleId })
    if (extra) {
      await extra(vehicles, routeTo)
    }
  } catch (e) {
    return loadError(e)
  }
}

export default [
  {
    path: '/',
    name: 'home',
    meta: {
      authRequired: true,
      tmp: {},
      async beforeResolve(routeTo) {
        try {
          routeTo.meta.tmp.vehicles = await useVehiclesStore().fetchVehicles()
          await useUsersStore().fetchMe()
        } catch (ex) {
          console.log(ex)
          return loadError(ex)
        }
      },
    },
    component: lazyLoadView(() => import('@views/home.vue')),
    props: currentUserProps,
  },
  {
    path: '/initialize',
    name: 'initialize',
    component: lazyLoadView(() => import('@views/initialize.vue')),
    meta: {
      async beforeResolve() {
        const auth = await systemStatus()
        if (auth.isInitialized) return { name: 'login' }
        // If the user is already logged in, go to the home page instead.
        if (auth.loggedIn) return { name: 'home' }
      },
    },
  },
  {
    path: '/login',
    name: 'login',
    component: lazyLoadView(() => import('@views/login.vue')),
    meta: {
      async beforeResolve() {
        const auth = await systemStatus()
        if (!auth.isInitialized) {
          console.log('App is not initialized')
          return { name: 'initialize' }
        }
        // If the user is already logged in, go to the home page instead.
        if (auth.loggedIn) return { name: 'home' }
      },
    },
  },
  {
    path: '/login/oidc',
    name: 'login-oidc',
    component: lazyLoadView(() => import('@views/oidcCallback.vue')),
  },
  {
    path: '/profile',
    name: 'profile',
    component: lazyLoadView(() => import('@views/profile.vue')),
    meta: {
      authRequired: true,
      roles: ['ADMIN'],
    },
    props: currentUserProps,
  },
  {
    path: '/admin/settings',
    name: 'site-settings',
    component: lazyLoadView(() => import('@views/siteSettings.vue')),
    meta: {
      authRequired: true,
      roles: ['ADMIN'],
    },
    props: () => ({
      user: useAuthStore().currentUser || {},
      settings: useUtilsStore().settings || {},
    }),
  },
  {
    path: '/admin/users',
    name: 'users',
    component: lazyLoadView(() => import('@views/users.vue')),
    meta: {
      authRequired: true,
      roles: ['ADMIN'],
    },
    props: () => ({
      user: useAuthStore().currentUser || {},
      settings: useUtilsStore().settings || {},
    }),
  },
  {
    path: '/admin/backups',
    name: 'backups',
    component: lazyLoadView(() => import('@views/backups.vue')),
    meta: {
      authRequired: true,
      roles: ['ADMIN'],
    },
    props: () => ({
      user: useAuthStore().currentUser || {},
      me: useUsersStore().me || {},
    }),
  },
  {
    path: '/settings',
    name: 'settings',
    component: lazyLoadView(() => import('@views/settings.vue')),
    meta: {
      authRequired: true,
    },
    props: () => ({
      user: useAuthStore().currentUser || {},
      me: useUsersStore().me || {},
    }),
  },
  {
    path: '/profile/:username',
    name: 'username-profile',
    component: lazyLoadView(() => import('@views/profile.vue')),
    meta: {
      authRequired: true,
      // HACK: In order to share data between the `beforeResolve` hook
      // and the `props` function, we must create an object for temporary
      // data only used during route resolution.
      tmp: {},
      async beforeResolve(routeTo) {
        try {
          routeTo.meta.tmp.user = await useUsersStore().fetchUser({ username: routeTo.params.username })
        } catch (e) {
          return notFound
        }
      },
    },
    props: (route) => ({ user: route.meta.tmp.user }),
  },
  {
    path: '/vehicles/create',
    name: 'vehicle-create',
    component: lazyLoadView(() => import('@views/createVehicle.vue')),
    meta: {
      authRequired: true,
    },
  },
  {
    path: '/vehicles/:vehicleId',
    name: 'vehicle-detail',
    component: lazyLoadView(() => import('@views/vehicle.vue')),
    meta: {
      authRequired: true,
      tmp: {},
      beforeResolve: (routeTo) => loadVehicle(routeTo),
    },
    props: (route) => ({ vehicle: route.meta.tmp.vehicle }),
  },
  {
    path: '/vehicles/:vehicleId/edit',
    name: 'vehicle-edit',
    component: lazyLoadView(() => import('@views/createVehicle.vue')),
    meta: {
      authRequired: true,
      tmp: {},
      beforeResolve: (routeTo) => loadVehicle(routeTo),
    },
    props: (route) => ({ vehicle: route.meta.tmp.vehicle }),
  },
  {
    path: '/vehicles/:vehicleId/fillup',
    name: 'vehicle-create-fillup',
    component: lazyLoadView(() => import('@views/createFillup.vue')),
    meta: {
      authRequired: true,
      tmp: {},
      beforeResolve: (routeTo) => loadVehicle(routeTo),
    },
    props: (route) => ({ vehicle: route.meta.tmp.vehicle }),
  },
  {
    path: '/vehicles/:vehicleId/fillup/:fillupId/edit',
    name: 'vehicle-edit-fillup',
    component: lazyLoadView(() => import('@views/createFillup.vue')),
    meta: {
      authRequired: true,
      tmp: {},
      beforeResolve: (routeTo) =>
        loadVehicle(routeTo, async (vehicles, to) => {
          to.meta.tmp.fillup = await vehicles.fetchFillupById({
            vehicleId: to.params.vehicleId,
            fillupId: to.params.fillupId,
          })
        }),
    },
    props: (route) => ({ vehicle: route.meta.tmp.vehicle, fillup: route.meta.tmp.fillup }),
  },
  {
    path: '/vehicles/:vehicleId/expense',
    name: 'vehicle-create-expense',
    component: lazyLoadView(() => import('@views/createExpense.vue')),
    meta: {
      authRequired: true,
      tmp: {},
      beforeResolve: (routeTo) => loadVehicle(routeTo),
    },
    props: (route) => ({ vehicle: route.meta.tmp.vehicle }),
  },
  {
    path: '/vehicles/:vehicleId/expense/:expenseId/edit',
    name: 'vehicle-edit-expense',
    component: lazyLoadView(() => import('@views/createExpense.vue')),
    meta: {
      authRequired: true,
      tmp: {},
      beforeResolve: (routeTo) =>
        loadVehicle(routeTo, async (vehicles, to) => {
          to.meta.tmp.expense = await vehicles.fetchExpenseById({
            vehicleId: to.params.vehicleId,
            expenseId: to.params.expenseId,
          })
        }),
    },
    props: (route) => ({ vehicle: route.meta.tmp.vehicle, expense: route.meta.tmp.expense }),
  },
  {
    path: '/quickEntries',
    name: 'quickEntries',
    component: lazyLoadView(() => import('@views/quickEntries.vue')),
    meta: {
      authRequired: true,
    },
    props: currentUserProps,
  },
  {
    path: '/import',
    name: 'import',
    component: lazyLoadView(() => import('@views/import.vue')),
    meta: {
      authRequired: true,
    },
    props: currentUserProps,
  },
  {
    path: '/import/fuelly',
    name: 'import-fuelly',
    component: lazyLoadView(() => import('@views/import-fuelly.vue')),
    meta: {
      authRequired: true,
    },
    props: currentUserProps,
  },
  {
    path: '/import/drivvo',
    name: 'import-drivvo',
    component: lazyLoadView(() => import('@views/import-drivvo.vue')),
    meta: {
      authRequired: true,
    },
    props: currentUserProps,
  },
  {
    path: '/import/generic',
    name: 'import-generic',
    component: lazyLoadView(() => import('@views/import-generic.vue')),
    meta: {
      authRequired: true,
    },
    props: currentUserProps,
  },
  {
    path: '/logout',
    name: 'logout',
    // Never rendered: beforeResolve always redirects.
    component: LoadingView,
    meta: {
      authRequired: true,
      async beforeResolve(routeTo, routeFrom) {
        await useAuthStore().logOut()
        const authRequiredOnPreviousRoute = routeFrom.matched.some((route) => route.meta.authRequired)
        // Navigate back to previous page, or login as a fallback.
        return authRequiredOnPreviousRoute || !routeFrom.name ? { name: 'login' } : { path: routeFrom.fullPath }
      },
    },
  },
  {
    path: '/404',
    name: '404',
    component: NotFoundView,
    // `resource` tells the 404 page what wasn't found.
    props: (route) => ({ resource: route.query.resource || '' }),
  },
  {
    path: '/unreachable',
    name: 'unreachable',
    component: UnreachableView,
  },
  // Redirect any unmatched routes to the 404 page.
  {
    path: '/:pathMatch(.*)*',
    redirect: { name: '404' },
  },
]

// Lazy-loads view components, but with better UX. A loading view
// will be used if the component takes a while to load, falling
// back to a timeout view in case the page fails to load.
function lazyLoadView(loader) {
  const AsyncView = defineAsyncComponent({
    // Once a page's code has loaded, the timeout view may reload again later.
    loader: () =>
      loader().then((module) => {
        clearReload()
        return module
      }),
    // A component to use while the component is loading.
    loadingComponent: LoadingView,
    // Delay before showing the loading component.
    delay: 400,
    // A fallback component in case the timeout is exceeded
    // when loading the component.
    errorComponent: TimeoutView,
    // Time before giving up trying to load the component.
    timeout: 10000,
  })
  // A plain wrapper, so route props fall through to the view.
  return {
    name: 'LazyView',
    render() {
      return h(AsyncView)
    },
  }
}
