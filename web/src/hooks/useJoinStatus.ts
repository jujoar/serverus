import { useCallback, useState } from 'react'
import { api, ApiError, type JoinStatus } from '../api'
import { usePolled } from './usePolled'

const delay = () => 2000

/** Follows this node's own request to join until an admin decides. */
export function useJoinStatus() {
  const [outcome, setOutcome] = useState<Exclude<JoinStatus, 'pending'>>()
  const load = useCallback(async () => {
    try {
      const { status } = await api.requestJoinStatus()
      if (status !== 'pending') setOutcome(status)
    } catch (e) {
      // 409: setup is done, so an earlier answer was lost. 404: nothing is pending.
      if (e instanceof ApiError && e.status === 409) return setOutcome('joined')
      if (e instanceof ApiError && e.status === 404) return setOutcome('expired')
      throw e
    }
  }, [])
  const { error } = usePolled(load, delay, !outcome)
  return { outcome, error: outcome ? '' : error }
}
