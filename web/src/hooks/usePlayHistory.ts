import { api } from '../api'
import { usePolled } from './usePolled'

const load = () => api.plays()
type History = Awaited<ReturnType<typeof load>>
// Soon again while songs are being matched; else at the pace of the server's watch.
const delay = (data?: History) => (data?.pending || data?.charts_pending ? 1000 : 5000)

/** Everything played, on any device, kept current while shown. */
export function usePlayHistory() {
  return usePolled(load, delay)
}
