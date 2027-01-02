// Typed client for the Go API (internal/server).
import { t, tValue, type Key } from './i18n'
import type {
  AccessUrls, AccountRequest,ConfigStatus, CreateNetworkBody, Download, JoinNetworkBody, LanNode, MeshInfo, MeshStatus,
  JoinRequest, JoinStatus, Notice, PendingJoin, PendingTabs, PlayHistory, RequestJoinBody, ReviewStatus, Role, ScanStatus, SearchResponse, SetupDefaults, SongRef, SongRequest,
  Song, SyncMode, User, DownchartReport, DownchartResult, Preferences, AudioInfo, LaunchMode, LaunchSetting, LibraryPage,
  DeleteMode, UpdateStatus, BatchReply, ImportResult, Sources, SpotifyPlaylist, SpotifyMatch,
  DoctorReport, Removal, SongIni, IniField, ScoreData, ScoreSummaries, SongScores, RecentScores,
  Setlist, Setlists, SetlistImport, SetlistsFolder, SetlistTarget, YargChannel, YargSettings,
  Game, LauncherChange, LauncherStatus, LaunchReply,
} from './types'

export type * from './types'

const GAME = '/api/games/clone-hero'

// Used only when the backend sends no error message of its own.
const EXPLANATIONS: Record<number, Key> = {
  401: 'error.401',
  403: 'error.403',
  404: 'error.404',
  409: 'error.409',
  429: 'error.429',
  500: 'error.500',
  502: 'error.unreachable',
  503: 'error.unreachable',
  504: 'error.unreachable',
}

export class ApiError extends Error {
  status: number // 0 if there was no response
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export const errorText = (e: unknown) => (e instanceof Error ? e.message : String(e))

/** What an error code of the backend means; undefined for an unknown one. */
export function codeText(code: string) {
  const text = tValue('code', code)
  return text === code ? undefined : text
}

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
    throw new ApiError(0, t('error.unreachable'))
  }
  return answer<T>(res.status, await res.json().catch(() => null), path)
}

/** The body of a response, or the error it stands for. */
function answer<T>(status: number, data: any, path: string): T {
  if (status < 200 || status > 299) {
    if (status === 401 && !path.startsWith('/api/auth/')) onUnauthorized()
    const known = EXPLANATIONS[status]
    // A code has its own words in every language; other server text is English.
    const coded = data?.code ? codeText(data.code) : undefined
    const message = coded || data?.error || (known ? t(known) : t('error.http', { status }))
    throw new ApiError(status, message)
  }
  if (data === null) throw new ApiError(status, t('error.invalidResponse'))
  return data as T
}

/** Uploads one chart file. share is the part sent so far, 0 to 1. */
function importChart(file: File, onProgress: (share: number) => void, signal: AbortSignal) {
  const path = `${GAME}/library/import`
  return new Promise<ImportResult>((resolve, reject) => {
    const form = new FormData()
    form.append('files', file, file.name)
    // XMLHttpRequest, as fetch does not tell how much of an upload has gone.
    const request = new XMLHttpRequest()
    request.open('POST', path)
    request.withCredentials = true
    request.responseType = 'json'
    request.setRequestHeader('X-Serverus-Upload', '1')
    request.upload.onprogress = (e) => e.lengthComputable && onProgress(e.loaded / e.total)
    request.upload.onload = () => onProgress(1)
    request.onload = () => {
      try {
        resolve(answer<{ results: ImportResult[] }>(request.status, request.response, path).results[0])
      } catch (e) {
        reject(e)
      }
    }
    request.onerror = request.onabort = () => reject(new ApiError(0, t('error.unreachable')))
    signal.addEventListener('abort', () => request.abort())
    request.send(form)
  })
}

const statusQuery = (status: ReviewStatus) => `?status=${status}`

/** Where a song's audio comes from: what there is, and each stream of it. */
export interface AudioSource {
  info: () => Promise<AudioInfo>
  track: (index: number) => string // the URL, for an <audio> element to stream
  fetch: (index: number, signal: AbortSignal) => Promise<Blob> // the whole file, still encoded
}

function audioSource(path: string, query = ''): AudioSource {
  const track = (index: number) => `${path}/${index}${query}`
  return {
    info: () => call<AudioInfo>('GET', path + query),
    track,
    fetch: async (index, signal) => {
      const res = await fetch(track(index), { credentials: 'include', signal })
      if (!res.ok) throw new ApiError(res.status, t('error.http', { status: res.status }))
      return res.blob()
    },
  }
}

