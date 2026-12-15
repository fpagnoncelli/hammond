<script>
import { Bar as BarChart, Line as LineChart } from "vue-chartjs";
import {
  Chart as ChartJS,
  BarElement,
  CategoryScale,
  Legend,
  LinearScale,
  LineElement,
  PointElement,
  Tooltip,
} from "chart.js";
import { monthlySpend, unitPrices } from "@utils/charts";
import { formatDate } from "@utils/format-date";
import { isDark } from "@utils/theme";

ChartJS.register(
  BarElement,
  CategoryScale,
  Legend,
  LinearScale,
  LineElement,
  PointElement,
  Tooltip,
);

// Spending month by month, and the price paid per unit of fuel over time.
export default {
  components: { BarChart, LineChart },
  props: {
    vehicle: { type: Object, required: true },
    fillups: { type: Array, required: true },
    expenses: { type: Array, required: true },
    since: { type: Date, default: null },
  },
  computed: {
    recent() {
      const after = (entry) =>
        !this.since || new Date(entry.date) >= this.since;
      return {
        fillups: this.fillups.filter(after),
        expenses: this.expenses.filter(after),
      };
    },
    spend() {
      return monthlySpend(this.recent.fillups, this.recent.expenses);
    },
    spendData() {
      const label = (month) =>
        new Date(`${month}-01T12:00:00`).toLocaleDateString(this.$i18n.locale, {
          month: "short",
          year: "2-digit",
        });
      return {
        labels: this.spend.months.map((m) => label(m.month)),
        datasets: [
          {
            label: this.$t("charts.fuel"),
            data: this.spend.months.map((m) => m.fuel),
            backgroundColor: "#7e5bef",
          },
          {
            label: this.$t("charts.other"),
            data: this.spend.months.map((m) => m.other),
            backgroundColor: "#f5a524",
          },
        ],
      };
    },
    prices() {
      return unitPrices(this.vehicle, this.recent.fillups);
    },
    priceData() {
      const dates = [
        ...new Set(this.prices.flatMap((s) => s.points.map((p) => p.date))),
      ].sort((a, b) => new Date(a) - new Date(b));
      const colors = ["#7e5bef", "#f5a524", "#17c964", "#f31260"];
      return {
        labels: dates.map((d) => formatDate(d)),
        datasets: this.prices.map((series, i) => {
          const byDate = new Map(series.points.map((p) => [p.date, p.price]));
          return {
            label: series.name || this.$t("charts.price"),
            data: dates.map((d) => byDate.get(d) ?? null),
            spanGaps: true,
            borderColor: colors[i % colors.length],
            backgroundColor: colors[i % colors.length],
          };
        }),
      };
    },
    options() {
      const text = isDark.value ? "#c3c9d5" : "#666";
      const grid = isDark.value ? "rgb(255 255 255 / 12%)" : "rgb(0 0 0 / 10%)";
      const axis = { ticks: { color: text }, grid: { color: grid } };
      return {
        maintainAspectRatio: false,
        scales: { x: axis, y: axis },
        plugins: { legend: { labels: { color: text } } },
      };
    },
    stacked() {
      const { x, y } = this.options.scales;
      return {
        ...this.options,
        scales: { x: { ...x, stacked: true }, y: { ...y, stacked: true } },
      };
    },
  },
};
</script>

<template>
  <div v-if="spend.months.length" class="columns">
    <div class="column">
      <h2 class="subtitle">{{ $t("charts.monthly", [spend.currency]) }}</h2>
      <div style="height: 300px">
        <BarChart :data="spendData" :options="stacked" />
      </div>
    </div>
    <div v-if="prices.length" class="column">
      <h2 class="subtitle">{{ $t("charts.prices") }}</h2>
      <div style="height: 300px">
        <LineChart :data="priceData" :options="options" />
      </div>
    </div>
  </div>
</template>
