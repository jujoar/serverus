import { useState } from 'react'
import { api, type Play } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import { songKey, stopItem } from '../hooks/player'
import { useResource } from '../hooks/useResource'
import { formatDate, t } from '../i18n'
import ConfirmDialog from './ConfirmDialog'

const load = async () => (await api.plays()).plays

export default function RecentView({ isAdmin }: { isAdmin: boolean }) {
  const { data: plays, error, busy, run, retry, dismiss } = useResource(load)
  const [device, setDevice] = useState('')
  const [doomed, setDoomed] = useState<Play>()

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
      <ErrorBanner message={error} onDismiss={dismiss} onRetry={retry} />
      <select className="input" data-focusable aria-label={t('recent.filter')} value={selected} onChange={(e) => setDevice(e.target.value)}>
        <option value="">{t('recent.allDevices')}</option>
        {devices.map((d) => <option key={d} value={d}>{d}</option>)}
      </select>
      {!plays && !error && <p>{t('common.loading')}</p>}
      {plays?.length === 0 && <p className="text-muted">{t('recent.empty')}</p>}
      <ul className="flex flex-col gap-2">
        {shown?.map((play, i) => {
          const last = i === 0
          return (
            <li key={`${play.played_at}-${i}`} className={`card flex flex-col gap-2 sm:flex-row sm:items-center sm:gap-3 ${last ? 'mb-2 border-accent/60' : 'py-3'}`} data-row tabIndex={-1}>
              <div className="min-w-0 sm:flex-1">
                {last && <p className="eyebrow mb-1 text-accent">{t('recent.lastPlayed')}</p>}
                <p className={`truncate font-semibold ${last ? 'text-xl' : ''}`} title={play.title}>{play.title}</p>
                <p className="truncate text-sm">{play.artist}</p>
                {play.charter && <p className="truncate text-xs text-muted">{t('song.chartedBy', { charter: play.charter })}</p>}
                <p className={`text-xs break-words text-muted ${last ? 'lcd mt-2' : 'mt-1 font-mono'}`}>
                  {play.device_name} · {formatDate(play.played_at)}
                </p>
              </div>
              {isAdmin && (play.song_id === null
                ? <span className="badge self-start sm:self-center">{t('recent.removed')}</span>
                : <button className="btn-secondary shrink-0 self-end text-sm text-danger sm:self-center" data-focusable data-quick-delete aria-label={t('recent.deleteSongNamed', { title: play.title })} disabled={busy} onClick={() => setDoomed(play)}>{t('recent.deleteSong')}</button>)}
            </li>
          )
        })}
      </ul>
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
