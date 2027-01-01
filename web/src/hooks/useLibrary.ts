import { useCallback, useEffect, useRef, useState } from 'react'
import { api, errorText, type LibraryPage } from '../api'

export const PAGE_SIZES = [10, 20, 25] as const
const SIZE_KEY = 'serverus.libraryPageSize'

function storedSize() {
  const value = Number(localStorage.getItem(SIZE_KEY))
  return PAGE_SIZES.find((size) => size === value) ?? 20
}

export type LibraryShow = 'all' | 'recent' | 'scored' | 'missing'

// The songs the server is asked to keep, if not all of them.
const onlyOf = (show: LibraryShow) => (show === 'scored' || show === 'missing' ? show : undefined)

/** One page of the library, as filtered; the server does both. */
export function useLibrary(onError: (message: string) => void) {
  const [size, setSize] = useState<number>(storedSize)
  const [page, setPage] = useState(1)
  const [show, setShow] = useState<LibraryShow>('all')
  const only = onlyOf(show)
  const [filter, setFilter] = useState('')
  const [query, setQuery] = useState('') // the filter once typing pauses
  const [data, setData] = useState<LibraryPage>()
  const latest = useRef(0) // drops pages that arrive out of order
  const current = useRef<() => Promise<void>>(undefined)

  useEffect(() => {
    const timer = window.setTimeout(() => {
      if (filter.trim() === query) return
      setQuery(filter.trim())
      setPage(1)
    }, 250)
    return () => window.clearTimeout(timer)
  }, [filter, query])

  current.current = async () => {
    const seq = ++latest.current
    try {
      const next = await api.library(page, size, query, only)
      if (seq !== latest.current) return
      setData(next)
      setPage(next.page) // the last page, if this one is gone
    } catch (e) {
      if (seq === latest.current) onError(errorText(e))
    }
  }
  // Stable, so that the scan's progress is not polled afresh on every page.
  const load = useCallback(async () => current.current?.(), [])
  useEffect(() => void load(), [load, page, size, query, only])

  // Asks again while songs are still being matched to their scores, or their
  // charts read.
  useEffect(() => {
    if (!data?.pending && !data?.charts_pending) return
    const timer = window.setTimeout(() => void load(), 1000)
    return () => window.clearTimeout(timer)
  }, [data, load])

  function choose(next: LibraryShow) {
    if (next === show) return
    // The songs of one list must not pass for another's while it loads.
    if (onlyOf(next) !== onlyOf(show)) {
      setData(undefined)
      setPage(1)
    }
    setShow(next)
  }

  function chooseSize(next: number) {
    localStorage.setItem(SIZE_KEY, String(next))
    setSize(next)
    setPage(1)
  }

  return { data, load, page, setPage, size, chooseSize, filter, setFilter, query, show, choose }
}
