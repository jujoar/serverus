import { useCallback, useState } from 'react'
import { api, type ReviewStatus, type Role } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import StatusFilter from '../../components/StatusFilter'
import { useResource } from '../../hooks/useResource'

export default function AccessRequests() {
  const [status, setStatus] = useState<ReviewStatus>('pending')
  const [overrides, setOverrides] = useState<Record<string, Role>>({})
  const load = useCallback(async () => (await api.accountRequests(status)).requests, [status])
  const { data: requests, error, busy, run, retry, dismiss } = useResource(load)

  return (
    <div className="flex flex-col gap-2">
      <ErrorBanner message={error} onDismiss={dismiss} onRetry={retry} />
      <StatusFilter value={status} disabled={busy} onChange={setStatus} />
      {!requests && !error && <p>Loading…</p>}
      {requests?.length === 0 && <p className="text-muted">No {status} access requests.</p>}
      <ul className="flex flex-col gap-2">
        {requests?.map((r) => {
          const role = overrides[r.id] ?? r.requested_role
          return (
            <li key={r.id} className="card flex flex-wrap items-center gap-2">
              <div className="mr-auto min-w-0 flex-1">
                <p className="truncate font-semibold">{r.username}</p>
                <p className="text-sm text-muted">Requested: {r.requested_role}</p>
                {r.assigned_role && <p className="text-sm text-muted">Assigned: {r.assigned_role}</p>}
              </div>
              {r.status === 'pending' ? (
                <>
                  <select className="input w-auto" aria-label={`Role for ${r.username}`} value={role} disabled={busy} onChange={(e) => setOverrides({ ...overrides, [r.id]: e.target.value as Role })}>
                    <option value="user">user</option>
                    <option value="admin">admin</option>
                  </select>
                  <button className="btn-primary" disabled={busy} onClick={() => void run(() => api.approveAccountRequest(r.id, role))}>Approve</button>
                  <button className="btn-secondary" disabled={busy} onClick={() => void run(() => api.denyAccountRequest(r.id))}>Deny</button>
                </>
              ) : (
                <span className="badge">{r.status}</span>
              )}
            </li>
          )
        })}
      </ul>
    </div>
  )
}
