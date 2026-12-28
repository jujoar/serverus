import { api, type Notice } from '../api'
import { useAction, usePolled } from './usePolled'

const delay = () => 15_000
const NONE = { network: 0, admin: 0, admin_songs: 0, admin_access: 0 }

export type Inbox = ReturnType<typeof useNotifications>

export function useNotifications() {
  const { data, error, refresh } = usePolled(api.notifications, delay)
  const action = useAction(refresh)

  return {
    notices: data?.notifications,
    unread: data?.unread_count ?? 0,
    pendingTabs: data?.pending_tabs ?? NONE,
    error: action.error || error,
    busy: action.busy,
    refresh,
    markRead: (n: Notice) => (n.read ? undefined : void action.run(() => api.readNotification(n.id))),
    markAllRead: () => void action.run(api.readAllNotifications),
    // Decides the request behind a notification; useAction then refreshes.
    review: (n: Notice, verdict: 'approve' | 'deny', downchart = false) =>
      void action.run(async () => {
        const id = n.ref_id!
        if (n.kind === 'access_request') {
          await (verdict === 'approve' ? api.approveAccountRequest(id) : api.denyAccountRequest(id))
        } else {
          await (verdict === 'approve' ? api.approveSongRequest(id, downchart) : api.denySongRequest(id))
        }
        if (!n.read) await api.readNotification(n.id)
      }),
  }
}
