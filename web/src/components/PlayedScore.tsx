import type { SongScore } from '../api'
import { formatNumber, t } from '../i18n'
import { describeScore } from '../scorecard/stats'

/** What Clone Hero recorded for a play: the new best it set, or else the best. */
export default function PlayedScore({ score, newBest }: { score: SongScore; newBest?: boolean }) {
  return (
    <p className="flex max-w-full flex-wrap items-center gap-x-2 gap-y-1 text-sm">
      <span className={`badge ${newBest ? 'border-accent/50 text-accent' : ''}`}>{t(newBest ? 'played.newBest' : 'played.best')}</span>
      {score.full_combo && <span className="badge border-accent/50 text-accent">{t('scorecard.badgeFc')}</span>}
      <span className="break-words">{describeScore({ ...score, full_combo: false })}</span>
      <span className="font-mono font-semibold tabular-nums">{formatNumber(score.score)}</span>
    </p>
  )
}
