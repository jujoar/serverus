import { useState, type FormEvent } from 'react'
import { api, type MeshInfo } from '../../api'
import CopyButton from '../../components/CopyButton'
import ErrorBanner from '../../components/ErrorBanner'
import SyncModeCards from '../../components/SyncModeCards'
import { useAction } from '../../hooks/usePolled'
import { t } from '../../i18n'

export default function NodeSettingsCard({ info, refresh }: { info: MeshInfo; refresh: () => void }) {
  const [draft, setDraft] = useState<string>() // undefined: not being edited
  const [reveal, setReveal] = useState(false)
  const { busy, error, run, dismiss } = useAction(refresh)
  const name = draft ?? info.node_name
  const unchanged = busy || name.trim() === info.node_name

  async function rename(e: FormEvent) {
    e.preventDefault()
    if (unchanged) return
    if (await run(() => api.meshSettings({ node_name: name.trim() }))) setDraft(undefined)
  }

  return (
    <div className="card flex flex-col gap-4 border-t-2 border-t-accent">
      <div className="flex flex-wrap items-start gap-2">
        <div className="mr-auto min-w-0">
          <p className="eyebrow">{t('common.thisNode')}</p>
          <h2 className="text-xl font-bold break-words">{info.node_name}</h2>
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
      <div className="flex flex-col gap-2">
        <label className="field">
          {t('setup.joinCode')}
          <input className="input font-mono" data-focusable readOnly type={reveal ? 'text' : 'password'} value={info.join_code} />
        </label>
        <div className="flex justify-end gap-2">
          <button type="button" className="btn-secondary" data-focusable aria-pressed={reveal} onClick={() => setReveal(!reveal)}>{t(reveal ? 'action.hide' : 'action.reveal')}</button>
          <CopyButton text={info.join_code} />
        </div>
      </div>
    </div>
  )
}
