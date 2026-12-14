<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { importErrorText } from '@utils/error-text'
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
      selectedVehicle: undefined,
      tryingToCreate: false,
      errors: [],
      importLocation: true,
    }
  },
  head() {
    return { title: this.$t('importfrom', ['Drivvo']) }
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
      return this.$t('choosecsv')
    },
  },
  methods: {
    importDrivvo() {
      if (this.file == null) {
        return
      }
      this.tryingToCreate = true
      const formData = new FormData()
      formData.append('vehicleID', this.selectedVehicle)
      formData.append('importLocation', this.importLocation)
      formData.append('file', this.file, this.file.name)
      axios
        .post(`/api/import/drivvo`, formData)
        .then(() => {
          toastSuccess(this.$t('importsuccessfull'))
          this.file = null
          setTimeout(() => this.$router.push({ name: 'home' }), 1000)
        })
        .catch((ex) => {
          toastError(this.$t('importerror'))
          if (ex.response && ex.response.data.errors) {
            this.errors = ex.response.data.errors.map(importErrorText)
          }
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
    <div class="columns box">
      <div class="column">
        <h1 class="title">{{ $t('importfrom', ['Drivvo']) }}</h1>
      </div>
    </div>
    <br />
    <div class="columns">
      <div class="column">
        <p class="subtitle">{{ $t('stepstoimport', { name: 'Drivvo' }) }}</p>
        <ol>
          <li>{{ $t('importhintdrivvovehicle') }}</li>
          <!-- eslint-disable-next-line vue/no-v-html -- translation text from our own locale files -->
          <li v-html="$t('importhintcurrdist')"></li>
          <!-- eslint-disable-next-line vue/no-v-html -- translation text from our own locale files -->
          <li v-html="$t('importhintunits')"></li>
          <li>{{ $t('importhintdrivvoignored') }}</li>
          <li>{{ $t('checkpointsimportcsv') }}</li>
          <li>
            <b>{{ $t('dontimportagain') }}</b>
          </li>
        </ol>
      </div>
    </div>
    <div class="section box">
      <div class="columns is-multiline">
        <div class="column is-full">
          <p class="subtitle">{{ $t('choosecsvimport', { name: 'Drivvo' }) }}</p>
        </div>
        <div class="column is-full is-flex is-align-content-center">
          <form @submit.prevent="importDrivvo">
            <div class="columns">
              <div class="column">
                <o-field :label="$t('vehicle')">
                  <o-select v-model="selectedVehicle" :placeholder="$t('selectvehicle')" required>
                    <option v-for="vehicle in myVehicles" :key="vehicle.id" :value="vehicle.id">{{
                      vehicle.nickname
                    }}</option>
                  </o-select>
                </o-field>
              </div>
              <div class="column">
                <o-field>
                  <o-tooltip :label="$t('importlocationhint')" multiline>
                    <o-checkbox v-model="importLocation">{{ $t('importlocation') }}</o-checkbox>
                  </o-tooltip>
                </o-field>
              </div>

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
                <o-button type="submit" :disabled="tryingToCreate" variant="primary" class="control">
                  {{ $t('import') }}
                </o-button>
              </div>
            </div>
          </form>
        </div>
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
