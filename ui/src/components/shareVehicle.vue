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
        axios.post(url, {})
      } else {
        axios.delete(url)
      }
    },
    transferVehicle(model) {
      if (!model.isShared) {
        return
      }
      confirmDialog({
        title: this.$t('transfervehicle'),
        message: 'Are you sure you want to do this? You will lose ownership and all editing rights if you confirm.',
        cancelText: 'Cancel',
        confirmText: 'Go Ahead',
        onConfirm: () => {
          const url = `/api/vehicles/${this.vehicle.id}/users/${model.id}/transfer`
          axios
            .post(url, {})
            .then(() => {
              toastSuccess('Vehicle Transferred Successfully')
              setTimeout(() => {
                this.$router.go()
              }, 3000)
            })
            .catch((ex) => {
              toastError(ex.message)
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
          <o-field>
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
