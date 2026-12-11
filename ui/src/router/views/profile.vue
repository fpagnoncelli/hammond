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
  head() {
    return {
      title: this.user.name,
      meta: [
        {
          name: 'description',
          content: `The user profile for ${this.user.name}.`,
        },
      ],
    }
  },
}
</script>

<template>
  <Layout>
    <h1>
      <BaseIcon name="user" />
      {{ user.name }}
      {{ $t('profile') }}
    </h1>
    <pre>{{ user }}</pre>
  </Layout>
</template>
