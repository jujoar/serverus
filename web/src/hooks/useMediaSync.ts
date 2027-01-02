import { useEffect, useState } from 'react'
import { api, errorText, type MediaSync } from '../api'

/** What this node copies from its peers beyond charts; only admins may ask. */
export function useMediaSync() {
  const [settings, setSettings] = useState<MediaSync>()
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    api.mediaSync().then(setSettings, (e) => setError(errorText(e)))
  }, [])

  async function choose(change: Partial<MediaSync>) {
    setError('')
    setSaved(false)
    try {
      setSettings(await api.setMediaSync(change))
      setSaved(true)
    } catch (e) {
      setError(errorText(e))
    }
  }

  return { settings, choose, error, saved }
}
