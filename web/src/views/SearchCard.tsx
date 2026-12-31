import { useState } from 'react'
import { api, ApiError, errorText, type SearchResult } from '../api'

import DownchartPrompt from '../components/DownchartPrompt'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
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
  const badges = [
    seconds > 0 && `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`,
    song.year,
    song.genre,
    song.has_video && 'video',
  ].filter(Boolean) as string[]

  return (
    <li className="card flex flex-col gap-3 py-3 sm:flex-row sm:flex-wrap sm:items-center">
      <ErrorBanner message={error} onDismiss={() => setError('')} />
      <div className="min-w-0 sm:flex-1">
        <p className="truncate font-semibold" title={song.title}>{song.title}</p>
        <p className="truncate text-sm">{song.artist}{song.album && <span className="text-muted"> · {song.album}</span>}</p>
        {song.charter && <p className="truncate text-xs text-muted">Charted by {song.charter}</p>}
        <p className="mt-1.5 flex flex-wrap gap-1">
          {badges.map((b, i) => <span key={i} className="badge max-w-full truncate">{b}</span>)}
          {song.missing_difficulties && <span className="badge border-warning/50 text-warning">Missing difficulties</span>}
        </p>
      </div>
      <button className="btn-primary shrink-0 sm:w-32" data-focusable aria-label={`${isAdmin ? 'Download' : 'Request'} ${song.title}`} disabled={state !== 'idle'} onClick={() => void add()}>
        <Icon name={state === 'done' ? 'check' : isAdmin ? 'Downloads' : 'Library'} />
        {isAdmin ? 'Download' : 'Request'}
      </button>
      {message.text && <p role="status" className={`w-full text-sm ${message.tone}`}>{message.text}</p>}
      {downchart.pending && <DownchartPrompt onAnswer={downchart.answer} />}
    </li>
  )
}
