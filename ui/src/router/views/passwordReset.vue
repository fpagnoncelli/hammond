<script>
import axios from 'axios'
import Layout from '@layouts/main.vue'
import { toastError } from '@utils/notify'

// Asks for the reset link by email, or, with ?token= from that link, sets the new password.
export default {
  components: { Layout },
  data() {
    return {
      token: this.$route.query.token || '',
      email: '',
      password: '',
      again: '',
      sent: false,
      done: false,
      busy: false,
    }
  },
  head() {
    return { title: this.$t('reset.title') }
  },
  methods: {
    request() {
      this.busy = true
      axios
        .post('/api/auth/forgot', { email: this.email })
        .then(() => {
          this.sent = true
        })
        .catch(toastError)
        .finally(() => {
          this.busy = false
        })
    },
    reset() {
      if (this.password !== this.again) return
      this.busy = true
      axios
        .post('/api/auth/reset', { token: this.token, password: this.password })
        .then(() => {
          this.done = true
        })
        .catch(toastError)
        .finally(() => {
          this.busy = false
        })
    },
  },
}
</script>

<template>
  <Layout>
    <div class="box" style="max-width: 480px">
      <h1 class="title">{{ $t('reset.title') }}</h1>
      <template v-if="token">
        <p v-if="done">
          {{ $t('reset.done') }} <RouterLink to="/login">{{ $t('login') }}</RouterLink>
        </p>
        <form v-else @submit.prevent="reset">
          <o-field :label="$t('newpassword')">
            <o-input v-model="password" type="password" autocomplete="new-password" minlength="8" required />
          </o-field>
          <o-field
            :label="$t('repeatnewpassword')"
            :variant="again && password !== again ? 'danger' : ''"
            :message="again && password !== again ? $t('passworddontmatch') : ''"
          >
            <o-input v-model="again" type="password" autocomplete="new-password" required />
          </o-field>
          <o-button type="submit" variant="primary" :disabled="busy">{{ $t('reset.save') }}</o-button>
        </form>
      </template>
      <template v-else>
        <p v-if="sent">{{ $t('reset.sent') }}</p>
        <form v-else @submit.prevent="request">
          <p class="mb-3">{{ $t('reset.intro') }}</p>
          <o-field :label="$t('email')">
            <o-input v-model="email" type="email" autocomplete="email" required />
          </o-field>
          <o-button type="submit" variant="primary" :disabled="busy">{{ $t('reset.send') }}</o-button>
        </form>
      </template>
    </div>
  </Layout>
</template>
