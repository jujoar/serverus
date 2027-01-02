import { useEffect, useId, useRef, useState, type FormEvent } from 'react'
import { codeText } from '../api'
import DownchartSetting from '../components/DownchartSetting'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
import FilterChips from '../components/search/FilterChips'
import FilterPanel from '../components/search/FilterPanel'
import { chips, NO_FILTERS, type Filters } from '../components/search/filters'
import BatchBar from '../components/search/BatchBar'
import ResultsToolbar from '../components/search/ResultsToolbar'
import SourceSelector from '../components/search/SourceSelector'
import SpotifyImport from '../components/spotify/SpotifyImport'
import DownchartPrompt from '../components/DownchartPrompt'
import { chartKey, useBatch } from '../hooks/useBatch'
import { useDownloads } from '../hooks/useDownloads'
import { useSpotifyPlaylists, useStoredFlag } from '../hooks/useStoredFlag'
import { useSearch } from '../hooks/useSearch'
import { SOURCE_NAMES, useSources } from '../hooks/useSources'
import { t } from '../i18n'
import SearchCard from './SearchCard'
import type { Source } from '../types'

export default function SearchView({ isAdmin, visible }: { isAdmin: boolean; visible: boolean }) {
  const sources = useSources(visible)
  const search = useSearch(sources.source)
  const { found, busy } = search
  const sourceName = sources.source === 'all' ? `${SOURCE_NAMES.enchor} + ${SOURCE_NAMES.rhythmverse}` : SOURCE_NAMES[sources.source]
  const [spotify] = useSpotifyPlaylists()
  const [importing, setImporting] = useState(false)
  // Switched off from another window while the importer was open.
  useEffect(() => {
    if (!spotify) setImporting(false)
  }, [spotify])
  const [open, setOpen] = useState(false)
  const toggle = useRef<HTMLButtonElement>(null)
  const panel = useRef<HTMLDivElement>(null)
  const panelId = useId()
  const active = chips(search.filters)
  // Shows on each card how its download is doing.
  const { data: queue, refresh } = useDownloads(visible && !!found?.results.length)
  const [hideOwned, setHideOwned] = useStoredFlag('serverus.hideOwned')
  const [directOnly, setDirectOnly] = useStoredFlag('serverus.directOnly')
  // Numbered before filtering, so that hiding some keeps the others' cards, and
  // by chart, so that one dropped as a duplicate does too.
  const times = new Map<string, number>()
  const results = found?.results.map((song) => {
    const id = chartKey(song)
    times.set(id, (times.get(id) ?? 0) + 1)
    return { song, key: `${id}-${times.get(id)}` }
  }) ?? []
  const unowned = hideOwned ? results.filter(({ song }) => !song.owned) : results
  const shown = directOnly ? unowned.filter(({ song }) => song.direct_download) : unowned
  const hidden = results.length - unowned.length
  const manual = unowned.length - shown.length
  const batch = useBatch(shown.map(({ song }) => song), !!found, visible, refresh)

  function submit(e: FormEvent) {
    e.preventDefault()
    if (!search.search() || !open) return
    // Gets out of the results' way, without dropping the focus.
    if (panel.current?.contains(document.activeElement)) toggle.current?.focus()
    setOpen(false)
  }

  function chooseSource(next: Source) {
    sources.pick(next)
    search.switchSource(next)
  }

  function narrow(next: Filters) {
    // The chips go with the last filter: focus returns to the button they came from.
    if (!chips(next).length) toggle.current?.focus()
    search.narrow(next)
  }

  function browse(field: 'artist' | 'album', value: string) {
    // The card pressed is about to go.
    toggle.current?.focus()
    window.scrollTo({ top: 0 })
    search.browse(field, value)
  }

  return (
    <section className="flex flex-col gap-3">
      <ErrorBanner message={search.error} onDismiss={search.dismiss} />
      <form onSubmit={submit} className="flex flex-col gap-3">
        <div className="flex gap-2">
          <input className="input flex-1" type="search" data-focusable aria-label={t('search.label', { source: sourceName })} placeholder={t('search.label', { source: sourceName })} value={search.query} onChange={(e) => search.setQuery(e.target.value)} />
          <button ref={toggle} type="button" className="btn-secondary shrink-0 px-3" data-focusable aria-expanded={open} aria-controls={panelId}
            aria-label={active.length ? t('search.filters.count', { count: active.length }) : t('search.filters.title')} onClick={() => setOpen(!open)}>
            <Icon name="filter" />
            <span className="hidden sm:inline">{t('search.filters.title')}</span>
            {active.length > 0 && <span aria-hidden className="min-w-6 rounded-full bg-accent px-1.5 text-xs leading-6 font-bold text-accent-ink tabular-nums">{active.length}</span>}
          </button>
          <button className="btn-primary shrink-0 px-3 sm:px-4" data-focusable aria-label={t('search.button')} disabled={busy === 'search'}>
            <Icon name="Search" />
            <span className="hidden sm:inline">{t(busy === 'search' ? 'search.searching' : 'search.button')}</span>
          </button>
        </div>
        <div ref={panel} id={panelId} className="collapsible" data-open={open || undefined} role="group" aria-label={t('search.filters.title')}>
          {/* The margins leave room for focus rings inside the clipped box. */}
          <div className="-mx-2">
            <div className="px-2 py-1">
              <FilterPanel filters={search.filters} active={active.length > 0} onChange={search.setFilters} onReset={search.reset} />
            </div>
          </div>
        </div>
      </form>
      {sources.optional && <SourceSelector value={sources.source} onChange={chooseSource} />}
      {isAdmin && spotify && (
        <button type="button" className="btn-secondary" data-focusable aria-haspopup="dialog" onClick={() => setImporting(true)}>
          <Icon name="note" />
          {t('spotify.title')}
        </button>
      )}
      {spotify && importing && <SpotifyImport onClose={() => setImporting(false)} refresh={refresh} />}
      {!open && active.length > 0 && <FilterChips chips={active} onRemove={(chip) => narrow(chip.without)} onClear={() => narrow(NO_FILTERS)} />}
      {isAdmin && (
        <div className="flex flex-col gap-1.5 sm:flex-row sm:items-center sm:gap-3">
          <p className="eyebrow shrink-0">{t('downchart.missing')}</p>
          <div className="sm:flex-1"><DownchartSetting /></div>
        </div>
      )}
      {/* One region for the search's progress and outcome, so that both are read. */}
      <div role="status" className={found || busy ? 'flex flex-col gap-2' : 'sr-only'}>
        <p className={found?.results.length ? 'eyebrow' : 'text-muted'}>
          {search.cleared && <span className="sr-only">{t('search.filters.cleared')} </span>}
          {busy === 'search' && t('search.searchingProvider', { source: sourceName })}
          {busy !== 'search' && found && (found.results.length ? t('search.results', { count: shown.length }) : t(found.has_more ? 'search.noneYet' : 'search.noResults'))}
          {busy !== 'search' && hidden > 0 && ` · ${t('search.hidden', { count: hidden })}`}
          {busy !== 'search' && manual > 0 && ` · ${t('search.hiddenManual', { count: manual })}`}
        </p>
        {hidden > 0 && unowned.length === 0 && <p className="text-muted">{t('search.allOwned')}</p>}
        {manual > 0 && shown.length === 0 && <p className="text-muted">{t('search.allManual')}</p>}
        {found?.keyword && <p className="notice text-sm">{t(`search.keyword.${found.keyword}`)}</p>}
        {found?.warnings?.map((w) => <p key={w.code} className="notice text-sm">{codeText(w.code) ?? w.code}</p>)}
      </div>
      {found && found.results.length > 0 && (
        <ResultsToolbar hideOwned={hideOwned} onHideOwned={setHideOwned} directOnly={directOnly} onDirectOnly={setDirectOnly} sort={search.filters.sort} onSort={search.sortBy}
          select={isAdmin ? { all: batch.all, disabled: !batch.canSelect, onClick: batch.toggleAll } : undefined} />
      )}
      {isAdmin && (
        <>
          <ErrorBanner message={batch.error} onDismiss={batch.dismissError} />
          <BatchBar count={batch.selected.length} busy={batch.busy} outcome={batch.outcome} onDownload={() => void batch.submit()} onClear={batch.clear} />
          {batch.downchart.pending && <DownchartPrompt onAnswer={batch.downchart.answer} />}
        </>
      )}
      <ul className="flex flex-col gap-2" aria-label={t('search.resultsList')} aria-busy={busy === 'search'}>
        {shown.map(({ song, key }) => (
          <SearchCard key={key} song={song} isAdmin={isAdmin} refresh={refresh} onBrowse={browse} selecting={batch.selected.length > 0}
            picked={batch.picked.has(chartKey(song))} onPick={(el) => batch.toggle(song, el)}
            job={queue?.find((d) => d.provider_id === song.provider_id && d.provider_song_id === song.provider_song_id)} />
        ))}
      </ul>
      {found?.has_more && (
        <button type="button" className="btn-secondary self-center" data-focusable aria-disabled={busy === 'more' || undefined} onClick={search.more}>
          {t(busy === 'more' ? 'search.loadingMore' : 'search.loadMore')}
        </button>
      )}
    </section>
  )
}
