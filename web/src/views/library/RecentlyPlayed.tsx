import type { RecentSong, Song, SongScore } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import PlayedScore from '../../components/PlayedScore'
import { useRecentPlays } from '../../hooks/useRecentPlays'
import { formatDate, t } from '../../i18n'
import LibraryRow from './LibraryRow'

function Played({ play: { played_at, score, new_best }, showGame }: { play: RecentSong; showGame: boolean }) {
  return (
    <div className="flex max-w-full min-w-0 flex-col items-start gap-1">
      <p className="text-xs text-muted">
        {showGame && score && (
          <span className="badge mr-2">
            <span className="sr-only">{t('game.label')} </span>
            {t(`game.${score.source_game ?? 'clone_hero'}`)}
          </span>
        )}
        {t('played.at', { time: formatDate(played_at) })}
      </p>
      {score && <PlayedScore score={score} newBest={new_best} />}
    </div>
  )
}

/** The songs played in YARG, and in Clone Hero since Serverus began to watch. */
export default function RecentlyPlayed({ isAdmin, onShare }: { isAdmin: boolean; onShare: (song: Song, score?: SongScore) => void }) {
  const { data, error, refresh } = useRecentPlays()
  const showGame = !!data?.songs.some((play) => play.score?.source_game === 'yarg')
  const read = data?.status === 'ok' || data?.yarg_status === 'ok'

  return (
    <>
      <ErrorBanner message={error} onRetry={refresh} />
      {!data && !error && <p>{t('common.loading')}</p>}
      {data && !read && (
        <p className="notice text-sm">{t(`scoredata.${data.status}`, { count: 0 })}. {t('played.setPath')}</p>
      )}
      <p role="status" className={data?.pending ? 'text-sm text-muted' : 'sr-only'}>
        {data?.pending ? t('played.matching', { count: data.pending }) : ''}
      </p>
      {read && !data.songs.length && !data.pending && <p className="card text-muted">{t('played.empty')}</p>}
      <ul className="flex flex-col gap-2" aria-label={t('library.view.recent')}>
        {data?.songs.map((play) => (
          <LibraryRow key={play.song.id} song={play.song} isAdmin={isAdmin} detail={<Played play={play} showGame={showGame} />} onShare={() => onShare(play.song, play.score ?? undefined)} />
        ))}
      </ul>
      {!!data?.unmatched && <p className="text-sm text-muted">{t('played.unmatched', { count: data.unmatched })}</p>}
    </>
  )
}
