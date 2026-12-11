<script>
import appConfig from '@src/app.config.json'
import Layout from '@layouts/main.vue'
import { useAuthStore } from '@state/auth'
import { useUsersStore } from '@state/users'

// Error keys the server may put in ?oidcError= after a failed SSO login.
const OIDC_ERRORS = ['invalid_state', 'not_registered', 'disabled', 'email_not_verified', 'failed']

export default {
  components: { Layout },
  data() {
    return {
      username: '',
      password: '',
      authError: null,
      tryingToLogIn: false,
      errorMessage: '',
      // { enabled, providerName, passwordLogin } once loaded.
      oidc: null,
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
    showPasswordLogin() {
      return !this.oidc.enabled || this.oidc.passwordLogin
    },
    oidcError() {
      const key = this.$route.query.oidcError
      if (!key) return ''
      return this.$t('oidcerror.' + (OIDC_ERRORS.includes(key) ? key : 'failed'))
    },
  },
  async created() {
    this.oidc = await useAuthStore().fetchOidcConfig()
  },
  methods: {
    // A full-page navigation: the server redirects to the identity provider.
    logInWithOidc() {
      window.location.assign('/api/auth/oidc/login')
    },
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
    <article v-if="oidcError" class="message is-danger">
      <div class="message-body">{{ oidcError }}</div>
    </article>
    <template v-if="oidc">
      <form v-if="showPasswordLogin" @submit.prevent="tryToLogIn">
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
      <div v-if="oidc.enabled" :class="{ 'mt-5': showPasswordLogin }">
        <o-button variant="primary" :outlined="showPasswordLogin" @click="logInWithOidc">
          {{ $t('loginwith', { provider: oidc.providerName }) }}
        </o-button>
      </div>
    </template>
  </Layout>
</template>
