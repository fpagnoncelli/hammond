<script>
import axios from 'axios'
import { renderSVG } from 'uqr'
import { useUsersStore } from '@state/users'
import { toastError, toastSuccess } from '@utils/notify'

// Two-step login with an authenticator app: setup with a QR code, recovery codes, turning it off.
export default {
  props: {
    me: { type: Object, required: true },
  },
  data() {
    return { setup: null, code: '', password: '', recoveryCodes: [], busy: false }
  },
  computed: {
    qr() {
      return this.setup ? renderSVG(this.setup.uri) : ''
    },
  },
  methods: {
    start() {
      axios
        .post('/api/me/totp/setup')
        .then(({ data }) => {
          this.setup = data
          this.code = ''
        })
        .catch(toastError)
    },
    send(path, data, done) {
      this.busy = true
      axios
        .post(path, { code: this.code.trim(), ...data })
        .then(({ data }) => {
          this.code = ''
          done(data)
          return useUsersStore().fetchMe()
        })
        .catch(toastError)
        .finally(() => {
          this.busy = false
        })
    },
    enable() {
      this.send('/api/me/totp/enable', { password: this.password }, (data) => {
        this.setup = null
        this.password = ''
        this.recoveryCodes = data.recoveryCodes
        toastSuccess(this.$t('totp.enabled'))
      })
    },
    disable() {
      this.send('/api/me/totp/disable', {}, () => {
        this.recoveryCodes = []
        toastSuccess(this.$t('totp.disabled'))
      })
    },
  },
}
</script>

<template>
  <div v-if="!me.managedBy" class="box">
    <h1 class="subtitle">{{ $t('totp.title') }}</h1>
    <p class="mb-3">{{ $t(me.totpEnabled ? 'totp.on' : 'totp.intro') }}</p>
    <div v-if="recoveryCodes.length" class="notification is-warning is-light">
      <p class="mb-2">{{ $t('totp.recoveryhint') }}</p>
      <code v-for="c in recoveryCodes" :key="c" class="mr-3">{{ c }}</code>
    </div>
    <template v-if="me.totpEnabled">
      <o-field :label="$t('totp.code')" grouped>
        <o-input v-model="code" inputmode="numeric" autocomplete="one-time-code" />
        <o-button variant="danger" outlined :disabled="busy || !code" @click="disable">{{
          $t('totp.disable')
        }}</o-button>
      </o-field>
    </template>
    <template v-else-if="setup">
      <p class="mb-2">{{ $t('totp.scan') }}</p>
      <!-- eslint-disable-next-line vue/no-v-html -- an SVG generated locally from our own URI -->
      <div class="qr mb-2" v-html="qr"></div>
      <p class="mb-3">
        <small
          >{{ $t('totp.manual') }} <code>{{ setup.secret }}</code></small
        >
      </p>
      <o-field :label="$t('password')">
        <o-input v-model="password" type="password" password-reveal autocomplete="current-password" />
      </o-field>
      <o-field :label="$t('totp.code')" grouped>
        <o-input v-model="code" inputmode="numeric" autocomplete="one-time-code" />
        <o-button variant="primary" :disabled="busy || !code || !password" @click="enable">{{
          $t('totp.enable')
        }}</o-button>
      </o-field>
    </template>
    <o-button v-else variant="primary" outlined @click="start">{{ $t('totp.start') }}</o-button>
  </div>
</template>

<style scoped>
.qr {
  width: 180px;
  background: white;
  padding: 8px;
}
</style>
