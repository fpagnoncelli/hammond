<script>
import { mapActions, mapState } from 'pinia'
import { useAuthStore } from '@state/auth'
import { useOfflineStore } from '@state/offline'

export default {
  computed: {
    ...mapState(useAuthStore, ['loggedIn']),
    ...mapState(useOfflineStore, ['online', 'sending', 'waiting', 'refused']),
  },
  methods: {
    ...mapActions(useOfflineStore, ['sync', 'discard']),
  },
}
</script>

<template>
  <div v-if="loggedIn" class="container px-4" role="status">
    <div v-if="!online || waiting.length" class="notification is-block is-warning is-light mb-3">
      <p v-if="!online">
        <strong>{{ $t('offline.title') }}</strong> {{ $t('offline.desc') }}
      </p>
      <p v-if="waiting.length">
        {{ $t('offline.waiting', waiting.length) }}
        <o-button size="small" :disabled="sending" @click="sync">{{ $t('offline.sendnow') }}</o-button>
      </p>
    </div>
    <div v-for="entry in refused" :key="entry.id" class="notification is-block is-danger is-light mb-3">
      {{ $t('offline.refused', { amount: entry.data.totalAmount ?? entry.data.amount, reason: entry.error }) }}
      <o-button size="small" @click="discard(entry.id)">{{ $t('offline.discard') }}</o-button>
    </div>
  </div>
</template>
