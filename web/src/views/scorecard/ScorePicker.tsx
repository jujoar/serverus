import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import type { ScoreCard } from '../../hooks/useScoreCard'
import { formatNumber, t } from '../../i18n'
import { describeScore } from '../../scorecard/stats'
import CustomScore from './CustomScore'

/** Which score the card shows: one Clone Hero recorded, or a typed one. */
export default function ScorePicker({ card }: { card: ScoreCard }) {
  const { found, fromFile } = card
  if (!found) return <p role="status" className="text-muted">{t('scorecard.loading')}</p>
  const scores = found.scores
  const reason = found.status === 'ok' ? 'song' : found.status

  return (
    <div className="flex flex-col gap-3">
      {scores.length > 0 ? (
        <div onKeyDown={arrowKeys}>
          <Segmented label={t('scorecard.source')} options={[['game', t('scorecard.sourceGame')], ['custom', t('scorecard.sourceCustom')]]} value={fromFile ? 'game' : 'custom'} onChange={(v) => card.setWantCustom(v === 'custom')} />
        </div>
      ) : (
        <p className="notice text-sm">{t(`scorecard.none.${reason}`)}</p>
      )}
      {fromFile ? (
        <>
          <ul className="flex max-h-56 flex-col gap-2 overflow-y-auto p-1" aria-label={t('scorecard.recorded')}>
            {scores.map((s, i) => (
              <li key={`${s.instrument_id}-${s.difficulty}-${i}`}>
                <button type="button" className="btn-toggle w-full text-sm" data-focusable aria-pressed={card.picked === i} onClick={() => card.setPicked(i)}>
                  <span className="block">{describeScore(s)}</span>
                  <span className="block font-mono text-muted tabular-nums">{formatNumber(s.score)}</span>
                </button>
              </li>
            ))}
          </ul>
          {found.plays > 0 && <p className="text-sm text-muted">{t('scorecard.plays', { count: found.plays })}</p>}
        </>
      ) : (
        <CustomScore value={card.custom} onChange={card.setCustom} />
      )}
    </div>
  )
}
