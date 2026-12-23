<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import CurrencyAutocomplete from '@components/currencyAutocomplete.vue'
import { useAuthStore } from '@state/auth'
import { useVehiclesStore } from '@state/vehicles'
import { toastError, toastSuccess } from '@utils/notify'

export default {
  components: { Layout, CurrencyAutocomplete },
  data() {
    return {
      migrationMode: '',
      url: '',
      testSuccess: false,
      connectionError: '',
      isWorking: false,
      importedUsers: [],
      registerModel: {
        name: '',
        email: '',
        password: '',
        distanceUnit: 1,
        currency: '',
      },
    }
  },
  head() {
    return { title: this.$t('init.title') }
  },
  computed: {
    ...mapState(useAuthStore, ['isInitialized']),
    ...mapState(useVehiclesStore, ['distanceUnitMasters']),
  },
  mounted() {
    useVehiclesStore().fetchMasters()
  },
  methods: {
    resetMigrationMode() {
      this.migrationMode = ''
      this.url = ''
      this.registerModel = {
        name: '',
        email: '',
        password: '',
        distanceUnit: 1,
        currency: 'INR',
      }
    },
    showSuccessModal() {
      toastSuccess(this.$t('init.fresh.success'), { duration: 10000, position: 'bottom' })
      setTimeout(() => {
        this.$router.push({ name: 'login' }).catch((err) => console.log('error:', err))
      }, 10000)
    },
    register() {
      this.isWorking = true
      axios
        .post('/api/auth/initialize', this.registerModel)
        .then((response) => {
          if (response.data.success) {
            useAuthStore()
              .systemInitialized()
              .then(() => {
                this.showSuccessModal()
              })
          }
        })
        .catch((ex) => {
          this.testSuccess = false
          toastError(ex)
        })
        .finally(() => (this.isWorking = false))
    },
    testConnection() {
      if (!this.url) {
        return
      }
      this.isWorking = true
      axios
        .post('/api/clarkson/check', { url: this.url })
        .then((response) => {
          this.testSuccess = response.data.canMigrate
          this.connectionError = this.testSuccess ? '' : response.data.message
        })
        .catch((ex) => {
          this.testSuccess = false
          toastError(ex)
        })
        .finally(() => (this.isWorking = false))
    },
    migrate() {
      if (!this.url) {
        return
      }
      this.isWorking = true
      axios
        .post('/api/clarkson/migrate', { url: this.url })
        .then(({ data }) => {
          this.importedUsers = data.users
          useAuthStore().systemInitialized()
        })
        .catch((ex) => {
          this.testSuccess = false
          toastError(ex)
        })
        .finally(() => (this.isWorking = false))
    },
  },
}
</script>

<template>
  <Layout>
    <div v-if="!migrationMode" class="box">
      <h1 class="title">{{ $t('init.migrateclarkson') }}</h1>
      <p>
        {{ $t('init.migrateclarksondesc') }}
      </p>
      <br />
      <o-field>
        <o-button variant="primary" @click="migrationMode = 'clarkson'">{{ $t('init.migrateclarkson') }}</o-button>
      </o-field>
    </div>
    <div v-if="!migrationMode" class="box">
      <h1 class="title">{{ $t('init.freshinstall') }}</h1>
      <p>
        {{ $t('init.freshinstalldesc') }}
      </p>
      <br />
      <o-field>
        <o-button variant="primary" @click="migrationMode = 'fresh'">{{ $t('init.freshinstall') }}</o-button>
      </o-field>
    </div>
    <div v-if="importedUsers.length" class="box content">
      <h1 class="title">{{ $t('init.migrateclarkson') }}</h1>
      <p role="status">{{ $t('init.clarkson.success') }}</p>
      <table class="table">
        <tbody>
          <tr v-for="user in importedUsers" :key="user.email">
            <td>{{ user.email }}</td>
            <td>
              <code>{{ user.password }}</code>
            </td>
          </tr>
        </tbody>
      </table>
      <o-button variant="primary" tag="router-link" to="/login">{{ $t('menu.login') }}</o-button>
    </div>
    <div v-else-if="migrationMode === 'clarkson'" class="box content">
      <h1 class="title">{{ $t('init.migrateclarkson') }}</h1>
      <!-- eslint-disable-next-line vue/no-v-html -- translation text from our own locale files -->
      <p v-html="$t('init.clarkson.desc')"></p>
      <o-notification v-if="connectionError" variant="danger" role="alert">
        {{ connectionError }}
      </o-notification>

      <o-field :label="$t('mysqlconnstr')">
        <o-input v-model="url" required></o-input>
      </o-field>

      <div class="buttons">
        <o-button v-if="!testSuccess" variant="primary" :disabled="isWorking" @click="testConnection">{{
          $t('testconn')
        }}</o-button>
        <o-button v-if="testSuccess" variant="success" :disabled="isWorking" @click="migrate">{{
          $t('migrate')
        }}</o-button>
        <o-button variant="danger" class="is-light" @click="resetMigrationMode">{{ $t('cancel') }}</o-button>
      </div>
    </div>
    <div v-if="migrationMode === 'fresh'" class="box content">
      <h1 class="title">{{ $t('init.fresh.setupadminuser') }}</h1>
      <form @submit.prevent="register">
        <o-field :label="$t('init.fresh.yourname')">
          <o-input v-model="registerModel.name" required></o-input>
        </o-field>
        <o-field :label="$t('init.fresh.youremail')">
          <o-input v-model="registerModel.email" type="email" required></o-input>
        </o-field>
        <o-field :label="$t('init.fresh.yourpassword')">
          <o-input v-model="registerModel.password" type="password" required minlength="8" password-reveal></o-input>
        </o-field>
        <o-field :label="$t('currency')">
          <CurrencyAutocomplete v-model="registerModel.currency" :placeholder="$t('currency')" required />
        </o-field>
        <o-field :label="$t('distanceunit')">
          <o-select v-model.number="registerModel.distanceUnit" :placeholder="$t('distanceunit')" required expanded>
            <option v-for="(option, key) in distanceUnitMasters" :key="key" :value="Number(key)">
              {{ `${$t('unit.long.' + option.key)} (${$t('unit.short.' + option.key)})` }}
            </option>
          </o-select>
        </o-field>
        <br />
        <div class="buttons">
          <o-button variant="primary" type="submit" :disabled="isWorking">{{ $t('save') }}</o-button>
          <o-button variant="danger" class="is-light" @click="resetMigrationMode">{{ $t('cancel') }}</o-button>
        </div>
      </form>
    </div>
  </Layout>
</template>
