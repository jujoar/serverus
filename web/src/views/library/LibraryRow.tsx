import { artUrl, songAudio, type Song } from '../../api'
import CoverButton from '../../components/CoverButton'
import { songKey } from '../../hooks/player'
import { t } from '../../i18n'

interface Props {
  song: Song
  isAdmin: boolean
  writable: boolean // difficulties can be generated on this node
  busy: boolean
  scores?: { count: number; full_combo: boolean } // recorded by Clone Hero
  onShare: () => void
  onGenerate: () => void
  onEdit: () => void
  onDelete: () => void
}

export default function LibraryRow({ song, isAdmin, writable, busy, scores, onShare, onGenerate, onEdit, onDelete }: Props) {
  const meta = [song.album, song.year, song.charter && t('song.chartedBy', { charter: song.charter })].filter(Boolean)

  return (
    <li className="card flex flex-wrap items-center gap-3 p-3 sm:flex-nowrap" data-row tabIndex={-1}>
      <CoverButton art={artUrl(song.id, song.file_hash)} item={{ key: songKey(song.id), title: song.title, artist: song.artist, source: songAudio(song.id) }} />
      <div className="flex min-w-0 flex-1 flex-col items-start">
        <p className="max-w-full truncate font-semibold" title={song.title}>{song.title}</p>
        <p className="max-w-full truncate text-sm">{song.artist}</p>
        {meta.length > 0 && <p className="max-w-full truncate text-xs text-muted" title={meta.join(' · ')}>{meta.join(' · ')}</p>}
        <span className="mt-1 flex flex-wrap gap-1">
          <span className="badge">{song.file_type === 'folder' ? t('song.folder') : song.file_type}</span>
          {scores && <span className="badge text-info">{t('scorecard.badge', { count: scores.count })}</span>}
          {scores?.full_combo && <span className="badge border-accent/50 text-accent">{t('scorecard.badgeFc')}</span>}
        </span>
      </div>
      <div className={`flex basis-full flex-wrap gap-2 sm:basis-auto ${isAdmin ? 'sm:grid sm:w-80 sm:shrink-0 sm:grid-cols-2' : 'sm:flex-col'}`}>
        <button className="btn-secondary flex-1 px-3 text-sm" data-focusable aria-label={t('scorecard.openFor', { title: song.title })} onClick={onShare}>{t('scorecard.open')}</button>
        {isAdmin && (
          <>
          {writable && (
            <button className="btn-secondary flex-1 px-3 text-sm" data-focusable aria-label={t('library.generateFor', { title: song.title })} disabled={busy} onClick={onGenerate}>{t('library.generate')}</button>
          )}
          <button className="btn-secondary flex-1 px-3 text-sm" data-focusable aria-label={t('edit.editNamed', { title: song.title })} disabled={busy} onClick={onEdit}>{t('edit.edit')}</button>
          <button className="btn-secondary flex-1 px-3 text-sm text-danger" data-focusable data-quick-delete aria-label={t('action.deleteNamed', { name: song.title })} disabled={busy} onClick={onDelete}>{t('action.delete')}</button>
          </>
        )}
      </div>
    </li>
  )
}
