import { useEffect, useState } from 'react'
import { api, errorText, type CustomFolder } from '../api'

/** Clone Hero's Custom folder on this node; only admins may ask. */
export function useCustomFolder() {
  const [data, setData] = useState<CustomFolder>()
  const [path, setPath] = useState('')
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)

  function show(next: CustomFolder) {
    setData(next)
    setPath(next.path)
  }

  useEffect(() => {
    api.customFolder().then(show, (e) => setError(errorText(e)))
  }, [])

  async function save(next: string) {
    setError('')
    setSaved(false)
    try {
      show(await api.setCustomFolder(next))
      setSaved(true)
    } catch (e) {
      setError(errorText(e))
    }
  }

  return { data, path, setPath, save, error, saved }
}
