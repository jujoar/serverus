import { useSyncExternalStore } from 'react'

// The tabs of the main bar that can be hidden, in the order they are shown.
export const NAV_TABS = ['Library', 'Setlists', 'Search', 'Downloads', 'Recent', 'Visuals'] as const
export type NavTab = (typeof NAV_TABS)[number]

// The hidden ones are kept, so that a tab added later shows. Per browser, as a
// handheld and a desktop need different ones.
const KEY = 'serverus.hiddenTabs'
const listeners = new Set<() => void>()

const stored = () => localStorage.getItem(KEY) ?? ''

function visible(hidden: string): readonly NavTab[] {
  const off = hidden.split(',')
  const left = NAV_TABS.filter((tab) => !off.includes(tab))
  return left.length ? left : NAV_TABS
}

function subscribe(notify: () => void) {
  listeners.add(notify)
  window.addEventListener('storage', notify)
  return () => {
    listeners.delete(notify)
    window.removeEventListener('storage', notify)
  }
}

/** The tabs in the main bar, never none, and how to show or hide one. */
export function useNavTabs() {
  const shown = visible(useSyncExternalStore(subscribe, stored))

  function show(tab: NavTab, on: boolean) {
    const next = NAV_TABS.filter((name) => (name === tab ? on : shown.includes(name)))
    if (!next.length) return
    localStorage.setItem(KEY, NAV_TABS.filter((name) => !next.includes(name)).join(','))
    listeners.forEach((notify) => notify())
  }

  return [shown, show] as const
}
