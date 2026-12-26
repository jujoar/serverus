import { useState } from 'react'
import { api, ApiError, errorText, type SearchResult } from '../api'

type State = 'idle' | 'busy' | 'done'

export default function SearchCard({ song, isAdmin }: { song: SearchResult; isAdmin: boolean }) {
  const [state, setState] = useState<State>('idle')
  const [message, setMessage] = useState({ text: '', tone: '' })

  async function add() {
    setState('busy')
    setMessage({ text: '', tone: '' })
    const { provider_id, provider_song_id, title, artist, charter } = song
    const ref = { provider_id, provider_song_id, title, artist, charter }
    try {
      await (isAdmin ? api.enqueueDownload(ref) : api.requestSong(ref))
      setState('done')
      setMessage({ text: isAdmin ? 'Added to the download queue.' : 'Request sent to an admin.', tone: 'text-emerald-400' })
    } catch (e) {
      const duplicate = e instanceof ApiError && e.status === 409
      setState(duplicate ? 'done' : 'idle')
      setMessage({ text: errorText(e), tone: duplicate ? 'text-amber-300' : 'text-red-400' })
    }
  }

  const seconds = Math.round(song.duration_ms / 1000)
  const details = [
    song.album,
    song.year,
    seconds > 0 && `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`,
    song.has_video && 'video',
  ].filter(Boolean).join(' · ')

  return (
    <li className="card flex flex-wrap items-center gap-3">
      <div className="mr-auto min-w-0 flex-1">
        <p className="truncate font-semibold">{song.title}</p>
        <p className="truncate text-zinc-400">{song.artist}</p>
        {song.charter && <p className="truncate text-sm text-zinc-500">Charted by {song.charter}</p>}
        <p className="truncate text-sm text-zinc-500">{details}</p>
      </div>
      <button className="btn-primary" disabled={state !== 'idle'} onClick={() => void add()}>
        {isAdmin ? 'Download' : 'Request'}
      </button>
      {message.text && <p role="status" className={`w-full text-sm ${message.tone}`}>{message.text}</p>}
    </li>
  )
}
