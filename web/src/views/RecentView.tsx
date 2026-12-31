import { useState } from 'react'
import { api, type Play } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import { useResource } from '../hooks/useResource'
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
    await run(() => api.deleteSong(songId))
    setDoomed(undefined)
  }

  return (
    <section className="flex flex-col gap-3">
      <ErrorBanner message={error} onDismiss={dismiss} onRetry={retry} />
      <select className="input" data-focusable aria-label="Filter by device" value={selected} onChange={(e) => setDevice(e.target.value)}>
        <option value="">All devices</option>
        {devices.map((d) => <option key={d} value={d}>{d}</option>)}
      </select>
      {!plays && !error && <p>Loading…</p>}
      {plays?.length === 0 && <p className="text-muted">Nothing played yet.</p>}
      <ul className="flex flex-col gap-2">
        {shown?.map((play, i) => {
          const last = i === 0
          return (
            <li key={`${play.played_at}-${i}`} className={`card flex flex-col gap-2 sm:flex-row sm:items-center sm:gap-3 ${last ? 'mb-2 border-accent/60' : 'py-3'}`}>
              <div className="min-w-0 sm:flex-1">
                {last && <p className="eyebrow mb-1 text-accent">Last played</p>}
                <p className={`truncate font-semibold ${last ? 'text-xl' : ''}`} title={play.title}>{play.title}</p>
                <p className="truncate text-sm">{play.artist}</p>
                {play.charter && <p className="truncate text-xs text-muted">Charted by {play.charter}</p>}
                <p className={`text-xs break-words text-muted ${last ? 'lcd mt-2' : 'mt-1 font-mono'}`}>
                  {play.device_name} · {new Date(play.played_at).toLocaleString()}
                </p>
              </div>
              {isAdmin && (play.song_id === null
                ? <span className="badge self-start sm:self-center">Removed from library</span>
                : <button className="btn-secondary shrink-0 self-end text-sm text-danger sm:self-center" data-focusable data-quick-delete aria-label={`Delete song ${play.title}`} disabled={busy} onClick={() => setDoomed(play)}>Delete song</button>)}
            </li>
          )
        })}
      </ul>
      {doomed?.song_id != null && (
        <ConfirmDialog
          title="Delete song?"
          message={`"${doomed.title}" by ${doomed.artist} will be permanently deleted from disk.`}
          busy={busy}
          onCancel={() => setDoomed(undefined)}
          onConfirm={() => void remove(doomed.song_id!)}
        />
      )}
    </section>
  )
}
