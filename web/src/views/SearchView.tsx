import { useState, type FormEvent } from 'react'
import { api, errorText, type SearchResult } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import { setDownchartPreference, useDownchartPreference, type DownchartPreference } from '../hooks/useDownchart'
import SearchCard from './SearchCard'

export default function SearchView({ isAdmin }: { isAdmin: boolean }) {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<SearchResult[]>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const preference = useDownchartPreference()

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
        <input className="input" type="search" aria-label="Search enchor.us" placeholder="Search enchor.us" value={query} onChange={(e) => setQuery(e.target.value)} />
        <button className="btn-primary" disabled={busy}>{busy ? 'Searching…' : 'Search'}</button>
      </form>
      {isAdmin && (
        <label className="flex items-center gap-2 text-sm text-muted">
          <span className="shrink-0">Missing difficulties</span>
          <select className="input" data-focusable value={preference} onChange={(e) => setDownchartPreference(e.target.value as DownchartPreference)}>
            <option value="ask">Ask when downloading</option>
            <option value="always">Always generate missing difficulties</option>
            <option value="off">Off</option>
          </select>
        </label>
      )}
      {results?.length === 0 && <p className="text-muted">No results.</p>}
      <ul className="flex flex-col gap-2">
        {results?.map((r, i) => (
          <SearchCard key={`${r.provider_song_id}-${i}`} song={r} isAdmin={isAdmin} />
        ))}
      </ul>
    </section>
  )
}
