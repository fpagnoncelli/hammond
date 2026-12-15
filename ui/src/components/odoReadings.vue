<script>
import axios from "axios";
import { toastError } from "@utils/notify";

// Odometer readings taken without a fillup, e.g. to keep reminders by distance up to date.
export default {
  props: {
    vehicleId: {
      type: String,
      required: true,
    },
    me: {
      type: Object,
      required: true,
    },
  },
  emits: ["changed"],
  data() {
    return {
      readings: [],
      date: new Date().toISOString().slice(0, 10),
      odoReading: null,
      comments: "",
      working: false,
    };
  },
  computed: {
    unit() {
      return this.$t("unit.short." + this.me.distanceUnitDetail.key);
    },
  },
  mounted() {
    this.load();
  },
  methods: {
    url(id = "") {
      return `/api/vehicles/${this.vehicleId}/odoReadings${id && "/" + id}`;
    },
    load() {
      axios
        .get(this.url())
        .then((response) => {
          this.readings = response.data;
          this.$emit("changed", this.readings);
        })
        .catch((err) => console.log(err));
    },
    async add() {
      this.working = true;
      try {
        await axios.post(this.url(), {
          date: this.date,
          odoReading: this.odoReading,
          comments: this.comments.trim(),
        });
        this.odoReading = null;
        this.comments = "";
        this.load();
      } catch (ex) {
        toastError(ex);
      } finally {
        this.working = false;
      }
    },
    async remove(reading) {
      try {
        await axios.delete(this.url(reading.id));
        this.load();
      } catch (ex) {
        toastError(ex);
      }
    },
  },
};
</script>

<template>
  <div class="box">
    <h1 class="title is-5">{{ $t("odoreadings.title") }}</h1>
    <p class="help mb-4">{{ $t("odoreadings.hint") }}</p>
    <form class="columns is-multiline is-vcentered" @submit.prevent="add">
      <div class="column is-narrow">
        <o-input v-model="date" type="date" required :aria-label="$t('date')" />
      </div>
      <div class="column is-narrow">
        <o-input
          v-model.number="odoReading"
          type="number"
          min="1"
          inputmode="numeric"
          :placeholder="`${$t('odometer')} (${unit})`"
          required
        />
      </div>
      <div class="column">
        <o-input
          v-model="comments"
          maxlength="500"
          :has-counter="false"
          :placeholder="$t('comments')"
          expanded
        />
      </div>
      <div class="column is-narrow">
        <o-button type="submit" variant="primary" :disabled="working">{{
          $t("odoreadings.add")
        }}</o-button>
      </div>
    </form>
    <table v-if="readings.length" class="table is-fullwidth is-narrow">
      <tbody>
        <tr v-for="reading in readings.slice(0, 5)" :key="reading.id">
          <td>{{ new Date(reading.date).toLocaleDateString() }}</td>
          <td>{{ reading.odoReading }} {{ unit }}</td>
          <td class="has-text-grey">{{ reading.comments }}</td>
          <td class="has-text-right">
            <o-button
              size="small"
              variant="danger"
              outlined
              @click="remove(reading)"
              >{{ $t("delete") }}</o-button
            >
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
