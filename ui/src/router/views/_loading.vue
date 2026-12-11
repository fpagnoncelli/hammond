<script>
import Layout from '@layouts/main.vue'

export default {
  components: { Layout },
  head: {
    title: 'Loading page...',
    meta: [{ name: 'description', content: 'Loading page...' }],
  },
}
</script>

<template>
  <Layout>
    <Transition appear>
      <BaseIcon :class="$style.loadingIcon" name="sync" spin />
    </Transition>
  </Layout>
</template>

<style lang="scss" module>
.loadingIcon {
  display: block;
  margin: 0 auto;
  font-size: 3rem;

  &:global(.v-enter-active) {
    transition: opacity 1s;
  }

  &:global(.v-enter-from) {
    opacity: 0;
  }
}
</style>
