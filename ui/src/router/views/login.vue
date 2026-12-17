<script>
import Layout from '@layouts/main.vue'
import { useAuthStore } from '@state/auth'
import { useUsersStore } from '@state/users'
import { errorText } from '@utils/error-text'

// Error keys the server may put in ?oidcError= after a failed SSO login.
const OIDC_ERRORS = ['invalid_state', 'not_registered', 'disabled', 'email_not_verified', 'failed']

export default {
  components: { Layout },
  data() {
    return {
      username: '',
      password: '',
      code: '',
      needsCode: false,
      authError: null,
      tryingToLogIn: false,
      errorMessage: '',
      // { enabled, providerName, passwordLogin } once loaded.
      oidc: null,
    }
  },
  head() {
    return { title: this.$t('menu.login') }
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
          code: this.code,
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
          this.tryingToLogIn = false
          if (error.response?.status === 401 && error.response.data?.totpRequired) {
            this.needsCode = true
            return
          }
          this.errorMessage = errorText(error)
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
        <o-field v-if="needsCode" :label="$t('totp.code')" :message="$t('totp.codehint')">
          <o-input v-model="code" name="code" autocomplete="one-time-code" inputmode="numeric" autofocus />
        </o-field>
        <o-button type="submit" :disabled="tryingToLogIn" variant="primary">
          <BaseIcon v-if="tryingToLogIn" name="sync" spin />
          <span v-else>
            {{ $t('login') }}
          </span>
        </o-button>
        <p v-if="authError">{{ $t('loginerror', { msg: errorMessage }) }}</p>
        <p v-if="oidc.passwordReset" class="mt-3">
          <RouterLink to="/reset-password">{{ $t('reset.forgot') }}</RouterLink>
        </p>
      </form>
      <div v-if="oidc.enabled" :class="{ 'mt-5': showPasswordLogin }">
        <o-button variant="primary" :outlined="showPasswordLogin" @click="logInWithOidc">
          {{ $t('loginwith', { provider: oidc.providerName }) }}
        </o-button>
      </div>
    </template>
  </Layout>
</template>
