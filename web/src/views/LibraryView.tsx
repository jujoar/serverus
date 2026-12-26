import { useCallback, useEffect, useState } from 'react'
import { api, errorText, type Song } from '../api'
import ConfirmDialog from './ConfirmDialog'

// shortcut: renders every match, virtualize the list if large libraries get slow.
export default function LibraryView({ isAdmin }: { isAdmin: boolean }) {
  const [songs, setSongs] = useState<Song[]>()
  const [filter, setFilter] = useState('')
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  const [doomed, setDoomed] = useState<Song>()

  const load = useCallback(async () => {
    try {
      setSongs((await api.manifest()).songs)
    } catch (e) {
      setError(errorText(e))
    }
  }, [])
  useEffect(() => void load(), [load])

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

  const needle = filter.trim().toLowerCase()
  const shown = songs?.filter((s) => [s.title, s.artist, s.charter].some((v) => v.toLowerCase().includes(needle)))

  return (
    <section className="flex flex-col gap-3">
      <div className="flex gap-2">
        <input className="input" type="search" aria-label="Filter library" placeholder="Filter by title, artist, charter" value={filter} onChange={(e) => setFilter(e.target.value)} />
        {isAdmin && (
          <button className="btn-secondary" disabled={busy} onClick={() => void run(async () => `Rescan complete: ${(await api.rescan()).synced} songs synced.`)}>
            Rescan
          </button>
        )}
      </div>
      {error && <p role="alert" className="text-red-400">{error}</p>}
      {notice && <p role="status" className="text-emerald-400">{notice}</p>}
      {!songs && !error && <p>Loading…</p>}
      {songs && shown && (
        <p className="text-sm text-zinc-400">
          {shown.length === songs.length ? `${songs.length} songs` : `${shown.length} of ${songs.length} songs`}
        </p>
      )}
      <ul className="flex flex-col gap-2">
        {shown?.map((song) => (
          <li key={song.id} className="card flex items-center gap-3">
            <div className="mr-auto min-w-0">
              <p className="truncate font-semibold">{song.title}</p>
              <p className="truncate text-zinc-400">{song.artist}</p>
              {song.charter && <p className="truncate text-sm text-zinc-500">Charted by {song.charter}</p>}
            </div>
            <span className="badge">{song.file_type}</span>
            {isAdmin && (
              <button className="btn-secondary text-red-400" disabled={busy} onClick={() => setDoomed(song)}>Delete</button>
            )}
          </li>
        ))}
      </ul>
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
