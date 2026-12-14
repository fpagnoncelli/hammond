<script>
import Layout from '@layouts/main.vue'
import { useAuthStore } from '@state/auth'
import { useUsersStore } from '@state/users'

// The server sends the browser here after the identity provider, with a
// one-time code to exchange for a Hammond session.
export default {
  components: { Layout },
  head() {
    return { title: this.$t('menu.login') }
  },
  async mounted() {
    const code = this.$route.query.code
    try {
      if (!code) throw new Error('missing code')
      await useAuthStore().logInWithOidcCode(String(code))
      await useUsersStore().fetchMe()
      this.$router.replace({ name: 'home' })
    } catch (e) {
      this.$router.replace({ name: 'login', query: { oidcError: 'failed' } })
    }
  },
}
</script>

<template>
  <Layout>
    <BaseIcon name="sync" spin />
  </Layout>
</template>
