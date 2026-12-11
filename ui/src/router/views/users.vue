<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import { useUsersStore } from '@state/users'
import { useVehiclesStore } from '@state/vehicles'
import { parseAndFormatDate } from '@utils/format-date'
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
      showUserForm: false,
      isWorking: false,
      registerModel: this.emptyUser(),
    }
  },
  head: {
    title: 'User Management ',
  },
  computed: {
    ...mapState(useVehiclesStore, ['currencyMasters', 'distanceUnitMasters', 'roleMasters']),
  },
  mounted() {
    this.getUsers()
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
    getUsers() {
      useUsersStore()
        .users()
        .then((data) => {
          this.users = data || []
        })
    },
    formatDate(date) {
      return parseAndFormatDate(date)
    },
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
              toastError(ex.message)
            })
        },
      })
    },
    resetUserForm() {
      this.registerModel = this.emptyUser()
      this.showUserForm = false
    },
    register() {
      this.isWorking = true
      axios
        .post('/api/register', this.registerModel)
        .then((response) => {
          if (response.data.success) {
            toastSuccess(this.$t('usercreatedsuccessfully'), { duration: 10000, position: 'bottom' })
            this.getUsers()
            this.resetUserForm()
          }
        })
        .catch((ex) => {
          toastError(ex.message)
        })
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
        <h1 class="title">{{ $t('createnewuser') }}</h1>
        <form @submit.prevent="register">
          <o-field :label="$t('name')">
            <o-input v-model="registerModel.name" required></o-input>
          </o-field>
          <o-field :label="$t('email')">
            <o-input v-model="registerModel.email" type="email" required></o-input>
          </o-field>
          <o-field :label="$t('password')">
            <o-input v-model="registerModel.password" type="password" required minlength="6" password-reveal></o-input>
          </o-field>
          <o-field :label="$t('role')">
            <o-select v-model.number="registerModel.role" :placeholder="$t('role')" required expanded>
              <option v-for="(option, key) in roleMasters" :key="key" :value="Number(key)">
                {{ `${option.key}` }}
              </option>
            </o-select>
          </o-field>
          <o-field :label="$t('currency')">
            <o-select v-model="registerModel.currency" :placeholder="$t('currency')" required expanded>
              <option v-for="option in currencyMasters" :key="option.code" :value="option.code">
                {{ `${option.namePlural} (${option.code})` }}
              </option>
            </o-select>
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
            <o-button variant="danger" class="is-light" @click="resetUserForm">{{ $t('cancel') }}</o-button>
          </div>
        </form>
      </div>
      <o-table :data="users" hoverable mobile-cards row-key="id" paginated :per-page="10" :row-class="rowClass">
        <o-table-column v-slot="props" field="name" :label="$t('name')">
          {{ `${props.row.name}` }} <template v-if="props.row.id === user.id">({{ $t('you') }})</template>
        </o-table-column>
        <o-table-column v-slot="props" field="email" :label="$t('email')">
          {{ `${props.row.email}` }}
        </o-table-column>
        <o-table-column v-slot="props" field="role" :label="$t('role')">
          {{ `${$t('roles.' + props.row.roleDetail.key)}` }}
        </o-table-column>
        <o-table-column v-slot="props" field="createdAt" :label="$t('created')" sortable>
          {{ formatDate(props.row.createdAt) }}
        </o-table-column>
        <o-table-column v-slot="props">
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
        </o-table-column>
      </o-table>
    </div>
  </Layout>
</template>
