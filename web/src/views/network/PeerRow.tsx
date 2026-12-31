import type { Peer } from '../../api'
import Latency from '../../components/Latency'
import StatusBadge from '../../components/StatusBadge'
import { formatDate, t } from '../../i18n'

// Go sends a zero time as year 1.
const when = (time: string) => (time.startsWith('0001') ? t('peers.never') : formatDate(time))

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
          <dt>{t('peers.mode')}</dt>
          <dd>{t(peer.sync_mode === 'read_only' ? 'common.readOnly' : 'peers.readWrite')}</dd>
          <dt>{t('peers.latency')}</dt>
          <dd><Latency peer={peer} /></dd>
          <dt>{t('peers.lastSeen')}</dt>
          <dd>{when(peer.last_seen_at)}</dd>
          <dt>{t('peers.lastSync')}</dt>
          <dd>{when(peer.last_sync_at)}</dd>
        </dl>
        <button className="btn-secondary text-sm text-danger" data-focusable aria-label={t('action.removeNamed', { name: peer.node_name || peer.address })} disabled={busy} onClick={onRemove}>{t('action.remove')}</button>
      </div>
    </li>
  )
}
