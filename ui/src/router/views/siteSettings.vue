<script>
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { currencyName } from '@utils/currency'
import { toastError, toastSuccess } from '@utils/notify'

export default {
  components: { Layout },
  props: {
    user: {
      type: Object,
      required: true,
    },
    settings: {
      type: Object,
      required: true,
    },
  },
  data() {
    return {
      settingsModel: {
        currency: this.settings.currency,
        distanceUnit: this.settings.distanceUnit,
      },
      tryingToSave: false,
    }
  },
  head() {
    return { title: this.$t('menu.sitesettings') }
  },
  computed: {
    ...mapState(useVehiclesStore, ['currencyMasters', 'distanceUnitMasters']),
  },
  methods: {
    currencyName,
    saveSettings() {
      this.tryingToSave = true
      useUtilsStore()
        .saveSettings({ settings: this.settingsModel })
        .then(() => {
          toastSuccess(this.$t('settingssaved'))
        })
        .catch((ex) => {
          toastError(ex)
        })
        .finally(() => {
          this.tryingToSave = false
        })
    },
  },
}
</script>

<template>
  <Layout>
    <div class="">
      <div class="columns">
        <div class="column">
          <h1 class="title">{{ $t('menu.sitesettings') }}</h1>
          <h1 class="subtitle">
            {{ $t('sitesettingdesc') }}
          </h1>
        </div>
      </div>
    </div>
    <br />
    <form class="" @submit.prevent="saveSettings">
      <o-field :label="$t('currency')">
        <o-select v-model="settingsModel.currency" :placeholder="$t('currency')" required expanded>
          <option v-for="option in currencyMasters" :key="option.code" :value="option.code">
            {{ currencyName(option.code) }}
          </option>
        </o-select>
      </o-field>
      <o-field :label="$t('distanceunit')">
        <o-select v-model.number="settingsModel.distanceUnit" :placeholder="$t('distanceunit')" required expanded>
          <option v-for="(option, key) in distanceUnitMasters" :key="key" :value="Number(key)">
            {{ `${$t('unit.long.' + option.key)} (${$t('unit.short.' + option.key)})` }}
          </option>
        </o-select>
      </o-field>
      <br />
      <o-field>
        <o-button type="submit" :disabled="tryingToSave" variant="primary" expanded> {{ $t('save') }}</o-button>
      </o-field>
    </form>
  </Layout>
</template>
