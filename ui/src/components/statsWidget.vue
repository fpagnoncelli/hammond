<script>
import axios from 'axios'
import { mapState } from 'pinia'
import { useUtilsStore } from '@state/utils'
import { formatCurrency } from '@utils/currency'
import { dateRangeStart } from '@utils/date-range'

export default {
  props: {
    user: {
      type: Object,
      required: true,
    },
  },
  data() {
    return {
      dateRangeOption: 'past_30_days',
      stats: [],
    }
  },
  computed: {
    ...mapState(useUtilsStore, ['isMobile']),
    dateRangeOptions() {
      return [
        { label: this.$t('thisweek'), value: 'this_week' },
        { label: this.$t('thismonth'), value: 'this_month' },
        { label: this.$t('pastxdays', 30), value: 'past_30_days' },
        { label: this.$t('pastxmonths', 3), value: 'past_3_months' },
        { label: this.$t('thisyear'), value: 'this_year' },
        { label: this.$t('alltime'), value: 'all_time' },
      ]
    },
    summaryObject() {
      if (this.stats == null) {
        return [
          [
            { label: this.$t('totalexpenses'), value: this.formatCurrency(0, this.user.currency) },
            { label: this.$t('fillupcost'), value: `${this.formatCurrency(0, this.user.currency)} (0)` },
            { label: this.$t('otherexpenses'), value: `${this.formatCurrency(0, this.user.currency)} (0)` },
          ],
        ]
      }
      return this.stats.map((x) => [
        { label: this.$t('totalexpenses'), value: this.formatCurrency(x.expenditureTotal, x.currency) },
        {
          label: this.$t('fillupcost'),
          value: `${this.formatCurrency(x.expenditureFillups, x.currency)} (${x.countFillups})`,
        },
        {
          label: this.$t('otherexpenses'),
          value: `${this.formatCurrency(x.expenditureExpenses, x.currency)} (${x.countExpenses})`,
        },
      ])
    },
  },
  watch: {
    dateRangeOption(newOne, old) {
      if (newOne === old) {
        return
      }
      this.getStats()
    },
  },
  mounted() {
    this.getStats()
  },
  methods: {
    formatCurrency(number, currencyCode) {
      return formatCurrency(number, currencyCode || this.user.currency)
    },
    getStats() {
      axios
        .get('/api/me/stats', {
          params: {
            start: dateRangeStart(this.dateRangeOption, { startOfDay: true }),
            end: new Date(),
          },
        })
        .then((data) => {
          this.stats = data.data
        })
    },
  },
}
</script>

<template>
  <div>
    <div class="columns">
      <div class="column" :class="isMobile ? 'has-text-centered' : ''">
        <h1 class="title">{{ $t('statistics') }}</h1>
      </div>
      <div class="column">
        <o-select v-model="dateRangeOption" class="is-pulled-right" size="medium">
          <option v-for="option in dateRangeOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </o-select>
      </div>
    </div>
    <div v-for="(currencyLevel, index) in summaryObject" :key="index" class="level box">
      <div v-for="item in currencyLevel" :key="item.label" class="level-item has-text-centered">
        <div>
          <p class="heading">{{ item.label }}</p>
          <p class="title is-4">{{ item.value }}</p>
        </div>
      </div>
    </div>
  </div>
</template>
