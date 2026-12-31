import { useState } from 'react'
import type { SetupForm } from '../../hooks/useSetupForm'
import { t } from '../../i18n'
import CopyButton from '../CopyButton'

export default function JoinCodeStep({ form }: { form: SetupForm }) {
  const [revealed, setRevealed] = useState(false)
  const code = form.result?.joinCode ?? ''
  return (
    <>
      <p className="text-muted">{t('joinCodeStep.hint')}</p>
      <p className={`lcd text-center break-all ${revealed ? 'select-all' : 'select-none'}`} aria-label={revealed ? undefined : t('joinCodeStep.hidden')}>
        {revealed ? code : '•'.repeat(32)}
      </p>
      <div className="grid grid-cols-2 gap-2">
        <button type="button" className="btn-secondary" data-focusable aria-pressed={revealed} onClick={() => setRevealed(!revealed)}>
          {t(revealed ? 'action.hide' : 'action.reveal')}
        </button>
        <CopyButton text={code} />
      </div>
    </>
  )
}
