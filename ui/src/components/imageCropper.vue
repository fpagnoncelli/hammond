<script>
import Cropper from 'cropperjs'
import { cropFile, selectedArea } from '@utils/crop'
import { toastError } from '@utils/notify'

const handles = ['n', 'e', 's', 'w', 'ne', 'nw', 'se', 'sw']
const template = `
  <cropper-canvas background>
    <cropper-image></cropper-image>
    <cropper-shade></cropper-shade>
    <cropper-selection movable resizable keyboard>
      <cropper-grid role="grid" bordered covered></cropper-grid>
      <cropper-handle action="move" theme-color="rgba(255, 255, 255, 0)"></cropper-handle>
      ${handles.map((side) => `<cropper-handle action="${side}-resize"></cropper-handle>`).join('')}
    </cropper-selection>
  </cropper-canvas>`

// Emits the part of the photo that the user selects, as a new file.
export default {
  props: {
    file: {
      type: File,
      required: true,
    },
  },
  emits: ['done', 'cancel'],
  data() {
    return { working: true }
  },
  async mounted() {
    this.image = new Image()
    this.image.src = this.url = URL.createObjectURL(this.file)
    try {
      await this.image.decode()
    } catch (err) {
      toastError(this.$t('badphoto'))
      this.$emit('cancel')
      return
    }
    if (!this.$refs.area) return
    const { clientWidth } = this.$refs.area
    const { naturalWidth, naturalHeight } = this.image
    const height = Math.min((clientWidth * naturalHeight) / naturalWidth, window.innerHeight * 0.6)
    // Fixed, or the selection would no longer match the photo.
    Object.assign(this.$refs.area.style, { width: `${clientWidth}px`, height: `${Math.round(height)}px` })

    const cropper = new Cropper(this.image, { container: this.$refs.area, template })
    const image = cropper.getCropperImage()
    this.selection = cropper.getCropperSelection()
    await image.$ready()
    image.$center('contain')
    const { clientHeight } = this.$refs.area
    const scale = Math.min(clientWidth / naturalWidth, clientHeight / naturalHeight)
    const [width, shownHeight] = [naturalWidth * scale, naturalHeight * scale]
    this.shown = { x: (clientWidth - width) / 2, y: (clientHeight - shownHeight) / 2, width, height: shownHeight }
    this.selection.$change(
      this.shown.x + width * 0.1,
      this.shown.y + shownHeight * 0.1,
      width * 0.8,
      shownHeight * 0.8
    )
    this.selection.addEventListener('change', this.keepInside)
    this.working = false
  },
  beforeUnmount() {
    URL.revokeObjectURL(this.url)
  },
  methods: {
    keepInside(event) {
      const { x, y, width, height } = event.detail
      const { shown } = this
      const inside =
        x >= shown.x - 1 &&
        y >= shown.y - 1 &&
        x + width <= shown.x + shown.width + 1 &&
        y + height <= shown.y + shown.height + 1
      if (!inside || width < 10 || height < 10) event.preventDefault()
    },
    async crop() {
      this.working = true
      const { x, y, width, height } = this.selection
      const original = { width: this.image.naturalWidth, height: this.image.naturalHeight }
      try {
        const area = selectedArea({ x, y, width, height }, this.shown, original)
        this.$emit('done', await cropFile(this.file, this.image, area))
      } catch (err) {
        toastError(this.$t('badphoto'))
        this.working = false
      }
    },
  },
}
</script>

<template>
  <div class="box cropper">
    <div ref="area" class="area mb-4"></div>
    <div class="buttons">
      <o-button variant="primary" :disabled="working" @click="crop">{{ $t('crop') }}</o-button>
      <o-button @click="$emit('cancel')">{{ $t('cancel') }}</o-button>
    </div>
  </div>
</template>

<style scoped>
.cropper {
  width: min(92vw, 800px);
}

.area {
  touch-action: none;
}

.area :deep(cropper-canvas) {
  height: 100%;
  min-width: 0;
  min-height: 0;
}
</style>
