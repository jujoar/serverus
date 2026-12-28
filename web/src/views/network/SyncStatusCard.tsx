import { api, type MeshStatus } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import StatusBadge from '../../components/StatusBadge'
import { useAction } from '../../hooks/usePolled'

interface Props {
  status?: MeshStatus
  error: string
  isAdmin: boolean
  refresh: () => void
}

export default function SyncStatusCard({ status, error, isAdmin, refresh }: Props) {
  const action = useAction(refresh)
  return (
    <div className="card flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <h2 className="mr-auto text-lg font-semibold">Sync status</h2>
        <span role="status"><StatusBadge status={status?.running ? 'syncing' : 'idle'} /></span>
      </div>
      <ErrorBanner message={action.error || error} onDismiss={action.error ? action.dismiss : undefined} />
      {status?.running && (
        <>
          <progress className="meter" max={100} value={status.percent} aria-label="Sync progress" />
          <p className="font-mono text-xs break-all text-muted tabular-nums">
            {status.percent}% · {status.phase}{status.current_peer && ` · ${status.current_peer}`}
            {status.total > 0 && ` · ${status.processed} / ${status.total} songs`}
          </p>
        </>
      )}
      {status && (
        <p className="text-sm text-muted">
          Last sync: {status.last_sync_at ? new Date(status.last_sync_at).toLocaleString() : 'not since Serverus started'}
        </p>
      )}
      {status?.last_error && <p className="text-sm break-words text-danger">Last error: {status.last_error}</p>}
      {isAdmin && (
        <button className="btn-primary" data-focusable disabled={action.busy || status?.running} onClick={() => void action.run(api.meshSync)}>
          Sync Now
        </button>
      )}
    </div>
  )
}
