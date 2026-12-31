import type { User } from '../../api'
import { useNodeInfo } from '../../hooks/useNodeInfo'

export default function About({ user }: { user: User }) {
  const node = useNodeInfo()

  return (
    <div className="card flex flex-col gap-3">
      <h3 className="eyebrow">This node</h3>
      <dl className="grid grid-cols-[auto_1fr] items-center gap-x-4 gap-y-3 text-sm [&_dd]:min-w-0 [&_dd]:break-all [&_dt]:text-muted">
        <dt>Node name</dt>
        <dd className="font-mono">{node ? node.name || 'This node' : '—'}</dd>
        <dt>Node mode</dt>
        <dd>{node ? <span className={`badge ${node.readOnly ? 'text-warning' : 'text-success'}`}>{node.readOnly ? 'Read-only' : 'Writable'}</span> : '—'}</dd>
        <dt>User</dt>
        <dd className="font-semibold">{user.username}</dd>
        <dt>Role</dt>
        <dd><span className={`badge ${user.role === 'admin' ? 'border-accent/50 text-accent' : ''}`}>{user.role}</span></dd>
        <dt>Version</dt>
        <dd className="font-mono">Serverus v1.1</dd>
      </dl>
    </div>
  )
}
