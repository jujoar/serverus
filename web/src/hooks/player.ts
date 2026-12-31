// The audio player: one song at a time, shared by every view. A song with stems
// plays them on several <audio> elements, which follow the first one. Nothing is
// decoded into memory.
import { useSyncExternalStore } from 'react'
import { ApiError, errorText, type AudioInfo, type AudioSource } from '../api'
import type { Key } from '../i18n'

export interface PlayItem {
  key: string // tells whether a cover is the one playing
  title: string
  artist: string
  source: AudioSource
  previewMs?: number // set for a 30s preview; where the charter put it, or 0
}

export interface PlayerState {
  item?: PlayItem
  status: 'loading' | 'playing' | 'paused' | 'error'
  error?: Key | { text: string }
  volume: number // 0 to 1
}

const PREVIEW_SECONDS = 30
const DRIFT = 0.25 // seconds a stem may be out before it is moved
const POOL = 14 // every stem Clone Hero knows, and one to spare
// A browser opens six connections to a server and a long stream keeps one, so
// only these stems stream; the rest are fetched one after another. Without the
// limit a song with many stems stops every other request.
const STREAMED = 2
const VOLUME_KEY = 'serverus.volume'
// Played inside the first click, which lets these elements play later on iOS.
const SILENCE = 'data:audio/wav;base64,UklGRiYAAABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YQIAAACAgA=='

function storedVolume() {
  const value = Number(localStorage.getItem(VOLUME_KEY) ?? 1)
  return value >= 0 && value <= 1 ? value : 1
}

let state: PlayerState = { status: 'paused', volume: storedVolume() }
const listeners = new Set<() => void>()

function set(change: Partial<PlayerState>) {
  state = { ...state, ...change }
  listeners.forEach((notify) => notify())
}

const subscribe = (notify: () => void) => {
  listeners.add(notify)
  return () => void listeners.delete(notify)
}
export const usePlayer = () => useSyncExternalStore(subscribe, () => state)

let pool: HTMLAudioElement[] = []
let followers: HTMLAudioElement[] = []
let unlocked = false
let session = 0 // drops what arrives for a song no longer wanted
let ready = false // the current song's details are in
let from = 0 // seconds at which it started
let fetching: AbortController | undefined // of the stems that do not stream
let blobs: string[] = []

const lead = () => pool[0]

function elements() {
  if (pool.length) return pool
  pool = Array.from({ length: POOL }, () => new Audio())
  for (const el of pool) el.volume = state.volume
  const first = lead()
  first.addEventListener('playing', () => {
    if (!ready || !state.item) return
    set({ status: 'playing' })
    followers.forEach(follow)
  })
  first.addEventListener('waiting', () => followers.forEach((el) => el.pause()))
  // Also when the system pauses it, as for a phone call.
  first.addEventListener('pause', () => {
    if (state.status !== 'playing' || first.ended) return
    followers.forEach((el) => el.pause())
    set({ status: 'paused' })
  })
  first.addEventListener('timeupdate', () => {
    if (!ready) return
    if (state.item?.previewMs !== undefined && first.currentTime - from >= PREVIEW_SECONDS) return stop()
    for (const el of followers) {
      if (!el.paused && Math.abs(el.currentTime - first.currentTime) > DRIFT) el.currentTime = first.currentTime
    }
  })
  first.addEventListener('ended', () => stop())
  first.addEventListener('error', () => ready && fail('player.error.failed'))
  return pool
}

/** Joins a stem to the leading one, once both can play. */
function follow(el: HTMLAudioElement) {
  if (state.status !== 'playing' || el.readyState < HTMLMediaElement.HAVE_FUTURE_DATA || el.ended) return
  if (Math.abs(el.currentTime - lead().currentTime) > DRIFT) el.currentTime = lead().currentTime
  if (el.paused) el.play().catch(() => {}) // a missing stem leaves the others playing
}

function silence() {
  ready = false
  followers = []
  fetching?.abort()
  for (const el of pool) {
    el.oncanplay = null
    if (el.getAttribute('src') === null) continue
    el.pause()
    el.removeAttribute('src')
    el.load() // ends the request
  }
  blobs.forEach(URL.revokeObjectURL) // once no element holds them
  blobs = []
}

