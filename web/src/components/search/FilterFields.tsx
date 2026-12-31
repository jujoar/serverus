// The kinds of control the filter panel is made of.
import { t } from '../../i18n'
import Icon from '../Icon'

interface ChoiceProps {
  label: string
  value: string
  options: (readonly [string, string])[]
  none?: string // the text of the empty choice
  onChange: (value: string) => void
}

/** A labelled list of options. The gamepad's A cycles it. */
export function Choice({ label, value, options, none, onChange }: ChoiceProps) {
  return (
    <label className="field min-w-0">
      {label}
      <select className="input" data-focusable value={value} onChange={(e) => onChange(e.target.value)}>
        <option value="">{none ?? t('search.filters.any')}</option>
        {options.map(([id, text]) => <option key={id} value={id}>{text}</option>)}
      </select>
    </label>
  )
}

interface RangeProps {
  label: string
  values: [string, string] // minimum and maximum
  options?: number[] // without them, a whole number is typed
  onChange: (end: 'min' | 'max', value: string) => void
}

export function RangeField({ label, values, options, onChange }: RangeProps) {
  return (
    <fieldset className="min-w-0">
      <legend className="mb-1.5 text-sm font-semibold">{label}</legend>
      <div className="grid grid-cols-2 gap-2">
        {(['min', 'max'] as const).map((end, i) => {
          const common = {
            className: 'input', 'data-focusable': true, value: values[i],
            'aria-label': t(`search.filters.${end}Of`, { field: label }),
          }
          return options ? (
            <select key={end} {...common} onChange={(e) => onChange(end, e.target.value)}>
              <option value="">{t(`search.filters.${end}`)}</option>
              {options.map((n) => <option key={n} value={n}>{n}</option>)}
            </select>
          ) : (
            <input key={end} {...common} inputMode="numeric" placeholder={t(`search.filters.${end}`)}
              onChange={(e) => onChange(end, e.target.value.replace(/\D/g, '').slice(0, 4))} />
          )
        })}
      </div>
    </fieldset>
  )
}

export function Toggle({ label, on, onClick }: { label: string; on: boolean; onClick: () => void }) {
  return (
    <button type="button" className="btn-toggle flex items-center gap-2 px-3 py-2 text-sm" data-focusable aria-pressed={on} onClick={onClick}>
      {/* The mark, not only the color, says that it is on. */}
      <Icon name="check" className={`size-4 text-accent ${on ? '' : 'invisible'}`} />
      <span className="min-w-0 break-words">{label}</span>
    </button>
  )
}
