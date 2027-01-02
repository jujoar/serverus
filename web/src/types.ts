// Shapes of the Go API (internal/server).
import type { CatalogDownload } from './catalogTypes'

export type Mode = 'unconfigured' | 'server' | 'client' | 'node'
export type SyncMode = 'read_write' | 'read_only'
export type Role = 'admin' | 'user'
export type ReviewStatus = 'pending' | 'approved' | 'denied'

export interface ConfigStatus {
  mode: Mode
  configured: boolean
  games: string[]
  has_admin: boolean
  is_local: boolean
  read_only?: boolean
  restart_required?: boolean
}

export interface User {
  id: number
  username: string
  role: Role
  active: boolean
  created_at: string
  preferences?: Preferences // only on the logged-in user
}

/** A user's own settings; empty means unset. */
export interface Preferences {
  theme: string
  language: '' | 'en' | 'es' | 'pt' | 'fr' | 'ja'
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
  duration_ms?: number
  instruments: ChartInstrument[] | null // null until the chart has been read
  needs_downchart: boolean // difficulties are missing that this node can generate
  video?: SongVideo // its background video, if it has one
}

export interface Indexing {
  active: boolean
  phase: '' | 'metadata' | 'hashing'
  hashed: number
  total: number
}

export interface ScanStatus {
  game_id: string
  indexing: Indexing
}

export interface ChartTrack {
  difficulty: string
  notes?: number // absent if the provider does not tell
  avg_nps?: number
  max_nps?: number
}

export interface ChartInstrument {
  name: string
  intensity?: number
  drums?: 'pro' | 'five_lane'
  tracks?: ChartTrack[] // hardest first; none for vocals
}

/** Absent: the provider does not tell. */
export interface ChartFeatures {
  solo_sections?: boolean
  lyrics?: boolean
  forced_notes?: boolean
  tap_notes?: boolean
  open_notes?: boolean
  video_background?: boolean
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
  album_art_url?: string
  duration_ms?: number
  offset_ms?: number
  instruments?: ChartInstrument[]
  features: ChartFeatures
  missing_difficulties?: boolean // absent if the provider does not tell
  preview_start_ms?: number // where the charter put the preview
  modified_at?: string
  owned: '' | 'exact' | 'song' // this chart was downloaded here, or the library has the song
  direct_download: boolean // it can be fetched without a person
  download_host?: string // where it is, such as MEGA
  manual_format?: string // why it is manual even from a direct host, such as .rar
  external_url?: string // where a person can get a manual one
  match_key?: string // equal charts of two sources share it; only in merged results
  local_song_id?: number // the library song of an owned one, to play
}

/** What became of each song of a batch download. */
export interface BatchReply {
  results: { status: 'queued' | 'skipped' | 'failed'; reason?: 'duplicate' | 'already_queued' | 'in_library' | 'manual' | 'stale' | 'provider_disabled' | 'invalid' | 'unknown_provider' | 'error' }[]
}

/** What became of one imported file. */
export interface ImportResult {
  name: string
  status: 'imported' | 'duplicate' | 'failed'
  code?: string // why it failed
  songs?: number // charts added
}

export interface LibraryPage {
  songs: Song[]
  total: number // songs matching the filter
  library_total: number
  page: number
  page_size: number
  total_pages: number
  charts_pending: number // songs whose charts are still to be read
  // With the scored filter:
  pending?: number // songs still to be matched
  score_status?: ScoreStatus
  yarg_status?: YargScoreStatus
}

export interface AudioInfo {
  tracks: string[] // the content type of each, the leading one first
  clip: boolean // a short preview rather than the whole song
  start_ms: number
}

export type LaunchMode = 'browser' | 'app' | 'kiosk'
export interface LaunchSetting {
  mode: LaunchMode
  supported: boolean
  native: boolean // its own window; otherwise Edge, Chrome or Brave
  instance: string // changes when Serverus restarts
}

