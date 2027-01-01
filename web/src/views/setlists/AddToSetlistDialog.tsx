import { useEffect, useRef, useState } from 'react'
import { api, errorText, type Setlist, type SetlistSummary, type Song } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import ModalHeader from '../../components/ModalHeader'
import { useModal } from '../../hooks/useModal'
import { t } from '../../i18n'

/** Puts one library song into a setlist, an existing one or a new one. */
export default function AddToSetlistDialog({ song, onClose }: { song: Song; onClose: () => void }) {
  const ref = useModal()
  const done = useRef<HTMLButtonElement>(null)
  const [lists, setLists] = useState<SetlistSummary[]>()
  const [name, setName] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [added, setAdded] = useState('') // the setlist it went into

  useEffect(() => {
    api.setlists().then((s) => setLists(s.setlists), (e) => setError(errorText(e)))
  }, [])
  useEffect(() => {
    if (added) done.current?.focus()
  }, [added])

  async function add(to: () => Promise<{ id: string }>) {
    if (busy) return
    setBusy(true)
    setError('')
    try {
      const { id } = await to()
      const result: Setlist = await api.addToSetlist(id, song.id)
      setAdded(result.name)
    } catch (e) {
      setError(errorText(e))
      // A new setlist may have been made even so.
      api.setlists().then((s) => setLists(s.setlists), () => {})
    } finally {
      setBusy(false)
    }
  }

  return (
    <dialog ref={ref} aria-modal="true" onClose={onClose} aria-labelledby="add-setlist-title" className="modal">
      <div className="flex flex-col gap-3">
        <ModalHeader id="add-setlist-title" title={t('setlists.add')} onClose={() => ref.current?.close()} />
        <p className="-mt-1 break-words text-muted">{song.title}</p>
        <ErrorBanner message={error} />
        <p role="status" className={added ? 'break-words text-success' : 'sr-only'}>{added ? t('setlists.added', { title: song.title, name: added }) : ''}</p>
        {added ? (
          <button ref={done} type="button" className="btn-primary" data-focusable onClick={() => ref.current?.close()}>{t('action.done')}</button>
        ) : (
          <>
            {!lists && !error && <p>{t('common.loading')}</p>}
            {!!lists?.length && (
              <ul className="flex max-h-[40dvh] flex-col gap-2 overflow-y-auto p-1" aria-label={t('tabs.Setlists')}>
                {lists.map((list) => (
                  <li key={list.id}>
                    <button type="button" className="btn-secondary w-full justify-between gap-3 text-left" data-focusable aria-label={t('setlists.addToNamed', { name: list.name })} aria-disabled={busy || undefined} onClick={() => void add(async () => list)}>
                      <span className="min-w-0 break-words">{list.name}</span>
                      <span className="shrink-0 text-sm font-normal text-muted">{t('setlists.count', { count: list.count })}</span>
                    </button>
                  </li>
                ))}
              </ul>
            )}
            <form className="flex flex-col gap-2" onSubmit={(e) => { e.preventDefault(); if (name.trim()) void add(() => api.createSetlist(name)) }}>
              <label className="field">
                {t('setlists.newName')}
                <input className="input" data-focusable maxLength={80} value={name} onChange={(e) => setName(e.target.value)} />
              </label>
              <button type="submit" className="btn-primary" data-focusable aria-disabled={busy || !name.trim() || undefined}>{t('setlists.createAndAdd')}</button>
            </form>
          </>
        )}
      </div>
    </dialog>
  )
}
