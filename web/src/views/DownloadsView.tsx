import { useState } from 'react'
import { api, errorText, type Download } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import ImportButton from '../components/imports/ImportButton'
import { isActive, useAnnouncements, useCancelDownload, useDownloads } from '../hooks/useDownloads'
import { t } from '../i18n'
import DownloadRow from './DownloadRow'

export default function DownloadsView({ isAdmin }: { isAdmin: boolean }) {
  const { data: downloads, error, refresh } = useDownloads()
  const { cancelling, cancel, error: cancelError, dismiss } = useCancelDownload(refresh)
  const announcement = useAnnouncements(downloads)
  const [retryError, setRetryError] = useState('')
  const [retrying, setRetrying] = useState('')
  const [open, setOpen] = useState<ReadonlySet<string>>(new Set())

  function toggle(id: string, next: boolean) {
    setOpen((before) => {
      const after = new Set(before)
      if (next) after.add(id)
      else after.delete(id)
      return after
    })
  }

  // Queues the same song again; the old entry stays in the history.
  async function retry(d: Download) {
    setRetrying(d.id)
    setRetryError('')
    try {
      const { provider_id, provider_song_id, title, artist, charter } = d
      await api.enqueueDownload({ provider_id, provider_song_id, title, artist, charter }, d.downchart)
      refresh()
    } catch (e) {
      setRetryError(errorText(e))
    } finally {
      setRetrying('')
    }
  }

  const groups = [
    { id: 'active' as const, rows: downloads?.filter(isActive) ?? [] },
    { id: 'history' as const, rows: downloads?.filter((d) => !isActive(d)) ?? [] },
  ]
  const retryable = (d: Download) => isAdmin && (d.status === 'failed' || d.status === 'cancelled')

  return (
    <section className="flex flex-col gap-4">
      <ErrorBanner message={error} onRetry={refresh} />
      <ErrorBanner message={cancelError || retryError} onDismiss={() => { dismiss(); setRetryError('') }} />
      <p role="status" className="sr-only">{announcement}</p>
      {isAdmin && <div className="flex justify-end"><ImportButton /></div>}
      {!downloads && !error && <p>{t('common.loading')}</p>}
      {downloads?.length === 0 && <p className="text-muted">{t('downloads.empty')}</p>}
      {groups.map(({ id, rows }) => rows.length > 0 && (
        <div key={id} className="flex flex-col gap-2">
          <h2 className="eyebrow">{t(`downloads.${id}`)} · {rows.length}</h2>
          <ul className="flex flex-col gap-2">
            {rows.map((d) => (
              <DownloadRow key={d.id} download={d} open={open.has(d.id)} onOpenChange={(next) => toggle(d.id, next)} cancelling={cancelling.has(d.id)} retrying={retrying === d.id}
                onCancel={() => void cancel(d.id)} onRetry={retryable(d) ? () => void retry(d) : undefined} />
            ))}
          </ul>
        </div>
      ))}
    </section>
  )
}
