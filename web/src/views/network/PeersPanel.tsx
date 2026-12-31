import { useState, type FormEvent } from 'react'
import { api, type MeshInfo, type Peer } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import Icon from '../../components/Icon'
import { useLatency } from '../../hooks/useLatency'
import { useAction } from '../../hooks/usePolled'
import { t } from '../../i18n'
import PeerRow from './PeerRow'

// Addresses may lack a scheme, as samePeer in the backend allows.
const host = (address: string) => address.replace(/^https?:\/\//i, '').replace(/\/$/, '').toLowerCase()

export default function PeersPanel({ info, syncing, refresh }: { info: MeshInfo; syncing?: string; refresh: () => void }) {
  const [address, setAddress] = useState('')
  const { busy, error, run, dismiss } = useAction(refresh)
  const latency = useLatency(info, refresh)

  const known = new Set(info.peers.map((p) => host(p.address)))
  const ids = new Set(info.peers.map((p) => p.node_id))
  const configured = new Set(info.static_peers.map(host))
  const pending = info.static_peers.filter((a) => !known.has(host(a)))
  const discovered = info.discovered_lan.filter(
    (n) => n.network_id === info.network_id && !ids.has(n.node_id) && !configured.has(host(n.url)))

  const add = (url: string) => run(() => api.addPeer(url))
  const remove = (url: string) => void run(() => api.removePeer(url))

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (await add(address.trim())) setAddress('')
  }

  return (
    <div className="card flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <h2 className="mr-auto text-lg font-semibold">{t('peers.title')}</h2>
        {info.peers.length > 0 && (
          <button type="button" className="btn-secondary text-sm" data-focusable aria-disabled={latency.measuring || undefined} onClick={() => void latency.measure()}>
            <Icon name="refresh" className={`size-4 ${latency.measuring ? 'animate-spin' : ''}`} />
            {t(latency.measuring ? 'latency.measuring' : 'peers.refreshLatency')}
          </button>
        )}
        <p role="status" className="sr-only">{latency.asked && t(latency.measuring ? 'latency.measuring' : 'latency.updated')}</p>
      </div>
      <ErrorBanner message={error} onDismiss={dismiss} />
      <ErrorBanner message={latency.error} onDismiss={latency.dismiss} />
      {!info.peers.length && !pending.length && <p className="text-muted">{t('peers.empty')}</p>}
      <ul className="flex flex-col gap-2">
        {info.peers.map((p: Peer) => <PeerRow key={p.node_id} peer={p} syncing={!!syncing && (syncing === p.node_name || syncing === p.address)} busy={busy} onRemove={() => remove(p.address)} />)}
        {pending.map((a) => (
          <li key={a} className="flex flex-wrap items-center gap-2 rounded-md border border-line bg-page p-3">
            <span className="mr-auto min-w-0 break-all">{a}</span>
            <span className="badge border-warning/50 text-warning">{t('peers.notReached')}</span>
            <button className="btn-secondary text-danger text-sm" data-focusable aria-label={t('action.removeNamed', { name: a })} disabled={busy} onClick={() => remove(a)}>{t('action.remove')}</button>
          </li>
        ))}
      </ul>
      {discovered.length > 0 && <h3 className="eyebrow">{t('peers.found')}</h3>}
      {discovered.map((n) => (
        <div key={n.node_id} className="flex flex-wrap items-center gap-2 rounded-md border border-line bg-page p-3">
          <span className="mr-auto min-w-0 break-all">{n.node_name} · {n.url}</span>
          <button className="btn-secondary text-sm" data-focusable aria-label={t('peers.addSyncNamed', { name: n.node_name })} disabled={busy} onClick={() => void add(n.url)}>{t('peers.addSync')}</button>
        </div>
      ))}
      <form onSubmit={submit} className="flex flex-col gap-2">
        <label className="field">
          {t('peers.addStatic')}
          <input className="input font-mono" data-focusable type="url" required placeholder={t('peers.addPlaceholder')} value={address} onChange={(e) => setAddress(e.target.value)} />
        </label>
        <button className="btn-primary" data-focusable disabled={busy}>{t('peers.add')}</button>
      </form>
    </div>
  )
}
