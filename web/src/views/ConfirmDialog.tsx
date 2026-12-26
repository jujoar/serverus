import { useEffect, useRef } from 'react'

interface Props {
  title: string
  message: string
  busy: boolean
  onCancel: () => void
  onConfirm: () => void
}

export default function ConfirmDialog({ title, message, busy, onCancel, onConfirm }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  // showModal gives the focus trap, Escape and backdrop natively.
  useEffect(() => ref.current?.showModal(), [])

  return (
    <dialog ref={ref} onClose={onCancel} className="card m-auto w-[min(24rem,90vw)] text-zinc-100 backdrop:bg-black/70">
      <h2 className="text-lg font-semibold">{title}</h2>
      <p className="my-3 break-words text-zinc-300">{message}</p>
      <div className="flex justify-end gap-2">
        <button className="btn-secondary" autoFocus onClick={onCancel}>Cancel</button>
        <button className="btn-danger" disabled={busy} onClick={onConfirm}>Delete</button>
      </div>
    </dialog>
  )
}
