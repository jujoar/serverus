import Switch from '../../components/Switch'
import { NAV_TABS, useNavTabs } from '../../hooks/useNavTabs'
import { t } from '../../i18n'

/** Which views this device pins to its main bar. All of them stay in the menu. */
export default function NavTabs() {
  const [shown, show] = useNavTabs()

  return (
    <div className="card flex flex-col gap-2" data-nav-tabs>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('nav.quick')}</h3>
        <span className="badge">{t('common.thisDevice')}</span>
      </div>
      <p className="text-sm text-muted">{t('nav.quickHint')}</p>
      <div className="flex flex-col">
        {NAV_TABS.map((tab) => {
          const on = shown.includes(tab)
          const last = on && shown.length === 1
          return (
            <Switch key={tab} checked={on} disabled={last} hint={last ? t('nav.lastTab') : undefined} onChange={(next) => show(tab, next)}>
              {t(`tabs.${tab}`)}
            </Switch>
          )
        })}
      </div>
    </div>
  )
}