/** A game the Serverus PC can start. */
export interface LauncherGame {
  id: Game
  name: string
  exe: string
  path: string // the admin's; "" uses the detected one
  detected_path: string
  available: boolean
  running: boolean
  error?: string // the code of what is wrong with path
}

export interface HotkeySetting {
  supported: boolean
  enabled: boolean
  combo: string
  combos: string[]
  registered: boolean
  error?: string // a code
  window: boolean // without WebView2 a press cannot hide what it opened
}

export interface LauncherStatus {
  supported: boolean
  enabled: boolean
  games: LauncherGame[]
  hotkey: HotkeySetting
}

export interface LaunchReply {
  status: 'launched' | 'already_running'
  focused: boolean
}

export interface LauncherChange {
  enabled?: boolean
  clone_hero_path?: string
  yarg_path?: string
  hotkey_enabled?: boolean
  hotkey?: string
}

/** Where a search looks: enchor.us, RhythmVerse or both. */
export type Source = 'enchor' | 'rhythmverse' | 'all'

/** The optional sources an admin turned on for this node. */
export interface Sources {
  rhythmverse: boolean
}

/** Why a source's results are missing; the search itself worked. */
export interface SourceWarning {
  provider_id: string
  code: string
}

export interface SpotifyTrack {
  title: string
  artist: string
  artists: string[]
  duration_ms?: number
  in_library: boolean
}

export interface SpotifyPlaylist {
  title: string
  tracks: SpotifyTrack[]
}

export interface SpotifyMatch {
  candidates: SearchResult[]
  warnings: SourceWarning[]
}

export interface SearchResponse {
  results: SearchResult[]
  warnings?: SourceWarning[]
  page: number
  has_more: boolean
  keyword: '' | 'title' | 'ignored' // what the keyword matched, if filters limit it
}

export interface Download {
  id: string
  game_id: string
  provider_id: string
  provider_song_id: string
  title: string
  artist: string
  charter: string
  status: 'pending' | 'downloading' | 'completed' | 'failed' | 'cancelled'
  progress: number
  error_message: string
  downchart: boolean
  note: string
  created_at: string
  updated_at: string
  // Live values of the running job; zero otherwise.
  bytes_downloaded: number
  total_bytes: number // 0 if unknown
  catalog?: CatalogDownload // only for a catalog job
  speed_bps: number
  finishing: boolean // downloaded, being added to the library
  can_cancel: boolean
  // Only in the queue's listing: the library song a completed download became,
  // and what its search told of the chart.
  song?: Song
  chart?: DownloadChart
  gone?: boolean // that song is no longer in the library
}

export interface DownloadChart {
  album: string
  genre: string
  year: string
  duration_ms?: number
  instruments: ChartInstrument[] | null
  album_art_url?: string
}

export interface SongRequest {
  id: string
  title: string
  artist: string
  charter: string
  requested_by_username: string
  status: ReviewStatus
  created_at: string
}

export interface AccountRequest {
  id: string
  username: string
  requested_role: Role
  assigned_role?: Role
  status: ReviewStatus
  created_at: string
}

export interface Play {
  id: number
  song_id: number | null
  device_key: string // which of PlayHistory.devices
  device_name: string
  title: string
  artist: string
  charter: string
  played_at: string
  /** The library song, if it is still there. */
  song?: Song
  source_game: Game
  /** What that game's scores say of this play, if they saw it. */
  score?: SongScore
  new_best?: boolean
  /** Everyone's runs, this one's among them, where YARG had several players. */
  players?: SongScore[]
}

export interface PlayHistory {
  plays: Play[] // newest first
  total: number // those the filters leave, listed or not
  devices: { key: string; name: string }[] // every device with plays
  games: Game[] // every game there are plays of
  score_status?: ScoreStatus
  yarg_status?: YargScoreStatus
  pending?: number // songs not yet matched with the score file
  charts_pending?: number // listed songs whose charts are still to be read
}

