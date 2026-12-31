import { useEffect, useState } from 'react'
import { api, errorText, type Source } from '../api'

export const SOURCE_NAMES: Record<string, string> = { enchor: 'enchor.us', rhythmverse: 'RhythmVerse' }
const KEY = 'serverus.source'

function stored(): Source {
  const value = localStorage.getItem(KEY)
  return value === 'enchor' || value === 'rhythmverse' ? value : 'all'
}

/**
 * Which sources the search can use, and the one picked in this browser. It asks
 * again each time the view shows, as an admin may have changed it in Settings.
 */
export function useSources(visible: boolean) {
  const [optional, setOptional] = useState(false)
  const [picked, setPicked] = useState(stored)

  useEffect(() => {
    // Failing that, the search stays on enchor.us, which is always there.
    if (visible) api.sources().then((s) => setOptional(s.rhythmverse), () => {})
  }, [visible])

  function pick(next: Source) {
    localStorage.setItem(KEY, next)
    setPicked(next)
  }

  return { optional, source: optional ? picked : ('enchor' as Source), pick }
}

/** The admin's setting for this node. */
export function useSourceSetting() {
  const [enabled, setEnabled] = useState<boolean>()
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    api.sources().then((s) => setEnabled(s.rhythmverse), (e) => setError(errorText(e)))
  }, [])

  async function choose(rhythmverse: boolean) {
    setError('')
    setSaved(false)
    try {
      setEnabled((await api.setSources({ rhythmverse })).rhythmverse)
      setSaved(true)
    } catch (e) {
      setError(errorText(e))
    }
  }

  return { enabled, choose, error, saved }
}
