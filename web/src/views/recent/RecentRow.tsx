import { artUrl, type Play, type Song } from '../../api'
import PlayedScore from '../../components/PlayedScore'
import SongActions from '../../components/song/SongActions'
import SongCard from '../../components/song/SongCard'
import SongFacts from '../../components/song/SongFacts'
import { asGenerated, useGenerator } from '../../hooks/generate'
import { formatDate, formatNumber, t } from '../../i18n'

interface Props {
  play: Play
  last: boolean // the newest of those listed
  showGame: boolean
  isAdmin: boolean
  busy: boolean
  onShare?: (song: Song) => void // the score card, offered on a phone alone
  onEdit: (song: Song) => void
  onDelete: (song: Song) => void
}

export default function RecentRow({ play, showGame, last, isAdmin, busy, onShare, onEdit, onDelete }: Props) {
  const generator = useGenerator()
  // Absent once the song has left the library: then there is no chart to show.
  const song = play.song && asGenerated(play.song, generator)
  const { score } = play

  const status = (
    <div className="mt-0.5 flex max-w-full flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted" data-played>
      {last && <span className="eyebrow text-accent">{t('recent.lastPlayed')}</span>}
      {/* The rows of a game of several differ by who played. */}
      {play.players && score?.player && <span className="max-w-full truncate font-semibold">{score.player}</span>}
      <span className="font-mono">{formatDate(play.played_at)}</span>
      {score && <span className="font-mono font-semibold text-fg tabular-nums">{formatNumber(score.score)}</span>}
      {score?.full_combo && <span className="badge border-accent/50 text-accent">{t('scorecard.badgeFc')}</span>}
    </div>
  )

  return (
    <SongCard
      title={play.title} artist={play.artist} charter={song?.charter || play.charter} instruments={song?.instruments}
      art={song && artUrl(song.id, song.file_hash)} status={status} className={last ? 'mb-2 border-accent/60' : ''}
    >
      {song && <SongFacts album={song.album} year={song.year} genre={song.genre} durationMs={song.duration_ms} fileType={song.file_type} fileSize={song.file_size} video={song.video} />}
      <p className="text-xs break-words text-muted">
        {showGame && (
          <span className="badge mr-2">
            <span className="sr-only">{t('game.label')} </span>
            {t(`game.${play.source_game}`)}
          </span>
        )}
        {play.device_name}
      </p>
      {score && <PlayedScore score={score} newBest={play.new_best} />}
      <div className="flex flex-wrap items-center gap-2">
        {song?.needs_downchart && <span className="badge border-warning/50 text-warning">{t('downchart.missing')}</span>}
        {song ? (
          <SongActions
            song={song} isAdmin={isAdmin} onShare={onShare && (() => onShare(song))}
            manage={isAdmin ? { busy, onEdit: () => onEdit(song), onDelete: () => onDelete(song) } : undefined}
          />
        ) : (
          // A song YARG played may never have been installed here.
          <span className="badge ml-auto">{t(play.source_game === 'yarg' ? 'recent.notInLibrary' : 'recent.removed')}</span>
        )}
      </div>
    </SongCard>
  )
}
