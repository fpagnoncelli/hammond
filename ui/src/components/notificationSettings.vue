<script>
import axios from 'axios'
import { toastError, toastSuccess } from '@utils/notify'
import { pushState, turnPushOff, turnPushOn } from '@utils/push'

// How to receive the reminders. Email and ntfy are there when the server has them.
export default {
  props: {
    me: {
      type: Object,
      required: true,
    },
  },
  data() {
    return {
      settings: null,
      push: 'unsupported',
      working: false,
    }
  },
  computed: {
    hasChannels() {
      return this.settings.emailAvailable || !!this.settings.ntfyUrl
    },
  },
  async mounted() {
    axios
      .get('/api/me/notifications')
      .then((response) => {
        this.settings = response.data
      })
      .catch((err) => console.log(err))
    this.push = await pushState()
  },
  methods: {
    async togglePush() {
      this.working = true
      try {
        await (this.push === 'on' ? turnPushOff() : turnPushOn(this.settings.pushKey))
      } catch (ex) {
        // The push service of the browser may be off or not reachable.
        toastError(ex.response ? ex : this.$t('notifications.pushfailed'))
      } finally {
        this.push = await pushState()
        this.working = false
      }
    },
    async save(test) {
      this.working = true
      try {
        const { email, ntfyTopic } = this.settings
        await axios.put('/api/me/notifications', { email, ntfyTopic: ntfyTopic.trim(), language: this.$i18n.locale })
        if (test) await axios.post('/api/me/notifications/test')
        toastSuccess(this.$t(test ? 'notifications.sent' : 'settingssaved'))
      } catch (ex) {
        toastError(ex)
      } finally {
        this.working = false
      }
    },
  },
}
</script>

<template>
  <form v-if="settings" class="box" @submit.prevent="save(false)">
    <h1 class="subtitle">{{ $t('notifications.title') }}</h1>
    <o-field v-if="push === 'on' || push === 'off'">
      <o-button :variant="push === 'on' ? '' : 'primary'" :disabled="working" expanded @click="togglePush">
        {{ $t(push === 'on' ? 'notifications.pushoff' : 'notifications.pushon') }}
      </o-button>
    </o-field>
    <p v-else class="help mb-4">{{ $t(`notifications.${push}`) }}</p>
    <o-field v-if="settings.emailAvailable">
      <o-checkbox v-model="settings.email">{{ $t('notifications.email', [me.email]) }}</o-checkbox>
    </o-field>
    <o-field
      v-if="settings.ntfyUrl"
      :label="$t('notifications.ntfytopic')"
      :message="$t('notifications.ntfyhint', [settings.ntfyUrl])"
    >
      <o-input v-model="settings.ntfyTopic" maxlength="64" pattern="\s*[\-_A-Za-z0-9]*\s*" :has-counter="false" expanded />
    </o-field>
    <div class="buttons">
      <o-button v-if="hasChannels" type="submit" variant="primary" :disabled="working">{{ $t('save') }}</o-button>
      <o-button :disabled="working || !(push === 'on' || settings.email || settings.ntfyTopic)" @click="save(true)">
        {{ $t(hasChannels ? 'notifications.test' : 'notifications.testonly') }}
      </o-button>
    </div>
  </form>
</template>
