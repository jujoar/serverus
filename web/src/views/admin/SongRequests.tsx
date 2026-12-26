import { useCallback, useState } from 'react'
import { api, type ReviewStatus } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import StatusFilter from '../../components/StatusFilter'
import { useResource } from '../../hooks/useResource'

export default function SongRequests() {
  const [status, setStatus] = useState<ReviewStatus>('pending')
  const load = useCallback(async () => (await api.songRequests(status)).requests, [status])
  const { data: requests, error, busy, run, retry, dismiss } = useResource(load)

  return (
    <div className="flex flex-col gap-2">
      <ErrorBanner message={error} onDismiss={dismiss} onRetry={retry} />
      <StatusFilter value={status} disabled={busy} onChange={setStatus} />
      {!requests && !error && <p>Loading…</p>}
      {requests?.length === 0 && <p className="text-muted">No {status} song requests.</p>}
      <ul className="flex flex-col gap-2">
        {requests?.map((r) => (
          <li key={r.id} className="card flex flex-wrap items-center gap-2">
            <div className="mr-auto min-w-0 flex-1">
              <p className="truncate font-semibold">{r.title}</p>
              <p className="truncate text-muted">{r.artist}</p>
              {r.charter && <p className="truncate text-sm text-muted">Charted by {r.charter}</p>}
              <p className="truncate text-sm text-muted">Requested by {r.requested_by_username} · {new Date(r.created_at).toLocaleString()}</p>
            </div>
            {r.status === 'pending' ? (
              <>
                <button className="btn-primary" disabled={busy} onClick={() => void run(() => api.approveSongRequest(r.id))}>Approve</button>
                <button className="btn-secondary" disabled={busy} onClick={() => void run(() => api.denySongRequest(r.id))}>Deny</button>
              </>
            ) : (
              <span className="badge">{r.status}</span>
            )}
          </li>
        ))}
      </ul>
    </div>
  )
}
