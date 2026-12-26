import { useEffect, useState, type FormEvent } from 'react'
import { api, errorText, type SetupBody, type SetupDefaults } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import FolderField from './FolderField'

export default function SetupView({ onDone }: { onDone: () => Promise<void> }) {
  const [mode, setMode] = useState<'server' | 'client'>('server')
  const [songsDir, setSongsDir] = useState('')
  const [serverUrl, setServerUrl] = useState('')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [defaults, setDefaults] = useState<SetupDefaults>()

  // Optional (403 from another computer): typing a path still works.
  useEffect(() => void api.setupDefaults().then((next) => {
    setDefaults(next)
    const best = next.detected_dirs.find((d) => d.exists)
    if (best) setSongsDir((typed) => typed || best.path)
  }, () => {}), [])

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError('')
    const songs_dirs = { 'clone-hero': songsDir.trim() }
    const body: SetupBody =
      mode === 'server'
        ? { mode, server: { songs_dirs }, admin_username: username.trim(), admin_password: password }
        : { mode, client: { server_url: serverUrl.trim(), songs_dirs } }
    try {
      await api.setup(body)
      await onDone()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className="mx-auto max-w-md p-4">
      <h1 className="mb-1 text-2xl font-bold">Set up Serverus</h1>
      <p className="mb-4 text-muted">Choose how this device will be used.</p>
      <div className="mb-4 empty:hidden">
        <ErrorBanner message={error} onDismiss={() => setError('')} />
      </div>
      <form onSubmit={submit} className="card flex flex-col gap-4">
        <div className="grid grid-cols-2 gap-2" role="group" aria-label="Mode">
          {(['server', 'client'] as const).map((m) => (
            <button
              key={m}
              type="button"
              aria-pressed={mode === m}
              className={`capitalize ${mode === m ? 'btn-primary' : 'btn-secondary'}`}
              onClick={() => setMode(m)}
            >
              {m}
            </button>
          ))}
        </div>

        {mode === 'client' && (
          <label>
            Server URL
            <input className="input" type="url" required placeholder="http://my-server:8080" value={serverUrl} onChange={(e) => setServerUrl(e.target.value)} />
          </label>
        )}
        <FolderField
          label={mode === 'server' ? 'Clone Hero songs folder' : 'Local Clone Hero sync folder'}
          value={songsDir}
          onChange={setSongsDir}
          defaults={defaults}
        />

        {mode === 'server' && (
          <>
            <label>
              Admin username
              <input className="input" required autoComplete="username" autoCapitalize="none" value={username} onChange={(e) => setUsername(e.target.value)} />
            </label>
            <label>
              Admin password (at least 8 characters)
              <input className="input" type="password" required minLength={8} autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
            </label>
          </>
        )}

        <button className="btn-primary" disabled={busy}>{busy ? 'Saving…' : 'Save'}</button>
      </form>
    </main>
  )
}
