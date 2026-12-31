import { useState, type FormEvent } from 'react'
import { api, errorText } from '../api'
import { useModal } from '../hooks/useModal'
import { t } from '../i18n'
import ErrorBanner from './ErrorBanner'
import ModalHeader from './ModalHeader'

const FIELDS = [
  ['current', 'password.current', 'current-password'],
  ['next', 'password.new', 'new-password'],
  ['confirm', 'password.confirm', 'new-password'],
] as const

export default function PasswordDialog({ username, onClose }: { username: string; onClose: () => void }) {
  const ref = useModal()
  const [values, setValues] = useState({ current: '', next: '', confirm: '' })
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [done, setDone] = useState(false)

  const short = values.next !== '' && values.next.length < 8
  const mismatch = values.confirm !== '' && values.confirm !== values.next

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (short || mismatch) return
    setBusy(true)
    setError('')
    try {
      await api.changePassword(values.current, values.next)
      setDone(true)
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <dialog ref={ref} className="modal" aria-modal="true" aria-labelledby="password-title" onClose={onClose}>
      <form onSubmit={submit} className="flex flex-col gap-3">
        <ModalHeader id="password-title" title={t('account.changePassword')} onClose={() => ref.current?.close()} />
        {done ? (
          <>
            <p role="status" className="text-success">{t('password.changed')}</p>
            <button type="button" className="btn-primary" data-focusable autoFocus onClick={() => ref.current?.close()}>{t('action.done')}</button>
          </>
        ) : (
          <>
            <ErrorBanner message={error} />
            <input hidden readOnly autoComplete="username" value={username} />
            {FIELDS.map(([id, label, autoComplete]) => (
              <label key={id} className="field">
                {t(label)}
                <input className="input" data-focusable type="password" required maxLength={128} autoComplete={autoComplete} value={values[id]} onChange={(e) => setValues({ ...values, [id]: e.target.value })} />
              </label>
            ))}
            {short && <p className="text-sm text-warning">{t('password.short')}</p>}
            {mismatch && <p className="text-sm text-warning">{t('password.mismatch')}</p>}
            <div className="grid grid-cols-2 gap-2">
              <button type="button" className="btn-secondary" data-focusable onClick={() => ref.current?.close()}>{t('action.cancel')}</button>
              <button className="btn-primary" data-focusable disabled={busy || short || mismatch}>{t(busy ? 'common.saving' : 'action.save')}</button>
            </div>
          </>
        )}
      </form>
    </dialog>
  )
}
