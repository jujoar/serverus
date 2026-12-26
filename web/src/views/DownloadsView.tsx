import { useEffect, useState } from 'react'
import { api, errorText, type Download } from '../api'

const TONES: Record<Download['status'], string> = {
  pending: 'text-amber-300',
  downloading: 'text-sky-300',
  completed: 'text-emerald-400',
  failed: 'text-red-400',
}

export default function DownloadsView() {
  const [downloads, setDownloads] = useState<Download[]>()
  const [error, setError] = useState('')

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
      if (active) timer = window.setTimeout(poll, 2000)
    }
    void poll()
    return () => {
      stopped = true
      window.clearTimeout(timer)
    }
  }, [])

  return (
    <section className="flex flex-col gap-2">
      {error && <p role="alert" className="text-red-400">{error}</p>}
      {!downloads && !error && <p>Loading…</p>}
      {downloads?.length === 0 && <p className="text-zinc-400">No downloads yet.</p>}
      <ul className="flex flex-col gap-2">
        {downloads?.map((d) => (
          <li key={d.id} className="card flex flex-col gap-2">
            <div className="flex items-start gap-3">
              <div className="mr-auto min-w-0">
                <p className="truncate font-semibold">{d.title || d.provider_song_id}</p>
                <p className="truncate text-zinc-400">{d.artist}</p>
              </div>
              <span className={`badge ${TONES[d.status]}`}>{d.status}</span>
            </div>
            {d.status !== 'failed' && (
              <progress className="h-2 w-full accent-violet-500" max={100} value={d.progress} aria-label={`Progress of ${d.title}`} />
            )}
            {d.status === 'failed' && <p className="text-sm break-words text-red-400">{d.error_message}</p>}
          </li>
        ))}
      </ul>
    </section>
  )
}
