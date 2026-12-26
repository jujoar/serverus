// Shapes of the Go API (internal/server).
export type Mode = 'unconfigured' | 'server' | 'client'
export type Role = 'admin' | 'user'
export type ReviewStatus = 'pending' | 'approved' | 'denied'

export interface ConfigStatus {
  mode: Mode
  configured: boolean
  games: string[]
  has_admin: boolean
  is_local: boolean
  restart_required?: boolean
}

export interface User {
  id: number
  username: string
  role: Role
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

export interface ScanStatus {
  game_id: string
  running: boolean
  phase: 'idle' | 'discovering' | 'scanning' | 'syncing'
  processed: number
  total: number
  percent: number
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
  song_id: number | null
  device_name: string
  title: string
  artist: string
  charter: string
  played_at: string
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
