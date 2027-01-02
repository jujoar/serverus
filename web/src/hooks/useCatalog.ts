// The community catalog: one page of it, and the changes made from it.
import { useCallback, useEffect, useRef, useState } from 'react'
import { api, errorText, type CatalogPage, type CatalogQuery, type CatalogRefresh } from '../api'
import { t } from '../i18n'
import { useVideoChanges } from './songVideo'

// Kept while the user is elsewhere in the app.
let remembered: CatalogQuery = { view: 'videos', q: '', owned: true, target: '', page: 1 }
let chosen = false // the user, or the first answer, has settled the view

export function useCatalog() {
  const [query, setQuery] = useState(remembered)
  const [text, setText] = useState(query.q)
  const [data, setData] = useState<CatalogPage>()
  const [error, setError] = useState('')
  // A function, so that the message follows a language change.
  const [notice, setNotice] = useState<{ text: () => string }>()
  const [busy, setBusy] = useState(false)
  const [reading, setReading] = useState(false)
  const [failed, setFailed] = useState<CatalogRefresh['failed']>([]) // sheets the last refresh could not read
  const asked = useRef(0)
  remembered = query

  const load = useCallback(async () => {
    const mine = ++asked.current
    try {
      const page = await api.catalog(query)
      if (mine !== asked.current) return
      setData(page)
      // A catalog with no timecodes opens on what it does hold.
      if (!chosen && !page.videos && page.links) setQuery((q) => ({ ...q, view: 'links', page: 1 }))
      if (page.videos || page.links) chosen = true
    } catch (e) {
      if (mine === asked.current) setError(errorText(e))
    }
  }, [query])
  useEffect(() => void load(), [load])
  useVideoChanges(load)

  const filter = useCallback((change: Partial<CatalogQuery>) => {
    chosen = true
    setQuery((q) => ({ ...q, page: 1, ...change }))
  }, [])

  // Searches once the typing pauses.
  useEffect(() => {
    if (text.trim() === query.q) return
    const timer = window.setTimeout(() => filter({ q: text.trim() }), 300)
    return () => window.clearTimeout(timer)
  }, [text, query.q, filter])

  /** Makes one change at a time, says how it went and reads the page again. */
  async function run<T>(action: () => Promise<T>, done: (result: T) => string) {
    if (busy) return false
    setBusy(true)
    setError('')
    setNotice(undefined)
    try {
      const result = await action()
      setNotice({ text: () => done(result) })
      return true
    } catch (e) {
      setError(errorText(e))
      return false
    } finally {
      await load()
      setBusy(false)
    }
  }

  /** Reads every sheet again. */
  async function refresh() {
    if (busy) return
    setReading(true)
    setFailed([])
    await run(
      async () => {
        const result = await api.refreshCatalog()
        setFailed(result.failed)
        return result
      },
      (result) => t('catalog.refreshed', { count: result.read }),
    )
    setReading(false)
  }

  const retry = () => {
    setError('')
    void load()
  }

  return { query, filter, text, setText, data, error, setError, notice, busy, run, load, reading, failed, refresh, retry, dismiss: () => setError('') }
}

export type Catalog = ReturnType<typeof useCatalog>
