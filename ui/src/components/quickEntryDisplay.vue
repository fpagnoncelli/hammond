<script>
import { h } from 'vue'
import { mapState } from 'pinia'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { parseAndFormatDateTime } from '@utils/format-date'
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
    parseAndFormatDateTime(date) {
      return parseAndFormatDateTime(date)
    },
    onSelect(entry) {
      this.quickEntry = entry
      if (entry) {
        this.showQuickEntry(entry)
      }
    },
    showQuickEntry(entry) {
      openModal({
        component: h('p', { class: 'image' }, [
          h('img', {
            src: `/api/attachments/${entry.attachmentId}/file?access_token=${this.user.token}`,
          }),
        ]),
      })
      this.$emit('update:modelValue', entry)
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
          {{ $t('created') }}: {{ parseAndFormatDateTime(option.createdAt) }}
        </option>
      </o-select>
      <p class="control">
        <o-button v-if="quickEntry" variant="primary" @click="showQuickEntry(quickEntry)">Show</o-button>
      </p>
    </o-field>
  </div>
</template>
