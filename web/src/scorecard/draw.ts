import { t } from '../i18n'
import { albumCover, backdrop, frets } from './backdrop'
import { hasResult, SIZES, type Aspect, type CardData } from './card'
import { clip, font, wrap } from './canvas'
import type { Palette } from './palette'
import { stats } from './stats'

interface Column {
  x: number // its center, or its left edge
  width: number
  centered: boolean
}

/** Title, artist, album and charter from y down; returns where they end. */
function song(ctx: CanvasRenderingContext2D, d: CardData, p: Palette, column: Column, y: number, size: number, lines: number) {
  ctx.textAlign = column.centered ? 'center' : 'left'
  ctx.textBaseline = 'top'
  ctx.font = font(size, 800)
  ctx.fillStyle = p.text
  for (const line of wrap(ctx, d.title, column.width, lines)) {
    ctx.fillText(line, column.x, y)
    y += size * 1.18
  }
  const details: [string, number, number, string][] = [
    [d.artist, size * 0.66, 600, p.accent],
    [d.album, size * 0.5, 400, p.secondary],
    [d.charter && t('song.chartedBy', { charter: d.charter }), size * 0.46, 400, p.secondary],
  ]
  y += size * 0.12
  for (const [text, height, weight, color] of details) {
    if (!text) continue
    ctx.font = font(height, weight)
    ctx.fillStyle = color
    ctx.fillText(clip(ctx, text, column.width), column.x, y)
    y += height * 1.45
  }
  return y
}

function label(ctx: CanvasRenderingContext2D, text: string, x: number, y: number, size: number, color: string, align: CanvasTextAlign, width: number) {
  ctx.font = font(size, 700)
  ctx.fillStyle = color
  ctx.textAlign = align
  ctx.textBaseline = 'middle'
  ctx.fillText(clip(ctx, text, width), x, y)
}

/** Draws the card on a canvas of the format's size. */
export function drawCard(ctx: CanvasRenderingContext2D, d: CardData, art: ImageBitmap | null, aspect: Aspect, p: Palette) {
  const { width: w, height: h } = SIZES[aspect]
  ctx.save()
  backdrop(ctx, art, p, w, h)
  const kind = t(hasResult(d) ? 'scorecard.cardTitle' : 'scorecard.showcase')
  // A recorded run says which game it was in, in words and with no logo.
  const eyebrow = [kind, d.game && t(`game.${d.game}`)].filter(Boolean).join(' · ').toLocaleUpperCase()
  // The player and the mark share the bottom line, or each has it to itself.
  const foot = h - 54
  // With no result to show, the song moves down to the middle.
  const drop = hasResult(d) ? 0 : { '9:16': 200, '1:1': 150, '16:9': 170 }[aspect]

  if (aspect === '9:16') {
    frets(ctx, p, w / 2, 70, 260)
    label(ctx, eyebrow, w / 2, 130, 32, p.secondary, 'center', 900)
    albumCover(ctx, art, p, 190, 180 + drop, 700)
    const column = { x: w / 2, width: 920, centered: true }
    const end = song(ctx, d, p, column, 930 + drop, 68, 2)
    stats(ctx, d, p, column.x, end + 40, column.width, true, 1)
    if (d.player) label(ctx, d.player, w / 2, h - 124, 46, p.text, 'center', 900)
    if (d.watermark) label(ctx, 'Serverus', w / 2, foot, 30, p.muted, 'center', 400)
  } else {
    const square = aspect === '1:1'
    if (square) {
      frets(ctx, p, w / 2, 40, 200)
      label(ctx, eyebrow, w / 2, 88, 26, p.secondary, 'center', 900)
      albumCover(ctx, art, p, 70, 130 + drop, 390)
      song(ctx, d, p, { x: 500, width: 510, centered: false }, 150 + drop, 52, 3)
      stats(ctx, d, p, w / 2, 562 + drop, 940, true, 0.9)
    } else {
      albumCover(ctx, art, p, 100, 150, 760)
      frets(ctx, p, 1040, 96, 200)
      label(ctx, eyebrow, 1170, 100, 28, p.secondary, 'left', 640)
      const column = { x: 940, width: 880, centered: false }
      const end = song(ctx, d, p, column, 160 + drop, 72, 2)
      stats(ctx, d, p, column.x, end + 36, column.width, false, 0.95)
    }
    const left = square ? 70 : 100
    const right = square ? w - 70 : w - 100
    if (d.player) label(ctx, d.player, left, foot, 36, p.text, 'left', square ? 700 : 760)
    if (d.watermark) label(ctx, 'Serverus', right, foot, 28, p.muted, 'right', 300)
  }
  ctx.restore()
}
