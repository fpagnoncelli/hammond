<script>
import axios from 'axios'
import { mapState } from 'pinia'
import CropButton from '@components/cropButton.vue'
import { useUtilsStore } from '@state/utils'
import { useVehiclesStore } from '@state/vehicles'
import { toastError, toastSuccess } from '@utils/notify'
import { takeSharedFile } from '@utils/share'

export default {
  components: { CropButton },
  data() {
    return {
      file: null,
      comments: '',
      tryingToCreate: false,
    }
  },
  computed: {
    ...mapState(useUtilsStore, ['isMobile']),
    uploadButtonLabel() {
      if (this.file != null) {
        return ''
      }
      return this.$t('uploadphoto')
    },
  },
  async mounted() {
    if (!this.$route.query.shared) return
    this.$router.replace({ query: {} })
    this.file = (await takeSharedFile()) || this.file
  },
  methods: {
    takePhoto({ target }) {
      if (target.files[0]) this.file = target.files[0]
      target.value = ''
    },
    createQuickEntry() {
      if (this.file == null) {
        return
      }
      this.tryingToCreate = true
      const formData = new FormData()
      formData.append('file', this.file, this.file.name)
      formData.append('comments', this.comments)
      axios
        .post(`/api/quickEntries`, formData)
        .then(() => {
          toastSuccess(this.$t('quickentrycreatedsuccessfully'))
          this.file = null
          this.comments = ''
          useVehiclesStore().fetchQuickEntries({ force: true })
        })
        .catch((ex) => {
          toastError(ex)
        })
        .finally(() => {
          this.tryingToCreate = false
        })
    },
  },
}
</script>

<template>
  <div class="section box">
    <div class="columns">
      <div class="column is-two-thirds">
        <p class="title">{{ $t('quickentry', 1) }}</p>
        <p class="subtitle">{{ $t('quickentrydesc') }}</p>
      </div>
      <div class="column is-one-third is-flex is-align-content-center">
        <form @submit.prevent="createQuickEntry">
          <o-field v-if="file">
            <o-input v-model="comments" :placeholder="$t('quickentrynote')" expanded />
          </o-field>
          <div class="columns is-variable is-1">
            <div class="column">
              <o-field class="file is-primary" :class="{ 'has-name': !!file }">
                <o-upload v-model="file" accept="image/*">
                  <span class="file-cta">
                    <o-icon class="file-icon" icon="upload"></o-icon>
                    <span class="file-label">{{ uploadButtonLabel }}</span>
                  </span>
                  <span v-if="file" class="file-name" :class="isMobile ? 'file-name-mobile' : 'file-name-desktop'">
                    {{ file.name }}
                  </span>
                </o-upload>
              </o-field>
            </div>
            <div v-if="isMobile && !file" class="column">
              <label class="button is-primary is-outlined">
                <input type="file" accept="image/*" capture="environment" class="is-hidden" @change="takePhoto" />
                <o-icon icon="camera"></o-icon>
                <span>{{ $t('takephoto') }}</span>
              </label>
            </div>
            <div v-if="file" class="column">
              <CropButton v-model="file" />
            </div>
            <div class="column">
              <o-button type="submit" :disabled="tryingToCreate" variant="primary" class="control">
                {{ $t('uploadfile') }}
              </o-button>
            </div>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
