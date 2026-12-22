<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import CropButton from '@components/cropButton.vue'
import EntryAttachments from '@components/entryAttachments.vue'
import ReminderList from '@components/reminderList.vue'
import ShareVehicle from '@components/shareVehicle.vue'
import YearlyCosts from '@components/yearlyCosts.vue'
import OdoReadings from '@components/odoReadings.vue'
import MaintenanceHistory from '@components/maintenanceHistory.vue'
import ChangeLog from '@components/changeLog.vue'
import MileageChart from '@components/mileageChart.vue'
import SpendCharts from '@components/spendCharts.vue'
import { useAuthStore } from '@state/auth'
import { useUsersStore } from '@state/users'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { formatCurrency } from '@utils/currency'
import { downloadCsv, entriesToCsv } from '@utils/csv-export'
import { dateRangeStart } from '@utils/date-range'
import { entryYears, searchEntries } from '@utils/search'
import { formatDate } from '@utils/format-date'
import { averageMileage, byTank, mileageFuelUnit, mileageUnit, mileageUnits, tankRange } from '@utils/mileage'
import { confirmDialog, openModal, toastError, toastSuccess } from '@utils/notify'

const hiddenMobile = { class: 'is-hidden-mobile' }
const hiddenDesktop = { class: 'is-hidden-desktop' }

