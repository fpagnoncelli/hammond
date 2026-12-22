<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import QuickEntryDisplay from '@components/quickEntryDisplay.vue'
import TextAutocomplete from '@components/textAutocomplete.vue'
import { useAuthStore } from '@state/auth'
import { useOfflineStore } from '@state/offline'
import { useUsersStore } from '@state/users'
import { useVehiclesStore } from '@state/vehicles'
import { formatCurrency } from '@utils/currency'
import { formatDate } from '@utils/format-date'
import { looksMissed, tankOf } from '@utils/mileage'
import { toastError, toastSuccess } from '@utils/notify'
import { knownStations } from '@utils/stations'

const round = (n, decimals) => Number(n.toFixed(decimals))

export default {
  components: { Layout, QuickEntryDisplay, TextAutocomplete },
  props: {
    vehicle: {
      type: Object,
      required: true,
    },
    fillup: {
      type: Object,
      required: false,
      default() {
        return {}
      },
    },
  },
  data() {
    return {
      tryingToCreate: false,
      showMore: !!(this.fillup.discount || this.fillup.fillingStation || this.fillup.comments),
      quickEntry: null,
      users: [],
      // All the fillups of the selected vehicle, once loaded.
      history: null,
      fuelSubTypes: [],
      selectedVehicle: this.vehicle,
      fillupModel: this.fillup,
      processQuickEntry: false,
      // Whether the price comes from the total or the other way round.
      totalTyped: false,
    }
  },
  head() {
    return { title: this.$t('createfillup') }
  },
  computed: {
    ...mapState(useAuthStore, { user: 'currentUser' }),
    ...mapState(useUsersStore, ['me']),
    ...mapState(useVehiclesStore, ['fuelUnitMasters', 'fuelTypeMasters', 'vehicles']),
    myVehicles() {
      return this.vehicles.filter((vehicle) => !vehicle.isArchived || vehicle.id === this.vehicle.id)
    },
    // More than the tank holds is most likely a typo.
    overCapacity() {
      const { separateTanks, tankCapacities } = this.selectedVehicle
      const capacity = (tankCapacities || {})[separateTanks ? tankOf(this.fillupModel) : '']
      return capacity && this.fillupModel.fuelQuantity > capacity ? capacity : null
    },
    // Earlier fillups of the same tank, newest first.
    sameTank() {
      const { separateTanks, fillups } = this.selectedVehicle
      return (this.history || fillups || []).filter((fillup) => !separateTanks || tankOf(fillup) === tankOf(this.fillupModel))
    },
    maybeMissed() {
      const { id, odoReading, hasMissedFillup } = this.fillupModel
      const readings = this.sameTank.map((fillup) => fillup.odoReading)
      return !id && !hasMissedFillup && looksMissed(readings, odoReading)
    },
    fuelUnitKey() {
      return (this.fuelUnitMasters[this.fillupModel.fuelUnit] || this.selectedVehicle.fuelUnitDetail).key
    },
    stationOptions() {
      const unit = this.$t('unit.short.' + this.fuelUnitKey)
      const { id } = this.selectedVehicle
      const vehicles = this.vehicles.map((v) => (v.id === id && this.history ? { ...v, fillups: this.history } : v))
      return knownStations(vehicles, this.selectedVehicle, this.fillupModel).map(({ name, last }) => ({
        value: name,
        label: last
          ? `${name} · ${formatCurrency(last.perUnitPrice, last.currency, 3)}/${unit} (${formatDate(last.date)})`
          : name,
      }))
    },
    fuelSubTypeOptions() {
      return this.fuelSubTypes.map((x) => ({ label: x, value: x }))
    },
  },
  watch: {
    selectedVehicle: {
      immediate: true,
      handler({ id }) {
        this.history = null
        useVehiclesStore()
          .fetchFillups({ vehicleId: id })
          .then((fillups) => {
            if (id === this.selectedVehicle.id) this.history = fillups
          })
          .catch(() => {}) // offline: the newest ones are enough
      },
    },
    // Litres for one tank may be kWh for the other.
    'fillupModel.fuelSubType'() {
      if (!this.fillupModel.id && this.selectedVehicle.separateTanks && this.sameTank.length) {
        this.fillupModel.fuelUnit = this.sameTank[0].fuelUnit
      }
    },
    quickEntry(newOne, old) {
      if (old == null && newOne !== null) {
        this.processQuickEntry = true
      }
    },
  },
  created() {
    if (!this.fillup.id) {
      this.fillupModel = this.getEmptyFillup()
      if (this.vehicle.fillups && this.vehicle.fillups.length > 0) {
        this.fillupModel.odoReading = this.vehicle.fillups[0].odoReading
      }
      this.fillupModel.userId = this.me.id
    }
  },
  mounted() {
    this.fetchVehicleUsers()
    this.fetchVehicleFuelSubTypes()
  },
  methods: {
    formatDate,
    // Price and total: the one not typed is calculated. The price is before the discount.
    calculate(totalTyped = this.totalTyped) {
      this.totalTyped = totalTyped
      const { fuelQuantity, perUnitPrice, totalAmount } = this.fillupModel
      const discount = this.fillupModel.discount || 0
      if (!fuelQuantity) return
      if (totalTyped) {
        this.fillupModel.perUnitPrice = round((totalAmount + discount) / fuelQuantity, 3)
      } else if (perUnitPrice != null) {
        this.fillupModel.totalAmount = Math.max(0, round(fuelQuantity * perUnitPrice - discount, 2))
      }
    },
    fetchVehicleUsers() {
      useVehiclesStore()
        .fetchUsersByVehicleId({ vehicleId: this.selectedVehicle.id })
        .then((data) => {
          this.users = data
        })
        .catch(() => {
          this.users = [{ userId: this.me.id, name: this.me.name }]
        })
    },
    fetchVehicleFuelSubTypes() {
      useVehiclesStore()
        .fetchFuelSubtypesByVehicleId({ vehicleId: this.selectedVehicle.id })
        .then((data) => {
          this.fuelSubTypes = data || []
        })
        .catch((err) => console.log(err))
    },
    getEmptyFillup() {
      return {
        vehicleId: this.selectedVehicle.id,
        fuelUnit: this.selectedVehicle.fuelUnit,
        perUnitPrice: null,
        fuelQuantity: null,
        totalAmount: null,
        discount: null,
        odoReading: '',
        isTankFull: true,
        hasMissedFillup: false,
        date: new Date(),
        fillingStation: '',
        chargeLocation: '',
        comments: '',
        userId: '',
        fuelSubType: '',
      }
    },
    markQuickEntryProcessed() {
      if (this.processQuickEntry && this.quickEntry) {
        useVehiclesStore()
          .setQuickEntryAsProcessed({ id: this.quickEntry.id })
          .then(() => {
            this.quickEntry = null
          })
      }
    },
    createFillup() {
      this.tryingToCreate = true
      this.fillupModel.vehicleId = this.selectedVehicle.id
      this.fillupModel.discount ||= 0
      this.fillupModel.odoReading ||= 0
      const request = this.fillup.id
        ? axios.put(`/api/vehicles/${this.selectedVehicle.id}/fillups/${this.fillup.id}`, this.fillupModel)
        : useOfflineStore().save(`/api/vehicles/${this.selectedVehicle.id}/fillups`, this.fillupModel)
      request
        .then((sent) => {
          toastSuccess(this.$t(sent === false ? 'offline.saved' : 'fillupsavedsuccessfully'))
          this.markQuickEntryProcessed()
          this.$router.push(`/vehicles/${this.selectedVehicle.id}`)
        })
        .catch((ex) => {
          toastError(ex)
        })
        .finally(() => {
          this.tryingToCreate = false
        })
    },
  },
}
</script>

