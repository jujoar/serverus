import { useCallback, useEffect, useLayoutEffect, useState } from 'react'
import ErrorBanner from './components/ErrorBanner'
import GamepadFooter from './components/GamepadFooter'
import { api, ApiError, errorText, setUnauthorizedHandler, type ConfigStatus, type User } from './api'
import { adoptTheme } from './hooks/useTheme'
import Shell from './Shell'
import LoginView from './views/LoginView'
import SetupView from './views/SetupView'

export default function App() {
  return (
    <>
      <Screen />
      <GamepadFooter />
    </>
  )
}

// "server" is a node set up before mesh networks.
const isActive = (s: ConfigStatus) => s.mode === 'node' || s.mode === 'server'

function Screen() {
  const [status, setStatus] = useState<ConfigStatus>()
  const [user, setUser] = useState<User | null>(null)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    setError('')
    try {
      const next = await api.configStatus()
      let me: User | null = null
      if (isActive(next) && next.has_admin) {
        me = await api.me().catch((e) => {
          if (e instanceof ApiError && e.status === 401) return null
          throw e
        })
      }
      setUser(me)
      setStatus(next)
    } catch (e) {
      setError(errorText(e))
    }
  }, [])

  useEffect(() => {
    setUnauthorizedHandler(() => setUser(null))
    void load()
  }, [load])

  // On login or reload, the account's theme follows the user to this device.
  useLayoutEffect(() => adoptTheme(user?.preferences?.theme), [user])

  if (error) {
    return (
      <Center>
        <ErrorBanner message={error} onRetry={() => void load()} />
      </Center>
    )
  }
  if (!status) return <Center>Loading…</Center>

  // Client mode has no users, so has_admin must not send it back to setup.
  if (status.mode === 'client') {
    return (
      <Center>
        <h1 className="text-xl font-semibold">Client mode saved</h1>
        {status.restart_required && <p className="text-warning">Restart Serverus to apply the new settings.</p>}
        <p className="text-muted">The sync client is not available yet.</p>
        <p className="text-muted">To join a network instead, delete config.json and restart Serverus.</p>
      </Center>
    )
  }
  if (!isActive(status) || !status.has_admin) {
    if (status.is_local) return <SetupView onDone={load} />
    return (
      <Center>
        <div className="card flex flex-col gap-4">
          <p>Serverus is still being set up on the host machine.</p>
          <button className="btn-primary" onClick={() => void load()}>Retry</button>
        </div>
      </Center>
    )
  }
  if (!user) return <LoginView restartRequired={status.restart_required} onLogin={setUser} />
  return <Shell user={user} restartRequired={status.restart_required} onLogout={() => setUser(null)} />
}

function Center({ children }: { children: React.ReactNode }) {
  return <main className="mx-auto flex min-h-dvh max-w-sm flex-col items-center justify-center gap-4 p-4 text-center">{children}</main>
}
