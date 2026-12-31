import { useEffect, useState } from 'react'
import { api, errorText, type DeleteMode } from '../api'

/** What deleting a song does on this node; only admins may ask. */
export function useDeleteMode() {
  const [mode, setMode] = useState<DeleteMode>()
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    api.deleteMode().then((d) => setMode(d.mode), (e) => setError(errorText(e)))
  }, [])

  async function choose(next: DeleteMode) {
    setError('')
    setSaved(false)
    try {
      setMode((await api.setDeleteMode(next)).mode)
      setSaved(true)
    } catch (e) {
      setError(errorText(e))
    }
  }

  return { mode, choose, error, saved }
}
