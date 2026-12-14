<script>
import { h } from 'vue'
import { mapState } from 'pinia'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { formatDateTime } from '@utils/format-date'
import { openModal } from '@utils/notify'

// Lets the user pick an unprocessed quick entry and shows its photo.
// v-model is the selected quick entry.
export default {
  props: {
    user: {
      type: Object,
      required: true,
    },
    modelValue: {
      type: Object,
      default: null,
    },
  },
  emits: ['update:modelValue'],
  data() {
    return {
      quickEntry: this.modelValue,
    }
  },
  computed: {
    ...mapState(useUtilsStore, ['isMobile']),
    ...mapState(useVehiclesStore, ['unprocessedQuickEntries', 'processedQuickEntries']),
  },
  watch: {
    modelValue(value) {
      this.quickEntry = value
    },
  },
  methods: {
    formatDateTime,
    onSelect(entry) {
      this.quickEntry = entry
      this.$emit('update:modelValue', entry)
    },
    imageUrl(entry) {
      return `/api/attachments/${entry.attachmentId}/file?access_token=${this.user.token}`
    },
    showQuickEntry(entry) {
      openModal({
        component: h('p', { class: 'image' }, [
          h('img', { src: this.imageUrl(entry) }),
        ]),
      })
    },
  },
}
</script>

<template>
  <div class="level">
    <o-field class="level-right">
      <o-select
        v-if="unprocessedQuickEntries.length"
        :model-value="quickEntry ?? undefined"
        :placeholder="$t('referquickentry')"
        expanded
        @update:model-value="onSelect"
      >
        <option v-for="option in unprocessedQuickEntries" :key="option.id" :value="option">
          {{ $t('created') }}: {{ formatDateTime(option.createdAt) }}
        </option>
      </o-select>
    </o-field>
  </div>
  <!-- In a corner, to stay in view while filling in the form. -->
  <div v-if="quickEntry" class="quick-entry">
    <img :src="imageUrl(quickEntry)" :alt="$t('quickentry', 1)" @click="showQuickEntry(quickEntry)" />
    <p v-if="quickEntry.comments">{{ quickEntry.comments }}</p>
  </div>
</template>

<style scoped>
.quick-entry {
  position: fixed;
  right: 1rem;
  bottom: 1rem;
  z-index: 5;
  max-width: 35vw;
  padding: 0.5rem;
  border-radius: var(--bulma-radius);
  background: var(--bulma-scheme-main);
  box-shadow: var(--bulma-shadow);
}

.quick-entry img {
  display: block;
  max-height: 14rem;
  cursor: zoom-in;
}
</style>
