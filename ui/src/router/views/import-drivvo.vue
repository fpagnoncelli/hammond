<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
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
  head: {
    title: 'Import Drivvo',
    meta: [{ name: 'description', content: 'The Import Drivvo page.' }],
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
      return this.isMobile ? 'Choose Photo' : 'Choose CSV'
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
          toastSuccess('Data Imported Successfully')
          this.file = null
          setTimeout(() => this.$router.push({ name: 'home' }), 1000)
        })
        .catch((ex) => {
          toastError('There was some issue with importing the file. Please check the error message')
          if (ex.response && ex.response.data.errors) {
            this.errors = ex.response.data.errors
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
        <h1 class="title">Import from Drivvo</h1>
      </div>
    </div>
    <br />
    <div class="columns">
      <div class="column">
        <p class="subtitle"> Steps to import data from Drivvo</p>
        <ol>
          <li>Export your data from Drivvo in the CSV format.</li>
          <li
            >Select the vehicle the exported data is for. You may need to create the vehicle in Hammond first if you
            haven't already done so</li
          >
          <li
            >Make sure that the <u>Currency</u> and <u>Distance Unit</u> are set correctly in Hammond. Drivvo does not
            include this information in their export, instead Hammond will use the values set for the user.</li
          >
          <li>Similiarly, make sure that the <u>Fuel Unit</u> and <u>Fuel Type</u> are correctly set in the Vehicle.</li>
          <li>Once you have checked all these points, select the vehicle and import the CSV below.</li>
          <li><b>Make sure that you do not import the file again as that will create repeat entries.</b></li>
        </ol>
      </div>
    </div>
    <p
      ><b>PS:</b> If you have <em>'income'</em> and <em>'trips'</em> in your export, they will not be imported to
      Hammond. The fields <em>'Second fuel'</em> and <em>'Third fuel'</em> are are are also ignored as the use case for
      these is not understood by us. If you have a use case for this, please open a issue on
      <a href="https://github.com/fpagnoncelli/hammond/issues">issue tracker</a>
    </p>
    <div class="section box">
      <div class="columns is-multiline">
        <div class="column is-full">
          <p class="subtitle">Choose the vehicle, then select the Drivvo CSV and press the import button.</p>
        </div>
        <div class="column is-full is-flex is-align-content-center">
          <form @submit.prevent="importDrivvo">
            <div class="columns">
              <div class="column">
                <o-field label="Vehicle">
                  <o-select v-model="selectedVehicle" placeholder="Select Vehicle" required>
                    <option v-for="vehicle in myVehicles" :key="vehicle.id" :value="vehicle.id">{{
                      vehicle.nickname
                    }}</option>
                  </o-select>
                </o-field>
              </div>
              <div class="column">
                <o-field>
                  <o-tooltip label="Whether to import the location for fillups and services or not." multiline>
                    <o-checkbox v-model="importLocation">Import Location?</o-checkbox>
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
                  Import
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
