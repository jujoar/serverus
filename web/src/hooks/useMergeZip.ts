import { useEffect, useRef, useState } from 'react'
import { api, errorText, type MergeJob, type MergePreview } from '../api'

const POLL = 1000

/**
 * The two steps of merging a video pack: preview it, then apply. The merge goes
 * on in the server, so that a dialog opened again shows it.
 */
export function useMergeZip() {
  const [preview, setPreview] = useState<MergePreview>()
  const [job, setJob] = useState<MergeJob>()
  const [percent, setPercent] = useState<number>() // of an upload
  const [reading, setReading] = useState(false)
  const [error, setError] = useState('')
  const [overwrite, setOverwrite] = useState(false)
  const abort = useRef<AbortController>(undefined)
  const held = useRef(false) // a preview waits in the server

  const running = job?.state === 'running'

  useEffect(() => {
    // Only a merge still under way is picked up; an old result is old news.
    api.mergeStatus().then((next) => next.state === 'running' && setJob(next), () => {})
    return () => {
      abort.current?.abort()
      // The server keeps an uploaded archive until told otherwise.
      if (held.current) api.discardMerge().catch(() => {})
    }
  }, [])

  useEffect(() => {
    if (!running) return
    const timer = window.setTimeout(() => {
      api.mergeStatus().then(setJob, (e) => {
        setError(errorText(e))
        setJob((last) => last && { ...last }) // asks again
      })
    }, POLL)
    return () => window.clearTimeout(timer)
  }, [job, running])

  async function look(read: (signal: AbortSignal) => Promise<MergePreview>) {
    if (reading || running) return
    const mine = (abort.current = new AbortController())
    setError('')
    setJob(undefined)
    setPreview(undefined)
    setReading(true)
    try {
      const next = await read(mine.signal)
      held.current = true
      setPreview(next)
    } catch (e) {
      if (!mine.signal.aborted) setError(errorText(e))
    } finally {
      setReading(false)
      setPercent(undefined)
    }
  }

  const fromPath = (path: string) => look(() => api.previewMerge(path))
  const fromFile = (file: File) =>
    look((signal) => api.uploadMerge(file, (share) => setPercent(share < 1 ? Math.floor(share * 100) : undefined), signal))

  async function apply() {
    if (!preview || reading || running) return
    setError('')
    try {
      const next = await api.applyMerge(preview.token, overwrite)
      held.current = false // the merge owns it now
      setPreview(undefined)
      setJob(next)
    } catch (e) {
      setError(errorText(e))
    }
  }

  return { preview, job, percent, reading, running, error, overwrite, setOverwrite, fromPath, fromFile, apply }
}