export default {
  components: { ChangeLog, CropButton, Layout, MaintenanceHistory, MileageChart, OdoReadings, ReminderList, SpendCharts, YearlyCosts },
  props: {
    vehicle: {
      type: Object,
      required: true,
    },
  },
  data() {
    return {
      fillups: this.vehicle.fillups || [],
      expenses: this.vehicle.expenses || [],
      // Until then, fillups and expenses are only the newest ones.
      allFillups: false,
      allExpenses: false,
      attachments: [],
      showAttachmentForm: false,
      file: null,
      tryingToUpload: false,
      title: '',
      docType: '',
      expiresOn: '',
      stats: null,
      users: [],
      dateRangeOption: 'past_30_days',
      fillupSearch: { query: '', year: '' },
      expenseSearch: { query: '', year: '' },
      mileageUnits,
      mileageOption: window.localStorage.getItem('mileageOption') || 'litre_100km',
      mileages: [],
      readings: [],
      hiddenMobile,
      hiddenDesktop,
    }
  },
  head() {
    return {
      title: this.vehicle.nickname,
    }
  },
  computed: {
    ...mapState(useUsersStore, ['me']),
    ...mapState(useAuthStore, ['currentUser']),
    ...mapState(useUtilsStore, ['isMobile']),
    shownFillups() {
      const { query, year } = this.fillupSearch
      return searchEntries(this.fillups, query, (f) => [f.fuelSubType, f.fillingStation, f.comments, f.user?.name], year)
    },
    shownExpenses() {
      const { query, year } = this.expenseSearch
      const texts = (e) => [e.expenseType, e.comments, e.user?.name, e.category && this.$t('categories.' + e.category)]
      return searchEntries(this.expenses, query, texts, year)
    },
    fillupYears() {
      return entryYears(this.fillups)
    },
    expenseYears() {
      return entryYears(this.expenses)
    },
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
    // Start of the mileage chart, recomputed only when the range changes.
    startDate() {
      return dateRangeStart(this.dateRangeOption)
    },
    complete() {
      return this.allFillups && this.allExpenses
    },
    fuelUnitShort() {
      return this.$t('unit.short.' + this.vehicle.fuelUnitDetail.key)
    },
    averages() {
      return byTank(this.vehicle, this.mileages).flatMap(({ name, entries }, i) => {
        const value = this.formatMileage(averageMileage(entries, this.mileageOption), entries[0])
        if (i > 0 && value === '-') return []
        const range = tankRange(this.vehicle, name, entries, this.mileageOption, this.me.distanceUnitDetail.key)
        const unit = this.vehicle.usesHours ? this.$t('hourshort') : this.$t('unit.short.' + this.me.distanceUnitDetail.key)
        return [
          { label: `${this.$t('avgconsumption')} ${name}`, value },
          ...(range ? [{ label: `${this.$t('range')} ${name}`, value: `~${this.formatNumber(Math.round(range))} ${unit}` }] : []),
        ]
      })
    },
    summaryObject() {
      if (this.stats == null) {
        return []
      }
      return this.stats.map((x) => [
        ...this.averages,
        { label: this.$t('totalexpenses'), value: this.formatCurrency(x.expenditureTotal, x.currency) },
        {
          label: this.$t('fillupcost'),
          value: `${this.formatCurrency(x.expenditureFillups, x.currency)} (${x.countFillups})`,
        },
        {
          label: this.$t('otherexpenses'),
          value: `${this.formatCurrency(x.expenditureExpenses, x.currency)} (${x.countExpenses})`,
        },
        { label: this.$t('avgfillupexpense'), value: this.formatCurrency(x.avgFillupCost, x.currency) },
        { label: this.$t('avgfillupqty'), value: `${this.formatNumber(x.avgFuelQty)} ${this.fuelUnitShort}` },
        ...this.fuelPrices(x.currency),
      ])
    },
  },
  watch: {
    mileageOption(option) {
      window.localStorage.setItem('mileageOption', option)
      this.fetchMileages()
    },
  },
  mounted() {
    this.fetchMileages()
    this.fetchFillups()
    this.fetchExpenses()
    this.fetchAttachments()
    this.fetchVehicleStats()
    this.fetchVehicleUsers()
  },
  methods: {
    formatNumber(value) {
      return value.toLocaleString(undefined, { maximumFractionDigits: 2 })
    },
    // Engine-hour vehicles: fuel per hour, from the server's figure for the option.
    formatMileage(value, entry) {
      if (!value) return '-'
      if (this.vehicle.usesHours) {
        const perHour = this.mileageOption === 'litre_100km' ? value / 100 : 1 / value
        const unit = mileageFuelUnit(this.mileageOption, entry.fuelUnitDetail.key)
        return `${this.formatNumber(perHour)} ${this.$t('unit.short.' + unit)}/${this.$t('hourshort')}`
      }
      return `${this.formatNumber(value)} ${mileageUnit(this.mileageOption, entry.fuelUnitDetail.key)}`
    },
    mileageOf(fillup) {
      const entry = this.mileages.find((x) => x.fillupId === fillup.id)
      return this.formatMileage(entry?.mileage, entry)
    },
    fetchMileages() {
      axios
        .get(`/api/vehicles/${this.vehicle.id}/mileage`, {
          params: { since: dateRangeStart('all_time'), mileageOption: this.mileageOption },
        })
        .then((response) => {
          this.mileages = response.data
        })
        .catch((err) => console.log(err))
    },
    deleteAttachment(attachment) {
      confirmDialog({
        title: this.$t('deleteattachment'),
        message: this.$t('deleteattachmentconfirm', { name: attachment.title }),
        confirmText: this.$t('delete'),
        cancelText: this.$t('cancel'),
        onConfirm: () =>
          axios
            .delete(`/api/vehicles/${this.vehicle.id}/attachments/${attachment.id}`)
            .then(() => this.fetchAttachments())
            .catch((ex) => toastError(ex)),
      })
    },
    fuelPrices(currency) {
      if (!this.allFillups) return []
      const fillups = this.fillups.filter((fillup) => fillup.currency === currency)
      const total = (entries, key) => entries.reduce((sum, entry) => sum + entry[key], 0)
      return byTank(this.vehicle, fillups).map(({ name, entries }) => ({
        label: `${this.$t('avgfuelcost')} ${name}`,
        value: entries.length
          ? this.$t('per', [
              this.formatCurrency(total(entries, 'totalAmount') / total(entries, 'fuelQuantity'), currency),
              this.$t('unit.short.' + entries[0].fuelUnitDetail.key),
            ])
          : '-',
      }))
    },
    refreshExpenses() {
      this.fetchExpenses()
      this.fetchVehicleStats()
    },
    fetchAttachments() {
      return useVehiclesStore()
        .fetchAttachmentsByVehicleId({ vehicleId: this.vehicle.id })
        .then((data) => {
          this.attachments = data
        })
        .catch((err) => console.log(err))
        .then(() => this.attachments)
    },
    attachmentsOf(entry) {
      return this.attachments.filter((attachment) => attachment.entryId === entry.id)
    },
    entryOf(attachment) {
      const isMine = (entry) => entry.id === attachment.entryId
      const entry = this.expenses.find(isMine) || this.fillups.find(isMine)
      return entry ? `${entry.expenseType ?? this.$t('fillup')} ${formatDate(entry.date)}` : ''
    },
    canDeleteAttachment(attachment) {
      return this.vehicle.isOwner || attachment.userId === this.me.id
    },
    showAttachments(entry) {
      openModal({
        component: EntryAttachments,
        props: {
          vehicle: this.vehicle,
          entryId: entry.id,
          canDelete: this.canDeleteAttachment,
          reload: this.fetchAttachments,
        },
      })
    },
    exportCsv() {
      const inRange = (entry) => new Date(entry.date) >= this.startDate
      const csv = entriesToCsv(this.fillups.filter(inRange), this.expenses.filter(inRange))
      downloadCsv(this.vehicle.nickname, csv)
    },
    fetchFillups() {
      axios
        .get(`/api/vehicles/${this.vehicle.id}/fillups`)
        .then((response) => {
          this.fillups = response.data
          this.allFillups = true
        })
        .catch((err) => console.log(err))
    },
    fetchExpenses() {
      axios
        .get(`/api/vehicles/${this.vehicle.id}/expenses`)
        .then((response) => {
          this.expenses = response.data
          this.allExpenses = true
        })
        .catch((err) => console.log(err))
    },
    fetchVehicleStats() {
      useVehiclesStore()
        .fetchStatsByVehicleId({ vehicleId: this.vehicle.id })
        .then((data) => {
          this.stats = data
        })
        .catch((err) => console.log(err))
    },
    fetchVehicleUsers() {
      useVehiclesStore()
        .fetchUsersByVehicleId({ vehicleId: this.vehicle.id })
        .then((data) => {
          this.users = data
        })
        .catch((err) => console.log(err))
    },
    deleteFillup(fillupId) {
      const sure = confirm(this.$t('deletefillupconfirm'))
      if (sure) {
        useVehiclesStore()
          .deleteFillupById({ vehicleId: this.vehicle.id, fillupId })
          .then(() => {
            this.fetchVehicleStats()
            this.fetchMileages()
            this.fetchFillups()
          })
          .catch((err) => console.log(err))
      }
    },
    deleteExpense(expenseId) {
      const sure = confirm(this.$t('deleteexpenseconfirm'))
      if (sure) {
        useVehiclesStore()
          .deleteExpenseById({ vehicleId: this.vehicle.id, expenseId })
          .then(() => {
            this.fetchVehicleStats()
            this.fetchExpenses()
          })
          .catch((err) => console.log(err))
      }
    },
    deleteVehicle() {
      const sure = confirm(this.$t('deletevehicleconfirm'))
      if (sure) {
        axios
          .delete(`/api/vehicles/${this.vehicle.id}`)
          .then(() => {
            toastSuccess(this.$t('vehicledeleted'))
            this.$router.push('/')
          })
          .catch((ex) => {
            toastError(ex)
          })
      }
    },
    addAttachment() {
      if (this.file == null) {
        return
      }
      this.tryingToUpload = true

      const formData = new FormData()
      formData.append('file', this.file, this.file.name)
      formData.append('title', this.title)
      formData.append('docType', this.docType)
      formData.append('expiresOn', this.expiresOn)
      axios
        .post(`/api/vehicles/${this.vehicle.id}/attachments`, formData)
        .then(() => {
          toastSuccess(this.$t('fileuploaded'))
          this.file = null
          this.title = ''
          this.docType = ''
          this.expiresOn = ''
          this.fetchAttachments()
        })
        .catch((ex) => {
          toastError(ex)
        })
        .finally(() => {
          this.tryingToUpload = false
        })
    },
    formatDate,
    formatCurrency(number, currencyCode) {
      return formatCurrency(number, currencyCode || this.me.currency)
    },
    showShareVehicleModal() {
      openModal({
        component: ShareVehicle,
        props: { vehicle: this.vehicle },
        width: 640,
        onClose: () => {
          this.fetchVehicleUsers()
        },
      })
    },
  },
}
</script>

