<script>
import axios from 'axios'
import { format, parseISO } from 'date-fns'
import Layout from '@layouts/main.vue'
import { confirmDialog, toastError, toastSuccess } from '@utils/notify'

const units = ['B', 'KB', 'MB', 'GB', 'TB']

export default {
  components: { Layout },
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
      backups: [],
      config: null,
      // What is being done: create, upload, restore, delete.
      working: '',
    }
  },
  head() {
    return { title: this.$t('menu.backups') }
  },
  mounted() {
    this.load()
  },
  methods: {
    formatDate(date) {
      return format(parseISO(date), `${this.me.dateFormat || 'MM/dd/yyyy'} HH:mm`)
    },
    formatSize(bytes) {
      let size = bytes
      let unit = 0
      while (size >= 1024 && unit < units.length - 1) {
        size /= 1024
        unit++
      }
      return `${size.toLocaleString(undefined, { maximumFractionDigits: 1 })} ${units[unit]}`
    },
    downloadUrl(backup) {
      return `/api/backups/${backup.name}/file?access_token=${this.user.token}`
    },
    showError(ex) {
      toastError(ex.response?.data?.errors?.backup || ex.message)
    },
    load() {
      return axios
        .get('/api/backups')
        .then(({ data }) => {
          this.backups = data.backups
          this.config = data.config
        })
        .catch(this.showError)
    },
    async run(what, request, message) {
      this.working = what
      try {
        await request()
        toastSuccess(message)
        await this.load()
      } catch (ex) {
        this.showError(ex)
      } finally {
        this.working = ''
      }
    },
    create() {
      return this.run('create', () => axios.post('/api/backups'), this.$t('backups.created'))
    },
    upload(file) {
      if (!file) return
      const formData = new FormData()
      formData.append('file', file, file.name)
      return this.run('upload', () => axios.post('/api/backups/upload', formData), this.$t('backups.uploaded'))
    },
    remove(backup) {
      confirmDialog({
        title: this.$t('backups.delete'),
        message: this.$t('backups.deleteconfirm', { date: this.formatDate(backup.createdAt) }),
        confirmText: this.$t('delete'),
        cancelText: this.$t('cancel'),
        onConfirm: () =>
          this.run('delete', () => axios.delete(`/api/backups/${backup.name}`), this.$t('backups.deleted')),
      })
    },
    restore(backup) {
      confirmDialog({
        title: this.$t('backups.restore'),
        message: this.$t('backups.restoreconfirm', { date: this.formatDate(backup.createdAt) }),
        confirmText: this.$t('backups.restore'),
        cancelText: this.$t('cancel'),
        onConfirm: () => this.doRestore(backup),
      })
    },
    async doRestore(backup) {
      this.working = 'restore'
      try {
        await axios.post(`/api/backups/${backup.name}/restore`)
      } catch (ex) {
        this.working = ''
        this.showError(ex)
        return
      }
      toastSuccess(this.$t('backups.restored'))
      // Everything loaded so far may be out of date, the user included.
      setTimeout(() => window.location.assign('/'), 1500)
    },
  },
}
</script>

<template>
  <Layout>
    <div class="box">
      <h1 class="title is-4">{{ $t('menu.backups') }}</h1>
      <div v-if="config" class="content">
        <p>
          {{ $t('backups.desc') }}
          <template v-if="config.scheduled">
            {{ $t('backups.scheduled', { hours: config.intervalHours, keep: config.keep }) }}
          </template>
          <template v-else>{{ $t('backups.notscheduled') }}</template>
        </p>
        <p>
          {{ $t('backups.folder') }} <code>{{ config.folder }}</code>
          <span v-if="config.defaultFolder" class="help">{{ $t('backups.folderhint') }}</span>
        </p>
      </div>
      <div class="buttons">
        <o-button variant="primary" :disabled="!!working" :loading="working === 'create'" @click="create">
          {{ $t('backups.create') }}
        </o-button>
        <o-upload :model-value="null" accept=".gz,.tgz" :disabled="!!working" @update:model-value="upload">
          <span class="button" :class="{ 'is-loading': working === 'upload' }" :disabled="!!working || null">
            <o-icon icon="upload"></o-icon>
            <span>{{ $t('backups.upload') }}</span>
          </span>
        </o-upload>
      </div>

      <o-table :data="backups" hoverable mobile-cards row-key="name" paginated :per-page="10">
        <o-table-column v-slot="props" field="createdAt" :label="$t('created')">
          {{ formatDate(props.row.createdAt) }}
        </o-table-column>
        <o-table-column v-slot="props" field="kind" :label="$t('backups.kind')">
          {{ $t(`backups.kinds.${props.row.kind}`) }}
        </o-table-column>
        <o-table-column v-slot="props" field="size" :label="$t('backups.size')">
          {{ formatSize(props.row.size) }}
        </o-table-column>
        <o-table-column v-slot="props">
          <div class="buttons is-right">
            <a class="button" :href="downloadUrl(props.row)" :title="$t('download')" :aria-label="$t('download')">
              <o-icon pack="fas" icon="download" variant="info"></o-icon>
            </a>
            <o-button
              :title="$t('backups.restore')"
              :aria-label="$t('backups.restore')"
              :disabled="!!working"
              @click="restore(props.row)"
            >
              <o-icon pack="fas" icon="arrow-rotate-left" variant="info"></o-icon>
            </o-button>
            <o-button
              :title="$t('backups.delete')"
              :aria-label="$t('backups.delete')"
              :disabled="!!working"
              @click="remove(props.row)"
            >
              <o-icon pack="fas" icon="trash" variant="danger"></o-icon>
            </o-button>
          </div>
        </o-table-column>
        <template #empty>
          <p class="has-text-centered">{{ $t('backups.none') }}</p>
        </template>
      </o-table>
    </div>
  </Layout>
</template>
