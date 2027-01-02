import { codeText, type HotkeySetting, type LauncherChange } from '../../api'
import Dropdown from '../../components/Dropdown'
import Switch from '../../components/Switch'
import { t } from '../../i18n'

/** The shortcut that shows and hides Serverus on its PC. */
export default function Hotkey({ hotkey, save }: { hotkey: HotkeySetting; save: (change: LauncherChange) => Promise<void> }) {
  if (!hotkey.supported) return null
  const status = !hotkey.enabled ? t('hotkey.off') : hotkey.registered ? t('hotkey.active', { combo: hotkey.combo }) : (codeText(hotkey.error ?? '') ?? t('code.hotkey_failed'))

  return (
    <div className="flex flex-col gap-2" data-hotkey>
      <div className="-mx-2" data-hotkey-toggle>
        <Switch checked={hotkey.enabled} hint={t('hotkey.hint')} onChange={(on) => void save({ hotkey_enabled: on })}>{t('hotkey.title')}</Switch>
      </div>
      {/* Not there at all while off, so that the D-pad does not stop at it. */}
      {hotkey.enabled && (
        <div className="reveal flex flex-col gap-1" data-hotkey-combos>
          <span id="hotkey-combo-label" className="text-sm font-semibold">{t('hotkey.combo')}</span>
          {/* Choosing the one already chosen asks Windows again. */}
          <Dropdown labelledBy="hotkey-combo-label" options={hotkey.combos.map((c) => ({ id: c, label: c }))} value={hotkey.combo} onSelect={(combo) => void save({ hotkey: combo })} />
        </div>
      )}
      <p role="status" data-hotkey-status className={`text-sm font-semibold ${!hotkey.enabled ? 'text-muted' : hotkey.registered ? 'text-success' : 'text-warning'}`}>{status}</p>
      <p className="text-sm text-muted">{t('hotkey.notes')}</p>
      {!hotkey.window && <p className="notice text-sm">{t('hotkey.noWindow')}</p>}
    </div>
  )
}
