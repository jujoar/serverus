import { useState } from 'react'
import { api, type User } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import { useResource } from '../../hooks/useResource'
import ConfirmDialog from '../ConfirmDialog'
import UserForm from './UserForm'

const load = async () => (await api.users()).users

export default function Users({ selfId }: { selfId: number }) {
  const { data: users, error, busy, run, retry, dismiss } = useResource(load)
  const [doomed, setDoomed] = useState<User>()

  async function remove(id: number) {
    await run(() => api.deleteUser(id))
    setDoomed(undefined)
  }

  return (
    <div className="flex flex-col gap-2">
      <ErrorBanner message={error} onDismiss={dismiss} onRetry={retry} />
      <UserForm busy={busy} onCreate={(name, password, role) => run(() => api.createUser(name, password, role))} />
      {!users && !error && <p>Loading…</p>}
      <ul className="flex flex-col gap-2">
        {users?.map((u) => {
          const locked = busy || u.id === selfId
          return (
            <li key={u.id} className="card flex flex-wrap items-center gap-2 py-3">
              <p className="mr-auto min-w-0 truncate font-semibold">{u.username}{u.id === selfId && ' (you)'}</p>
              <span className={`badge ${u.role === 'admin' ? 'border-accent/50 text-accent' : ''}`}>{u.role}</span>
              <span className={`badge ${u.active ? 'border-success/50 text-success' : 'border-warning/50 text-warning'}`}>{u.active ? 'active' : 'disabled'}</span>
              <div className="flex w-full flex-wrap justify-end gap-2 text-sm">
                <button className="btn-secondary flex-1 sm:flex-none" data-focusable aria-label={`Make ${u.role === 'admin' ? 'user' : 'admin'}: ${u.username}`} disabled={locked} onClick={() => void run(() => api.updateUser(u.id, { role: u.role === 'admin' ? 'user' : 'admin' }))}>
                  Make {u.role === 'admin' ? 'user' : 'admin'}
                </button>
                <button className="btn-secondary flex-1 sm:flex-none" data-focusable aria-label={`${u.active ? 'Disable' : 'Enable'} ${u.username}`} disabled={locked} onClick={() => void run(() => api.updateUser(u.id, { active: !u.active }))}>
                  {u.active ? 'Disable' : 'Enable'}
                </button>
                <button className="btn-secondary flex-1 text-danger sm:flex-none" data-focusable data-quick-delete aria-label={`Delete ${u.username}`} disabled={locked} onClick={() => setDoomed(u)}>Delete</button>
              </div>
            </li>
          )
        })}
      </ul>
      {doomed && (
        <ConfirmDialog
          title="Delete user?"
          message={`The account "${doomed.username}" will be permanently deleted.`}
          busy={busy}
          onCancel={() => setDoomed(undefined)}
          onConfirm={() => void remove(doomed.id)}
        />
      )}
    </div>
  )
}
