// The parts of a card, each of a known height, so that a column of them can be
// made to fit whatever is chosen.
import { formatNumber, t, tValue } from '../i18n'
import { albumCover } from './backdrop'
import type { CardData, Player } from './card'
import { clip, font, wrap } from './canvas'
import type { Palette } from './palette'
import { capitalize, instrumentName, notesText, percentText, pill, row, starItems, words, type Item } from './stats'

export interface Column {
  x: number // its center, or its left edge
  width: number
  centered: boolean
}

export interface Block {
  height: number
  draw: (y: number) => void
}

export const heightOf = (blocks: Block[], gap: number) => blocks.reduce((sum, b) => sum + b.height, gap * Math.max(blocks.length - 1, 0))

/** Draws the blocks one below the other, in the middle of top to bottom, and smaller if they do not fit. */
export function stack(ctx: CanvasRenderingContext2D, blocks: Block[], column: Column, top: number, bottom: number, gap: number) {
  const total = heightOf(blocks, gap)
  const scale = Math.min(1, (bottom - top) / total)
  ctx.save()
  ctx.translate(column.x, top + (bottom - top - total * scale) / 2)
  ctx.scale(scale, scale)
  ctx.translate(-column.x, 0)
  let y = 0
  for (const block of blocks) {
    block.draw(y)
    y += block.height + gap
  }
  ctx.restore()
}

export function label(ctx: CanvasRenderingContext2D, text: string, x: number, y: number, size: number, color: string, align: CanvasTextAlign, width: number) {
  ctx.font = font(size, 700)
  ctx.fillStyle = color
  ctx.textAlign = align
  ctx.textBaseline = 'middle'
  ctx.fillText(clip(ctx, text, width), x, y)
}

export function coverBlock(ctx: CanvasRenderingContext2D, art: ImageBitmap | null, p: Palette, column: Column, size: number): Block {
  return { height: size, draw: (y) => albumCover(ctx, art, p, column.centered ? column.x - size / 2 : column.x, y, size) }
}

/** Title, artist, album and charter. */
export function songBlock(ctx: CanvasRenderingContext2D, d: CardData, p: Palette, column: Column, size: number, lines: number): Block {
  ctx.font = font(size, 800)
  const title = wrap(ctx, d.title, column.width, lines)
  const details = ([
    [d.artist, size * 0.66, 600, p.accent],
    [d.album, size * 0.5, 400, p.secondary],
    [d.charter && t('song.chartedBy', { charter: d.charter }), size * 0.46, 400, p.secondary],
  ] as [string, number, number, string][]).filter(([text]) => text)
  return {
    height: title.length * size * 1.18 + size * 0.12 + details.reduce((sum, [, height]) => sum + height * 1.45, 0),
    draw: (y) => {
      ctx.textAlign = column.centered ? 'center' : 'left'
      ctx.textBaseline = 'top'
      ctx.font = font(size, 800)
      ctx.fillStyle = p.text
      for (const line of title) {
        ctx.fillText(line, column.x, y)
        y += size * 1.18
      }
      y += size * 0.12
      for (const [text, height, weight, color] of details) {
        ctx.font = font(height, weight)
        ctx.fillStyle = color
        ctx.fillText(clip(ctx, text, column.width), column.x, y)
        y += height * 1.45
      }
    },
  }
}

export const rowBlock = (ctx: CanvasRenderingContext2D, column: Column, height: number, items: (y: number) => Item[], gap = 36): Block => ({
  height,
  draw: (y) => row(ctx, items(y), column.x, column.width, column.centered, gap),
})

/** A big number under its name. */
export function scoreBlocks(ctx: CanvasRenderingContext2D, name: string, score: number, p: Palette, column: Column): Block[] {
  return [{
    height: 168,
    draw: (y) => {
      row(ctx, [words(ctx, name.toLocaleUpperCase(), y + 14, 28, 600, p.muted)], column.x, column.width, column.centered, 0)
      row(ctx, [words(ctx, formatNumber(score), y + 108, 140, 800, p.accent)], column.x, column.width, column.centered, 0)
    },
  }]
}

/** The one player's run, large. */
export function playerBlocks(ctx: CanvasRenderingContext2D, d: Player, p: Palette, column: Column): Block[] {
  const blocks: Block[] = []
  const speed = d.speed !== undefined && t('scorecard.speedBadge', { speed: percentText(d.speed) })
  if (d.instrument || d.difficulty || speed) {
    blocks.push(rowBlock(ctx, column, 61, (y) => [
      ...(d.instrument ? [pill(ctx, capitalize(instrumentName(d.instrument)), y, 32, p.surface, p.text, p.line)] : []),
      ...(d.difficulty ? [pill(ctx, tValue('difficulty', d.difficulty), y, 32, p.surface, p.text, p.line)] : []),
      ...(speed ? [d.speed === 100 ? pill(ctx, speed, y, 32, p.surface, p.secondary, p.line) : pill(ctx, speed, y, 32, p.surface, p.warning, p.warning)] : []),
    ], 16))
  }
  if (d.score !== undefined) blocks.push(...scoreBlocks(ctx, t('scorecard.score'), d.score, p, column))
  if (d.percent !== undefined || d.stars !== undefined) {
    blocks.push(rowBlock(ctx, column, 68, (y) => [
      ...(d.percent !== undefined ? [words(ctx, percentText(d.percent), y + 34, 68, 700, p.text)] : []),
      ...starItems(ctx, d, y + 34, 25, p),
    ]))
  }
  const { notesHit, notesMissed } = d
  if (notesHit !== undefined && notesMissed !== undefined) {
    blocks.push(rowBlock(ctx, column, 44, (y) => [words(ctx, notesText(notesHit, notesMissed), y + 22, 36, 600, p.secondary)]))
  }
  if (d.fullCombo) {
    blocks.push(rowBlock(ctx, column, 68, (y) => [pill(ctx, t('scorecard.fc').toLocaleUpperCase(), y, 36, p.accent, p.onAccent, undefined, p.accent)]))
  }
  if (d.name) blocks.push({ height: 58, draw: (y) => label(ctx, d.name, column.x, y + 29, 48, p.text, column.centered ? 'center' : 'left', column.width) })
  return blocks
}
