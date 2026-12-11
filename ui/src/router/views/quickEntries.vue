<script>
import { h } from 'vue'
import { mapState } from 'pinia'
import Layout from '@layouts/main.vue'
import { useVehiclesStore } from '@state/vehicles'
import { parseAndFormatDateTime } from '@utils/format-date'
import { openModal } from '@utils/notify'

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
      showUnprocessedOnly: false,
    }
  },
  head: {
    title: 'Quick Entries',
  },
  computed: {
    ...mapState(useVehiclesStore, ['vehicles', 'quickEntries', 'unprocessedQuickEntries']),
    chunkedQuickEntries() {
      const source = this.showUnprocessedOnly
        ? this.quickEntries.filter((x) => x.processDate === null)
        : this.quickEntries
      const chunks = []
      for (let i = 0; i < source.length; i += 3) {
        chunks.push(source.slice(i, i + 3))
      }
      return chunks
    },
  },
  created() {
    useVehiclesStore().fetchQuickEntries({ force: true })
  },
  methods: {
    parseAndFormatDateTime(date) {
      return parseAndFormatDateTime(date)
    },
    imageUrl(entry) {
      return `/api/attachments/${entry.attachmentId}/file?access_token=${this.user.token}`
    },
    markProcessed(entry) {
      useVehiclesStore().setQuickEntryAsProcessed({ id: entry.id })
    },
    deleteQuickEntry(entry) {
      const sure = confirm(this.$t('deletequickentry'))
      if (sure) {
        useVehiclesStore().deleteQuickEntry({ id: entry.id })
      }
    },
    imageModal(url) {
      openModal({
        component: h('p', { class: 'image' }, [h('img', { src: url })]),
      })
    },
  },
}
</script>

<template>
  <Layout>
    <h1 class="title">{{ $t('quickentry', 2) }}</h1>
    <o-field>
      <o-switch v-if="unprocessedQuickEntries.length" v-model="showUnprocessedOnly">{{
        $t('showunprocessed')
      }}</o-switch>
    </o-field>
    <div v-for="(entryChunk, index) in chunkedQuickEntries" :key="index" class="fixed-grid has-3-cols-desktop">
      <div class="grid">
        <div v-for="entry in entryChunk" :key="entry.id" class="cell">
          <div class="card">
            <div class="card-header">
              <div class="card-header-title">
                {{ parseAndFormatDateTime(entry.createdAt) }}
              </div>
              <span v-if="entry.processDate === null" class="tag is-primary is-align-self-center mr-2">{{
                $t('unprocessed')
              }}</span>
            </div>
            <div class="card-image">
              <img class="is-clickable" :src="imageUrl(entry)" alt="Placeholder image" @click="imageModal(imageUrl(entry))" />
            </div>
            <div class="card-content is-flex">
              <p>{{ entry.comments }}</p>
            </div>
            <footer class="card-footer">
              <RouterLink
                v-if="entry.processDate === null && vehicles.length"
                :to="`/vehicles/${vehicles[0].id}/fillup`"
                class="card-footer-item"
                >{{ $t('addfillup') }}</RouterLink
              >
              <RouterLink
                v-if="entry.processDate === null && vehicles.length"
                :to="`/vehicles/${vehicles[0].id}/expense`"
                class="card-footer-item"
                >{{ $t('addexpense') }}</RouterLink
              >

              <a v-if="entry.processDate === null" class="card-footer-item" @click="markProcessed(entry)">{{
                $t('processed')
              }}</a>
              <p v-else class="card-footer-item">{{ $t('processedon') }} {{ parseAndFormatDateTime(entry.processDate) }}</p>
              <a class="card-footer-item" @click="deleteQuickEntry(entry)"> {{ $t('delete') }}</a>
            </footer>
          </div>
        </div>
      </div>
    </div>
    <div v-if="!quickEntries.length" class="box">
      <p>{{ $t('quickentry', 0) }}</p>
    </div>
  </Layout>
</template>
