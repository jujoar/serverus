import { useEffect, useRef, useState, type FormEvent } from 'react'
import ErrorBanner from '../components/ErrorBanner'
import { SETUP_STEPS } from '../components/setup/steps'
import { waitForNode } from '../hooks/useNodeSetup'
import { useAction } from '../hooks/usePolled'
import { useSetupForm } from '../hooks/useSetupForm'

export default function SetupView({ onDone }: { onDone: () => Promise<void> }) {
  const form = useSetupForm()
  const [index, setIndex] = useState(0)
  const { busy, error, run, dismiss } = useAction()
  const heading = useRef<HTMLHeadingElement>(null)
  const shown = useRef(0)
  const steps = SETUP_STEPS[form.choice]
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
    const problem = step.validate?.(form)
    if (problem) throw new Error(problem)
    if (!step.submit) return setIndex(index + 1)
    try {
      const result = await step.submit(form)
      form.setResult(result)
      if (result.peerReached) await finish()
      else if (index + 1 < steps.length) setIndex(index + 1)
    } catch (e) {
      const at = steps.findIndex((s) => e instanceof Error && s.rejects?.test(e.message))
      if (at >= 0) setIndex(at)
      throw e
    }
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    void run(advance)
  }

  let label = step.action ?? 'Next'
  if (saved) label = form.result?.joinCode ? "I've saved my Join Code — Continue" : 'Continue'

  return (
    <main className="mx-auto max-w-md p-4">
      <h1 className="mb-3 text-2xl font-bold">Set up Serverus</h1>
      <h2 ref={heading} tabIndex={-1} className="mb-2 text-muted">
        Step {index + 1} of {steps.length} — <span className="font-semibold text-fg">{step.title}</span>
      </h2>
      <progress className="meter mb-4" max={steps.length} value={index + 1} aria-hidden />
      <form onSubmit={onSubmit} className="card flex flex-col gap-4">
        <step.Body form={form} />
        <ErrorBanner message={error} onDismiss={dismiss} />
        <div className="flex gap-2">
          {index > 0 && !saved && (
            <button key="back" type="button" className="btn-secondary" disabled={busy} onClick={() => { dismiss(); setIndex(index - 1) }}>
              Back
            </button>
          )}
          <button key="next" className="btn-primary flex-1" disabled={busy}>{busy ? 'Working…' : label}</button>
        </div>
      </form>
    </main>
  )
}
