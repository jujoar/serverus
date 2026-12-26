import { useCallback, useEffect, useState } from 'react'
import { api, ApiError, errorText, setUnauthorizedHandler, type ConfigStatus, type User } from './api'
import Shell from './Shell'
import LoginView from './views/LoginView'
import SetupView from './views/SetupView'

export default function App() {
  const [status, setStatus] = useState<ConfigStatus>()
  const [user, setUser] = useState<User | null>(null)
  const [error, setError] = useState('')
  const [reconfigure, setReconfigure] = useState(false)

  const load = useCallback(async () => {
    setError('')
    try {
      const next = await api.configStatus()
      let me: User | null = null
      if (next.mode === 'server' && next.has_admin) {
        me = await api.me().catch((e) => {
          if (e instanceof ApiError && e.status === 401) return null
          throw e
        })
      }
      setUser(me)
      setStatus(next)
      setReconfigure(false)
    } catch (e) {
      setError(errorText(e))
    }
  }, [])

  useEffect(() => {
    setUnauthorizedHandler(() => setUser(null))
    void load()
  }, [load])

  if (error) {
    return (
      <Center>
        <p role="alert" className="text-red-400">Cannot reach Serverus: {error}</p>
        <button className="btn-primary" onClick={() => void load()}>Retry</button>
      </Center>
    )
  }
  if (!status) return <Center>Loading…</Center>

  // Client mode has no users, so has_admin must not send it back to setup.
  if (status.mode === 'client' && !reconfigure) {
    return (
      <Center>
        <h1 className="text-xl font-semibold">Client mode saved</h1>
        {status.restart_required && <p className="text-amber-300">Restart Serverus to apply the new settings.</p>}
        <p className="text-zinc-400">The sync client is not available yet.</p>
        {!status.has_admin && (
          <button className="btn-secondary" onClick={() => setReconfigure(true)}>Change settings</button>
        )}
      </Center>
    )
  }
  if (status.mode !== 'server' || !status.has_admin) return <SetupView onDone={load} />
  if (!user) return <LoginView restartRequired={status.restart_required} onLogin={setUser} />
  return <Shell user={user} restartRequired={status.restart_required} onLogout={() => setUser(null)} />
}

function Center({ children }: { children: React.ReactNode }) {
  return <main className="mx-auto flex min-h-dvh max-w-sm flex-col items-center justify-center gap-4 p-4 text-center">{children}</main>
}
