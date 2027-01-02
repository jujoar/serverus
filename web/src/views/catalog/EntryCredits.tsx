import type { CatalogEntry } from '../../api'
import { t } from '../../i18n'

/** Whose work an entry is, in the sheet's own words. */
export default function EntryCredits({ entry }: { entry: CatalogEntry }) {
  const facts: [string, string | undefined][] = [
    [t('catalog.sheet'), `${entry.sheet} · ${entry.tab}`],
    [t(entry.kind === 'timecode' ? 'catalog.syncCredit' : 'catalog.credit'), entry.credit],
    [t('catalog.forCharter'), entry.kind === 'timecode' ? entry.charter : undefined],
    [t('catalog.notes'), entry.notes],
  ]
  return (
    <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-1 text-sm" data-credits>
      {facts.filter(([, value]) => value).map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="text-muted">{label}</dt>
          <dd className="break-words">{value}</dd>
        </div>
      ))}
    </dl>
  )
}
