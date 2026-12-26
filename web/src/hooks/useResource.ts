import { useCallback, useEffect, useRef, useState } from 'react'
import { errorText } from '../api'

/** Loads data and runs actions that reload it. load must be referentially stable. */
export function useResource<T>(load: () => Promise<T>) {
  const [data, setData] = useState<T>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const latest = useRef(0) // drops responses that arrive out of order

  const reload = useCallback(async () => {
    const seq = ++latest.current
    try {
      const next = await load()
      if (seq === latest.current) setData(next)
    } catch (e) {
      if (seq === latest.current) setError(errorText(e))
    }
  }, [load])

  useEffect(() => {
    setData(undefined)
    setError('')
    void reload()
  }, [reload])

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
      await reload()
      setBusy(false)
    }
  }

  const retry = () => {
    setError('')
    void reload()
  }

  return { data, error, busy, run, retry, dismiss: () => setError('') }
}
