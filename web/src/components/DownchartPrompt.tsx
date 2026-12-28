import { useEffect, useRef, useState } from 'react'

export default function DownchartPrompt({ onAnswer }: { onAnswer: (choice: boolean | null, remember?: boolean) => void }) {
  const ref = useRef<HTMLDialogElement>(null)
  const [remember, setRemember] = useState(false)
  // showModal gives the focus trap, Escape and backdrop natively.
  useEffect(() => ref.current?.showModal(), [])

  return (
    <dialog ref={ref} onClose={() => onAnswer(null)} aria-label="Missing difficulties" className="card m-auto w-[min(26rem,94vw)] text-fg backdrop:bg-page/80">
      <div className="flex flex-col gap-3">
        <p>Generate missing 5-fret difficulties (Hard / Medium / Easy) after download?</p>
        <p className="text-sm text-muted">Guitar and Bass only. Authored difficulties are never changed.</p>
        <label className="flex min-h-12 items-center gap-2 text-sm">
          <input type="checkbox" data-focusable className="size-5 accent-accent" checked={remember} onChange={(e) => setRemember(e.target.checked)} />
          Remember my choice
        </label>
        <button type="button" data-focusable autoFocus className="btn-primary" onClick={() => onAnswer(true, remember)}>Download + Generate</button>
        <button type="button" data-focusable className="btn-secondary" onClick={() => onAnswer(false, remember)}>Download Original Only</button>
        <button type="button" data-focusable className="btn-secondary" onClick={() => ref.current?.close()}>Cancel</button>
      </div>
    </dialog>
  )
}
