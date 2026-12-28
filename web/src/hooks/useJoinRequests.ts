import { useEffect } from 'react'
import { api } from '../api'
import { useAction, usePolled } from './usePolled'

const delay = () => 5000

/** Devices asking to join. hint reloads the list as soon as the inbox sees a change. */
export function useJoinRequests(hint: number, onReviewed: () => void) {
  const { data, error, refresh } = usePolled(api.joinRequests, delay)
  const action = useAction(() => {
    refresh()
    onReviewed()
  })
  useEffect(() => refresh(), [hint, refresh])

  return {
    requests: data?.requests ?? [],
    error: action.error || error,
    busy: action.busy,
    review: (id: string, verdict: 'approve' | 'deny') => void action.run(() => api.reviewJoinRequest(id, verdict)),
  }
}
