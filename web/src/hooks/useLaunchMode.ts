import { useEffect, useRef, useState } from 'react'
import { api, errorText, type LaunchMode, type LaunchSetting } from '../api'

// How often, and for how long, a restart is waited for.
const EVERY = 1000
const LIMIT = 60_000

export type Restart = 'idle' | 'restarting' | 'restarted' | 'lost'

/** The launch mode of the Serverus PC, and applying another one, which restarts it. */
export function useLaunchMode() {
  const [setting, setSetting] = useState<LaunchSetting>()
  const [draft, setDraft] = useState<LaunchMode>() // picked, not applied
  const [restart, setRestart] = useState<Restart>('idle')
  const [error, setError] = useState('')
  const timer = useRef<number>(undefined)
  const waiting = useRef(false) // set while this component is up

  useEffect(() => {
    waiting.current = true
    api.launchMode().then(setSetting, (e) => setError(errorText(e)))
    return () => {
      waiting.current = false
      window.clearTimeout(timer.current)
    }
  }, [])

  // Serverus is back once it answers as another instance. The page stays as it
  // is: the login survives, and the version has not changed.
  function awaitRestart(before: string, deadline: number) {
    timer.current = window.setTimeout(async () => {
      const now = await api.launchMode().catch(() => undefined)
      if (!waiting.current) return
      if (now && now.instance !== before) {
        setSetting(now)
        setDraft(undefined)
        setRestart('restarted')
      } else if (Date.now() > deadline) setRestart('lost')
      else awaitRestart(before, deadline)
    }, EVERY)
  }

  const selected = draft ?? setting?.mode
  const changed = !!draft && draft !== setting?.mode
  const restarting = restart === 'restarting'

  async function apply() {
    if (!changed || restarting) return
    setError('')
    setRestart('restarting')
    try {
      const { instance } = await api.applyLaunchMode(draft)
      if (waiting.current) awaitRestart(instance, Date.now() + LIMIT)
    } catch (e) {
      setError(errorText(e))
      setRestart('idle')
    }
  }

  function choose(mode: LaunchMode) {
    if (restarting) return
    setDraft(mode)
    setRestart('idle')
    setError('')
  }

  return { setting, selected, changed, restart, error, choose, apply }
}
