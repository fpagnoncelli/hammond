// Phones refuse larger canvases.
const MAX_PIXELS = 16e6

// Animations and drawings would be lost.
export const canCrop = (file) => /^image\/(?!gif|svg)/.test(file?.type || '')

// The part of the original image under the selection, in its pixels. `shown`
// is where the whole image is on the screen.
export function selectedArea(selection, shown, image) {
  const scale = image.width / shown.width
  const x = Math.max(0, Math.round((selection.x - shown.x) * scale))
  const y = Math.max(0, Math.round((selection.y - shown.y) * scale))
  return {
    x,
    y,
    width: Math.max(1, Math.min(image.width - x, Math.round(selection.width * scale))),
    height: Math.max(1, Math.min(image.height - y, Math.round(selection.height * scale))),
  }
}

// A new file with that part only.
export async function cropFile(file, image, { x, y, width, height }) {
  const scale = Math.min(1, Math.sqrt(MAX_PIXELS / (width * height)))
  const canvas = document.createElement('canvas')
  canvas.width = Math.round(width * scale)
  canvas.height = Math.round(height * scale)
  canvas.getContext('2d').drawImage(image, x, y, width, height, 0, 0, canvas.width, canvas.height)
  const png = file.type === 'image/png'
  const type = png ? 'image/png' : 'image/jpeg'
  const blob = await new Promise((resolve) => canvas.toBlob(resolve, type, 0.92))
  return new File([blob], file.name.replace(/\.\w+$/, '') + (png ? '.png' : '.jpg'), { type })
}
