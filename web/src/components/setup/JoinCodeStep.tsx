import { useState } from 'react'
import type { SetupForm } from '../../hooks/useSetupForm'
import CopyButton from '../CopyButton'

export default function JoinCodeStep({ form }: { form: SetupForm }) {
  const [revealed, setRevealed] = useState(false)
  const code = form.result?.joinCode ?? ''
  return (
    <>
      <p className="text-muted">Other devices need it to join this network. Anyone who has it can join, so keep it private. Admins can see it again in the Network tab.</p>
      <p className={`notice font-mono break-all ${revealed ? 'select-all' : 'select-none'}`} aria-label={revealed ? undefined : 'Join Code hidden'}>
        {revealed ? code : '•'.repeat(32)}
      </p>
      <div className="grid grid-cols-2 gap-2">
        <button type="button" className="btn-secondary" data-focusable aria-pressed={revealed} onClick={() => setRevealed(!revealed)}>
          {revealed ? 'Hide' : 'Reveal'}
        </button>
        <CopyButton text={code} />
      </div>
    </>
  )
}
