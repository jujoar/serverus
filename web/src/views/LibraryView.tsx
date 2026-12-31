import { useCallback, useEffect, useState } from 'react'
import { api, errorText, type Song } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
import ScanProgress from '../components/ScanProgress'
import { useScanStatus } from '../hooks/useScanStatus'
import ConfirmDialog from './ConfirmDialog'
import DownchartDialog from './DownchartDialog'

// shortcut: renders every match, virtualize the list if large libraries get slow.
export default function LibraryView({ isAdmin }: { isAdmin: boolean }) {
  const [songs, setSongs] = useState<Song[]>()
  const [filter, setFilter] = useState('')
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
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

  async function run(action: () => Promise<string>) {
    setBusy(true)
    setError('')
    setNotice('')
    try {
      setNotice(await action())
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
    setNotice('')
    try {
      setNotice(`Rescan complete: ${(await api.rescan()).synced} songs synced.`)
      await load()
    } catch (e) {
      setError(errorText(e))
    } finally {
      setRescanning(false)
    }
  }

  const needle = filter.trim().toLowerCase()
  const shown = songs?.filter((s) => [s.title, s.artist, s.charter].some((v) => v.toLowerCase().includes(needle)))

  return (
    <section className="flex flex-col gap-3">
      <ErrorBanner message={error} onDismiss={() => setError('')} onRetry={() => { setError(''); void load() }} />
      <div className="flex gap-2">
        <div className="relative min-w-0 flex-1">
          <Icon name="Search" className="pointer-events-none absolute top-3.5 left-3 size-5 text-muted" />
          <input className="input pl-10" type="search" data-focusable aria-label="Filter library" placeholder="Title, artist, charter" value={filter} onChange={(e) => setFilter(e.target.value)} />
        </div>
        {isAdmin && (
          <button className="btn-secondary shrink-0 px-3" data-focusable aria-label="Rescan" disabled={busy || rescanning || !!scan} onClick={() => void rescan()}>
            <Icon name="refresh" />
            <span className="hidden sm:inline">Rescan</span>
          </button>
        )}
      </div>
      {scan && <ScanProgress indexing={scan} />}
      {notice && <p role="status" className="text-success">{notice}</p>}
      {!songs && !error && <p>Loading…</p>}
      {songs && shown && (
        <p className="eyebrow">
          {shown.length === songs.length ? '' : `${shown.length} of `}{songs.length} {songs.length === 1 ? 'song' : 'songs'}
        </p>
      )}
      <ul className="flex flex-col gap-2" aria-label="Songs">
        {shown?.map((song) => (
          <li key={song.id} className="card grid grid-cols-[minmax(0,1fr)_auto] items-center gap-3 py-3 sm:flex">
            <div className="min-w-0 sm:flex-1">
              <p className="truncate font-semibold" title={song.title}>{song.title}</p>
              <p className="truncate text-sm">{song.artist}</p>
              {song.charter && <p className="truncate text-xs text-muted">Charted by {song.charter}</p>}
            </div>
            <span className="badge self-start sm:self-center">{song.file_type}</span>
            {isAdmin && (
              <div className="col-span-2 flex shrink-0 gap-2">
                {writable && (
                  <button className="btn-secondary flex-1 px-3 text-sm whitespace-nowrap" data-focusable aria-label={`Generate Difficulties for ${song.title}`} disabled={busy} onClick={() => setCharting(song)}>Generate Difficulties</button>
                )}
                <button className="btn-secondary ml-auto px-3 text-sm text-danger" data-focusable data-quick-delete aria-label={`Delete ${song.title}`} disabled={busy} onClick={() => setDoomed(song)}>Delete</button>
              </div>
            )}
          </li>
        ))}
      </ul>
      {charting && <DownchartDialog song={charting} onClose={() => setCharting(undefined)} onChanged={() => void load()} />}
      {doomed && (
        <ConfirmDialog
          title="Delete song?"
          message={`"${doomed.title}" by ${doomed.artist} will be permanently deleted from disk.`}
          busy={busy}
          onCancel={() => setDoomed(undefined)}
          onConfirm={() => void run(async () => {
            await api.deleteSong(doomed.id)
            return `Deleted "${doomed.title}".`
          })}
        />
      )}
    </section>
  )
}
