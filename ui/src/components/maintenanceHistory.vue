<script>
import { maintenanceCategories } from '@utils/categories'
import { formatCurrency } from '@utils/currency'
import { formatDate } from '@utils/format-date'

export default {
  props: {
    expenses: { type: Array, required: true },
    me: { type: Object, required: true },
    vehicle: { type: Object, default: null },
  },
  computed: {
    rows() {
      return this.expenses
        .filter((e) => maintenanceCategories.includes(e.category))
        .sort((a, b) => b.date.localeCompare(a.date))
    },
  },
  methods: { formatCurrency, formatDate },
}
</script>

<template>
  <div v-if="rows.length" class="box">
    <h1 class="title is-4">{{ $t('maintenance.title') }}</h1>
    <div class="table-container">
      <table class="table is-fullwidth is-striped">
        <tbody>
          <tr v-for="row in rows" :key="row.id">
            <td>{{ formatDate(row.date) }}</td>
            <td>
              <span class="tag">{{ $t('categories.' + row.category) }}</span>
            </td>
            <td>{{ row.expenseType }}</td>
            <td class="has-text-right">
              {{ row.odoReading ? `${row.odoReading} ${(vehicle?.usesHours ? $t('hourshort') : $t('unit.short.' + me.distanceUnitDetail.key))}` : '' }}
            </td>
            <td class="has-text-right">{{ formatCurrency(row.amount, row.currency) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
