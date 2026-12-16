<script>
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import CreateQuickEntry from '@components/createQuickEntry.vue'
import ReminderList from '@components/reminderList.vue'
import StatsWidget from '@components/statsWidget.vue'
import { useUsersStore } from '@state/users'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { formatCurrency } from '@utils/currency'
import { formatDate } from '@utils/format-date'

export default {
  components: { Layout, CreateQuickEntry, ReminderList, StatsWidget },
  props: {
    user: {
      type: Object,
      required: true,
    },
  },
  data() {
    return {
      // Which vehicle cards are expanded, by vehicle id.
      openCards: {},
    }
  },
  head() {
    return { title: this.$t('menu.home') }
  },
  computed: {
    ...mapState(useUsersStore, ['me']),
    ...mapState(useVehiclesStore, ['vehicles', 'activeVehicles', 'archivedVehicles', 'unprocessedQuickEntries']),
    ...mapState(useUtilsStore, ['isMobile']),
    // The default vehicle comes first.
    sortedVehicles() {
      const first = this.me.defaultVehicleId
      return [...this.activeVehicles].sort((a, b) => (b.id === first) - (a.id === first))
    },
    chunkedVehicles() {
      const chunks = []
      for (let i = 0; i < this.sortedVehicles.length; i += 3) {
        chunks.push(this.sortedVehicles.slice(i, i + 3))
      }
      return chunks
    },
  },
  methods: {
    formatDate,
    formatCurrency(number) {
      return formatCurrency(number, this.me.currency)
    },
    isOpen(vehicleId) {
      return this.openCards[vehicleId] ?? (!this.isMobile || vehicleId === this.me.defaultVehicleId)
    },
  },
}
</script>

<template>
  <Layout>
    <o-notification v-if="vehicles.length === 0" variant="warning" class="is-light">
      <div class="columns is-three-quarters">
        <div class="column">
          {{ $t('novehicles') }}
        </div>
        <div class="column is-one-quarter" :class="!isMobile ? 'has-text-right' : ''">
          <o-button variant="warning" tag="router-link" to="/vehicles/create">{{ $t('createnow') }}</o-button>
        </div>
      </div>
    </o-notification>
    <o-notification v-if="unprocessedQuickEntries.length" variant="warning" class="is-light">
      <div class="columns">
        <div class="column">
          {{ $t('unprocessedquickentries', [unprocessedQuickEntries.length], unprocessedQuickEntries.length) }}
        </div>
        <div class="column" :class="!isMobile ? 'has-text-right' : ''">
          <o-button variant="warning" size="small" tag="router-link" to="/quickEntries">{{ $t('show') }}</o-button>
        </div>
      </div>
    </o-notification>
    <ReminderList />
    <CreateQuickEntry />
    <StatsWidget :user="me" />
    <br />
    <section>
      <div class="columns" :class="isMobile ? 'has-text-centered' : ''">
        <div class="column is-three-quarters">
          <h1 class="title">{{ $t('yourvehicles') }}</h1>
        </div>
        <div class="column is-one-quarter buttons" :class="!isMobile ? 'has-text-right' : ''">
          <o-button variant="primary" tag="router-link" to="/vehicles/create">{{ $t('addvehicle') }}</o-button>
        </div>
      </div>

      <div v-if="activeVehicles.length">
        <div v-for="(vehicleChunk, index) in chunkedVehicles" :key="index" class="columns">
          <div v-for="vehicle in vehicleChunk" :key="vehicle.id" class="column is-4">
            <o-collapse
              animation="slide"
              class="card"
              :open="isOpen(vehicle.id)"
              @update:open="openCards[vehicle.id] = $event"
            >
              <template #trigger="props">
                <div class="card-header" role="button">
                  <div class="card-header-title">
                    <div>
                      {{ `${vehicle.nickname} - ${vehicle.registration}` }}
                      <o-icon v-if="vehicle.id === me.defaultVehicleId" icon="star" size="small" :title="$t('defaultvehicle')" />
                    </div>
                  </div>
                  <a class="card-header-icon">
                    <o-icon :icon="props.open ? 'angle-down' : 'angle-up'"></o-icon>
                  </a>
                </div>
              </template>
              <RouterLink v-if="vehicle.photo" :to="'/vehicles/' + vehicle.id">
                <img :src="vehicle.photo" :alt="vehicle.nickname" class="vehicle-photo" />
              </RouterLink>
              <div v-if="vehicle.fillups.length" class="card-content">
                <div class="content">
                  <div class="columns">
                    <div class="column is-one-third">{{ $t('lastfillup') }}</div>
                    <div class="column">
                      {{ formatDate(vehicle.fillups[0].date) }} <br />
                      {{ formatCurrency(vehicle.fillups[0].totalAmount) }}
                      ({{ `${vehicle.fillups[0].fuelQuantity} ${$t('unit.short.' + vehicle.fillups[0].fuelUnitDetail.key)}` }}
                      @ {{ formatCurrency(vehicle.fillups[0].perUnitPrice) }})
                    </div>
                  </div>

                  <div class="columns">
                    <div class="column is-one-third">{{ $t('odometer') }}</div>
                    <div class="column">
                      {{ vehicle.fillups[0].odoReading }}&nbsp;{{ (vehicle?.usesHours ? $t('hourshort') : $t('unit.short.' + me.distanceUnitDetail.key)) }}
                    </div>
                  </div>
                </div>
              </div>
              <footer class="card-footer">
                <RouterLink class="card-footer-item" :to="'/vehicles/' + vehicle.id">
                  {{ $t('details') }}
                </RouterLink>
                <RouterLink class="card-footer-item" :to="`/vehicles/${vehicle.id}/fillup`">
                  {{ $t('addfillup') }}
                </RouterLink>
                <RouterLink class="card-footer-item" :to="`/vehicles/${vehicle.id}/expense`">
                  {{ $t('addexpense') }}
                </RouterLink>
              </footer>
            </o-collapse>
          </div>
        </div>
      </div>
      <p v-if="archivedVehicles.length" class="mt-4">
        {{ $t('archivedvehicles') }}:
        <RouterLink v-for="vehicle in archivedVehicles" :key="vehicle.id" :to="`/vehicles/${vehicle.id}`" class="ml-2">{{
          vehicle.nickname
        }}</RouterLink>
      </p>
    </section>
  </Layout>
</template>

<style scoped>
.vehicle-photo {
  display: block;
  width: 100%;
  height: 180px;
  object-fit: cover;
}
</style>
