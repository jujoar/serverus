import { arrowKeys } from '../hooks/arrowKeys'
import { THEMES, type Theme } from '../hooks/useTheme'
import { t } from '../i18n'
import Icon from './Icon'

interface Props {
  labelledBy: string
  theme: Theme
  onChange: (theme: Theme) => void
}

/**
 * A radio group: Tab reaches the checked theme, arrows move and check. A
 * gamepad moves focus over every option and picks one with A.
 */
export default function ThemePicker({ labelledBy, theme, onChange }: Props) {
  return (
    <div className="grid grid-cols-1 gap-2 sm:grid-cols-2" role="radiogroup" aria-labelledby={labelledBy} onKeyDown={arrowKeys}>
      {THEMES.map(([id, label]) => (
        <button
          key={id}
          type="button"
          role="radio"
          aria-checked={theme === id}
          tabIndex={theme === id ? 0 : -1}
          className="btn-toggle flex items-center gap-3 px-3 text-sm"
          data-focusable
          onClick={() => onChange(id)}
        >
          {/* data-theme makes the swatch resolve that theme's tokens */}
          <span aria-hidden data-theme={id} className="flex h-7 w-14 shrink-0 items-center justify-center gap-1 rounded border border-line-strong bg-page">
            <span className="size-3 rounded-full bg-surface-hover ring-1 ring-line-strong" />
            <span className="size-3 rounded-full bg-fg" />
            <span className="size-3 rounded-full bg-accent" />
          </span>
          <span className="mr-auto min-w-0">{'key' in label ? t(label.key) : label.name}</span>
          {theme === id && <Icon name="check" className="size-5 text-accent" />}
        </button>
      ))}
    </div>
  )
}