export const songAudio = (id: number) => audioSource(`${GAME}/songs/${id}/audio`)
export const previewAudio = (provider: string, songId: string) =>
  audioSource(`${GAME}/previews/${encodeURIComponent(songId)}`, `?provider=${encodeURIComponent(provider)}`)
// The hash makes a changed song fetch its art again.
export const artUrl = (id: number, hash: string) => `${GAME}/songs/${id}/art?v=${hash.slice(0, 16)}`

/** A song's album art as a file, for drawing; null if it has none. */
export async function songArt(id: number, hash: string): Promise<Blob | null> {
  const res = await fetch(artUrl(id, hash), { credentials: 'include' }).catch(() => null)
  return res?.ok ? res.blob() : null
}

/** A text file built into the web UI. */
export async function textFile(url: string): Promise<string> {
  const res = await fetch(url)
  if (!res.ok) throw new Error(res.statusText)
  return res.text()
}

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

  library: (page: number, pageSize: number, q: string, only?: 'scored' | 'missing') =>
    call<LibraryPage>('GET', `${GAME}/manifest?${new URLSearchParams({ page: String(page), page_size: String(pageSize), q, ...(only && { [only]: '1' }) })}`),
  // Every song lacking difficulties, not one page of them.
  missingDifficulties: (q: string) => call<{ songs: Song[] }>('GET', `${GAME}/manifest?${new URLSearchParams({ missing: '1', q })}`),
  launchMode: () => call<LaunchSetting>('GET', '/api/node/launch-mode'),
  // Saves the mode and restarts Serverus, which then opens in it.
  applyLaunchMode: (mode: LaunchMode) => call<LaunchSetting>('POST', '/api/node/launch-mode/apply', { mode }),
  launcher: () => call<LauncherStatus>('GET', '/api/launcher/status'),
  launchGame: (game: Game) => call<LaunchReply>('POST', '/api/launcher/launch', { game }),
  rescanPrograms: () => call<LauncherStatus>('POST', '/api/launcher/scan'),
  setLauncher: (change: LauncherChange) => call<LauncherStatus>('PATCH', '/api/launcher/settings', change),
  deleteMode: () => call<{ mode: DeleteMode }>('GET', '/api/node/delete-mode'),
  setDeleteMode: (mode: DeleteMode) => call<{ mode: DeleteMode }>('PATCH', '/api/node/delete-mode', { mode }),
  sources: () => call<Sources>('GET', '/api/node/sources'),
  setSources: (change: Sources) => call<Sources>('PATCH', '/api/node/sources', change),
  spotifyPlaylist: (url: string) => call<SpotifyPlaylist>('POST', `${GAME}/spotify/playlist`, { url }),
  spotifyMatch: (title: string, artists: string[]) => call<SpotifyMatch>('POST', `${GAME}/spotify/match`, { title, artists }),
  version: () => call<{ version: string }>('GET', '/api/node/version'),
  update: () => call<UpdateStatus>('GET', '/api/node/update'),
  checkUpdate: () => call<UpdateStatus>('POST', '/api/node/update/check'),
  installUpdate: () => call<UpdateStatus>('POST', '/api/node/update/install'),
  setAutoUpdateCheck: (auto_check: boolean) => call<UpdateStatus>('PATCH', '/api/node/update', { auto_check }),
  getScanStatus: (gameId: string) => call<ScanStatus>('GET', `/api/games/${gameId}/scan-status`),
  search: (params: URLSearchParams) => call<SearchResponse>('GET', `${GAME}/search?${params}`),
  downloads: () => call<{ downloads: Download[] }>('GET', `${GAME}/downloads`),
  enqueueDownload: (song: SongRef, downchart: boolean) =>
    call<Download>('POST', `${GAME}/downloads`, { ...song, downchart }),
  enqueueBatch: (items: SongRef[], downchart: boolean) => call<BatchReply>('POST', `${GAME}/batch-downloads`, { items, downchart }),
  importChart,
  cancelDownload: (id: string) => call<Download>('POST', `${GAME}/downloads/${id}/cancel`),
  inspectDownchart: (id: number) => call<DownchartReport>('GET', `${GAME}/songs/${id}/downchart`),
  // file_hash, if given, refuses a song that has changed since it was inspected.
  generateDownchart: (id: number, file_hash?: string) =>
    call<DownchartResult>('POST', `${GAME}/songs/${id}/downchart`, { file_hash }),
  deleteSong: (id: number) => call<{ song_id: number }>('DELETE', `${GAME}/songs/${id}`),
  rescan: () => call<{ synced: number }>('POST', `${GAME}/rescan`),
  doctorScan: () => call<DoctorReport>('GET', `${GAME}/doctor`),
  doctorDelete: (paths: string[], mode: DeleteMode) => call<{ results: Removal[] }>('POST', `${GAME}/doctor/delete`, { paths, mode }),
  songIni: (id: number) => call<SongIni>('GET', `${GAME}/songs/${id}/ini`),
  saveSongIni: (id: number, fields: Partial<Record<IniField, string>>, file_hash: string) =>
    call<SongIni>('PATCH', `${GAME}/songs/${id}/ini`, { fields, file_hash }),
  moveSong: (id: number, folder: string) => call<{ file_path: string }>('POST', `${GAME}/songs/${id}/move`, { folder }),
  plays: (params: URLSearchParams) => call<PlayHistory>('GET', `${GAME}/plays?${params}`),
  songScores: (id: number) => call<SongScores>('GET', `${GAME}/songs/${id}/scores`),
  scoreSummaries: (ids: string) => call<ScoreSummaries>('GET', `${GAME}/scores?ids=${ids}`),
  recentScores: () => call<RecentScores>('GET', `${GAME}/scores/recent`),
  scoreData: () => call<ScoreData>('GET', '/api/node/score-data'),
  setScoreData: (path: string) => call<ScoreData>('PATCH', '/api/node/score-data', { path }),
  yargScores: () => call<ScoreData>('GET', '/api/node/yarg-scores'),
  setYargScores: (path: string) => call<ScoreData>('PATCH', '/api/node/yarg-scores', { path }),

  setlists: () => call<Setlists>('GET', `${GAME}/setlists`),
  setlist: (id: string) => call<Setlist>('GET', `${GAME}/setlists/${encodeURIComponent(id)}`),
  createSetlist: (name: string) => call<Setlist>('POST', `${GAME}/setlists`, { name }),
  renameSetlist: (id: string, name: string) => call<Setlist>('PATCH', `${GAME}/setlists/${encodeURIComponent(id)}`, { name }),
  deleteSetlist: (id: string) => call<{ id: string }>('DELETE', `${GAME}/setlists/${encodeURIComponent(id)}`),
  addToSetlist: (id: string, song_id: number) => call<Setlist>('POST', `${GAME}/setlists/${encodeURIComponent(id)}/songs`, { song_id }),
  // The songs to keep, in order; version is the updated_at they were read at.
  setSetlistItems: (id: string, version: string, items: { song_md5: string; song_sha1?: string; speed_pct: number }[]) =>
    call<Setlist>('PUT', `${GAME}/setlists/${encodeURIComponent(id)}/items`, { version, items }),
  resolveSetlistFile: (id: string, action: 'import' | 'overwrite', target: SetlistTarget = 'clone-hero') =>
    call<Setlist>('POST', `${GAME}/setlists/${encodeURIComponent(id)}/file`, { action, target }),
  importSetlists: (source: SetlistTarget = 'clone-hero', favorites = false) =>
    call<SetlistImport>('POST', `${GAME}/setlist-import`, { source, favorites }),
  setlistsFolder: () => call<SetlistsFolder>('GET', '/api/node/setlists-folder'),
  setSetlistsFolder: (path: string) => call<SetlistsFolder>('PATCH', '/api/node/setlists-folder', { path }),
  yarg: () => call<YargSettings>('GET', '/api/node/yarg'),
  setYarg: (patch: { path?: string; channel?: YargChannel }) => call<YargSettings>('PATCH', '/api/node/yarg', patch),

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
  measureLatency: () => call<{ status: string }>('POST', '/api/mesh/latency'),
  meshSettings: (change: { node_name?: string; sync_mode?: SyncMode }) =>
    call<{ node_name: string; sync_mode: SyncMode }>('PATCH', '/api/mesh/settings', change),
  addPeer: (address: string) => call<{ peers: string[] }>('POST', '/api/mesh/peers', { address }),
  removePeer: (address: string) => call<{ peers: string[] }>('DELETE', '/api/mesh/peers', { address }),
  resolveBulkDelete: (id: number, action: 'confirm' | 'cancel') =>
    call<{ status: string }>('POST', `/api/mesh/bulk-deletes/${id}/${action}`),

  accessUrls: () => call<AccessUrls>('GET', '/api/access-urls'),
  /** Answered only on the computer Serverus runs on; see hooks/gamepadText.ts. */
  showTouchKeyboard: () => call<null>('POST', '/api/ui/touch-keyboard', {}),

  notifications: () =>
    call<{ notifications: Notice[]; unread_count: number; pending_tabs: PendingTabs }>('GET', '/api/notifications'),
  readNotification: (id: number) => call<{ status: string }>('POST', `/api/notifications/${id}/read`),
  readAllNotifications: () => call<{ status: string }>('POST', '/api/notifications/read-all'),
}
