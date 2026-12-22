<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import CropButton from '@components/cropButton.vue'
import { useUsersStore } from '@state/users'
import { useVehiclesStore } from '@state/vehicles'
import { toastError, toastSuccess } from '@utils/notify'
import { tankOf } from '@utils/mileage'
import { smallPhoto } from '@utils/photo'

export default {
  components: { CropButton, Layout },
  props: {
    vehicle: {
      type: Object,
      required: false,
      default() {
        return {}
      },
    },
  },
  data() {
    return {
      authError: null,
      tryingToCreate: false,
      vehicleModel: this.getEmptyVehicle(this.vehicle),
      // What the photo was made from, to crop it in full quality.
      photoFile: null,
      fuelSubTypes: [],
    }
  },
  head() {
    return { title: this.pageTitle }
  },
  computed: {
    pageTitle() {
      return this.$t(this.vehicle.id ? 'editvehicle' : 'createvehicle')
    },
    // The tanks to give a capacity to: one, or one per fuel subtype already used.
    tanks() {
      if (!this.vehicleModel.separateTanks) return [{ key: '', name: '' }]
      const tanks = new Map()
      for (const fuelSubType of this.fuelSubTypes) {
        if (tankOf({ fuelSubType })) tanks.set(tankOf({ fuelSubType }), fuelSubType.trim())
      }
      for (const key of Object.keys(this.vehicleModel.tankCapacities)) {
        if (key && !tanks.has(key)) tanks.set(key, key)
      }
      return [...tanks].map(([key, name]) => ({ key, name }))
    },
    ...mapState(useUsersStore, ['me']),
    ...mapState(useVehiclesStore, ['fuelUnitMasters', 'fuelTypeMasters', 'vehicles']),
  },
  async mounted() {
    if (this.vehicle.id) {
      useVehiclesStore()
        .fetchFuelSubtypesByVehicleId({ vehicleId: this.vehicle.id })
        .then((data) => (this.fuelSubTypes = data || []))
        .catch((err) => console.log(err))
    }
    if (!this.vehicle.photo) return
    const blob = await (await fetch(this.vehicle.photo)).blob()
    this.photoFile ||= new File([blob], 'photo.jpg', { type: blob.type })
  },
  methods: {
    getEmptyVehicle(veh) {
      if (!veh || !veh.id) {
        return {
          fuelUnit: undefined,
          fuelType: undefined,
          registration: '',
          vin: '',
          nickname: '',
          engineSize: null,
          make: '',
          model: '',
          yearOfManufacture: null,
          separateTanks: false,
          notes: '',
          isArchived: false,
          photo: '',
          tankCapacities: {},
          purchasePrice: null,
          purchaseOdo: null,
          salePrice: null,
          usesHours: false,
        }
      }
      return {
        fuelUnit: veh.fuelUnit,
        fuelType: veh.fuelType,
        registration: veh.registration,
        vin: veh.vin,
        nickname: veh.nickname,
        engineSize: veh.engineSize,
        make: veh.make,
        model: veh.model,
        yearOfManufacture: veh.yearOfManufacture,
        separateTanks: veh.separateTanks,
        notes: veh.notes,
        isArchived: veh.isArchived,
        photo: veh.photo,
        tankCapacities: { ...veh.tankCapacities },
        usesHours: !!veh.usesHours,
        purchasePrice: veh.purchasePrice || null,
        purchaseOdo: veh.purchaseOdo || null,
        salePrice: veh.salePrice || null,
      }
    },
    async choosePhoto({ target }) {
      const [file] = target.files
      if (file) await this.setPhoto(file)
      target.value = ''
    },
    async setPhoto(file) {
      try {
        this.vehicleModel.photo = await smallPhoto(file)
        this.photoFile = file
      } catch (err) {
        toastError(this.$t('badphoto'))
      }
    },
    createVehicle() {
      this.tryingToCreate = true
      this.vehicleModel.userId = this.me.id
      const isEdit = !!this.vehicle.id
      const tankCapacities = Object.fromEntries(
        Object.entries(this.vehicleModel.tankCapacities).filter(([, capacity]) => capacity > 0)
      )
      const body = { ...this.vehicleModel, tankCapacities }
      for (const key of ['purchasePrice', 'purchaseOdo', 'salePrice']) body[key] = Number(body[key]) || 0
      const request = isEdit ? axios.put(`/api/vehicles/${this.vehicle.id}`, body) : axios.post(`/api/vehicles`, body)
      request
        .then(() => {
          toastSuccess(this.$t('vehiclesavedsuccessfully'))
          if (!isEdit) {
            this.vehicleModel = this.getEmptyVehicle()
          }
          // Keep the vehicle list (home page, selects) up to date.
          useVehiclesStore().fetchVehicles()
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
      <div class="column is-three-quarters">
        <h1 class="title">{{ pageTitle }}</h1>
      </div>
      <div class="column is-one-quarter">
        <o-button tag="router-link" variant="primary" to="/">
          {{ $t('back') }}
        </o-button>
      </div>
    </div>
    <form @submit.prevent="createVehicle">
      <o-field :label="$t('nickname') + `*`">
        <o-input v-model="vehicleModel.nickname" type="text" expanded required></o-input>
      </o-field>
      <o-field :label="$t('registration') + `*`">
        <o-input v-model="vehicleModel.registration" type="text" expanded required></o-input>
      </o-field>
      <o-field :label="$t('vin')">
        <o-input v-model="vehicleModel.vin" type="text" expanded></o-input>
      </o-field>
      <o-field :label="$t('fueltype') + `*`">
        <o-select v-model.number="vehicleModel.fuelType" :placeholder="$t('fueltype')" required expanded>
          <option v-for="(option, key) in fuelTypeMasters" :key="key" :value="Number(key)">
            {{ $t('fuel.' + option.key) }}
          </option>
        </o-select>
      </o-field>

      <o-field :label="$t('fuelunit') + `*`">
        <o-select v-model.number="vehicleModel.fuelUnit" :placeholder="$t('fuelunit')" required expanded>
          <option v-for="(option, key) in fuelUnitMasters" :key="key" :value="Number(key)">
            {{ $t('unit.long.' + option.key) }}
          </option>
        </o-select>
      </o-field>

      <o-field :label="$t('make') + `*`">
        <o-input v-model="vehicleModel.make" type="text" required expanded></o-input>
      </o-field>
      <o-field :label="$t('model') + `*`">
        <o-input v-model="vehicleModel.model" type="text" required expanded></o-input>
      </o-field>
      <o-field :label="$t('yearmanufacture') + `*`">
        <o-input v-model.number="vehicleModel.yearOfManufacture" type="number" expanded></o-input>
      </o-field>
      <o-field :label="$t('enginesize')">
        <o-input v-model.number="vehicleModel.engineSize" type="number" expanded></o-input>
      </o-field>
      <o-field :message="$t('useshourshint')">
        <o-checkbox v-model="vehicleModel.usesHours">{{ $t('useshours') }}</o-checkbox>
      </o-field>
      <o-field :message="$t('separatetankshint')">
        <o-checkbox v-model="vehicleModel.separateTanks">{{ $t('separatetanks') }}</o-checkbox>
      </o-field>
      <o-field v-for="tank in tanks" :key="tank.key" :label="`${$t('tankcapacity')} ${tank.name}`">
        <o-input v-model.number="vehicleModel.tankCapacities[tank.key]" type="number" min="0" step="any" expanded></o-input>
      </o-field>
      <p v-if="!tanks.length" class="help mb-4">{{ $t('tankcapacitylater') }}</p>
      <o-field grouped group-multiline :message="$t('ownership.hint')">
        <o-field :label="$t('ownership.purchaseprice')" expanded>
          <o-input v-model.number="vehicleModel.purchasePrice" type="number" min="0" step="any" expanded></o-input>
        </o-field>
        <o-field :label="$t('ownership.purchaseodo')" expanded>
          <o-input v-model.number="vehicleModel.purchaseOdo" type="number" min="0" expanded></o-input>
        </o-field>
        <o-field :label="$t('ownership.saleprice')" expanded>
          <o-input v-model.number="vehicleModel.salePrice" type="number" min="0" step="any" expanded></o-input>
        </o-field>
      </o-field>
      <o-field :label="$t('comments')">
        <o-input v-model="vehicleModel.notes" type="textarea" :placeholder="$t('vehiclenoteshint')" expanded></o-input>
      </o-field>
      <o-field :label="$t('photo')">
        <div>
          <img v-if="vehicleModel.photo" :src="vehicleModel.photo" :alt="vehicleModel.nickname" class="photo mb-2" />
          <div class="buttons">
            <label class="button">
              {{ $t('uploadphoto') }}
              <input type="file" accept="image/*" class="is-sr-only" @change="choosePhoto" />
            </label>
            <CropButton v-if="vehicleModel.photo" :model-value="photoFile" @update:model-value="setPhoto" />
            <o-button v-if="vehicleModel.photo" @click="vehicleModel.photo = ''">{{ $t('removephoto') }}</o-button>
          </div>
        </div>
      </o-field>
      <o-field v-if="vehicle.id" :message="$t('archivedhint')">
        <o-checkbox v-model="vehicleModel.isArchived">{{ $t('archived') }}</o-checkbox>
      </o-field>

      <br />
      <o-field>
        <o-button type="submit" :disabled="tryingToCreate" variant="primary" expanded>
          <BaseIcon v-if="tryingToCreate" name="sync" spin />
          <span v-else>{{ $t('save') }}</span>
        </o-button>
        <p v-if="authError">
          {{ $t('loginerror') }}
        </p>
      </o-field>
    </form>
  </Layout>
</template>

<style scoped>
.photo {
  display: block;
  max-height: 200px;
}
</style>
