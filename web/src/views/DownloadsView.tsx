import { useEffect, useState } from 'react'
import { api, errorText, type Download } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import { t } from '../i18n'
import DownloadRow from './DownloadRow'

const isActive = (d: Download) => d.status === 'pending' || d.status === 'downloading'

export default function DownloadsView({ isAdmin }: { isAdmin: boolean }) {
  const [downloads, setDownloads] = useState<Download[]>()
  const [error, setError] = useState('')
  const [retrying, setRetrying] = useState('')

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
        active = next.some(isActive)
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

  // Queues the same song again; the failed entry stays in the history.
  async function retry(d: Download) {
    setRetrying(d.id)
    setError('')
    try {
      const { provider_id, provider_song_id, title, artist, charter } = d
      await api.enqueueDownload({ provider_id, provider_song_id, title, artist, charter }, d.downchart)
      setAttempt((n) => n + 1) // reload and poll again
    } catch (e) {
      setError(errorText(e))
    } finally {
      setRetrying('')
    }
  }

  const groups = [
    { id: 'active' as const, rows: downloads?.filter(isActive) ?? [] },
    { id: 'history' as const, rows: downloads?.filter((d) => !isActive(d)) ?? [] },
  ]

  return (
    <section className="flex flex-col gap-4">
      <ErrorBanner message={error} onRetry={() => { setError(''); setAttempt(attempt + 1) }} />
      {!downloads && !error && <p>{t('common.loading')}</p>}
      {downloads?.length === 0 && <p className="text-muted">{t('downloads.empty')}</p>}
      {groups.map(({ id, rows }) => rows.length > 0 && (
        <div key={id} className="flex flex-col gap-2">
          <h2 className="eyebrow">{t(`downloads.${id}`)} · {rows.length}</h2>
          <ul className="flex flex-col gap-2">
            {rows.map((d) => (
              <DownloadRow key={d.id} download={d} onRetry={isAdmin && d.status === 'failed' && retrying !== d.id ? () => void retry(d) : undefined} />
            ))}
          </ul>
        </div>
      ))}
    </section>
  )
}
