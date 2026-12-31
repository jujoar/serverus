import { useState } from 'react'
import { api, errorText } from '../api'
import { useTheme, type Theme } from './useTheme'

// One save at a time, so that the account keeps the last theme picked.
let saving: Promise<unknown> = Promise.resolve()
let latest = 0

/** The theme, applied at once and then saved to the logged-in account. */
export function useThemePreference() {
  const [theme, setTheme] = useTheme()
  const [error, setError] = useState('')

  function choose(next: Theme) {
    setTheme(next)
    setError('')
    const mine = ++latest
    saving = saving
      .then(() => api.updatePreferences({ theme: next }))
      .then(undefined, (e) => {
        if (mine === latest) setError(errorText(e))
      })
  }

  return { theme, choose, error }
}