export interface InstrumentReport {
  instrument: 'guitar' | 'bass'
  authored: string[]
  missing: string[]
}

export interface DownchartReport {
  song_id: number
  format: 'folder' | 'sng'
  file_hash: string
  supported: boolean
  reason?: string
  read_only: boolean
  files: { name: string; instruments: InstrumentReport[]; warnings?: string[] }[]
}

export interface DownchartResult {
  song: Song // as it is now listed
  file_hash: string
  generated: { file: string; instrument: string; level: string; notes: number }[]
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
  suggested_node_name: string
  suggested_network_name: string
}

export interface NodeSetup {
  songs_dir: string
  node_name: string // empty: the hostname
  sync_mode: SyncMode
}

export type CreateNetworkBody = NodeSetup & {
  network_name: string
  admin_username: string
  admin_password: string
}

export type JoinNetworkBody = NodeSetup & {
  join_code: string
  peers: string[]
  admin_username: string // both empty: no offline fallback admin
  admin_password: string
}

export interface LanNode {
  node_id: string
  node_name: string
  network_id: string
  network_name: string
  sync_mode: SyncMode
  url: string
}

export interface PendingTabs {
  network: number
  admin: number
  admin_songs: number
  admin_access: number
}

/** A device asking to join this node's network. */
export interface JoinRequest {
  id: string
  node_name: string
  sync_mode: SyncMode
  remote_addr: string
  verification_code: string
  created_at: string
  expires_at: string
}

export type RequestJoinBody = NodeSetup & { peer_url: string }

/** This node's own request to join a network. */
export interface PendingJoin {
  request_id: string
  verification_code: string
  network_name: string
  status: 'pending'
}

export type JoinStatus = 'pending' | 'joined' | 'denied' | 'expired'

export interface BulkDelete {
  id: number
  source: 'local' | 'peer'
  peer_node_id: string
  songs: { game_id: string; rel_path: string }[]
  song_count: number
}

export interface MeshStatus {
  running: boolean
  phase: '' | 'idle' | 'scanning' | 'connecting' | 'deleting' | 'downloading' | 'merging' | 'media'
  current_peer: string
  processed: number
  total: number
  percent: number
  // Visuals and song videos, counted apart from songs.
  media_done: number
  media_total: number
  media_bytes: number
  media_total_bytes: number
  last_sync_at?: string
  last_error: string
  pending_bulk_deletes: BulkDelete[]
}

export interface Peer {
  node_id: string
  node_name: string
  address: string
  sync_mode: SyncMode
  status: 'online' | 'offline' | 'error' | 'unknown'
  last_seen_at: string // year 1: never
  last_sync_at: string
  latency_ms?: number // absent: unreachable or not measured
  latency_checked_at?: string // absent: not measured
}

export interface MeshInfo {
  node_id: string
  node_name: string
  network_id: string
  network_name: string
  sync_mode: SyncMode
  join_code: string // empty: this node is not in a network
  static_peers: string[]
  peers: Peer[]
  latency_probing: boolean
  discovered_lan: LanNode[]
}

export interface AccessUrls {
  mdns_url: string // empty: no LAN
  node_mdns_url?: string
  lan_urls: string[]
  vpn_urls: string[]
  port80_active: boolean
  node_name: string
}

export interface Notice {
  id: number
  kind: string
  title: string
  body: string
  link_tab: string
  ref_id?: string
  action_status: ReviewStatus | ''
  read: boolean
  created_at: string
}

export type DeleteMode = 'recycle' | 'permanent'

export interface Release {
  version: string
  notes: string // Markdown from GitHub: show as text only
  url: string // '' if not a page of the project
  published_at: string
}

export type UpdateState = 'idle' | 'downloading' | 'installing' | 'restarting' | 'failed'

