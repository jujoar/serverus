import { useRef } from 'react'
import Icon from '../components/Icon'
import { useModal } from '../hooks/useModal'
import { t } from '../i18n'

interface Props {
  title: string
  message: string
  busy: boolean
  confirmLabel?: string
  tone?: 'destroy' | 'primary' // primary: it changes things but deletes nothing
  onCancel: () => void
  onConfirm: () => void
}

/** Confirms a destructive action; Cancel holds the initial focus. */
export default function ConfirmDialog({ title, message, busy, confirmLabel = t('action.delete'), tone = 'destroy', onCancel, onConfirm }: Props) {
  const cancel = useRef<HTMLButtonElement>(null)
  const ref = useModal(cancel)

  return (
    <dialog ref={ref} aria-modal="true" onClose={onCancel} aria-labelledby="confirm-title" aria-describedby="confirm-message" className="modal">
      <div className="flex gap-3">
        <span className={`grid size-10 shrink-0 place-items-center rounded-full ${tone === 'destroy' ? 'bg-danger-bg text-danger' : 'bg-surface-hover text-warning'}`}>
          <Icon name="warning" />
        </span>
        <div className="min-w-0">
          <h2 id="confirm-title" className="text-lg font-bold break-words">{title}</h2>
          <p id="confirm-message" className="mt-1 break-words text-muted">{message}</p>
        </div>
      </div>
      <div className="mt-5 grid grid-cols-2 gap-2">
        <button ref={cancel} className="btn-secondary" data-focusable onClick={onCancel}>{t('action.cancel')}</button>
        <button className={tone === 'destroy' ? 'btn-destroy' : 'btn-primary'} data-focusable disabled={busy} onClick={onConfirm}>{confirmLabel}</button>
      </div>
    </dialog>
  )
}
