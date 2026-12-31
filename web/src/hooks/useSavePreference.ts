import { useState } from 'react'
import { api, errorText, type Preferences } from '../api'

// One save at a time, so that the account keeps the last value picked.
let saving: Promise<unknown> = Promise.resolve()
const latest: Partial<Record<keyof Preferences, number>> = {}

/** Saves a preference, already applied here, to the logged-in account. */
export function useSavePreference<K extends keyof Preferences>(field: K) {
  const [error, setError] = useState('')

  function save(value: Preferences[K]) {
    setError('')
    const mine = (latest[field] = (latest[field] ?? 0) + 1)
    saving = saving
      .then(() => api.updatePreferences({ [field]: value }))
      .then(undefined, (e) => {
        if (mine === latest[field]) setError(errorText(e))
      })
  }

  return [error, save] as const
}
