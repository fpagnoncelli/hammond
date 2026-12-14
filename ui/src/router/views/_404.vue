<script>
import Layout from '@layouts/main.vue'

export default {
  components: { Layout },
  head() {
    return { title: this.$t('notfound') }
  },
}
</script>

<template>
  <Layout>
    <h1 :class="$style.title">
      404
      {{ $t('notfound') }}
    </h1>
  </Layout>
</template>

<style lang="scss" module>
.title {
  text-align: center;
}
</style>
