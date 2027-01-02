import ControllerGlyph from '../../components/controller/ControllerGlyph'
import Dropdown from '../../components/Dropdown'
import Icon from '../../components/Icon'
import { BUTTON } from '../../gamepad/buttons'
import { FAMILIES } from '../../gamepad/family'
import { usePadStatus } from '../../hooks/padStatus'
import { ICON_CHOICES, previewIcons, useControllerIcons, type IconChoice } from '../../hooks/useControllerIcons'
import { t } from '../../i18n'

const FACE = [BUTTON.a, BUTTON.b, BUTTON.x, BUTTON.y]

// The face buttons, so that a choice shows even without a pad.
const preview = (id: IconChoice) =>
  id === 'auto'
    ? <Icon name="gamepad" className="size-7 text-accent" />
    : FACE.map((button) => <ControllerGlyph key={button} family={id} button={button} />)

/** Whose buttons this device's controller bar draws. */
export default function ControllerIcons() {
  const [choice, choose] = useControllerIcons()
  const { connected, detected } = usePadStatus()
  const options = ICON_CHOICES.map((id) => ({
    id,
    // Auto names the family it follows now.
    label: id !== 'auto' ? FAMILIES[id] : connected ? t('controller.auto', { family: FAMILIES[detected] }) : t('scale.auto'),
    hint: id === 'auto' && !connected ? t('controller.noPad') : undefined,
    preview: preview(id),
  }))

  return (
    <div className="card flex flex-col gap-3" data-controller-icons>
      <div className="flex flex-wrap items-center gap-2">
        <h3 id="controller-icons-label" className="eyebrow mr-auto">{t('controller.icons')}</h3>
        <span className="badge">{t('common.thisDevice')}</span>
      </div>
      <Dropdown labelledBy="controller-icons-label" options={options} value={choice} onSelect={choose} onPreview={previewIcons} />
      <p className="text-sm text-muted">{t('controller.iconsHint')}</p>
    </div>
  )
}
