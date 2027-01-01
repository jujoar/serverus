import { artUrl, songAudio, type Download } from '../api'
import CancelButton from '../components/CancelButton'
import CoverButton from '../components/CoverButton'
import AlbumArt from '../components/search/AlbumArt'
import { songMeta } from '../components/song/meta'
import SongDetail from '../components/song/SongDetail'
import StatusBadge from '../components/StatusBadge'
import TransferStatus from '../components/TransferStatus'
import { isActive, jobName } from '../hooks/useDownloads'
import { useHandOff } from '../hooks/useHandOff'
import { songKey } from '../hooks/player'
import { t } from '../i18n'

interface Props {
  download: Download
  cancelling: boolean
  retrying: boolean
  onCancel: () => void
  onRetry?: () => void
}

// The row is drawn anew in History when its job ends, so focus looks it up.
const focusRow = (id: string) => document.querySelector<HTMLElement>(`[data-download="${id}"]`)?.focus()

export default function DownloadRow({ download: d, cancelling, retrying, onCancel, onRetry }: Props) {
  const name = jobName(d)
  const active = isActive(d)
  const retry = useHandOff(() => focusRow(d.id))
  // The row itself may have focus when its job moves from one list to the other.
  const row = useHandOff(() => focusRow(d.id))
  // The library song once there is one, else what the search told of the chart.
  const { song, chart } = d
  const detail = song ?? chart
  const title = song?.title || name
  const artist = song?.artist || d.artist
  const meta = songMeta({ album: detail?.album ?? '', year: detail?.year ?? '', charter: song?.charter || d.charter })

  return (
    <li ref={row} className={`card flex flex-col gap-2 p-3 ${active ? 'border-accent/40' : ''}`} data-row data-download={d.id} tabIndex={-1}>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2 sm:flex-nowrap">
        {song ? (
          <CoverButton art={artUrl(song.id, song.file_hash)} item={{ key: songKey(song.id), title: song.title, artist: song.artist, source: songAudio(song.id) }} />
        ) : (
          <span className="size-16 shrink-0 sm:size-20"><AlbumArt key={chart?.album_art_url} url={chart?.album_art_url} /></span>
        )}
        <div className="flex min-w-0 flex-1 flex-col items-start gap-0.5">
          <p className="line-clamp-2 w-full font-semibold break-words" title={title}>{title}</p>
          {artist && <p className="max-w-full truncate text-sm">{artist}</p>}
          {meta && <p className="w-full text-xs break-words text-muted">{meta}</p>}
          <p className="flex flex-wrap items-center gap-1.5">
            <StatusBadge status={d.status} />
            {d.gone && <span className="badge border-warning/50 text-warning">{t('recent.notInLibrary')}</span>}
          </p>
        </div>
        {/* Under the text when narrow, beside it when there is room. */}
        <div className="basis-full empty:hidden sm:basis-auto">
          <SongDetail instruments={detail?.instruments} durationMs={detail?.duration_ms} incomplete={song?.needs_downchart} />
        </div>
      </div>
      {active && <TransferStatus job={d} name={name} />}
      {d.note && <p className="border-l-2 border-line-strong pl-2 text-sm break-words text-muted">{d.note}</p>}
      {d.downchart && !d.note && active && <p className="text-sm text-muted">{t('downloads.willGenerate')}</p>}
      {d.status === 'failed' && <p className="text-sm break-words text-danger">{d.error_message}</p>}
      {d.can_cancel && (
        <div className="flex justify-end">
          <CancelButton name={name} busy={cancelling} onCancel={onCancel} onLost={() => focusRow(d.id)} />
        </div>
      )}
      {onRetry && (
        <button ref={retry} type="button" className="btn-secondary self-end text-sm" data-focusable aria-label={t('action.retryNamed', { name })} aria-disabled={retrying || undefined} onClick={() => !retrying && onRetry()}>{t('action.retry')}</button>
      )}
    </li>
  )
}
