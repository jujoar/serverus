import { useEffect, useState } from 'react'
import { api, errorText, type SetlistsFolder } from '../api'

/** Where this node keeps Clone Hero's setlists; only admins may ask. */
export function useSetlistsFolder() {
  const [data, setData] = useState<SetlistsFolder>()
  const [path, setPath] = useState('')
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)

  function show(next: SetlistsFolder) {
    setData(next)
    setPath(next.path)
  }

  useEffect(() => {
    api.setlistsFolder().then(show, (e) => setError(errorText(e)))
  }, [])

  async function save(next: string) {
    setError('')
    setSaved(false)
    try {
      show(await api.setSetlistsFolder(next))
      setSaved(true)
    } catch (e) {
      setError(errorText(e))
    }
  }

  return { data, path, setPath, save, error, saved }
}
