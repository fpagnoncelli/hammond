import { describe, expect, it } from 'vitest'
import { canCrop, selectedArea } from './crop'

describe('crop', () => {
  it('is offered for photos only', () => {
    const types = ['image/jpeg', 'image/png', 'image/webp', 'image/gif', 'image/svg+xml', 'application/pdf', '']
    expect(types.filter((type) => canCrop({ type }))).toEqual(['image/jpeg', 'image/png', 'image/webp'])
    expect(canCrop(null)).toBe(false)
  })

  it('finds the selection in the original image', () => {
    const image = { width: 4000, height: 3000 }
    const shown = { x: 50, y: 0, width: 400, height: 300 }
    expect(selectedArea({ x: 150, y: 30, width: 200, height: 150 }, shown, image)).toEqual({
      x: 1000,
      y: 300,
      width: 2000,
      height: 1500,
    })
    expect(selectedArea({ x: 49.9, y: -0.1, width: 400.3, height: 300.3 }, shown, image)).toEqual({
      x: 0,
      y: 0,
      width: 4000,
      height: 3000,
    })
  })
})
