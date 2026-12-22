<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import { useVehiclesStore } from '@state/vehicles'
import { toastError, toastSuccess } from '@utils/notify'
import { expenseCategories } from '@utils/categories'
import { lubeLoggerCategory, lubeLoggerFile, mayVehicleEntries, mayVehicles, readMayExport } from '@utils/other-import'

// Imports the exports of LubeLogger (CSV files) and May (JSON or backup ZIP) into one vehicle.
export default {
  components: { Layout },
  data() {
    return {
      source: 'lubelogger',
      vehicleId: '',
      dateOrder: 'mdy',
      files: [],
      fileCategories: [],
      fileKinds: [],
      expenseCategories,
      mayData: null,
      mayVehicleIndex: 0,
      content: { data: [], expenses: [] },
      error: '',
      importing: false,
    }
  },
  head() {
    return { title: this.$t('importother.title') }
  },
  computed: {
    ...mapState(useVehiclesStore, ['activeVehicles']),
    mayChoices() {
      return mayVehicles(this.mayData)
    },
  },
  watch: {
    source() {
      this.files = []
      this.mayData = null
      this.content = { data: [], expenses: [] }
      this.error = ''
    },
    dateOrder() {
      this.read()
    },
    mayVehicleIndex() {
      this.read()
    },
    fileCategories: {
      handler() {
        this.read()
      },
      deep: true,
    },
  },
  methods: {
    choose({ target }) {
      this.files = [...target.files]
      this.fileCategories = this.files.map((file) => lubeLoggerCategory(file.name))
      this.fileKinds = []
      this.mayData = null
      this.read()
    },
    async read() {
      this.error = ''
      this.content = { data: [], expenses: [] }
      try {
        if (this.source === 'may') {
          if (!this.mayData && this.files[0]) {
            this.mayData = await readMayExport(new Uint8Array(await this.files[0].arrayBuffer()))
          }
          const vehicle = this.mayChoices[this.mayVehicleIndex]
          if (vehicle) this.content = mayVehicleEntries(vehicle, this.mayData.user_preferences)
          return
        }
        const content = { data: [], expenses: [] }
        for (const [i, file] of this.files.entries()) {
          const part = lubeLoggerFile(await file.text(), {
            category: this.fileCategories[i],
            dateOrder: this.dateOrder,
          })
          this.fileKinds[i] = part.kind
          content.data.push(...part.data)
          content.expenses.push(...part.expenses)
        }
        this.content = content
      } catch (ex) {
        this.error = ex.message
      }
    },
    importData() {
      this.importing = true
      axios
        .post('/api/import/generic', {
          ...this.content,
          vehicleId: this.vehicleId,
          timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
        })
        .then(() => {
          toastSuccess(this.$t('importsuccessfull'))
          this.$router.push(`/vehicles/${this.vehicleId}`)
        })
        .catch(toastError)
        .finally(() => {
          this.importing = false
        })
    },
  },
}
</script>

<template>
  <Layout>
    <div class="box" style="max-width: 640px">
      <h1 class="title">{{ $t('importother.title') }}</h1>
      <p class="mb-4">{{ $t('importother.hint') }}</p>
      <o-field :label="$t('importother.source')">
        <o-select v-model="source" expanded>
          <option value="lubelogger">LubeLogger (CSV)</option>
          <option value="may">May (JSON)</option>
        </o-select>
      </o-field>
      <o-field :label="$t('selectvehicle')">
        <o-select v-model="vehicleId" :placeholder="$t('vehicle')" expanded required>
          <option v-for="v in activeVehicles" :key="v.id" :value="v.id">{{ v.nickname }}</option>
        </o-select>
      </o-field>
      <o-field v-if="source === 'lubelogger'" :label="$t('importother.dateorder')">
        <o-select v-model="dateOrder" expanded>
          <option value="mdy">MM/DD/YYYY</option>
          <option value="dmy">DD/MM/YYYY</option>
          <option value="ymd">YYYY-MM-DD</option>
        </o-select>
      </o-field>
      <o-field :label="$t('importother.files')" :message="source === 'lubelogger' ? $t('importother.lubehint') : ''">
        <input
          type="file"
          :accept="source === 'may' ? '.json,.zip,application/json,application/zip' : '.csv,text/csv'"
          :multiple="source === 'lubelogger'"
          @change="choose"
        />
      </o-field>
      <template v-if="source === 'lubelogger'">
        <o-field
          v-for="(file, i) in files"
          v-show="fileKinds[i] === 'records'"
          :key="file.name"
          :label="`${$t('category')}: ${file.name}`"
        >
          <o-select v-model="fileCategories[i]" expanded>
            <option v-for="option in expenseCategories" :key="option" :value="option">
              {{ $t('categories.' + option) }}
            </option>
          </o-select>
        </o-field>
      </template>
      <o-field v-if="source === 'may' && mayChoices.length > 1" :label="$t('importother.fromvehicle')">
        <o-select v-model.number="mayVehicleIndex" expanded>
          <option v-for="(v, i) in mayChoices" :key="i" :value="i">{{ v.name }}</option>
        </o-select>
      </o-field>
      <p v-if="error" class="notification is-danger is-light">{{ error }}</p>
      <p v-else-if="content.data.length || content.expenses.length" class="notification is-info is-light">
        {{ $t('importother.preview', { fillups: content.data.length, expenses: content.expenses.length }) }}
      </p>
      <o-button
        variant="primary"
        :disabled="!vehicleId || !!error || !(content.data.length || content.expenses.length) || importing"
        @click="importData"
        >{{ $t('import') }}</o-button
      >
    </div>
  </Layout>
</template>