export interface UpdateStatus {
  current: string
  installed: boolean // by the installer, rather than portable
  supported: boolean
  checked_at?: string
  check_error?: string // a code
  latest?: Release
  available: boolean
  state: UpdateState
  progress: number // percent downloaded
  error?: string // a code
  auto_check: boolean
}

export interface DoctorTrack {
  instrument: string
  difficulties: string[] // hardest first; empty if unknown
}

/** A song folder or .sng as the Library Doctor found it on disk. */
export interface DoctorSong {
  path: string
  song_id?: number // absent if it is not in the catalog
  format: 'folder' | 'sng'
  title: string
  artist: string
  charter: string
  tracks: DoctorTrack[]
  stems: number
  art: boolean
  video: boolean
  lyrics: boolean
  size: number
  reasons: string[] // why it is broken
  protected: boolean // holds other songs, so it must not be deleted
  recommended: boolean // the copy of its group to keep
  notes_id: string // equal for identical charts
}

export interface DuplicateGroup {
  reasons: ('same_notes' | 'same_name')[]
  copies: DoctorSong[]
}

export interface DoctorReport {
  checked: number
  duplicates: DuplicateGroup[]
  broken: DoctorSong[]
  read_only: boolean
  in_network: boolean
}

export interface Removal {
  path: string
  status: 'deleted' | 'failed'
  code?: string
}

export type IniField = 'name' | 'artist' | 'album' | 'genre' | 'year' | 'charter' | 'song_length' | 'preview_start_time' | 'delay' | 'loading_phrase'

export interface SongIni {
  song_id: number
  file_type: string
  file_path: string
  file_hash: string
  editable: boolean
  reason: '' | 'sng' | 'read_only'
  fields: Record<IniField, string>
}

/** The game a run or a play was in. Both play the songs of one library. */
export type Game = 'clone_hero' | 'yarg'

/** The best run a game recorded of one instrument and difficulty. */
export interface SongScore {
  instrument: string // an instrument.* key, or "other"
  instrument_id: number
  difficulty: string
  percent: number
  full_combo: boolean
  speed: number // percent of the charted speed
  stars: number // 0 to 7 in Clone Hero, 0 to 5 in YARG
  score: number
  source_game?: Game // absent: Clone Hero
  star_tier?: 'gold' | 'silver' | 'brutal' // YARG's special stars
  player?: string // YARG's profile name
  // Of YARG's runs, and absent in those published before v1.6.
  notes_hit?: number
  notes_missed?: number
  band_score?: number
  band_stars?: number // 0 to 5
  band_star_tier?: 'gold' | 'silver' | 'brutal'
  match?: string // the same for every player of one game
}

/** Whether Clone Hero's score file could be read. */
export type ScoreStatus = 'ok' | 'missing' | 'unsupported' | 'invalid' | 'unreadable'
/** The same of YARG's scores.db, which may also be in the middle of a write. */
export type YargScoreStatus = ScoreStatus | 'busy'

export interface SongScores {
  status: ScoreStatus // of Clone Hero's score file
  yarg_status: YargScoreStatus
  plays: number // of the song, over both games and all instruments
  scores: SongScore[] // the highest first
}

export interface ScoreSummaries {
  status: ScoreStatus
  songs: Record<string, { count: number; full_combo: boolean }> // only songs with scores
}

/** Where this node reads a game's scores, and how that went. */
export interface ScoreData {
  path: string // this node's override; "" uses the default
  default_path: string
  status: YargScoreStatus // 'busy' is YARG's alone
  songs: number
}

/** A library song seen to have been played. */
export interface RecentSong {
  song: Song
  played_at: string
  plays: number
  score: SongScore | null
  new_best: boolean // the run was set by that play; else it is the song's best
}

export interface RecentScores {
  status: ScoreStatus // of Clone Hero's score file
  yarg_status: YargScoreStatus
  songs: RecentSong[] // newest first
  pending: number // library songs still to be matched
  unmatched: number // played charts the library does not have
  charts_pending: number // listed songs whose charts are still to be read
}

