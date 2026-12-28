import { useState, type FormEvent } from 'react'
import { api, errorText, type User } from '../api'
import AuthLayout from '../components/AuthLayout'
import ErrorBanner from '../components/ErrorBanner'
import RestartBanner from '../RestartBanner'
import RegisterView from './RegisterView'

interface Props {
  restartRequired?: boolean
  onLogin: (user: User) => void
}

export default function LoginView({ restartRequired, onLogin }: Props) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [registering, setRegistering] = useState(false)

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

  if (registering) return <RegisterView onBack={() => setRegistering(false)} />

  return (
    <AuthLayout>
      {restartRequired && <RestartBanner />}
      <ErrorBanner message={error} onDismiss={() => setError('')} />
      <form onSubmit={submit} className="card flex flex-col gap-4">
        <label className="field">
          Username
          <input className="input" required autoComplete="username" autoCapitalize="none" value={username} onChange={(e) => setUsername(e.target.value)} />
        </label>
        <label className="field">
          Password
          <input className="input" type="password" required autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </label>
        <button className="btn-primary" disabled={busy}>{busy ? 'Logging in…' : 'Log in'}</button>
        <button type="button" className="btn-ghost text-sm" onClick={() => setRegistering(true)}>Need an account? Request access</button>
      </form>
    </AuthLayout>
  )
}
