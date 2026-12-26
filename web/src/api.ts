// Typed client for the Go API (internal/server).
import type {
  AccountRequest, ConfigStatus, Download, Mode, Play, ReviewStatus, Role, ScanStatus,
  SearchResult, SetupBody, SetupDefaults, Song, SongRef, SongRequest, User,
} from './types'

export type * from './types'

const GAME = '/api/games/clone-hero'

const UNREACHABLE = 'Cannot reach Serverus. Check that the server is running and try again.'

// Used only when the backend sends no error message of its own.
const EXPLANATIONS: Record<number, string> = {
  401: 'Your session has expired. Log in again.',
  403: 'You do not have permission to do that.',
  404: 'That item no longer exists. Refresh and try again.',
  409: 'That conflicts with a change already made. Refresh and try again.',
  429: 'Too many requests. Wait a moment and try again.',
  500: 'Serverus hit an internal error. Check the server logs.',
  502: UNREACHABLE,
  503: UNREACHABLE,
  504: UNREACHABLE,
}

export class ApiError extends Error {
  status: number // 0 if there was no response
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
  let res: Response
  try {
    res = await fetch(path, {
      method,
      credentials: 'include',
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, UNREACHABLE)
  }
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    if (res.status === 401 && !path.startsWith('/api/auth/')) onUnauthorized()
    const message = data?.error || EXPLANATIONS[res.status] || `Something went wrong (HTTP ${res.status}).`
    throw new ApiError(res.status, message)
  }
  if (data === null) throw new ApiError(res.status, 'Serverus sent an invalid response.')
  return data as T
}

const statusQuery = (status: ReviewStatus) => `?status=${status}`

export const api = {
  configStatus: () => call<ConfigStatus>('GET', '/api/config/status'),
  setup: (body: SetupBody) => call<{ mode: Mode; restart_required: boolean; user?: User }>('POST', '/api/setup', body),
  setupDefaults: () => call<SetupDefaults>('GET', '/api/setup/defaults'),
  browseFolder: () => call<{ path: string; cancelled: boolean }>('POST', '/api/setup/browse-folder', {}),

  login: (username: string, password: string) =>
    call<{ user: User }>('POST', '/api/auth/login', { username, password }),
  logout: () => call<{ status: string }>('POST', '/api/auth/logout'),
  me: () => call<User>('GET', '/api/auth/me'),
  register: (username: string, password: string, requested_role: Role) =>
    call<AccountRequest>('POST', '/api/auth/register', { username, password, requested_role }),

  manifest: () => call<{ songs: Song[] }>('GET', `${GAME}/manifest`),
  getScanStatus: (gameId: string) => call<ScanStatus>('GET', `/api/games/${gameId}/scan-status`),
  search: (q: string) => call<{ results: SearchResult[] }>('GET', `${GAME}/search?q=${encodeURIComponent(q)}`),
  downloads: () => call<{ downloads: Download[] }>('GET', `${GAME}/downloads`),
  enqueueDownload: (song: SongRef) => call<Download>('POST', `${GAME}/downloads`, song),
  deleteSong: (id: number) => call<{ song_id: number }>('DELETE', `${GAME}/songs/${id}`),
  rescan: () => call<{ synced: number }>('POST', `${GAME}/rescan`),
  plays: () => call<{ plays: Play[] }>('GET', `${GAME}/plays`),

  requestSong: (song: SongRef) => call<SongRequest>('POST', `${GAME}/requests`, song),
  songRequests: (status: ReviewStatus) =>
    call<{ requests: SongRequest[] }>('GET', `${GAME}/requests${statusQuery(status)}`),
  approveSongRequest: (id: string) => call<SongRequest>('POST', `${GAME}/requests/${id}/approve`),
  denySongRequest: (id: string) => call<SongRequest>('POST', `${GAME}/requests/${id}/deny`),

  accountRequests: (status: ReviewStatus) =>
    call<{ requests: AccountRequest[] }>('GET', `/api/account-requests${statusQuery(status)}`),
  approveAccountRequest: (id: string, role?: Role) =>
    call<{ user: User }>('POST', `/api/account-requests/${id}/approve`, role ? { role } : undefined),
  denyAccountRequest: (id: string) => call<{ request: AccountRequest }>('POST', `/api/account-requests/${id}/deny`),

  users: () => call<{ users: User[] }>('GET', '/api/users'),
  createUser: (username: string, password: string, role: Role) =>
    call<User>('POST', '/api/users', { username, password, role }),
  updateUser: (id: number, change: { active?: boolean; role?: Role }) =>
    call<User>('PATCH', `/api/users/${id}`, change),
  deleteUser: (id: number) => call<{ status: string }>('DELETE', `/api/users/${id}`),
}
