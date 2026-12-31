// Typed client for the Go API (internal/server).
import type {
  AccessUrls, AccountRequest,ConfigStatus, CreateNetworkBody, Download, JoinNetworkBody, LanNode, MeshInfo, MeshStatus,
  JoinRequest, JoinStatus, Notice, PendingJoin, PendingTabs, Play, RequestJoinBody, ReviewStatus, Role, ScanStatus, SearchResult, SetupDefaults, Song, SongRef, SongRequest,
  SyncMode, User, DownchartReport, DownchartResult, Preferences,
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
  createNetwork: (body: CreateNetworkBody) => call<{ join_code: string }>('POST', '/api/setup/create-network', body),
  joinNetwork: (body: JoinNetworkBody) => call<{ peer_reached: boolean }>('POST', '/api/setup/join-network', body),
  requestJoin: (body: RequestJoinBody) => call<PendingJoin>('POST', '/api/setup/request-join', body),
  requestJoinStatus: () => call<{ status: JoinStatus }>('GET', '/api/setup/request-join/status'),
  cancelRequestJoin: () => call<{ status: string }>('POST', '/api/setup/request-join/cancel', {}),
  joinRequests: () => call<{ requests: JoinRequest[] }>('GET', '/api/mesh/join-requests'),
  reviewJoinRequest: (id: string, action: 'approve' | 'deny') =>
    call<{ status: string }>('POST', `/api/mesh/join-requests/${id}/${action}`),
  setupDefaults: () => call<SetupDefaults>('GET', '/api/setup/defaults'),
  browseFolder: () => call<{ path: string; cancelled: boolean }>('POST', '/api/setup/browse-folder', {}),

  login: (username: string, password: string) =>
    call<{ user: User }>('POST', '/api/auth/login', { username, password }),
  logout: () => call<{ status: string }>('POST', '/api/auth/logout'),
  me: () => call<User>('GET', '/api/auth/me'),
  updatePreferences: (change: Partial<Preferences>) => call<Preferences>('PATCH', '/api/me/preferences', change),
  changePassword: (current_password: string, new_password: string) =>
    call<{ status: string }>('POST', '/api/auth/password', { current_password, new_password }),
  register: (username: string, password: string, requested_role: Role) =>
    call<AccountRequest>('POST', '/api/auth/register', { username, password, requested_role }),

  manifest: () => call<{ songs: Song[] }>('GET', `${GAME}/manifest`),
  getScanStatus: (gameId: string) => call<ScanStatus>('GET', `/api/games/${gameId}/scan-status`),
  search: (q: string) => call<{ results: SearchResult[] }>('GET', `${GAME}/search?q=${encodeURIComponent(q)}`),
  downloads: () => call<{ downloads: Download[] }>('GET', `${GAME}/downloads`),
  enqueueDownload: (song: SongRef, downchart: boolean) =>
    call<Download>('POST', `${GAME}/downloads`, { ...song, downchart }),
  inspectDownchart: (id: number) => call<DownchartReport>('GET', `/api/songs/${id}/downchart`),
  generateDownchart: (id: number, file_hash: string) =>
    call<DownchartResult>('POST', `/api/songs/${id}/downchart`, { file_hash }),
  deleteSong: (id: number) => call<{ song_id: number }>('DELETE', `${GAME}/songs/${id}`),
  rescan: () => call<{ synced: number }>('POST', `${GAME}/rescan`),
  plays: () => call<{ plays: Play[] }>('GET', `${GAME}/plays`),

  requestSong: (song: SongRef) => call<SongRequest>('POST', `${GAME}/requests`, song),
  songRequests: (status: ReviewStatus) =>
    call<{ requests: SongRequest[] }>('GET', `${GAME}/requests${statusQuery(status)}`),
  approveSongRequest: (id: string, downchart: boolean) =>
    call<SongRequest>('POST', `${GAME}/requests/${id}/approve`, { downchart }),
  denySongRequest: (id: string) => call<SongRequest>('POST', `${GAME}/requests/${id}/deny`),
  revokeSongRequest: (id: string) => call<SongRequest>('POST', `${GAME}/requests/${id}/revoke`),

  accountRequests: (status: ReviewStatus) =>
    call<{ requests: AccountRequest[] }>('GET', `/api/account-requests${statusQuery(status)}`),
  approveAccountRequest: (id: string, role?: Role) =>
    call<{ user: User }>('POST', `/api/account-requests/${id}/approve`, role ? { role } : undefined),
  denyAccountRequest: (id: string) => call<{ request: AccountRequest }>('POST', `/api/account-requests/${id}/deny`),
  revokeAccountRequest: (id: string) =>
    call<{ request: AccountRequest }>('POST', `/api/account-requests/${id}/revoke`),

  users: () => call<{ users: User[] }>('GET', '/api/users'),
  createUser: (username: string, password: string, role: Role) =>
    call<User>('POST', '/api/users', { username, password, role }),
  updateUser: (id: number, change: { active?: boolean; role?: Role }) =>
    call<User>('PATCH', `/api/users/${id}`, change),
  deleteUser: (id: number) => call<{ status: string }>('DELETE', `/api/users/${id}`),

  meshDiscover: () => call<{ nodes: LanNode[] }>('GET', '/api/mesh/discover'),
  meshStatus: () => call<MeshStatus>('GET', '/api/mesh/status'),
  meshInfo: () => call<MeshInfo>('GET', '/api/mesh/info'),
  meshSync: () => call<{ status: string }>('POST', '/api/mesh/sync'),
  meshSettings: (change: { node_name?: string; sync_mode?: SyncMode }) =>
    call<{ node_name: string; sync_mode: SyncMode }>('PATCH', '/api/mesh/settings', change),
  addPeer: (address: string) => call<{ peers: string[] }>('POST', '/api/mesh/peers', { address }),
  removePeer: (address: string) => call<{ peers: string[] }>('DELETE', '/api/mesh/peers', { address }),
  resolveBulkDelete: (id: number, action: 'confirm' | 'cancel') =>
    call<{ status: string }>('POST', `/api/mesh/bulk-deletes/${id}/${action}`),

  accessUrls: () => call<AccessUrls>('GET', '/api/access-urls'),

  notifications: () =>
    call<{ notifications: Notice[]; unread_count: number; pending_tabs: PendingTabs }>('GET', '/api/notifications'),
  readNotification: (id: number) => call<{ status: string }>('POST', `/api/notifications/${id}/read`),
  readAllNotifications: () => call<{ status: string }>('POST', '/api/notifications/read-all'),
}
