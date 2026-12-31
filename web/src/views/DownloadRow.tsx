import type { Download } from '../api'
import { t } from '../i18n'
import StatusBadge from '../components/StatusBadge'

export default function DownloadRow({ download: d, onRetry }: { download: Download; onRetry?: () => void }) {
  const name = d.title || d.provider_song_id
  const active = d.status === 'pending' || d.status === 'downloading'
  return (
    <li className={`card flex flex-col gap-2 py-3 ${active ? 'border-accent/40' : ''}`}>
      <div className="flex items-start gap-3">
        <div className="mr-auto min-w-0">
          <p className="truncate font-semibold" title={name}>{name}</p>
          {d.artist && <p className="truncate text-sm">{d.artist}</p>}
          {d.charter && <p className="truncate text-xs text-muted">{t('song.chartedBy', { charter: d.charter })}</p>}
        </div>
        <StatusBadge status={d.status} />
      </div>
      {active && (
        <div className="flex items-center gap-3">
          <progress className="meter flex-1" max={100} value={d.progress} aria-label={t('downloads.progress', { name })} />
          <span className="w-12 text-right font-mono text-sm tabular-nums">{d.progress}%</span>
        </div>
      )}
      {d.note && <p className="border-l-2 border-line-strong pl-2 text-sm break-words text-muted">{d.note}</p>}
      {d.downchart && !d.note && active && <p className="text-sm text-muted">{t('downloads.willGenerate')}</p>}
      {d.status === 'failed' && <p className="text-sm break-words text-danger">{d.error_message}</p>}
      {onRetry && (
        <button type="button" className="btn-secondary self-end text-sm" data-focusable aria-label={t('action.retryNamed', { name })} onClick={onRetry}>{t('action.retry')}</button>
      )}
    </li>
  )
}
