import type { ReactNode } from 'react'
import Icon from './Icon'

interface Props {
  checked: boolean | 'mixed'
  label: string // the accessible name; it must contain any text shown
  disabled?: boolean
  className?: string
  selectAll?: boolean // where focus goes back to after a batch
  onClick: (el: HTMLButtonElement) => void
  children?: ReactNode
}

/** A checkbox as a button, so that the gamepad and the focus keeper treat it as one. */
export default function Check({ checked, label, disabled, className = '', selectAll, onClick, children }: Props) {
  return (
    // aria-disabled rather than disabled, which would drop it from the D-pad.
    <button type="button" role="checkbox" aria-checked={checked} aria-label={label} aria-disabled={disabled || undefined} data-focusable data-select-all={selectAll || undefined}
      className={`flex shrink-0 cursor-pointer items-center justify-center gap-2 rounded-md aria-disabled:cursor-default aria-disabled:opacity-(--disabled-opacity) ${className}`}
      onClick={(e) => !disabled && onClick(e.currentTarget)}>
      <span aria-hidden className={`grid size-6 place-items-center rounded border-2 font-bold ${checked ? 'border-accent bg-accent text-accent-ink' : 'border-muted bg-page'}`}>
        {checked === 'mixed' ? '–' : checked && <Icon name="check" className="size-4" />}
      </span>
      {children}
    </button>
  )
}
