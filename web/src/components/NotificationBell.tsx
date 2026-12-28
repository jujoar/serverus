import { useEffect, useRef, useState } from 'react'
import type { Notice } from '../api'
import type { Inbox } from '../hooks/useNotifications'
import { useDownchartChoice } from '../hooks/useDownchart'
import DownchartPrompt from './DownchartPrompt'
import ErrorBanner from './ErrorBanner'

const UNITS: [Intl.RelativeTimeFormatUnit, number][] = [['day', 86400], ['hour', 3600], ['minute', 60]]
const relative = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })

function ago(time: string) {
  const seconds = (Date.now() - Date.parse(time)) / 1000
  const unit = UNITS.find(([, size]) => seconds >= size)
  return unit ? relative.format(-Math.floor(seconds / unit[1]), unit[0]) : 'just now'
}

// Also covers notifications stored before their link_tab named a sub-tab.
const KIND_LINKS: Record<string, string> = { access_request: 'admin:access', song_request: 'admin:songs' }

function Decision({ notice, busy, onReview }: { notice: Notice; busy: boolean; onReview: Inbox['review'] }) {
  if (notice.action_status === 'approved' || notice.action_status === 'denied') {
    return <span className="badge self-end capitalize">{notice.action_status}</span>
  }
  if (notice.action_status !== 'pending') return null
  return (
    <div className="flex justify-end gap-2">
      {(['approve', 'deny'] as const).map((verdict) => (
        <button
          key={verdict}
          className={`text-sm capitalize ${verdict === 'approve' ? 'btn-primary' : 'btn-secondary'}`}
          data-focusable
          disabled={busy}
          onClick={(e) => {
            e.stopPropagation()
            onReview(notice, verdict)
          }}
        >
          {verdict}
        </button>
      ))}
    </div>
  )
}

export default function NotificationBell({ inbox, onNavigate }: { inbox: Inbox; onNavigate: (linkTab: string) => void }) {
  const { notices, unread, error, busy, refresh, markRead, markAllRead, review } = inbox
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDialogElement>(null)
  const downchart = useDownchartChoice()

  async function decide(n: Notice, verdict: 'approve' | 'deny') {
    if (verdict === 'deny' || n.kind !== 'song_request') return review(n, verdict)
    // On failure, approve without generating: the user still asked to approve.
    const generate = await downchart.choose().catch(() => false)
    if (generate !== null) review(n, verdict, generate)
  }

  // A modal dialog keeps gamepad focus inside, and B or Escape closes it.
  useEffect(() => {
    if (open) ref.current?.showModal()
  }, [open])

  function select(n: Notice) {
    markRead(n)
    ref.current?.close()
    onNavigate(KIND_LINKS[n.kind] ?? n.link_tab)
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
              <div key={n.id} className="flex flex-col gap-1">
                <button className="btn-toggle" data-focusable onClick={() => select(n)}>
                  <span className="flex items-center gap-2">
                    {!n.read && <span className="badge text-warning">new</span>}
                    <strong className="min-w-0 break-words">{n.title}</strong>
                  </span>
                  <span className="block text-sm font-normal break-words">{n.body}</span>
                  <span className="block text-xs font-normal text-muted">{ago(n.created_at)}</span>
                </button>
                {/* join_request has no ref_id: its code must be checked under Network. */}
                {n.ref_id && n.kind in KIND_LINKS && <Decision notice={n} busy={busy} onReview={(notice, verdict) => void decide(notice, verdict)} />}
              </div>
            ))}
          </div>
        </dialog>
      )}
      {/* A sibling, so that closing it does not reach the popover's onClose. */}
      {downchart.pending && <DownchartPrompt onAnswer={downchart.answer} />}
    </>
  )
}
