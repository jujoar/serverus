// Which family's buttons are drawn: the detected one, unless this browser says otherwise.
import { useSyncExternalStore } from 'react'
import type { Family } from '../gamepad/family'
import { usePadStatus } from './padStatus'

export const ICON_CHOICES = ['auto', 'xbox', 'playstation', 'nintendo'] as const
export type IconChoice = (typeof ICON_CHOICES)[number]

// Per browser: Armoury Crate or Steam Input may show any pad as another one.
const KEY = 'serverus.controllerIcons'
const listeners = new Set<() => void>()

const stored = (): IconChoice => ICON_CHOICES.find((id) => id === localStorage.getItem(KEY)) ?? 'auto'

function choose(next: IconChoice) {
  localStorage.setItem(KEY, next)
  listeners.forEach((notify) => notify())
}

function subscribe(notify: () => void) {
  listeners.add(notify)
  window.addEventListener('storage', notify)
  return () => {
    listeners.delete(notify)
    window.removeEventListener('storage', notify)
  }
}

export const useControllerIcons = () => [useSyncExternalStore(subscribe, stored), choose] as const

export function useControllerFamily(): Family {
  const [choice] = useControllerIcons()
  const { detected } = usePadStatus()
  return choice === 'auto' ? detected : choice
}
