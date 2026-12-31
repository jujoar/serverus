// The chart files being imported. Outside React, so that an upload goes on while
// the user moves between views.
import { useSyncExternalStore } from 'react'
import { api, errorText } from '../api'

export type ImportState = 'waiting' | 'uploading' | 'adding' | 'imported' | 'duplicate' | 'failed'

export interface ImportItem {
  id: number
  name: string
  state: ImportState
  percent: number
  code?: string // why it failed
  message?: string // why, if there is no code
  songs?: number
}

export const isFinished = (item: ImportItem) => item.state === 'imported' || item.state === 'duplicate' || item.state === 'failed'

interface Imports {
  items: ImportItem[]
  revision: number // grows when songs are added to the library
  noPicker: boolean // the file dialog could not be opened
}

let state: Imports = { items: [], revision: 0, noPicker: false }
const files = new Map<number, File>()
const listeners = new Set<() => void>()
let lastId = 0
let running: AbortController | undefined
let session = new AbortController()

function set(change: Partial<Imports>) {
  state = { ...state, ...change }
  listeners.forEach((notify) => notify())
}
const patch = (id: number, change: Partial<ImportItem>) => set({ items: state.items.map((i) => (i.id === id ? { ...i, ...change } : i)) })

const subscribe = (notify: () => void) => {
  listeners.add(notify)
  return () => void listeners.delete(notify)
}
export const useImports = () => useSyncExternalStore(subscribe, () => state)

/** Why a file is not even sent; undefined if the server should look at it. */
function refusal(name: string) {
  if (/\.(zip|sng)$/i.test(name)) return
  if (/\.7z$/i.test(name)) return 'import_7z'
  if (/\.rar$/i.test(name)) return 'import_rar'
  return /[._]rb3con$/i.test(name) ? 'import_rb3con' : 'import_type'
}

export function addImports(list: Iterable<File>) {
  const added = [...list].map((file): ImportItem => {
    const code = refusal(file.name)
    const id = ++lastId
    if (!code) files.set(id, file)
    return { id, name: file.name, state: code ? 'failed' : 'waiting', percent: 0, code }
  })
  if (!added.length) return
  set({ items: [...state.items, ...added], noPicker: false })
  void run()
}

// One upload at a time.
async function run() {
  if (running === session) return
  const mine = (running = session)
  let item: ImportItem | undefined
  while (!mine.signal.aborted && (item = state.items.find((i) => i.state === 'waiting'))) {
    const { id } = item
    patch(id, { state: 'uploading' })
    try {
      const result = await api.importChart(files.get(id)!, (share) => patch(id, share < 1 ? { percent: Math.floor(share * 100) } : { state: 'adding', percent: 100 }), mine.signal)
      if (mine.signal.aborted) return
      if (result.status === 'imported') set({ revision: state.revision + 1 })
      patch(id, { state: result.status, code: result.code, songs: result.songs })
    } catch (e) {
      if (mine.signal.aborted) return
      patch(id, { state: 'failed', message: errorText(e) })
    }
    files.delete(id)
  }
  running = undefined
}

export const noPicker = () => set({ noPicker: true })
export const clearImports = () => set({ items: state.items.filter((i) => !isFinished(i)), noPicker: false })

/** On signing out: nothing is left of the session's uploads. */
export function resetImports() {
  session.abort()
  session = new AbortController()
  files.clear()
  set({ items: [], noPicker: false })
}
