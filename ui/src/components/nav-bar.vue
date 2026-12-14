<script>
import { mapState } from 'pinia'
import { useAuthStore } from '@state/auth'
import { useVehiclesStore } from '@state/vehicles'

export default {
  data() {
    return {
      menuOpen: false,
      adminOpen: false,
    }
  },
  computed: {
    ...mapState(useAuthStore, ['currentUser', 'loggedIn']),
    ...mapState(useVehiclesStore, ['unprocessedQuickEntries']),
    isAdmin() {
      return this.loggedIn && this.currentUser.role === 'ADMIN'
    },
    persistentNavRoutes() {
      return [{ name: 'home', title: this.$t('menu.home') }]
    },
    loggedInNavRoutes() {
      return [
        {
          name: 'quickEntries',
          title: this.$t('menu.quickentries'),
          badge: this.unprocessedQuickEntries.length,
        },
        { name: 'import', title: this.$t('menu.import') },
        { name: 'settings', title: this.$t('menu.settings') },
        { name: 'logout', title: this.$t('menu.logout') },
      ]
    },
    loggedOutNavRoutes() {
      return [{ name: 'login', title: this.$t('menu.login') }]
    },
    adminNavRoutes() {
      return [
        { name: 'site-settings', title: this.$t('menu.sitesettings') },
        { name: 'users', title: this.$t('menu.users') },
        { name: 'backups', title: this.$t('menu.backups') },
      ]
    },
    endRoutes() {
      return [...this.persistentNavRoutes, ...(this.loggedIn ? this.loggedInNavRoutes : this.loggedOutNavRoutes)]
    },
  },
  watch: {
    $route() {
      this.menuOpen = false
      this.adminOpen = false
    },
  },
}
</script>

<template>
  <div class="container">
    <nav class="navbar is-spaced" role="navigation" :aria-label="$t('navigation')">
      <div class="navbar-brand">
        <RouterLink class="navbar-item" :to="{ path: '/' }">
          <h1 class="title" style="font-family: Arial Black">Hammond</h1>
        </RouterLink>
        <a
          role="button"
          class="navbar-burger"
          :class="{ 'is-active': menuOpen }"
          :aria-label="$t('navigation')"
          :aria-expanded="menuOpen"
          @click="menuOpen = !menuOpen"
        >
          <span aria-hidden="true"></span>
          <span aria-hidden="true"></span>
          <span aria-hidden="true"></span>
          <span aria-hidden="true"></span>
        </a>
      </div>
      <div class="navbar-menu" :class="{ 'is-active': menuOpen }">
        <div class="navbar-end">
          <RouterLink
            v-for="route in endRoutes"
            :key="route.name"
            :to="{ name: route.name }"
            class="navbar-item"
          >
            <a>{{ route.title }}</a>
            <span v-if="route.badge > 0" class="tag is-rounded is-danger is-light">{{ route.badge }}</span>
          </RouterLink>
          <div
            v-if="loggedIn && isAdmin"
            class="navbar-item has-dropdown is-hoverable"
            :class="{ 'is-active': adminOpen }"
          >
            <a class="navbar-link" @click="adminOpen = !adminOpen">{{ $t('menu.admin') }}</a>
            <div class="navbar-dropdown">
              <RouterLink
                v-for="route in adminNavRoutes"
                :key="route.name"
                :to="{ name: route.name }"
                class="navbar-item"
              >
                <a>{{ route.title }}</a>
              </RouterLink>
            </div>
          </div>
        </div>
      </div>
    </nav>
  </div>
</template>
