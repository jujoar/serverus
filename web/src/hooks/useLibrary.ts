import { useCallback, useEffect, useRef, useState } from 'react'
import { api, errorText, type LibraryPage } from '../api'

export const PAGE_SIZES = [10, 20, 25] as const
const SIZE_KEY = 'serverus.libraryPageSize'

function storedSize() {
  const value = Number(localStorage.getItem(SIZE_KEY))
  return PAGE_SIZES.find((size) => size === value) ?? 20
}

export type LibraryShow = 'all' | 'recent' | 'scored'

/** One page of the library, as filtered; the server does both. */
export function useLibrary(onError: (message: string) => void) {
  const [size, setSize] = useState<number>(storedSize)
  const [page, setPage] = useState(1)
  const [show, setShow] = useState<LibraryShow>('all')
  const scored = show === 'scored'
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
      const next = await api.library(page, size, query, scored)
      if (seq !== latest.current) return
      setData(next)
      setPage(next.page) // the last page, if this one is gone
    } catch (e) {
      if (seq === latest.current) onError(errorText(e))
    }
  }
  // Stable, so that the scan's progress is not polled afresh on every page.
  const load = useCallback(async () => current.current?.(), [])
  useEffect(() => void load(), [load, page, size, query, scored])

  // Asks again while songs are still being matched to their scores.
  useEffect(() => {
    if (!data?.pending) return
    const timer = window.setTimeout(() => void load(), 1000)
    return () => window.clearTimeout(timer)
  }, [data, load])

  function choose(next: LibraryShow) {
    if (next === show) return
    // The songs of one list must not pass for another's while it loads.
    if (next === 'scored' || show === 'scored') {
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
