import DownchartSetting from '../../components/DownchartSetting'
import { arrowKeys } from '../../hooks/arrowKeys'
import { t } from '../../i18n'

export default function Difficulties() {
  return (
    <div className="card flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('downchart.missing')}</h3>
        <span className="badge">{t('common.thisDevice')}</span>
      </div>
      <p className="text-sm text-muted">{t('settings.difficultiesHint')}</p>
      <div onKeyDown={arrowKeys}>
        <DownchartSetting />
      </div>
    </div>
  )
}