<template>
  <Layout>
    <div class="columns box">
      <div class="column is-one-half" :class="isMobile ? 'has-text-centered' : ''">
        <p class="title">
          {{ vehicle.nickname }} - {{ vehicle.registration }}
          <span v-if="vehicle.isArchived" class="tag">{{ $t('archived') }}</span>
        </p>
        <p class="subtitle">
          {{ [vehicle.make, vehicle.model, $t('fuel.' + vehicle.fuelTypeDetail.key)].join(' | ') }}

          <template v-if="users.length > 1">
            | {{ $t('sharedwith') }} :
            {{ users.map((x) => (x.userId === me.id ? $t('you') : x.name)).join(', ') }}
          </template>
        </p>
        <p v-if="vehicle.notes" class="vehicle-notes">{{ vehicle.notes }}</p>
      </div>
      <div class="column is-one-half">
        <div class="buttons" :class="isMobile ? 'is-centered' : 'is-right'">
          <o-button variant="primary" tag="router-link" :to="`/vehicles/${vehicle.id}/fillup`">{{
            $t('addfillup')
          }}</o-button>
          <o-button variant="primary" tag="router-link" :to="`/vehicles/${vehicle.id}/expense`">{{
            $t('addexpense')
          }}</o-button>
        </div>
        <div v-if="vehicle.isOwner" class="buttons" :class="isMobile ? 'is-centered' : 'is-right'">
          <o-button
            tag="router-link"
            :title="$t('editvehicle')"
            :to="{ name: 'vehicle-edit', params: { vehicleId: vehicle.id } }"
          >
            <o-icon pack="fas" icon="edit" variant="info"></o-icon>
          </o-button>
          <o-button :title="$t('sharevehicle')" @click="showShareVehicleModal">
            <o-icon pack="fas" icon="user-friends" variant="info"></o-icon>
          </o-button>
          <o-button :title="$t('deletevehicle')" @click="deleteVehicle">
            <o-icon pack="fas" icon="trash" variant="danger"></o-icon>
          </o-button>
        </div>
      </div>
    </div>
    <div v-for="(currencyLevel, index) in summaryObject" :key="index" class="level box is-flex-wrap-wrap">
      <div v-for="item in currencyLevel" :key="item.label" class="level-item has-text-centered">
        <div>
          <p class="heading">{{ item.label }}</p>
          <p class="title is-4">{{ item.value }}</p>
        </div>
      </div>
    </div>
    <ReminderList :vehicle="vehicle" @done="refreshExpenses" />
    <div class="box">
      <h1 class="title is-4">{{ $t('pastfillups') }}</h1>
      <o-field v-if="fillups.length > 5" grouped>
        <o-input v-model="fillupSearch.query" :placeholder="$t('search.placeholder')" type="search" expanded />
        <o-select v-model="fillupSearch.year">
          <option value="">{{ $t('search.allyears') }}</option>
          <option v-for="y in fillupYears" :key="y" :value="y">{{ y }}</option>
        </o-select>
      </o-field>

      <o-table
        :data="shownFillups"
        hoverable
        mobile-cards
        :detailed="isMobile"
        row-key="id"
        paginated
        :per-page="10"
      >
        <o-table-column v-slot="props" field="date" :label="$t('date')" sortable>
          {{ formatDate(props.row.date) }}
        </o-table-column>
        <o-table-column v-slot="props" field="fuelSubType" :label="$t('fuelsubtype')">
          {{ props.row.fuelSubType }}
          <span v-if="props.row.chargeLocation" class="tag ml-1">{{ $t('charge.' + props.row.chargeLocation) }}</span>
        </o-table-column>
        <o-table-column v-slot="props" field="fuelQuantity" :label="$t('quantity')" :td-attrs="hiddenMobile" numeric>
          {{ `${props.row.fuelQuantity} ${$t('unit.short.' + props.row.fuelUnitDetail.key)}` }}
        </o-table-column>
        <o-table-column
          v-slot="props"
          field="perUnitPrice"
          :label="$t('per', [$t('price'), fuelUnitShort])"
          :td-attrs="hiddenMobile"
          numeric
          sortable
        >
          {{ formatCurrency(props.row.perUnitPrice, props.row.currency) }}
        </o-table-column>
        <o-table-column
          v-if="isMobile"
          v-slot="props"
          field="totalAmount"
          :label="$t('total')"
          :td-attrs="hiddenDesktop"
          sortable
          numeric
        >
          {{ `${me.currency} ${props.row.totalAmount}` }} ({{
            `${props.row.fuelQuantity} ${$t('unit.short.' + props.row.fuelUnitDetail.key)}`
          }}
          @
          {{ `${me.currency} ${props.row.perUnitPrice}` }})
        </o-table-column>
        <o-table-column
          v-if="!isMobile"
          v-slot="props"
          field="totalAmount"
          :label="$t('total')"
          :td-attrs="hiddenMobile"
          sortable
          numeric
        >
          {{ formatCurrency(props.row.totalAmount, props.row.currency) }}
        </o-table-column>
        <o-table-column v-slot="props" field="mileage" :label="$t('consumption')" numeric>
          {{ mileageOf(props.row) }}
        </o-table-column>
        <o-table-column v-slot="props" width="20" field="isTankFull" :label="$t('fulltank')" :td-attrs="hiddenMobile">
          <o-icon pack="fas" :icon="props.row.isTankFull ? 'check' : 'times'" variant="info"></o-icon>
        </o-table-column>
        <o-table-column v-slot="props" field="odoReading" :label="$t('odometer')" :td-attrs="hiddenMobile" numeric>
          {{ props.row.odoReading ? `${props.row.odoReading} ${(vehicle?.usesHours ? $t('hourshort') : $t('unit.short.' + me.distanceUnitDetail.key))}` : '' }}
        </o-table-column>
        <o-table-column v-slot="props" field="fillingStation" :label="$t('gasstation')" :td-attrs="hiddenMobile">
          {{ `${props.row.fillingStation}` }}
        </o-table-column>
        <o-table-column
          v-if="users.length > 1"
          v-slot="props"
          field="userId"
          :label="$t('by')"
          :td-attrs="hiddenMobile"
        >
          {{ `${props.row.user.name}` }}
        </o-table-column>
        <o-table-column v-slot="props" :td-attrs="{ class: 'row-actions' }">
          <o-button
            variant="ghost"
            size="small"
            tag="router-link"
            :to="{ name: 'vehicle-edit-fillup', params: { vehicleId: vehicle.id, fillupId: props.row.id } }"
          >
            <o-icon pack="fas" icon="edit" variant="info"></o-icon>
          </o-button>
          <o-button variant="ghost" size="small" :title="$t('attachments')" @click="showAttachments(props.row)">
            <o-icon pack="fas" icon="paperclip" variant="info"></o-icon>
            <span v-if="attachmentsOf(props.row).length">{{ attachmentsOf(props.row).length }}</span>
          </o-button>
          <o-button variant="ghost" size="small" :title="$t('deletefillup')" @click="deleteFillup(props.row.id)">
            <o-icon pack="fas" icon="trash" variant="danger"></o-icon>
          </o-button>
        </o-table-column>
        <template #empty>{{ $t('nofillups') }}</template>
        <template #detail="props">
          <p>{{ props.row.id }}</p>
        </template>
      </o-table>
    </div>
    <br />
    <div class="box">
      <h1 class="title is-4">{{ $t('expenses') }}</h1>
      <o-field v-if="expenses.length > 5" grouped>
        <o-input v-model="expenseSearch.query" :placeholder="$t('search.placeholder')" type="search" expanded />
        <o-select v-model="expenseSearch.year">
          <option value="">{{ $t('search.allyears') }}</option>
          <option v-for="y in expenseYears" :key="y" :value="y">{{ y }}</option>
        </o-select>
      </o-field>

      <o-table :data="shownExpenses" hoverable mobile-cards paginated :per-page="10">
        <o-table-column v-slot="props" field="date" :label="$t('date')">
          {{ formatDate(props.row.date) }}
        </o-table-column>
        <o-table-column v-slot="props" field="expenseType" :label="$t('expensetype')">
          <span v-if="props.row.category" class="tag mr-1">{{ $t('categories.' + props.row.category) }}</span>
          {{ props.row.expenseType }}
        </o-table-column>
        <o-table-column v-slot="props" field="amount" :label="$t('total')" :td-attrs="hiddenMobile" sortable numeric>
          {{ formatCurrency(props.row.amount, props.row.currency) }}
        </o-table-column>
        <o-table-column v-slot="props" field="odoReading" :label="$t('odometer')" numeric>
          {{ props.row.odoReading ? `${props.row.odoReading} ${(vehicle?.usesHours ? $t('hourshort') : $t('unit.short.' + me.distanceUnitDetail.key))}` : '' }}
        </o-table-column>
        <o-table-column v-if="users.length > 1" v-slot="props" field="userId" :label="$t('by')">
          {{ `${props.row.user.name}` }}
        </o-table-column>
        <o-table-column v-slot="props" :td-attrs="{ class: 'row-actions' }">
          <o-button
            variant="ghost"
            size="small"
            tag="router-link"
            :to="{ name: 'vehicle-edit-expense', params: { vehicleId: vehicle.id, expenseId: props.row.id } }"
          >
            <o-icon pack="fas" icon="edit" variant="info"></o-icon>
          </o-button>
          <o-button variant="ghost" size="small" :title="$t('attachments')" @click="showAttachments(props.row)">
            <o-icon pack="fas" icon="paperclip" variant="info"></o-icon>
            <span v-if="attachmentsOf(props.row).length">{{ attachmentsOf(props.row).length }}</span>
          </o-button>
          <o-button variant="ghost" size="small" :title="$t('deleteexpense')" @click="deleteExpense(props.row.id)">
            <o-icon pack="fas" icon="trash" variant="danger"></o-icon>
          </o-button>
        </o-table-column>
        <template #empty>{{ $t('noexpenses') }}</template>
      </o-table>
    </div>
    <br />
    <div class="box">
      <div class="columns">
        <div class="column is-three-quarters">
          <h1 class="title is-4">{{ $t('attachments') }}</h1>
        </div>
        <div class="column buttons">
          <o-button variant="primary" @click="showAttachmentForm = true">
            {{ $t('addattachment') }}
          </o-button>
        </div>
      </div>
      <div v-if="showAttachmentForm" class="box">
        <div class="columns">
          <div class="column"></div>
          <div class="column is-two-thirds">
            <form @submit.prevent="addAttachment">
              <o-field :grouped="!isMobile">
                <o-field class="file is-primary" :class="{ 'has-name': !!file }">
                  <o-upload v-model="file" required>
                    <span class="file-cta">
                      <o-icon class="file-icon" icon="upload"></o-icon>
                      <span class="file-label">{{ $t('choosefile') }}</span>
                    </span>
                    <span v-if="file" class="file-name" :class="isMobile ? 'file-name-mobile' : 'file-name-desktop'">
                      {{ file.name }}
                    </span>
                  </o-upload>
                </o-field>
                <o-field>
                  <o-input v-model="title" required :placeholder="$t('labelforfile')"></o-input>
                </o-field>
                <o-field>
                  <o-select v-model="docType" :placeholder="$t('documents.type')">
                    <option value="">{{ $t('documents.type') }}</option>
                    <option v-for="t in ['registration', 'insurance', 'inspection', 'manual', 'other']" :key="t" :value="t">
                      {{ $t('documents.' + t) }}
                    </option>
                  </o-select>
                </o-field>
                <o-field :title="$t('documents.expireshint')">
                  <o-input v-model="expiresOn" type="date" :placeholder="$t('documents.expires')" />
                </o-field>

                <o-field class="buttons">
                  <CropButton v-model="file" />
                  <o-button type="submit" :disabled="tryingToUpload" variant="primary" :label="$t('uploadfile')" />
                  <o-button
                    type="button"
                    :disabled="tryingToUpload"
                    variant="danger"
                    :label="$t('cancel')"
                    @click="showAttachmentForm = false"
                  />
                </o-field>
              </o-field>
            </form>
          </div>
        </div>
      </div>

      <o-table :data="attachments" hoverable mobile-cards>
        <o-table-column v-slot="props" field="title" :label="$t('title')">
          {{ props.row.title }}
          <span v-if="props.row.docType" class="tag ml-1">{{ $t('documents.' + props.row.docType) }}</span>
          <p class="help">
            {{ entryOf(props.row) }}
            <template v-if="props.row.expiresOn">{{ $t('documents.expires') }}: {{ formatDate(props.row.expiresOn) }}</template>
          </p>
        </o-table-column>
        <o-table-column v-slot="props" field="originalName" :label="$t('name')">
          {{ `${props.row.originalName}` }}
        </o-table-column>
        <o-table-column v-slot="props" field="id" :label="$t('download')">
          <o-button
            tag="a"
            :href="`/api/attachments/${props.row.id}/file?access_token=${currentUser.token}`"
            :download="props.row.originalName"
          >
            <o-icon variant="primary" icon="download"></o-icon>
          </o-button>
          <o-button
            v-if="canDeleteAttachment(props.row)"
            :title="$t('deleteattachment')"
            @click="deleteAttachment(props.row)"
          >
            <o-icon icon="trash" variant="danger"></o-icon>
          </o-button>
        </o-table-column>
        <template #empty>{{ $t('noattachments') }}</template>
      </o-table>
    </div>
    <OdoReadings :vehicle-id="vehicle.id" :hours="vehicle.usesHours" :me="me" @changed="readings = $event" />
    <YearlyCosts v-if="complete" :fillups="fillups" :expenses="expenses" :me="me" :readings="readings" :vehicle="vehicle" />
    <MaintenanceHistory v-if="allExpenses" :expenses="expenses" :me="me" :vehicle="vehicle" />
    <ChangeLog :vehicle-id="vehicle.id" />
    <div class="box">
      <div class="columns">
        <div class="column" :class="isMobile ? 'has-text-centered' : ''">
          <h1 class="title">{{ $t('statistics') }}</h1>
        </div>
        <div class="column">
          <div class="columns is-pulled-right is-medium">
            <div class="column">
              <o-button :title="$t('exportcsvhint')" :disabled="!complete" @click="exportCsv">CSV</o-button>
              <o-button
                class="ml-2"
                tag="router-link"
                :to="{ path: `/vehicles/${vehicle.id}/sheet`, query: { since: dateRangeOption } }"
                >{{ $t('sheet.title') }}</o-button
              >
            </div>
            <div class="column">
              <o-select v-model="mileageOption">
                <option v-for="(unit, option) in mileageUnits" :key="option" :value="option">{{ unit }}</option>
              </o-select>
            </div>
            <div class="column">
              <o-select v-model="dateRangeOption">
                <option v-for="option in dateRangeOptions" :key="option.value" :value="option.value">
                  {{ option.label }}
                </option>
              </o-select>
            </div>
          </div>
        </div>
      </div>
      <MileageChart v-if="!vehicle.usesHours" :vehicle="vehicle" :since="startDate" :user="me" :height="300" :mileage-option="mileageOption" />
      <SpendCharts v-if="complete" class="mt-5" :vehicle="vehicle" :fillups="fillups" :expenses="expenses" :since="startDate" />
    </div>
  </Layout>
</template>

<style scoped>
:deep(.row-actions) {
  white-space: nowrap;
}

/* So that all the columns fit on a laptop. */
:deep(.table th),
:deep(.table td) {
  padding-inline: 0.45em;
}

.vehicle-notes {
  white-space: pre-line;
}
</style>
