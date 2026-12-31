import { useEffect, useRef, useState } from 'react'
import { codeText } from '../../api'
import { leaveLayer } from '../../hooks/gamepadActions'
import { clearImports, isFinished, useImports, type ImportItem } from '../../hooks/imports'
import { t } from '../../i18n'

const TONES: Partial<Record<ImportItem['state'], string>> = { imported: 'text-success', duplicate: 'text-warning', failed: 'text-danger' }

const reason = (item: ImportItem) => (item.code ? codeText(item.code) : undefined) ?? item.message ?? t('code.import_failed')

function status(item: ImportItem) {
  if (item.state === 'failed') return reason(item)
  if (item.state === 'uploading') return t('import.uploading', { percent: item.percent })
  if (item.state === 'imported' && (item.songs ?? 0) > 1) return t('import.importedMany', { count: item.songs! })
  return t(`import.${item.state}`)
}

/** Each file being imported, its progress and how it ended. */
export default function ImportToasts() {
  const { items, noPicker } = useImports()
  // What to read out: the files that have just ended, not each tick of the others.
  const [ended, setEnded] = useState<ImportItem[]>([])
  const said = useRef(new Set<number>())

  useEffect(() => {
    const news = items.filter((i) => isFinished(i) && !said.current.has(i.id))
    news.forEach((i) => said.current.add(i.id))
    if (news.length) setEnded(news)
  }, [items])

  const shown = items.length > 0 || noPicker
  return (
    <>
      <p role="status" className="sr-only">
        {noPicker && t('import.needsPointer')}
        {ended.map((i) => t(`import.said.${i.state as 'imported' | 'duplicate' | 'failed'}`, { name: i.name, reason: reason(i) })).join(' ')}
      </p>
      {shown && (
        <div data-toasts role="region" aria-label={t('import.title')} className="toasts card fixed z-30 flex flex-col gap-2 p-3 shadow-2xl shadow-overlay-shadow">
          <div className="flex items-center justify-between gap-2">
            <h2 className="eyebrow">{t('import.title')}</h2>
            {(noPicker || items.some(isFinished)) && (
              <button type="button" className="btn-ghost px-3" data-focusable onClick={() => { leaveLayer(); clearImports() }}>{t('action.dismiss')}</button>
            )}
          </div>
          {noPicker && <p className="text-sm text-warning">{t('import.needsPointer')}</p>}
          <ul className="flex max-h-[35dvh] flex-col gap-2 overflow-y-auto">
            {items.map((item) => (
              // A stop for the D-pad, to scroll to a file further down.
              <li key={item.id} data-row tabIndex={-1} className="flex flex-col gap-1 rounded-md border border-line bg-page p-2 text-sm">
                <p className="font-semibold break-all">{item.name}</p>
                <p className={`break-words ${TONES[item.state] ?? 'text-muted'}`}>{status(item)}</p>
                {(item.state === 'uploading' || item.state === 'adding') && (
                  <progress className="meter" max={100} value={item.state === 'uploading' ? item.percent : undefined} aria-label={t('import.progressOf', { name: item.name })} />
                )}
              </li>
            ))}
          </ul>
        </div>
      )}
    </>
  )
}
