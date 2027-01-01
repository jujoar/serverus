import ControllerGlyph from '../../components/controller/ControllerGlyph'
import Segmented from '../../components/Segmented'
import { BUTTON } from '../../gamepad/buttons'
import { FAMILIES } from '../../gamepad/family'
import { arrowKeys } from '../../hooks/arrowKeys'
import { usePadStatus } from '../../hooks/padStatus'
import { ICON_CHOICES, useControllerFamily, useControllerIcons } from '../../hooks/useControllerIcons'
import { t } from '../../i18n'

const FACE = [BUTTON.a, BUTTON.b, BUTTON.x, BUTTON.y]

/** Whose buttons this device's controller bar draws. */
export default function ControllerIcons() {
  const [choice, choose] = useControllerIcons()
  const { connected, detected } = usePadStatus()
  const family = useControllerFamily()
  const auto = connected ? t('controller.auto', { family: FAMILIES[detected] }) : t('scale.auto')

  return (
    <div className="card flex flex-col gap-3" data-controller-icons>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('controller.icons')}</h3>
        <span className="badge">{t('common.thisDevice')}</span>
      </div>
      <div onKeyDown={arrowKeys}>
        <Segmented label={t('controller.icons')} options={ICON_CHOICES.map((id) => [id, id === 'auto' ? auto : FAMILIES[id]] as const)} value={choice} onChange={choose} className="grid-cols-2 break-words sm:grid-cols-4" />
      </div>
      {/* The face buttons, so that a choice shows even without a pad. */}
      <div className="flex gap-2">
        {FACE.map((button) => <ControllerGlyph key={button} family={family} button={button} />)}
      </div>
      <p className="text-sm text-muted">{t('controller.iconsHint')}</p>
    </div>
  )
}
