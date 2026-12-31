import { useState, type FormEvent } from 'react'
import { api, errorText, type SearchResult } from '../api'
import DownchartSetting from '../components/DownchartSetting'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
import { useDownloads } from '../hooks/useDownloads'
import { t } from '../i18n'
import SearchCard from './SearchCard'

export default function SearchView({ isAdmin, visible }: { isAdmin: boolean; visible: boolean }) {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<SearchResult[]>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  // Shows on each card how its download is doing.
  const { data: queue, refresh } = useDownloads(visible && !!results?.length)

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!query.trim()) return
    setBusy(true)
    setError('')
    setResults(undefined)
    try {
      setResults((await api.search(query.trim())).results)
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="flex flex-col gap-3">
      <ErrorBanner message={error} onDismiss={() => setError('')} />
      <form onSubmit={submit} className="flex gap-2">
        <input className="input flex-1" type="search" data-focusable aria-label={t('search.label')} placeholder={t('search.label')} value={query} onChange={(e) => setQuery(e.target.value)} />
        <button className="btn-primary shrink-0 px-3 sm:px-4" data-focusable aria-label={t('search.button')} disabled={busy}>
          <Icon name="Search" />
          <span className="hidden sm:inline">{t(busy ? 'search.searching' : 'search.button')}</span>
        </button>
      </form>
      {isAdmin && (
        <div className="flex flex-col gap-1.5 sm:flex-row sm:items-center sm:gap-3">
          <p className="eyebrow shrink-0">{t('downchart.missing')}</p>
          <div className="sm:flex-1"><DownchartSetting /></div>
        </div>
      )}
      {/* One region for the search's progress and outcome, so that both are read. */}
      <p role="status" className={results?.length ? 'eyebrow' : busy || results ? 'text-muted' : 'sr-only'}>
        {busy && t('search.searchingProvider')}
        {results && (results.length ? t('search.results', { count: results.length }) : t('search.noResults'))}
      </p>
      <ul className="flex flex-col gap-2" aria-label={t('search.resultsList')}>
        {results?.map((r, i) => (
          <SearchCard key={`${r.provider_song_id}-${i}`} song={r} isAdmin={isAdmin} refresh={refresh}
            job={queue?.find((d) => d.provider_id === r.provider_id && d.provider_song_id === r.provider_song_id)} />
        ))}
      </ul>
    </section>
  )
}
