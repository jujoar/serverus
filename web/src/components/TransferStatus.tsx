import type { Download } from '../api'
import { jobPhase } from '../hooks/useDownloads'
import { formatBytes, formatNumber, formatSpeed, t } from '../i18n'

/** The meter and numbers of a queued or running download. */
export default function TransferStatus({ job, name }: { job: Download; name: string }) {
  const transferring = job.status === 'downloading' && !job.finishing
  // No percentage without a size, nor while finishing.
  const unknown = job.finishing || (transferring && !job.total_bytes && job.bytes_downloaded > 0)
  const bytes = job.total_bytes
    ? t('downloads.bytes', { done: formatBytes(job.bytes_downloaded), total: formatBytes(job.total_bytes) })
    : formatBytes(job.bytes_downloaded)

  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      <progress className="meter" max={100} value={unknown ? undefined : job.progress} aria-label={t('downloads.progress', { name })} />
      <p className="flex flex-wrap gap-x-3 font-mono text-xs text-muted tabular-nums">
        <span className="mr-auto">{t(`downloads.${jobPhase(job)}`)}</span>
        {transferring && job.bytes_downloaded > 0 && <span>{bytes}</span>}
        {job.speed_bps > 0 && <span>{formatSpeed(job.speed_bps)}</span>}
        {transferring && !unknown && <span className="text-fg">{formatNumber(job.progress / 100, { style: 'percent' })}</span>}
      </p>
    </div>
  )
}
