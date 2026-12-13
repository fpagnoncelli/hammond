<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import CurrencyAutocomplete from '@components/currencyAutocomplete.vue'
import { availableLanguages } from '@src/i18n'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { toastError, toastSuccess } from '@utils/notify'
import { setTheme, theme, themes } from '@utils/theme'

export default {
  components: { Layout, CurrencyAutocomplete },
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
  head: {
    title: 'Settings',
  },
  computed: {
    ...mapState(useVehiclesStore, ['distanceUnitMasters']),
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
        .then(() => {
          toastSuccess('Password changed successfully. You will be logged out now.')
          this.$router.push({ name: 'logout' }).catch((err) => console.log('error:', err))
        })
        .catch((ex) => {
          let errorMessage = ex.message
          if (ex.response && ex.response.data?.errors?.changePassword) {
            errorMessage = ex.response.data.errors.changePassword
          }
          toastError(errorMessage)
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
            <o-select v-model.number="settingsModel.distanceUnit" placeholder="Distance Unit" required expanded>
              <option v-for="(option, key) in distanceUnitMasters" :key="key" :value="Number(key)">
                {{ `${$t('unit.long.' + option.key)} (${$t('unit.short.' + option.key)})` }}
              </option>
            </o-select>
          </o-field>
          <o-field :label="$t('dateformat')">
            <o-select v-model="settingsModel.dateFormat" placeholder="Date Format" required expanded>
              <option v-for="option in dateFormatMasters" :key="option" :value="option">
                {{ `${option}` }}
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
        <form class="box" @submit.prevent="changePassword">
          <h1 class="subtitle">{{ $t('changepassword') }}</h1>
          <o-field :label="$t('oldpassword')">
            <o-input v-model="changePassModel.old" required minlength="6" password-reveal type="password"></o-input>
          </o-field>
          <o-field :label="$t('newpassword')">
            <o-input v-model="changePassModel.new" required minlength="6" password-reveal type="password"></o-input>
          </o-field>
          <o-field :label="$t('repeatnewpassword')">
            <o-input v-model="changePassModel.renew" required minlength="6" password-reveal type="password"></o-input>
          </o-field>
          <p v-if="!passwordValid" class="help is-danger">{{ $t('passworddontmatch') }}</p>
          <o-field>
            <o-button type="submit" :disabled="!passwordValid" variant="primary" expanded>
              {{ $t('changepassword') }}
            </o-button>
          </o-field>
        </form>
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
              <td>Website</td>
              <td><a href="https://github.com/fpagnoncelli/hammond" target="_blank">https://github.com/fpagnoncelli/hammond</a></td>
            </tr>
            <tr>
              <td>{{ $t('foundabug') }}</td>
              <td>
                <a
                  href="https://github.com/fpagnoncelli/hammond/issues?q=is%3Aissue+is%3Aopen+sort%3Aupdated-desc"
                  target="_blank"
                  rel="noopener noreferrer"
                  >Report here</a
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
                  >Request here</a
                >
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </Layout>
</template>
