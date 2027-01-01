// The words a run is told in, and rows of them drawn side by side.
import { formatNumber, t, tValue } from '../i18n'
import type { SongScore } from '../types'
import type { Stats } from './card'
import { font, roundedPath, star } from './canvas'
import type { Palette } from './palette'

export const capitalize = (text: string) => text.charAt(0).toLocaleUpperCase() + text.slice(1)

export const instrumentName = (key: string) => (key === 'other' ? t('scorecard.otherInstrument') : tValue('instrument', key))

export const percentText = (value: number) => formatNumber(value / 100, { style: 'percent', maximumFractionDigits: 0 })

export const notesText = (hit: number, missed: number) => t('scorecard.notesLine', { hit: formatNumber(hit), missed: formatNumber(missed) })

/** A recorded run in a line, but for its points. */
export const describeScore = (s: SongScore) =>
  [
    capitalize(instrumentName(s.instrument)),
    tValue('difficulty', s.difficulty),
    percentText(s.percent),
    s.star_tier ? `${s.stars}★ ${t(`stars.${s.star_tier}`)}` : `${s.stars}★`,
    s.full_combo && t('scorecard.badgeFc'),
    s.speed !== 100 && t('scorecard.speedBadge', { speed: percentText(s.speed) }),
  ].filter(Boolean).join(' · ')

export interface Item {
  width: number
  draw: (x: number) => void
}

/** Draws items side by side around or from x, shrinking them to fit width. */
export function row(ctx: CanvasRenderingContext2D, items: Item[], x: number, width: number, centered: boolean, gap: number) {
  if (!items.length) return
  const total = items.reduce((sum, item) => sum + item.width, gap * (items.length - 1))
  const scale = Math.min(1, width / total)
  ctx.save()
  ctx.translate(centered ? x - (total * scale) / 2 : x, 0)
  ctx.scale(scale, 1)
  let at = 0
  for (const item of items) {
    item.draw(at)
    at += item.width + gap
  }
  ctx.restore()
}

/** A label in a capsule, its top at y and 1.9 times size high. */
export function pill(ctx: CanvasRenderingContext2D, text: string, y: number, size: number, fill: string, ink: string, line?: string, glow?: string): Item {
  ctx.font = font(size, 700)
  const height = size * 1.9
  const width = ctx.measureText(text).width + size * 1.6
  return {
    width,
    draw: (x) => {
      ctx.save()
      if (glow) [ctx.shadowColor, ctx.shadowBlur] = [glow, 45]
      roundedPath(ctx, x, y, width, height, height / 2)
      ctx.fillStyle = fill
      ctx.fill()
      ctx.restore()
      if (line) {
        ctx.strokeStyle = line
        ctx.lineWidth = 3
        ctx.stroke()
      }
      ctx.font = font(size, 700)
      ctx.fillStyle = ink
      ctx.textAlign = 'left'
      ctx.textBaseline = 'middle'
      ctx.fillText(text, x + size * 0.8, y + height / 2 + 2)
    },
  }
}

/** Text centered on y. */
export function words(ctx: CanvasRenderingContext2D, text: string, y: number, size: number, weight: number, color: string): Item {
  ctx.font = font(size, weight)
  return {
    width: ctx.measureText(text).width,
    draw: (x) => {
      ctx.font = font(size, weight)
      ctx.fillStyle = color
      ctx.textAlign = 'left'
      ctx.textBaseline = 'middle'
      ctx.fillText(text, x, y)
    },
  }
}

// Clone Hero shows five stars, and up to seven for the best runs. YARG's five
// may be gold, silver or brutal, which a label beside them also says.
function starRow(ctx: CanvasRenderingContext2D, stars: number, y: number, radius: number, p: Palette, color: string): Item {
  const slots = Math.max(5, stars)
  const step = radius * 2.3
  return {
    width: slots * step - radius * 0.3,
    draw: (x) => {
      for (let i = 0; i < slots; i++) {
        star(ctx, x + radius + i * step, y, radius)
        ctx.fillStyle = color
        ctx.strokeStyle = i < stars ? color : p.muted
        ctx.lineWidth = 3
        if (i < stars) ctx.fill()
        ctx.stroke()
      }
    },
  }
}

/** The stars of a run and the name of their kind, centered on y. */
export function starItems(ctx: CanvasRenderingContext2D, data: Pick<Stats, 'stars' | 'starTier'>, y: number, radius: number, p: Palette): Item[] {
  if (data.stars === undefined) return []
  const tier = data.starTier && { gold: p.star, silver: p.secondary, brutal: p.frets[1] }[data.starTier]
  const items = [starRow(ctx, data.stars, y, radius, p, tier || p.star)]
  if (data.starTier) {
    // Centered on the stars: a pill is 1.9 times its text high.
    const size = radius * 1.04
    items.push(pill(ctx, t(`stars.${data.starTier}`).toLocaleUpperCase(), y - size * 0.95, size, p.surface, tier!, tier, data.starTier === 'gold' ? tier : undefined))
  }
  return items
}
