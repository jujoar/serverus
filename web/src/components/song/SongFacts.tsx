import type { ReactNode } from 'react'
import { formatBytes, formatNumber, t } from '../../i18n'
import type { SongVideo } from '../../types'
import { formatDuration } from '../search/chart'

interface Props {
  artist?: ReactNode // only where it can be searched for
  album?: ReactNode
  year?: string
  genre?: string
  durationMs?: number
  fileType?: string // 'folder' or 'sng'
  fileSize?: number
  source?: string // where a chart comes from
  video?: SongVideo // its background video
}

// The file, and where it starts if not at its beginning.
const videoText = ({ name, start_ms }: SongVideo) =>
  start_ms ? `${name} · ${formatNumber(start_ms, { style: 'unit', unit: 'millisecond', signDisplay: 'exceptZero' })}` : name

/** The details of an opened song card; only those that are known. */
export default function SongFacts({ artist, album, year, genre, durationMs, fileType, fileSize, source, video }: Props) {
  const facts: [string, ReactNode][] = [
    [t('search.field.artist'), artist],
    [t('search.field.album'), album],
    [t('search.range.year'), year],
    [t('search.field.genre'), genre],
    [t('chart.duration'), durationMs ? formatDuration(durationMs) : undefined],
    [t('song.format'), fileType && (fileType === 'folder' ? t('song.folder') : `.${fileType}`)],
    [t('song.size'), fileSize ? formatBytes(fileSize) : undefined],
    [t('search.source'), source],
    [t('video.badge'), video && <span data-video-fact>{videoText(video)}</span>],
  ]
  const known = facts.filter(([, value]) => value)
  if (!known.length) return null

  return (
    <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-1 text-sm sm:grid-cols-[auto_minmax(0,1fr)_auto_minmax(0,1fr)]" data-song-facts>
      {known.map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="text-muted">{label}</dt>
          <dd className="break-words">{value}</dd>
        </div>
      ))}
    </dl>
  )
}
