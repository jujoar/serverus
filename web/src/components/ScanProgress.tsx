import type { ScanStatus } from '../api'

export default function ScanProgress({ status }: { status: ScanStatus }) {
  const label =
    status.phase === 'discovering'
      ? 'Scanning library… looking for songs'
      : `Scanning library… ${status.percent}% (${status.processed} / ${status.total})`
  return (
    <div className="card flex flex-col gap-2">
      <p role="status">{status.phase === 'syncing' ? `${label}, saving` : label}</p>
      <progress className="h-2 w-full accent-accent" max={100} value={status.percent} aria-label="Scan progress" />
    </div>
  )
}
