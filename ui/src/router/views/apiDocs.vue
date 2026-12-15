<script>
import Layout from '@layouts/main.vue'

// The API reference, from the description the server publishes.
export default {
  components: { Layout },
  head() {
    return { title: this.$t('apikeys.docs') }
  },
  async mounted() {
    const [{ default: SwaggerUIBundle }] = await Promise.all([
      import('swagger-ui-dist/swagger-ui-es-bundle.js'),
      import('swagger-ui-dist/swagger-ui.css'),
    ])
    SwaggerUIBundle({ url: '/api/openapi.yaml', domNode: this.$refs.docs })
  },
}
</script>

<template>
  <Layout>
    <div ref="docs" class="api-docs"></div>
  </Layout>
</template>

<style>
/* Swagger UI has no dark theme. */
.api-docs {
  background: #fff;
  color: #3b4151;
  border-radius: 6px;
  padding: 0.5rem;
}
</style>
