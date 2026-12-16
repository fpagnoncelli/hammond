<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import { useAuthStore } from '@state/auth'
import { useUsersStore } from '@state/users'
import { useVehiclesStore } from '@state/vehicles'
import { currencyName } from '@utils/currency'
import { formatDate } from '@utils/format-date'
import { confirmDialog, toastError, toastSuccess } from '@utils/notify'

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
      users: [],
      oidc: {},
      showUserForm: false,
      isWorking: false,
      registerModel: this.emptyUser(),
    }
  },
  head() {
    return { title: this.$t('menu.users') }
  },
  computed: {
    ...mapState(useUsersStore, ['me']),
    passwordHint() {
      if (this.registerModel.id) return this.$t('keeppassword')
      return this.oidc.enabled ? this.$t('ssopassword', { provider: this.oidc.providerName }) : ''
    },
    ...mapState(useVehiclesStore, ['currencyMasters', 'distanceUnitMasters', 'roleMasters']),
  },
  async mounted() {
    this.getUsers()
    this.oidc = await useAuthStore().fetchOidcConfig()
  },
  methods: {
    emptyUser() {
      return {
        name: '',
        email: '',
        password: '',
        distanceUnit: this.settings.distanceUnit,
        currency: this.settings.currency,
        role: 1,
      }
    },
    editUser({ id, name, email, role, managedBy, managedRole, totpEnabled }) {
      this.registerModel = { id, name, email, role, managedBy, managedRole, totpEnabled, password: '' }
      this.showUserForm = true
    },
    deleteUser(user) {
      confirmDialog({
        title: this.$t('deleteuser'),
        message: this.$t('deleteuserconfirm', { name: user.name }),
        confirmText: this.$t('delete'),
        cancelText: this.$t('cancel'),
        onConfirm: () =>
          axios
            .delete(`/api/users/${user.id}`)
            .then(() => {
              toastSuccess(this.$t('userdeleted'))
              this.getUsers()
            })
            .catch((ex) => toastError(ex)),
      })
    },
    resetTotp({ id }) {
      confirmDialog({
        title: this.$t('totp.reset'),
        message: this.$t('totp.reset') + '?',
        confirmText: this.$t('confirm'),
        cancelText: this.$t('cancel'),
        onConfirm: () =>
          axios
            .post(`/api/users/${id}/totp/reset`)
            .then(() => {
              toastSuccess(this.$t('totp.disabled'))
              this.resetUserForm()
              this.getUsers()
            })
            .catch((ex) => toastError(ex)),
      })
    },
    unlinkUser({ id, name, managedBy: provider }) {
      confirmDialog({
        title: this.$t('unlink', { provider }),
        message: this.$t('unlinkconfirm', { name, provider }),
        confirmText: this.$t('confirm'),
        cancelText: this.$t('cancel'),
        onConfirm: () =>
          axios
            .post(`/api/users/${id}/unlink`)
            .then(() => {
              toastSuccess(this.$t('userunlinked'))
              this.resetUserForm()
              this.getUsers()
            })
            .catch((ex) => toastError(ex)),
      })
    },
    getUsers() {
      useUsersStore()
        .users()
        .then((data) => {
          this.users = data || []
        })
    },
    currencyName,
    formatDate,
    rowClass(row) {
      return row.isDisabled ? 'is-disabled' : ''
    },
    changeDisabledStatus(userId, status) {
      confirmDialog({
        title: status ? this.$t('disable') : this.$t('enable'),
        message: this.$t('areyousure'),
        cancelText: this.$t('cancel'),
        confirmText: this.$t('confirm'),
        onConfirm: () => {
          const url = `/api/users/${userId}/${status ? 'disable' : 'enable'}`
          axios
            .post(url, {})
            .then(() => {
              toastSuccess(status ? this.$t('userdisabledsuccessfully') : this.$t('userenabledsuccessfully'))
              this.getUsers()
            })
            .catch((ex) => {
              toastError(ex)
            })
        },
      })
    },
    resetUserForm() {
      this.registerModel = this.emptyUser()
      this.showUserForm = false
    },
    saveUser() {
      this.isWorking = true
      const { id } = this.registerModel
      const request = id
        ? axios.put(`/api/users/${id}`, this.registerModel)
        : axios.post('/api/register', this.registerModel)
      request
        .then(() => {
          toastSuccess(this.$t(id ? 'userupdated' : 'usercreatedsuccessfully'))
          this.getUsers()
          this.resetUserForm()
        })
        .catch((ex) => toastError(ex))
        .finally(() => (this.isWorking = false))
    },
  },
}
</script>

