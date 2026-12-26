// Typed client for the Go API (internal/server).
const GAME = '/api/games/clone-hero'

export type Mode = 'unconfigured' | 'server' | 'client'

export interface ConfigStatus {
  mode: Mode
  configured: boolean
  games: string[]
  has_admin: boolean
  restart_required?: boolean
}

export interface User {
  id: number
  username: string
  role: 'admin' | 'user'
  active: boolean
  created_at: string
}

export interface Song {
  id: number
  title: string
  artist: string
  album: string
  genre: string
  year: string
  charter: string
  file_type: string
  file_path: string
  file_hash: string
  file_size: number
}

export interface SearchResult {
  provider_id: string
  provider_song_id: string
  title: string
  artist: string
  album: string
  genre: string
  year: string
  charter: string
  has_video: boolean
  duration_ms: number
}

export interface Download {
  id: string
  game_id: string
  provider_id: string
  provider_song_id: string
  title: string
  artist: string
  charter: string
  status: 'pending' | 'downloading' | 'completed' | 'failed'
  progress: number
  error_message: string
  created_at: string
  updated_at: string
}

export type SongRef = Pick<SearchResult, 'provider_id' | 'provider_song_id' | 'title' | 'artist' | 'charter'>

export interface SongDir {
  path: string
  source: 'settings.ini' | 'registry' | 'common'
  exists: boolean
}

export interface SetupDefaults {
  clone_hero_songs_dir: string
  exists: boolean
  browse_supported: boolean
  detected_dirs: SongDir[]
}

export type SetupBody =
  | { mode: 'server'; server: { songs_dirs: Record<string, string> }; admin_username: string; admin_password: string }
  | { mode: 'client'; client: { server_url: string; songs_dirs: Record<string, string> } }

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export const errorText = (e: unknown) => (e instanceof Error ? e.message : String(e))

let onUnauthorized = () => {}
/** Called when a request other than login or me finds the session gone. */
export const setUnauthorizedHandler = (fn: () => void) => {
  onUnauthorized = fn
}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: 'include',
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    if (res.status === 401 && !path.startsWith('/api/auth/')) onUnauthorized()
    throw new ApiError(res.status, data?.error ?? `request failed (${res.status})`)
  }
  if (data === null) throw new ApiError(res.status, 'invalid response from server')
  return data as T
}

export const api = {
  configStatus: () => call<ConfigStatus>('GET', '/api/config/status'),
  setup: (body: SetupBody) => call<{ mode: Mode; restart_required: boolean; user?: User }>('POST', '/api/setup', body),
  setupDefaults: () => call<SetupDefaults>('GET', '/api/setup/defaults'),
  browseFolder: () => call<{ path: string; cancelled: boolean }>('POST', '/api/setup/browse-folder', {}),
  login: (username: string, password: string) =>
    call<{ user: User }>('POST', '/api/auth/login', { username, password }),
  logout: () => call<{ status: string }>('POST', '/api/auth/logout'),
  me: () => call<User>('GET', '/api/auth/me'),
  manifest: () => call<{ songs: Song[] }>('GET', `${GAME}/manifest`),
  search: (q: string) => call<{ results: SearchResult[] }>('GET', `${GAME}/search?q=${encodeURIComponent(q)}`),
  downloads: () => call<{ downloads: Download[] }>('GET', `${GAME}/downloads`),
  enqueueDownload: (song: SongRef) => call<Download>('POST', `${GAME}/downloads`, song),
  requestSong: (song: SongRef) => call<{ id: string }>('POST', `${GAME}/requests`, song),
  deleteSong: (id: number) => call<{ song_id: number }>('DELETE', `${GAME}/songs/${id}`),
  rescan: () => call<{ synced: number }>('POST', `${GAME}/rescan`),
}
