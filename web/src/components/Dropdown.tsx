import { useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from 'react'
import { useListPlacement } from '../hooks/useListPlacement'
import Icon from './Icon'

interface Option<T> {
  id: T
  label: string
  hint?: string
  lang?: string // of a label in a language of its own
  preview?: ReactNode // a miniature of what the option looks like
}

interface Props<T extends string> {
  labelledBy: string
  options: readonly Option<T>[]
  value: T // the saved one
  onSelect: (id: T) => void
  onPreview?: (id?: T) => void // none: back to the saved one
}

/**
 * A list to pick one of, which shows the option looked at before it is picked:
 * by pointing at it, or moving to it with the arrows or the D-pad. Escape, B, a
 * press elsewhere and leaving it all go back to the saved one.
 */
export default function Dropdown<T extends string>({ labelledBy, options, value, onSelect, onPreview }: Props<T>) {
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)
  const trigger = useRef<HTMLButtonElement>(null)
  const list = useRef<HTMLUListElement>(null)
  const id = useId()
  const current = options.find((o) => o.id === value) ?? options[0]
  const preview = useRef(onPreview)
  preview.current = onPreview
  useListPlacement(open, trigger, list)

  const items = () => [...list.current!.querySelectorAll<HTMLElement>('[role="option"]')]
  function close(refocus = true) {
    setOpen(false)
    if (refocus) trigger.current?.focus()
  }

  useEffect(() => {
    if (!open) return
    items().find((el) => el.getAttribute('aria-selected') === 'true')?.focus()
    const outside = (e: PointerEvent) => {
      if (!root.current!.contains(e.target as Node)) close(false)
    }
    document.addEventListener('pointerdown', outside, true)
    // What was previewed goes with the list, also when the whole view does.
    return () => {
      document.removeEventListener('pointerdown', outside, true)
      preview.current?.()
    }
  }, [open])

  function onKeyDown(e: KeyboardEvent) {
    if (!open) {
      if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
      e.preventDefault()
      return setOpen(true)
    }
    const all = items()
    const at = all.indexOf(document.activeElement as HTMLElement)
    const to = { ArrowUp: at - 1, ArrowDown: at + 1, Home: 0, End: all.length - 1 }[e.key]
    if (to !== undefined) all[Math.max(0, Math.min(all.length - 1, to))].focus()
    else if (e.key === 'Enter' || e.key === ' ') all[at]?.click()
    else if (e.key === 'Escape') close() // preventDefault keeps Settings open
    else if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return
    e.preventDefault()
  }

  return (
    <div
      ref={root} className="dropdown" data-popup={open || undefined} onKeyDown={onKeyDown}
      onBlur={(e) => open && e.relatedTarget && !root.current!.contains(e.relatedTarget) && close(false)}
    >
      <button
        ref={trigger} type="button" className="dropdown-trigger" data-focusable
        aria-haspopup="listbox" aria-expanded={open} aria-controls={id} aria-labelledby={`${labelledBy} ${id}value`}
        onClick={() => (open ? close() : setOpen(true))}
      >
        {current.preview && <span aria-hidden className="dropdown-preview">{current.preview}</span>}
        <span id={`${id}value`} lang={current.lang} className="mr-auto min-w-0">{current.label}</span>
        <Icon name="chevron" className="dropdown-chevron size-5" />
      </button>
      <ul ref={list} id={id} role="listbox" aria-labelledby={labelledBy} className="dropdown-list" hidden={!open} inert={!open}>
        {options.map((option) => (
          <li
            key={option.id} role="option" aria-selected={option.id === value} tabIndex={-1}
            className="dropdown-option" data-focusable data-option={option.id}
            onClick={() => {
              onSelect(option.id)
              close()
            }}
            onFocus={() => onPreview?.(option.id)}
            // On movement only: a list opening under a resting pointer keeps its place.
            onPointerMove={(e) => e.pointerType === 'mouse' && document.activeElement !== e.currentTarget && e.currentTarget.focus({ preventScroll: true })}
          >
            {option.preview && <span aria-hidden className="dropdown-preview">{option.preview}</span>}
            <span lang={option.lang} className="mr-auto min-w-0">
              {option.label}
              {option.hint && <span className="block text-xs font-normal text-muted">{option.hint}</span>}
            </span>
            <Icon name="check" className={`size-5 text-accent ${option.id === value ? '' : 'invisible'}`} />
          </li>
        ))}
      </ul>
    </div>
  )
}
