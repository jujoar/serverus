import { useEffect, useRef } from 'react'
import { useJoinStatus } from '../../hooks/useJoinStatus'
import { t, tNode } from '../../i18n'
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

  if (outcome === 'joined') return <p role="status">{t('waiting.joining')}</p>

  if (outcome) {
    return (
      <div className="flex flex-col gap-2">
        <p role="alert" className="text-danger">
          {t(outcome === 'denied' ? 'waiting.denied' : 'waiting.expired')}
        </p>
        <button type="button" className="btn-primary" data-focusable onClick={restart}>{t('waiting.tryAgain')}</button>
        <button type="button" className="btn-secondary" data-focusable onClick={() => { form.setJoinMethod('code'); restart() }}>
          {t('waiting.useCode')}
        </button>
      </div>
    )
  }

  return (
    <>
      <p>{tNode('waiting.asked', { name: <strong>{form.pending?.network_name}</strong> })}</p>
      <div className="lcd py-4 text-center">
        <p className="eyebrow">{t('waiting.pairingCode')}</p>
        <p className="text-[clamp(2rem,11vw,3.25rem)] leading-tight font-bold tracking-[0.12em] break-all text-accent">{form.pending?.verification_code}</p>
      </div>
      <p className="text-muted">{t('waiting.instructions')}</p>
      <p role="status" className="text-sm text-muted">{t('waiting.status')}</p>
      <ErrorBanner message={error} />
    </>
  )
}
