import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import type { ScoreCard } from '../../hooks/useScoreCard'
import { formatNumber, t } from '../../i18n'
import { describeScore } from '../../scorecard/stats'
import CustomScore from './CustomScore'

/** Which score the card shows: one a game recorded, or a typed one. */
export default function ScorePicker({ card }: { card: ScoreCard }) {
  const { found, scores, fromFile, lineup } = card
  if (!found) return <p role="status" className="text-muted">{t('scorecard.loading')}</p>
  // Where YARG was read too, neither game has a score of the song.
  const reason = found.yarg_status === 'ok' && (found.status === 'ok' || found.status === 'missing') ? 'either' : found.status === 'ok' ? 'song' : found.status
  const games = new Set(scores.map((s) => s.source_game ?? 'clone_hero'))
  const recorded = t(games.size > 1 ? 'scorecard.sourceRecorded' : games.has('yarg') ? 'scorecard.sourceYarg' : 'scorecard.sourceGame')

  return (
    <div className="flex flex-col gap-3">
      {scores.length > 0 ? (
        <div onKeyDown={arrowKeys}>
          <Segmented label={t('scorecard.source')} options={[['game', recorded], ['custom', t('scorecard.sourceCustom')]]} value={fromFile ? 'game' : 'custom'} onChange={(v) => card.setWantCustom(v === 'custom')} />
        </div>
      ) : (
        <p className="notice text-sm">{t(`scorecard.none.${reason}`)}</p>
      )}
      {fromFile ? (
        <>
          <ul className="flex max-h-56 flex-col gap-2 overflow-y-auto p-1" aria-label={t('scorecard.recorded')}>
            {scores.map((s, i) => (
              <li key={`${s.source_game}-${s.instrument_id}-${s.difficulty}-${i}`}>
                <button type="button" className="btn-toggle w-full text-sm" data-focusable aria-pressed={card.picked === i} onClick={() => card.setPicked(i)}>
                  {(games.size > 1 || s.player || (i === 0 && lineup)) && (
                    <span className="mb-1 flex flex-wrap items-center gap-2">
                      {games.size > 1 && <span className="badge">{t(`game.${s.source_game ?? 'clone_hero'}`)}</span>}
                      {s.player && <span className="break-all text-muted">{s.player}</span>}
                      {i === 0 && lineup && <span className="badge text-info">{t('scorecard.lineup', { count: lineup.length })}</span>}
                    </span>
                  )}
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
