import { useId, useRef, useState } from 'react'
import type { SearchResult } from '../api'

import DownchartPrompt from '../components/DownchartPrompt'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
import AlbumArt from '../components/search/AlbumArt'
import ChartDetails from '../components/search/ChartDetails'
import InstrumentBadges from '../components/search/InstrumentBadges'
import { useSongAction } from '../hooks/useSongAction'
import { t } from '../i18n'

export default function SearchCard({ song, isAdmin }: { song: SearchResult; isAdmin: boolean }) {
  const { state, message, error, clearError, downchart, start } = useSongAction(song, isAdmin)
  const [open, setOpen] = useState(false)
  const card = useRef<HTMLLIElement>(null)
  const panel = useId()
  const meta = [song.album, song.genre, song.year, song.charter && t('song.chartedBy', { charter: song.charter })].filter(Boolean)
  const title = { title: song.title }

  function toggle() {
    setOpen(!open)
    // Shows the opened panel without moving focus off the button.
    if (!open) setTimeout(() => card.current?.scrollIntoView({ block: 'nearest' }), 220)
  }

  return (
    <li ref={card} className="card flex scroll-mb-24 flex-col gap-3 py-3">
      <ErrorBanner message={error} onDismiss={clearError} />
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
        <button type="button" className="btn-ghost px-3" data-focusable aria-expanded={open} aria-controls={panel} aria-label={t('search.detailsNamed', title)} onClick={toggle}>
          {t('search.details')}
          <Icon name="chevron" className={`size-4 transition-transform ${open ? 'rotate-180' : ''}`} />
        </button>
        {/* The download slot: status and progress on the left, actions on the right. */}
        <div className="flex min-w-0 flex-1 flex-wrap items-center justify-end gap-2">
          {message && <p role="status" className={`min-w-40 flex-1 text-sm ${message.tone}`}>{message.text()}</p>}
          <button type="button" className="btn-primary shrink-0 sm:min-w-32" data-focusable aria-label={t(isAdmin ? 'search.downloadNamed' : 'search.requestNamed', title)} disabled={state !== 'idle'} onClick={() => void start()}>
            <Icon name={state === 'done' ? 'check' : isAdmin ? 'Downloads' : 'Library'} />
            {t(isAdmin ? 'search.download' : 'search.request')}
          </button>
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
