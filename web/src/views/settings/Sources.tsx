import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import { useSourceSetting } from '../../hooks/useSources'
import { t } from '../../i18n'

/** The search sources of this node; admins only. */
export default function Sources() {
  const { enabled, choose, error, saved } = useSourceSetting()

  return (
    <div className="card flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('settings.sources')}</h3>
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      <p className="font-semibold">{t('sources.rhythmverse')}</p>
      {enabled !== undefined && (
        <div onKeyDown={arrowKeys}>
          <Segmented label={t('sources.rhythmverse')} options={[['on', t('update.on')], ['off', t('update.off')]]} value={enabled ? 'on' : 'off'} onChange={(v) => void choose(v === 'on')} />
        </div>
      )}
      <p className="notice text-sm">{t('sources.rhythmverseHint')}</p>
      <p className="text-sm text-muted">{t('sources.enchorHint')}</p>
      {error && <p role="alert" className="notice text-sm">{error}</p>}
      <p role="status" className="sr-only">{saved && t('sources.saved')}</p>
    </div>
  )
}
