import { cover, font, roundedPath } from './canvas'
import type { Palette } from './palette'

/** The card's background: the cover, blurred and dimmed enough to read on. */
export function backdrop(ctx: CanvasRenderingContext2D, art: ImageBitmap | null, p: Palette, w: number, h: number) {
  ctx.fillStyle = p.canvas
  ctx.fillRect(0, 0, w, h)
  if (art) {
    // Shrunk and stretched back, which blurs where canvas filters are missing.
    const small = document.createElement('canvas')
    small.width = small.height = 24
    cover(small.getContext('2d')!, art, 0, 0, 24, 24)
    ctx.imageSmoothingQuality = 'high'
    cover(ctx, small, 0, 0, w, h)
    ctx.globalAlpha = 0.85
    ctx.fillRect(0, 0, w, h)
    ctx.globalAlpha = 1
  } else {
    const glow = ctx.createRadialGradient(w / 2, 0, 0, w / 2, 0, Math.max(w, h) * 0.8)
    glow.addColorStop(0, p.surface)
    glow.addColorStop(1, p.canvas)
    ctx.fillStyle = glow
    ctx.fillRect(0, 0, w, h)
  }
  const vignette = ctx.createRadialGradient(w / 2, h / 2, Math.min(w, h) * 0.4, w / 2, h / 2, Math.max(w, h) * 0.75)
  vignette.addColorStop(0, 'transparent')
  vignette.addColorStop(1, p.canvas)
  ctx.fillStyle = vignette
  ctx.fillRect(0, 0, w, h)
}

/** The five frets, as a row of bars centered on x. */
export function frets(ctx: CanvasRenderingContext2D, p: Palette, x: number, y: number, width: number) {
  const gap = width / 20
  const bar = (width - gap * 4) / 5
  p.frets.forEach((color, i) => {
    ctx.fillStyle = color
    roundedPath(ctx, x - width / 2 + i * (bar + gap), y, bar, Math.max(width / 30, 6), 4)
    ctx.fill()
  })
}

/** The album cover in a square, or a drawing of a note where there is none. */
export function albumCover(ctx: CanvasRenderingContext2D, art: ImageBitmap | null, p: Palette, x: number, y: number, size: number) {
  const radius = size / 24
  ctx.save()
  ctx.shadowColor = 'rgb(0 0 0 / 0.45)'
  ctx.shadowBlur = 40
  ctx.shadowOffsetY = 16
  roundedPath(ctx, x, y, size, size, radius)
  ctx.fillStyle = p.surface
  ctx.fill()
  ctx.restore()
  ctx.save()
  roundedPath(ctx, x, y, size, size, radius)
  ctx.clip()
  if (art) cover(ctx, art, x, y, size, size)
  else {
    ctx.fillStyle = p.accent
    ctx.font = font(size * 0.5, 600)
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText('♫', x + size / 2, y + size * 0.44)
    frets(ctx, p, x + size / 2, y + size * 0.8, size * 0.6)
  }
  ctx.restore()
  roundedPath(ctx, x, y, size, size, radius)
  ctx.strokeStyle = p.line
  ctx.lineWidth = 3
  ctx.stroke()
}
