import ErrorBanner from '../../components/ErrorBanner'
import { useJoinRequests } from '../../hooks/useJoinRequests'

export default function JoinRequestsPanel({ hint, onReviewed }: { hint: number; onReviewed: () => void }) {
  const { requests, error, busy, review } = useJoinRequests(hint, onReviewed)
  if (!requests.length && !error) return null

  return (
    <section className="card flex flex-col gap-3 border-warning/70" aria-label="Pending join requests">
      <h2 className="text-lg font-semibold">Pending Join Requests</h2>
      <p className="text-sm text-muted">Approving gives that device full access to this network. Check that its screen shows the same code.</p>
      <ErrorBanner message={error} />
      {requests.map((r) => (
        <div key={r.id} className="flex flex-col gap-2 border-t border-line pt-3">
          <strong className="text-base break-words">{r.node_name}</strong>
          <span className="text-sm break-all text-muted">
            {r.sync_mode === 'read_only' ? 'Read only (mirror)' : 'Read and write'} · {r.remote_addr}
          </span>
          <span className="lcd py-3 text-center text-3xl font-bold tracking-[0.2em] break-all">{r.verification_code}</span>
          <div className="flex gap-2">
            <button className="btn-primary flex-1" data-focusable aria-label={`Approve ${r.node_name}`} disabled={busy} onClick={() => review(r.id, 'approve')}>Approve</button>
            <button className="btn-danger flex-1" data-focusable aria-label={`Deny ${r.node_name}`} disabled={busy} onClick={() => review(r.id, 'deny')}>Deny</button>
          </div>
        </div>
      ))}
    </section>
  )
}
