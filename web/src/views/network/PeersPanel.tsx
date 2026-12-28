import { useState, type FormEvent } from 'react'
import { api, type MeshInfo, type Peer } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import { useAction } from '../../hooks/usePolled'
import PeerRow from './PeerRow'

// Addresses may lack a scheme, as samePeer in the backend allows.
const host = (address: string) => address.replace(/^https?:\/\//i, '').replace(/\/$/, '').toLowerCase()

export default function PeersPanel({ info, refresh }: { info: MeshInfo; refresh: () => void }) {
  const [address, setAddress] = useState('')
  const { busy, error, run, dismiss } = useAction(refresh)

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
      <h2 className="text-lg font-semibold">Peers</h2>
      <ErrorBanner message={error} onDismiss={dismiss} />
      {!info.peers.length && !pending.length && <p className="text-muted">No peers yet.</p>}
      <ul className="flex flex-col gap-2">
        {info.peers.map((p: Peer) => <PeerRow key={p.node_id} peer={p} busy={busy} onRemove={() => remove(p.address)} />)}
        {pending.map((a) => (
          <li key={a} className="notice flex flex-wrap items-center gap-2">
            <span className="mr-auto min-w-0 break-all">{a}</span>
            <span className="badge">not reached yet</span>
            <button className="btn-secondary text-danger" disabled={busy} onClick={() => remove(a)}>Remove</button>
          </li>
        ))}
      </ul>
      {discovered.length > 0 && <h3 className="font-semibold">Found on this network</h3>}
      {discovered.map((n) => (
        <div key={n.node_id} className="notice flex flex-wrap items-center gap-2">
          <span className="mr-auto min-w-0 break-all">{n.node_name} · {n.url}</span>
          <button className="btn-secondary" disabled={busy} onClick={() => void add(n.url)}>Add &amp; sync</button>
        </div>
      ))}
      <form onSubmit={submit} className="flex flex-col gap-2">
        <label>
          Add a static or VPN peer
          <input className="input" type="url" required placeholder="http://100.x.x.x:8080 or http://my-pc.nord:8080" value={address} onChange={(e) => setAddress(e.target.value)} />
        </label>
        <button className="btn-primary" disabled={busy}>Add peer</button>
      </form>
    </div>
  )
}
