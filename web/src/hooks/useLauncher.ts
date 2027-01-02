import { useEffect, useState } from 'react'
import { api, errorText, type Game, type LauncherChange, type LauncherGame, type LauncherStatus } from '../api'
import { t } from '../i18n'
import { usePolled } from './usePolled'

// Often enough to show a game ending, rarely while there is no control.
const delay = (status?: LauncherStatus) => (status?.enabled ? 10000 : 60000)

/** The games and global shortcut of the Serverus PC; only admins may ask. */
export function useLauncher(isAdmin: boolean) {
  const { data, error, refresh } = usePolled(api.launcher, delay, isAdmin)
  // Coming back from a game shows at once whether it still runs.
  useEffect(() => {
    window.addEventListener('focus', refresh)
    return () => window.removeEventListener('focus', refresh)
  }, [refresh])
  return { data, error, refresh }
}

export type Launcher = ReturnType<typeof useLauncher>

/** The games to offer: none unless the launcher is on and has one to start. */
export function launchable(status?: LauncherStatus): LauncherGame[] {
  if (!status?.supported || !status.enabled || !status.games.some((g) => g.available)) return []
  return status.games.filter((g) => g.available || g.running)
}

/** Starts a game, or brings it forward, and says what happened. */
export function useLaunch(launcher: Launcher) {
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')

  async function launch(game: LauncherGame) {
    if (busy) return
    setBusy(true)
    setError('')
    setMessage(game.running ? '' : t('launcher.starting', { game: game.name }))
    try {
      const reply = await api.launchGame(game.id)
      const said = reply.status === 'launched' ? 'launcher.started' : reply.focused ? 'launcher.focused' : 'launcher.notFocused'
      setMessage(t(said, { game: game.name }))
    } catch (e) {
      setMessage('')
      setError(errorText(e))
    } finally {
      launcher.refresh()
      setBusy(false)
    }
  }

  return { busy, message, error, launch }
}

/** Saves the launcher's settings, which apply at once. */
export function useLauncherSettings(launcher: Launcher) {
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)

  async function save(change: LauncherChange) {
    setError('')
    setSaved(false)
    try {
      await api.setLauncher(change)
      setSaved(true)
    } catch (e) {
      setError(errorText(e))
    }
    launcher.refresh()
  }

  return { error, saved, save }
}

/** Looks for the games' programs again, without waiting for the next poll. */
export function useRescan(launcher: Launcher) {
  const [busy, setBusy] = useState(false)
  const [done, setDone] = useState(false)
  const [error, setError] = useState('')

  async function rescan() {
    if (busy) return
    setBusy(true)
    setDone(false)
    setError('')
    try {
      await api.rescanPrograms()
      launcher.refresh()
      setDone(true)
    } catch (e) {
      setError(errorText(e))
    } finally {
      setBusy(false)
    }
  }

  return { busy, done, error, rescan }
}

/** The change that sets a game's program; "" goes back to the detected one. */
export const pathChange = (game: Game, path: string): LauncherChange => ({ [`${game}_path`]: path })
