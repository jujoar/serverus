import { useRef, useState } from 'react'
import { previewAudio, songAudio, type Download, type SearchResult } from '../api'
import CancelButton from '../components/CancelButton'
import Check from '../components/Check'
import DownchartPrompt from '../components/DownchartPrompt'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
import ChartDetails from '../components/search/ChartDetails'
import InstrumentBadges from '../components/search/InstrumentBadges'
import ManualLink from '../components/search/ManualLink'
import PlayButton from '../components/song/PlayButton'
import SongCard from '../components/song/SongCard'
import SongFacts from '../components/song/SongFacts'
import TransferStatus from '../components/TransferStatus'
import { isActive, jobPhase, useCancelDownload } from '../hooks/useDownloads'
import { useHandOff } from '../hooks/useHandOff'
import { songKey, type PlayItem } from '../hooks/player'
import { SOURCE_NAMES } from '../hooks/useSources'
import { useSongAction } from '../hooks/useSongAction'
import { formatDay, t } from '../i18n'

const ENDED_TONES: Record<string, string> = { completed: 'text-success', failed: 'text-danger' }

/** enchor.us charts are previewed; another source's only once it is in the library. */
function audio(song: SearchResult): PlayItem | undefined {
  const { title, artist, local_song_id: local } = song
  if (song.provider_id === 'enchor') {
    return { key: `${song.provider_id}:${song.provider_song_id}`, title, artist, source: previewAudio(song.provider_id, song.provider_song_id), previewMs: song.preview_start_ms ?? 0 }
  }
  if (local) return { key: songKey(local), title, artist, source: songAudio(local) }
}

/** A name that searches for more by it. */
function Browse({ label, value, onClick }: { label: string; value: string; onClick: () => void }) {
  return (
    <button type="button" className="min-h-6 max-w-full cursor-pointer rounded-sm text-left break-words underline decoration-line-strong underline-offset-4 hover:text-accent hover:decoration-accent" data-focusable aria-label={label} onClick={onClick}>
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
  selecting: boolean // some are picked, so every card shows its checkbox
  onPick: (el: HTMLButtonElement) => void
  onBrowse: (field: 'artist' | 'album', value: string) => void
}

export default function SearchCard({ song, isAdmin, job, refresh, picked, selecting, onPick, onBrowse }: Props) {
  // The job this card has seen queued or running: only its end is news here.
  const [tracked, setTracked] = useState<string>()
  const { state, message, error, clearError, downchart, start } = useSongAction(song, isAdmin, (queued) => {
    if (queued) setTracked(queued.id)
    refresh()
  })
  const cancelling = useCancelDownload(refresh)
  const card = useRef<HTMLLIElement>(null)
  const focusHeader = () => card.current?.querySelector<HTMLElement>('[data-song-toggle]')?.focus()
  // The checkbox goes with the last pick, which may be the one that had focus.
  const box = useHandOff(focusHeader)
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
  const news = ended
    ? { text: () => t(`downloads.${jobPhase(ended)}`), tone: ENDED_TONES[ended.status] ?? 'text-warning' }
    : message
  const current = active ?? ended
  const spoken = current ? t(`downloads.said.${jobPhase(current)}`, { name: song.title }) : news?.text()
  const play = audio(song)

  const select = (className: string, text?: string) => (
    <Check checked={picked && !manual} disabled={manual} label={t(manual ? 'batch.selectManual' : 'batch.select', title)} onClick={onPick} className={className}>
      {text && <span className="text-sm font-semibold">{text}</span>}
    </Check>
  )
  const status = (song.owned || active || news) && (
    <div className="mt-0.5 flex w-full flex-col items-start gap-1">
      {song.owned && (
        <span className={`badge flex items-center gap-1 normal-case ${song.owned === 'exact' ? 'border-success/60 text-success' : 'border-info/60 text-info'}`}>
          <Icon name="check" className="size-3" />
          {t(`song.owned.${song.owned}`)}
        </span>
      )}
      {active ? <div className="w-full"><TransferStatus job={active} name={song.title} /></div> : news && <p className={`text-sm ${news.tone}`}>{news.text()}</p>}
    </div>
  )

  return (
    <SongCard
      ref={card} title={song.title} artist={song.artist} charter={song.charter} art={song.album_art_url} instruments={song.instruments ?? []} status={status}
      leading={isAdmin && selecting && <span ref={box} className="flex">{select('-ml-1 h-11 w-8')}</span>}
      banners={
        <>
          <ErrorBanner message={error} onDismiss={clearError} />
          <ErrorBanner message={cancelling.error} onDismiss={cancelling.dismiss} />
          {/* Read out when the phase changes, not as the numbers move. */}
          <p role="status" className="sr-only">{spoken}</p>
          {downchart.pending && <DownchartPrompt onAnswer={downchart.answer} />}
        </>
      }
    >
      <SongFacts
        artist={<Browse label={t('search.byArtist', { name: song.artist })} value={song.artist} onClick={() => onBrowse('artist', song.artist)} />}
        album={song.album && <Browse label={t('search.byAlbum', { name: song.album })} value={song.album} onClick={() => onBrowse('album', song.album)} />}
        year={song.year} genre={song.genre} source={SOURCE_NAMES[song.provider_id] ?? song.provider_id}
      />
      {(manual || song.modified_at) && (
        <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted">
          {manual && <span className="badge border-warning/60 text-warning normal-case">{manualText}</span>}
          {song.modified_at && <span>{t('search.modified', { date: formatDay(song.modified_at) })}</span>}
        </p>
      )}
      <ChartDetails song={song} />
      {/* Every part, including those the meters leave out. */}
      <InstrumentBadges instruments={song.instruments ?? []} missing={song.missing_difficulties} />
      <div className="flex flex-wrap items-center gap-2">
        {play && <PlayButton item={play} />}
        {isAdmin && !manual && select('min-h-11 px-2', t('batch.pick'))}
        <div className="ml-auto flex flex-wrap items-center justify-end gap-2">
          {active?.can_cancel && (
            <CancelButton name={song.title} busy={cancelling.cancelling.has(active.id)} onCancel={() => void cancelling.cancel(active.id)} onLost={focusHeader} />
          )}
          {link && <ManualLink url={link} title={song.title} className="shrink-0" />}
          {/* aria-disabled rather than disabled, which would drop the focus. */}
          {!(manual && (link || !isAdmin)) && (
            <button type="button" className="btn-primary shrink-0 sm:min-w-32" data-focusable aria-label={t(isAdmin ? 'search.downloadNamed' : 'search.requestNamed', title)} aria-disabled={!ready || undefined} onClick={() => ready && void start()}>
              <Icon name={done ? 'check' : isAdmin ? 'Downloads' : 'Library'} />
              {t(isAdmin ? 'search.download' : 'search.request')}
            </button>
          )}
        </div>
      </div>
    </SongCard>
  )
}
