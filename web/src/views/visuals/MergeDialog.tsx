import { useState, type FormEvent } from 'react'
import ErrorBanner from '../../components/ErrorBanner'
import ModalHeader from '../../components/ModalHeader'
import PickButton from '../../components/PickButton'
import { useMergeZip } from '../../hooks/useMergeZip'
import { useModal } from '../../hooks/useModal'
import { t } from '../../i18n'
import MergeProgress from './MergeProgress'
import MergeReport from './MergeReport'

/** Adds the videos of a pack to the songs already in the library. */
export default function MergeDialog({ onClose }: { onClose: () => void }) {
  const ref = useModal()
  const merge = useMergeZip()
  const [path, setPath] = useState('')
  const { preview, job, percent, reading, running } = merge
  const blocked = reading || running
  const count = preview ? preview.matched - (merge.overwrite ? 0 : preview.with_video) : 0

  function submit(e: FormEvent) {
    e.preventDefault()
    // Quotes come along when a path is copied from the file manager.
    const clean = path.trim().replace(/^"|"$/g, '')
    if (clean) void merge.fromPath(clean)
  }

  return (
    <dialog ref={ref} aria-modal="true" onClose={onClose} aria-labelledby="merge-title" className="modal editor-modal">
      <div className="flex flex-col gap-3">
        <ModalHeader id="merge-title" title={t('merge.title')} onClose={() => ref.current?.close()} />
        <p className="text-sm text-muted">{t('merge.intro')}</p>
        <p className="notice text-sm">{t('merge.meshNote')}</p>
        <ErrorBanner message={merge.error} />
        {!running && (
          <>
            <form className="flex flex-col gap-2" onSubmit={submit}>
              <label className="field">
                {t('merge.path')}
                <input className="input font-mono" data-focusable spellCheck={false} placeholder="D:\Packs\videos.zip" value={path} onChange={(e) => setPath(e.target.value)} />
              </label>
              <button type="submit" className="btn-secondary" data-focusable aria-disabled={blocked || undefined}>{t('merge.preview')}</button>
            </form>
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-sm text-muted">{t('merge.or')}</span>
              <PickButton accept=".zip" busy={blocked} onPick={(files) => void merge.fromFile(files[0])}>{t('merge.choose')}</PickButton>
            </div>
          </>
        )}
        <p role="status" className={reading ? 'text-sm text-muted' : 'sr-only'}>
          {reading && (percent === undefined ? t('merge.reading') : t('merge.uploading', { percent }))}
        </p>
        {reading && <progress className="meter" max={100} value={percent} aria-label={t('merge.reading')} />}
        {preview && <MergeReport preview={preview} overwrite={merge.overwrite} onOverwrite={merge.setOverwrite} />}
        {job && <MergeProgress job={job} />}
        <div className="flex gap-2">
          <button type="button" data-focusable className="btn-secondary flex-1" onClick={() => ref.current?.close()}>{t('action.close')}</button>
          {preview && count > 0 && (
            <button type="button" data-focusable data-apply className="btn-primary flex-1" onClick={() => void merge.apply()}>{t('merge.apply', { count })}</button>
          )}
        </div>
      </div>
    </dialog>
  )
}
