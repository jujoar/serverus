import { useState, type FormEvent } from 'react'
import { api, type MeshInfo } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import SyncModeCards from '../../components/SyncModeCards'
import { useMeshInfo } from '../../hooks/useMeshStatus'
import { useAction } from '../../hooks/usePolled'
import { t } from '../../i18n'

/** This node's name and whether it publishes its changes; admins only. */
export default function NodeIdentity() {
  const { data: info, error, refresh } = useMeshInfo(true)
  if (!info) return <ErrorBanner message={error} onRetry={refresh} />
  // Both are about the network, which a server from before has none of.
  if (!info.join_code) return <p className="card text-muted">{t('network.legacy')}</p>
  return <Form info={info} refresh={refresh} />
}

function Form({ info, refresh }: { info: MeshInfo; refresh: () => void }) {
  const [draft, setDraft] = useState<string>() // undefined: not being edited
  const { busy, error, run, dismiss } = useAction(refresh)
  const name = draft ?? info.node_name
  const unchanged = busy || name.trim() === info.node_name

  async function rename(e: FormEvent) {
    e.preventDefault()
    if (unchanged) return
    if (await run(() => api.meshSettings({ node_name: name.trim() }))) setDraft(undefined)
  }

  return (
    <div className="card flex flex-col gap-4 border-t-2 border-t-accent" data-node-identity>
      <div className="flex flex-wrap items-start gap-2">
        <div className="mr-auto min-w-0">
          <p className="eyebrow">{t('common.thisNode')}</p>
          <h3 className="text-xl font-bold break-words">{info.node_name}</h3>
          <p className="font-mono text-xs break-words text-muted">{t('node.network', { name: info.network_name })}</p>
        </div>
        <span className={`badge ${info.sync_mode === 'read_only' ? 'text-warning' : 'text-success'}`}>{t(info.sync_mode === 'read_only' ? 'common.readOnly' : 'common.writable')}</span>
      </div>
      <ErrorBanner message={error} onDismiss={dismiss} />
      <form onSubmit={rename} className="flex items-end gap-2">
        <label className="field min-w-0 flex-1">
          {t('setup.nodeName')}
          <input className="input" data-focusable required maxLength={64} value={name} onChange={(e) => setDraft(e.target.value)} />
        </label>
        <button className="btn-secondary" data-focusable aria-disabled={unchanged || undefined}>{t('node.rename')}</button>
      </form>
      <SyncModeCards value={info.sync_mode} disabled={busy} onChange={(sync_mode) => void run(() => api.meshSettings({ sync_mode }))} />
    </div>
  )
}
