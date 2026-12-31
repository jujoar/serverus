import { useState } from 'react'

/** A yes-or-no choice kept in this browser. */
export function useStoredFlag(key: string) {
  const [on, setOn] = useState(() => localStorage.getItem(key) === '1')

  function choose(next: boolean) {
    localStorage.setItem(key, next ? '1' : '0')
    setOn(next)
  }

  return [on, choose] as const
}
