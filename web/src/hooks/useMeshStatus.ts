import { api, type MeshInfo, type MeshStatus } from '../api'
import { usePolled } from './usePolled'

const statusDelay = (s?: MeshStatus) => (s?.running ? 1000 : 5000)
const infoDelay = (info?: MeshInfo) => (info?.latency_probing ? 1000 : 5000)

export const useMeshStatus = (enabled: boolean) => usePolled(api.meshStatus, statusDelay, enabled)

/** Settings, Join Code and peers: admins only. */
export const useMeshInfo = (enabled: boolean) => usePolled<MeshInfo>(api.meshInfo, infoDelay, enabled)
