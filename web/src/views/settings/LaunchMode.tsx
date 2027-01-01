import Icon from '../../components/Icon'
import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import { useLaunchMode } from '../../hooks/useLaunchMode'
import { t } from '../../i18n'

const MODES = ['browser', 'app', 'kiosk'] as const

/** How Serverus opens on the computer it runs on; admins only. */
export default function LaunchMode() {
  const { setting, selected, changed, restart, error, choose, apply } = useLaunchMode()
  if (!setting?.supported || !selected) return error ? <p role="alert" className="notice text-sm">{error}</p> : null
  const restarting = restart === 'restarting'

  return (
    <div className="card flex flex-col gap-3" data-launch-mode>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('settings.launch')}</h3>
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      <div onKeyDown={arrowKeys}>
        <Segmented label={t('settings.launch')} options={MODES.map((id) => [id, t(`launch.${id}`)] as const)} value={selected} onChange={choose} />
      </div>
      <p className="text-sm text-muted">{t('settings.launchHint')}</p>
      {!setting.native && <p className="notice text-sm">{t('settings.launchNoWebView2')}</p>}
      {error && <p role="alert" className="notice text-sm">{error}</p>}
      {restart === 'lost' && <p role="alert" className="notice text-sm">{t('settings.launchLost')}</p>}
      <div className="flex flex-wrap items-center justify-end gap-3">
        {/* Always there: a live region that appears with its text may go unread. */}
        <p role="status" className={restarting || restart === 'restarted' ? `mr-auto flex min-w-0 items-center gap-2 text-sm ${restarting ? 'text-warning' : 'text-success'}` : 'sr-only'}>
          {restarting && <Icon name="refresh" className="size-4 shrink-0 animate-spin" />}
          {restarting ? t('settings.launchRestarting') : restart === 'restarted' ? t('settings.launchRestarted') : ''}
        </p>
        {/* aria-disabled rather than disabled, which would drop the focus. */}
        <button type="button" className="btn-primary max-sm:w-full" data-focusable data-apply aria-label={t('settings.launchApplyLabel')} aria-disabled={!changed || restarting || undefined} onClick={() => void apply()}>
          {t('settings.launchApply')}
        </button>
      </div>
    </div>
  )
}
