import { useEffect, useRef, useState } from 'react'
import type { Notice } from '../api'
import type { Inbox } from '../hooks/useNotifications'
import { useDownchartChoice } from '../hooks/useDownchart'
import { dismiss } from '../hooks/motion'
import { t } from '../i18n'
import DownchartPrompt from './DownchartPrompt'
import ErrorBanner from './ErrorBanner'
import Icon from './Icon'
import ModalHeader from './ModalHeader'
import NoticeItem, { KIND_LINKS } from './NoticeItem'

export default function NotificationBell({ inbox, onNavigate }: { inbox: Inbox; onNavigate: (linkTab: string) => void }) {
  const { notices, unread, error, busy, refresh, markRead, markAllRead, review } = inbox
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDialogElement>(null)
  const closeRef = useRef<HTMLButtonElement>(null)
  const downchart = useDownchartChoice()

  async function decide(n: Notice, verdict: 'approve' | 'deny') {
    if (verdict === 'deny' || n.kind !== 'song_request') return review(n, verdict)
    // On failure, approve without generating: the user still asked to approve.
    const generate = await downchart.choose().catch(() => false)
    if (generate !== null) review(n, verdict, generate)
  }

  // A modal dialog keeps gamepad focus inside, and B or Escape closes it.
  useEffect(() => {
    if (!open) return
    ref.current?.showModal()
    closeRef.current?.focus() // not "Mark all read", which one press would trigger
  }, [open])

  function select(n: Notice) {
    markRead(n)
    ref.current?.close()
    onNavigate(KIND_LINKS[n.kind] ?? n.link_tab)
  }

  return (
    <>
      <button
        className="icon-btn"
        data-focusable
        aria-label={t('bell.label', { count: unread })}
        aria-haspopup="dialog"
        aria-expanded={open}
        aria-controls={open ? 'notices-dialog' : undefined}
        onClick={() => {
          refresh()
          setOpen(true)
        }}
      >
        <Icon name="bell" />
        {unread > 0 && <span className="count-badge" aria-hidden>{unread > 99 ? '99+' : unread}</span>}
      </button>
      {open && (
        <dialog ref={ref} id="notices-dialog" aria-modal="true" className="popover" aria-labelledby="notices-title" onClose={() => setOpen(false)} onClick={(e) => e.target === e.currentTarget && dismiss(e.currentTarget)}>
          <div className="flex max-h-[inherit] flex-col">
            <div className="border-b border-line p-3">
              <ModalHeader id="notices-title" title={t('bell.title')} closeRef={closeRef} onClose={() => ref.current?.close()}>
                <button type="button" className="btn-ghost min-h-11 px-2 text-sm" data-focusable aria-disabled={busy || unread === 0 || undefined} onClick={() => !busy && unread > 0 && markAllRead()}>{t('bell.markAllRead')}</button>
              </ModalHeader>
            </div>
            <div className="flex min-h-0 flex-col gap-2 overflow-y-auto p-3">
              <ErrorBanner message={error} />
              {notices?.length === 0 && <p className="py-6 text-center text-muted">{t('bell.empty')}</p>}
              {notices?.map((n) => (
                <NoticeItem key={n.id} notice={n} busy={busy} onSelect={select} onReview={(notice, verdict) => void decide(notice, verdict)} />
              ))}
            </div>
          </div>
        </dialog>
      )}
      {/* A sibling, so that closing it does not reach the popover's onClose. */}
      {downchart.pending && <DownchartPrompt onAnswer={downchart.answer} />}
    </>
  )
}
