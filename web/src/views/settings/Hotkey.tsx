import { codeText, type HotkeySetting, type LauncherChange } from '../../api'
import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import { t } from '../../i18n'

/** The shortcut that shows and hides Serverus on its PC. */
export default function Hotkey({ hotkey, save }: { hotkey: HotkeySetting; save: (change: LauncherChange) => Promise<void> }) {
  if (!hotkey.supported) return null
  const status = !hotkey.enabled ? t('hotkey.off') : hotkey.registered ? t('hotkey.active', { combo: hotkey.combo }) : (codeText(hotkey.error ?? '') ?? t('code.hotkey_failed'))

  return (
    <div className="flex flex-col gap-2" data-hotkey>
      <h4 className="font-semibold">{t('hotkey.title')}</h4>
      <div onKeyDown={arrowKeys} data-hotkey-toggle>
        <Segmented label={t('hotkey.title')} options={[['off', t('update.off')], ['on', t('update.on')]]} value={hotkey.enabled ? 'on' : 'off'} onChange={(v) => void save({ hotkey_enabled: v === 'on' })} />
      </div>
      <div className="flex flex-col gap-1" onKeyDown={arrowKeys} data-hotkey-combos>
        <span className="text-sm font-semibold">{t('hotkey.combo')}</span>
        {/* Choosing the one already chosen asks Windows again. */}
        <Segmented label={t('hotkey.combo')} options={hotkey.combos.map((c) => [c, c] as const)} value={hotkey.combo} className="grid-cols-1 min-[30rem]:grid-cols-2" onChange={(combo) => void save({ hotkey: combo })} />
      </div>
      <p role="status" data-hotkey-status className={`text-sm font-semibold ${!hotkey.enabled ? 'text-muted' : hotkey.registered ? 'text-success' : 'text-warning'}`}>{status}</p>
      <p className="text-sm text-muted">{t('hotkey.hint')}</p>
      <p className="text-sm text-muted">{t('hotkey.notes')}</p>
      {!hotkey.window && <p className="notice text-sm">{t('hotkey.noWindow')}</p>}
    </div>
  )
}
