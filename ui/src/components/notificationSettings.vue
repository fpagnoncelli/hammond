<script>
import axios from 'axios'
import { toastError, toastSuccess } from '@utils/notify'

// How to receive the reminders, when the server can send them.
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
      working: false,
    }
  },
  computed: {
    available() {
      return this.settings && (this.settings.emailAvailable || this.settings.ntfyUrl)
    },
  },
  mounted() {
    axios
      .get('/api/me/notifications')
      .then((response) => {
        this.settings = response.data
      })
      .catch((err) => console.log(err))
  },
  methods: {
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
  <form v-if="available" class="box" @submit.prevent="save(false)">
    <h1 class="subtitle">{{ $t('notifications.title') }}</h1>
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
      <o-button type="submit" variant="primary" :disabled="working">{{ $t('save') }}</o-button>
      <o-button :disabled="working || !(settings.email || settings.ntfyTopic)" @click="save(true)">
        {{ $t('notifications.test') }}
      </o-button>
    </div>
  </form>
</template>
