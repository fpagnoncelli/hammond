<script>
import axios from 'axios'
import Papa from 'papaparse'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { csvToFillups } from '@utils/generic-import'
import { toastError, toastSuccess } from '@utils/notify'

export default {
  components: { Layout },
  props: {
    user: {
      type: Object,
      required: true,
    },
  },
  data() {
    return {
      file: null,
      errors: [],
      fileData: null,
      fileHeadings: null,
      selectedVehicle: undefined,
      // Whether a truthy "tank" column means a partial fillup.
      invertFullTank: false,
      filledValueString: '',
      notFilledValueString: '',
      isFullTankString: false,
      fileHeadingMap: {
        fuelQuantity: null,
        perUnitPrice: null,
        totalAmount: null,
        odoReading: null,
        isTankFull: null,
        hasMissedFillup: null,
        comments: [], // [int]
        fillingStation: null,
        date: null,
        fuelSubType: null,
      },
    }
  },
  head: {
    title: 'Generic Import',
    meta: [{ name: 'description', content: 'The Generic Import page.' }],
  },
  computed: {
    ...mapState(useUtilsStore, ['isMobile']),
    ...mapState(useVehiclesStore, ['vehicles']),
    myVehicles() {
      return this.vehicles
    },
    uploadButtonLabel() {
      if (this.file != null) {
        return ''
      }
      return this.isMobile ? this.$t('choosephoto') : this.$t('choosefile')
    },
  },
  methods: {
    assignResults(results) {
      this.fileData = results.data
      this.fileHeadings = results.data[0]
    },
    parseCSV() {
      if (this.file == null) {
        return
      }
      Papa.parse(this.file, { dynamicTyping: true, skipEmptyLines: true, complete: this.assignResults })
    },
    getTimezone() {
      return Intl.DateTimeFormat().resolvedOptions().timeZone
    },
    importData() {
      if (this.errors.length !== 0) {
        this.errors.push('fix errors')
        return
      }
      try {
        const content = {
          data: csvToFillups(this.fileData, this.fileHeadingMap, {
            invertFullTank: this.invertFullTank,
            isFullTankString: this.isFullTankString,
            filledValueString: this.filledValueString,
            notFilledValueString: this.notFilledValueString,
          }),
          vehicleId: this.selectedVehicle.id,
          timezone: this.getTimezone(),
        }
        axios
          .post('/api/import/generic', content)
          .then(() => {
            toastSuccess(this.$t('importsuccessfull'))
            setTimeout(() => this.$router.push({ name: 'home' }), 1000)
          })
          .catch((ex) => {
            toastError(this.$t('importerror'))
            console.log(ex)
            const { error, errors } = ex.response?.data || {}
            this.errors.push(...(errors || [error || ex.message]))
          })
      } catch (e) {
        this.errors.push(String(e))
      }
    },
    checkFieldString() {
      const tankFull = this.fileData[1][this.fileHeadingMap.isTankFull]
      this.isFullTankString = typeof tankFull === 'string'
    },
    clearHeadingProperty(property) {
      this.fileHeadingMap[property] = property === 'comments' ? [] : null
    },
  },
}
</script>

