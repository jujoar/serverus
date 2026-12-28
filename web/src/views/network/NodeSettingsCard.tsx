import { useState, type FormEvent } from 'react'
import { api, type MeshInfo } from '../../api'
import CopyButton from '../../components/CopyButton'
import ErrorBanner from '../../components/ErrorBanner'
import SyncModeCards from '../../components/SyncModeCards'
import { useAction } from '../../hooks/usePolled'

export default function NodeSettingsCard({ info, refresh }: { info: MeshInfo; refresh: () => void }) {
  const [draft, setDraft] = useState<string>() // undefined: not being edited
  const [reveal, setReveal] = useState(false)
  const { busy, error, run, dismiss } = useAction(refresh)
  const name = draft ?? info.node_name

  async function rename(e: FormEvent) {
    e.preventDefault()
    if (await run(() => api.meshSettings({ node_name: name.trim() }))) setDraft(undefined)
  }

  return (
    <div className="card flex flex-col gap-4">
      <div>
        <h2 className="text-lg font-semibold">This node</h2>
        <p className="break-words text-muted">{info.node_name} · network {info.network_name}</p>
      </div>
      <ErrorBanner message={error} onDismiss={dismiss} />
      <form onSubmit={rename} className="flex items-end gap-2">
        <label className="flex-1">
          Node name
          <input className="input" required maxLength={64} value={name} onChange={(e) => setDraft(e.target.value)} />
        </label>
        <button className="btn-secondary" disabled={busy || name.trim() === info.node_name}>Rename</button>
      </form>
      <SyncModeCards value={info.sync_mode} disabled={busy} onChange={(sync_mode) => void run(() => api.meshSettings({ sync_mode }))} />
      <div className="flex flex-col gap-2">
        <label>
          Join Code
          <input className="input font-mono" readOnly type={reveal ? 'text' : 'password'} value={info.join_code} />
        </label>
        <div className="flex justify-end gap-2">
          <button type="button" className="btn-secondary" aria-pressed={reveal} onClick={() => setReveal(!reveal)}>{reveal ? 'Hide' : 'Reveal'}</button>
          <CopyButton text={info.join_code} />
        </div>
      </div>
    </div>
  )
}
