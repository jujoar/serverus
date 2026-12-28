import { useCallback, useEffect, useState } from 'react'
import { errorText } from '../api'

/**
 * Loads data again delay(data) ms after each answer, and at once on refresh.
 * load and delay must be referentially stable.
 */
export function usePolled<T>(load: () => Promise<T>, delay: (data?: T) => number, enabled = true) {
  const [data, setData] = useState<T>()
  const [error, setError] = useState('')
  const [tick, setTick] = useState(0)

  useEffect(() => {
    if (!enabled) return
    let stopped = false
    let timer: number | undefined
    let last: T | undefined
    async function poll() {
      try {
        last = await load()
        if (stopped) return
        setData(() => last)
        setError('')
      } catch (e) {
        if (stopped) return
        setError(errorText(e))
      }
      timer = window.setTimeout(poll, delay(last))
    }
    void poll()
    return () => {
      stopped = true
      window.clearTimeout(timer)
    }
  }, [load, delay, enabled, tick])

  const refresh = useCallback(() => setTick((t) => t + 1), [])
  return { data, error, refresh }
}

/** Runs one action at a time, keeping its error, and calls after when it ends. */
export function useAction(after?: () => void) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function run(action: () => Promise<unknown>) {
    setBusy(true)
    setError('')
    try {
      await action()
      return true
    } catch (e) {
      setError(errorText(e))
      return false
    } finally {
      after?.()
      setBusy(false)
    }
  }

  return { busy, error, run, dismiss: () => setError('') }
}
