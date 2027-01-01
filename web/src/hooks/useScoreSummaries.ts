import { useEffect, useState } from 'react'
import { api, type ScoreSummaries, type Song } from '../api'

/** Which of the listed songs have recorded scores. A badge is not worth an error. */
export function useScoreSummaries(songs?: Song[]) {
  const ids = songs?.map((s) => s.id).join(',') ?? ''
  const [found, setFound] = useState<ScoreSummaries['songs']>({})

  useEffect(() => {
    if (!ids) return
    let gone = false
    api.scoreSummaries(ids).then(
      (r) => !gone && setFound(r.songs),
      () => !gone && setFound({}),
    )
    return () => {
      gone = true
    }
  }, [ids])

  return found
}
