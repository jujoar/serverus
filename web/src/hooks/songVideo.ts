// The background video of a song: who may change it, and telling the lists.
import { createContext, useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { api, errorText, type Song, type SongVideo, type SongVideoReply } from '../api'
import { t, type Key } from '../i18n'

/** Opens the video dialog of a song; null where videos cannot be changed. */
export const EditVideo = createContext<((song: Song) => void) | null>(null)

const MAX_START = 24 * 60 * 60 * 1000

let revision = 0
const listeners = new Set<() => void>()
const subscribe = (notify: () => void) => {
  listeners.add(notify)
  return () => void listeners.delete(notify)
}

/** Calls reload once a song's video has changed. */
export function useVideoChanges(reload: () => unknown) {
  const now = useSyncExternalStore(subscribe, () => revision)
  const seen = useRef(now)
  useEffect(() => {
    if (seen.current === now) return
    seen.current = now
    void reload()
  }, [now, reload])
}

/** The milliseconds text stands for; undefined if it is not a usable number. */
function parseStart(text: string) {
  const clean = text.trim()
  if (!clean) return 0
  const ms = Number(clean)
  return /^[+-]?\d+$/.test(clean) && Math.abs(ms) <= MAX_START ? ms : undefined
}

/** The video of one song and the changes made to it. */
export function useSongVideo(song: Song) {
  const [video, setVideo] = useState<SongVideo | null>(song.video ?? null)
  const [start, setStart] = useState(String(song.video?.start_ms ?? 0))
  const [invalid, setInvalid] = useState(false)
  const [percent, setPercent] = useState<number>() // of an upload
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState<Key>()
  const abort = useRef(new AbortController())
  useEffect(() => {
    const controller = (abort.current = new AbortController())
    return () => controller.abort() // closing the dialog cancels an upload
  }, [])

  async function run(action: (ms: number) => Promise<SongVideoReply>, done: Key, needsStart = true) {
    if (busy) return
    const ms = parseStart(start)
    setInvalid(needsStart && ms === undefined)
    if (needsStart && ms === undefined) return
    setBusy(true)
    setError('')
    setNotice(undefined)
    try {
      const reply = await action(ms ?? 0)
      setVideo(reply.video)
      setStart(String(reply.video?.start_ms ?? 0))
      setNotice(done)
      revision++
      listeners.forEach((notify) => notify())
    } catch (e) {
      setError(errorText(e))
    } finally {
      setBusy(false)
      setPercent(undefined)
    }
  }

  return {
    video, start, setStart, invalid, percent, busy, error,
    notice: notice && t(notice),
    dismiss: () => setError(''),
    add: (file: File) =>
      void run((ms) => {
        setPercent(0)
        return api.addSongVideo(song.id, file, ms, (share) => setPercent(Math.floor(share * 100)), abort.current.signal)
      }, 'video.added'),
    saveStart: () => void run((ms) => api.setVideoStart(song.id, ms), 'video.startSaved'),
    remove: () => void run(() => api.removeSongVideo(song.id), 'video.removed', false),
  }
}
