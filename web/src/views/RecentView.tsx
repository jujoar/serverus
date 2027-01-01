import { useState } from 'react'
import { api, type Play, type Song, type SongScore } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import PlayedScore from '../components/PlayedScore'
import { songKey, stopItem } from '../hooks/player'
import { usePlayHistory } from '../hooks/usePlayHistory'
import { useAction } from '../hooks/usePolled'
import { formatDate, t } from '../i18n'
import ConfirmDialog from './ConfirmDialog'
import ScoreCardStudio from './scorecard/ScoreCardStudio'

export default function RecentView({ isAdmin }: { isAdmin: boolean }) {
  const { data, error, refresh } = usePlayHistory()
  const { busy, error: failed, run, dismiss } = useAction(refresh)
  const plays = data?.plays
  const [device, setDevice] = useState('')
  const [doomed, setDoomed] = useState<Play>()
  const [sharing, setSharing] = useState<{ song: Song; score?: SongScore }>()

  const devices = [...new Set(plays?.map((p) => p.device_name))].sort()
  const selected = devices.includes(device) ? device : ''
  const shown = plays?.filter((p) => !selected || p.device_name === selected) // newest first, as sent

  async function remove(songId: number) {
    stopItem(songKey(songId))
    await run(() => api.deleteSong(songId))
    setDoomed(undefined)
  }

  return (
    <section className="flex flex-col gap-3">
      <ErrorBanner message={failed || error} onDismiss={failed ? dismiss : undefined} onRetry={refresh} />
      <select className="input" data-focusable aria-label={t('recent.filter')} value={selected} onChange={(e) => setDevice(e.target.value)}>
        <option value="">{t('recent.allDevices')}</option>
        {devices.map((d) => <option key={d} value={d}>{d}</option>)}
      </select>
      {!plays && !error && <p>{t('common.loading')}</p>}
      <p role="status" className={data?.pending ? 'text-sm text-muted' : 'sr-only'}>
        {data?.pending ? t('played.matching', { count: data.pending }) : ''}
      </p>
      {plays?.length === 0 && !data?.pending && (
        <div className="card flex flex-col gap-2 text-muted">
          <p>{t('recent.empty')}</p>
          {data?.score_status && data.score_status !== 'ok' && (
            <p className="text-sm">{t(`scoredata.${data.score_status}`, { count: 0 })}. {t('played.setPath')}</p>
          )}
        </div>
      )}
      <ul className="flex flex-col gap-2">
        {shown?.map((play, i) => {
          const last = i === 0
          return (
            <li key={`${play.played_at}|${play.device_name}|${play.song_id}|${play.title}|${play.charter}`} className={`card flex flex-col gap-2 sm:flex-row sm:items-center sm:gap-3 ${last ? 'mb-2 border-accent/60' : 'py-3'}`} data-row tabIndex={-1}>
              <div className="min-w-0 sm:flex-1">
                {last && <p className="eyebrow mb-1 text-accent">{t('recent.lastPlayed')}</p>}
                <p className={`truncate font-semibold ${last ? 'text-xl' : ''}`} title={play.title}>{play.title}</p>
                <p className="truncate text-sm">{play.artist}</p>
                {play.charter && <p className="truncate text-xs text-muted">{t('song.chartedBy', { charter: play.charter })}</p>}
                <p className={`text-xs break-words text-muted ${last ? 'lcd mt-2' : 'mt-1 font-mono'}`}>
                  {play.device_name} · {formatDate(play.played_at)}
                </p>
                {play.score && <div className="mt-2"><PlayedScore score={play.score} newBest={play.new_best} /></div>}
              </div>
              <div className="flex flex-wrap items-center justify-end gap-2 sm:shrink-0">
                {play.song && (
                  <button className="btn-secondary text-sm" data-focusable aria-label={t('scorecard.openFor', { title: play.title })} onClick={() => setSharing({ song: play.song!, score: play.score })}>{t('scorecard.open')}</button>
                )}
                {isAdmin && (play.song_id === null
                  ? <span className="badge">{t('recent.removed')}</span>
                  : <button className="btn-secondary text-sm text-danger" data-focusable data-quick-delete aria-label={t('recent.deleteSongNamed', { title: play.title })} disabled={busy} onClick={() => setDoomed(play)}>{t('recent.deleteSong')}</button>)}
              </div>
            </li>
          )
        })}
      </ul>
      {sharing && <ScoreCardStudio song={sharing.song} score={sharing.score} onClose={() => setSharing(undefined)} />}
      {doomed?.song_id != null && (
        <ConfirmDialog
          title={t('song.deleteTitle')}
          message={t('song.deleteMessage', { title: doomed.title, artist: doomed.artist })}
          busy={busy}
          onCancel={() => setDoomed(undefined)}
          onConfirm={() => void remove(doomed.song_id!)}
        />
      )}
    </section>
  )
}
