import { t } from '../i18n'

interface Props<T extends string> {
  label: string
  options: readonly (readonly [T, string])[]
  value: T
  disabled?: boolean
  className?: string // the grid's layout; one row by default
  alerts?: Partial<Record<T, number>> // options that need attention
  onChange: (value: T) => void
}

/** A row of exclusive options. */
export default function Segmented<T extends string>({ label, options, value, disabled, alerts, className = 'auto-cols-fr grid-flow-col', onChange }: Props<T>) {
  return (
    <div className={`segmented ${className}`} role="group" aria-label={label}>
      {options.map(([id, text]) => (
        <button key={id} type="button" className="seg disabled:cursor-default disabled:opacity-45" data-focusable disabled={disabled} aria-pressed={value === id} onClick={() => onChange(id)}>
          {text}
          {(alerts?.[id] ?? 0) > 0 && (
            <>
              <span className="alert-dot" aria-hidden />
              <span className="sr-only"> {t('common.actionNeeded')}</span>
            </>
          )}
        </button>
      ))}
    </div>
  )
}
