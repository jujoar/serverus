import Switch from '../../components/Switch'
import { useLauncherSettings, type Launcher as LauncherState } from '../../hooks/useLauncher'
import { t } from '../../i18n'
import Hotkey from './Hotkey'

/** The launcher switch and global shortcut of the Serverus PC; admins only. */
export default function Launcher({ launcher }: { launcher: LauncherState }) {
  const { error, saved, save } = useLauncherSettings(launcher)
  const data = launcher.data
  if (!data) return launcher.error ? <p role="alert" className="notice text-sm">{launcher.error}</p> : null
  if (!data.supported) return null

  return (
    <div className="card flex flex-col gap-3" data-launcher>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('launcher.settings')}</h3>
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      <div className="-mx-2" data-launcher-toggle>
        <Switch checked={data.enabled} hint={t('launcher.enableHint')} onChange={(enabled) => void save({ enabled })}>{t('launcher.enable')}</Switch>
      </div>
      <hr className="border-line" />
      <Hotkey hotkey={data.hotkey} save={save} />
      {error && <p role="alert" className="notice text-sm">{error}</p>}
      <p role="status" className="sr-only">{saved && t('launcher.saved')}</p>
    </div>
  )
}
