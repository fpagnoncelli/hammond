<script>
import axios from 'axios'
import { useAuthStore } from '@state/auth'
import { toastError } from '@utils/notify'

// The files of a fillup or an expense, in a modal.
export default {
  props: {
    vehicle: { type: Object, required: true },
    entryId: { type: String, required: true },
    // Who can delete them, see the attachments of the vehicle.
    canDelete: { type: Function, required: true },
    // Reloads the attachments of the vehicle and returns them.
    reload: { type: Function, required: true },
  },
  data() {
    return {
      attachments: [],
      uploading: false,
    }
  },
  mounted() {
    this.load()
  },
  methods: {
    async load() {
      const all = await this.reload()
      this.attachments = all.filter((attachment) => attachment.entryId === this.entryId)
    },
    url(attachment) {
      return `/api/attachments/${attachment.id}/file?access_token=${useAuthStore().currentUser.token}`
    },
    async run(request) {
      this.uploading = true
      try {
        await request()
        await this.load()
      } catch (ex) {
        toastError(ex.message)
      } finally {
        this.uploading = false
      }
    },
    upload(file) {
      if (!file) return
      const formData = new FormData()
      formData.append('file', file, file.name)
      formData.append('title', file.name)
      formData.append('entryId', this.entryId)
      return this.run(() => axios.post(`/api/vehicles/${this.vehicle.id}/attachments`, formData))
    },
    remove(attachment) {
      if (!confirm(this.$t('deleteattachmentconfirm', { name: attachment.title }))) return
      return this.run(() => axios.delete(`/api/vehicles/${this.vehicle.id}/attachments/${attachment.id}`))
    },
  },
}
</script>

<template>
  <div class="box">
    <h1 class="title is-5">{{ $t('attachments') }}</h1>
    <p v-if="!attachments.length">{{ $t('noattachments') }}</p>
    <div
      v-for="attachment in attachments"
      :key="attachment.id"
      class="is-flex is-justify-content-space-between is-align-items-center mb-2"
    >
      <a :href="url(attachment)" target="_blank">{{ attachment.title }}</a>
      <o-button
        v-if="canDelete(attachment)"
        size="small"
        :title="$t('deleteattachment')"
        :disabled="uploading"
        @click="remove(attachment)"
      >
        <o-icon icon="trash" variant="danger"></o-icon>
      </o-button>
    </div>
    <o-upload :model-value="null" :disabled="uploading" class="mt-4" @update:model-value="upload">
      <span class="button is-primary" :class="{ 'is-loading': uploading }">{{ $t('addattachment') }}</span>
    </o-upload>
  </div>
</template>
