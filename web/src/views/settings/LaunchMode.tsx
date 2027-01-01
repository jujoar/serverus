import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import { useLaunchMode } from '../../hooks/useLaunchMode'
import { t } from '../../i18n'

const MODES = ['browser', 'app', 'kiosk'] as const

/** How Serverus opens on the computer it runs on; admins only. */
export default function LaunchMode() {
  const { setting, choose, error, saved } = useLaunchMode()
  if (!setting?.supported) return error ? <p role="alert" className="notice text-sm">{error}</p> : null

  return (
    <div className="card flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('settings.launch')}</h3>
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      <div onKeyDown={arrowKeys}>
        <Segmented label={t('settings.launch')} options={MODES.map((id) => [id, t(`launch.${id}`)] as const)} value={setting.mode} onChange={(mode) => void choose(mode)} />
      </div>
      <p className="text-sm text-muted">{t('settings.launchHint')}</p>
      {!setting.native && <p className="notice text-sm">{t('settings.launchNoWebView2')}</p>}
      {error && <p role="alert" className="notice text-sm">{error}</p>}
      <p role="status" className="sr-only">{saved && t('settings.launchSaved')}</p>
    </div>
  )
}