function fail(error: PlayerState['error']) {
  silence()
  set({ status: 'error', error })
}

function refused(e: unknown) {
  const name = e instanceof DOMException ? e.name : ''
  if (name === 'AbortError') return // replaced or stopped
  fail(name === 'NotAllowedError' ? 'player.error.blocked' : name === 'NotSupportedError' ? 'player.error.unsupported' : 'player.error.failed')
}

function begin(info: AudioInfo, item: PlayItem) {
  const [first, ...rest] = pool
  if (!info.tracks.length) return fail('player.error.noAudio')
  if (!first.canPlayType(info.tracks[0])) return fail('player.error.unsupported')
  if (first.error) return fail('player.error.failed')
  // A preview clip plays from its own start; a whole song from the charter's mark.
  from = item.previewMs !== undefined && !info.clip ? item.previewMs / 1000 : 0
  ready = true
  first.currentTime = from
  first.muted = false
  followers = rest.slice(0, info.tracks.length - 1)
  followers.forEach((el, i) => {
    el.muted = false
    el.oncanplay = () => follow(el) // each joins when it can
    if (i < STREAMED) load(el, item.source.track(i + 1))
  })
  fetching = new AbortController()
  void fetchStems(item.source, followers.slice(STREAMED), fetching.signal)
  first.play().then(() => {
    if (state.item !== item) return
    set({ status: 'playing' })
    followers.forEach(follow)
  }, (e) => state.item === item && refused(e))
}

function load(el: HTMLAudioElement, url: string) {
  el.src = url
  el.currentTime = from
}

async function fetchStems(source: AudioSource, rest: HTMLAudioElement[], signal: AbortSignal) {
  for (const [i, el] of rest.entries()) {
    try {
      const url = URL.createObjectURL(await source.fetch(STREAMED + 1 + i, signal))
      blobs.push(url)
      if (!signal.aborted) load(el, url)
    } catch {
      if (signal.aborted) return // a missing stem leaves the others playing
    }
  }
}

/** Plays item from the start. Call it from a click, or the browser may refuse. */
export function play(item: PlayItem) {
  const [first, ...rest] = elements()
  silence()
  const id = ++session
  set({ item, status: 'loading', error: undefined })
  first.muted = true // until it is known where to start
  first.src = item.source.track(0)
  first.play().catch(() => {}) // info says what went wrong
  if (!unlocked) {
    for (const el of rest) {
      el.src = SILENCE
      el.play().then(() => (unlocked = true), () => {})
    }
  }
  item.source.info().then(
    (info) => id === session && begin(info, item),
    (e) => {
      if (id !== session) return
      fail(e instanceof ApiError && e.status === 404 ? 'player.error.noAudio' : { text: errorText(e) })
    },
  )
}

export function pause() {
  if (state.status !== 'playing') return
  set({ status: 'paused' })
  lead().pause()
  followers.forEach((el) => el.pause())
}

export function resume() {
  if (state.status !== 'paused' || !state.item) return
  set({ status: 'playing' })
  lead().play().then(() => followers.forEach(follow), refused)
}

/** What a press on a song's cover does. */
export function toggle(item: PlayItem) {
  if (state.item?.key !== item.key || state.status === 'error') return play(item)
  if (state.status === 'playing') return pause()
  if (state.status === 'paused') return resume()
  stop()
}

export function stop() {
  session++
  silence()
  if (state.item) set({ item: undefined, status: 'paused', error: undefined })
}

/** Stops the song with this key, as before it is deleted. */
export function stopItem(key: string) {
  if (state.item?.key === key) stop()
}

export function setVolume(volume: number) {
  localStorage.setItem(VOLUME_KEY, String(volume))
  for (const el of pool) el.volume = volume
  set({ volume })
}

/** iOS keeps the volume to its buttons, and ignores a page that sets it. */
export function canSetVolume() {
  const probe = new Audio()
  probe.volume = 0.5
  return probe.volume === 0.5
}

export const songKey = (id: number) => `song:${id}`
