import { useId, useRef, useState } from 'react'
import type { Download, SearchResult } from '../api'
import CancelButton from '../components/CancelButton'
import DownchartPrompt from '../components/DownchartPrompt'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
import AlbumArt from '../components/search/AlbumArt'
import ChartDetails from '../components/search/ChartDetails'
import InstrumentBadges from '../components/search/InstrumentBadges'
import TransferStatus from '../components/TransferStatus'
import { isActive, jobPhase, useCancelDownload } from '../hooks/useDownloads'
import { useSongAction } from '../hooks/useSongAction'
import { t } from '../i18n'

const ENDED_TONES: Record<string, string> = { completed: 'text-success', failed: 'text-danger' }

interface Props {
  song: SearchResult
  isAdmin: boolean
  job?: Download // the newest download of this chart
  refresh: () => void // reloads the queue
}

export default function SearchCard({ song, isAdmin, job, refresh }: Props) {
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
  const meta = [song.album, song.genre, song.year, song.charter && t('song.chartedBy', { charter: song.charter })].filter(Boolean)
  const title = { title: song.title }

  const active = job && isActive(job) ? job : undefined
  if (active && tracked !== active.id) setTracked(active.id)
  const ended = job && !active && job.id === tracked ? job : undefined
  const retryable = !!ended && ended.status !== 'completed'
  const ready = !active && state !== 'busy' && (state === 'idle' || retryable)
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
    <li ref={card} className="card flex scroll-mb-24 flex-col gap-3 py-3">
      <ErrorBanner message={error} onDismiss={clearError} />
      <ErrorBanner message={cancelling.error} onDismiss={cancelling.dismiss} />
      <div className="flex gap-3">
        <AlbumArt url={song.album_art_url} />
        <div className="min-w-0 flex-1">
          <p className="line-clamp-2 font-semibold break-words" title={song.title}>{song.title}</p>
          <p className="line-clamp-2 text-sm break-words">{song.artist}</p>
          {meta.length > 0 && <p className="mt-1 text-xs break-words text-muted">{meta.join(' · ')}</p>}
        </div>
      </div>
      {(song.instruments || song.missing_difficulties) && <InstrumentBadges instruments={song.instruments ?? []} missing={song.missing_difficulties} />}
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
          {/* aria-disabled rather than disabled, which would drop the focus. */}
          <button type="button" className="btn-primary shrink-0 sm:min-w-32" data-focusable aria-label={t(isAdmin ? 'search.downloadNamed' : 'search.requestNamed', title)} aria-disabled={!ready || undefined} onClick={() => ready && void start()}>
            <Icon name={done ? 'check' : isAdmin ? 'Downloads' : 'Library'} />
            {t(isAdmin ? 'search.download' : 'search.request')}
          </button>
          {/* Read out when the phase changes, not as the numbers move. */}
          <p role="status" className="sr-only">{spoken}</p>
        </div>
      </div>
      <div id={panel} className="collapsible" data-open={open || undefined} role="group" aria-label={t('search.detailsNamed', title)}>
        {/* The margins leave room for focus rings inside the clipped box. */}
        <div className="-mx-2 -mb-2">
          <div className="px-2 pb-2">
            <ChartDetails song={song} />
          </div>
        </div>
      </div>
      {downchart.pending && <DownchartPrompt onAnswer={downchart.answer} />}
    </li>
  )
}
