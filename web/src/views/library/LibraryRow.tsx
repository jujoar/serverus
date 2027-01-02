import type { ReactNode } from 'react'
import { artUrl, songAudio, type Song } from '../../api'
import PlayButton from '../../components/song/PlayButton'
import SongActions from '../../components/song/SongActions'
import SongCard from '../../components/song/SongCard'
import SongFacts from '../../components/song/SongFacts'
import { asGenerated, useGenerator } from '../../hooks/generate'
import { songKey } from '../../hooks/player'
import { t } from '../../i18n'

interface Props {
  song: Song
  isAdmin: boolean
  scores?: { count: number; full_combo: boolean } // recorded by Clone Hero and YARG
  status?: ReactNode // shown while closed, as when a song was played
  detail?: ReactNode // shown once open, as for a play
  // Editing and deleting, where the list offers them.
  manage?: {
    busy: boolean
    onEdit: () => void
    onDelete: () => void
  }
}

export default function LibraryRow({ song: listed, isAdmin, scores, status, detail, manage }: Props) {
  const song = asGenerated(listed, useGenerator())

  return (
    <SongCard title={song.title} artist={song.artist} charter={song.charter} art={artUrl(song.id, song.file_hash)} instruments={song.instruments} status={status}>
      <SongFacts album={song.album} year={song.year} genre={song.genre} durationMs={song.duration_ms} fileType={song.file_type} fileSize={song.file_size} video={song.video} />
      {detail}
      {(scores || song.needs_downchart) && (
        <p className="flex flex-wrap gap-1">
          {song.needs_downchart && <span className="badge border-warning/50 text-warning">{t('downchart.missing')}</span>}
          {scores && <span className="badge text-info">{t('scorecard.badge', { count: scores.count })}</span>}
          {scores?.full_combo && <span className="badge border-accent/50 text-accent">{t('scorecard.badgeFc')}</span>}
        </p>
      )}
      <div className="flex flex-wrap items-center gap-2">
        <PlayButton item={{ key: songKey(song.id), title: song.title, artist: song.artist, source: songAudio(song.id) }} />
        <SongActions song={song} isAdmin={isAdmin} manage={manage} />
      </div>
    </SongCard>
  )
}
