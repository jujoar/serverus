import { useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { api, errorText, type SearchResult } from '../api'
import { useDownchartChoice } from './useDownchart'

export const chartKey = (song: SearchResult) => `${song.provider_id}:${song.provider_song_id}`
const PER_REQUEST = 200 // what the server takes at once

export interface Outcome {
  queued: number
  alreadyQueued: number
  inLibrary: number
  failed: number
}

// Whether anything is selected, for the gamepad hints.
let selecting = false
const listeners = new Set<() => void>()
function setSelecting(next: boolean) {
  selecting = next
  listeners.forEach((notify) => notify())
}
export const useSelecting = () =>
  useSyncExternalStore((notify) => {
    listeners.add(notify)
    return () => void listeners.delete(notify)
  }, () => selecting)

/**
 * The results picked to download together. shown are those on screen: a hidden
 * one is not downloaded, though it stays picked. found is false between searches.
 */
export function useBatch(shown: SearchResult[], found: boolean, visible: boolean, refresh: () => void) {
  const [picked, setPicked] = useState<ReadonlySet<string>>(new Set())
  const [outcome, setOutcome] = useState<Outcome>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const downchart = useDownchartChoice()
  const origin = useRef<HTMLElement>(null) // the checkbox last used

  // A new search starts with nothing picked.
  if (!found && (picked.size || outcome)) {
    setPicked(new Set())
    setOutcome(undefined)
    setError('')
  }

  // A chart listed twice is one chart.
  const selectable = [...new Map(shown.filter((s) => s.direct_download).map((s) => [chartKey(s), s])).values()]
  const selected = selectable.filter((s) => picked.has(chartKey(s)))
  const all: boolean | 'mixed' = !selected.length ? false : selected.length === selectable.length ? true : 'mixed'

  const active = visible && selected.length > 0
  useEffect(() => {
    setSelecting(active)
    return () => setSelecting(false)
  }, [active])

  function change(el: HTMLElement, edit: (keys: Set<string>) => void) {
    origin.current = el
    setOutcome(undefined)
    setError('')
    const next = new Set(picked)
    edit(next)
    setPicked(next)
  }

  const toggle = (song: SearchResult, el: HTMLElement) =>
    change(el, (keys) => void (keys.delete(chartKey(song)) || keys.add(chartKey(song))))
  const toggleAll = (el: HTMLElement) =>
    change(el, (keys) => selectable.forEach((s) => (all === true ? keys.delete(chartKey(s)) : keys.add(chartKey(s)))))

  /** Puts the focus back where the picking was, as its bar is going. */
  function goBack() {
    const last = origin.current
    const to = last?.isConnected && last.checkVisibility() ? last : document.querySelector<HTMLElement>('[data-select-all]')
    to?.focus()
  }

  function clear() {
    setPicked(new Set())
    setOutcome(undefined)
    setError('')
    goBack()
  }

  async function submit() {
    if (busy || !selected.length) return
    const songs = selected
    setError('')
    setBusy(true)
    try {
      // Asked once for all: needed if any lacks a level, moot if none does.
      const missing = songs.some((s) => s.missing_difficulties) ? true : songs.every((s) => s.missing_difficulties === false) ? false : undefined
      const generate = await downchart.choose(missing)
      if (generate === null) return
      const total = { queued: 0, alreadyQueued: 0, inLibrary: 0, failed: 0 }
      for (let i = 0; i < songs.length; i += PER_REQUEST) {
        const items = songs.slice(i, i + PER_REQUEST).map(({ provider_id, provider_song_id, title, artist, charter }) => ({ provider_id, provider_song_id, title, artist, charter }))
        const { results } = await api.enqueueBatch(items, generate)
        for (const { status, reason } of results) {
          if (status === 'queued') total.queued++
          else if (reason === 'already_queued') total.alreadyQueued++
          else if (reason === 'in_library') total.inLibrary++
          else total.failed++
        }
      }
      setPicked(new Set())
      setOutcome(total)
      goBack()
    } catch (e) {
      setError(errorText(e))
    } finally {
      setBusy(false)
      refresh()
    }
  }

  return { picked, selected, all, canSelect: selectable.length > 0, toggle, toggleAll, clear, submit, busy, error, dismissError: () => setError(''), outcome, downchart }
}
