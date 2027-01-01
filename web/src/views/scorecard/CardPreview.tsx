import type { RefObject } from 'react'
import { formatNumber, t, tValue } from '../../i18n'
import type { Aspect, CardData } from '../../scorecard/card'
import { instrumentName, percentText } from '../../scorecard/stats'

// The canvas in words, for screen readers.
function summary(d: CardData) {
  return [
    d.title,
    d.artist,
    d.game && t(`game.${d.game}`),
    d.instrument && instrumentName(d.instrument),
    d.difficulty && tValue('difficulty', d.difficulty),
    d.score !== undefined && `${t('scorecard.score')} ${formatNumber(d.score)}`,
    d.percent !== undefined && percentText(d.percent),
    d.stars !== undefined && t('scorecard.starsCount', { count: d.stars }),
    d.starTier && t(`stars.${d.starTier}`),
    d.fullCombo && t('scorecard.fc'),
    d.speed !== undefined && d.speed !== 100 && t('scorecard.speedBadge', { speed: percentText(d.speed) }),
    d.player,
  ].filter(Boolean).join(', ')
}

export default function CardPreview({ canvas, data, aspect, ready }: { canvas: RefObject<HTMLCanvasElement | null>; data: CardData; aspect: Aspect; ready: boolean }) {
  return (
    <div className="flex min-w-0 flex-col items-center gap-2">
      <canvas ref={canvas} data-aspect={aspect} className="h-auto max-h-[55dvh] w-auto max-w-full rounded-md border border-line-strong md:max-h-[68dvh]" role="img" aria-label={t('scorecard.preview', { summary: summary(data) })} />
      <p className="h-5 text-sm text-muted" aria-hidden>{!ready && t('scorecard.rendering')}</p>
    </div>
  )
}
