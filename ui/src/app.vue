<script>
import appConfig from '@src/app.config.json'
import { useUtilsStore } from '@state/utils'

export default {
  head: {
    // All subcomponent titles will be injected into this template.
    titleTemplate(title) {
      return title ? `${title} | ${appConfig.title}` : appConfig.title
    },
  },
  created() {
    window.addEventListener('resize', this.onResize)
  },
  unmounted() {
    window.removeEventListener('resize', this.onResize)
  },
  methods: {
    onResize() {
      useUtilsStore().checkSize()
    },
  },
}
</script>

<template>
  <div id="app">
    <!--
    Even when routes use the same component, treat them
    as distinct and create the component again.
    -->
    <RouterView :key="$route.fullPath" />
  </div>
</template>
