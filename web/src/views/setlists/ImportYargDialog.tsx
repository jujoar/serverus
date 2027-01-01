import { useRef, useState } from 'react'
import Check from '../../components/Check'
import ModalHeader from '../../components/ModalHeader'
import { useModal } from '../../hooks/useModal'
import { formatNumber, t } from '../../i18n'

interface Props {
  playlists: number // that Serverus does not have
  favorites: number // songs of YARG's favorites not copied yet
  onClose: () => void
  onImport: (favorites: boolean) => void
}

/** Confirms an import from YARG. Its favorites are only copied if asked for. */
export default function ImportYargDialog({ playlists, favorites, onClose, onImport }: Props) {
  const cancel = useRef<HTMLButtonElement>(null)
  const ref = useModal(cancel)
  const [wanted, setWanted] = useState(false)
  const nothing = playlists === 0 && !wanted
  const label = t('setlists.importFavorites', { count: favorites })

  return (
    <dialog ref={ref} aria-modal="true" onClose={onClose} aria-labelledby="import-yarg-title" className="modal">
      <div className="flex flex-col gap-3">
        <ModalHeader id="import-yarg-title" title={t('setlists.importYarg')} onClose={() => ref.current?.close()} />
        {playlists > 0 && <p className="text-sm break-words">{t('setlists.importYargMessage', { count: formatNumber(playlists) })}</p>}
        {favorites > 0 && (
          <div className="flex flex-col gap-1">
            <Check checked={wanted} label={label} className="min-h-11 justify-start text-left" onClick={() => setWanted(!wanted)}>
              <span className="min-w-0 break-words">{label}</span>
            </Check>
            <p className="text-xs break-words text-muted">{t('setlists.favoritesHint')}</p>
          </div>
        )}
        <div className="grid grid-cols-2 gap-2">
          <button ref={cancel} type="button" className="btn-secondary" data-focusable onClick={() => ref.current?.close()}>{t('action.cancel')}</button>
          <button type="button" className="btn-primary" data-focusable data-confirm-import aria-disabled={nothing || undefined} onClick={() => { if (!nothing) { onImport(wanted); ref.current?.close() } }}>{t('setlists.confirmImport')}</button>
        </div>
      </div>
    </dialog>
  )
}
