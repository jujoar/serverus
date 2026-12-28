import { useCallback, useEffect, useState } from 'react'
import { api, errorText, type Song } from '../api'
import ErrorBanner from '../components/ErrorBanner'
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
        <input className="input" type="search" aria-label="Filter library" placeholder="Filter by title, artist, charter" value={filter} onChange={(e) => setFilter(e.target.value)} />
        {isAdmin && (
          <button className="btn-secondary" disabled={busy || rescanning || !!scan} onClick={() => void rescan()}>
            Rescan
          </button>
        )}
      </div>
      {scan && <ScanProgress indexing={scan} />}
      {notice && <p role="status" className="text-success">{notice}</p>}
      {!songs && !error && <p>Loading…</p>}
      {songs && shown && (
        <p className="text-sm text-muted">
          {shown.length === songs.length ? `${songs.length} songs` : `${shown.length} of ${songs.length} songs`}
        </p>
      )}
      <ul className="flex flex-col gap-2">
        {shown?.map((song) => (
          <li key={song.id} className="card flex flex-wrap items-center gap-3">
            <div className="mr-auto min-w-0">
              <p className="truncate font-semibold">{song.title}</p>
              <p className="truncate text-muted">{song.artist}</p>
              {song.charter && <p className="truncate text-sm text-muted">Charted by {song.charter}</p>}
            </div>
            <span className="badge">{song.file_type}</span>
            {isAdmin && writable && (
              <button className="btn-secondary text-sm" data-focusable disabled={busy} onClick={() => setCharting(song)}>Generate Difficulties</button>
            )}
            {isAdmin && (
              <button className="btn-secondary text-danger" data-quick-delete disabled={busy} onClick={() => setDoomed(song)}>Delete</button>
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
