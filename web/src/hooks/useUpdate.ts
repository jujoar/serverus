import { useEffect, useRef, useState } from 'react'
import { api, type UpdateStatus } from '../api'
import { useAction, usePolled } from './usePolled'

const applying = (s?: UpdateStatus) => s?.state === 'downloading' || s?.state === 'installing' || s?.state === 'restarting'
// Fast while installing, so that the progress moves and the restart is noticed.
const delay = (s?: UpdateStatus) => (applying(s) ? 1000 : 60_000)

/**
 * The updates of the node, for admins. Reloads the page once the node runs
 * another version, which brings that version's web app.
 */
export function useUpdate(enabled: boolean) {
  const poll = usePolled(api.update, delay, enabled)
  const { busy, error, run, dismiss } = useAction(poll.refresh)
  const seen = useRef<UpdateStatus>(undefined)
  // The restart came back with the same version: the installer gave up.
  const [notInstalled, setNotInstalled] = useState(false)

  useEffect(() => {
    const before = seen.current
    const now = poll.data
    if (!now) return
    if (before && before.current !== now.current) {
      window.location.reload()
      return
    }
    if (before && (before.state === 'installing' || before.state === 'restarting') && now.state === 'idle') setNotInstalled(true)
    if (applying(now)) setNotInstalled(false)
    seen.current = now
  }, [poll.data])

  return {
    status: poll.data,
    loadError: poll.error,
    applying: applying(poll.data),
    notInstalled,
    busy,
    error,
    dismiss,
    check: () => void run(api.checkUpdate),
    install: () => void run(api.installUpdate),
    setAutoCheck: (on: boolean) => void run(() => api.setAutoUpdateCheck(on)),
  }
}

export type Updates = ReturnType<typeof useUpdate>
