import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import { useLauncherSettings, type Launcher as LauncherState } from '../../hooks/useLauncher'
import { t } from '../../i18n'
import Hotkey from './Hotkey'
import LauncherGame from './LauncherGame'

/** The games and global shortcut of the Serverus PC; admins only. */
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
      <div className="flex flex-col gap-1" onKeyDown={arrowKeys} data-launcher-toggle>
        <span className="text-sm font-semibold">{t('launcher.enable')}</span>
        <Segmented label={t('launcher.enable')} options={[['off', t('update.off')], ['on', t('update.on')]]} value={data.enabled ? 'on' : 'off'} onChange={(v) => void save({ enabled: v === 'on' })} />
      </div>
      <p className="text-sm text-muted">{t('launcher.enableHint')}</p>
      {data.games.map((game) => (
        <LauncherGame key={game.id} game={game} save={save} />
      ))}
      <hr className="border-line" />
      <Hotkey hotkey={data.hotkey} save={save} />
      {error && <p role="alert" className="notice text-sm">{error}</p>}
      <p role="status" className="sr-only">{saved && t('launcher.saved')}</p>
    </div>
  )
}
