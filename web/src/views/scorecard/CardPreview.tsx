import type { RefObject } from 'react'
import { formatNumber, t, tValue } from '../../i18n'
import type { Aspect, CardData, Player } from '../../scorecard/card'
import { instrumentName, notesText, percentText } from '../../scorecard/stats'

const runText = (d: Player) => [
  d.name,
  d.instrument && instrumentName(d.instrument),
  d.difficulty && tValue('difficulty', d.difficulty),
  d.score !== undefined && `${t('scorecard.score')} ${formatNumber(d.score)}`,
  d.percent !== undefined && percentText(d.percent),
  d.notesHit !== undefined && d.notesMissed !== undefined && notesText(d.notesHit, d.notesMissed),
  d.stars !== undefined && t('scorecard.starsCount', { count: d.stars }),
  d.starTier && t(`stars.${d.starTier}`),
  d.fullCombo && t('scorecard.fc'),
  d.speed !== undefined && t('scorecard.speedBadge', { speed: percentText(d.speed) }),
]

// The canvas in words, for screen readers.
const summary = (d: CardData) =>
  [
    d.title,
    d.artist,
    d.album,
    d.charter && t('song.chartedBy', { charter: d.charter }),
    d.branding && d.game && t(`game.${d.game}`),
    d.band?.score !== undefined && `${t('scorecard.bandScore')} ${formatNumber(d.band.score)}`,
    d.band?.stars !== undefined && t('scorecard.starsCount', { count: d.band.stars }),
    ...d.players.flatMap(runText),
  ].filter(Boolean).join(', ')

export default function CardPreview({ canvas, data, aspect, ready }: { canvas: RefObject<HTMLCanvasElement | null>; data: CardData; aspect: Aspect; ready: boolean }) {
  return (
    <div className="flex min-w-0 flex-col items-center gap-2">
      <canvas ref={canvas} data-aspect={aspect} data-ready={ready || undefined} className="h-auto max-h-[55dvh] w-auto max-w-full rounded-md border border-line-strong md:max-h-[68dvh]" role="img" aria-label={t('scorecard.preview', { summary: summary(data) })} />
      <p className="h-5 text-sm text-muted" aria-hidden>{!ready && t('scorecard.rendering')}</p>
    </div>
  )
}
