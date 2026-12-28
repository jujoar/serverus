import { useRef, useState, useSyncExternalStore } from 'react'
import { api } from '../api'

/** What to do about missing difficulties when queueing a download. */
export type DownchartPreference = 'ask' | 'always' | 'off'

const KEY = 'serverus.downchart'
const listeners = new Set<() => void>()

function preference(): DownchartPreference {
  const stored = localStorage.getItem(KEY)
  return stored === 'always' || stored === 'off' ? stored : 'ask'
}

export function setDownchartPreference(value: DownchartPreference) {
  localStorage.setItem(KEY, value)
  listeners.forEach((notify) => notify())
}

export const useDownchartPreference = () =>
  useSyncExternalStore((notify) => {
    listeners.add(notify)
    return () => void listeners.delete(notify)
  }, preference)

/** true: generate, false: keep the original, null: the user backed out. */
type Choice = boolean | null

/**
 * choose resolves what to send with a download, asking only when the preference
 * says so. While pending, show a DownchartPrompt that calls answer.
 */
export function useDownchartChoice() {
  const [pending, setPending] = useState(false)
  const resolve = useRef<(choice: Choice) => void>(undefined)

  // missing is what the search metadata says; undefined if unknown.
  async function choose(missing?: boolean): Promise<Choice> {
    const wanted = preference()
    if (wanted === 'off' || missing === false) return false
    // A read-only mirror never edits charts. The server enforces it too.
    if ((await api.configStatus()).read_only) return false
    if (wanted === 'always') return true
    setPending(true)
    return new Promise((done) => (resolve.current = done))
  }

  function answer(choice: Choice, remember = false) {
    if (remember && choice !== null) setDownchartPreference(choice ? 'always' : 'off')
    setPending(false)
    resolve.current?.(choice)
    resolve.current = undefined
  }

  return { choose, pending, answer }
}
