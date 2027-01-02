import type { CatalogEntry, CatalogHost, CatalogTarget, Download } from '../../api'
import CopyButton from '../../components/CopyButton'
import { isActive } from '../../hooks/useDownloads'
import { t } from '../../i18n'
import EntryCredits from './EntryCredits'
import JobStatus from './JobStatus'

interface Props {
  entry: CatalogEntry
  job?: Download // its latest download
  isAdmin: boolean
  writable: boolean
  busy: boolean
  onDownload: (entry: CatalogEntry, target: CatalogTarget) => void
  onImport: (url: string) => void
}

const TARGETS: CatalogTarget[] = ['highway', 'background', 'pack']

// What Serverus can download a link as. A video site only gives backgrounds: one
// video is no pack and no highway.
function possibleTargets({ host, target }: CatalogEntry) {
  const possible = ['direct', 'drive', 'folder', 'mega'].includes(host) ? TARGETS : host === 'youtube' ? (['background'] as const) : []
  return possible.filter((id) => !target || id === target)
}

const GOOD = 'border-success/50 text-success'
const HOST_TONES: Record<CatalogHost, string> = {
  direct: GOOD, drive: GOOD, folder: GOOD, mega: GOOD,
  youtube: 'border-info/50 text-info', sheet: 'border-info/50 text-info', manual: 'border-warning/50 text-warning', none: '',
}

/** A pack, a highway, a background or another sheet. */
export default function LinkCard({ entry, job, isAdmin, writable, busy, onDownload, onImport }: Props) {
  const running = !!job && isActive(job)
  const possible = possibleTargets(entry)
  // A pack adds videos to songs, which a read-only node does not change.
  const targets = isAdmin ? possible.filter((id) => id !== 'pack' || writable) : []
  const heading = [entry.section, entry.label].filter((part) => part && part !== entry.title).join(' · ')
  const blocked = busy || running
  // The address is only of use where the file has to be fetched by hand.
  const byHand = entry.host === 'manual' || entry.host === 'sheet' || (entry.host === 'youtube' && !possible.length)
  const hint = entry.host === 'manual' ? 'catalog.manualHint'
    : entry.host === 'youtube' ? (possible.length ? 'catalog.youtubeHint' : 'catalog.youtubeByHand')
      : entry.folder && entry.target === 'pack' ? 'catalog.folderHint' : undefined

  return (
    <li className="card flex min-w-0 scroll-mb-24 flex-col gap-2 p-2 sm:p-3" data-row tabIndex={-1} data-item={entry.id}>
      <div>
        <p className="font-semibold break-words">{entry.title}</p>
        {heading && <p className="text-sm break-words text-muted">{heading}</p>}
      </div>
      <p className="flex flex-wrap gap-1">
        <span className={`badge ${HOST_TONES[entry.host]}`} data-host={entry.host}>{t(`catalog.host.${entry.host}`)}</span>
        {entry.target && <span className="badge">{t(`catalog.target.${entry.target}`)}</span>}
        {byHand && entry.host_name && <span className="badge break-all normal-case">{entry.host_name}</span>}
      </p>
      <EntryCredits entry={entry} />
      {hint && <p className="text-sm text-muted">{t(hint)}</p>}
      {isAdmin && !writable && entry.target === 'pack' && <p className="text-sm text-warning">{t('code.read_only_node')}</p>}
      {job && <div className="flex flex-wrap items-center gap-1"><JobStatus job={job} name={entry.title} /></div>}
      {byHand && entry.url && (
        <div className="flex flex-wrap items-center gap-2">
          {isAdmin && entry.host === 'sheet' && (
            <button type="button" className="btn-secondary flex-1 text-sm" data-focusable data-import-sheet aria-disabled={busy || undefined} onClick={() => !busy && onImport(entry.url!)}>{t('catalog.importSheet')}</button>
          )}
          <CopyButton text={entry.url} label="link.copy" name={t('catalog.copyNamed', { what: entry.title })} address className="min-h-11 flex-1 px-3 text-sm" />
        </div>
      )}
      {targets.length > 0 && (
        <div className="mt-auto flex flex-wrap items-center gap-2">
          {!entry.target && <span className="text-sm text-muted">{t('catalog.useAs')}</span>}
          {targets.map((target) => (
            <button key={target} type="button" className="btn-secondary flex-1 text-sm" data-focusable data-get={target} aria-label={t('catalog.downloadNamed', { title: `${entry.title} (${t(`catalog.target.${target}`)})` })} aria-disabled={blocked || undefined} onClick={() => !blocked && onDownload(entry, target)}>
              {entry.target ? t('catalog.download') : t(`catalog.target.${target}`)}
            </button>
          ))}
        </div>
      )}
    </li>
  )
}
