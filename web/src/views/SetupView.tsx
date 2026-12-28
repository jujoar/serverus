import { useEffect, useRef, useState, type FormEvent } from 'react'
import { api } from '../api'
import Brand from '../components/Brand'
import ErrorBanner from '../components/ErrorBanner'
import StepIndicator from '../components/setup/StepIndicator'
import { setupSteps } from '../components/setup/steps'
import { waitForNode } from '../hooks/useNodeSetup'
import { useAction } from '../hooks/usePolled'
import { useSetupForm } from '../hooks/useSetupForm'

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

  let label = step.action ?? 'Next'
  if (saved) label = form.result?.joinCode ? "I've saved my Join Code — Continue" : 'Continue'

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-lg flex-col justify-center gap-4 p-4">
      <h1 className="flex flex-col items-center gap-2">
        <Brand large />
        <span className="eyebrow">Set up this device</span>
      </h1>
      <StepIndicator titles={steps.map((s) => s.title)} index={index} />
      <h2 ref={heading} tabIndex={-1} className="text-xl font-bold">
        <span className="sr-only">Step {index + 1} of {steps.length}: </span>
        {step.title}
      </h2>
      <form onSubmit={onSubmit} className="card flex flex-col gap-4">
        <step.Body form={form} finish={finish} restart={() => setIndex(0)} />
        <ErrorBanner message={error} onDismiss={dismiss} />
        <div className="flex gap-2">
          {index > 0 && !saved && (
            <button key="back" type="button" className="btn-secondary" data-focusable disabled={busy} onClick={back}>
              {step.waits ? 'Cancel' : 'Back'}
            </button>
          )}
          {!step.waits && (
            <button key="next" className="btn-primary flex-1" data-focusable disabled={busy}>{busy ? 'Working…' : label}</button>
          )}
        </div>
      </form>
    </main>
  )
}
