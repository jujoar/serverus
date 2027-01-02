import { useState, type FormEvent } from 'react'
import { api, type DeleteMode, type Song } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import ModalHeader from '../components/ModalHeader'
import PickButton from '../components/PickButton'
import { useSongVideo } from '../hooks/songVideo'
import { useModal } from '../hooks/useModal'
import { formatBytes, t } from '../i18n'
import ConfirmDialog from './ConfirmDialog'

/** Attaches, times and removes the background video of a folder song. */
export default function VideoDialog({ song, onClose }: { song: Song; onClose: () => void }) {
  const ref = useModal()
  const editor = useSongVideo(song)
  const [removing, setRemoving] = useState<DeleteMode>()
  const { video, percent, busy } = editor
  const packed = song.file_type === 'sng'

  function submit(e: FormEvent) {
    e.preventDefault()
    if (video) editor.saveStart()
  }

  // Read each time, as Settings may have changed it. Unknown: the stronger warning.
  const askRemove = () => void api.deleteMode().then((d) => d.mode, () => 'permanent' as const).then(setRemoving)

  return (
    // Not the close of the confirmation inside, which React lets bubble here.
    <dialog ref={ref} aria-modal="true" onClose={(e) => e.target === e.currentTarget && onClose()} aria-labelledby="video-title" className="modal editor-modal">
      <div className="flex flex-col gap-3" data-video-dialog>
        <ModalHeader id="video-title" title={t('video.title')} onClose={() => ref.current?.close()} />
        <p className="-mt-2 break-words text-muted">{song.title}</p>
        <ErrorBanner message={editor.error} onDismiss={editor.dismiss} />
        {packed ? (
          <p className="notice">{t('video.sng')}</p>
        ) : (
          <>
            <p className={`text-sm break-words ${video ? 'font-mono' : 'text-muted'}`} data-video-current>
              {video ? t('video.current', { name: video.name, size: formatBytes(video.size) }) : t('video.none')}
            </p>
            <form noValidate className="flex flex-col gap-2" onSubmit={submit}>
              <label className="field">
                {t('video.start')}
                {/* Not type="number", which drops what it cannot read. */}
                <input className={`input ${editor.invalid ? 'border-danger' : ''}`} data-focusable type="text" name="video_start_time" aria-invalid={editor.invalid} aria-describedby="video-start-hint" value={editor.start} onChange={(e) => editor.setStart(e.target.value)} />
                {editor.invalid && <span role="alert" className="font-normal text-danger">{t('video.startInvalid')}</span>}
                <span id="video-start-hint" className="font-normal text-muted">{t('video.startHint')}</span>
              </label>
              {video && <button type="submit" className="btn-primary" data-focusable aria-disabled={busy || undefined}>{t('video.saveStart')}</button>}
            </form>
            <div className="flex flex-wrap gap-2">
              <PickButton accept=".mp4,.webm,.ogv,.avi" busy={busy} className={`${video ? 'btn-secondary' : 'btn-primary'} flex-1`} onPick={(files) => editor.add(files[0])}>
                {t(video ? 'video.replace' : 'video.add')}
              </PickButton>
              {video && (
                <button type="button" className="btn-secondary flex-1 text-danger" data-focusable data-video-remove aria-disabled={busy || undefined} onClick={() => !busy && askRemove()}>{t('video.remove')}</button>
              )}
            </div>
            <p className="text-xs text-muted">{t('video.formats')}</p>
            {percent !== undefined && (
              <div className="flex flex-col gap-1 text-sm">
                <p>{percent < 100 ? t('video.uploading', { percent }) : t('video.saving')}</p>
                <progress className="meter" max={100} value={percent < 100 ? percent : undefined} aria-label={t('video.saving')} />
              </div>
            )}
            <p className="text-xs text-muted">{t('merge.meshNote')}</p>
          </>
        )}
        {/* Always there: a live region that appears with its text may go unread. */}
        <p role="status" className={editor.notice ? 'text-success' : 'sr-only'}>{editor.notice}</p>
        {/* Closing while a file goes up cancels it. */}
        <button type="button" data-focusable className="btn-secondary" onClick={() => ref.current?.close()}>{t(percent !== undefined && percent < 100 ? 'action.cancel' : 'action.close')}</button>
      </div>
      {removing && (
        <ConfirmDialog
          title={t('video.removeTitle')} message={t(removing === 'recycle' ? 'video.recycleMessage' : 'video.deleteMessage', { title: song.title })}
          confirmLabel={t('action.remove')} busy={busy} onCancel={() => setRemoving(undefined)}
          onConfirm={() => { editor.remove(); setRemoving(undefined) }}
        />
      )}
    </dialog>
  )
}
