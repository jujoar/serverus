import { useEffect, useState } from 'react'
import { api, errorText, type YargChannel, type YargSettings } from '../api'

/** Where this node keeps YARG's playlists; only admins may ask. */
export function useYarg() {
  const [data, setData] = useState<YargSettings>()
  const [path, setPath] = useState('')
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)

  function show(next: YargSettings) {
    setData(next)
    setPath(next.path)
  }

  useEffect(() => {
    api.yarg().then(show, (e) => setError(errorText(e)))
  }, [])

  async function save(patch: { path?: string; channel?: YargChannel }) {
    setError('')
    setSaved(false)
    try {
      show(await api.setYarg(patch))
      setSaved(true)
    } catch (e) {
      setError(errorText(e))
    }
  }

  return { data, path, setPath, save, error, saved }
}