<template>
  <Layout>
    <div class="columns box">
      <div class="column">
        <h1 class="title">{{ $t('importgeneric') }}</h1>
      </div>
    </div>
    <br />
    <div v-if="fileData === null" class="columns">
      <div class="column">
        <p class="subtitle"> {{ $t('stepstoimport', { name: 'CSV' }) }}</p>
        <ol>
          <li>{{ $t('importgenerichintdata') }}</li>
          <li>{{ $t('importhintvehiclecreated') }}</li>
          <!-- eslint-disable-next-line vue/no-v-html -- translation text from our own locale files -->
          <li v-html="$t('importhintcurrdist')"></li>
          <!-- eslint-disable-next-line vue/no-v-html -- translation text from our own locale files -->
          <li v-html="$t('importhintunits')"></li>
          <li>
            <b>{{ $t('dontimportagain') }}</b>
          </li>
        </ol>
      </div>
    </div>
    <div v-if="fileData === null" class="section box">
      <div class="columns">
        <div class="column is-two-thirds">
          <p class="subtitle">{{ $t('choosedatafile') }}</p>
        </div>
        <div class="column is-one-third is-flex is-align-content-center">
          <form @submit.prevent="parseCSV">
            <div class="columns">
              <div class="column">
                <o-field class="file is-primary" :class="{ 'has-name': !!file }">
                  <o-upload v-model="file" accept=".csv" required>
                    <span class="file-cta">
                      <o-icon class="file-icon" icon="upload"></o-icon>
                      <span class="file-label">{{ uploadButtonLabel }}</span>
                    </span>
                    <span v-if="file" class="file-name" :class="isMobile ? 'file-name-mobile' : 'file-name-desktop'">
                      {{ file.name }}
                    </span>
                  </o-upload>
                </o-field>
              </div>
              <div class="column">
                <o-button type="submit" variant="primary" class="control">
                  {{ $t('import') }}
                </o-button>
              </div>
            </div>
          </form>
        </div>
      </div>
    </div>
    <div v-else class="columns">
      <div class="column">
        <p class="subtitle">Map Fields</p>
        <form class="" @submit.prevent="importData">
          <o-field :label="$t('selectvehicle')">
            <o-select v-model="selectedVehicle" :placeholder="$t('vehicle')" required expanded>
              <option v-for="option in myVehicles" :key="option.id" :value="option">
                {{ option.nickname }}
              </option>
            </o-select>
          </o-field>
          <span v-if="selectedVehicle">
            <o-field :label="$t('fillupdate')">
              <o-select v-model="fileHeadingMap.date" required expanded>
                <option v-for="(option, index) in fileHeadings" :key="index" :value="index">
                  {{ option }}
                </option>
              </o-select>
            </o-field>
            <o-field>
              <template #label>
                {{ $t('fuelsubtype') }}
                <o-tooltip variant="dark" label="Clear selection">
                  <o-button
                    variant="ghost"
                    size="small"
                    icon-pack="fas"
                    icon-right="arrow-rotate-left"
                    @click="clearHeadingProperty('fuelSubType')"
                  ></o-button>
                </o-tooltip>
              </template>
              <o-select v-model="fileHeadingMap.fuelSubType" expanded>
                <option v-for="(option, index) in fileHeadings" :key="index" :value="index">
                  {{ option }}
                </option>
              </o-select>
            </o-field>
            <o-field :label="$t('quantity')">
              <o-select v-model="fileHeadingMap.fuelQuantity" expanded required>
                <option v-for="(option, index) in fileHeadings" :key="index" :value="index">
                  {{ option }}
                </option>
              </o-select>
            </o-field>
            <o-field :label="$t('per', [$t('price'), $t('unit.short.' + selectedVehicle.fuelUnitDetail.key)])">
              <o-select v-model.number="fileHeadingMap.perUnitPrice" expanded required>
                <option v-for="(option, index) in fileHeadings" :key="index" :value="index">
                  {{ option }}
                </option>
              </o-select>
            </o-field>
            <o-field :label="$t('totalamountpaid')">
              <o-select v-model.number="fileHeadingMap.totalAmount" expanded required>
                <option :value="-1">Calculated</option>
                <option v-for="(option, index) in fileHeadings" :key="index" :value="index">
                  {{ option }}
                </option>
              </o-select>
            </o-field>
            <o-field :label="$t('odometer')">
              <o-select v-model.number="fileHeadingMap.odoReading" expanded required>
                <option v-for="(option, index) in fileHeadings" :key="index" :value="index">
                  {{ option }}
                </option>
              </o-select>
            </o-field>
            <o-field :label="$t('tankpartialfull')">
              <div class="buttons has-addons">
                <o-button :variant="!invertFullTank ? 'primary' : undefined" @click="invertFullTank = false">{{
                  $t('fulltank')
                }}</o-button>
                <o-button :variant="invertFullTank ? 'primary' : undefined" @click="invertFullTank = true">{{
                  $t('partialfillup')
                }}</o-button>
              </div>
            </o-field>
            <o-field>
              <o-select v-model="fileHeadingMap.isTankFull" required @update:model-value="$nextTick(checkFieldString)">
                <option v-for="(option, index) in fileHeadings" :key="index" :value="index">
                  {{ option }}
                </option>
              </o-select>
            </o-field>
            <span v-if="isFullTankString === true">
              <o-field label="Value when tank is filled">
                <o-input v-model="filledValueString"></o-input>
              </o-field>
              <o-field label="Value when tank was not completely filled">
                <o-input v-model="notFilledValueString"></o-input>
              </o-field>
            </span>
            <o-field>
              <template #label>
                {{ $t('missedfillup') }}
                <o-tooltip variant="dark" label="Clear selection">
                  <o-button
                    variant="ghost"
                    size="small"
                    icon-pack="fas"
                    icon-right="arrow-rotate-left"
                    @click="clearHeadingProperty('hasMissedFillup')"
                  ></o-button>
                </o-tooltip>
              </template>
              <o-select v-model="fileHeadingMap.hasMissedFillup">
                <option v-for="(option, index) in fileHeadings" :key="index" :value="index">
                  {{ option }}
                </option>
              </o-select>
            </o-field>
            <o-field>
              <template #label>
                {{ $t('fillingstation') }}
                <o-tooltip variant="dark" label="Clear selection">
                  <o-button
                    variant="ghost"
                    size="small"
                    icon-pack="fas"
                    icon-right="arrow-rotate-left"
                    @click="clearHeadingProperty('fillingStation')"
                  ></o-button>
                </o-tooltip>
              </template>
              <o-select v-model="fileHeadingMap.fillingStation">
                <option v-for="(option, index) in fileHeadings" :key="index" :value="index">
                  {{ option }}
                </option>
              </o-select>
            </o-field>
            <o-field>
              <template #label>
                {{ $t('comments') }}
                <o-tooltip variant="dark" label="Clear selection">
                  <o-button
                    variant="ghost"
                    size="small"
                    icon-pack="fas"
                    icon-right="arrow-rotate-left"
                    @click="clearHeadingProperty('comments')"
                  ></o-button>
                </o-tooltip>
              </template>
              <o-select v-model="fileHeadingMap.comments" multiple expanded>
                <option v-for="(option, index) in fileHeadings" :key="index" :value="index">
                  {{ option }}
                </option>
              </o-select>
            </o-field>
            <br />
            <o-field>
              <o-button type="submit" variant="primary" :label="$t('import')" expanded />
            </o-field>
          </span>
        </form>
      </div>
    </div>
    <article v-if="errors.length" class="message is-danger">
      <div class="message-body">
        <ul>
          <li v-for="error in errors" :key="error">{{ error }}</li>
        </ul>
      </div>
    </article>
  </Layout>
</template>
