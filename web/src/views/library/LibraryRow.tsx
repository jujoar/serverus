import type { ReactNode } from 'react'
import { artUrl, songAudio, type Song } from '../../api'
import CoverButton from '../../components/CoverButton'
import { songKey } from '../../hooks/player'
import { t } from '../../i18n'

interface Props {
  song: Song
  scores?: { count: number; full_combo: boolean } // recorded by Clone Hero
  detail?: ReactNode // in place of the badges, as for a play
  onShare: () => void
  // What an admin may do with the song; absent for others.
  admin?: {
    writable: boolean // difficulties can be generated on this node
    busy: boolean
    onGenerate: () => void
    onEdit: () => void
    onDelete: () => void
  }
}

export default function LibraryRow({ song, scores, detail, onShare, admin }: Props) {
  const meta = [song.album, song.year, song.charter && t('song.chartedBy', { charter: song.charter })].filter(Boolean)

  return (
    <li className="card flex flex-wrap items-center gap-3 p-3 sm:flex-nowrap" data-row tabIndex={-1}>
      <CoverButton art={artUrl(song.id, song.file_hash)} item={{ key: songKey(song.id), title: song.title, artist: song.artist, source: songAudio(song.id) }} />
      <div className="flex min-w-0 flex-1 flex-col items-start">
        <p className="max-w-full truncate font-semibold" title={song.title}>{song.title}</p>
        <p className="max-w-full truncate text-sm">{song.artist}</p>
        {meta.length > 0 && <p className="max-w-full truncate text-xs text-muted" title={meta.join(' · ')}>{meta.join(' · ')}</p>}
        {detail ?? (
          <span className="mt-1 flex flex-wrap gap-1">
            <span className="badge">{song.file_type === 'folder' ? t('song.folder') : song.file_type}</span>
            {scores && <span className="badge text-info">{t('scorecard.badge', { count: scores.count })}</span>}
            {scores?.full_combo && <span className="badge border-accent/50 text-accent">{t('scorecard.badgeFc')}</span>}
          </span>
        )}
      </div>
      <div className={`flex basis-full flex-wrap gap-2 sm:basis-auto ${admin ? 'sm:grid sm:w-72 sm:shrink-0 sm:grid-cols-2' : 'sm:flex-col'}`}>
        <button className="btn-secondary flex-1 px-3 text-sm" data-focusable aria-label={t('scorecard.openFor', { title: song.title })} onClick={onShare}>{t('scorecard.open')}</button>
        {admin && (
          <>
            {admin.writable && (
              <button className="btn-secondary flex-1 px-3 text-sm" data-focusable aria-label={t('library.generateFor', { title: song.title })} disabled={admin.busy} onClick={admin.onGenerate}>{t('library.generate')}</button>
            )}
            <button className="btn-secondary flex-1 px-3 text-sm" data-focusable aria-label={t('edit.editNamed', { title: song.title })} disabled={admin.busy} onClick={admin.onEdit}>{t('edit.edit')}</button>
            <button className="btn-secondary flex-1 px-3 text-sm text-danger" data-focusable data-quick-delete aria-label={t('action.deleteNamed', { name: song.title })} disabled={admin.busy} onClick={admin.onDelete}>{t('action.delete')}</button>
          </>
        )}
      </div>
    </li>
  )
}
