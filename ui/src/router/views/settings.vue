<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import CurrencyAutocomplete from '@components/currencyAutocomplete.vue'
import NotificationSettings from '@components/notificationSettings.vue'
import ApiKeys from '@components/apiKeys.vue'
import TwoStepLogin from '@components/twoStepLogin.vue'
import { availableLanguages } from '@src/i18n'
import { useAuthStore } from '@state/auth'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { toastError, toastSuccess } from '@utils/notify'
import { setTheme, theme, themes } from '@utils/theme'

export default {
  components: { Layout, CurrencyAutocomplete, NotificationSettings, ApiKeys, TwoStepLogin },
  props: {
    user: {
      type: Object,
      required: true,
    },
    me: {
      type: Object,
      required: true,
    },
  },
  data() {
    return {
      // Set by the Docker build (VERSION build argument).
      appVersion: import.meta.env.VITE_APP_VERSION || 'dev',
      settingsModel: {
        currency: this.me.currency,
        distanceUnit: this.me.distanceUnit,
        dateFormat: this.me.dateFormat,
        language: this.me.language || '',
        defaultVehicleId: this.me.defaultVehicleId || '',
      },
      availableLanguages,
      themes,
      tryingToSave: false,
      tryingToSavePass: false,
      changePassModel: {
        old: '',
        new: '',
        renew: '',
      },
      dateFormatMasters: ['dd/MM/yyyy', 'MM/dd/yyyy', 'yyyy/MM/dd'],
    }
  },
  head() {
    return { title: this.$t('menu.settings') }
  },
  computed: {
    ...mapState(useVehiclesStore, ['distanceUnitMasters', 'activeVehicles']),
    theme: {
      get: () => theme.value,
      set: setTheme,
    },
    passwordValid() {
      if (this.changePassModel.new === '' || this.changePassModel.renew === '') {
        return true
      }
      return this.changePassModel.new === this.changePassModel.renew
    },
  },
  methods: {
    changePassword() {
      if (!this.passwordValid) {
        return
      }
      this.tryingToSavePass = true

      axios
        .post('/api/changePassword', {
          oldPassword: this.changePassModel.old,
          newPassword: this.changePassModel.new,
        })
        .then(({ data }) => {
          // This session goes on until the logout, which turns the notifications off.
          useAuthStore().setCurrentUser(data)
          toastSuccess(this.$t('passwordchanged'))
          this.$router.push({ name: 'logout' }).catch((err) => console.log('error:', err))
        })
        .catch((ex) => {
          toastError(ex)
        })
        .finally(() => {
          this.tryingToSavePass = false
        })
    },
    saveSettings() {
      this.tryingToSave = true
      useUtilsStore()
        .saveUserSettings({ settings: this.settingsModel })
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
    <h1 class="title">{{ $t('yoursettings') }}</h1>
    <div class="columns">
      <div class="column">
        <form class="box" @submit.prevent="saveSettings">
          <h1 class="subtitle">
            {{ $t('settingdesc') }}
          </h1>
          <o-field :label="$t('currency')">
            <CurrencyAutocomplete v-model="settingsModel.currency" :placeholder="$t('currency')" required />
          </o-field>
          <o-field :label="$t('distanceunit')">
            <o-select v-model.number="settingsModel.distanceUnit" :placeholder="$t('distanceunit')" required expanded>
              <option v-for="(option, key) in distanceUnitMasters" :key="key" :value="Number(key)">
                {{ `${$t('unit.long.' + option.key)} (${$t('unit.short.' + option.key)})` }}
              </option>
            </o-select>
          </o-field>
          <o-field :label="$t('dateformat')">
            <o-select v-model="settingsModel.dateFormat" expanded>
              <option value="">{{ $t('dateformatauto') }}</option>
              <option v-for="option in dateFormatMasters" :key="option" :value="option">
                {{ `${option}` }}
              </option>
            </o-select>
          </o-field>
          <o-field :label="$t('defaultvehicle')" :message="$t('defaultvehiclehint')">
            <o-select v-model="settingsModel.defaultVehicleId" expanded>
              <option value="">{{ $t('none') }}</option>
              <option v-for="option in activeVehicles" :key="option.id" :value="option.id">
                {{ option.nickname }}
              </option>
            </o-select>
          </o-field>
          <o-field :label="$t('language')">
            <o-select v-model="settingsModel.language" expanded>
              <option value="">{{ $t('languageauto') }}</option>
              <option v-for="option in availableLanguages" :key="option.code" :value="option.code">
                {{ option.name }}
              </option>
            </o-select>
          </o-field>
          <o-field :label="$t('theme')" :message="$t('themehint')">
            <o-select v-model="theme" expanded>
              <option v-for="option in themes" :key="option" :value="option">{{ $t(`themes.${option}`) }}</option>
            </o-select>
          </o-field>
          <br />
          <o-field>
            <o-button type="submit" :disabled="tryingToSave" variant="primary" expanded> {{ $t('save') }} </o-button>
          </o-field>
        </form>
      </div>
      <div class="column">
        <div v-if="me.managedBy" class="box">{{ $t('managedby', { provider: me.managedBy }) }}</div>
        <form v-else class="box" @submit.prevent="changePassword">
          <h1 class="subtitle">{{ $t('changepassword') }}</h1>
          <o-field :label="$t('oldpassword')">
            <o-input v-model="changePassModel.old" required password-reveal type="password"></o-input>
          </o-field>
          <o-field :label="$t('newpassword')">
            <o-input v-model="changePassModel.new" required minlength="8" password-reveal type="password"></o-input>
          </o-field>
          <o-field :label="$t('repeatnewpassword')">
            <o-input v-model="changePassModel.renew" required minlength="8" password-reveal type="password"></o-input>
          </o-field>
          <p v-if="!passwordValid" class="help is-danger">{{ $t('passworddontmatch') }}</p>
          <o-field>
            <o-button type="submit" :disabled="!passwordValid" variant="primary" expanded>
              {{ $t('changepassword') }}
            </o-button>
          </o-field>
        </form>
        <NotificationSettings :me="me" />
        <ApiKeys />
        <TwoStepLogin :me="me" />
      </div>
    </div>
    <hr />
    <div class="columns">
      <div class="twelve">
        <h3 class="title">{{ $t('moreinfo') }}</h3>
        <table class="table is-hoverable">
          <tbody>
            <tr>
              <td>{{ $t('currentversion') }}</td>
              <td>{{ appVersion }}</td>
            </tr>
            <tr>
              <td>{{ $t('website') }}</td>
              <td><a href="https://github.com/fpagnoncelli/hammond" target="_blank">https://github.com/fpagnoncelli/hammond</a></td>
            </tr>
            <tr>
              <td>{{ $t('foundabug') }}</td>
              <td>
                <a
                  href="https://github.com/fpagnoncelli/hammond/issues?q=is%3Aissue+is%3Aopen+sort%3Aupdated-desc"
                  target="_blank"
                  rel="noopener noreferrer"
                  >{{ $t('reporthere') }}</a
                >
              </td>
            </tr>
            <tr>
              <td>{{ $t('featurerequest') }}</td>
              <td>
                <a
                  href="https://github.com/fpagnoncelli/hammond/issues?q=is%3Aissue+is%3Aopen+sort%3Aupdated-desc"
                  target="_blank"
                  rel="noopener noreferrer"
                  >{{ $t('requesthere') }}</a
                >
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </Layout>
</template>
