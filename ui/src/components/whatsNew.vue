<script>
// Shown once per device after an update, for versions listed in `notes`.
const notes = {
  '1.8': ['defaultvehicle', 'reminder', 'categories', 'sharing'],
}
const seenKey = 'hammond-whatsnew'

export default {
  data() {
    const version = (import.meta.env.VITE_APP_VERSION || '').split('.').slice(0, 2).join('.')
    return {
      version,
      open: !!notes[version] && localStorage.getItem(seenKey) !== version,
    }
  },
  computed: {
    items() {
      return notes[this.version] || []
    },
  },
  methods: {
    close() {
      localStorage.setItem(seenKey, this.version)
      this.open = false
    },
  },
}
</script>

<template>
  <o-modal :active="open" :cancelable="['escape', 'x', 'outside']" @close="close">
    <div class="box">
      <h1 class="title is-4">{{ $t('whatsnew.title', { version }) }}</h1>
      <ul>
        <li v-for="item in items" :key="item" class="mb-2">{{ $t('whatsnew.' + version.replace('.', '_') + '.' + item) }}</li>
      </ul>
      <o-button class="mt-4" variant="primary" @click="close">{{ $t('whatsnew.ok') }}</o-button>
    </div>
  </o-modal>
</template>
