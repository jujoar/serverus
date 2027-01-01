import { useState } from 'react'
import CopyButton from '../../components/CopyButton'
import { t } from '../../i18n'

/** What another device needs to join this network. */
export default function JoinCodeCard({ code, network }: { code: string; network: string }) {
  const [reveal, setReveal] = useState(false)

  return (
    <div className="card flex flex-col gap-2">
      <p className="font-mono text-xs break-words text-muted">{t('node.network', { name: network })}</p>
      <label className="field">
        {t('setup.joinCode')}
        <input className="input font-mono" data-focusable readOnly type={reveal ? 'text' : 'password'} value={code} />
      </label>
      <div className="flex justify-end gap-2">
        <button type="button" className="btn-secondary" data-focusable aria-pressed={reveal} onClick={() => setReveal(!reveal)}>{t(reveal ? 'action.hide' : 'action.reveal')}</button>
        <CopyButton text={code} />
      </div>
    </div>
  )
}
