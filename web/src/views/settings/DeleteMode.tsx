import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import { useDeleteMode } from '../../hooks/useDeleteMode'
import { t } from '../../i18n'

const MODES = ['recycle', 'permanent'] as const

/** What deleting a song does on this node; admins only. */
export default function DeleteMode() {
  const { mode, choose, error, saved } = useDeleteMode()

  return (
    <div className="card flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('settings.deletion')}</h3>
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      {mode && (
        <div onKeyDown={arrowKeys}>
          <Segmented label={t('settings.deletion')} options={MODES.map((id) => [id, t(`deletion.${id}`)] as const)} value={mode} onChange={(next) => void choose(next)} />
        </div>
      )}
      <p className="text-sm text-muted">{t('settings.deletionHint')}</p>
      {error && <p role="alert" className="notice text-sm">{error}</p>}
      <p role="status" className="sr-only">{saved && t('settings.deletionSaved')}</p>
    </div>
  )
}
