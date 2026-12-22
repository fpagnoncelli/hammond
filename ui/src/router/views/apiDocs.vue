<script>
// The API reference, a full page like any Swagger UI, from the description the
// server publishes. Open to everyone: the calls still need an API key.
export default {
  head() {
    return { title: this.$t('apikeys.docs') }
  },
  async mounted() {
    const [{ default: SwaggerUIBundle }] = await Promise.all([
      import('swagger-ui-dist/swagger-ui-es-bundle.js'),
      import('swagger-ui-dist/swagger-ui.css'),
    ])
    SwaggerUIBundle({ url: '/api/openapi.yaml', domNode: this.$refs.docs, deepLinking: true })
  },
}
</script>

<template>
  <div ref="docs" class="api-docs"></div>
</template>

<style>
/* Swagger UI has no dark theme. */
.api-docs {
  background: #fff;
  color: #3b4151;
  min-height: 100vh;
}

/* The app's styles for pre and code (dark theme) would cover Swagger's own. */
.api-docs pre,
.api-docs code {
  background: transparent;
  padding: 0;
}
.api-docs .info .title small pre {
  color: #fff;
}
</style>
