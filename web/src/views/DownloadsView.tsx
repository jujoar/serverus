import { useEffect, useState } from 'react'
import { api, errorText, type Download } from '../api'
import ErrorBanner from '../components/ErrorBanner'

const TONES: Record<Download['status'], string> = {
  pending: 'text-warning',
  downloading: 'text-accent-hover',
  completed: 'text-success',
  failed: 'text-danger',
}

export default function DownloadsView() {
  const [downloads, setDownloads] = useState<Download[]>()
  const [error, setError] = useState('')

  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    let stopped = false
    let active = false
    let timer: number | undefined
    async function poll() {
      try {
        const next = (await api.downloads()).downloads
        if (stopped) return
        setDownloads(next)
        setError('')
        active = next.some((d) => d.status === 'pending' || d.status === 'downloading')
      } catch (e) {
        if (stopped) return
        setError(errorText(e)) // keep retrying if jobs were running
      }
      if (active) timer = window.setTimeout(poll, 1000)
    }
    void poll()
    return () => {
      stopped = true
      window.clearTimeout(timer)
    }
  }, [attempt])

  return (
    <section className="flex flex-col gap-2">
      <ErrorBanner message={error} onRetry={() => { setError(''); setAttempt(attempt + 1) }} />
      {!downloads && !error && <p>Loading…</p>}
      {downloads?.length === 0 && <p className="text-muted">No downloads yet.</p>}
      <ul className="flex flex-col gap-2">
        {downloads?.map((d) => (
          <li key={d.id} className="card flex flex-col gap-2">
            <div className="flex items-start gap-3">
              <div className="mr-auto min-w-0">
                <p className="truncate font-semibold">{d.title || d.provider_song_id}</p>
                {d.artist && <p className="truncate text-muted">{d.artist}</p>}
                {d.charter && <p className="truncate text-sm text-muted">Charted by {d.charter}</p>}
              </div>
              <span className={`badge ${TONES[d.status]}`}>{d.status}</span>
            </div>
            {d.status !== 'failed' && (
              <div className="flex items-center gap-3">
                <progress className="h-2 flex-1 accent-accent" max={100} value={d.progress} aria-label={`Progress of ${d.title || d.provider_song_id}`} />
                <span className="w-12 text-right text-sm tabular-nums">{d.progress}%</span>
              </div>
            )}
            {d.note && <p className="text-sm break-words text-muted">{d.note}</p>}
            {d.downchart && !d.note && d.status !== 'failed' && d.status !== 'completed' && (
              <p className="text-sm text-muted">Missing difficulties will be generated.</p>
            )}
            {d.status === 'failed' && <p className="text-sm break-words text-danger">{d.error_message}</p>}
          </li>
        ))}
      </ul>
    </section>
  )
}