/** How a setlist's file stands on the Serverus PC. */
export type SetlistFileState = 'synced' | 'changed' | 'unreadable' | 'error' | 'pending'
export type SetlistsFolderStatus = 'ok' | 'missing' | 'unwritable'
/** The games a setlist is written for. */
export type SetlistTarget = 'clone-hero' | 'yarg'

export interface SetlistFile {
  name: string
  state: SetlistFileState
}

export interface SetlistSummary {
  id: string
  name: string
  count: number
  updated_at: string // also the version of its songs
  file: SetlistFile
  yarg_file?: SetlistFile // absent where the PC keeps no YARG playlists
}

export interface Setlists {
  setlists: SetlistSummary[]
  folder: SetlistsFolderStatus
  game_running: boolean // Clone Hero, on the Serverus PC
  yarg_running: boolean
  writable: boolean
  importable: number // setlist files there that Serverus does not have
  // Absent where the PC has no YARG playlists folder.
  yarg?: { folder: SetlistsFolderStatus; importable: number; favorites: number }
}

export interface SetlistItem {
  song_md5: string // '' for a song only YARG has named
  song_sha1?: string
  speed_pct: number
  title: string // '' if no node has told
  artist: string
  song?: Song // absent while not installed here
}

export interface Setlist extends SetlistSummary {
  items: SetlistItem[]
  pending: number // library songs still to be matched
  charts_pending: number
  game_running: boolean
  yarg_running: boolean
  writable: boolean
}

export interface SetlistImport {
  imported: number
  skipped: string[] // files that are not setlists
}

export interface SetlistsFolder {
  path: string // the override; '' uses the default
  default_path: string
  status: SetlistsFolderStatus
}

export type YargChannel = '' | 'release' | 'nightly' // '' takes the first found

export interface YargSettings {
  path: string // the override; '' uses the detected folder
  channel: YargChannel
  active_path: string // where playlists go; '' for nowhere
  status: SetlistsFolderStatus
  running: boolean
  installs: { channel: Exclude<YargChannel, ''>; data_path: string; song_folders: string[] }[]
}

export type VisualCategory = 'highways' | 'video_backgrounds' | 'image_backgrounds'

/** A highway or background in Clone Hero's Custom folder. */
export interface Visual {
  id: string // names it within its category
  name: string
  kind: 'image' | 'video'
  size: number
  modified_at: string
  url: string
  ignored_by_game?: boolean // a video highway Clone Hero does not play
}

export interface Visuals {
  folder: 'ok' | 'missing'
  categories: Record<VisualCategory, Visual[]>
}

export interface CustomFolder {
  path: string // the override; '' uses the default
  default_path: string
  status: 'ok' | 'missing'
}

/** What this node copies from its peers beyond charts. */
export interface MediaSync {
  sync_visuals_images: boolean
  sync_visuals_videos: boolean
  sync_song_videos: boolean
}

/** The background video in a song's folder. */
export interface SongVideo {
  name: string
  size: number
  start_ms: number // video_start_time
}

export interface SongVideoReply {
  song_id: number
  video: SongVideo | null
}

export interface MergeMatch {
  song_id: number
  title: string
  artist: string
  path: string
  zip_folder: string
  has_video: boolean
  size: number
  start_ms?: number
}

/** What merging a video pack would do. */
export interface MergePreview {
  token: string
  name: string
  matched: number
  with_video: number
  unmatched: number
  bytes: number // without replacing videos
  bytes_all: number // replacing them
  matches: MergeMatch[] // the first of them
  unmatched_folders: string[] // the first of them
}

export interface MergeJob {
  state: 'idle' | 'running' | 'done' | 'failed'
  done: number
  total: number
  bytes: number
  total_bytes: number
  result?: { added: number; skipped: number; failed: number; failures?: { title: string; code: string }[] }
  code?: string // why it failed
}
