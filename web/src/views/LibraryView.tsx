import { useCallback, useEffect, useState } from 'react'
import { api, errorText, type Song } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
import ScanProgress from '../components/ScanProgress'
import { useScanStatus } from '../hooks/useScanStatus'
import { t } from '../i18n'
import ConfirmDialog from './ConfirmDialog'
import DownchartDialog from './DownchartDialog'

// shortcut: renders every match, virtualize the list if large libraries get slow.
export default function LibraryView({ isAdmin }: { isAdmin: boolean }) {
  const [songs, setSongs] = useState<Song[]>()
  const [filter, setFilter] = useState('')
  const [error, setError] = useState('')
  // A function, so that the message follows a language change.
  const [notice, setNotice] = useState<{ text: () => string }>()
  const [busy, setBusy] = useState(false)
  const [doomed, setDoomed] = useState<Song>()
  const [rescanning, setRescanning] = useState(false)
  const [charting, setCharting] = useState<Song>()
  const [writable, setWritable] = useState(false)

  const load = useCallback(async () => {
    try {
      setSongs((await api.manifest()).songs)
    } catch (e) {
      setError(errorText(e))
    }
  }, [])
  useEffect(() => void load(), [load])
  useEffect(() => {
    if (isAdmin) api.configStatus().then((s) => setWritable(!s.read_only), (e) => setError(errorText(e)))
  }, [isAdmin])
  const scan = useScanStatus(rescanning, load)

  async function run(action: () => Promise<() => string>) {
    setBusy(true)
    setError('')
    setNotice(undefined)
    try {
      setNotice({ text: await action() })
      await load()
    } catch (e) {
      setError(errorText(e))
    } finally {
      setBusy(false)
      setDoomed(undefined)
    }
  }

  async function rescan() {
    setRescanning(true)
    // Not through run: the library stays usable while the scan goes on.
    setError('')
    setNotice(undefined)
    try {
      const { synced } = await api.rescan()
      setNotice({ text: () => t('library.rescanDone', { count: synced }) })
      await load()
    } catch (e) {
      setError(errorText(e))
    } finally {
      setRescanning(false)
    }
  }

  const scanning = busy || rescanning || !!scan
  const needle = filter.trim().toLowerCase()
  const shown = songs?.filter((s) => [s.title, s.artist, s.charter].some((v) => v.toLowerCase().includes(needle)))

  return (
    <section className="flex flex-col gap-3">
      <ErrorBanner message={error} onDismiss={() => setError('')} onRetry={() => { setError(''); void load() }} />
      <div className="flex gap-2">
        <div className="relative min-w-0 flex-1">
          <Icon name="Search" className="pointer-events-none absolute top-3.5 left-3 size-5 text-muted" />
          <input className="input pl-10" type="search" data-focusable aria-label={t('library.filter')} placeholder={t('library.filterPlaceholder')} value={filter} onChange={(e) => setFilter(e.target.value)} />
        </div>
        {isAdmin && (
          // aria-disabled rather than disabled, which would drop the focus.
          <button className="btn-secondary shrink-0 px-3" data-focusable aria-label={t('library.rescan')} aria-disabled={scanning || undefined} onClick={() => !scanning && void rescan()}>
            <Icon name="refresh" />
            <span className="hidden sm:inline">{t('library.rescan')}</span>
          </button>
        )}
      </div>
      {scan && <ScanProgress indexing={scan} />}
      {/* Always there: a live region that appears with its text may go unread. */}
      <p role="status" className={notice ? 'text-success' : 'sr-only'}>{notice?.text()}</p>
      {!songs && !error && <p>{t('common.loading')}</p>}
      {songs && shown && (
        <p className="eyebrow">
          {t(shown.length === songs.length ? 'library.count' : 'library.filtered', { shown: shown.length, count: songs.length })}
        </p>
      )}
      <ul className="flex flex-col gap-2" aria-label={t('library.songs')}>
        {shown?.map((song) => (
          <li key={song.id} className="card grid grid-cols-[minmax(0,1fr)_auto] items-center gap-3 py-3 sm:flex" data-row tabIndex={-1}>
            <div className="min-w-0 sm:flex-1">
              <p className="truncate font-semibold" title={song.title}>{song.title}</p>
              <p className="truncate text-sm">{song.artist}</p>
              {song.charter && <p className="truncate text-xs text-muted">{t('song.chartedBy', { charter: song.charter })}</p>}
            </div>
            <span className="badge self-start sm:self-center">{song.file_type === 'folder' ? t('song.folder') : song.file_type}</span>
            {isAdmin && (
              <div className="col-span-2 flex shrink-0 gap-2">
                {writable && (
                  <button className="btn-secondary flex-1 px-3 text-sm whitespace-nowrap" data-focusable aria-label={t('library.generateFor', { title: song.title })} disabled={busy} onClick={() => setCharting(song)}>{t('library.generate')}</button>
                )}
                <button className="btn-secondary ml-auto px-3 text-sm text-danger" data-focusable data-quick-delete aria-label={t('action.deleteNamed', { name: song.title })} disabled={busy} onClick={() => setDoomed(song)}>{t('action.delete')}</button>
              </div>
            )}
          </li>
        ))}
      </ul>
      {charting && <DownchartDialog song={charting} onClose={() => setCharting(undefined)} onChanged={() => void load()} />}
      {doomed && (
        <ConfirmDialog
          title={t('song.deleteTitle')}
          message={t('song.deleteMessage', { title: doomed.title, artist: doomed.artist })}
          busy={busy}
          onCancel={() => setDoomed(undefined)}
          onConfirm={() => void run(async () => {
            await api.deleteSong(doomed.id)
            return () => t('library.deleted', { title: doomed.title })
          })}
        />
      )}
    </section>
  )
}
