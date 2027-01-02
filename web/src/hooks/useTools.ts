// The tools that download YouTube videos: what there is, and installing them.
import { useCallback, useEffect, useState } from 'react'
import { api, errorText, type ToolsStatus } from '../api'

export function useTools() {
  const [status, setStatus] = useState<ToolsStatus>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [tick, setTick] = useState(0)

  const load = useCallback(
    () => api.toolsStatus().then(setStatus, (e) => setError(errorText(e))).finally(() => setTick((n) => n + 1)),
    [],
  )
  useEffect(() => void load(), [load])

  // Followed closely while an install runs, also past a failed request.
  const running = status?.job.state === 'running'
  useEffect(() => {
    if (!running) return
    const timer = window.setTimeout(load, 700)
    return () => window.clearTimeout(timer)
  }, [running, tick, load])

  async function change(action: () => Promise<ToolsStatus>) {
    if (busy) return false
    setBusy(true)
    setError('')
    try {
      setStatus(await action())
      return true
    } catch (e) {
      setError(errorText(e))
      return false
    } finally {
      setBusy(false)
    }
  }

  return {
    status, error, busy, running, reload: load,
    install: () => change(api.installTools),
    update: () => change(api.updateTools),
    remove: () => change(api.removeTools),
    dismiss: () => setError(''),
  }
}
