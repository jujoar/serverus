import { useCallback } from 'react'
import { api, type PlayHistory } from '../api'
import { usePolled } from './usePolled'

// Soon again while songs are being matched; else at the pace of the server's watch.
const delay = (data?: PlayHistory) => (data?.pending || data?.charts_pending ? 1000 : 5000)

/**
 * The newest limit plays of a device ('' for all) in the last hours (undefined
 * for all history), kept current while shown.
 */
export function usePlayHistory(device: string, hours: number | undefined, limit: number) {
  const load = useCallback(
    () => api.plays(new URLSearchParams({ limit: String(limit), ...(device && { device }), ...(hours && { hours: String(hours) }) })),
    [device, hours, limit],
  )
  return usePolled(load, delay)
}
