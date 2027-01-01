import { useCallback, useEffect, useRef, useState } from 'react'
import { api, errorText, type Setlist } from '../api'
import { usePolled } from './usePolled'

// Often enough to notice the game starting or changing a file.
const every = () => 5000

/** The synced setlists, kept current while shown. */
export const useSetlists = () => usePolled(api.setlists, every)

/** One setlist with its songs, and the changes made to it. */
export function useSetlist(id: string) {
  const [data, setData] = useState<Setlist>()
  const [loadError, setLoadError] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const latest = useRef(0) // drops responses that arrive out of order

  const load = useCallback(async () => {
    const seq = ++latest.current
    try {
      const next = await api.setlist(id)
      if (seq !== latest.current) return
      setData(next)
      setLoadError('')
    } catch (e) {
      if (seq === latest.current) setLoadError(errorText(e))
    }
  }, [id])

  // Soon again while songs are being matched with the library.
  const matching = !!data && (data.pending > 0 || data.charts_pending > 0)
  useEffect(() => {
    void load()
    const timer = window.setInterval(load, matching ? 1000 : 5000)
    return () => window.clearInterval(timer)
  }, [load, matching])

  /** Runs a change that answers with the setlist; false if it failed. */
  async function change(action: () => Promise<Setlist>) {
    setBusy(true)
    setError('')
    latest.current++ // a poll on the way would show the state before
    try {
      const next = await action()
      latest.current++
      setData(next)
      return true
    } catch (e) {
      setError(errorText(e))
      await load()
      return false
    } finally {
      setBusy(false)
    }
  }

  return { data, error: error || loadError, busy, change, dismiss: () => { setError(''); setLoadError('') } }
}
