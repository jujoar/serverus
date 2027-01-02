import { useSyncExternalStore } from 'react'
import type { Key } from '../i18n'

// Each with its name: a translation key, or a proper name that stays as it is.
export const THEMES = [
  ['studio-teal', { name: 'Studio Teal' }],
  ['light', { key: 'theme.light' }],
  ['midnight-stage', { name: 'Midnight Stage' }],
  ['obsidian-amber', { name: 'Obsidian Amber' }],
  ['high-contrast', { key: 'theme.highContrast' }],
] as const satisfies readonly (readonly [string, { name: string } | { key: Key }])[]
export type Theme = (typeof THEMES)[number][0]

const KEY = 'serverus.theme'
const listeners = new Set<() => void>()
const moreContrast = window.matchMedia('(prefers-contrast: more)')

// The saved theme; the system's contrast setting only decides until one is picked.
// The inline script in index.html repeats this for the first frame: keep them in step.
function current(): Theme {
  const stored = localStorage.getItem(KEY)
  const saved = THEMES.find(([id]) => id === stored)?.[0]
  return saved ?? (moreContrast.matches ? 'high-contrast' : 'studio-teal')
}

// A theme being looked at in Settings, shown without being saved.
let preview: Theme | undefined

function apply() {
  const root = document.documentElement
  root.dataset.theme = preview ?? current()
  // The browser and PWA chrome follow the page background.
  const canvas = getComputedStyle(root).getPropertyValue('--bg-canvas').trim()
  if (canvas) document.querySelector('meta[name="theme-color"]')?.setAttribute('content', canvas)
  listeners.forEach((notify) => notify())
}

/** Applies the theme, then follows other tabs and the system contrast setting. */
export function initTheme() {
  apply()
  moreContrast.addEventListener('change', apply)
  window.addEventListener('storage', apply)
}

/** Shows a theme without saving it; none: back to the saved one. */
export function previewTheme(theme?: Theme) {
  preview = theme
  apply()
}

function setTheme(theme: Theme) {
  localStorage.setItem(KEY, theme)
  apply()
}

/** Applies the theme saved in the account, if there is one, over this device's. */
export function adoptTheme(saved?: string) {
  const theme = THEMES.find(([id]) => id === saved)?.[0]
  if (theme) setTheme(theme)
}

function subscribe(notify: () => void) {
  listeners.add(notify)
  return () => void listeners.delete(notify)
}

export const useTheme = () => [useSyncExternalStore(subscribe, current), setTheme] as const
