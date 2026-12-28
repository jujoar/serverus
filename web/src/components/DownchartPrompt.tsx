import { useEffect, useRef, useState } from 'react'
import ModalHeader from './ModalHeader'

export default function DownchartPrompt({ onAnswer }: { onAnswer: (choice: boolean | null, remember?: boolean) => void }) {
  const ref = useRef<HTMLDialogElement>(null)
  const primary = useRef<HTMLButtonElement>(null)
  const [remember, setRemember] = useState(false)
  // showModal gives the focus trap, Escape and backdrop natively.
  useEffect(() => {
    ref.current?.showModal()
    primary.current?.focus()
  }, [])

  return (
    <dialog ref={ref} onClose={() => onAnswer(null)} aria-labelledby="prompt-title" className="modal">
      <div className="flex flex-col gap-3">
        <ModalHeader id="prompt-title" title="Missing difficulties" onClose={() => ref.current?.close()} />
        <p>Generate missing 5-fret difficulties (Hard / Medium / Easy) after download?</p>
        <p className="text-sm text-muted">Guitar and Bass only. Authored difficulties are never changed.</p>
        <label className="flex min-h-12 items-center gap-3 rounded-md border border-line px-3 text-sm">
          <input type="checkbox" data-focusable className="size-5 accent-accent" checked={remember} onChange={(e) => setRemember(e.target.checked)} />
          Remember my choice
        </label>
        <button ref={primary} type="button" data-focusable className="btn-primary" onClick={() => onAnswer(true, remember)}>Download + Generate</button>
        <button type="button" data-focusable className="btn-secondary" onClick={() => onAnswer(false, remember)}>Download Original Only</button>
        <button type="button" data-focusable className="btn-ghost" onClick={() => ref.current?.close()}>Cancel</button>
      </div>
    </dialog>
  )
}
