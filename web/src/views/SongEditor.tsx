import { useRef, type FormEvent } from 'react'
import ErrorBanner from '../components/ErrorBanner'
import ModalHeader from '../components/ModalHeader'
import { useModal } from '../hooks/useModal'
import { fieldLabel, INI_FIELDS, NUMBERS, useSongIni, type Field } from '../hooks/useSongIni'
import { t } from '../i18n'

interface Props {
  songId: number
  title: string
  onClose: () => void
  onSaved: () => void
}

/** Edits the song.ini of a song and moves its folder. */
export default function SongEditor({ songId, title, onClose, onSaved }: Props) {
  const ref = useModal()
  const form = useRef<HTMLFormElement>(null)
  const editor = useSongIni(songId, onSaved)
  const { ini, values, wrong, busy } = editor
  const locked = !ini?.editable

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (locked) return
    const invalid = await editor.save()
    if (invalid) form.current?.querySelector<HTMLElement>(`[name="${invalid}"]`)?.focus()
  }

  function input(field: Field, label: string, wide: boolean, hint?: string) {
    const problem = wrong[field]
    const described = [problem && `edit-${field}-error`, hint && `edit-${field}-hint`].filter(Boolean).join(' ')
    const shared = {
      name: field, value: values![field], readOnly: locked, className: `input ${problem ? 'border-danger' : ''}`, 'data-focusable': true,
      'aria-invalid': !!problem, 'aria-describedby': described || undefined,
    }
    const lowest = field === 'folder' ? undefined : NUMBERS[field]
    return (
      <label key={field} className={`field min-w-0 ${wide ? 'sm:col-span-2' : ''}`}>
        {label}
        {field === 'loading_phrase' ? (
          <textarea {...shared} rows={2} className={`${shared.className} py-2`} onChange={(e) => editor.change(field, e.target.value.replace(/[\r\n]+/g, ' '))} />
        ) : (
          // Not type="number", which drops what it cannot read before it can be explained.
          <input {...shared} type="text" inputMode={lowest === 0 ? 'numeric' : undefined} onChange={(e) => editor.change(field, e.target.value)} />
        )}
        {problem && <span id={`edit-${field}-error`} className="font-normal text-danger">{t(problem, { field: label })}</span>}
        {hint && <span id={`edit-${field}-hint`} className="font-normal text-muted">{hint}</span>}
      </label>
    )
  }

  return (
    <dialog ref={ref} aria-modal="true" onClose={onClose} aria-labelledby="edit-title" className="modal editor-modal">
      <div className="flex flex-col gap-3">
        <ModalHeader id="edit-title" title={t('edit.title')} onClose={() => ref.current?.close()} />
        <p className="-mt-2 break-words text-muted">{title}</p>
        <ErrorBanner message={editor.error} />
        {!values && !editor.error && <p className="text-muted">{t('edit.reading')}</p>}
        {ini?.reason === 'sng' && <p className="notice">{t('edit.sng')}</p>}
        {ini?.reason === 'read_only' && <p className="notice">{t('downchart.readOnly')}</p>}
        <form ref={form} noValidate className="flex flex-col gap-3" onSubmit={(e) => void submit(e)}>
          {values && (
            <div className="grid gap-3 sm:grid-cols-2">
              {INI_FIELDS.map((field) => input(field, t(fieldLabel(field)), field === 'name' || field === 'artist' || field === 'loading_phrase'))}
              {ini!.file_type === 'folder' && input('folder', t('edit.folder'), true, t('edit.folderHint'))}
            </div>
          )}
          {/* Always there: a live region that appears with its text may go unread. */}
          <p role="status" className={editor.notice ? 'break-words text-success' : 'sr-only'}>{editor.notice}</p>
          <div className="flex gap-2">
            <button type="button" data-focusable className="btn-secondary flex-1" onClick={() => ref.current?.close()}>{t('action.close')}</button>
            {!locked && (
              // aria-disabled rather than disabled, which would drop the focus.
              <button type="submit" data-focusable className="btn-primary flex-1" aria-disabled={busy || undefined}>
                {t(busy ? 'common.saving' : 'action.save')}
              </button>
            )}
          </div>
        </form>
      </div>
    </dialog>
  )
}
