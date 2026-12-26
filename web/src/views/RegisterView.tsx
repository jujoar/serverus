import { useState, type FormEvent } from 'react'
import { api, errorText, type Role } from '../api'
import ErrorBanner from '../components/ErrorBanner'

export default function RegisterView({ onBack }: { onBack: () => void }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState<Role>('user')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [sent, setSent] = useState(false)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      await api.register(username.trim(), password, role)
      setSent(true)
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-4 p-4">
      <h1 className="text-center text-2xl font-bold">Request access</h1>
      {sent ? (
        <div role="status" className="card flex flex-col gap-4 text-center">
          <p className="text-success">Request submitted. An admin will review and approve your account.</p>
          <button className="btn-primary" onClick={onBack}>Back to Login</button>
        </div>
      ) : (
        <>
          <ErrorBanner message={error} onDismiss={() => setError('')} />
          <form onSubmit={submit} className="card flex flex-col gap-4">
            <label>
              Username
              <input className="input" required maxLength={32} autoComplete="username" autoCapitalize="none" value={username} onChange={(e) => setUsername(e.target.value)} />
            </label>
            <label>
              Password (8 to 128 characters)
              <input className="input" type="password" required minLength={8} maxLength={128} autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
            </label>
            <label>
              Access level
              <select className="input" value={role} onChange={(e) => setRole(e.target.value as Role)}>
                <option value="user">user</option>
                <option value="admin">admin</option>
              </select>
            </label>
            <button className="btn-primary" disabled={busy}>{busy ? 'Sending…' : 'Submit request'}</button>
            <button type="button" className="btn-secondary" onClick={onBack}>Back to Login</button>
          </form>
        </>
      )}
    </main>
  )
}
