import type { KeyboardEvent } from 'react'

const STEPS: Record<string, number> = { ArrowUp: -1, ArrowLeft: -1, ArrowDown: 1, ArrowRight: 1 }

/** onKeyDown for a group of exclusive options: arrows move to the next button and pick it. */
export function arrowKeys(e: KeyboardEvent<HTMLElement>) {
  const step = STEPS[e.key]
  if (!step) return
  const buttons = [...e.currentTarget.querySelectorAll<HTMLButtonElement>('button:not(:disabled)')]
  const at = buttons.indexOf(e.target as HTMLButtonElement)
  if (at < 0) return
  e.preventDefault()
  const next = buttons[(at + step + buttons.length) % buttons.length]
  next.focus()
  next.click()
}
