import { api, type DeleteMode, type Song } from '../api'
import { t } from '../i18n'
import ConfirmDialog from './ConfirmDialog'

/** A song to be deleted once confirmed, and how this node deletes. */
export interface Doomed {
  song: Song
  mode: DeleteMode
}

// Read each time, as Settings may have changed it. Unknown: the stronger warning.
export const askDelete = async (song: Song): Promise<Doomed> => ({
  song,
  mode: await api.deleteMode().then((d) => d.mode, () => 'permanent' as const),
})

/** What to say once it is gone; a function, so that it follows the language. */
export const deletedText = ({ song, mode }: Doomed) => () => t(mode === 'recycle' ? 'library.recycled' : 'library.deleted', { title: song.title })

interface Props {
  doomed: Doomed
  busy: boolean
  onCancel: () => void
  onConfirm: () => void
}

export default function DeleteSongDialog({ doomed: { song, mode }, busy, onCancel, onConfirm }: Props) {
  return (
    <ConfirmDialog
      title={t('song.deleteTitle')}
      message={t(mode === 'recycle' ? 'song.recycleMessage' : 'song.deleteMessage', { title: song.title, artist: song.artist })}
      busy={busy}
      onCancel={onCancel}
      onConfirm={onConfirm}
    />
  )
}
