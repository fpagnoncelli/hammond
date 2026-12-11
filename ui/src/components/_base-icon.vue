<script>
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'

// A Font Awesome (solid) icon by name, e.g. <BaseIcon name="sync" spin />.
// The icons are registered in src/main.js.
export default {
  components: {
    FontAwesomeIcon,
  },
  props: {
    name: {
      type: String,
      required: true,
    },
  },
}
</script>

<template>
  <FontAwesomeIcon :icon="name" />
</template>
