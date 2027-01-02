import { artUrl, songAudio, type CatalogEntry, type Download } from '../../api'
import CopyButton from '../../components/CopyButton'
import PlayButton from '../../components/song/PlayButton'
import SongCard from '../../components/song/SongCard'
import SongFacts from '../../components/song/SongFacts'
import { songKey } from '../../hooks/player'
import { isActive } from '../../hooks/useDownloads'
import { formatNumber, t } from '../../i18n'
import EntryCredits from './EntryCredits'
import JobStatus from './JobStatus'

interface Props {
  entry: CatalogEntry
  job?: Download // its latest download
  isAdmin: boolean
  writable: boolean
  busy: boolean
  onDownload: (entry: CatalogEntry) => void
  onApply: (entry: CatalogEntry) => void
}

const offsetText = (ms: number) => formatNumber(ms, { style: 'unit', unit: 'millisecond', signDisplay: 'exceptZero' })

/** The video of one song, and when in it the chart starts. */
export default function TimecodeCard({ entry, job, isAdmin, writable, busy, onDownload, onApply }: Props) {
  const { song, offset } = entry
  const title = song?.title || entry.title
  const packed = !!song && song.file_type !== 'folder'
  const canWrite = isAdmin && writable && !!song && !packed
  const fetchable = ['youtube', 'direct', 'drive', 'mega'].includes(entry.host) && !entry.folder
  const running = !!job && isActive(job)
  const applied = !!song?.video && offset !== undefined && song.video.start_ms === offset
  const canApply = canWrite && !!song.video && offset !== undefined && !applied

  const status = (
    <div className="mt-0.5 flex w-full flex-wrap items-center gap-1">
      {song && <span className="badge border-success/50 text-success">{t('song.owned.exact')}</span>}
      {song?.video && <span className="badge">{t('merge.hasVideo')}</span>}
      {offset !== undefined && <span className="badge normal-case">{t('catalog.offset', { offset: offsetText(offset) })}</span>}
      {applied && <span className="badge border-success/50 text-success">{t('catalog.synced')}</span>}
      {entry.other_chart && <span className="badge border-warning/50 text-warning">{t('catalog.otherChart')}</span>}
      {job && <JobStatus job={job} name={title} />}
    </div>
  )

  return (
    <SongCard
      title={title} artist={song?.artist || entry.artist} charter={entry.charter || song?.charter}
      art={song && artUrl(song.id, song.file_hash)} instruments={song?.instruments} status={status} data-item={entry.id}
    >
      {song && <SongFacts album={song.album} year={song.year} genre={song.genre} durationMs={song.duration_ms} fileType={song.file_type} fileSize={song.file_size} video={song.video} />}
      <EntryCredits entry={entry} />
      {!song && <p className="text-sm text-muted">{t('code.catalog_no_song')}</p>}
      {isAdmin && song && packed && <p className="notice text-sm">{t('video.sng')}</p>}
      {isAdmin && song && !writable && <p className="notice text-sm">{t('code.read_only_node')}</p>}
      {canWrite && !fetchable && <p className="notice text-sm">{t('catalog.manualVideoHint')}</p>}
      <div className="flex flex-wrap items-center gap-2 empty:hidden">
        {/* Addresses only where something has to be fetched by hand. */}
        {entry.url && !fetchable && <CopyButton text={entry.url} label="catalog.copyVideo" name={t('catalog.copyNamed', { what: title })} address className="min-h-11 px-3 text-sm" />}
        {entry.source_url && !song && <CopyButton text={entry.source_url} label="catalog.copyChart" address className="min-h-11 px-3 text-sm" />}
        {song && <PlayButton item={{ key: songKey(song.id), title: song.title, artist: song.artist, source: songAudio(song.id) }} />}
        {canApply && (
          <button type="button" className="btn-secondary ml-auto text-sm" data-focusable data-apply-offset aria-disabled={busy || undefined} onClick={() => !busy && onApply(entry)}>{t('catalog.applyOffset')}</button>
        )}
        {canWrite && fetchable && (
          <button type="button" className={`${song.video ? 'btn-secondary' : 'btn-primary'} text-sm ${canApply ? '' : 'ml-auto'}`} data-focusable data-download-video aria-haspopup="dialog" aria-disabled={busy || running || undefined} onClick={() => !busy && !running && onDownload(entry)}>
            {t(song.video ? 'video.replace' : 'catalog.downloadVideo')}
          </button>
        )}
      </div>
    </SongCard>
  )
}
