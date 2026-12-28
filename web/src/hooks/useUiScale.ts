import { useState } from 'react'

export type UiScale = 'auto' | 'desktop' | 'tv'

const KEY = 'serverus.uiScale'

function stored(): UiScale {
  const value = localStorage.getItem(KEY)
  return value === 'desktop' || value === 'tv' ? value : 'auto'
}

/** index.css sizes the root from data-ui-scale; without it, from the screen. */
export function applyUiScale(scale: UiScale = stored()) {
  if (scale === 'auto') delete document.documentElement.dataset.uiScale
  else document.documentElement.dataset.uiScale = scale
}

export function useUiScale() {
  const [scale, setScale] = useState(stored)

  function choose(next: UiScale) {
    localStorage.setItem(KEY, next)
    applyUiScale(next)
    setScale(next)
  }

  return [scale, choose] as const
}
