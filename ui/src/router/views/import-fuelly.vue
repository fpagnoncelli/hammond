<script>
import axios from 'axios'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import { useUtilsStore } from '@state/utils'
import { toastError, toastSuccess } from '@utils/notify'

export default {
  components: { Layout },
  props: {
    user: {
      type: Object,
      required: true,
    },
  },
  data() {
    return {
      file: null,
      tryingToCreate: false,
      errors: [],
    }
  },
  head: {
    title: 'Import Fuelly',
    meta: [{ name: 'description', content: 'The Import Fuelly page.' }],
  },
  computed: {
    ...mapState(useUtilsStore, ['isMobile']),
    uploadButtonLabel() {
      if (this.file != null) {
        return ''
      }
      return this.isMobile ? this.$t('choosephoto') : this.$t('choosecsv')
    },
  },
  methods: {
    importFuelly() {
      if (this.file == null) {
        return
      }
      this.tryingToCreate = true
      const formData = new FormData()
      formData.append('file', this.file, this.file.name)
      axios
        .post(`/api/import/fuelly`, formData)
        .then(() => {
          toastSuccess(this.$t('importsuccessfull'))
          this.file = null
          setTimeout(() => this.$router.push({ name: 'home' }), 1000)
        })
        .catch((ex) => {
          toastError(this.$t('importerror'))
          if (ex.response && ex.response.data.errors) {
            this.errors = ex.response.data.errors
          }
        })
        .finally(() => {
          this.tryingToCreate = false
        })
    },
  },
}
</script>

<template>
  <Layout>
    <div class="columns box">
      <div class="column">
        <h1 class="title">{{ $t('importfrom', { name: 'Fuelly' }) }}</h1>
      </div>
    </div>
    <br />
    <div class="columns">
      <div class="column">
        <p class="subtitle"> {{ $t('stepstoimport', { name: 'Fuelly' }) }}</p>
        <ol>
          <li
            >{{ $t('importhintcreatecsv', { name: 'Fuelly' }) }}
            <a href="http://docs.fuelly.com/acar-import-export-center" target="_nofollow">{{ $t('here') }}</a>.</li
          >
          <li>{{ $t('importhintvehiclecreated') }}</li>
          <li>{{ $t('importhintnickname') }}</li>
          <!-- eslint-disable-next-line vue/no-v-html -- translation text from our own locale files -->
          <li v-html="$t('importhintcurrdist')"></li>
          <!-- eslint-disable-next-line vue/no-v-html -- translation text from our own locale files -->
          <li v-html="$t('importhintunits')"></li>
          <li>{{ $t('checkpointsimportcsv') }}</li>
          <li
            ><b>{{ $t('dontimportagain') }}</b></li
          >
        </ol>
      </div>
    </div>
    <div class="section box">
      <div class="columns">
        <div class="column is-two-thirds">
          <p class="subtitle">{{ $t('choosecsvimport', { name: 'Fuelly' }) }}</p>
        </div>
        <div class="column is-one-third is-flex is-align-content-center">
          <form @submit.prevent="importFuelly">
            <div class="columns">
              <div class="column">
                <o-field class="file is-primary" :class="{ 'has-name': !!file }">
                  <o-upload v-model="file" accept=".csv" required>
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
              <div class="column">
                <o-button type="submit" :disabled="tryingToCreate" variant="primary" class="control">
                  {{ $t('import') }}
                </o-button>
              </div>
            </div>
          </form>
        </div>
      </div>
    </div>
    <article v-if="errors.length" class="message is-danger">
      <div class="message-body">
        <ul>
          <li v-for="error in errors" :key="error">{{ error }}</li>
        </ul>
      </div>
    </article>
  </Layout>
</template>
