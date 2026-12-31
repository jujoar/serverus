import { useState, type FormEvent } from 'react'
import type { Role } from '../../api'
import { t } from '../../i18n'

interface Props {
  busy: boolean
  /** Resolves to true when the user was created. */
  onCreate: (username: string, password: string, role: Role) => Promise<boolean>
}

export default function UserForm({ busy, onCreate }: Props) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState<Role>('user')

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!(await onCreate(username.trim(), password, role))) return
    setUsername('')
    setPassword('')
    setRole('user')
  }

  return (
    <form onSubmit={submit} className="card flex flex-col gap-2">
      <h2 className="eyebrow">{t('users.new')}</h2>
      <input className="input" data-focusable required maxLength={32} aria-label={t('auth.username')} placeholder={t('auth.username')} autoComplete="off" autoCapitalize="none" value={username} onChange={(e) => setUsername(e.target.value)} />
      <input className="input" data-focusable type="password" required minLength={8} maxLength={128} aria-label={t('auth.password')} placeholder={t('users.passwordPlaceholder')} autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
      <select className="input" data-focusable aria-label={t('users.role')} value={role} onChange={(e) => setRole(e.target.value as Role)}>
        <option value="user">{t('role.user')}</option>
        <option value="admin">{t('role.admin')}</option>
      </select>
      <button className="btn-primary" data-focusable disabled={busy}>{t('users.create')}</button>
    </form>
  )
}
