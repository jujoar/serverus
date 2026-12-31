import { useState } from 'react'
import { api, ApiError, errorText, type SearchResult } from '../api'
import { t } from '../i18n'
import { useDownchartChoice } from './useDownchart'

type State = 'idle' | 'busy' | 'done'

/** Downloading (admin) or requesting (user) one search result. */
export function useSongAction(song: SearchResult, isAdmin: boolean) {
  const [state, setState] = useState<State>('idle')
  // A function, so that the message follows a language change.
  const [message, setMessage] = useState<{ text: () => string; tone: string }>()
  const [error, setError] = useState('')
  const downchart = useDownchartChoice()

  async function start() {
    setState('busy')
    setMessage(undefined)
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
      setMessage({ text: () => t(isAdmin ? 'search.queued' : 'search.requested'), tone: 'text-success' })
    } catch (e) {
      const duplicate = e instanceof ApiError && e.status === 409
      setState(duplicate ? 'done' : 'idle')
      if (duplicate) setMessage({ text: () => errorText(e), tone: 'text-warning' })
      else setError(errorText(e))
    }
  }

  return { state, message, error, clearError: () => setError(''), downchart, start }
}
