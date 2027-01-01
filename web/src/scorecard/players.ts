// Several players of one game: a small card each, and the band's result.
import { formatNumber, t, tValue } from '../i18n'
import { rowBlock, scoreBlocks, type Block, type Column } from './blocks'
import type { Band, Player } from './card'
import { fit, font, roundedPath } from './canvas'
import type { Palette } from './palette'
import { capitalize, instrumentName, notesText, percentText, pill, row, starItems, words } from './stats'

export function bandBlocks(ctx: CanvasRenderingContext2D, band: Band, p: Palette, column: Column): Block[] {
  const blocks = band.score === undefined ? [] : scoreBlocks(ctx, t('scorecard.bandScore'), band.score, p, column)
  if (band.stars !== undefined) blocks.push(rowBlock(ctx, column, 56, (y) => starItems(ctx, band, y + 28, 25, p)))
  return blocks
}

/** The band's result on one line, which leaves its players the room. */
export function bandLine(ctx: CanvasRenderingContext2D, band: Band, p: Palette, column: Column): Block {
  return {
    height: 150,
    draw: (y) => {
      row(ctx, [words(ctx, t('scorecard.bandScore').toLocaleUpperCase(), y + 14, 28, 600, p.muted)], column.x, column.width, column.centered, 0)
      row(ctx, [
        ...(band.score !== undefined ? [words(ctx, formatNumber(band.score), y + 96, 104, 800, p.accent)] : []),
        ...starItems(ctx, band, y + 96, 24, p),
      ], column.x, column.width, column.centered, 32)
    },
  }
}

const PAD = 24
const GAP = 20

const part = (d: Player) =>
  [
    d.instrument && capitalize(instrumentName(d.instrument)),
    d.difficulty && tValue('difficulty', d.difficulty),
    d.speed !== undefined && t('scorecard.speedBadge', { speed: percentText(d.speed) }),
  ].filter(Boolean).join(' · ')

/** The players in columns; the lines a card has are those any of them needs, so that the cards line up. */
export function cardsBlock(ctx: CanvasRenderingContext2D, players: Player[], p: Palette, column: Column, columns: number): Block {
  // The name has a line of its own, as a column is narrow.
  const heights = {
    name: players.some((d) => d.name) ? 52 : 0,
    part: players.some((d) => part(d)) ? 40 : 0,
    score: players.some((d) => d.score !== undefined || d.percent !== undefined) ? 62 : 0,
    result: players.some((d) => d.stars !== undefined || d.fullCombo) ? 52 : 0,
    notes: players.some((d) => d.notesHit !== undefined) ? 38 : 0,
  }
  const content = Object.values(heights).reduce((sum, h) => sum + h, 0)
  const height = content ? content + PAD * 2 : 0
  const lines = content ? Math.ceil(players.length / columns) : 0
  const width = (column.width - GAP * (columns - 1)) / columns
  const left = column.centered ? column.x - column.width / 2 : column.x

  function card(d: Player, x: number, y: number) {
    roundedPath(ctx, x, y, width, height, 24)
    ctx.fillStyle = p.surface
    ctx.fill()
    ctx.strokeStyle = p.line
    ctx.lineWidth = 3
    ctx.stroke()
    const inner = width - PAD * 2
    x += PAD
    y += PAD

    // text shrinks to fit, from its left edge.
    function line(text: string, at: number, size: number, weight: number, color: string, room = inner) {
      const shown = fit(ctx, text, room, size, weight)
      ctx.fillStyle = color
      ctx.textAlign = 'left'
      ctx.textBaseline = 'middle'
      ctx.fillText(shown, x, at)
    }

    if (heights.name) {
      line(d.name, y + 25, 42, 800, p.text)
      y += heights.name
    }
    if (heights.part) {
      line(part(d), y + 19, 30, 600, p.secondary)
      y += heights.part
    }
    if (heights.score) {
      let used = 0
      if (d.percent !== undefined) {
        ctx.font = font(36, 700)
        ctx.fillStyle = p.text
        ctx.textAlign = 'right'
        ctx.textBaseline = 'middle'
        ctx.fillText(percentText(d.percent), x + inner, y + 31)
        used = ctx.measureText(percentText(d.percent)).width + 20
      }
      if (d.score !== undefined) line(formatNumber(d.score), y + 31, 54, 800, p.accent, inner - used)
      y += heights.score
    }
    if (heights.result) {
      row(ctx, [
        ...starItems(ctx, d, y + 26, 18, p),
        ...(d.fullCombo ? [pill(ctx, t('scorecard.badgeFc'), y + 26 - 23, 24, p.accent, p.onAccent)] : []),
      ], x, inner, false, 20)
      y += heights.result
    }
    if (d.notesHit !== undefined && d.notesMissed !== undefined) line(notesText(d.notesHit, d.notesMissed), y + 20, 28, 400, p.secondary)
  }

  return {
    height: Math.max(lines * (height + GAP) - GAP, 0),
    draw: (y) => {
      if (!lines) return
      players.forEach((d, i) => {
        // One left over on the last line stands in its middle.
        const alone = i === players.length - 1 && i % columns === 0
        const x = alone ? left + (column.width - width) / 2 : left + (i % columns) * (width + GAP)
        card(d, x, y + Math.floor(i / columns) * (height + GAP))
      })
    },
  }
}
