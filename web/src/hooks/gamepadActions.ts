// DOM actions behind the gamepad buttons.
const FOCUSABLE = '[data-focusable], button:not(:disabled), input:not(:disabled), select:not(:disabled), a[href]'

// The last one is on top when a dialog opens over another.
const openDialog = () => {
  const open = document.querySelectorAll<HTMLDialogElement>('dialog[open]')
  return open[open.length - 1]
}

const focused = () => (document.activeElement instanceof HTMLElement ? document.activeElement : null)

function focus(el: HTMLElement | undefined) {
  el?.focus()
  el?.scrollIntoView({ block: 'nearest' })
}

const center = (el: Element) => {
  const r = el.getBoundingClientRect()
  return { x: r.left + r.width / 2, y: r.top + r.height / 2 }
}

/** Moves focus to the closest element in the direction (dx, dy). */
export function move(dx: number, dy: number) {
  const items = [...(openDialog() ?? document).querySelectorAll<HTMLElement>(FOCUSABLE)].filter((el) => el.checkVisibility())
  const current = focused()
  // Focus may rest on something that is not a stop, such as a download's row:
  // move on from there. From nowhere, or behind a dialog, start at the top.
  const dialog = openDialog()
  if (!current || current === document.body || (dialog && !dialog.contains(current))) return focus(items[0])
  const from = center(current)
  // A bar fixed to the bottom is the last stop on the way down, not a shortcut.
  const nav = document.querySelector('nav')
  const fixedNav = dy > 0 && nav && !nav.contains(current) && getComputedStyle(nav).position === 'fixed'
  let best: HTMLElement | undefined
  let bestScore = Infinity
  for (const el of items) {
    const to = center(el)
    const ahead = (to.x - from.x) * dx + (to.y - from.y) * dy
    if (el === current || ahead <= 1) continue
    const aside = Math.abs((to.x - from.x) * dy) + Math.abs((to.y - from.y) * dx)
    const score = ahead + aside * 2 + (fixedNav && nav.contains(el) ? 1e6 : 0)
    if (score < bestScore) [best, bestScore] = [el, score]
  }
  focus(best)
}

export function activate() {
  const el = focused()
  if (el instanceof HTMLSelectElement) {
    // A native dropdown cannot be opened by script, so cycle its options.
    el.selectedIndex = (el.selectedIndex + 1) % el.options.length
    el.dispatchEvent(new Event('change', { bubbles: true }))
    return
  }
  el?.click()
}

export function back() {
  const dialog = openDialog()
  if (dialog) return dialog.close()
  const el = focused()
  if (el?.matches('input, select, textarea')) return el.blur()
  // A view opened over the tabs, such as Settings.
  document.querySelector<HTMLButtonElement>('[data-back]')?.click()
}

/** Clicks the delete button of the focused card; it always asks for confirmation. */
export function quickDelete() {
  if (openDialog()) return
  focused()?.closest('li')?.querySelector<HTMLButtonElement>('[data-quick-delete]:not(:disabled)')?.click()
}

export function switchTab(step: number) {
  if (openDialog()) return
  const tabs = [...document.querySelectorAll<HTMLElement>('[data-tab]')]
  const current = tabs.findIndex((t) => t.dataset.tab === 'current')
  if (current < 0) return
  const next = tabs[(current + step + tabs.length) % tabs.length]
  next.click()
  focus(next)
}
