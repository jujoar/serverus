import { useEffect, useState } from 'react'
import { api } from '../api'

/** This node's name and whether it is read-only; undefined until known. */
export function useNodeInfo() {
  const [node, setNode] = useState<{ name: string; readOnly: boolean }>()

  useEffect(() => {
    // Informative only: what shows it works without it.
    Promise.all([api.accessUrls(), api.configStatus()]).then(
      ([access, status]) => setNode({ name: access.node_name, readOnly: !!status.read_only }),
      () => {},
    )
  }, [])

  return node
}
