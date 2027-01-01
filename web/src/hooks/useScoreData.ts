import { useEffect, useState } from 'react'
import { api, errorText, type ScoreData } from '../api'

/** Where this node reads Clone Hero's scores; only admins may ask. */
export function useScoreData() {
  const [data, setData] = useState<ScoreData>()
  const [path, setPath] = useState('')
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)

  function show(next: ScoreData) {
    setData(next)
    setPath(next.path)
  }

  useEffect(() => {
    api.scoreData().then(show, (e) => setError(errorText(e)))
  }, [])

  async function save(next: string) {
    setError('')
    setSaved(false)
    try {
      show(await api.setScoreData(next))
      setSaved(true)
    } catch (e) {
      setError(errorText(e))
    }
  }

  return { data, path, setPath, save, error, saved }
}
