import type { ReactNode } from 'react'
import { artUrl, songAudio, type Song } from '../../api'
import CoverButton from '../../components/CoverButton'
import GenerateButton from '../../components/song/GenerateButton'
import { songMeta } from '../../components/song/meta'
import SongDetail from '../../components/song/SongDetail'
import { asGenerated, useGenerator } from '../../hooks/generate'
import { songKey } from '../../hooks/player'
import { t } from '../../i18n'

interface Props {
  song: Song
  isAdmin: boolean
  scores?: { count: number; full_combo: boolean } // recorded by Clone Hero
  detail?: ReactNode // in place of the badges, as for a play
  onShare: () => void
  // Editing and deleting, where the list offers them.
  manage?: {
    busy: boolean
    onEdit: () => void
    onDelete: () => void
  }
}

export default function LibraryRow({ song: listed, isAdmin, scores, detail, onShare, manage }: Props) {
  const song = asGenerated(listed, useGenerator())
  const meta = songMeta(song)

  return (
    <li className="card flex flex-col gap-2 p-3" data-row tabIndex={-1}>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2 sm:flex-nowrap">
        <CoverButton art={artUrl(song.id, song.file_hash)} item={{ key: songKey(song.id), title: song.title, artist: song.artist, source: songAudio(song.id) }} />
        <div className="flex min-w-0 flex-1 flex-col items-start gap-0.5">
          <p className="line-clamp-2 w-full font-semibold break-words" title={song.title}>{song.title}</p>
          <p className="max-w-full truncate text-sm">{song.artist}</p>
          {meta && <p className="w-full text-xs break-words text-muted">{meta}</p>}
        </div>
        {/* Under the text when narrow, beside it when there is room. */}
        <div className="basis-full empty:hidden sm:basis-auto">
          <SongDetail instruments={song.instruments} durationMs={song.duration_ms} incomplete={song.needs_downchart} />
        </div>
      </div>
      <div className="flex flex-wrap items-end justify-between gap-2">
        {detail ?? (
          <span className="flex flex-wrap gap-1 self-center">
            <span className="badge">{song.file_type === 'folder' ? t('song.folder') : song.file_type}</span>
            {scores && <span className="badge text-info">{t('scorecard.badge', { count: scores.count })}</span>}
            {scores?.full_combo && <span className="badge border-accent/50 text-accent">{t('scorecard.badgeFc')}</span>}
          </span>
        )}
        <div className="ml-auto flex flex-wrap justify-end gap-2 max-sm:w-full">
          <button className="btn-secondary px-3 text-sm max-sm:flex-1" data-focusable aria-label={t('scorecard.openFor', { title: song.title })} onClick={onShare}>{t('scorecard.open')}</button>
          {isAdmin && <GenerateButton song={song} />}
          {manage && (
            // Together, so that Delete never wraps to a line of its own.
            <div className="flex gap-2 max-sm:flex-1">
              <button className="btn-secondary px-3 text-sm max-sm:flex-1" data-focusable aria-label={t('edit.editNamed', { title: song.title })} disabled={manage.busy} onClick={manage.onEdit}>{t('edit.edit')}</button>
              <button className="btn-secondary px-3 text-sm text-danger max-sm:flex-1" data-focusable data-quick-delete aria-label={t('action.deleteNamed', { name: song.title })} disabled={manage.busy} onClick={manage.onDelete}>{t('action.delete')}</button>
            </div>
          )}
        </div>
      </div>
    </li>
  )
}
