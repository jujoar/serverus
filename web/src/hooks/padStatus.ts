// What the gamepad loop knows about the pad, for the bar and for Settings.
import { useSyncExternalStore } from 'react'
import type { Family } from '../gamepad/family'

export interface PadStatus {
  connected: boolean
  active: boolean // in use, until a touch or the mouse takes over
  detected: Family // of the pad last used
}

let status: PadStatus = { connected: false, active: false, detected: 'xbox' }
const listeners = new Set<() => void>()

export function publishPad(next: Partial<PadStatus>) {
  const merged = { ...status, ...next }
  if (merged.connected === status.connected && merged.active === status.active && merged.detected === status.detected) return
  status = merged
  listeners.forEach((notify) => notify())
}

function subscribe(notify: () => void) {
  listeners.add(notify)
  return () => void listeners.delete(notify)
}

export const usePadStatus = () => useSyncExternalStore(subscribe, () => status)
