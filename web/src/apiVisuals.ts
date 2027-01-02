// Custom visuals, song videos and video packs (internal/server).
import { call, upload } from './http'
import type { CustomFolder, MediaSync, MergeJob, MergePreview, SongVideoReply, Visual, VisualCategory, Visuals } from './types'

const MERGE = '/api/visuals/merge-zip'

type Progress = (share: number) => void

function fileForm(file: File, fields: Record<string, string> = {}) {
  const form = new FormData()
  // Fields first: the server reads the form as it arrives.
  for (const [name, value] of Object.entries(fields)) form.append(name, value)
  form.append('file', file, file.name)
  return form
}

export const visualsApi = {
  visuals: () => call<Visuals>('GET', '/api/visuals'),
  addVisual: (category: VisualCategory, file: File, onProgress: Progress, signal: AbortSignal) =>
    upload<Visual>(`/api/visuals/${category}`, fileForm(file), onProgress, signal),
  deleteVisual: (category: VisualCategory, id: string) =>
    call<{ id: string }>('DELETE', `/api/visuals/${category}/${encodeURIComponent(id)}`),
  customFolder: () => call<CustomFolder>('GET', '/api/node/custom-folder'),
  setCustomFolder: (path: string) => call<CustomFolder>('PATCH', '/api/node/custom-folder', { path }),
  mediaSync: () => call<MediaSync>('GET', '/api/node/media-sync'),
  setMediaSync: (change: Partial<MediaSync>) => call<MediaSync>('PATCH', '/api/node/media-sync', change),

  addSongVideo: (songId: number, file: File, startMs: number, onProgress: Progress, signal: AbortSignal) =>
    upload<SongVideoReply>(`/api/songs/${songId}/video`, fileForm(file, { video_start_time: String(startMs) }), onProgress, signal),
  setVideoStart: (songId: number, video_start_time: number) =>
    call<SongVideoReply>('PATCH', `/api/songs/${songId}/video-offset`, { video_start_time }),
  removeSongVideo: (songId: number) => call<SongVideoReply>('DELETE', `/api/songs/${songId}/video`),

  previewMerge: (path: string) => call<MergePreview>('POST', `${MERGE}/preview`, { path }),
  uploadMerge: (file: File, onProgress: Progress, signal: AbortSignal) =>
    upload<MergePreview>(`${MERGE}/preview`, fileForm(file), onProgress, signal),
  applyMerge: (token: string, overwrite: boolean) => call<MergeJob>('POST', `${MERGE}/apply`, { token, overwrite }),
  mergeStatus: () => call<MergeJob>('GET', `${MERGE}/status`),
  discardMerge: () => call<{ status: string }>('DELETE', MERGE),
}
