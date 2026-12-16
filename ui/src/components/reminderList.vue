<script>
import axios from 'axios'
import { format } from 'date-fns'
import { mapState } from 'pinia'
import TextAutocomplete from '@components/textAutocomplete.vue'
import { useUsersStore } from '@state/users'
import { formatCurrency } from '@utils/currency'
import { formatDate } from '@utils/format-date'
import { confirmDialog, toastError, toastSuccess } from '@utils/notify'

const today = () => format(new Date(), 'yyyy-MM-dd')
const statusVariant = { overdue: 'is-danger', soon: 'is-warning', later: 'is-success', auto: 'is-info' }

// The reminders of a vehicle, or without one those due soon on any vehicle.
export default {
  components: { TextAutocomplete },
  props: {
    vehicle: {
      type: Object,
      default: null,
    },
  },
  emits: ['done'],
  data() {
    return {
      reminders: [],
      statusVariant,
      working: false,
      // The reminder in each form; null when the form is closed.
      editing: null,
      completing: null,
    }
  },
  computed: {
    ...mapState(useUsersStore, ['me']),
    shown() {
      return this.vehicle ? this.reminders : this.reminders.filter(({ status }) => status === 'overdue' || status === 'soon')
    },
    distanceUnit() {
      return this.vehicle?.usesHours ? this.$t('hourshort') : this.$t('unit.short.' + this.me.distanceUnitDetail.key)
    },
    // Only the calendar can tell when to record an expense.
    canBeAuto() {
      const { dueDate, dueOdo, repeatDistance, amount } = this.editing
      return !!(dueDate && amount && !dueOdo && !repeatDistance)
    },
    titleOptions() {
      return ['tax', 'insurance', 'inspection', 'service', 'tyres', 'loan'].map((key) => ({
        value: this.$t(`reminders.examples.${key}`),
      }))
    },
  },
  mounted() {
    this.load()
  },
  methods: {
    today,
    load() {
      return axios
        .get(this.vehicle ? `/api/vehicles/${this.vehicle.id}/reminders` : '/api/me/reminders')
        .then((response) => {
          this.reminders = response.data
        })
        .catch((err) => console.log(err))
    },
    due({ dueDate, dueOdo }) {
      return [dueDate && formatDate(dueDate), dueOdo && `${dueOdo} ${this.distanceUnit}`].filter(Boolean).join(' / ')
    },
    formatCurrency,
    repeat({ repeatMonths, repeatDistance, repeatUntil }) {
      const parts = [
        repeatMonths && this.$t('reminders.months', repeatMonths),
        repeatDistance && `${repeatDistance} ${this.distanceUnit}`,
      ].filter(Boolean)
      if (!parts.length) return ''
      const until = repeatUntil ? ` ${this.$t('reminders.until', [formatDate(repeatUntil)])}` : ''
      return this.$t('reminders.every', [parts.join(' / ')]) + until
    },
    url(reminder) {
      return `/api/vehicles/${reminder.vehicleId}/reminders/${reminder.id}`
    },
    edit(reminder = {}) {
      this.completing = null
      this.editing = { ...reminder }
    },
    complete(reminder) {
      this.editing = null
      this.completing = { reminder, date: today(), odoReading: null, amount: reminder.amount || null }
    },
    async run(request, message) {
      this.working = true
      try {
        await request()
        toastSuccess(message)
        this.editing = this.completing = null
        await this.load()
        this.$emit('done')
      } catch (ex) {
        toastError(ex)
      } finally {
        this.working = false
      }
    },
    save() {
      const { id, title, comments, dueDate, dueOdo, repeatMonths, repeatDistance, repeatUntil, amount } = this.editing
      if (!dueDate && !dueOdo) {
        toastError(this.$t('reminders.needsdue'))
        return
      }
      const data = {
        title,
        comments,
        dueDate: dueDate || '',
        dueOdo: dueOdo || 0,
        repeatMonths: repeatMonths || 0,
        repeatDistance: repeatDistance || 0,
        repeatUntil: (repeatMonths && repeatUntil) || '',
        amount: amount || 0,
        autoExpense: this.canBeAuto && !!this.editing.autoExpense,
      }
      return this.run(
        () => (id ? axios.put(this.url(this.editing), data) : axios.post(`/api/vehicles/${this.vehicle.id}/reminders`, data)),
        this.$t('reminders.saved')
      )
    },
    markDone() {
      const { reminder, date, odoReading, amount } = this.completing
      const data = { date, odoReading: odoReading || 0 }
      if (amount) data.amount = amount
      return this.run(
        () => axios.post(`${this.url(reminder)}/done`, data),
        this.$t(amount ? 'reminders.donewithexpense' : 'reminders.done')
      )
    },
    remove(reminder) {
      confirmDialog({
        title: this.$t('reminders.delete'),
        message: this.$t('reminders.deleteconfirm', { title: reminder.title }),
        confirmText: this.$t('delete'),
        cancelText: this.$t('cancel'),
        onConfirm: () => this.run(() => axios.delete(this.url(reminder)), this.$t('reminders.deleted')),
      })
    },
  },
}
</script>

