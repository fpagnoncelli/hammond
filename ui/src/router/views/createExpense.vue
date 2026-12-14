<script>
import axios from 'axios'
import { mapState } from 'pinia'
import { format } from 'date-fns'
import Layout from '@layouts/main.vue'
import QuickEntryDisplay from '@components/quickEntryDisplay.vue'
import { useAuthStore } from '@state/auth'
import { useOfflineStore } from '@state/offline'
import { useUsersStore } from '@state/users'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { toastError, toastSuccess } from '@utils/notify'

export default {
  components: { Layout, QuickEntryDisplay },
  props: {
    vehicle: {
      type: Object,
      required: true,
    },
    expense: {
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
      showMore: false,
      quickEntry: null,
      users: [],
      selectedVehicle: this.vehicle,
      expenseModel: this.expense,
      processQuickEntry: false,
    }
  },
  head: {
    title: 'Create Expense',
  },
  computed: {
    ...mapState(useAuthStore, { user: 'currentUser' }),
    ...mapState(useUtilsStore, ['isMobile']),
    ...mapState(useUsersStore, ['me']),
    ...mapState(useVehiclesStore, ['fuelUnitMasters', 'fuelTypeMasters', 'vehicles']),
    myVehicles() {
      return this.vehicles
    },
  },
  watch: {
    quickEntry(newOne, old) {
      if (old == null && newOne !== null) {
        this.processQuickEntry = true
      }
    },
  },
  created() {
    if (!this.expense.id) {
      this.expenseModel = this.getEmptyExpense()
      this.expenseModel.userId = this.me.id
    }
  },
  mounted() {
    this.fetchVehicleUsers()
  },
  methods: {
    formatDate(date) {
      const finalFormat = this.me.dateFormat ? this.me.dateFormat : 'MM/dd/yyyy'
      return format(date, finalFormat)
    },
    getEmptyExpense() {
      return {
        vehicleId: this.selectedVehicle.id,
        amount: null,
        expenseType: '',
        odoReading: '',
        date: new Date(),
        comments: '',
        userId: '',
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
    markQuickEntryProcessed() {
      if (this.processQuickEntry && this.quickEntry) {
        useVehiclesStore()
          .setQuickEntryAsProcessed({ id: this.quickEntry.id })
          .then(() => {
            this.quickEntry = null
          })
      }
    },
    createExpense() {
      this.tryingToCreate = true
      this.expenseModel.vehicleId = this.selectedVehicle.id
      const request = this.expense.id
        ? axios.put(`/api/vehicles/${this.selectedVehicle.id}/expenses/${this.expense.id}`, this.expenseModel)
        : useOfflineStore().save(`/api/vehicles/${this.selectedVehicle.id}/expenses`, this.expenseModel)
      request
        .then((sent) => {
          toastSuccess(this.$t(sent === false ? 'offline.saved' : 'expensesavedsuccessfully'))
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
        <h1 class="title">{{ $t('createexpense') }}</h1>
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
    <form @submit.prevent="createExpense">
      <o-field :label="$t('selectvehicle')">
        <o-select v-model="selectedVehicle" :placeholder="$t('vehicle')" required expanded :disabled="!!expense.id">
          <option v-for="option in myVehicles" :key="option.id" :value="option">
            {{ option.nickname }}
          </option>
        </o-select>
      </o-field>
      <o-field :label="$t('expenseby')">
        <o-select v-model="expenseModel.userId" :placeholder="$t('user')" required expanded :disabled="!!expense.id">
          <option v-for="option in users" :key="option.userId" :value="option.userId">
            {{ option.name }}
          </option>
        </o-select>
      </o-field>
      <o-field :label="$t('expensedate')">
        <o-datepicker
          v-model="expenseModel.date"
          :formatter="formatDate"
          :placeholder="$t('clicktoselect')"
          icon="calendar"
          :max-date="new Date()"
          expanded
        >
        </o-datepicker>
      </o-field>
      <o-field :label="$t('expensetype') + `*`">
        <o-input v-model="expenseModel.expenseType" expanded required></o-input>
      </o-field>

      <o-field :label="$t('totalamountpaid')" addons>
        <p class="control">
          <span class="button is-static">{{ me.currency }}</span>
        </p>
        <o-input
          v-model.number="expenseModel.amount"
          type="number"
          inputmode="decimal"
          min="0"
          step=".001"
          expanded
          required
        ></o-input>
      </o-field>
      <o-field :label="$t('odometer')" addons>
        <p class="control">
          <span class="button is-static">{{ $t('unit.short.' + me.distanceUnitDetail.key) }}</span>
        </p>
        <o-input v-model.number="expenseModel.odoReading" type="number" inputmode="numeric" min="0" expanded required></o-input>
      </o-field>

      <o-field>
        <o-switch v-model="showMore">{{ $t('fillmoredetails') }}</o-switch>
      </o-field>
      <fieldset v-if="showMore">
        <o-field :label="$t('details')">
          <o-input v-model="expenseModel.comments" type="textarea" expanded></o-input>
        </o-field>
      </fieldset>
      <o-field>
        <o-switch v-if="quickEntry" v-model="processQuickEntry">{{ $t('markquickentryprocessed') }}</o-switch>
      </o-field>
      <br />
      <o-field>
        <o-button type="submit" :disabled="tryingToCreate" variant="primary" label="Create Expense" expanded />
      </o-field>
    </form>
  </Layout>
</template>
