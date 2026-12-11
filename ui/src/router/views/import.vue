<script>
import Layout from '@layouts/main.vue'

export default {
  components: { Layout },
  props: {
    user: {
      type: Object,
      required: true,
    },
  },
  head: {
    title: 'Import',
    meta: [{ name: 'description', content: 'The Import page.' }],
  },
}
</script>

<template>
  <Layout>
    <div class="columns box">
      <div class="column">
        <h1 class="title">{{ $t('importdata') }}</h1>
        <p class="subtitle">{{ $t('importdatadesc') }}</p>
      </div>
    </div>
    <br />
    <div class="columns">
      <div class="column is-one-third">
        <div class="box">
          <h1 class="title">Fuelly</h1>
          <p
            >If you have been using Fuelly to store your vehicle data, export the CSV file from Fuelly and click here to
            import.</p
          >
          <br />
          <o-button variant="primary" tag="router-link" to="/import/fuelly">{{ $t('import') }}</o-button>
        </div>
      </div>

      <div class="column is-one-third">
        <div class="box">
          <h1 class="title">Drivvo</h1>
          <p>{{ $t('importcsv', { name: 'Fuelly' }) }}</p>
          <br />
          <o-button variant="primary" tag="router-link" to="/import/drivvo">{{ $t('import') }}</o-button>
        </div>
      </div>

      <div class="column is-one-third">
        <div class="box">
          <h1 class="title">{{ $t('importgeneric') }}</h1>
          <p>{{ $t('importgenericdesc') }}</p>
          <br />
          <o-button variant="primary" tag="router-link" to="/import/generic">{{ $t('import') }}</o-button>
        </div>
      </div>
    </div>
  </Layout>
</template>
