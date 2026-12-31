import { useRef, useState } from 'react'
import { api, ApiError, errorText } from '../api'
import { chips, NO_FILTERS, rangeError, searchParams, SORTS, type Filters, type Sort } from '../components/search/filters'
import { t } from '../i18n'
import type { SearchResponse } from '../types'

function explain(err: unknown) {
  if (err instanceof ApiError && err.status === 429) return t('search.error.busy')
  if (err instanceof ApiError && err.status === 504) return t('search.error.timeout')
  return errorText(err)
}

/** The provider search: its keyword, filters and pages of results. */
export function useSearch() {
  const [query, setQuery] = useState('')
  const [filters, setFilters] = useState(NO_FILTERS)
  // params are those of the results shown, which further pages reuse.
  const [found, setFound] = useState<SearchResponse & { params: URLSearchParams }>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState<'' | 'search' | 'more'>('')
  const [cleared, setCleared] = useState(false) // to say that the filters are gone
  const latest = useRef(0) // the answer to a replaced search is dropped

  async function load(params: URLSearchParams, before: SearchResponse['results'] = []) {
    const id = ++latest.current
    setError('')
    setBusy(before.length ? 'more' : 'search')
    try {
      const page = await api.search(params)
      if (id === latest.current) setFound({ ...page, params, results: [...before, ...page.results] })
    } catch (err) {
      if (id === latest.current) setError(explain(err))
    } finally {
      if (id === latest.current) setBusy('')
    }
  }

  /** Searches, if there is anything to search for. False if the filters are wrong. */
  function search(next: Filters = filters) {
    const range = rangeError(next)
    if (range) {
      setError(t('search.error.range', { field: t(`search.range.${range}`) }))
      return false
    }
    if (query.trim() || chips(next).length) {
      setCleared(false)
      setFound(undefined)
      void load(searchParams(query, next))
    }
    return true
  }

  /** Removes filters, and runs the search again with what is left. */
  function narrow(next: Filters) {
    setFilters(next)
    if (query.trim() || chips(next).length) search(next)
    else {
      latest.current++
      setFound(undefined)
      setBusy('')
      setError('')
    }
    setCleared(!chips(next).length)
  }

  /** As narrow, but leaves the results be if nothing was searched yet. */
  function reset() {
    if (found || busy) return narrow(NO_FILTERS)
    setFilters(NO_FILTERS)
    setError('')
    setCleared(true)
  }

  /** Runs the search shown again in another order, keeping it on screen meanwhile. */
  function sortBy(sort: Sort) {
    if (!found) return
    // Sorting alone is a search; without it there may be nothing left to ask for.
    if (!sort && !found.params.get('q') && !chips({ ...filters, sort }).length) return narrow({ ...filters, sort })
    setFilters({ ...filters, sort })
    const params = new URLSearchParams(found.params)
    for (const name of ['sort', 'order', 'page']) params.delete(name)
    if (sort) {
      params.set('sort', SORTS[sort][0])
      params.set('order', SORTS[sort][1])
    }
    void load(params)
  }

  /** A new search for one artist or album, dropping the keyword and other names. */
  function browse(field: 'artist' | 'album', value: string) {
    const next: Filters = { ...filters, title: '', artist: '', album: '', genre: '', charter: '', [field]: value, exact: [field] }
    setQuery('')
    setFilters(next)
    setCleared(false)
    setFound(undefined)
    void load(searchParams('', next))
  }

  function more() {
    if (!found?.has_more || busy) return
    const params = new URLSearchParams(found.params)
    params.set('page', String(found.page + 1))
    void load(params, found.results)
  }

  return { query, setQuery, filters, setFilters, found, error, dismiss: () => setError(''), busy, cleared, search, narrow, reset, sortBy, browse, more }
}
