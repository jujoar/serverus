import ControllerGlyph from '../../components/controller/ControllerGlyph'
import Icon from '../../components/Icon'
import { BUTTON } from '../../gamepad/buttons'
import { FAMILIES } from '../../gamepad/family'
import { arrowKeys } from '../../hooks/arrowKeys'
import { usePadStatus } from '../../hooks/padStatus'
import { ICON_CHOICES, useControllerIcons } from '../../hooks/useControllerIcons'
import { t } from '../../i18n'

const FACE = [BUTTON.a, BUTTON.b, BUTTON.x, BUTTON.y]

/**
 * Whose buttons this device's controller bar draws. A radio group, like the
 * theme picker: arrows move and check, a gamepad picks with A.
 */
export default function ControllerIcons() {
  const [choice, choose] = useControllerIcons()
  const { connected, detected } = usePadStatus()
  // The Auto card names the family it follows now.
  const auto = connected ? t('controller.auto', { family: FAMILIES[detected] }) : t('scale.auto')

  return (
    <div className="card flex flex-col gap-3" data-controller-icons>
      <div className="flex flex-wrap items-center gap-2">
        <h3 id="controller-icons-label" className="eyebrow mr-auto">{t('controller.icons')}</h3>
        <span className="badge">{t('common.thisDevice')}</span>
      </div>
      <div role="radiogroup" aria-labelledby="controller-icons-label" onKeyDown={arrowKeys} className="grid grid-cols-2 gap-2 lg:grid-cols-4">
        {ICON_CHOICES.map((id) => (
          <button
            key={id}
            type="button"
            role="radio"
            aria-checked={choice === id}
            tabIndex={choice === id ? 0 : -1}
            className="pad-card"
            data-focusable
            data-choice={id}
            onClick={() => choose(id)}
          >
            {choice === id && <span className="pad-card-check"><Icon name="check" className="size-3.5" /></span>}
            {/* The face buttons, so that a choice shows even without a pad. */}
            <span aria-hidden className="pad-card-preview">
              {id === 'auto'
                ? <Icon name="gamepad" className="size-9 text-accent" />
                : FACE.map((button) => <ControllerGlyph key={button} family={id} button={button} />)}
            </span>
            <span className="text-sm font-semibold">{id === 'auto' ? auto : FAMILIES[id]}</span>
            {id === 'auto' && !connected && <span className="text-xs text-muted">{t('controller.noPad')}</span>}
          </button>
        ))}
      </div>
      <p className="text-sm text-muted">{t('controller.iconsHint')}</p>
    </div>
  )
}
