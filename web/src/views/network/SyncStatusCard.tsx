import { api, type MeshStatus } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import StatusBadge from '../../components/StatusBadge'
import { useAction } from '../../hooks/usePolled'
import { formatDate, t, tValue } from '../../i18n'

interface Props {
  status?: MeshStatus
  error: string
  isAdmin: boolean
  refresh: () => void
}

export default function SyncStatusCard({ status, error, isAdmin, refresh }: Props) {
  const action = useAction(refresh)
  const syncing = action.busy || !!status?.running
  return (
    <div className="card flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <h2 className="mr-auto text-lg font-semibold">{t('sync.title')}</h2>
        <span role="status"><StatusBadge status={status?.running ? 'syncing' : 'idle'} /></span>
      </div>
      <ErrorBanner message={action.error || error} onDismiss={action.error ? action.dismiss : undefined} />
      {status?.running && (
        <>
          <progress className="meter" max={100} value={status.percent} aria-label={t('sync.progress')} />
          <p className="font-mono text-xs break-all text-muted tabular-nums">
            {status.percent}% · {tValue('phase', status.phase)}{status.current_peer && ` · ${status.current_peer}`}
            {status.total > 0 && ` · ${t('sync.songs', { processed: status.processed, total: status.total })}`}
          </p>
        </>
      )}
      {status && (
        <p className="text-sm text-muted">
          {t('sync.lastSync', { date: status.last_sync_at ? formatDate(status.last_sync_at) : t('sync.notYet') })}
        </p>
      )}
      {status?.last_error && <p className="text-sm break-words text-danger">{t('sync.lastError', { error: status.last_error })}</p>}
      {isAdmin && (
        // aria-disabled rather than disabled, which would drop the focus.
        <button className="btn-primary" data-focusable aria-disabled={syncing || undefined} onClick={() => !syncing && void action.run(api.meshSync)}>
          {t('sync.now')}
        </button>
      )}
    </div>
  )
}
