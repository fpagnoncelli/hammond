<script>
import { ownershipCost, yearlyCosts } from '@utils/costs'
import { formatCurrency } from '@utils/currency'

export default {
  props: {
    fillups: {
      type: Array,
      required: true,
    },
    expenses: {
      type: Array,
      required: true,
    },
    me: {
      type: Object,
      required: true,
    },
    readings: {
      type: Array,
      default: () => [],
    },
    vehicle: {
      type: Object,
      default: () => ({}),
    },
  },
  data() {
    return { selected: 0 }
  },
  computed: {
    rows() {
      return yearlyCosts(this.fillups, this.expenses, this.me.distanceUnit, this.readings)
    },
    ownership() {
      return ownershipCost(this.vehicle, this.fillups, this.expenses, this.me.distanceUnit, this.readings)
    },
    detail() {
      return this.rows[this.selected] || this.rows[0]
    },
    distanceUnit() {
      return this.vehicle?.usesHours ? this.$t('hourshort') : this.$t('unit.short.' + this.me.distanceUnitDetail.key)
    },
  },
  methods: {
    formatCurrency,
    // Expenses with a category are grouped under its name ("#service").
    itemName({ kind, name }) {
      if (kind === 'fuel') return `${this.$t('costs.fuel')} ${name}`
      if (name.startsWith('#')) return this.$t('categories.' + name.slice(1))
      return name || this.$t('otherexpenses')
    },
    name({ year, currency }) {
      const label = year ?? this.$t('alltime')
      return this.rows.filter((row) => row.year === year).length > 1 ? `${label} (${currency})` : label
    },
    distance(value) {
      return value ? `${Math.round(value).toLocaleString()} ${this.distanceUnit}` : '-'
    },
    perDistance(value, currency) {
      return value == null ? '-' : formatCurrency(value, currency, 3)
    },
    share(amount) {
      return this.detail.total ? `${Math.round((amount / this.detail.total) * 100)}%` : '-'
    },
    // Against the year before, if there is one.
    change({ year, currency, perDistance }) {
      const before = this.rows.find((row) => year && row.year === year - 1 && row.currency === currency)
      if (perDistance == null || !before?.perDistance) return ''
      const percent = Math.round((perDistance / before.perDistance - 1) * 100)
      return `${percent > 0 ? '+' : ''}${percent}%`
    },
  },
}
</script>

<template>
  <div v-if="rows.length" class="box">
    <h1 class="title is-4">{{ $t('costs.title') }}</h1>
    <div class="table-container">
      <table class="table is-fullwidth">
        <thead>
          <tr>
            <th>{{ $t('costs.year') }}</th>
            <th class="has-text-right">{{ $t('costs.distance') }}</th>
            <th class="has-text-right is-hidden-mobile">{{ $t('costs.fuel') }}</th>
            <th class="has-text-right is-hidden-mobile">{{ $t('otherexpenses') }}</th>
            <th class="has-text-right">{{ $t('total') }}</th>
            <th class="has-text-right">{{ $t('costs.per', [distanceUnit]) }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in rows" :key="`${row.year} ${row.currency}`" :class="{ 'has-text-weight-bold': !row.year }">
            <td>{{ name(row) }}</td>
            <td class="has-text-right">{{ distance(row.distance) }}</td>
            <td class="has-text-right is-hidden-mobile">{{ formatCurrency(row.fuel, row.currency) }}</td>
            <td class="has-text-right is-hidden-mobile">{{ formatCurrency(row.other, row.currency) }}</td>
            <td class="has-text-right">{{ formatCurrency(row.total, row.currency) }}</td>
            <td class="has-text-right">
              <span class="has-text-grey is-size-7 mr-1" :title="$t('costs.change')">{{ change(row) }}</span>
              {{ perDistance(row.perDistance, row.currency) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="is-flex is-align-items-center is-justify-content-space-between mb-3">
      <h2 class="title is-5 mb-0">{{ $t('costs.detail') }}</h2>
      <o-select v-if="rows.length > 1" v-model.number="selected" :aria-label="$t('costs.year')">
        <option v-for="(row, i) in rows" :key="i" :value="i">{{ name(row) }}</option>
      </o-select>
    </div>
    <div class="table-container">
      <table class="table is-fullwidth">
        <tbody>
          <tr v-for="item in detail.items" :key="`${item.kind} ${item.name}`">
            <td>{{ itemName(item) }}</td>
            <td class="has-text-right">{{ formatCurrency(item.amount, detail.currency) }}</td>
            <td class="has-text-right">{{ share(item.amount) }}</td>
            <td class="has-text-right">
              {{ perDistance(detail.perDistance && item.amount / detail.distance, detail.currency) }}
              <template v-if="detail.perDistance">/ {{ distanceUnit }}</template>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <template v-if="ownership">
      <h2 class="subtitle is-6 mt-4 mb-2">{{ $t('ownership.title') }}</h2>
      <table class="table is-fullwidth">
        <tbody>
          <tr>
            <td>{{ $t(vehicle.salePrice ? 'ownership.depreciation' : 'ownership.purchase') }}</td>
            <td class="has-text-right">{{ formatCurrency(ownership.depreciation, ownership.currency || me.currency) }}</td>
          </tr>
          <tr>
            <td>{{ $t('ownership.running') }}</td>
            <td class="has-text-right">{{ formatCurrency(ownership.running, ownership.currency || me.currency) }}</td>
          </tr>
          <tr>
            <th>{{ $t('ownership.total') }}</th>
            <th class="has-text-right">
              {{ formatCurrency(ownership.total, ownership.currency || me.currency) }}
              <template v-if="ownership.perDistance != null">
                · {{ perDistance(ownership.perDistance, ownership.currency || me.currency) }} / {{ distanceUnit }}
              </template>
            </th>
          </tr>
        </tbody>
      </table>
    </template>
  </div>
</template>

<style scoped>
.has-text-right {
  white-space: nowrap;
}

.table th,
.table td {
  padding-inline: 0.45em;
}
</style>
