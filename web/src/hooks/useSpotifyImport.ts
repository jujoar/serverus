import { useEffect, useRef, useState } from 'react'
import { api, ApiError, errorText, type SearchResult, type SpotifyTrack } from '../api'
import { batchMissing, chartKey, queueSongs, type Outcome } from './useBatch'
import { useDownchartChoice } from './useDownchart'

export type TrackStatus = 'waiting' | 'searching' | 'library' | 'done' | 'failed' | 'queued'

/** One song of the playlist, and the charts found of it. */
export interface Row {
  track: SpotifyTrack
  status: TrackStatus
  candidates: SearchResult[]
  pick: string // the chartKey of the version chosen; '' if none can be downloaded
  checked: boolean
}

export const downloadable = (row: Row) => row.candidates.filter((c) => c.direct_download)
export const picked = (row: Row) => downloadable(row).find((c) => chartKey(c) === row.pick)

const BUSY_RETRIES = 3
const GIVE_UP_AFTER = 3 // failures in a row
const sleep = (ms: number) => new Promise((done) => setTimeout(done, ms))

/**
 * Reads a public playlist, then looks its songs up one by one. The server spaces
 * the searches; a busy provider is waited for. Unmounting abandons the rest.
 */
export function useSpotifyImport(refresh: () => void) {
  const [title, setTitle] = useState<string>()
  const [rows, setRows] = useState<Row[]>([])
  const [loading, setLoading] = useState(false)
  const [matching, setMatching] = useState(false)
  const [queueing, setQueueing] = useState(false)
  const [error, setError] = useState('')
  const [warnings, setWarnings] = useState<string[]>([])
  const [outcome, setOutcome] = useState<Outcome>()
  const downchart = useDownchartChoice()
  const run = useRef(0) // a new playlist, or closing, ends the searches of the last

  useEffect(() => () => void run.current++, [])

  const update = (index: number, change: Partial<Row>) =>
    setRows((all) => all.map((row, i) => (i === index ? { ...row, ...change } : row)))

  async function match(index: number, track: SpotifyTrack, id: number) {
    // A track with no artist cannot be told from another song of the same name.
    if (!track.artists?.length) {
      update(index, { status: 'done' })
      return true
    }
    update(index, { status: 'searching' })
    for (let attempt = 1; ; attempt++) {
      try {
        const found = await api.spotifyMatch(track.title, track.artists)
        if (id !== run.current) return false
        const direct = found.candidates.filter((c) => c.direct_download)
        const best = direct.find((c) => c.owned !== 'exact') ?? direct[0]
        update(index, { status: 'done', candidates: found.candidates, pick: best ? chartKey(best) : '', checked: !!best && best.owned !== 'exact' })
        setWarnings((known) => [...new Set([...known, ...found.warnings.map((w) => w.code)])])
        return true
      } catch (e) {
        if (id !== run.current) return false
        if (e instanceof ApiError && e.status === 429 && attempt <= BUSY_RETRIES) {
          await sleep(5000 * attempt)
          if (id !== run.current) return false
          continue
        }
        update(index, { status: 'failed' })
        setError(errorText(e))
        return false
      }
    }
  }

  async function matchAll(list: Row[], id: number) {
    setMatching(true)
    setError('')
    let failures = 0
    for (const [index, row] of list.entries()) {
      if (row.status !== 'waiting' && row.status !== 'failed') continue
      failures = (await match(index, row.track, id)) ? 0 : failures + 1
      if (id !== run.current) return
      if (failures === GIVE_UP_AFTER) break // rather than go on hammering
    }
    setMatching(false)
  }

  async function load(url: string) {
    const id = ++run.current
    setLoading(true)
    setMatching(false)
    setError('')
    setTitle(undefined)
    setRows([])
    setWarnings([])
    setOutcome(undefined)
    try {
      const playlist = await api.spotifyPlaylist(url.trim())
      if (id !== run.current) return
      const next: Row[] = playlist.tracks.map((track) => ({ track, status: track.in_library ? 'library' : 'waiting', candidates: [], pick: '', checked: false }))
      setTitle(playlist.title)
      setRows(next)
      void matchAll(next, id)
    } catch (e) {
      if (id === run.current) setError(errorText(e))
    } finally {
      if (id === run.current) setLoading(false)
    }
  }

  async function queue() {
    const chosen = rows.flatMap((row) => (row.checked && picked(row) ? [picked(row)!] : []))
    // Two tracks may have led to one chart.
    const songs = [...new Map(chosen.map((song) => [chartKey(song), song])).values()]
    if (queueing || !songs.length) return
    setQueueing(true)
    setError('')
    try {
      const generate = await downchart.choose(batchMissing(songs))
      if (generate === null) return
      const sent = await queueSongs(songs, generate)
      setOutcome(sent.outcome)
      setRows((all) => all.map((row) => (row.checked && !sent.refused.has(row.pick) ? { ...row, status: 'queued', checked: false } : row)))
    } catch (e) {
      setError(errorText(e))
    } finally {
      setQueueing(false)
      refresh()
    }
  }

  return {
    title, rows, loading, matching, queueing, error, warnings, outcome, downchart, load, queue,
    dismiss: () => setError(''),
    resume: () => !matching && void matchAll(rows, run.current),
    find: (index: number) => void match(index, rows[index].track, run.current),
    check: (index: number) => update(index, { checked: !rows[index].checked }),
    choose: (index: number, key: string) => update(index, { pick: key }),
  }
}
