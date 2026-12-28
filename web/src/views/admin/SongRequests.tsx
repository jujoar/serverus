import { useCallback, useState } from 'react'
import { api, type ReviewStatus } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import StatusFilter from '../../components/StatusFilter'
import { useResource } from '../../hooks/useResource'

// pending reloads the list when a request is decided elsewhere, e.g. from the bell.
export default function SongRequests({ pending, onReviewed }: { pending: number; onReviewed: () => void }) {
  const [status, setStatus] = useState<ReviewStatus>('pending')
  const load = useCallback(async () => (await api.songRequests(status)).requests, [status, pending])
  const { data: requests, error, busy, run, retry, dismiss } = useResource(load)
  const review = (action: () => Promise<unknown>) => void run(action).then(onReviewed)

  return (
    <div className="flex flex-col gap-2">
      <ErrorBanner message={error} onDismiss={dismiss} onRetry={retry} />
      <StatusFilter value={status} disabled={busy} onChange={setStatus} />
      {status === 'approved' && (
        <p className="text-sm text-muted">Revert cancels a download still in progress. A song already downloaded stays in Library, where you can delete it.</p>
      )}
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
            {r.status !== 'pending' && <span className="badge">{r.status}</span>}
            {r.status !== 'approved' && (
              <button className="btn-primary" data-focusable disabled={busy} onClick={() => review(() => api.approveSongRequest(r.id))}>Approve</button>
            )}
            {r.status === 'pending' && (
              <button className="btn-secondary" data-focusable disabled={busy} onClick={() => review(() => api.denySongRequest(r.id))}>Deny</button>
            )}
            {r.status === 'approved' && (
              <button className="btn-secondary" data-focusable disabled={busy} onClick={() => review(() => api.revokeSongRequest(r.id))}>Revert to Denied</button>
            )}
          </li>
        ))}
      </ul>
    </div>
  )
}
