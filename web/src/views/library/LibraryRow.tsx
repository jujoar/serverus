import { artUrl, songAudio, type Song } from '../../api'
import CoverButton from '../../components/CoverButton'
import { songKey } from '../../hooks/player'
import { t } from '../../i18n'

interface Props {
  song: Song
  isAdmin: boolean
  writable: boolean // difficulties can be generated on this node
  busy: boolean
  onGenerate: () => void
  onEdit: () => void
  onDelete: () => void
}

export default function LibraryRow({ song, isAdmin, writable, busy, onGenerate, onEdit, onDelete }: Props) {
  const meta = [song.album, song.year, song.charter && t('song.chartedBy', { charter: song.charter })].filter(Boolean)

  return (
    <li className="card flex flex-wrap items-center gap-3 p-3 sm:flex-nowrap" data-row tabIndex={-1}>
      <CoverButton art={artUrl(song.id, song.file_hash)} item={{ key: songKey(song.id), title: song.title, artist: song.artist, source: songAudio(song.id) }} />
      <div className="flex min-w-0 flex-1 flex-col items-start">
        <p className="max-w-full truncate font-semibold" title={song.title}>{song.title}</p>
        <p className="max-w-full truncate text-sm">{song.artist}</p>
        {meta.length > 0 && <p className="max-w-full truncate text-xs text-muted" title={meta.join(' · ')}>{meta.join(' · ')}</p>}
        <span className="badge mt-1">{song.file_type === 'folder' ? t('song.folder') : song.file_type}</span>
      </div>
      {isAdmin && (
        <div className="flex basis-full flex-wrap gap-2 sm:basis-auto sm:flex-col">
          {writable && (
            <button className="btn-secondary flex-1 px-3 text-sm sm:max-w-44" data-focusable aria-label={t('library.generateFor', { title: song.title })} disabled={busy} onClick={onGenerate}>{t('library.generate')}</button>
          )}
          <button className="btn-secondary ml-auto px-3 text-sm sm:ml-0" data-focusable aria-label={t('edit.editNamed', { title: song.title })} disabled={busy} onClick={onEdit}>{t('edit.edit')}</button>
          <button className="btn-secondary px-3 text-sm text-danger" data-focusable data-quick-delete aria-label={t('action.deleteNamed', { name: song.title })} disabled={busy} onClick={onDelete}>{t('action.delete')}</button>
        </div>
      )}
    </li>
  )
}
