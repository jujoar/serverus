import { artUrl, codeText, songAudio, type Download } from '../api'
import CancelButton from '../components/CancelButton'
import PlayButton from '../components/song/PlayButton'
import SongCard from '../components/song/SongCard'
import SongFacts from '../components/song/SongFacts'
import StatusBadge from '../components/StatusBadge'
import TransferStatus from '../components/TransferStatus'
import { isActive, jobName } from '../hooks/useDownloads'
import { useHandOff } from '../hooks/useHandOff'
import { songKey } from '../hooks/player'
import { t } from '../i18n'
import CatalogDownload from './CatalogDownload'

interface Props {
  download: Download
  open: boolean // held by the view: the row is drawn anew when its job ends
  onOpenChange: (open: boolean) => void
  cancelling: boolean
  retrying: boolean
  onCancel: () => void
  onRetry?: () => void
}

// The row is drawn anew in History when its job ends, so focus looks it up.
const focusRow = (id: string) => document.querySelector<HTMLElement>(`[data-download="${id}"] [data-song-toggle]`)?.focus()

export default function DownloadRow({ download: d, open, onOpenChange, cancelling, retrying, onCancel, onRetry }: Props) {
  const name = jobName(d)
  const active = isActive(d)
  const retry = useHandOff(() => focusRow(d.id))
  // Something in the row may have focus when its job moves from one list to the other.
  const row = useHandOff(() => focusRow(d.id))
  // The library song once there is one, else what the search told of the chart.
  const { song, chart } = d
  const detail = song ?? chart

  const status = (
    <div className="mt-0.5 flex w-full flex-col items-start gap-1">
      {/* A running job's meter names its phase itself. */}
      {active ? <div className="w-full"><TransferStatus job={d} name={name} /></div> : <StatusBadge status={d.status} />}
    </div>
  )

  return (
    <SongCard
      ref={row} title={song?.title || name} artist={song?.artist || d.artist} charter={song?.charter || d.charter}
      art={song ? artUrl(song.id, song.file_hash) : chart?.album_art_url} instruments={detail?.instruments}
      status={status} open={open} onOpenChange={onOpenChange} className={active ? 'border-accent/40' : ''} data-download={d.id}
    >
      <SongFacts album={detail?.album} year={detail?.year} genre={detail?.genre} durationMs={detail?.duration_ms} fileType={song?.file_type} fileSize={song?.file_size} />
      {(d.gone || song?.needs_downchart) && (
        <p className="flex flex-wrap gap-1">
          {d.gone && <span className="badge border-warning/50 text-warning">{t('recent.notInLibrary')}</span>}
          {song?.needs_downchart && <span className="badge border-warning/50 text-warning">{t('downchart.missing')}</span>}
        </p>
      )}
      {d.catalog && <CatalogDownload job={d.catalog} />}
      {d.note && <p className="border-l-2 border-line-strong pl-2 text-sm break-words text-muted">{d.note}</p>}
      {d.downchart && !d.note && active && <p className="text-sm text-muted">{t('downloads.willGenerate')}</p>}
      {d.status === 'failed' && <p className="text-sm break-words text-danger">{(d.catalog && codeText(d.error_message)) || d.error_message}</p>}
      <div className="flex flex-wrap items-center gap-2 empty:hidden">
        {song && <PlayButton item={{ key: songKey(song.id), title: song.title, artist: song.artist, source: songAudio(song.id) }} />}
        {d.can_cancel && (
          <div className="ml-auto">
            <CancelButton name={name} busy={cancelling} onCancel={onCancel} onLost={() => focusRow(d.id)} />
          </div>
        )}
        {onRetry && (
          <button ref={retry} type="button" className="btn-secondary ml-auto text-sm" data-focusable aria-label={t('action.retryNamed', { name })} aria-disabled={retrying || undefined} onClick={() => !retrying && onRetry()}>{t('action.retry')}</button>
        )}
      </div>
    </SongCard>
  )
}
