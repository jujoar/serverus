import { useState, type FormEvent } from 'react'
import type { Role } from '../../api'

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
      <h2 className="eyebrow">New user</h2>
      <input className="input" data-focusable required maxLength={32} aria-label="Username" placeholder="Username" autoComplete="off" autoCapitalize="none" value={username} onChange={(e) => setUsername(e.target.value)} />
      <input className="input" data-focusable type="password" required minLength={8} maxLength={128} aria-label="Password" placeholder="Password (8+ characters)" autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
      <select className="input" data-focusable aria-label="Role" value={role} onChange={(e) => setRole(e.target.value as Role)}>
        <option value="user">user</option>
        <option value="admin">admin</option>
      </select>
      <button className="btn-primary" data-focusable disabled={busy}>Create user</button>
    </form>
  )
}
