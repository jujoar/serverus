import type { ReactNode } from 'react'

interface Props {
  checked: boolean
  disabled?: boolean
  onChange: (next: boolean) => void
  children: ReactNode // the label, and so the accessible name
  hint?: string // why it is disabled, or what it does
}

/** An on-off toggle as a button, so that the gamepad treats it as one. */
export default function Switch({ checked, disabled, onChange, children, hint }: Props) {
  return (
    // aria-disabled rather than disabled, which would drop it from the D-pad.
    <button type="button" role="switch" aria-checked={checked} aria-disabled={disabled || undefined} data-focusable
      className="flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-md px-2 py-1 text-left hover:bg-surface-hover aria-disabled:cursor-default"
      onClick={() => !disabled && onChange(!checked)}>
      <span className="min-w-0 flex-1 break-words">
        <span className="block text-sm font-semibold">{children}</span>
        {hint && <span className="block text-xs text-muted">{hint}</span>}
      </span>
      {/* The knob's side tells on from off, besides the color. */}
      <span aria-hidden className={`flex h-6 w-11 shrink-0 items-center rounded-full border-2 px-0.5 ${checked ? 'justify-end border-accent bg-accent' : 'justify-start border-muted bg-page'} ${disabled ? 'opacity-(--disabled-opacity)' : ''}`}>
        <span className={`size-4 rounded-full ${checked ? 'bg-accent-ink' : 'bg-muted'}`} />
      </span>
    </button>
  )
}
