import { api, type RecentScores } from '../api'
import { usePolled } from './usePolled'

const load = () => api.recentScores()
// Soon again while songs are being matched; else at the pace of the server's watch.
const delay = (data?: RecentScores) => (data?.pending || data?.charts_pending ? 1000 : 5000)

/** What has been played in Clone Hero and YARG, kept current while shown. */
export function useRecentPlays() {
  return usePolled(load, delay)
}