<template>
  <Layout>
    <div class="box">
      <div class="columns">
        <div class="column is-three-quarters">
          <h1 class="title is-4">{{ $t('menu.users') }}</h1>
        </div>
        <div class="column is-one-quarter">
          <o-button variant="primary" @click="showUserForm = true">{{ $t('adduser') }}</o-button>
        </div>
      </div>

      <div v-if="showUserForm" class="box content">
        <h1 class="title">{{ $t(registerModel.id ? 'edituser' : 'createnewuser') }}</h1>
        <p v-if="registerModel.managedBy">
          {{ $t(registerModel.managedRole ? 'managedbyrole' : 'managedby', { provider: registerModel.managedBy }) }}
        </p>
        <form @submit.prevent="saveUser">
          <o-field :label="$t('name')">
            <o-input v-model="registerModel.name" :disabled="!!registerModel.managedBy" required></o-input>
          </o-field>
          <o-field :label="$t('email')">
            <o-input
              v-model="registerModel.email"
              type="email"
              :disabled="!!registerModel.managedBy"
              required
            ></o-input>
          </o-field>
          <o-field
            v-if="!registerModel.managedBy"
            :label="$t(registerModel.id ? 'newpassword' : 'password')"
            :message="passwordHint"
          >
            <o-input
              v-model="registerModel.password"
              type="password"
              autocomplete="new-password"
              :required="!registerModel.id && !oidc.enabled"
              minlength="8"
              password-reveal
            ></o-input>
          </o-field>
          <o-field :label="$t('role')">
            <o-select
              v-model.number="registerModel.role"
              :placeholder="$t('role')"
              :disabled="registerModel.managedRole"
              required
              expanded
            >
              <option v-for="(option, key) in roleMasters" :key="key" :value="Number(key)">
                {{ $t('roles.' + option.key) }}
              </option>
            </o-select>
          </o-field>
          <o-field v-if="!registerModel.id" :label="$t('currency')">
            <o-select v-model="registerModel.currency" :placeholder="$t('currency')" required expanded>
              <option v-for="option in currencyMasters" :key="option.code" :value="option.code">
                {{ currencyName(option.code) }}
              </option>
            </o-select>
          </o-field>
          <o-field v-if="!registerModel.id" :label="$t('distanceunit')">
            <o-select v-model.number="registerModel.distanceUnit" :placeholder="$t('distanceunit')" required expanded>
              <option v-for="(option, key) in distanceUnitMasters" :key="key" :value="Number(key)">
                {{ `${$t('unit.long.' + option.key)} (${$t('unit.short.' + option.key)})` }}
              </option>
            </o-select>
          </o-field>
          <br />
          <div class="buttons">
            <o-button v-if="!registerModel.managedRole" variant="primary" type="submit" :disabled="isWorking">{{
              $t('save')
            }}</o-button>
            <o-button variant="danger" class="is-light" @click="resetUserForm">{{ $t('cancel') }}</o-button>
            <o-button v-if="registerModel.totpEnabled" @click="resetTotp(registerModel)">{{ $t('totp.reset') }}</o-button>
            <o-button v-if="registerModel.managedBy" @click="unlinkUser(registerModel)">{{
              $t('unlink', { provider: registerModel.managedBy })
            }}</o-button>
          </div>
        </form>
      </div>
      <o-table :data="users" hoverable mobile-cards row-key="id" paginated :per-page="10" :row-class="rowClass">
        <o-table-column v-slot="props" field="name" :label="$t('name')">
          {{ `${props.row.name}` }} <template v-if="props.row.id === me?.id">({{ $t('you') }})</template>
        </o-table-column>
        <o-table-column v-slot="props" field="email" :label="$t('email')">
          {{ `${props.row.email}` }} <span v-if="props.row.managedBy" class="tag">{{ props.row.managedBy }}</span>
        </o-table-column>
        <o-table-column v-slot="props" field="role" :label="$t('role')">
          {{ `${$t('roles.' + props.row.roleDetail.key)}` }}
        </o-table-column>
        <o-table-column v-slot="props" field="createdAt" :label="$t('created')" sortable>
          {{ formatDate(props.row.createdAt) }}
        </o-table-column>
        <o-table-column v-slot="props">
          <div class="buttons">
            <o-button
              v-if="props.row.isDisabled && props.row.roleDetail.key === 'USER'"
              variant="success"
              @click="changeDisabledStatus(props.row.id, false)"
              >{{ $t('enable') }}</o-button
            >
            <o-button
              v-if="!props.row.isDisabled && props.row.roleDetail.key === 'USER'"
              variant="danger"
              @click="changeDisabledStatus(props.row.id, true)"
              >{{ $t('disable') }}</o-button
            >
            <o-button :title="$t('edituser')" @click="editUser(props.row)">
              <o-icon icon="edit" variant="info"></o-icon>
            </o-button>
            <o-button v-if="props.row.id !== me?.id" :title="$t('deleteuser')" @click="deleteUser(props.row)">
              <o-icon icon="trash" variant="danger"></o-icon>
            </o-button>
          </div>
        </o-table-column>
      </o-table>
    </div>
  </Layout>
</template>
