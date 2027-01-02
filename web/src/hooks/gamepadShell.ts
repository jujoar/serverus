// The gamepad actions that get around the app: the tabs, Settings and the tab bar.
import { focus, openDialog, openPopup, stops } from './focus'

// A dialog or an open list holds the pad: the app behind it is left alone.
const held = () => !!(openDialog() || openPopup())

const tabs = () => [...document.querySelectorAll<HTMLElement>('[data-tab]')]

export const currentTab = () => document.querySelector<HTMLElement>('[data-tab="current"]')

export const canSwitchTabs = () => !held() && !!currentTab() && tabs().length > 1

export function switchTab(step: number) {
  if (held()) return
  const all = tabs()
  const current = all.findIndex((t) => t.dataset.tab === 'current')
  if (current < 0) return
  const next = all[(current + step + all.length) % all.length]
  next.click()
  focus(next)
}

/**
 * What Menu presses: the way out of Settings, else the way in. Nothing under a
 * dialog or an open list, so that Settings never opens behind one.
 */
export function menuTarget() {
  if (held()) return null
  return document.querySelector<HTMLButtonElement>('[data-close-settings]') ?? document.querySelector<HTMLButtonElement>('[data-settings]')
}

export function toggleSettings() {
  menuTarget()?.click()
}

// What had the focus before it went up to the tabs, however it got there.
let beforeTabs: HTMLElement | null = null
document.addEventListener('focusin', (e) => {
  const from = e.relatedTarget as HTMLElement | null
  if ((e.target as Element).matches('[data-tab]') && !from?.matches('[data-tab]')) beforeTabs = from
})

export function tabBarTarget() {
  if (held() || !currentTab()) return null
  return document.activeElement?.matches('[data-tab]') ? 'return' : 'enter'
}

/** From anywhere on a long page up to the tabs, and back. */
export function toggleTabBar() {
  const target = tabBarTarget()
  if (target === 'enter') focus(currentTab()!)
  else if (target === 'return') {
    const main = document.querySelector('main')
    focus(beforeTabs?.isConnected && beforeTabs.checkVisibility() ? beforeTabs : main ? stops(main)[0] : undefined)
  }
}
