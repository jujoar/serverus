import { useId, useRef, useState } from 'react'
import { previewAudio, songAudio, type Download, type SearchResult } from '../api'
import CancelButton from '../components/CancelButton'
import Check from '../components/Check'
import CoverButton from '../components/CoverButton'
import DownchartPrompt from '../components/DownchartPrompt'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
import AlbumArt from '../components/search/AlbumArt'
import ChartDetails from '../components/search/ChartDetails'
import ChartSummary from '../components/search/ChartSummary'
import InstrumentBadges from '../components/search/InstrumentBadges'
import ManualLink from '../components/search/ManualLink'
import { formatDuration } from '../components/search/chart'
import TransferStatus from '../components/TransferStatus'
import { isActive, jobPhase, useCancelDownload } from '../hooks/useDownloads'
import { songKey } from '../hooks/player'
import { SOURCE_NAMES } from '../hooks/useSources'
import { useSongAction } from '../hooks/useSongAction'
import { formatDay, t } from '../i18n'

const ENDED_TONES: Record<string, string> = { completed: 'text-success', failed: 'text-danger' }

/** enchor.us charts are previewed; another source's only once it is in the library. */
function Cover({ song }: { song: SearchResult }) {
  const { title, artist, local_song_id: local } = song
  if (song.provider_id === 'enchor') {
    return (
      <CoverButton art={song.album_art_url}
        item={{ key: `${song.provider_id}:${song.provider_song_id}`, title, artist, source: previewAudio(song.provider_id, song.provider_song_id), previewMs: song.preview_start_ms ?? 0 }} />
    )
  }
  if (local) return <CoverButton art={song.album_art_url} item={{ key: songKey(local), title, artist, source: songAudio(local) }} />
  return <span className="size-16 shrink-0 self-start sm:size-20"><AlbumArt url={song.album_art_url} /></span>
}

/** A name that searches for more by it. */
function Browse({ label, value, onClick }: { label: string; value: string; onClick: () => void }) {
  return (
    <button type="button" className="min-h-6 max-w-full cursor-pointer truncate rounded-sm text-left underline decoration-line-strong underline-offset-4 hover:text-accent hover:decoration-accent" data-focusable aria-label={label} title={value} onClick={onClick}>
      {value}
    </button>
  )
}

interface Props {
  song: SearchResult
  isAdmin: boolean
  job?: Download // the newest download of this chart
  refresh: () => void // reloads the queue
  picked: boolean // for a batch download
  onPick: (el: HTMLButtonElement) => void
  onBrowse: (field: 'artist' | 'album', value: string) => void
}

