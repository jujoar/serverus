import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { api, errorText, type CatalogSheet } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import { t } from '../../i18n'
import ConfirmDialog from '../ConfirmDialog'

/** Other public sheets for the visuals catalog, beside the built-in ones. */
export default function CatalogSheets() {
  const [sheets, setSheets] = useState<CatalogSheet[]>([])
  const [url, setUrl] = useState('')
  const [error, setError] = useState('')
  // A function, so that the message follows a language change.
  const [notice, setNotice] = useState<{ text: () => string }>()
  const [busy, setBusy] = useState(false)
  const [doomed, setDoomed] = useState<CatalogSheet>()

  const load = useCallback(async () => {
    try {
      const page = await api.catalog({ view: 'links', q: '', owned: false, target: '', page: 1 })
      setSheets(page.sheets.filter((sheet) => !sheet.builtin))
    } catch (e) {
      setError(errorText(e))
    }
  }, [])
  useEffect(() => void load(), [load])

  async function change(action: () => Promise<() => string>) {
    if (busy) return
    setBusy(true)
    setError('')
    setNotice(undefined)
    try {
      setNotice({ text: await action() })
    } catch (e) {
      setError(errorText(e))
    }
    await load()
    setBusy(false)
  }

  function add(e: FormEvent) {
    e.preventDefault()
    const address = url.trim()
    if (!address) return
    void change(async () => {
      const sheet = await api.addSheet(address)
      setUrl('')
      return () => t('catalog.added', { name: sheet.name, count: sheet.items })
    })
  }

  function remove(sheet: CatalogSheet) {
    setDoomed(undefined)
    void change(async () => {
      await api.removeSheet(sheet.id)
      return () => t('catalog.removed')
    })
  }

  return (
    <div className="card flex flex-col gap-3" data-catalog-sheets>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('catalog.extraSheets')}</h3>
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      <p className="text-sm text-muted">{t('catalog.extraHint')}</p>
      <ErrorBanner message={error} onDismiss={() => setError('')} />
      {sheets.length > 0 && (
        <ul className="flex flex-col gap-2">
          {sheets.map((sheet) => (
            <li key={sheet.id} className="flex flex-wrap items-center gap-2 rounded-md border border-line p-2" data-row data-sheet={sheet.id}>
              <p className="mr-auto min-w-0 text-sm break-words">
                <span className="font-semibold">{sheet.name}</span> · <span className="text-muted">{t('catalog.entries', { count: sheet.items })}</span>
              </p>
              <button type="button" className="btn-secondary min-h-11 px-3 text-sm text-danger" data-focusable data-quick-delete aria-haspopup="dialog" aria-label={t('action.removeNamed', { name: sheet.name })} aria-disabled={busy || undefined} onClick={() => !busy && setDoomed(sheet)}>{t('action.remove')}</button>
            </li>
          ))}
        </ul>
      )}
      <form className="flex flex-wrap items-end gap-2" onSubmit={add}>
        <label className="field min-w-0 flex-1 basis-56">
          {t('catalog.url')}
          <input className="input font-mono" data-focusable spellCheck={false} inputMode="url" placeholder="docs.google.com/spreadsheets/d/…" value={url} onChange={(e) => setUrl(e.target.value)} />
        </label>
        <button type="submit" className="btn-secondary" data-focusable data-add-sheet aria-disabled={busy || undefined}>{t('catalog.add')}</button>
      </form>
      <p role="status" className={busy || notice ? 'text-sm text-muted' : 'sr-only'}>{busy ? t('catalog.reading') : notice?.text()}</p>
      {doomed && (
        <ConfirmDialog
          title={t('catalog.removeTitle')} message={t('catalog.removeMessage', { name: doomed.name })} confirmLabel={t('action.remove')}
          busy={busy} onCancel={() => setDoomed(undefined)} onConfirm={() => remove(doomed)}
        />
      )}
    </div>
  )
}
