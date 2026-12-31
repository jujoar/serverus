import { useState } from 'react'
import { api, type MeshInfo } from '../api'
import { useAction } from './usePolled'

/** Asks for new latency measurements; the node's info then brings them. */
export function useLatency(info: MeshInfo, refresh: () => void) {
  const action = useAction(refresh)
  // The info shown when asking: until a newer one arrives, nothing is known.
  const [askedAt, setAskedAt] = useState<MeshInfo>()
  const measuring = action.busy || info === askedAt || info.latency_probing

  async function measure() {
    if (measuring) return
    setAskedAt(info)
    if (!(await action.run(api.measureLatency))) setAskedAt(undefined)
  }

  return { measuring, asked: !!askedAt, measure, error: action.error, dismiss: action.dismiss }
}
