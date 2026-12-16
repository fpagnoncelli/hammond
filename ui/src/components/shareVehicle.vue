<script>
import axios from 'axios'
import { useUsersStore } from '@state/users'
import { useVehiclesStore } from '@state/vehicles'
import { confirmDialog, toastError, toastSuccess } from '@utils/notify'

export default {
  props: {
    vehicle: {
      type: Object,
      required: true,
    },
  },
  emits: ['close'],
  data() {
    return {
      models: [],
    }
  },
  mounted() {
    useUsersStore()
      .users()
      .then((allUsers) =>
        useVehiclesStore()
          .fetchUsersByVehicleId({ vehicleId: this.vehicle.id })
          .then((data) => {
            const arr = (allUsers || []).map((user) => {
              const mappedUser = data.find((x) => x.userId === user.id)
              return {
                id: user.id,
                name: user.name,
                isShared: !!mappedUser,
                isOwner: mappedUser ? mappedUser.isOwner : false,
                access: mappedUser?.access || '',
              }
            })
            // Same order as lodash sortBy(arr, ['isOwner', 'name']).
            this.models = arr.sort((a, b) => a.isOwner - b.isOwner || (a.name > b.name) - (a.name < b.name))
          })
      )
      .catch((err) => console.log(err))
  },
  methods: {
    changeShareStatus(model, isShared) {
      model.isShared = isShared
      const url = `/api/vehicles/${this.vehicle.id}/users/${model.id}`
      if (model.isShared) {
        axios.post(url, { access: model.access }).catch(toastError)
      } else {
        axios.delete(url)
      }
    },
    changeAccess(model, access) {
      model.access = access
      axios
        .post(`/api/vehicles/${this.vehicle.id}/users/${model.id}`, { access })
        .then(() => toastSuccess(this.$t('sharing.saved')))
        .catch(toastError)
    },
    transferVehicle(model) {
      if (!model.isShared) {
        return
      }
      confirmDialog({
        title: this.$t('transfervehicle'),
        message: this.$t('transferconfirm'),
        cancelText: this.$t('cancel'),
        confirmText: this.$t('confirm'),
        onConfirm: () => {
          const url = `/api/vehicles/${this.vehicle.id}/users/${model.id}/transfer`
          axios
            .post(url, {})
            .then(() => {
              toastSuccess(this.$t('vehicletransferred'))
              setTimeout(() => {
                this.$router.go()
              }, 3000)
            })
            .catch((ex) => {
              toastError(ex)
            })
        },
      })
    },
  },
}
</script>

<template>
  <div class="box" style="max-width: 600px">
    <h1 class="subtitle">{{ $t('share') }} {{ vehicle.nickname }}</h1>
    <section>
      <div v-for="model in models" :key="model.id" class="columns is-mobile">
        <div class="column is-one-third">
          <o-field>
            <o-switch
              :model-value="model.isShared"
              :disabled="model.isOwner"
              @update:model-value="changeShareStatus(model, $event)"
            >
              {{ model.name }}
            </o-switch>
          </o-field>
        </div>
        <div class="column is-three-quarters">
          <o-field v-if="model.isShared && !model.isOwner" grouped>
            <o-select :model-value="model.access" size="small" @update:model-value="changeAccess(model, $event)">
              <option value="">{{ $t('sharing.full') }}</option>
              <option value="fillups">{{ $t('sharing.fillups') }}</option>
              <option value="read">{{ $t('sharing.read') }}</option>
            </o-select>
            <o-button
              v-if="model.isShared && !model.isOwner"
              variant="primary"
              size="small"
              @click="transferVehicle(model)"
              >{{ $t('makeowner') }}</o-button
            >
          </o-field>
        </div>
      </div>
    </section>
  </div>
</template>
