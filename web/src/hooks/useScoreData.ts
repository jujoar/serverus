import { useEffect, useState } from 'react'
import { api, errorText, type Game, type ScoreData } from '../api'

const SOURCES = {
  clone_hero: { load: api.scoreData, store: api.setScoreData },
  yarg: { load: api.yargScores, store: api.setYargScores },
}

/** Where this node reads a game's scores; only admins may ask. */
export function useScoreData(game: Game) {
  const [data, setData] = useState<ScoreData>()
  const [path, setPath] = useState('')
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)

  function show(next: ScoreData) {
    setData(next)
    setPath(next.path)
  }

  useEffect(() => {
    SOURCES[game].load().then(show, (e) => setError(errorText(e)))
  }, [game])

  async function save(next: string) {
    setError('')
    setSaved(false)
    try {
      show(await SOURCES[game].store(next))
      setSaved(true)
    } catch (e) {
      setError(errorText(e))
    }
  }

  return { data, path, setPath, save, error, saved }
}
