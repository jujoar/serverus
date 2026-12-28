import { useEffect, useRef } from 'react'

interface Props {
  title: string
  message: string
  busy: boolean
  confirmLabel?: string
  onCancel: () => void
  onConfirm: () => void
}

export default function ConfirmDialog({ title, message, busy, confirmLabel = 'Delete', onCancel, onConfirm }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  // showModal gives the focus trap, Escape and backdrop natively.
  useEffect(() => ref.current?.showModal(), [])

  return (
    <dialog ref={ref} onClose={onCancel} className="card m-auto w-[min(24rem,90vw)] text-fg backdrop:bg-page/80">
      <h2 className="text-lg font-semibold">{title}</h2>
      <p className="my-3 break-words text-muted">{message}</p>
      <div className="flex justify-end gap-2">
        <button className="btn-secondary" autoFocus onClick={onCancel}>Cancel</button>
        <button className="btn-danger" disabled={busy} onClick={onConfirm}>{confirmLabel}</button>
      </div>
    </dialog>
  )
}
