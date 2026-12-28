import { useEffect, useRef } from 'react'
import { useJoinStatus } from '../../hooks/useJoinStatus'
import ErrorBanner from '../ErrorBanner'
import type { StepProps } from './steps'

export default function WaitingStep({ form, finish, restart }: StepProps) {
  const { outcome, error } = useJoinStatus()
  const entering = useRef(false)

  useEffect(() => {
    if (outcome !== 'joined' || entering.current) return
    entering.current = true
    void finish()
  }, [outcome, finish])

  if (outcome === 'joined') return <p role="status">Approved. Joining the network…</p>

  if (outcome) {
    return (
      <div className="flex flex-col gap-2">
        <p role="alert" className="text-danger">
          {outcome === 'denied' ? 'The admin denied this request.' : 'This request expired before it was approved.'}
        </p>
        <button type="button" className="btn-primary" data-focusable onClick={restart}>Try again</button>
        <button type="button" className="btn-secondary" data-focusable onClick={() => { form.setJoinMethod('code'); restart() }}>
          Use a Join Code instead
        </button>
      </div>
    )
  }

  return (
    <>
      <p>Asked to join <strong>{form.pending?.network_name}</strong>.</p>
      <p className="text-center font-mono text-5xl font-bold tracking-wider">{form.pending?.verification_code}</p>
      <p className="text-muted">On the admin's device, open Network and approve only if it shows this same code.</p>
      <p role="status" className="text-sm text-muted">Waiting for approval…</p>
      <ErrorBanner message={error} />
    </>
  )
}
