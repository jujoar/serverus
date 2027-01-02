import type { Download } from '../api'
import { t } from '../i18n'

/** What a catalog job is for, and what it did. */
export default function CatalogDownload({ job }: { job: NonNullable<Download['catalog']> }) {
  const counts = [
    ['catalog.result.added', job.added],
    ['catalog.result.present', job.present],
    ['catalog.result.skipped', job.skipped],
    ['catalog.result.unmatched', job.unmatched],
    ['catalog.result.failed', job.failed],
  ] as const
  return (
    <div className="flex flex-col gap-1 text-sm" data-catalog-result>
      <p><span className="badge">{t(`catalog.job.${job.target}`)}</span></p>
      {counts.map(([key, count]) => !!count && <p key={key}>{t(key, { count })}</p>)}
      {job.detail && <p className="border-l-2 border-line-strong pl-2 break-words text-muted">{t('catalog.result.detail', { detail: job.detail })}</p>}
    </div>
  )
}
