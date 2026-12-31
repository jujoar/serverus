import { useEffect, useRef, useState, type FormEvent } from 'react'
import { api } from '../api'
import Brand from '../components/Brand'
import ErrorBanner from '../components/ErrorBanner'
import StepIndicator from '../components/setup/StepIndicator'
import { setupSteps } from '../components/setup/steps'
import { waitForNode } from '../hooks/useNodeSetup'
import { useAction } from '../hooks/usePolled'
import { useSetupForm } from '../hooks/useSetupForm'
import { t } from '../i18n'

export default function SetupView({ onDone }: { onDone: () => Promise<void> }) {
  const form = useSetupForm()
  const [index, setIndex] = useState(0)
  const { busy, error, run, dismiss } = useAction()
  const heading = useRef<HTMLHeadingElement>(null)
  const shown = useRef(0)
  const steps = setupSteps(form)
  const step = steps[index]
  const saved = form.result !== undefined

  // The button that was pressed may be gone; start the new step from its title.
  useEffect(() => {
    if (shown.current !== index) heading.current?.focus()
    shown.current = index
  }, [index])

  async function finish() {
    await waitForNode()
    await onDone()
  }

  async function advance() {
    if (saved) return finish()
    if (step.waits) return
    const problem = step.validate?.(form)
    if (problem) throw new Error(problem)
    if (!step.submit) return setIndex(index + 1)
    try {
      const result = await step.submit(form)
      if (!result) return setIndex(index + 1)
      form.setResult(result)
      if (result.peerReached) await finish()
      else if (index + 1 < steps.length) setIndex(index + 1)
    } catch (e) {
      const at = steps.findIndex((s) => e instanceof Error && s.rejects?.test(e.message))
      if (at >= 0) setIndex(at)
      throw e
    }
  }

  function back() {
    dismiss()
    if (step.waits) void api.cancelRequestJoin().catch(() => {}) // it also expires by itself
    setIndex(index - 1)
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    void run(advance)
  }

  let label = t(step.action ?? 'setup.next')
  if (saved) label = t(form.result?.joinCode ? 'setup.savedContinue' : 'setup.continue')

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-lg flex-col justify-center gap-4 p-4">
      <h1 className="flex flex-col items-center gap-2">
        <Brand large />
        <span className="eyebrow">{t('setup.subtitle')}</span>
      </h1>
      <StepIndicator titles={steps.map((s) => t(s.title))} index={index} />
      <h2 ref={heading} tabIndex={-1} className="text-xl font-bold">
        <span className="sr-only">{t('setup.stepOf', { step: index + 1, total: steps.length })}: </span>
        {t(step.title)}
      </h2>
      <form onSubmit={onSubmit} className="card flex flex-col gap-4">
        <step.Body form={form} finish={finish} restart={() => setIndex(0)} />
        <ErrorBanner message={error} onDismiss={dismiss} />
        <div className="flex gap-2">
          {index > 0 && !saved && (
            <button key="back" type="button" className="btn-secondary" data-focusable disabled={busy} onClick={back}>
              {t(step.waits ? 'action.cancel' : 'action.back')}
            </button>
          )}
          {!step.waits && (
            <button key="next" className="btn-primary flex-1" data-focusable disabled={busy}>{busy ? t('setup.working') : label}</button>
          )}
        </div>
      </form>
    </main>
  )
}
