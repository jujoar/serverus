import { useState, type FormEvent } from 'react'
import { api, errorText, type User } from '../api'
import RestartBanner from '../RestartBanner'

interface Props {
  restartRequired?: boolean
  onLogin: (user: User) => void
}

export default function LoginView({ restartRequired, onLogin }: Props) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      onLogin((await api.login(username.trim(), password)).user)
    } catch (err) {
      setError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <main className="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-4 p-4">
      <h1 className="text-center text-2xl font-bold">Serverus</h1>
      {restartRequired && <RestartBanner />}
      <form onSubmit={submit} className="card flex flex-col gap-4">
        <label>
          Username
          <input className="input" required autoComplete="username" autoCapitalize="none" value={username} onChange={(e) => setUsername(e.target.value)} />
        </label>
        <label>
          Password
          <input className="input" type="password" required autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </label>
        {error && <p role="alert" className="text-red-400">{error}</p>}
        <button className="btn-primary" disabled={busy}>{busy ? 'Logging in…' : 'Log in'}</button>
      </form>
    </main>
  )
}
