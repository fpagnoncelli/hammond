<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import MaintenanceHistory from '@components/maintenanceHistory.vue'
import YearlyCosts from '@components/yearlyCosts.vue'
import { useUsersStore } from '@state/users'
import { formatCurrency } from '@utils/currency'
import { dateRangeStart } from '@utils/date-range'
import { formatDate } from '@utils/format-date'

// A page for printing or saving as PDF: vehicle data, costs and maintenance of a period.
export default {
  components: { Layout, MaintenanceHistory, YearlyCosts },
  props: {
    vehicle: { type: Object, required: true },
  },
  data() {
    return {
      since: this.$route.query.since || 'all_time',
      fillups: [],
      expenses: [],
      readings: [],
    }
  },
  head() {
    return { title: `${this.vehicle.nickname} - ${this.$t('sheet.title')}` }
  },
  computed: {
    ...mapState(useUsersStore, ['me']),
    start() {
      return dateRangeStart(this.since)
    },
    periodFillups() {
      return this.fillups.filter(this.inRange)
    },
    periodExpenses() {
      return this.expenses.filter(this.inRange)
    },
    periodReadings() {
      return this.readings.filter(this.inRange)
    },
    details() {
      const v = this.vehicle
      return [
        [this.$t('registration'), v.registration],
        [this.$t('make'), v.make],
        [this.$t('model'), v.model],
        [this.$t('yearmanufacture'), v.yearOfManufacture],
        ['VIN', v.vin],
      ].filter(([, value]) => value)
    },
  },
  mounted() {
    const base = `/api/vehicles/${this.vehicle.id}`
    Promise.all([axios.get(`${base}/fillups`), axios.get(`${base}/expenses`), axios.get(`${base}/odoReadings`)])
      .then(([f, e, r]) => {
        this.fillups = f.data || []
        this.expenses = e.data || []
        this.readings = r.data || []
      })
      .catch((err) => console.log(err))
  },
  methods: {
    formatCurrency,
    formatDate,
    inRange(entry) {
      return new Date(entry.date) >= this.start
    },
    print() {
      window.print()
    },
  },
}
</script>

<template>
  <Layout>
    <div class="level no-print">
      <div class="level-left">
        <RouterLink :to="`/vehicles/${vehicle.id}`">← {{ vehicle.nickname }}</RouterLink>
      </div>
      <div class="level-right">
        <o-select v-model="since" class="mr-2">
          <option value="this_year">{{ $t('thisyear') }}</option>
          <option value="past_3_months">{{ $t('pastxmonths', 3) }}</option>
          <option value="all_time">{{ $t('alltime') }}</option>
        </o-select>
        <o-button variant="primary" @click="print">{{ $t('sheet.print') }}</o-button>
      </div>
    </div>
    <div class="box">
      <h1 class="title">{{ vehicle.nickname }}</h1>
      <p class="subtitle is-6">
        {{ $t('sheet.period') }}:
        {{ since === 'all_time' ? $t('alltime') : `${formatDate(start)} - ${formatDate(new Date())}` }}
      </p>
      <table class="table">
        <tbody>
          <tr v-for="[label, value] in details" :key="label">
            <th>{{ label }}</th>
            <td>{{ value }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <YearlyCosts
      :fillups="periodFillups"
      :expenses="periodExpenses"
      :me="me"
      :readings="periodReadings"
      :vehicle="since === 'all_time' ? vehicle : {}"
    />
    <MaintenanceHistory :expenses="periodExpenses" :me="me" :vehicle="vehicle" />
    <div v-if="periodExpenses.length" class="box">
      <h1 class="title is-4">{{ $t('expenses') }}</h1>
      <table class="table is-fullwidth is-striped">
        <tbody>
          <tr v-for="e in periodExpenses" :key="e.id">
            <td>{{ formatDate(e.date) }}</td>
            <td>{{ e.category ? $t('categories.' + e.category) : '' }}</td>
            <td>{{ e.expenseType }}</td>
            <td class="has-text-right">{{ formatCurrency(e.amount, e.currency) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </Layout>
</template>
