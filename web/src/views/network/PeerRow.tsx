import type { Peer } from '../../api'

const TONE: Record<Peer['status'], string> = {
  online: 'text-success', offline: 'text-warning', error: 'text-danger', unknown: '',
}

// Go sends a zero time as year 1.
const when = (time: string) => (time.startsWith('0001') ? 'never' : new Date(time).toLocaleString())

export default function PeerRow({ peer, busy, onRemove }: { peer: Peer; busy: boolean; onRemove: () => void }) {
  return (
    <li className="notice flex flex-wrap items-center gap-2">
      <div className="mr-auto min-w-0 flex-1">
        <p className="truncate font-semibold">{peer.node_name || peer.address}</p>
        <p className="text-sm break-all text-muted">{peer.address} · {peer.sync_mode === 'read_only' ? 'Read-Only' : 'Read & Write'}</p>
        <p className="text-sm text-muted">Last seen: {when(peer.last_seen_at)} · Last sync: {when(peer.last_sync_at)}</p>
      </div>
      <span className={`badge ${TONE[peer.status]}`}>{peer.status}</span>
      <button className="btn-secondary text-danger" disabled={busy} onClick={onRemove}>Remove</button>
    </li>
  )
}
