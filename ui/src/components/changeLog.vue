<script>
import axios from 'axios'
import { formatDateTime } from '@utils/format-date'

// Who changed what on a vehicle, newest first.
export default {
  props: {
    vehicleId: { type: String, required: true },
  },
  data() {
    return { changes: [], open: false, all: false }
  },
  computed: {
    shown() {
      return this.all ? this.changes : this.changes.slice(0, 10)
    },
  },
  methods: {
    formatDateTime,
    load() {
      this.open = !this.open
      if (!this.open) return
      axios
        .get(`/api/vehicles/${this.vehicleId}/changes`)
        .then(({ data }) => {
          this.changes = data || []
        })
        .catch((err) => console.log(err))
    },
    what(entity) {
      const key = `changes.entity.${entity}`
      return this.$te(key) ? this.$t(key) : entity
    },
  },
}
</script>

<template>
  <div class="box">
    <a class="title is-5" role="button" @click="load">{{ $t('changes.title') }} {{ open ? '▾' : '▸' }}</a>
    <template v-if="open">
      <p v-if="!changes.length" class="mt-3">{{ $t('changes.none') }}</p>
      <table v-else class="table is-fullwidth mt-3">
        <tbody>
          <tr v-for="c in shown" :key="c.id">
            <td>{{ formatDateTime(c.createdAt) }}</td>
            <td>{{ $t('changes.' + c.action, { user: c.userName, what: what(c.entity) }) }}</td>
          </tr>
        </tbody>
      </table>
      <o-button v-if="!all && changes.length > 10" size="small" @click="all = true">{{ $t('changes.more') }}</o-button>
    </template>
  </div>
</template>