<template>
  <div v-if="vehicle || shown.length" class="box">
    <div class="is-flex is-justify-content-space-between mb-4">
      <h1 class="title is-4 mb-0">{{ $t('reminders.title') }}</h1>
      <o-button v-if="vehicle && !editing" variant="primary" @click="edit()">{{ $t('reminders.add') }}</o-button>
    </div>

    <form v-if="editing" class="box" @submit.prevent="save">
      <o-field :label="$t('title')">
        <TextAutocomplete v-model="editing.title" :options="titleOptions" required open-on-focus />
      </o-field>
      <div class="columns">
        <o-field :label="$t('reminders.duedate')" class="column">
          <o-input v-model="editing.dueDate" type="date" expanded />
        </o-field>
        <o-field :label="$t('reminders.dueodo', [distanceUnit])" class="column">
          <o-input v-model.number="editing.dueOdo" type="number" inputmode="numeric" min="0" expanded />
        </o-field>
      </div>
      <div class="columns">
        <o-field :label="$t('reminders.repeatmonths')" class="column">
          <o-input v-model.number="editing.repeatMonths" type="number" inputmode="numeric" min="0" expanded />
        </o-field>
        <o-field :label="$t('reminders.repeatdistance', [distanceUnit])" class="column">
          <o-input v-model.number="editing.repeatDistance" type="number" inputmode="numeric" min="0" expanded />
        </o-field>
      </div>
      <p class="help mb-4">{{ $t('reminders.hint') }}</p>
      <div class="columns">
        <o-field :label="`${$t('reminders.amount')} (${me.currency})`" class="column">
          <o-input
            v-model.number="editing.amount"
            type="number"
            inputmode="decimal"
            min="0"
            step=".001"
            expanded
          />
        </o-field>
        <o-field v-if="editing.repeatMonths" :label="$t('reminders.repeatuntil')" class="column">
          <o-input v-model="editing.repeatUntil" type="date" :min="editing.dueDate" expanded />
        </o-field>
      </div>
      <o-field v-if="canBeAuto">
        <o-checkbox v-model="editing.autoExpense">{{ $t('reminders.auto') }}</o-checkbox>
      </o-field>
      <o-field :label="$t('comments')">
        <o-input v-model="editing.comments" expanded />
      </o-field>
      <div class="buttons">
        <o-button variant="primary" type="submit" :disabled="working">{{ $t('save') }}</o-button>
        <o-button @click="editing = null">{{ $t('cancel') }}</o-button>
      </div>
    </form>

    <p v-if="!shown.length && !editing">{{ $t('reminders.none') }}</p>
    <div v-for="reminder in shown" :key="reminder.id" class="reminder py-3">
      <div class="is-flex is-flex-wrap-wrap is-align-items-center is-justify-content-space-between">
        <div>
          <span class="tag mr-2" :class="statusVariant[reminder.status]">{{
            $t(`reminders.status.${reminder.status}`)
          }}</span>
          <strong>{{ reminder.title }}</strong>
          <RouterLink v-if="!vehicle" :to="`/vehicles/${reminder.vehicleId}`" class="ml-2">{{
            reminder.vehicleName
          }}</RouterLink>
          <p>
            {{ due(reminder) }} <span class="has-text-grey">{{ repeat(reminder) }}</span>
            <template v-if="reminder.amount"> · {{ formatCurrency(reminder.amount, reminder.currency) }}</template>
          </p>
          <p v-if="reminder.comments" class="help">{{ reminder.comments }}</p>
        </div>
        <div class="buttons">
          <o-button v-if="!reminder.autoExpense" size="small" variant="primary" @click="complete(reminder)">{{ $t('reminders.markdone') }}</o-button>
          <template v-if="vehicle">
            <o-button size="small" :title="$t('reminders.edit')" @click="edit(reminder)">
              <o-icon icon="edit" variant="info"></o-icon>
            </o-button>
            <o-button size="small" :title="$t('reminders.delete')" @click="remove(reminder)">
              <o-icon icon="trash" variant="danger"></o-icon>
            </o-button>
          </template>
        </div>
      </div>

      <form v-if="completing?.reminder.id === reminder.id" class="box mt-3" @submit.prevent="markDone">
        <div class="columns">
          <o-field :label="$t('reminders.doneon')" class="column">
            <o-input v-model="completing.date" type="date" :max="today()" required expanded />
          </o-field>
          <o-field :label="$t('odometer')" class="column">
            <o-input v-model.number="completing.odoReading" type="number" inputmode="numeric" min="0" expanded />
          </o-field>
          <o-field
            :label="`${$t('totalamountpaid')} (${me.currency})`"
            :message="$t('reminders.amounthint')"
            class="column"
          >
            <o-input
              v-model.number="completing.amount"
              type="number"
              inputmode="decimal"
              min="0"
              step=".001"
              expanded
            />
          </o-field>
        </div>
        <div class="buttons">
          <o-button variant="primary" type="submit" :disabled="working">{{ $t('confirm') }}</o-button>
          <o-button @click="completing = null">{{ $t('cancel') }}</o-button>
        </div>
      </form>
    </div>
  </div>
</template>

<style scoped>
.reminder + .reminder {
  border-top: 1px solid var(--bulma-border-weak);
}
</style>
