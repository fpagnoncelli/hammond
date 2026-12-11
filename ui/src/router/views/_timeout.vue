<script>
import axios from 'axios'
import Layout from '@layouts/main.vue'
import { canReload, markReload } from '@utils/reload-guard'
import LoadingView from './_loading.vue'

// Shown when a page's code could not be loaded. If the server is up, reload
// once (new files after an upgrade); otherwise, or if that reload did not
// help, show the timeout message.
export default {
  components: { Layout, LoadingView },
  data() {
    return {
      offlineConfirmed: false,
    }
  },
  head: {
    title: 'Page timeout',
    meta: [{ name: 'description', content: 'The page timed out while loading.' }],
  },
  async created() {
    if (!canReload()) {
      this.offlineConfirmed = true
      return
    }
    try {
      // The health check answers JSON; an HTML page means a proxy or the SPA
      // fallback answered instead of the server.
      const response = await axios.get('/api/health/live')
      const type = String(response.headers?.['content-type'] || '')
      if (!type.includes('application/json') || response.data?.status !== 'ok') {
        throw new Error('server not reachable')
      }
      markReload()
      window.location.reload()
    } catch (e) {
      this.offlineConfirmed = true
    }
  },
}
</script>

<template>
  <Layout v-if="offlineConfirmed">
    <h1 :class="$style.title">
      {{ $t('timeout') }}
    </h1>
  </Layout>
  <LoadingView v-else />
</template>

<style lang="scss" module>
.title {
  text-align: center;
}
</style>
