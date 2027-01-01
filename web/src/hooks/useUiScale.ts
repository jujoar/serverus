import { useSyncExternalStore } from 'react'

export type UiScale = 'auto' | 'desktop' | 'tv'

const KEY = 'serverus.uiScale'
const listeners = new Set<() => void>()

function stored(): UiScale {
  const value = localStorage.getItem(KEY)
  return value === 'desktop' || value === 'tv' ? value : 'auto'
}

/** index.css sizes the root from data-ui-scale; without it, from the screen. */
export function applyUiScale(scale: UiScale = stored()) {
  if (scale === 'auto') delete document.documentElement.dataset.uiScale
  else document.documentElement.dataset.uiScale = scale
}

function choose(next: UiScale) {
  localStorage.setItem(KEY, next)
  applyUiScale(next)
  listeners.forEach((notify) => notify())
}

function subscribe(notify: () => void) {
  listeners.add(notify)
  return () => void listeners.delete(notify)
}

export const useUiScale = () => [useSyncExternalStore(subscribe, stored), choose] as const
