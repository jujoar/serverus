import { formatNumber, t, tValue } from '../i18n'
import type { SongScore } from '../types'
import type { CardData } from './card'
import { font, roundedPath, star } from './canvas'
import type { Palette } from './palette'

export const capitalize = (text: string) => text.charAt(0).toLocaleUpperCase() + text.slice(1)

export const instrumentName = (key: string) => (key === 'other' ? t('scorecard.otherInstrument') : tValue('instrument', key))

export const percentText = (value: number) => formatNumber(value / 100, { style: 'percent', maximumFractionDigits: 0 })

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

interface Item {
  width: number
  draw: (x: number) => void
}

/** Draws items side by side around or from x, shrinking them to fit width. */
function row(ctx: CanvasRenderingContext2D, items: Item[], x: number, width: number, centered: boolean, gap: number) {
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

function pill(ctx: CanvasRenderingContext2D, text: string, y: number, size: number, fill: string, ink: string, line?: string, glow?: string): Item {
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

function words(ctx: CanvasRenderingContext2D, text: string, y: number, size: number, weight: number, color: string): Item {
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
function starRow(ctx: CanvasRenderingContext2D, stars: number, y: number, radius: number, p: Palette, color = p.star): Item {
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

/** The instrument, score, accuracy, stars and badges, from y down. */
export function stats(ctx: CanvasRenderingContext2D, data: CardData, p: Palette, x: number, y: number, width: number, centered: boolean, scale: number) {
  const chips: Item[] = []
  if (data.instrument) chips.push(pill(ctx, capitalize(instrumentName(data.instrument)), y, 32 * scale, p.surface, p.text, p.line))
  if (data.difficulty) chips.push(pill(ctx, tValue('difficulty', data.difficulty), y, 32 * scale, p.surface, p.text, p.line))
  if (data.speed !== undefined && data.speed !== 100) {
    chips.push(pill(ctx, t('scorecard.speedBadge', { speed: percentText(data.speed) }), y, 32 * scale, p.surface, p.warning, p.warning))
  }
  row(ctx, chips, x, width, centered, 16)
  if (chips.length) y += 32 * scale * 1.9 + 28 * scale

  if (data.score !== undefined) {
    row(ctx, [words(ctx, t('scorecard.score').toLocaleUpperCase(), y + 14 * scale, 28 * scale, 600, p.muted)], x, width, centered, 0)
    row(ctx, [words(ctx, formatNumber(data.score), y + 108 * scale, 140 * scale, 800, p.accent)], x, width, centered, 0)
    y += 196 * scale
  }

  const result: Item[] = []
  if (data.percent !== undefined) result.push(words(ctx, percentText(data.percent), y + 34 * scale, 68 * scale, 700, p.text))
  if (data.stars !== undefined) {
    const tier = data.starTier && { gold: p.star, silver: p.secondary, brutal: p.frets[1] }[data.starTier]
    result.push(starRow(ctx, data.stars, y + 34 * scale, 25 * scale, p, tier || p.star))
    if (data.starTier) {
      // Centered on the stars: a pill is 1.9 times its text high.
      result.push(pill(ctx, t(`stars.${data.starTier}`).toLocaleUpperCase(), y + 34 * scale - 26 * scale * 0.95, 26 * scale, p.surface, tier!, tier, data.starTier === 'gold' ? tier : undefined))
    }
  }
  row(ctx, result, x, width, centered, 36 * scale)
  if (result.length) y += 100 * scale

  if (data.fullCombo) {
    row(ctx, [pill(ctx, t('scorecard.fc').toLocaleUpperCase(), y, 36 * scale, p.accent, p.onAccent, undefined, p.accent)], x, width, centered, 0)
  }
}
