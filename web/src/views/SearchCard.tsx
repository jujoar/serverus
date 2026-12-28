import { useState } from 'react'
import { api, ApiError, errorText, type SearchResult } from '../api'

import DownchartPrompt from '../components/DownchartPrompt'
import ErrorBanner from '../components/ErrorBanner'
import { useDownchartChoice } from '../hooks/useDownchart'

type State = 'idle' | 'busy' | 'done'

export default function SearchCard({ song, isAdmin }: { song: SearchResult; isAdmin: boolean }) {
  const [state, setState] = useState<State>('idle')
  const [message, setMessage] = useState({ text: '', tone: '' })
  const [error, setError] = useState('')
  const downchart = useDownchartChoice()

  async function add() {
    setState('busy')
    setMessage({ text: '', tone: '' })
    setError('')
    const { provider_id, provider_song_id, title, artist, charter } = song
    const ref = { provider_id, provider_song_id, title, artist, charter }
    try {
      if (isAdmin) {
        const generate = await downchart.choose(song.missing_difficulties)
        if (generate === null) return setState('idle')
        await api.enqueueDownload(ref, generate)
      } else {
        await api.requestSong(ref)
      }
      setState('done')
      setMessage({ text: isAdmin ? 'Added to the download queue.' : 'Request sent to an admin.', tone: 'text-success' })
    } catch (e) {
      const duplicate = e instanceof ApiError && e.status === 409
      setState(duplicate ? 'done' : 'idle')
      if (duplicate) setMessage({ text: errorText(e), tone: 'text-warning' })
      else setError(errorText(e))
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
      <ErrorBanner message={error} onDismiss={() => setError('')} />
      <div className="mr-auto min-w-0 flex-1">
        <p className="truncate font-semibold">{song.title}</p>
        <p className="truncate text-muted">{song.artist}</p>
        {song.charter && <p className="truncate text-sm text-muted">Charted by {song.charter}</p>}
        <p className="truncate text-sm text-muted">{details}</p>
      </div>
      <button className="btn-primary" disabled={state !== 'idle'} onClick={() => void add()}>
        {isAdmin ? 'Download' : 'Request'}
      </button>
      {message.text && <p role="status" className={`w-full text-sm ${message.tone}`}>{message.text}</p>}
      {downchart.pending && <DownchartPrompt onAnswer={downchart.answer} />}
    </li>
  )
}
