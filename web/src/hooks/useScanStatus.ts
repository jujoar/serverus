import { useEffect, useRef, useState } from 'react'
import { api, type ScanStatus } from '../api'

/**
 * Checks the library scan on mount and whenever `rescanning` changes, then polls
 * every second while one runs. `onFinished` fires when a running scan stops.
 */
export function useScanStatus(rescanning: boolean, onFinished: () => void) {
  const [status, setStatus] = useState<ScanStatus>()
  const wasRunning = useRef(false)

  useEffect(() => {
    let stopped = false
    let timer: number | undefined
    async function poll() {
      try {
        const next = await api.getScanStatus('clone-hero')
        if (stopped) return
        setStatus(next)
        if (wasRunning.current && !next.running) onFinished()
        wasRunning.current = next.running
      } catch {
        // Progress is optional; the library reports its own errors.
        if (stopped) return
      }
      if (rescanning || wasRunning.current) timer = window.setTimeout(poll, 1000)
    }
    void poll()
    return () => {
      stopped = true
      window.clearTimeout(timer)
    }
  }, [rescanning, onFinished])

  return status?.running ? status : undefined
}
