import type { Play, Song } from '../../api'
import PlayedScore from '../../components/PlayedScore'
import { songMeta } from '../../components/song/meta'
import SongActions from '../../components/song/SongActions'
import SongDetail from '../../components/song/SongDetail'
import { asGenerated, useGenerator } from '../../hooks/generate'
import { formatDate, t } from '../../i18n'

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
  const meta = song ? songMeta(song) : play.charter && t('song.chartedBy', { charter: play.charter })

  return (
    <li className={`card flex flex-col gap-2 ${last ? 'mb-2 border-accent/60' : 'py-3'}`} data-row tabIndex={-1}>
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:gap-3">
        <div className="min-w-0 sm:flex-1">
          {last && <p className="eyebrow mb-1 text-accent">{t('recent.lastPlayed')}</p>}
          <p className={`truncate font-semibold ${last ? 'text-xl' : ''}`} title={play.title}>{play.title}</p>
          <p className="truncate text-sm">{play.artist}</p>
          {meta && <p className="text-xs break-words text-muted">{meta}</p>}
          <p className={`text-xs break-words text-muted ${last ? 'lcd mt-2' : 'mt-1 font-mono'}`}>
            {showGame && (
              <span className="badge mr-2">
                <span className="sr-only">{t('game.label')} </span>
                {t(`game.${play.source_game}`)}
              </span>
            )}
            {/* The rows of a game of several differ by who played. */}
            {play.players && play.score?.player && <span className="font-semibold">{play.score.player} · </span>}
            {play.device_name} · {formatDate(play.played_at)}
          </p>
        </div>
        {song && <SongDetail instruments={song.instruments} durationMs={song.duration_ms} incomplete={song.needs_downchart} />}
      </div>
      <div className="flex flex-wrap items-center justify-between gap-2 empty:hidden">
        {play.score && <PlayedScore score={play.score} newBest={play.new_best} />}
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
    </li>
  )
}
