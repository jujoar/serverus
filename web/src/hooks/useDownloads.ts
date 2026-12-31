import { useEffect, useRef, useState } from 'react'
import { api, ApiError, errorText, type Download } from '../api'
import { t } from '../i18n'
import { usePolled } from './usePolled'

export const isActive = (d: Download) => d.status === 'pending' || d.status === 'downloading'

/** Where a job stands, as the UI words it. */
export function jobPhase(d: Download) {
  if (d.status === 'pending') return 'queued'
  return d.finishing ? 'finishing' : d.status
}

export const jobName = (d: Download) => d.title || d.provider_song_id

const load = () => api.downloads().then((r) => r.downloads) // newest first
const delay = (list?: Download[]) => (list?.some(isActive) ? 1000 : 5000)

/** The download queue, polled faster while something is running. */
export const useDownloads = (enabled = true) => usePolled(load, delay, enabled)

/** What to read out when jobs move to another phase; never on each tick. */
export function useAnnouncements(downloads?: Download[]) {
  const seen = useRef(new Map<string, string>())
  const [changed, setChanged] = useState<Download[]>([])

  useEffect(() => {
    if (!downloads) return
    const news = downloads.filter((d) => seen.current.has(d.id) && seen.current.get(d.id) !== jobPhase(d))
    downloads.forEach((d) => seen.current.set(d.id, jobPhase(d)))
    if (news.length) setChanged(news)
  }, [downloads])

  return changed.map((d) => t(`downloads.said.${jobPhase(d)}`, { name: jobName(d) })).join(' ')
}

export function useCancelDownload(refresh: () => void) {
  // Ids stay once cancelled: such a job never runs again.
  const [cancelling, setCancelling] = useState<ReadonlySet<string>>(new Set())
  // A function, so that the message follows a language change.
  const [error, setError] = useState<{ text: () => string }>()

  async function cancel(id: string) {
    if (cancelling.has(id)) return
    setError(undefined)
    setCancelling((ids) => new Set(ids).add(id))
    try {
      await api.cancelDownload(id)
    } catch (e) {
      const late = e instanceof ApiError && e.status === 409
      setError({ text: () => (late ? t('downloads.tooLate') : errorText(e)) })
      setCancelling((ids) => new Set([...ids].filter((other) => other !== id)))
    } finally {
      refresh()
    }
  }

  return { cancelling, cancel, error: error?.text() ?? '', dismiss: () => setError(undefined) }
}
