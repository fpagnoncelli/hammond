<script>
import axios from 'axios'
import { Line as LineChart } from 'vue-chartjs'
import {
  Chart as ChartJS,
  CategoryScale,
  Colors,
  Filler,
  Legend,
  LinearScale,
  LineElement,
  PointElement,
  Tooltip,
} from 'chart.js'
import { formatDate } from '@utils/format-date'
import { byTank, mileageUnit } from '@utils/mileage'
import { isDark } from '@utils/theme'

ChartJS.register(CategoryScale, Colors, Filler, Legend, LinearScale, LineElement, PointElement, Tooltip)


export default {
  components: { LineChart },
  props: {
    vehicle: { type: Object, required: true },
    since: { type: Date, default: null },
    user: { type: Object, required: true },
    mileageOption: { type: String, default: 'litre_100km' },
    height: { type: Number, default: 400 },
  },
  data() {
    return {
      chartData: [],
    }
  },
  computed: {
    data() {
      return {
        labels: this.chartData.map((x) => formatDate(x.date)),
        datasets: byTank(
          this.vehicle,
          this.chartData.filter((x) => x.mileage)
        ).map(({ name, entries }) => ({
          stepped: true,
          label: `${name || this.$t('consumption')} (${mileageUnit(this.mileageOption, entries[0]?.fuelUnitDetail.key)})`,
          fill: true,
          spanGaps: true,
          data: this.chartData.map((x) => (entries.includes(x) ? x.mileage : null)),
        })),
      }
    },
    options() {
      const text = isDark.value ? '#c3c9d5' : '#666'
      const grid = isDark.value ? 'rgb(255 255 255 / 12%)' : 'rgb(0 0 0 / 10%)'
      const axis = { ticks: { color: text }, grid: { color: grid } }
      return {
        maintainAspectRatio: false,
        scales: { x: axis, y: axis },
        plugins: { legend: { labels: { color: text } } },
      }
    },
  },
  watch: {
    since(newOne, old) {
      if (newOne?.getTime() === old?.getTime()) {
        return
      }
      this.fetchMileage()
    },
    mileageOption() {
      this.fetchMileage()
    },
  },
  mounted() {
    this.fetchMileage()
  },
  methods: {
    fetchMileage() {
      axios
        .get(`/api/vehicles/${this.vehicle.id}/mileage`, {
          params: {
            since: this.since,
            mileageOption: this.mileageOption,
          },
        })
        .then((response) => {
          // Oldest first.
          this.chartData = response.data.reverse()
        })
        .catch((err) => console.log(err))
    },
  },
}
</script>

<template>
  <div :style="{ position: 'relative', height: `${height}px` }">
    <LineChart :data="data" :options="options" />
  </div>
</template>