export default function SearchCard({ song, isAdmin, job, refresh, picked, onPick, onBrowse }: Props) {
  // The job this card has seen queued or running: only its end is news here.
  const [tracked, setTracked] = useState<string>()
  const { state, message, error, clearError, downchart, start } = useSongAction(song, isAdmin, (queued) => {
    if (queued) setTracked(queued.id)
    refresh()
  })
  const cancelling = useCancelDownload(refresh)
  const details = useRef<HTMLButtonElement>(null)
  const [open, setOpen] = useState(false)
  const card = useRef<HTMLLIElement>(null)
  const panel = useId()
  const meta = [
    song.duration_ms ? formatDuration(song.duration_ms) : '',
    song.year,
    song.charter && t('song.chartedBy', { charter: song.charter }),
    song.modified_at && t('search.modified', { date: formatDay(song.modified_at) }),
  ].filter(Boolean)
  const title = { title: song.title }

  const active = job && isActive(job) ? job : undefined
  if (active && tracked !== active.id) setTracked(active.id)
  const ended = job && !active && job.id === tracked ? job : undefined
  const retryable = !!ended && ended.status !== 'completed'
  // Only a person can fetch some: those are neither downloaded nor requested.
  const manual = !song.direct_download
  // The page to get it from then stands where the button would be.
  const link = manual ? song.external_url : undefined
  const manualText = song.manual_format
    ? t('song.manualFormat', { format: song.manual_format })
    : song.download_host ? t('song.manualAt', { host: song.download_host }) : t('song.manual')
  const ready = !active && state !== 'busy' && (state === 'idle' || retryable) && !manual
  const done = ended ? !retryable : !active && state === 'done'
  const status = ended
    ? { text: () => t(`downloads.${jobPhase(ended)}`), tone: ENDED_TONES[ended.status] ?? 'text-warning' }
    : message
  const current = active ?? ended
  const spoken = current ? t(`downloads.said.${jobPhase(current)}`, { name: song.title }) : status?.text()

  function toggle() {
    setOpen(!open)
    // Shows the opened panel without moving focus off the button.
    if (!open) setTimeout(() => card.current?.scrollIntoView({ block: 'nearest' }), 220)
  }

  return (
    <li ref={card} className="card flex scroll-mb-24 flex-col gap-2 p-3">
      <ErrorBanner message={error} onDismiss={clearError} />
      <ErrorBanner message={cancelling.error} onDismiss={cancelling.dismiss} />
      <div className="flex flex-wrap items-start gap-x-3 gap-y-2 sm:flex-nowrap">
        {isAdmin && (
          <Check checked={picked && !manual} disabled={manual} label={t(manual ? 'batch.selectManual' : 'batch.select', title)} onClick={onPick} className="-ml-1 h-11 w-8" />
        )}
        <Cover song={song} />
        <div className="flex min-w-0 flex-1 flex-col items-start gap-0.5">
          <p className="line-clamp-2 w-full font-semibold break-words" title={song.title}>{song.title}</p>
          <p className="flex max-w-full flex-wrap items-center gap-x-2 text-sm">
            <Browse label={t('search.byArtist', { name: song.artist })} value={song.artist} onClick={() => onBrowse('artist', song.artist)} />
            {song.album && (
              <span className="flex max-w-full min-w-0 text-muted">
                <Browse label={t('search.byAlbum', { name: song.album })} value={song.album} onClick={() => onBrowse('album', song.album)} />
              </span>
            )}
          </p>
          {meta.length > 0 && <p className="w-full text-xs break-words text-muted">{meta.join(' · ')}</p>}
          <p className="flex flex-wrap items-center gap-1.5">
            <span className="badge normal-case">{SOURCE_NAMES[song.provider_id] ?? song.provider_id}</span>
            {manual && <span className="badge border-warning/60 text-warning normal-case">{manualText}</span>}
            {song.owned && (
              <span className={`badge flex items-center gap-1 normal-case ${song.owned === 'exact' ? 'border-success/60 text-success' : 'border-info/60 text-info'}`}>
                <Icon name="check" className="size-3" />
                {t(`song.owned.${song.owned}`)}
              </span>
            )}
          </p>
        </div>
        {/* Under the text when narrow, beside it when there is room. */}
        <div className="basis-full sm:basis-auto">
          <ChartSummary instruments={song.instruments ?? []} />
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <button ref={details} type="button" className="btn-ghost px-3" data-focusable aria-expanded={open} aria-controls={panel} aria-label={t('search.detailsNamed', title)} onClick={toggle}>
          {t('search.details')}
          <Icon name="chevron" className={`size-4 transition-transform ${open ? 'rotate-180' : ''}`} />
        </button>
        {/* The download slot: status and progress on the left, actions on the right. */}
        {/* With something to show, it takes a line of its own when narrow. */}
        <div className={`flex min-w-0 flex-wrap items-center justify-end gap-2 ${active || status ? 'grow basis-48' : 'flex-1'}`}>
          {active ? (
            <div className="min-w-40 flex-1"><TransferStatus job={active} name={song.title} /></div>
          ) : status && <p className={`min-w-40 flex-1 text-sm ${status.tone}`}>{status.text()}</p>}
          {active?.can_cancel && (
            <CancelButton name={song.title} busy={cancelling.cancelling.has(active.id)} onCancel={() => void cancelling.cancel(active.id)} onLost={() => details.current?.focus()} />
          )}
          {link && <ManualLink url={link} title={song.title} className="shrink-0" />}
          {/* aria-disabled rather than disabled, which would drop the focus. */}
          {!(manual && (link || !isAdmin)) && (
            <button type="button" className="btn-primary shrink-0 sm:min-w-32" data-focusable aria-label={t(isAdmin ? 'search.downloadNamed' : 'search.requestNamed', title)} aria-disabled={!ready || undefined} onClick={() => ready && void start()}>
              <Icon name={done ? 'check' : isAdmin ? 'Downloads' : 'Library'} />
              {t(isAdmin ? 'search.download' : 'search.request')}
            </button>
          )}
          {/* Read out when the phase changes, not as the numbers move. */}
          <p role="status" className="sr-only">{spoken}</p>
        </div>
      </div>
      <div id={panel} className="collapsible" data-open={open || undefined} role="group" aria-label={t('search.detailsNamed', title)}>
        {/* The margins leave room for focus rings inside the clipped box. */}
        <div className="-mx-2 -mb-2">
          <div className="flex flex-col gap-3 px-2 pb-2">
            <ChartDetails song={song} />
            {song.genre && <p className="text-sm text-muted">{t('search.field.genre')}: {song.genre}</p>}
            {/* Every part, including those the meters leave out. */}
            <InstrumentBadges instruments={song.instruments ?? []} missing={song.missing_difficulties} />
          </div>
        </div>
      </div>
      {downchart.pending && <DownchartPrompt onAnswer={downchart.answer} />}
    </li>
  )
}
