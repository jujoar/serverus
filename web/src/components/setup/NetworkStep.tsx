import type { SetupForm } from '../../hooks/useSetupForm'
import { t } from '../../i18n'
import SyncModeCards from '../SyncModeCards'
import LanPicker from './LanPicker'

const CHOICES = [
  { value: 'create', label: 'setup.create' },
  { value: 'join', label: 'setup.join' },
] as const

const METHODS = [
  { value: 'request', label: 'setup.requestLabel', hint: 'setup.requestHint' },
  { value: 'code', label: 'setup.codeLabel', hint: 'setup.codeHint' },
] as const

export default function NetworkStep({ form }: { form: SetupForm }) {
  const { node, choice } = form
  return (
    <>
      <div className="segmented grid-cols-2" role="group" aria-label={t('setup.type')}>
        {CHOICES.map((c) => (
          <button key={c.value} type="button" aria-pressed={choice === c.value} data-focusable className="seg" onClick={() => form.setChoice(c.value)}>
            {t(c.label)}
          </button>
        ))}
      </div>
      {choice === 'create' ? (
        <label className="field">
          {t('setup.networkName')}
          <input className="input" required maxLength={64} value={form.networkName} onChange={(e) => form.setNetworkName(e.target.value)} />
        </label>
      ) : (
        <>
          <div className="grid gap-2" role="group" aria-label={t('setup.howToJoin')}>
            {METHODS.map((m) => (
              <button key={m.value} type="button" data-focusable className="btn-toggle" aria-pressed={form.joinMethod === m.value} onClick={() => form.setJoinMethod(m.value)}>
                <strong className="block">{t(m.label)}</strong>
                <span className="block text-sm font-normal text-muted">{t(m.hint)}</span>
              </button>
            ))}
          </div>
          <LanPicker address={form.address} onPick={form.setAddress} />
          {form.joinMethod === 'code' && <label className="field">
            {t('setup.joinCode')}
            <input className="input font-mono" required autoComplete="off" spellCheck={false} placeholder="svrs1_…" value={form.joinCode} onChange={(e) => form.setJoinCode(e.target.value)} />
          </label>}
          <label className="field">
            {t(form.joinMethod === 'code' ? 'setup.peerAddress' : 'setup.networkAddress')}
            <input className="input" type="url" placeholder="http://my-pc.nord:8080" value={form.address} onChange={(e) => form.setAddress(e.target.value)} />
            <span className="font-normal text-muted">{t('setup.addressHint')}</span>
          </label>
        </>
      )}
      <label className="field">
        {t('setup.nodeName')}
        <input className="input" maxLength={64} placeholder={t('setup.nodeNamePlaceholder')} value={node.nodeName} onChange={(e) => node.setNodeName(e.target.value)} />
      </label>
      <SyncModeCards value={node.syncMode} onChange={node.setSyncMode} />
    </>
  )
}
