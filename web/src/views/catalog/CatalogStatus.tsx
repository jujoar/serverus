import { useEffect } from 'react'
import { codeText } from '../../api'
import type { Catalog } from '../../hooks/useCatalog'
import { formatDate, t } from '../../i18n'

// The built-in sheets are read by themselves once, when an admin first looks.
let asked = false

/** When the catalog was last read, what it holds, and reading it again. */
export default function CatalogStatus({ catalog, isAdmin }: { catalog: Catalog; isAdmin: boolean }) {
  const { data, busy, reading, failed, refresh } = catalog

  useEffect(() => {
    if (!isAdmin || !data?.unread || asked) return
    asked = true
    void refresh()
  }, [isAdmin, data?.unread])

  if (!data) return null
  return (
    <div className="flex flex-col gap-2" data-catalog-status>
      <div className="flex flex-wrap items-center gap-2">
        <p className="mr-auto text-sm text-muted">
          {data.updated_at
            ? `${t('catalog.updated', { time: formatDate(data.updated_at) })} · ${t('catalog.entries', { count: data.videos + data.links })}`
            : t('catalog.notRead')}
        </p>
        {isAdmin && (
          <button type="button" className="btn-secondary min-h-11 px-3 text-sm" data-focusable data-refresh-catalog aria-disabled={busy || undefined} onClick={() => void refresh()}>
            {t('catalog.refresh')}
          </button>
        )}
      </div>
      <p role="status" className={reading ? 'text-sm text-muted' : 'sr-only'}>{reading && t('catalog.reading')}</p>
      {failed.length > 0 && (
        <div role="alert" className="notice flex flex-col gap-1 text-sm">
          {failed.map(({ name, code }) => (
            <p key={name} className="break-words">{t('catalog.notRefreshed', { name, reason: codeText(code) ?? t('code.catalog_fetch') })}</p>
          ))}
        </div>
      )}
    </div>
  )
}
