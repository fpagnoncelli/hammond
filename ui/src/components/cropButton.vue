<script>
import { defineAsyncComponent } from 'vue'
import { canCrop } from '@utils/crop'

// Lets the user crop the chosen file, when it is a photo. v-model is the file.
export default {
  components: { ImageCropper: defineAsyncComponent(() => import('@components/imageCropper.vue')) },
  props: {
    modelValue: {
      type: File,
      default: null,
    },
  },
  emits: ['update:modelValue'],
  data() {
    return { open: false }
  },
  computed: {
    available() {
      return canCrop(this.modelValue)
    },
  },
  methods: {
    done(file) {
      this.open = false
      this.$emit('update:modelValue', file)
    },
  },
}
</script>

<template>
  <o-button v-if="available" type="button" @click="open = true">{{ $t('crop') }}</o-button>
  <o-modal v-model:active="open" :cancelable="['escape', 'x']">
    <ImageCropper v-if="open" :file="modelValue" @done="done" @cancel="open = false" />
  </o-modal>
</template>
