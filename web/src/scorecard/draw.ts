import { t } from '../i18n'
import { albumCover, backdrop, frets } from './backdrop'
import { coverBlock, heightOf, label, playerBlocks, songBlock, stack, type Block, type Column } from './blocks'
import { SIZES, type Aspect, type CardData } from './card'
import type { Palette } from './palette'
import { bandBlocks, bandLine, cardsBlock } from './players'

const GAP = 28

// What Instagram lays over a story covers about this much of its top and bottom.
const STORY = { top: 250, bottom: 1670 }

function results(ctx: CanvasRenderingContext2D, d: CardData, p: Palette, column: Column): Block[] {
  if (d.players.length > 1) {
    const cards = cardsBlock(ctx, d.players, p, column, 2)
    return d.band ? [bandLine(ctx, d.band, p, column), cards] : [cards]
  }
  const band = d.band ? bandBlocks(ctx, d.band, p, column) : []
  return d.players.length ? [...playerBlocks(ctx, d.players[0], p, column), ...band] : band
}

/** Draws the card on a canvas of the format's size. */
export function drawCard(ctx: CanvasRenderingContext2D, d: CardData, art: ImageBitmap | null, aspect: Aspect, p: Palette) {
  const { width: w, height: h } = SIZES[aspect]
  const several = d.players.length > 1
  ctx.save()
  backdrop(ctx, d.cover ? art : null, p, w, h)
  const kind = t(d.showcase ? 'scorecard.showcase' : 'scorecard.cardTitle').toLocaleUpperCase()
  // The game is named in words, with no logo.
  const foot = d.branding ? [d.game && t(`game.${d.game}`), 'Serverus'].filter(Boolean).join(' · ') : ''

  if (aspect === '9:16') {
    const column = { x: w / 2, width: 920, centered: true }
    frets(ctx, p, column.x, STORY.top, 260)
    label(ctx, kind, column.x, STORY.top + 60, 34, p.secondary, 'center', column.width)
    const top = STORY.top + 110
    const bottom = foot ? STORY.bottom - 70 : STORY.bottom
    const rest = [songBlock(ctx, d, p, column, 68, 2), ...results(ctx, d, p, column)]
    // The cover takes the room the rest leaves, within reason.
    const size = Math.max(several ? 220 : 300, Math.min(700, bottom - top - heightOf(rest, GAP) - GAP))
    stack(ctx, d.cover ? [coverBlock(ctx, art, p, column, size), ...rest] : rest, column, top, bottom, GAP)
    if (foot) label(ctx, foot, column.x, STORY.bottom - 25, 32, p.muted, 'center', column.width)
  } else if (aspect === '1:1') {
    const column = { x: w / 2, width: 940, centered: true }
    frets(ctx, p, column.x, 40, 200)
    label(ctx, kind, column.x, 88, 26, p.secondary, 'center', 900)
    const top = 130
    const bottom = foot ? 995 : 1045
    const below = results(ctx, d, p, column)
    if (d.cover) {
      // The song beside the cover: at the top, or in the middle with no result.
      const size = several ? 280 : 390
      const y = below.length ? top : (top + bottom - size) / 2
      albumCover(ctx, art, p, 70, y, size)
      const beside = { x: 70 + size + 40, width: 900 - size, centered: false }
      stack(ctx, [songBlock(ctx, d, p, beside, 52, 3)], beside, y, y + size, 0)
      if (below.length) stack(ctx, below, column, y + size + 25, bottom, GAP)
    } else {
      stack(ctx, [songBlock(ctx, d, p, column, 60, 2), ...below], column, top, bottom, GAP)
    }
    if (foot) label(ctx, foot, column.x, 1032, 28, p.muted, 'center', column.width)
  } else {
    const column = d.cover ? { x: 940, width: 880, centered: false } : { x: w / 2, width: 1400, centered: true }
    const bottom = foot ? 985 : 1040
    if (d.cover) {
      albumCover(ctx, art, p, 100, 150, 760)
      frets(ctx, p, 1040, 96, 200)
      label(ctx, kind, 1170, 100, 28, p.secondary, 'left', 640)
    } else {
      frets(ctx, p, column.x, 60, 200)
      label(ctx, kind, column.x, 112, 28, p.secondary, 'center', 900)
    }
    stack(ctx, [songBlock(ctx, d, p, column, 72, 2), ...results(ctx, d, p, column)], column, 150, bottom, GAP)
    if (foot) label(ctx, foot, d.cover ? w - 100 : column.x, 1030, 28, p.muted, d.cover ? 'right' : 'center', column.width)
  }
  ctx.restore()
}
