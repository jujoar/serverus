import { useSyncExternalStore } from 'react'

// Shared, so that a choice made in Settings reaches the views behind it at once.
const listeners = new Set<() => void>()

function subscribe(notify: () => void) {
  listeners.add(notify)
  window.addEventListener('storage', notify)
  return () => {
    listeners.delete(notify)
    window.removeEventListener('storage', notify)
  }
}

/** A yes-or-no choice kept in this browser, no until it is made. */
export function useStoredFlag(key: string) {
  const on = useSyncExternalStore(subscribe, () => localStorage.getItem(key) === '1')

  function choose(next: boolean) {
    localStorage.setItem(key, next ? '1' : '0')
    listeners.forEach((notify) => notify())
  }

  return [on, choose] as const
}

/** The Spotify playlist importer, out of sight until this device asks for it. */
export const useSpotifyPlaylists = () => useStoredFlag('serverus.spotifyPlaylists')
