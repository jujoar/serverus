import { useEffect, useRef, useState } from 'react'
import { api } from '../api'
import type { Indexing } from '../types'

/**
 * Checks the library scan on mount and whenever `rescanning` changes, then polls
 * every second while one runs. `onProgress` fires when the library may list
 * something new: while metadata is read, between phases and when the scan ends.
 */
export function useScanStatus(rescanning: boolean, onProgress: () => void) {
  const [status, setStatus] = useState<Indexing>()
  const phase = useRef('') // '' while no scan runs

  useEffect(() => {
    let stopped = false
    let timer: number | undefined
    async function poll() {
      try {
        const next = (await api.getScanStatus('clone-hero')).indexing
        if (stopped) return
        setStatus(next)
        if (next.phase !== phase.current || next.phase === 'metadata') onProgress()
        phase.current = next.phase
      } catch {
        // Progress is optional; the library reports its own errors.
        if (stopped) return
      }
      if (rescanning || phase.current) timer = window.setTimeout(poll, 1000)
    }
    void poll()
    return () => {
      stopped = true
      window.clearTimeout(timer)
    }
  }, [rescanning, onProgress])

  return status?.active ? status : undefined
}
