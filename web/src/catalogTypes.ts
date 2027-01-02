// The community catalog and the tools that download YouTube videos.
import type { Song } from './types'

export type CatalogViewName = 'videos' | 'links'
export type CatalogTarget = 'pack' | 'highway' | 'background'
export type CatalogHost = 'direct' | 'drive' | 'folder' | 'mega' | 'youtube' | 'sheet' | 'manual' | 'none'

export interface CatalogSheet {
  id: string
  name: string
  url: string
  layout: string
  items: number
  builtin?: boolean // comes with Serverus
  refreshed_at: string
}

export interface CatalogEntry {
  id: string
  kind: 'timecode' | 'link'
  tab: string
  section?: string
  label?: string
  title: string
  artist?: string
  charter?: string
  url?: string
  source_url?: string // of the chart
  target?: CatalogTarget // absent where the sheet does not tell
  credit?: string
  notes?: string
  offset?: number // video_start_time, in ms
  sheet: string // the name of the sheet it is from
  host: CatalogHost
  host_name?: string
  folder?: boolean // a shared folder
  song?: Song // the library song of a timecode
  charter_match?: boolean
  other_chart?: boolean // another entry is the one for this copy's charter
}

export interface CatalogQuery {
  view: CatalogViewName
  q: string
  owned: boolean
  target: CatalogTarget | ''
  page: number
}

export interface CatalogPage {
  sheets: CatalogSheet[]
  view: CatalogViewName
  items: CatalogEntry[]
  page: number
  page_size: number
  total: number
  videos: number
  links: number
  owned: number
  unread: number // built-in sheets never read
  updated_at?: string // the latest refresh
}

export interface CatalogRefresh {
  read: number
  failed: { name: string; code: string }[]
}

/** What a catalog job of the download queue did. */
export interface CatalogDownload {
  target: CatalogTarget | 'video'
  added?: number
  present?: number // files already in Custom
  skipped?: number
  failed?: number
  unmatched?: number
  detail?: string // what yt-dlp said
}

export interface VideoTool {
  installed: boolean
  name: string
  version: string
  managed: boolean // installed by Serverus
}

export interface ToolsStatus {
  supported: boolean
  ready: boolean
  managed: boolean
  ytdlp: VideoTool
  runtime: VideoTool
  job: { state: 'idle' | 'running' | 'done' | 'failed'; step?: string; bytes: number; total: number; code?: string }
}
