import { api, type MeshStatus } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import StatusBadge from '../../components/StatusBadge'
import { useAction } from '../../hooks/usePolled'
import { formatBytes, formatDate, t, tValue } from '../../i18n'

interface Props {
  status?: MeshStatus
  error: string
  isAdmin: boolean
  refresh: () => void
}

export default function SyncStatusCard({ status, error, isAdmin, refresh }: Props) {
  const action = useAction(refresh)
  const syncing = action.busy || !!status?.running
  // The overall share counts songs only: videos are followed by their bytes.
  const percent = status?.phase === 'media' && status.media_total_bytes > 0
    ? Math.min(100, Math.floor((100 * status.media_bytes) / status.media_total_bytes))
    : status?.percent
  return (
    <div className="card flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <h3 className="mr-auto text-lg font-semibold">{t('sync.title')}</h3>
        <span role="status"><StatusBadge status={status?.running ? 'syncing' : 'idle'} /></span>
      </div>
      <ErrorBanner message={action.error || error} onDismiss={action.error ? action.dismiss : undefined} />
      {status?.running && (
        <>
          <progress className="meter" max={100} value={percent} aria-label={t('sync.progress')} />
          <p className="font-mono text-xs break-all text-muted tabular-nums">
            {percent}% · {tValue('phase', status.phase)}{status.current_peer && ` · ${status.current_peer}`}
            {status.total > 0 && ` · ${t('sync.songs', { processed: status.processed, total: status.total })}`}
          </p>
          {status.media_total > 0 && (
            <p className="text-xs break-words text-muted tabular-nums" data-media-progress>
              {t('sync.media', { done: status.media_done, total: status.media_total, bytes: formatBytes(status.media_bytes), size: formatBytes(status.media_total_bytes) })}
            </p>
          )}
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
