import type { Peer } from '../../api'
import StatusBadge from '../../components/StatusBadge'

// Go sends a zero time as year 1.
const when = (time: string) => (time.startsWith('0001') ? 'never' : new Date(time).toLocaleString())

interface Props {
  peer: Peer
  syncing: boolean
  busy: boolean
  onRemove: () => void
}

export default function PeerRow({ peer, syncing, busy, onRemove }: Props) {
  return (
    <li className="flex flex-col gap-2 rounded-md border border-line bg-page p-3">
      <div className="flex items-start gap-2">
        <div className="mr-auto min-w-0">
          <p className="truncate font-semibold">{peer.node_name || peer.address}</p>
          <p className="font-mono text-xs break-all text-muted">{peer.address}</p>
        </div>
        <StatusBadge status={syncing ? 'syncing' : peer.status} />
      </div>
      <div className="flex flex-wrap items-end gap-2">
        <dl className="mr-auto grid min-w-0 grid-cols-[auto_1fr] gap-x-3 font-mono text-xs text-muted tabular-nums">
          <dt>Mode</dt>
          <dd>{peer.sync_mode === 'read_only' ? 'Read-only' : 'Read & write'}</dd>
          <dt>Last seen</dt>
          <dd>{when(peer.last_seen_at)}</dd>
          <dt>Last sync</dt>
          <dd>{when(peer.last_sync_at)}</dd>
        </dl>
        <button className="btn-secondary text-sm text-danger" data-focusable aria-label={`Remove ${peer.node_name || peer.address}`} disabled={busy} onClick={onRemove}>Remove</button>
      </div>
    </li>
  )
}
