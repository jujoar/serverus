// The files of the Custom folder, and the uploads into it. The uploads live
// outside React, so that a large video goes on while the user moves around.
import { useCallback, useEffect, useState, useSyncExternalStore } from 'react'
import { api, errorText, type Visual, type VisualCategory, type Visuals } from '../api'
import { t } from '../i18n'

interface Uploads {
  current?: { name: string; percent: number }
  waiting: number
  added: number
  failed: { name: string; reason: string }[]
  revision: number // grows with each file added
}

const idle = (revision = 0): Uploads => ({ waiting: 0, added: 0, failed: [], revision })
let state = idle()
let queue: { category: VisualCategory; file: File }[] = []
let running = false
let session = new AbortController()
const listeners = new Set<() => void>()

function set(change: Partial<Uploads>) {
  state = { ...state, ...change }
  listeners.forEach((notify) => notify())
}

const subscribe = (notify: () => void) => {
  listeners.add(notify)
  return () => void listeners.delete(notify)
}

async function run() {
  if (running) return
  running = true
  const mine = session
  let next
  while (mine === session && (next = queue.shift())) {
    const { category, file } = next
    const progress = (share: number) => mine === session && set({ current: { name: file.name, percent: Math.floor(share * 100) } })
    set({ waiting: queue.length })
    progress(0)
    try {
      await api.addVisual(category, file, progress, mine.signal)
      if (mine === session) set({ added: state.added + 1, revision: state.revision + 1 })
    } catch (e) {
      if (mine === session) set({ failed: [...state.failed, { name: file.name, reason: errorText(e) }] })
    }
  }
  if (mine !== session) return
  running = false
  set({ current: undefined })
}

function add(category: VisualCategory, files: File[]) {
  // What was said about an earlier batch is over with it.
  if (!running) set({ added: 0, failed: [] })
  queue.push(...files.map((file) => ({ category, file })))
  set({ waiting: queue.length })
  void run()
}

/** On signing out: nothing is left of the session's uploads. */
export function resetVisualUploads() {
  session.abort()
  session = new AbortController()
  queue = []
  running = false
  state = idle(state.revision)
  listeners.forEach((notify) => notify())
}

export function useVisuals() {
  const uploads = useSyncExternalStore(subscribe, () => state)
  const [data, setData] = useState<Visuals>()
  const [error, setError] = useState('')
  const [notice, setNotice] = useState<{ text: () => string }>()
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => api.visuals().then(setData, (e) => setError(errorText(e))), [])
  useEffect(() => void load(), [load, uploads.revision])

  async function remove(category: VisualCategory, visual: Visual) {
    setBusy(true)
    setError('')
    setNotice(undefined)
    try {
      await api.deleteVisual(category, visual.id)
      setNotice({ text: () => t('visuals.deleted', { name: visual.name }) })
    } catch (e) {
      setError(errorText(e))
    }
    await load()
    setBusy(false)
  }

  const retry = () => {
    setError('')
    void load()
  }

  return { data, error, notice, busy, uploads, add, remove, retry, dismiss: () => setError('') }
}
