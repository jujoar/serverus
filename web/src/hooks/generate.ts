// The difficulties being generated. Outside React, so that a batch goes on while
// the user moves between views.
import { useSyncExternalStore } from 'react'
import { api, ApiError, errorText, type DownchartResult, type Song } from '../api'

export interface Batch {
  total: number
  done: number
  failed: number
  reason: string // why the last one failed
  stopping: boolean
  finished: boolean
}

interface Generator {
  running: ReadonlySet<number> // song IDs being generated
  queued: ReadonlySet<number> // waiting their turn in the batch
  updated: ReadonlyMap<number, { from: string; song: Song }> // as generated, by song ID
  batch?: Batch
  added?: { title: string; generated: DownchartResult['generated'] } // the last single song
  error: string
}

// A failure that would meet every other song too.
const FATAL = [0, 401, 403, 507]

const empty = (): Generator => ({ running: new Set(), queued: new Set(), updated: new Map(), error: '' })
let state = empty()
let session = 0
const listeners = new Set<() => void>()

function set(change: Partial<Generator>) {
  state = { ...state, ...change }
  listeners.forEach((notify) => notify())
}

const subscribe = (notify: () => void) => {
  listeners.add(notify)
  return () => void listeners.delete(notify)
}
export const useGenerator = () => useSyncExternalStore(subscribe, () => state)

/** song as generating left it, until the list it is in says so itself. */
export function asGenerated(song: Song, { updated }: Generator) {
  const found = updated.get(song.id)
  return found && found.from === song.file_hash ? found.song : song
}

const without = (ids: ReadonlySet<number>, id: number) => new Set([...ids].filter((other) => other !== id))

async function run(song: Song, fileHash?: string) {
  const mine = session
  set({ running: new Set([...state.running, song.id]), queued: without(state.queued, song.id) })
  try {
    const result = await api.generateDownchart(song.id, fileHash)
    if (mine === session) set({ updated: new Map(state.updated).set(song.id, { from: song.file_hash, song: result.song }) })
    return result
  } finally {
    if (mine === session) set({ running: without(state.running, song.id) })
  }
}

export async function generate(song: Song, fileHash?: string) {
  if (state.running.has(song.id) || state.queued.has(song.id)) return
  const mine = session
  set({ added: undefined, error: '' })
  try {
    const { generated } = await run(song, fileHash)
    if (mine === session) set({ added: { title: song.title, generated } })
  } catch (e) {
    if (mine === session) set({ error: errorText(e) })
  }
}

/** One song after another; the rest are left alone by stopBatch. */
export async function generateAll(songs: Song[]) {
  if (state.batch && !state.batch.finished) return
  const todo = songs.filter((song) => song.needs_downchart && !state.running.has(song.id))
  if (!todo.length) return
  const mine = session
  const patch = (change: Partial<Batch>) => set({ batch: { ...state.batch!, ...change } })
  set({ added: undefined, error: '', queued: new Set(todo.map((song) => song.id)), batch: { total: todo.length, done: 0, failed: 0, reason: '', stopping: false, finished: false } })

  for (const song of todo) {
    if (mine !== session || state.batch!.stopping) break
    try {
      await run(song)
      if (mine === session) patch({ done: state.batch!.done + 1 })
    } catch (e) {
      if (mine !== session) return
      patch({ failed: state.batch!.failed + 1, reason: errorText(e) })
      if (e instanceof ApiError && FATAL.includes(e.status)) break
    }
  }
  if (mine !== session) return
  set({ queued: new Set() })
  patch({ finished: true })
}

export const stopBatch = () => state.batch && set({ batch: { ...state.batch, stopping: true } })

/** On leaving a view: what has been read is not said again. A running batch stays. */
export const dismissNews = () => set({ added: undefined, error: '', batch: state.batch?.finished ? undefined : state.batch })

/** On signing out: nothing is left of the session's work. */
export function resetGenerator() {
  session++
  state = empty()
  listeners.forEach((notify) => notify())
}
