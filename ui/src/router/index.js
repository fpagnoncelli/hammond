import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@state/auth'
import * as progress from '@utils/progress'
import routes from './routes'

const router = createRouter({
  // Use the HTML5 history API (i.e. normal-looking routes).
  history: createWebHistory(),
  routes,
  // Simulate native-like scroll behavior when navigating to a new
  // route and using back/forward buttons.
  scrollBehavior(to, from, savedPosition) {
    return savedPosition || { left: 0, top: 0 }
  },
})

// Before each route evaluates...
router.beforeEach(async (routeTo, routeFrom) => {
  // If this isn't an initial page load, start the route progress bar.
  if (routeFrom.name != null) {
    progress.start()
  }

  // Check if auth is required on this route (including nested routes).
  const authRequired = routeTo.matched.some((route) => route.meta.authRequired)
  if (!authRequired) return true

  const loginRoute = { name: 'login', query: { redirectFrom: routeTo.fullPath } }
  const auth = useAuthStore()
  // If auth is required and the user is NOT currently logged in, go to login.
  if (!auth.loggedIn) return loginRoute

  // Validate the local user token, which also refreshes it.
  const validUser = await auth.validate()
  if (!validUser) return loginRoute

  const withRoles = routeTo.matched.find((route) => route.meta.roles)
  if (withRoles && !withRoles.meta.roles.includes(validUser.role)) {
    return { name: 'home', query: { redirectFrom: routeTo.fullPath } }
  }
  return true
})

// Fires whenever beforeRouteEnter and beforeRouteUpdate would, so data is
// fetched even when only the params change. Each route can define an async
// `meta.beforeResolve(to, from)`; returning a route location redirects there.
router.beforeResolve(async (routeTo, routeFrom) => {
  for (const route of routeTo.matched) {
    if (route.meta && route.meta.beforeResolve) {
      const redirect = await route.meta.beforeResolve(routeTo, routeFrom)
      if (redirect) {
        // Redirecting to the route we're coming from: no new navigation follows.
        if (routeFrom.name === redirect.name) {
          progress.done()
        }
        return redirect
      }
    }
  }
  return true
})

// When each route is finished evaluating, complete the progress bar.
router.afterEach(() => {
  progress.done()
})

export default router
