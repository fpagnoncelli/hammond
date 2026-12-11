<script>
import appConfig from '@src/app.config.json'
import Layout from '@layouts/main.vue'
import { useAuthStore } from '@state/auth'
import { useUsersStore } from '@state/users'

export default {
  components: { Layout },
  data() {
    return {
      username: '',
      password: '',
      authError: null,
      tryingToLogIn: false,
      errorMessage: '',
    }
  },
  head: {
    title: 'Log in',
    meta: [{ name: 'description', content: `Log in to ${appConfig.title}` }],
  },
  computed: {
    placeholders() {
      return import.meta.env.PROD
        ? {}
        : {
            username: this.$t('enterusername'),
            password: this.$t('enterpassword'),
          }
    },
  },
  methods: {
    // Try to log the user in with the username
    // and password they provided.
    tryToLogIn() {
      this.tryingToLogIn = true
      this.errorMessage = ''
      // Reset the authError if it existed.
      this.authError = null
      return useAuthStore()
        .logIn({
          username: this.username,
          password: this.password,
        })
        .then(() => {
          this.tryingToLogIn = false
          // Redirect to the originally requested page, or to the home page.
          useUsersStore()
            .fetchMe()
            .then(() => {
              this.$router.push(this.$route.query.redirectFrom || { name: 'home' })
            })
        })
        .catch((error) => {
          if (error.response?.data?.errors?.login) {
            this.errorMessage = error.response.data.errors.login
          }
          this.tryingToLogIn = false
          this.authError = error
        })
    },
  },
}
</script>

<template>
  <Layout>
    <form @submit.prevent="tryToLogIn">
      <o-field :label="$t('email')">
        <o-input v-model="username" name="username" type="email" :placeholder="placeholders.username" />
      </o-field>
      <o-field :label="$t('password')">
        <o-input v-model="password" name="password" type="password" :placeholder="placeholders.password" />
      </o-field>
      <o-button type="submit" :disabled="tryingToLogIn" variant="primary">
        <BaseIcon v-if="tryingToLogIn" name="sync" spin />
        <span v-else>
          {{ $t('login') }}
        </span>
      </o-button>
      <p v-if="authError">{{ $t('loginerror', { msg: errorMessage }) }}</p>
    </form>
  </Layout>
</template>