<template>
  <Layout>
    <div class="columns">
      <div class="column is-two-thirds">
        <h1 class="title">{{ $t('createfillup') }}</h1>
        <h1 class="subtitle">
          {{
            [selectedVehicle.nickname, selectedVehicle.registration, selectedVehicle.make, selectedVehicle.model].join(
              ' | '
            )
          }}
        </h1>
      </div>
      <div class="column is-one-thirds">
        <QuickEntryDisplay v-model="quickEntry" :user="user" />
      </div>
    </div>
    <form class="" @submit.prevent="createFillup">
      <o-field :label="$t('selectvehicle')">
        <o-select v-model="selectedVehicle" :placeholder="$t('vehicle')" required expanded :disabled="!!fillup.id">
          <option v-for="option in myVehicles" :key="option.id" :value="option">
            {{ option.nickname }}
          </option>
        </o-select>
      </o-field>
      <o-field :label="$t('expenseby')">
        <o-select v-model="fillupModel.userId" :placeholder="$t('user')" required expanded :disabled="!!fillup.id">
          <option v-for="option in users" :key="option.userId" :value="option.userId">
            {{ option.name }}
          </option>
        </o-select>
      </o-field>
      <o-field :label="$t('fillupdate')">
        <o-datepicker
          v-model="fillupModel.date"
          :formatter="formatDate"
          :placeholder="$t('clicktoselect')"
          icon="calendar"
          :max-date="new Date()"
          expanded
        >
        </o-datepicker>
      </o-field>
      <o-field :label="$t('fuelsubtype')">
        <TextAutocomplete
          v-model="fillupModel.fuelSubType"
          :options="fuelSubTypeOptions"
          :placeholder="$t('fuelsubtypehint')"
          :required="selectedVehicle.separateTanks"
          clearable
        />
      </o-field>
      <!-- Oruga's message on blur would move the page under the first click: the browser checks this one. -->
      <o-field
        :label="$t('quantity') + `*`"
        addons
        :variant="overCapacity ? 'warning' : ''"
        :message="overCapacity ? $t('overcapacity', [overCapacity]) : ''"
      >
        <o-input
          v-model.number="fillupModel.fuelQuantity"
          type="number"
          inputmode="decimal"
          step=".001"
          min="0"
          expanded
          required
          autofocus
          :use-html5-validation="false"
          @update:model-value="calculate()"
        ></o-input>
        <o-select v-model="fillupModel.fuelUnit" :placeholder="$t('fuelunit')" required>
          <option v-for="(option, key) in fuelUnitMasters" :key="key" :value="Number(key)">
            {{ $t('unit.long.' + option.key) }}
          </option>
        </o-select>
      </o-field>
      <o-field :label="$t('per', [$t('price'), $t('unit.short.' + fuelUnitKey)])" addons>
        <p class="control">
          <span class="button is-static">{{ me.currency }}</span>
        </p>
        <o-input
          v-model.number="fillupModel.perUnitPrice"
          type="number"
          inputmode="decimal"
          min="0"
          step=".001"
          expanded
          required
          @update:model-value="calculate(false)"
        ></o-input>
      </o-field>
      <o-field :label="$t('totalamountpaid')" addons>
        <p class="control">
          <span class="button is-static">{{ me.currency }}</span>
        </p>
        <o-input
          v-model.number="fillupModel.totalAmount"
          type="number"
          inputmode="decimal"
          min="0"
          step=".001"
          expanded
          required
          @update:model-value="calculate(true)"
        ></o-input>
      </o-field>
      <o-field v-if="fuelUnitKey === 'kilowatthour'" :label="$t('charge.label')">
        <o-radio v-model="fillupModel.chargeLocation" native-value="home">{{ $t('charge.home') }}</o-radio>
        <o-radio v-model="fillupModel.chargeLocation" native-value="public" class="ml-4">{{ $t('charge.public') }}</o-radio>
      </o-field>
      <o-field :label="$t('odometer')" :message="$t('odometerunknown')" addons>
        <p class="control">
          <span class="button is-static">{{ (selectedVehicle?.usesHours ? $t('hourshort') : $t('unit.short.' + me.distanceUnitDetail.key)) }}</span>
        </p>
        <o-input v-model.number="fillupModel.odoReading" type="number" inputmode="numeric" min="0" expanded></o-input>
      </o-field>
      <o-field>
        <o-checkbox v-model="fillupModel.isTankFull">{{ $t('getafulltank') }}</o-checkbox>
      </o-field>
      <o-field>
        <o-checkbox v-model="fillupModel.hasMissedFillup">{{ $t('missfillupbefore') }}</o-checkbox>
      </o-field>
      <p v-if="maybeMissed" class="notification is-block is-warning is-light">{{ $t('maybemissed') }}</p>
      <o-field>
        <o-switch v-model="showMore">{{ $t('fillmoredetails') }}</o-switch>
      </o-field>
      <fieldset v-if="showMore">
        <o-field :label="$t('fillingstation')">
          <TextAutocomplete v-model="fillupModel.fillingStation" :options="stationOptions" open-on-focus />
        </o-field>
        <o-field :label="`${$t('discount')} (${me.currency})`" :message="$t('discounthint')">
          <o-input
            v-model.number="fillupModel.discount"
            type="number"
            inputmode="decimal"
            min="0"
            step=".001"
            expanded
            @update:model-value="calculate()"
          ></o-input>
        </o-field>
        <o-field :label="$t('comments')">
          <o-input v-model="fillupModel.comments" type="textarea" expanded></o-input>
        </o-field>
      </fieldset>
      <o-field>
        <o-switch v-if="quickEntry" v-model="processQuickEntry">{{ $t('markquickentryprocessed') }}</o-switch>
      </o-field>
      <br />
      <o-field>
        <o-button
          type="submit"
          :disabled="tryingToCreate"
          variant="primary"
          :label="$t('save')"
          expanded
        />
      </o-field>
    </form>
  </Layout>
</template>
