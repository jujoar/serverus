import { useRef, useState } from 'react'
import { errorText } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import ModalHeader from '../../components/ModalHeader'
import { useModal } from '../../hooks/useModal'
import { t } from '../../i18n'

interface Props {
  title: string
  initial?: string
  confirmLabel: string
  onClose: () => void
  /** Throws to keep the dialog open with its reason. */
  onSave: (name: string) => Promise<unknown>
}

/** Asks for a setlist's name, to create or rename it. */
export default function NameDialog({ title, initial = '', confirmLabel, onClose, onSave }: Props) {
  const input = useRef<HTMLInputElement>(null)
  const ref = useModal(input)
  const [name, setName] = useState(initial)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function submit(e: React.FormEvent) {
    e.preventDefault()
    if (busy || !name.trim()) return
    setBusy(true)
    setError('')
    try {
      await onSave(name)
      ref.current?.close()
    } catch (failed) {
      setError(errorText(failed))
      setBusy(false)
    }
  }

  return (
    <dialog ref={ref} aria-modal="true" onClose={onClose} aria-labelledby="setlist-name-title" className="modal">
      <form className="flex flex-col gap-3" onSubmit={submit}>
        <ModalHeader id="setlist-name-title" title={title} onClose={() => ref.current?.close()} />
        <label className="field">
          {t('setlists.name')}
          <input ref={input} className="input" data-focusable maxLength={80} value={name} onChange={(e) => setName(e.target.value)} />
        </label>
        <ErrorBanner message={error} />
        <div className="grid grid-cols-2 gap-2">
          <button type="button" className="btn-secondary" data-focusable onClick={() => ref.current?.close()}>{t('action.cancel')}</button>
          <button type="submit" className="btn-primary" data-focusable aria-disabled={busy || !name.trim() || undefined}>{confirmLabel}</button>
        </div>
      </form>
    </dialog>
  )
}
