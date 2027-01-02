import { useEffect, useState } from 'react'
import { api, type DeleteMode, type Visual, type VisualCategory } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
import PickButton from '../components/PickButton'
import Segmented from '../components/Segmented'
import { arrowKeys } from '../hooks/arrowKeys'
import { useVisuals } from '../hooks/useVisuals'
import { t } from '../i18n'
import ConfirmDialog from './ConfirmDialog'
import MergeDialog from './visuals/MergeDialog'
import UploadStatus from './visuals/UploadStatus'
import VisualCard from './visuals/VisualCard'

const CATEGORIES: VisualCategory[] = ['highways', 'video_backgrounds', 'image_backgrounds']
const VIDEOS = '.mp4,.webm,.ogv'
const IMAGES = '.png,.jpg,.jpeg,.webp'
// What each takes; the server checks it again.
const ACCEPT: Record<VisualCategory, string> = {
  highways: `${IMAGES},${VIDEOS}`,
  video_backgrounds: `${VIDEOS},.avi,.mpeg`,
  image_backgrounds: IMAGES,
}

export default function VisualsView({ isAdmin, writable }: { isAdmin: boolean; writable: boolean }) {
  const { data, error, notice, busy, uploads, add, remove, retry, dismiss } = useVisuals()
  const [category, setCategory] = useState<VisualCategory>('highways')
  const [doomed, setDoomed] = useState<{ visual: Visual; mode: DeleteMode }>()
  const [merging, setMerging] = useState(false)
  useEffect(() => setDoomed(undefined), [category])

  // Read each time, as Settings may have changed it. Unknown: the stronger warning.
  const askDelete = (visual: Visual) =>
    void api.deleteMode().then((d) => d.mode, () => 'permanent' as const).then((mode) => setDoomed({ visual, mode }))

  const shown = data?.categories[category] ?? []
  return (
    <section className="flex flex-col gap-3" aria-labelledby="visuals-title">
      <div className="flex flex-wrap items-center gap-2">
        <h2 id="visuals-title" className="mr-auto text-xl font-bold">{t('tabs.Visuals')}</h2>
        {isAdmin && (
          <>
            <PickButton accept={ACCEPT[category]} multiple className="btn-secondary px-3" onPick={(files) => add(category, files)}>
              <Icon name="upload" />
              {t('import.button')}
            </PickButton>
            {writable && (
              <button type="button" className="btn-secondary px-3" data-focusable aria-haspopup="dialog" data-merge onClick={() => setMerging(true)}>{t('merge.title')}</button>
            )}
          </>
        )}
      </div>
      <div onKeyDown={arrowKeys}>
        <Segmented label={t('visuals.category')} className="grid-cols-1 min-[30rem]:grid-cols-3" options={CATEGORIES.map((id) => [id, t(`visuals.${id}`)] as const)} value={category} onChange={setCategory} />
      </div>
      <ErrorBanner message={error} onDismiss={dismiss} onRetry={retry} />
      <UploadStatus uploads={uploads} />
      <p role="status" className={notice ? 'text-success' : 'sr-only'}>{notice?.text()}</p>
      {!data && !error && <p>{t('common.loading')}</p>}
      {data?.folder === 'missing' && (
        <div className="notice text-sm">
          <p className="font-semibold">{t('visuals.noFolder')}</p>
          {isAdmin && <p>{t('visuals.folderHint')}</p>}
        </div>
      )}
      {data && <p className="eyebrow">{t('visuals.count', { count: shown.length })}</p>}
      {data && !shown.length && <p className="card text-muted">{t('visuals.empty')}</p>}
      <ul className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,14rem),1fr))] gap-2" aria-label={t(`visuals.${category}`)}>
        {shown.map((visual) => (
          <VisualCard key={visual.id} visual={visual} contain={category === 'highways'} busy={busy} onDelete={isAdmin ? askDelete : undefined} />
        ))}
      </ul>
      {doomed && (
        <ConfirmDialog
          title={t('visuals.deleteTitle')}
          message={t(doomed.mode === 'recycle' ? 'visuals.recycleMessage' : 'visuals.deleteMessage', { name: doomed.visual.name })}
          busy={busy} onCancel={() => setDoomed(undefined)}
          onConfirm={() => { void remove(category, doomed.visual); setDoomed(undefined) }}
        />
      )}
      {merging && <MergeDialog onClose={() => setMerging(false)} />}
    </section>
  )
}
