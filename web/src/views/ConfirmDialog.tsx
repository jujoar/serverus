import { useEffect, useRef } from 'react'
import Icon from '../components/Icon'

interface Props {
  title: string
  message: string
  busy: boolean
  confirmLabel?: string
  onCancel: () => void
  onConfirm: () => void
}

/** Confirms a destructive action; Cancel holds the initial focus. */
export default function ConfirmDialog({ title, message, busy, confirmLabel = 'Delete', onCancel, onConfirm }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  const cancel = useRef<HTMLButtonElement>(null)
  // showModal gives the focus trap, Escape and backdrop natively.
  useEffect(() => {
    ref.current?.showModal()
    cancel.current?.focus()
  }, [])

  return (
    <dialog ref={ref} onClose={onCancel} aria-labelledby="confirm-title" aria-describedby="confirm-message" className="modal">
      <div className="flex gap-3">
        <span className="grid size-10 shrink-0 place-items-center rounded-full bg-danger-bg text-danger">
          <Icon name="warning" />
        </span>
        <div className="min-w-0">
          <h2 id="confirm-title" className="text-lg font-bold break-words">{title}</h2>
          <p id="confirm-message" className="mt-1 break-words text-muted">{message}</p>
        </div>
      </div>
      <div className="mt-5 grid grid-cols-2 gap-2">
        <button ref={cancel} className="btn-secondary" data-focusable onClick={onCancel}>Cancel</button>
        <button className="btn-destroy" data-focusable disabled={busy} onClick={onConfirm}>{confirmLabel}</button>
      </div>
    </dialog>
  )
}
