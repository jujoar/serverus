import { api, type Notice } from '../api'
import { useAction, usePolled } from './usePolled'

const delay = () => 15_000
const NONE = { network: 0, admin: 0 }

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
  }
}
