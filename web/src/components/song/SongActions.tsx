import { useContext } from 'react'
import type { Song } from '../../api'
import { AddToSetlist } from '../../hooks/addToSetlist'
import { EditVideo } from '../../hooks/songVideo'
import { t } from '../../i18n'
import GenerateButton from './GenerateButton'

interface Props {
  song: Song
  isAdmin: boolean
  onShare?: () => void // the score card, where the list offers it
  // Editing and deleting, where the list offers them.
  manage?: {
    busy: boolean
    onEdit: () => void
    onDelete: () => void
  }
}

/** What can be done with a library song, alike in every list of them. */
export default function SongActions({ song, isAdmin, onShare, manage }: Props) {
  const addToSetlist = useContext(AddToSetlist)
  const editVideo = useContext(EditVideo)

  return (
    <div className="ml-auto flex flex-wrap justify-end gap-2 max-sm:w-full">
      {onShare && (
        <button className="btn-secondary px-3 text-sm max-sm:flex-1" data-focusable aria-label={t('scorecard.openFor', { title: song.title })} onClick={onShare}>{t('scorecard.open')}</button>
      )}
      {addToSetlist && (
        <button type="button" className="btn-secondary px-3 text-sm max-sm:flex-1" data-focusable aria-haspopup="dialog" aria-label={t('setlists.addFor', { title: song.title })} onClick={() => addToSetlist(song)}>{t('setlists.add')}</button>
      )}
      {editVideo && (
        <button type="button" className="btn-secondary px-3 text-sm max-sm:flex-1" data-focusable data-video aria-haspopup="dialog" aria-label={t('video.manageFor', { title: song.title })} onClick={() => editVideo(song)}>{t('video.manage')}</button>
      )}
      {isAdmin && <GenerateButton song={song} />}
      {manage && (
        // Together, so that Delete never wraps to a line of its own.
        <div className="flex gap-2 max-sm:flex-1">
          <button className="btn-secondary px-3 text-sm max-sm:flex-1" data-focusable aria-label={t('edit.editNamed', { title: song.title })} disabled={manage.busy} onClick={manage.onEdit}>{t('edit.edit')}</button>
          <button className="btn-secondary px-3 text-sm text-danger max-sm:flex-1" data-focusable data-quick-delete aria-label={t('action.deleteNamed', { name: song.title })} disabled={manage.busy} onClick={manage.onDelete}>{t('action.delete')}</button>
        </div>
      )}
    </div>
  )
}
