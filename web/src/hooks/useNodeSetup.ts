import { useEffect, useState } from 'react'
import { api, type NodeSetup, type SetupDefaults, type SyncMode } from '../api'
import { usePolled } from './usePolled'

/** The fields that creating and joining a network share. */
export function useNodeSetup() {
  const [songsDir, setSongsDir] = useState('')
  const [typedName, setNodeName] = useState<string>() // undefined: untouched
  const [syncMode, setSyncMode] = useState<SyncMode>('read_write')
  const [defaults, setDefaults] = useState<SetupDefaults>()

  // Optional: typing a path still works without it.
  useEffect(() => void api.setupDefaults().then((next) => {
    setDefaults(next)
    const best = next.detected_dirs.find((d) => d.exists)
    if (best) setSongsDir((typed) => typed || best.path)
  }, () => {}), [])

  const nodeName = typedName ?? defaults?.suggested_node_name ?? ''
  const body = (): NodeSetup => ({ songs_dir: songsDir.trim(), node_name: nodeName.trim(), sync_mode: syncMode })

  return { songsDir, setSongsDir, nodeName, setNodeName, syncMode, setSyncMode, defaults, body }
}

export type NodeSetupState = ReturnType<typeof useNodeSetup>

const discoverDelay = () => 3000

export function useLanNodes() {
  const { data, refresh } = usePolled(api.meshDiscover, discoverDelay)
  return { nodes: data?.nodes, refresh }
}

/** Waits for Serverus to come back after setup reloads it; gives up quietly. */
export async function waitForNode() {
  for (let attempt = 0; attempt < 30; attempt++) {
    await new Promise((resolve) => window.setTimeout(resolve, 500))
    try {
      if ((await api.configStatus()).mode === 'node') return
    } catch {
      // The port is closed while the node restarts.
    }
  }
}
