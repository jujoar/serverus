// The gamepad actions that get around the app: the tabs, the menu and the tab bar.
import { focus, openDialog, openPopup, stops } from './focus'
import { dismiss } from './motion'

// A dialog or an open list holds the pad: the app behind it is left alone.
const held = () => !!(openDialog() || openPopup())

const tabs = () => [...document.querySelectorAll<HTMLElement>('[data-tab]')]

export const currentTab = () => document.querySelector<HTMLElement>('[data-tab="current"]')

// A view that is not pinned to the bar leaves none of its tabs current.
export const canSwitchTabs = () => !held() && tabs().length > (currentTab() ? 1 : 0)

export function switchTab(step: number) {
  if (held()) return
  const all = tabs()
  if (!all.length) return
  const current = all.findIndex((t) => t.dataset.tab === 'current')
  // From outside the bar, RB starts at its first tab and LB at its last.
  const from = current >= 0 ? current : step > 0 ? -1 : 0
  const next = all[(from + step + all.length) % all.length]
  next.click()
  focus(next)
}

/**
 * What Menu acts on: the open menu, which it closes, else the button that opens
 * it. Nothing under another dialog or an open list.
 */
export function menuTarget() {
  const menu = document.querySelector<HTMLDialogElement>('dialog#account-menu[open]')
  if (menu) return openDialog() === menu && !openPopup() ? menu : null
  return held() ? null : document.querySelector<HTMLButtonElement>('[data-menu]')
}

export function toggleMenu() {
  const target = menuTarget()
  if (target instanceof HTMLDialogElement) dismiss(target)
  else target?.click()
}

// What had the focus before it went up to the tabs, however it got there.
let beforeTabs: HTMLElement | null = null
document.addEventListener('focusin', (e) => {
  const from = e.relatedTarget as HTMLElement | null
  if ((e.target as Element).matches('[data-tab]') && !from?.matches('[data-tab]')) beforeTabs = from
})

export function tabBarTarget() {
  if (held() || !tabs().length) return null
  return document.activeElement?.matches('[data-tab]') ? 'return' : 'enter'
}

/** From anywhere on a long page up to the tabs, and back. */
export function toggleTabBar() {
  const target = tabBarTarget()
  if (target === 'enter') focus(currentTab() ?? tabs()[0])
  else if (target === 'return') {
    const main = document.querySelector('main')
    focus(beforeTabs?.isConnected && beforeTabs.checkVisibility() ? beforeTabs : main ? stops(main)[0] : undefined)
  }
}
