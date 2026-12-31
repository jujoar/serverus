import { useState, type FormEvent } from 'react'
import { api, errorText, type Role } from '../api'
import AuthLayout from '../components/AuthLayout'
import ErrorBanner from '../components/ErrorBanner'
import { t } from '../i18n'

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
    <AuthLayout title={t('auth.requestAccess')}>
      {sent ? (
        <div role="status" className="card flex flex-col gap-4 text-center">
          <p className="text-success">{t('auth.requestSubmitted')}</p>
          <button className="btn-primary" onClick={onBack}>{t('auth.backToLogin')}</button>
        </div>
      ) : (
        <>
          <ErrorBanner message={error} onDismiss={() => setError('')} />
          <form onSubmit={submit} className="card flex flex-col gap-4">
            <label className="field">
              {t('auth.username')}
              <input className="input" required maxLength={32} autoComplete="username" autoCapitalize="none" value={username} onChange={(e) => setUsername(e.target.value)} />
            </label>
            <label className="field">
              {t('auth.passwordRange')}
              <input className="input" type="password" required minLength={8} maxLength={128} autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
            </label>
            <label className="field">
              {t('auth.accessLevel')}
              <select className="input" value={role} onChange={(e) => setRole(e.target.value as Role)}>
                <option value="user">{t('role.user')}</option>
                <option value="admin">{t('role.admin')}</option>
              </select>
            </label>
            <button className="btn-primary" disabled={busy}>{t(busy ? 'auth.sending' : 'auth.submitRequest')}</button>
            <button type="button" className="btn-ghost text-sm" onClick={onBack}>{t('auth.backToLogin')}</button>
          </form>
        </>
      )}
    </AuthLayout>
  )
}
