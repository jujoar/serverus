import { useEffect, useRef, useState } from 'react'
import type { Notice } from '../api'
import type { Inbox } from '../hooks/useNotifications'
import ErrorBanner from './ErrorBanner'

const UNITS: [Intl.RelativeTimeFormatUnit, number][] = [['day', 86400], ['hour', 3600], ['minute', 60]]
const relative = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })

function ago(time: string) {
  const seconds = (Date.now() - Date.parse(time)) / 1000
  const unit = UNITS.find(([, size]) => seconds >= size)
  return unit ? relative.format(-Math.floor(seconds / unit[1]), unit[0]) : 'just now'
}

export default function NotificationBell({ inbox, onNavigate }: { inbox: Inbox; onNavigate: (linkTab: string) => void }) {
  const { notices, unread, error, busy, refresh, markRead, markAllRead } = inbox
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDialogElement>(null)
  // A modal dialog keeps gamepad focus inside, and B or Escape closes it.
  useEffect(() => {
    if (open) ref.current?.showModal()
  }, [open])

  function select(n: Notice) {
    markRead(n)
    ref.current?.close()
    onNavigate(n.link_tab)
  }

  return (
    <>
      <button
        className="btn-secondary relative"
        aria-label={`Notifications, ${unread} unread`}
        aria-haspopup="dialog"
        onClick={() => {
          refresh()
          setOpen(true)
        }}
      >
        <span aria-hidden>🔔</span>
        {unread > 0 && <span className="count-badge" aria-hidden>{unread > 99 ? '99+' : unread}</span>}
      </button>
      {open && (
        <dialog ref={ref} className="popover" aria-label="Notifications" onClose={() => setOpen(false)} onClick={(e) => e.target === e.currentTarget && e.currentTarget.close()}>
          <div className="flex flex-col gap-2">
            <div className="flex items-center gap-2">
              <h2 className="mr-auto text-lg font-semibold">Notifications</h2>
              <button className="btn-secondary" onClick={() => ref.current?.close()}>Close</button>
            </div>
            <button className="btn-secondary" disabled={busy || unread === 0} onClick={markAllRead}>Mark all read</button>
            <ErrorBanner message={error} />
            {notices?.length === 0 && <p className="text-muted">No notifications.</p>}
            {notices?.map((n) => (
              <button key={n.id} className="btn-toggle" onClick={() => select(n)}>
                <span className="flex items-center gap-2">
                  {!n.read && <span className="badge text-warning">new</span>}
                  <strong className="min-w-0 break-words">{n.title}</strong>
                </span>
                <span className="block text-sm font-normal break-words">{n.body}</span>
                <span className="block text-xs font-normal text-muted">{ago(n.created_at)}</span>
              </button>
            ))}
          </div>
        </dialog>
      )}
    </>
  )
}
