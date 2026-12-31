import type { Download } from '../api'
import CancelButton from '../components/CancelButton'
import StatusBadge from '../components/StatusBadge'
import TransferStatus from '../components/TransferStatus'
import { isActive, jobName } from '../hooks/useDownloads'
import { useHandOff } from '../hooks/useHandOff'
import { t } from '../i18n'

interface Props {
  download: Download
  cancelling: boolean
  retrying: boolean
  onCancel: () => void
  onRetry?: () => void
}

// The row is drawn anew in History when its job ends, so focus looks it up.
const focusRow = (id: string) => document.querySelector<HTMLElement>(`[data-download="${id}"]`)?.focus()

export default function DownloadRow({ download: d, cancelling, retrying, onCancel, onRetry }: Props) {
  const name = jobName(d)
  const active = isActive(d)
  const retry = useHandOff(() => focusRow(d.id))
  // The row itself may have focus when its job moves from one list to the other.
  const row = useHandOff(() => focusRow(d.id))
  return (
    <li ref={row} className={`card flex flex-col gap-2 py-3 ${active ? 'border-accent/40' : ''}`} data-row data-download={d.id} tabIndex={-1}>
      <div className="flex items-start gap-3">
        <div className="mr-auto min-w-0">
          <p className="truncate font-semibold" title={name}>{name}</p>
          {d.artist && <p className="truncate text-sm">{d.artist}</p>}
          {d.charter && <p className="truncate text-xs text-muted">{t('song.chartedBy', { charter: d.charter })}</p>}
        </div>
        <StatusBadge status={d.status} />
      </div>
      {active && <TransferStatus job={d} name={name} />}
      {d.note && <p className="border-l-2 border-line-strong pl-2 text-sm break-words text-muted">{d.note}</p>}
      {d.downchart && !d.note && active && <p className="text-sm text-muted">{t('downloads.willGenerate')}</p>}
      {d.status === 'failed' && <p className="text-sm break-words text-danger">{d.error_message}</p>}
      {d.can_cancel && (
        <div className="flex justify-end">
          <CancelButton name={name} busy={cancelling} onCancel={onCancel} onLost={() => focusRow(d.id)} />
        </div>
      )}
      {onRetry && (
        <button ref={retry} type="button" className="btn-secondary self-end text-sm" data-focusable aria-label={t('action.retryNamed', { name })} aria-disabled={retrying || undefined} onClick={() => !retrying && onRetry()}>{t('action.retry')}</button>
      )}
    </li>
  )
}
